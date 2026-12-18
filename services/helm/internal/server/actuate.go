package server

// The board's WRITE routes: POST /helm/{open,engage,accept}.
//
// These are the ONLY writes in the operator dashboard; everything else helm-svc
// serves is a read. open files a conversation in the operator's queue; engage
// spawns a Discuss sitting on a conversation; accept answers a question with
// the operator's yes to the recommendation its bead records, and starts its
// formula. The three share one HTTP shape, so the decisions a reader would
// otherwise reconstruct are stated here once.
//
// ── THEY OWN NO VERB LOGIC ─────────────────────────────────────────────
// Each verb lives ONCE: open and engage in gc-helm.sh (gc-helm-open.test.sh and
// gc-helm-engage.test.sh guard those single copies), and accept in gctk bead
// accept, the one writer a sitting's sign-off also runs. These handlers SHELL
// OUT to that tool through internal/verbs, exactly as assets/scripts/
// operator-intake.sh does. So subject resolution, open's join of a conversation
// already waiting in the queue, rig resolution and Accept's checks are all
// INHERITED here, not reimplemented — and a fix to any of them is a fix to these
// routes with no Go change at all.
//
// Shelling to the gc CLI is an established pattern in this binary, not a new one:
// internal/source/gccli.go already does it for the rig board's reads.
//
// ── WHAT THIS LAYER DOES OWN ───────────────────────────────────────────
// Three things the script cannot do for us, because they are properties of being
// reachable over HTTP rather than from a terminal:
//
//  1. ARGUMENT SAFETY. The bead id becomes an argv element of a subprocess.
//     There is no shell (exec with an argv slice), so shell metacharacters are
//     inert — but ARGUMENT injection is live: an id beginning with "-" would be
//     parsed by a verb's flag loop as a flag. [validBeadID] is that boundary, and
//     it is deliberately the ONLY validation here. Whether the bead EXISTS, and
//     whether it has a conversation to join, are the script's gates;
//     duplicating them would create a second copy that drifts.
//
//  2. CSRF. A GET surface published on a reachable origin is not made riskier by
//     being read from another page; a POST surface is. See [checkWriteOrigin].
//
//  3. DOUBLE-FIRE. The scripts' state checks are read-then-act, which is not
//     atomic, and a button is double-clicked routinely. Concurrent writes on one
//     subject race those checks whether they are the same verb (a double-clicked
//     open filing a second conversation) or both verbs at once on one row.
//     [actuationGate] serializes writes per subject (bead) in-process, so one
//     subject's verbs never overlap.

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

// ToolResult is one completed write-verb run. A non-zero ExitCode is
// a normal result, not a Go error: the script's exit codes are its contract and
// the mapping below is the whole point of this file.
type ToolResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// Actuator runs one write verb for one bead: gc-helm.sh's open or engage, or
// gctk bead accept.
//
// The interface exists so the handlers' mapping — which is where the operator's
// error messages are actually decided — is testable without a city, a Dolt or a
// gc binary. [ErrToolUnavailable] and [ErrToolTimeout] are the two failures an
// implementation reports as errors rather than exit codes; anything else it
// could not classify may be returned as a plain error and is reported as an
// internal fault.
type Actuator interface {
	Run(ctx context.Context, verb, bead string) (ToolResult, error)
}

// Sentinel failures an [Actuator] reports instead of an exit code, because the
// script never ran (or never finished) and therefore never chose one.
var (
	ErrToolUnavailable = errors.New("write tool unavailable")
	ErrToolTimeout     = errors.New("write tool timed out")
)

// actuateRequest is the POST body shared by every write route: the bead to act
// on. A conversation or a gate id is accepted too — gc-helm.sh resolves it to
// the bead it concerns.
type actuateRequest struct {
	Bead string `json:"bead"`
}

