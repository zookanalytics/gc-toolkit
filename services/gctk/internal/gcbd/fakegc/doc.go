// Fakegc is the compiled fake gc: the program a shell suite puts on PATH as
// `gc`, which answers gc's command line from a store the test sets
// (docs/testing.md). It holds the store's state in files, keeps bd's rules
// over it, and refuses what bd refuses, such as a second dependency on one
// pair of beads. A fault is a setting the test makes. TestContract pins each
// rule it keeps to the bd the city runs.
//
// The shared harness, assets/scripts/test-harness.sh, builds it and installs
// it. A suite on the harness sets its rows with the harness's store and its
// fixture writers, its edges as dep rows, and its faults as STUB_* settings.
// It asserts on the state that results, through the harness's readers, and on
// the calls the fake logs.
//
// # The store
//
// Every call reads the store from files and writes it back whole:
//
//   - STUB_STORE, the beads: a JSON array of rows, each a bead as `gc bd show`
//     prints it, with any fields the test gives it. A write keeps every row's
//     fields in their order and prints the file as `jq -c` does.
//   - STUB_DEPS, the edges: a line per edge, "A|TYPE|B", where A blocks B for
//     a blocks row and A depends on B with that type for any other.
//   - STUB_KV, the kv store: a line per key, "key=value".
//   - STUB_COMMENTS, the comments: a JSON array of comments in the shape
//     `bd comments` prints, which holds none when the setting names no file.
//
// A store file that cannot be read or written ends the call with exit status 3
// and a line on stderr naming the file. Writes to one store take turns under
// a lock on its directory.
//
// # A store per rig
//
// Those files are the default store. A store of its own sits in a directory,
// as a rig's store sits in <path>/.beads, and keeps the same files there as
// beads.json, deps.txt, kv.txt and comments.json. A rig in the rig list
// STUB_RIGS names keeps its store in its path's .beads. A call acts in the
// store gc and bd would take it to (route): the city's own store an explicit
// --city names, its folder's .beads; else the rig an explicit --rig names,
// each read wherever it stands before --, as gc reads them; else the rig whose
// prefix the call's subject carries, the first bead id a by-id verb names, by
// the longest prefix; else the rig GC_RIG names; else the default store. A
// call made as bd is raw bd's, so the store its --db pin names, wherever it
// stands, comes first. A pin or a rig whose directory holds no beads.json has
// no store here and is passed over, so a suite that keeps one store keeps
// every rig's beads in it. A sling routes by its --rig and its bead, and the
// harness's readers and writers by the bead's id, else GC_RIG. bd where names
// the store gc routes the call to (where): a rig's store is its path's .beads
// whether or not the fake keeps one there, and a --rig that names no rig, or
// an id whose prefix no listed rig's begins, fails it at exit 1, as gc fails
// it. The default store is the city's own, which where names at the .beads of
// the folder GC_CITY_PATH names, as gc does, and at the default store's own
// folder when that is unset.
//
// A gc bd call that names a store by path is refused as gc refuses it
// (storeFlagRefusal): --db, -C or --directory, --database, --scope, --global
// and -R or --remote, in any spelling before --, and any argument there that
// opens with one dash and holds a C or an R, a flag's separate value included.
// It prints gc's words on stderr, exits 1 and writes nothing. A command that
// declares a flag of that name itself, such as dolt push's --remote, keeps it.
//
// Every call appends its arguments to STUB_GC_LOG, one line each, and a
// session call appends "gc session <args>" to STUB_SESSION_LOG. A call led by
// --harness-read is the harness's own read of what a bead carries
// (harnessRead), and one led by --harness-write its fixture write
// (harnessWrite). Neither logs anything.
//
// A call the fake does not answer is refused at exit 2, with a line on stderr
// that names it as unsupported. When RUN_TESTS_UNSUPPORTED names a file, the
// refusal first adds the call to it as "gc <args>", one line each
// (Call.unsupported). tools/run-tests.sh names that file for each run, and its
// header says what the runner does with it.
//
// # The verbs
//
// Run under the name bd, the program answers `bd <args>` as `gc bd <args>`, and
// logs the call as that.
//
//   - agent list, convoy list and order list print the file STUB_AGENTS,
//     STUB_CONVOYS or STUB_ORDERS names, an empty list when that file cannot
//     be read, and nothing when the setting names none. rig list prints the
//     file STUB_RIGS names, and a list of no rig when the setting names none.
//     config show prints the file STUB_CONFIG names, and a config that names
//     no agent when the setting names none or that file cannot be read.
//     config explain --provider <name> --json prints the file <name>.json in
//     the directory STUB_PROVIDERS names, and fails at exit 1, as gc does for
//     a provider its config does not hold, when there is no such file.
//     formula show <name> --json prints the file <ref>/<name>.json in the
//     directory STUB_FORMULAS names, <ref> being the commit GC_FORMULA_REF
//     names, or working-tree where gc reads the working tree
//     (Call.formulaShow). It renders no variable, and it refuses a formula
//     with no such file as gc refuses one it finds in no search path.
//   - convoy status <id> --json answers the convoy's members from the store,
//     as gc reads them: the beads that name it as their parent, then the
//     beads its tracks edges point at, sorted by created_at and then id, with
//     a tracks edge onto a bead the store does not hold kept as a dangling
//     track. A bead that is no convoy, or one the store does not hold, fails
//     it at exit 1.
//   - hook current prints the bead STUB_HOOK_CURRENT names, which stands for
//     the claim gc stamps on the calling session's bead: the id alone under
//     --id-only, and otherwise followed by the session that claimed it, in gc's
//     words. It exits 1, as gc does, when GC_SESSION_ID names no session or the
//     setting names no bead.
//   - runtime drain-ack does nothing.
//   - session logs the call; session list prints the file STUB_SESSIONS names.
//   - mail does nothing.
//   - workflow delete-source prints its result line; workflow reopen-source
//     reopens the bead and clears its workflow and session keys.
//   - sling <target> <bead> pours: it retires gc.routed_to, stamps
//     gc.execution_routed_to and records poured_priority. With --no-formula it
//     routes instead, writing gc.routed_to.
//   - gc-toolkit scripts-dir prints STUB_PACK's assets/scripts.
//   - service list answers as gc answers where it finds no city: it exits 1
//     with gc's words on stderr, and under --json prints gc's object for a
//     failed command, so the listing names no city.
//   - bd where, show, list, children, update, create, close, dep (list, add,
//     add --file, remove, --blocks), kv (get, set, clear, list), gate (list,
//     resolve), comment, comments, set-state, blocked, ready, statuses, the
//     built-in statuses bd prints for a store with no custom status, and sql,
//     which answers the one query gctk reads beside blocked: the ids bd's
//     blocked rule marks. A --city or a --rig picks the store (route), and an
//     --actor ahead of the verb is the actor the call writes as.
//
// Each keeps bd's rule where the contract test pins one: a listing carries
// each bead's edges, selects a parent's children by --parent and hides a
// template, an agent, role or message bead and a wisp unless it asks for that
// kind, and one that asks for neither --all nor --status leaves out closed and
// pinned beads, while --status all keeps every status; children <id> is the
// listing `list --parent <id> --status all`, as bd runs it, so a list fault
// reads those arguments; a show leaves out an edge onto a bead the store does
// not hold, one into another store, which a listing keeps, and under
// --include-dependents carries the beads with an edge onto the bead, in the
// store's order, each cut to its id, title, status, priority and type and the
// edge's type, with no dependents key when there are none; blocked and ready
// follow bd's blocked rule over blocks,
// conditional-blocks, waits-for and parent-child edges, and ready leaves out
// the types bd's ready work leaves out; an update's --if-assignee or
// --if-status that no longer holds writes nothing and exits 13; an update of
// several ids writes each it can, and exits 13 when every id it could not
// write had a guard that no longer held, and 1 otherwise; an update writes the
// title it names, and one whose title is blank writes nothing and exits 1; a
// close records closed_at and its reason, Closed when it names none, and a
// close of a bead already closed changes nothing; a blocks edge between a
// bead and its own ancestor is refused either way; a create --dry-run answers
// the row it would file and writes nothing, its created_by the actor bd
// resolves (--actor, BEADS_ACTOR, BD_ACTOR, git's user.name, USER, then
// unknown); a create's dependency, a dep add, a dep --blocks and each edge of
// a dep add --file refuse an edge onto a bead the store does not hold, those
// dep forms refuse one from such a bead too, and a --file batch with a
// refused edge writes none of its edges; in a rig's store an edge onto a bead
// with another prefix is kept without the bead, as bd keeps one onto another
// store; and a set-state that changes a bead's <dimension>:<value> label
// swaps the dimension's label and files a closed event bead, the bead's child,
// while one to the value the bead holds writes nothing.
//
// # The settings
//
// Each fault applies while it is set:
//
//   - STUB_SHOW_FAIL, STUB_LIST_FAIL, STUB_CREATE_FAIL, STUB_SLING_FAIL,
//     STUB_KV_FAIL and STUB_GATE_LIST_FAIL fail that verb at exit 1.
//   - STUB_GC_FAIL fails every call made as gc at exit 1, once the call is
//     logged, as a gc that cannot load its city does. A call made as bd still
//     answers.
//   - STUB_SHOW_FAIL_ON and STUB_LIST_FAIL_ON fail a show or a list whose
//     arguments carry that text. STUB_LIST_PARTIAL makes such a list print []
//     and fail; STUB_LIST_TRAILING makes it print a line that is not JSON
//     after its answer. STUB_LIST_FAIL_AFTER fails every list once a call
//     whose arguments carry that text is in STUB_GC_LOG, as a store that goes
//     down after a write.
//   - STUB_LIST_OBJECT makes a list answer an error object at exit 0 in place
//     of its array: every list when set to 1, and otherwise those whose
//     arguments carry the text.
//   - STUB_DEP_GARBAGE, STUB_DEP_PARTIAL and STUB_DEP_TRAILING do the same to
//     a dep list, for every one when set to 1 and otherwise for those whose
//     arguments carry the text.
//   - STUB_UPDATE_FAIL, STUB_CLOSE_FAIL, STUB_DEP_FAIL, STUB_DEP_ADD_FAIL,
//     STUB_DEP_ADD_NOOP, STUB_GATE_RESOLVE_FAIL and STUB_GATE_RESOLVE_NOOP name
//     ids, blank separated. A write naming one is refused, or for a NOOP
//     reports success and writes nothing. STUB_CLOSE_FAIL refuses a close, and
//     an update only when it sets the status closed. A dep add is named by the
//     bead it adds the edge from.
//   - STUB_FAIL_ON fails any call whose arguments, joined by blanks, carry
//     that text, at exit 1 with nothing answered or written. STUB_UPDATE_FAIL_ON
//     and STUB_DEP_ADD_FAIL_ON do the same to an update or a dep add alone.
//   - STUB_ENFORCE_BLOCKS keeps bd's checked close, by close or by an update
//     that sets the status closed: it refuses one while a bead that blocks the
//     bead is neither closed nor pinned, or a child of it is not closed, once
//     an --if-* guard has held. STUB_ENFORCE_CLOSE_OWNER keeps bd's close
//     fence: it refuses a close of a bead another actor has claimed, one
//     in_progress or hooked and assigned to anyone but BEADS_ACTOR, unless the
//     close passes --force.
//   - STUB_SHOW_NOTICE leads a show's answer with the notice a read from
//     another rig's store carries. STUB_SHOW_RAW_CONTROL prints each control
//     character in a show's answer as its raw byte, where bd escapes it.
//     STUB_SHOW_HOOK names a program run with the id before each show answers,
//     so a test can land another writer's change between two reads.
//   - STUB_HOOK names a program run before the fake answers each call whose
//     arguments carry the text STUB_HOOK_AT names, with the call's arguments
//     (Call.hook). It can land another writer's change between two of a
//     script's calls, and its exit status, when not 0, fails the call.
//   - STUB_AFTER_WRITE names a program run after each bd call that writes the
//     store has landed (an update, a create that is not a dry run, a close, a
//     comment, a dep add or remove, or a gate resolve), with the call's
//     arguments (Call.afterWrite). It can run another process, such as the
//     deferred-dispatch order's pass, at each moment a script's write leaves,
//     and its own writes do not run it again. It starts with the store
//     settings the call found, not those of the rig store the call was
//     routed to, so its own calls are routed as another process's are.
//   - STUB_CREATE_GARBAGE answers a create that landed with a line that is
//     not JSON.
//   - STUB_SESSION_LIST_RC, STUB_DELETE_SOURCE_RC and STUB_REOPEN_SOURCE_RC
//     fail that call with that status. STUB_DELETE_SOURCE_OUT replaces the
//     delete-source result line. STUB_DELETE_SOURCE_HANG and
//     STUB_REOPEN_SOURCE_HANG hold the call that many seconds after it
//     answers, and STUB_REOPEN_SOURCE_STALL before it writes, each ignoring
//     SIGTERM as a gc command holding its lock does.
//
// # Where it departs from bd
//
// A create mints the id new-<N>, for its store's Nth row, a rig's store
// included, where bd mints under the store's prefix, and answers {"id": ...}
// alone. The fake therefore tells another store's bead by the prefix of the
// store a call acts in, where bd compares the prefixes of an edge's two beads,
// and the default store, which has no prefix, refuses an edge onto any bead it
// does not hold. gc routes a by-id call by its subjects' prefix only while
// every subject names one store, and the fake reads the first subject alone.
// A close closes only the first id it names, where bd closes each, so a suite
// that reads the other beads finds them open. bd compares the holder an
// assignee guard or the close fence names with a bead's assignee
// separator-insensitively, so agent-a, agent_a and agent.a are one holder.
// The fake compares them exactly, so a suite that spells one holder two ways
// meets a refusal bd would not make. Each shows on the first run of a suite
// that meets it.
package main