// actuateErrorBody is the non-2xx body of every write route.
//
// Reason is a STABLE slug keyed off the script's exit code alone, so the UI has
// something to branch on that does not depend on message wording. Error is the
// script's own stderr sentence, passed through unedited — each verb already
// writes a different, specific sentence for each of its failures, and
// re-deriving those distinctions here would be a second copy of knowledge that
// lives in the script. Passing it through means these routes' messages IMPROVE
// when the script's do, with no change here.
type actuateErrorBody struct {
	Error  string `json:"error"`
	Reason string `json:"reason"`
}

// Reason slugs. One per exit code, plus the ones this layer decides itself.
const (
	reasonInvalidBead = "invalid_bead" // rejected before exec
	reasonForbidden   = "forbidden"    // cross-origin write
	reasonBusy        = "busy"         // same (verb, bead) already in flight here
	reasonUsage       = "usage"        // exit 2 on the open route (a wiring fault)
	reasonEnvironment = "environment"  // exit 3
	reasonVerbFailed  = "verb_failed"  // exit 1 or 4 — the verb ran and refused
	reasonTimeout     = "timeout"      // tool did not finish
	reasonUnavailable = "unavailable"  // tool could not be run at all
	reasonInternal    = "internal"     // anything unclassified
)

// beadIDRE is the argument boundary: what may become the bead argv element.
//
// Shaped to the ids the city actually mints — a lowercase alphanumeric rig
// prefix, a hyphen, an alphanumeric body, and optional dotted numeric suffixes
// for split beads (tk-yc00g, tk-eemvf.3, tk-eemvf.3.1). The load-bearing
// property is the anchored leading LETTER: it is what makes "-x" and "--reason"
// unrepresentable, so a crafted id cannot reach a verb's flag loop as a flag.
var beadIDRE = regexp.MustCompile(`^[a-z][a-z0-9]*-[a-z0-9]+(?:\.[0-9]+)*$`)

// maxBeadIDLen bounds the argument before the regex sees it. The regex is
// anchored and linear, so this is not about backtracking — it is about not
// handing an unbounded string to a subprocess.
const maxBeadIDLen = 64

// validBeadID reports whether s is safe to pass as a verb's bead argument.
func validBeadID(s string) bool {
	return len(s) <= maxBeadIDLen && beadIDRE.MatchString(s)
}

// actuationGate serializes concurrent writes on ONE subject (bead). See the
// double-fire note in the file header. Both write verbs (open, engage) read the
// subject's conversations and then write one, so on one subject they are
// mutually exclusive: two at once can each act on what the other has not yet
// written. Two different beads never contend — they never share a key.
// inFlight maps a held bead to the verb running on it, so a refusal can name
// what to wait for.
type actuationGate struct {
	mu       sync.Mutex
	inFlight map[string]string
}

func newActuationGate() *actuationGate { return &actuationGate{inFlight: map[string]string{}} }

// enter claims key for verb, reporting ok=false and the verb already running on
// it when a request for it is in flight. The caller must call leave when it took
// the claim.
func (g *actuationGate) enter(key, verb string) (bool, string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if running, busy := g.inFlight[key]; busy {
		return false, running
	}
	g.inFlight[key] = verb
	return true, ""
}

func (g *actuationGate) leave(key string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.inFlight, key)
}

// runActuation is the shared write-route middleware: method, opener presence,
// CSRF, body decode, id validation, the per-(verb, bead) gate, the subprocess
// run, and the exit/error mapping. On success it drops the rig board's cached
// answers and returns the run's result plus the resolved bead; the per-verb
// handler shapes the response body. On any failure it has already written the
// error response and returns ok=false.
func (s *Server) runActuation(w http.ResponseWriter, r *http.Request, verb string) (ToolResult, string, bool) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeActuateError(w, http.StatusMethodNotAllowed, reasonUsage, "this route accepts POST only")
		return ToolResult{}, "", false
	}
	// A service built without an actuator serves the board exactly as before and
	// refuses the write honestly, rather than 404ing as if the route were a typo.
	// Mirrors how a missing SPA degrades in [WithSPA].
	if s.actuator == nil {
		writeActuateError(w, http.StatusServiceUnavailable, reasonUnavailable,
			"this board cannot actuate: helm-svc was started without a write tool")
		return ToolResult{}, "", false
	}
	if err := checkWriteOrigin(r); err != nil {
		writeActuateError(w, http.StatusForbidden, reasonForbidden, err.Error())
		return ToolResult{}, "", false
	}

	var req actuateRequest
	// Bounded: the body carries one bead id.
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		writeActuateError(w, http.StatusBadRequest, reasonUsage,
			"could not read the request body as JSON ({\"bead\":\"<id>\"})")
		return ToolResult{}, "", false
	}
	bead := strings.TrimSpace(req.Bead)
	if bead == "" {
		writeActuateError(w, http.StatusBadRequest, reasonInvalidBead, "no bead id in the request")
		return ToolResult{}, "", false
	}
	if !validBeadID(bead) {
		// Says what shape is expected: the operator sees this when a row id is
		// malformed, and "invalid" alone would not tell them what to look at.
		writeActuateError(w, http.StatusBadRequest, reasonInvalidBead,
			"not a bead id: "+bead+" — expected a form like tk-abc12 or tk-abc12.3")
		return ToolResult{}, "", false
	}

	// Keyed on the subject (bead): every write verb acts on what it concerns, so
	// a double-clicked open, and an engage racing an open on one row, both
	// collapse to one in-flight write. The same verb on two different beads still
	// runs concurrently. The refusal names the verb already holding the subject.
	if ok, running := s.gate.enter(bead, verb); !ok {
		writeActuateError(w, http.StatusConflict, reasonBusy,
			"already running "+running+" on "+bead+" — wait for that to finish")
		return ToolResult{}, "", false
	}
	defer s.gate.leave(bead)

	// THE SIDE EFFECT DOES NOT DIE WITH THE CLIENT (review of PR#421, P1).
	//
	// Passing r.Context() straight through would tie the subprocess to the
	// browser: a refresh, a closed tab or a dropped proxy connection cancels it,
	// the run is SIGKILLed mid-write, and the handler reports a timeout. That is
	// unsafe for these verbs specifically, because neither is atomic — open creates
	// the conversation before it adds its reply onto a gate; engage spawns a
	// session before it binds. A kill
	// inside any of those windows leaves partial state while the browser is told
	// nothing happened, and the operator's retry then double-fires.
	//
	// WithoutCancel keeps the request's values and drops only its cancellation, so
	// once validated and holding the per-(verb, bead) gate the run is bound by the
	// actuator's own timeout and nothing else. A disconnected operator loses the
	// RESPONSE, not the write.
	res, err := s.actuator.Run(context.WithoutCancel(r.Context()), verb, bead)
	if err != nil {
		if refusesAfterWriting(verb) && errors.Is(err, ErrToolTimeout) {
			s.invalidate()
		}
		status, reason, msg := mapActuateErr(err)
		log.Printf("helm: %s %s: %v", verb, bead, err)
		writeActuateError(w, status, reason, msg)
		return ToolResult{}, "", false
	}
	if res.ExitCode != 0 {
		if refusesAfterWriting(verb) {
			s.invalidate()
		}
		status, reason := mapExit(verb, res.ExitCode)
		msg := refusalLine(verb, res.Stderr)
		if msg == "" {
			// The script failed without saying why. Do not invent a cause — name
			// the exit code so the operator can look it up.
			msg = "the " + verb + " tool failed (exit " + strconv.Itoa(res.ExitCode) + ") without reporting a reason"
		}
		log.Printf("helm: %s %s: exit %d: %s", verb, bead, res.ExitCode, msg)
		writeActuateError(w, status, reason, msg)
		return ToolResult{}, "", false
	}

	// A SUCCESSFUL WRITE CHANGES THE BOARD, SO DROP WHAT WE ARE HOLDING. The rig
	// board serves its cached answers until they expire, so without this the next
	// refresh can show the pre-write board for up to the TTL — the row the
	// operator just acted on still reads as it did, which invites a second click on
	// work already in flight.
	s.invalidate()
	return res, bead, true
}

// handleOpen serves POST /helm/open. Its success body is richer than engage's:
// the operator must be able to tell a newly-filed conversation from one already
// waiting in the queue, and which conversation that is.
func (s *Server) handleOpen(w http.ResponseWriter, r *http.Request) {
	res, bead, ok := s.runActuation(w, r, "open")
	if !ok {
		return
	}
	outcome, conversation := parseOpenStdout(res.Stdout)
	writeJSON(w, http.StatusOK, openResponse{
		Bead:         bead,
		Outcome:      outcome,
		Conversation: conversation,
		Message:      firstLine(res.Stdout),
	})
}

// handleEngage serves POST /helm/engage: the shared write middleware, then the
// flat [actuateResponse]. Unlike open, what engage returns that a surface acts
// on is the tool's own sentence, so there is no parsing to do here.
func (s *Server) handleEngage(w http.ResponseWriter, r *http.Request) {
	res, bead, ok := s.runActuation(w, r, "engage")
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, actuateResponse{
		Bead:    bead,
		Verb:    "engage",
		Message: strings.TrimSpace(res.Stdout),
	})
}

// handleAccept serves POST /helm/accept: the shared write middleware, then the
// flat [actuateResponse]. The board posts the question its row showed, and
// gctk bead accept takes the recommendation of the one bead the question holds.
// Its message is what Accept answered and each line it said as it went, such as
// the warning that a live sitting holds a conversation on the bead.
func (s *Server) handleAccept(w http.ResponseWriter, r *http.Request) {
	res, bead, ok := s.runActuation(w, r, "accept")
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, actuateResponse{
		Bead:    bead,
		Verb:    "accept",
		Message: acceptMessage(res),
	})
}

// openResponse is the 200 body of POST /helm/open. Its TypeScript mirror lives
// beside the fetch that reads it, in web/src/open/client.ts, and is kept small
// and flat so hand-mirroring stays cheap.
type openResponse struct {
	Bead string `json:"bead"`
	// Outcome is "filed" (a new conversation) or "existing" (one was already
	// waiting in the queue). The operator needs these distinguished: clicking
	// twice and being told "filed" both times would misrepresent what the city
	// did.
	Outcome string `json:"outcome"`
	// Conversation is the conversation task's id when the script named one.
	Conversation string `json:"conversation,omitempty"`
	// Message is the script's own sentence, verbatim.
	Message string `json:"message"`
}

// actuateResponse is the 200 body of POST /helm/engage and POST /helm/accept.
//
// A flat shape, because — unlike open's filed/existing distinction, which the
// operator must see to not double-file — what engage returns that a surface acts
// on is the tool's own sentence. It names the spawned session to attach to in
// prose, and passing that through verbatim means the route's message IMPROVES
// when the script's does, with no change here. Like [openResponse], its mirror
// lives beside the fetch, in web/src/actuate/client.ts.
type actuateResponse struct {
	Bead string `json:"bead"`
	Verb string `json:"verb"`
	// Message is, for engage, the script's stdout, trimmed: its success
	// sentence, a line naming each open human gate that holds the bead and the
	// follow-on "attach: gc session attach <id>" line. For accept it is what
	// Accept answered, then each line it said as it went (acceptMessage). Empty
	// is possible and honest: a bare success is not invented into a claim.
	Message string `json:"message"`
}

// mapExit turns a write verb's exit code into an HTTP status and a stable
// reason.
//
// The codes are each tool's documented contract: "Exit codes" in
// assets/scripts/gc-helm.sh for open and engage, and gctk bead accept --help for
// accept, whose 1 is a sling that poured nothing, 2 a bead with no
// recommendation, 3 an acceptance lock that could not be taken and 4 a refusal.
//
// EXIT 2 IS VERB-DEPENDENT. On open the handler pre-validates the id, so exit 2
// (usage) can only mean the script and this layer disagree about an argument — a
// wiring fault, reported 500. engage reaches exit 2 only on the pre-validated
// usage paths open does; 422 there is harmless, since the web never sends them
// and the script's sentence still shows.
//
// EXIT 3 IS KNOWINGLY COARSE, AND THAT IS NOT THIS LAYER'S BUG TO FIX. In the
// script it still collapses a rig-enumeration timeout, a jq parse failure and a
// genuinely rigless city into one sentence (tk-lzdty half 2). This route reports
// exit 3 as "environment" and shows the script's sentence verbatim rather than
// guessing which of the three it was — so the day the script's sentences separate,
// the browser separates with it and nothing here changes.
func mapExit(verb string, code int) (status int, reason string) {
	switch code {
	case 1:
		// A verb runtime failure, like exit 4 — the request's own content could
		// not be actuated, nothing is wrong with the service. open never exits 1.
		return http.StatusUnprocessableEntity, reasonVerbFailed
	case 2:
		if verb == "open" {
			return http.StatusInternalServerError, reasonUsage
		}
		return http.StatusUnprocessableEntity, reasonVerbFailed
	case 3:
		return http.StatusServiceUnavailable, reasonEnvironment
	case 4:
		// Bead not found / unverifiable / filing failed. The subject is the
		// request's own content, so this is a 422 rather than a 5xx: nothing is
		// wrong with the service.
		return http.StatusUnprocessableEntity, reasonVerbFailed
	default:
		return http.StatusBadGateway, reasonInternal
	}
}

// mapActuateErr classifies a failure to RUN the script at all.
func mapActuateErr(err error) (status int, reason, msg string) {
	switch {
	case errors.Is(err, ErrToolTimeout):
		return http.StatusGatewayTimeout, reasonTimeout,
			"the write tool did not finish in time — the city's data plane may be slow or wedged; " +
				"the action may or may not have gone through, so check the bead before retrying"
	case errors.Is(err, ErrToolUnavailable):
		return http.StatusServiceUnavailable, reasonUnavailable,
			"the write tool could not be run: " + err.Error()
	default:
		return http.StatusInternalServerError, reasonInternal,
			"the write tool could not be run: " + err.Error()
	}
}

// filedRE and existingRE read cmd_open's two success sentences:
//
//	gc-helm: conversation <id> filed on <bead> — …
//	gc-helm: conversation <id> is already open for <bead> — …
//
// Parsing prose is not ideal, and it is the honest option here: the script is the
// single copy of open's logic and it speaks in sentences, so the choice is
// between reading them and duplicating the logic that produced them. A sentence
// that stops matching degrades to outcome "opened" with the message still shown —
// never to an error, because the conversation really was filed.
// open_parity_test.go pins these against the script's real echoes.
var (
	filedRE    = regexp.MustCompile(`conversation\s+(\S+)\s+filed\s+on`)
	existingRE = regexp.MustCompile(`conversation\s+(\S+)\s+is\s+already\s+open`)
)

// parseOpenStdout classifies a successful open run.
func parseOpenStdout(out string) (outcome, conversation string) {
	if m := filedRE.FindStringSubmatch(out); m != nil {
		return "filed", m[1]
	}
	if m := existingRE.FindStringSubmatch(out); m != nil {
		return "existing", m[1]
	}
	return "opened", ""
}

// checkWriteOrigin refuses a cross-site write.
//
// THE EXPOSURE DECISION, stated once. helm-svc is published to the tailnet by
// tailscale-serve, so reaching these routes at all already requires being on the
// tailnet — the same boundary that admits the board's reads and the ttyd
// terminal, and these routes do not widen it. What POST adds over GET is not
// reachability but CSRF: the operator's browser is ON the tailnet, so any page
// they visit could otherwise POST here with their network position and act in
// their name.
//
// Two checks, both cheap, neither relying on the other:
//
//   - Sec-Fetch-Site, which every current browser sets and no page can forge.
//     "same-origin" and "none" (a typed URL) pass; "cross-site" and "same-site"
//     do not.
//   - The absence of that header is NOT treated as a pass on its own — a
//     non-browser client (curl, a script on the host) sends neither it nor
//     Origin, and that is the case this must keep working. So a request with no
//     Sec-Fetch-Site passes only when it also carries no Origin; an Origin
//     without Sec-Fetch-Site is a browser-shaped request from an unknown page and
//     is refused.
//
// Deliberately NOT a token or a login. This service has no session concept and
// inventing one here would be a second, weaker authentication story beside
// tailscale's — the same reasoning endpoint.ts gives for not re-checking the
// ttyd session name in the browser.
func checkWriteOrigin(r *http.Request) error {
	switch r.Header.Get("Sec-Fetch-Site") {
	case "same-origin", "none":
		return nil
	case "":
		if r.Header.Get("Origin") == "" {
			return nil
		}
		return errors.New("refused a cross-site write: this route accepts requests from the board's own origin")
	default:
		return errors.New("refused a cross-site write: this route accepts requests from the board's own origin")
	}
}

func writeActuateError(w http.ResponseWriter, status int, reason, msg string) {
	writeJSON(w, status, actuateErrorBody{Error: msg, Reason: reason})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(body); err != nil {
		log.Printf("helm: encode response: %v", err)
	}
}

// firstLine returns the first non-empty line of s, trimmed.
func firstLine(s string) string {
	for _, ln := range strings.Split(s, "\n") {
		if t := strings.TrimSpace(ln); t != "" {
			return t
		}
	}
	return ""
}

// refusesAfterWriting reports whether a verb's tool can write and then refuse,
// so that what the board holds can be stale whatever the run exited: accept
// answers its question before it reads again what holds the bead and slings,
// and a refusal after the answer reopens the question, or leaves the
// acceptance for the next Accept to finish.
func refusesAfterWriting(verb string) bool { return verb == "accept" }

// acceptPrefix begins each line gctk bead accept writes.
const acceptPrefix = "gctk bead accept: "

// refusalLine is the sentence a failed run gives for why it did not act. For a
// gc-helm.sh verb it is the first stderr line. Accept says what it did as it
// goes and why it stopped last, so for accept it is the last.
func refusalLine(verb, stderr string) string {
	if verb != "accept" {
		return firstStderrLine(stderr)
	}
	lines := acceptLines(stderr)
	if len(lines) == 0 {
		return ""
	}
	return lines[len(lines)-1]
}

// acceptMessage is what an Accept that succeeded says: its answer on stdout,
// then each line it said on stderr as it went, such as a warning of a live
// sitting, or a start an earlier Accept left that it finished.
func acceptMessage(res ToolResult) string {
	return strings.Join(append(acceptLines(res.Stdout), acceptLines(res.Stderr)...), "\n")
}

// acceptLines is each non-empty line of gctk bead accept's output, trimmed,
// with the prefix that names the tool taken off.
func acceptLines(s string) []string {
	var out []string
	for _, ln := range strings.Split(s, "\n") {
		if t := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(ln), acceptPrefix)); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// firstStderrLine returns the first non-empty stderr line with the script's
// "gc-helm: " and "<verb>: " prefixes removed — the prefixes name the tool the
// operator did not invoke, and the panel already says what was attempted.
func firstStderrLine(s string) string {
	ln := firstLine(s)
	ln = strings.TrimPrefix(ln, "gc-helm: ")
	for _, prefix := range []string{"open: ", "engage: "} {
		if strings.HasPrefix(ln, prefix) {
			return strings.TrimPrefix(ln, prefix)
		}
	}
	return ln
}
