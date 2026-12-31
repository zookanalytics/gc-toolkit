package arm

import (
	"fmt"
	"slices"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/arm/record"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// The forms a named agent takes a bead in (docs/authority-map.md, Route work).
const (
	// FormRoute is Gas City's route: the agent's hook serves a bead routed to
	// its own name once bd reports it ready.
	FormRoute = "route"
	// FormAssignee is the bead's assignee: the agent lists the beads assigned
	// to it.
	FormAssignee = "assignee"
)

// HandOffForm is the form the named agent takes a bead in, by the agent's
// qualified name: the mechanik claims through its hook, and the refinery and
// the keeper list the beads assigned to them. Any other agent takes no bead
// handed to it, such as the witness, which works from its mail, and a pool,
// which pours a formula on what it is sent.
func HandOffForm(agent string) (string, error) {
	switch handOffRole(agent) {
	case "mechanik":
		return FormRoute, nil
	case "refinery", "keeper":
		return FormAssignee, nil
	}
	return "", refuse("%s takes no bead handed to it: a hand-off goes to the mechanik, which takes a route, or to a refinery or the keeper, which take the assignee, each by the qualified name gc agent list prints. Send a pool its work on a formula instead", agent)
}

// handOffRole is the role a hand-off's agent has, by the end of its name: the
// mechanik, a refinery or the keeper, and empty for any other agent.
func handOffRole(agent string) string {
	name := agent[strings.LastIndex(agent, "/")+1:]
	for _, role := range []string{"mechanik", "refinery", "keeper"} {
		if name == role || strings.HasSuffix(name, "."+role) {
			return role
		}
	}
	return ""
}

// checkHandOff is nil when a hand-off of bead id to target would reach the
// agent: target takes a hand-off (HandOffForm), the city's roster names an
// agent by target exactly, and that agent's hook reads the store that holds id
// (gascity.Agent.Reads). Gas City takes a loose spelling of an agent's name
// only as interactive input, and holds that a persisted route is canonical
// already (resolveAgentIdentity in cmd/gc/cmd_agent.go, at gastownhall/gascity
// 3c70df0574), so the name a hand-off stores is the one gc agent list prints.
// Otherwise it is the refusal that says why, naming each agent of target's role
// whose hook reads that store, one of which the caller meant. A roster or rig
// list that does not read is an error that is no refusal.
func (a *Arms) checkHandOff(id, target string) error {
	if _, err := HandOffForm(target); err != nil {
		return err
	}
	roster, err := a.Runtime.Agents()
	if err != nil {
		return fmt.Errorf("the city's roster did not read (%v), so whether %s is an agent whose hook reads %s's store is unknown", err, target, id)
	}
	rigs, err := a.Runtime.Rigs()
	if err != nil {
		return fmt.Errorf("the city's rigs did not read (%v), so which store holds %s, and whether %s's hook reads it, is unknown", err, id, target)
	}
	i := slices.IndexFunc(roster, func(ag gascity.Agent) bool { return ag.QualifiedName == target })
	if i >= 0 && roster[i].Reads(rigs, id) {
		return nil
	}
	why := fmt.Sprintf("no agent in this city is registered as %s, so a bead handed to it would reach nobody", target)
	if i >= 0 {
		why = fmt.Sprintf("%s's hook reads %s alone, and %s lives in another store, so a bead handed to it would never be offered to it", target, roster[i].ReadsWhere(), id)
	}
	role := handOffRole(target)
	var names []string
	for _, ag := range gascity.Reaching(roster, rigs, role, id) {
		names = append(names, ag.QualifiedName)
	}
	switch len(names) {
	case 0:
		return refuse("%s. No %s the roster names has a hook that reads %s's store, so no %s can take it", why, role, id, role)
	case 1:
		return refuse("%s. A hand-off names its agent as gc agent list prints it, and the %s whose hook reads %s's store is %s: name that one", why, role, id, names[0])
	}
	return refuse("%s. A hand-off names its agent as gc agent list prints it, and the agents of that role whose hook reads %s's store are %s: name one of them", why, id, strings.Join(names, ", "))
}

// handOff hands an armed bead nothing holds to the named agent its arm names,
// and clears the arm (deliver), once the roster shows the hand-off would reach
// that agent (checkHandOff). An agent gone from the roster since the arm was
// made fails the act, which fails the pass, rather than leaving the bead routed
// or assigned to a name no agent answers to.
func (a *Arms) handOff(id string, r *ledger.Record, arm *record.Arm, opts StartOptions) Act {
	switch err := a.checkHandOff(id, arm.Target); {
	case Refused(err):
		return Act{Action: ActFail, Case: "target",
			Why: fmt.Sprintf("its arm names an agent the hand-off would not reach, so nothing is sent and it stays armed: %s. Disarm it (gctk bead disarm %s --reason \"<why>\"), then arm the hand-off again for the agent named (gctk bead arm %s --target <agent> --hand-off --reason \"<why>\")",
				strings.TrimPrefix(err.Error(), "refused: "), id, id)}
	case err != nil:
		return Act{Action: ActFail, Case: "read", Why: "whether its arm's agent would take it could not be read, so nothing is sent and it stays armed: " + err.Error()}
	}
	return a.deliver(id, r, arm.Target, true, opts)
}

// deliver hands bead id, which nothing holds, to the named agent target, under
// the bead's lock, in the form the agent takes a bead, and then tells the
// agent. armed says the bead carries the arm that sends it, which the hand-off
// clears: an assignee is one write that also clears it, and a route, Gas City's
// own sling that pours nothing and files no convoy, clears it once the route
// lands. A bead a pass finds routed to the agent already is a route an earlier
// pass made, so that pass only clears the arm. A bead handed over at once
// carries no arm, so it takes the route or the assignee alone. The agent is
// told because a route or an assignee alone gives a running agent no turn; a
// nudge that does not reach it leaves the hand-off made, and says so.
func (a *Arms) deliver(id string, r *ledger.Record, target string, armed bool, opts StartOptions) Act {
	form, err := HandOffForm(target)
	if err != nil {
		return Act{Action: ActFail, Case: "target", Why: "its arm hands it to an agent that takes no hand-off, so nothing is sent: " + strings.TrimPrefix(err.Error(), "refused: ")}
	}
	how := map[string]string{FormRoute: "routed", FormAssignee: "assigned"}[form]
	if opts.DryRun {
		return Act{Action: ActStart, Why: fmt.Sprintf("nothing holds it, so a pass hands it to %s by its %s", target, form)}
	}
	why, stays := fmt.Sprintf("handed to %s by its %s at once, since nothing holds it", target, form), ""
	if armed {
		why, stays = fmt.Sprintf("handed to %s by its %s by the deferred-dispatch order, once nothing held it", target, form), ", so it stays armed"
	}
	switch form {
	case FormAssignee:
		w := a.Ledger.Write(id)
		w.Assignee(target)
		if armed {
			record.Clear(w)
			w.Note("deferred-dispatch: " + why + ".")
		}
		if err := a.Ledger.Commit(w); err != nil {
			return Act{Action: ActFail, Case: "write", Why: fmt.Sprintf("its assignment to %s did not land%s: %v", target, stays, err)}
		}
	case FormRoute:
		if routed, _, _ := routedToKey.Get(r); strings.TrimSpace(routed) != target {
			res := a.Runtime.Sling(gascity.Sling{Rig: opts.Rig, Target: target, Bead: id, NoFormula: true})
			if f := res.Failure(); f != "" {
				return Act{Action: ActFail, Case: "sling", Why: fmt.Sprintf("gc sling did not route it to %s (%s)%s", target, f, stays)}
			}
		}
		if armed {
			if err := a.clear(id, why); err != nil {
				return Act{Action: ActFail, Case: "write",
					Why: fmt.Sprintf("routed to %s, and the arm could not be cleared, so the next pass finds the route and clears it: %v", target, err)}
			}
		}
	}
	if res := a.Runtime.Nudge(target, id+" is "+how+" to you and ready"); res.Failure() != "" {
		why += fmt.Sprintf("; gc session nudge did not reach it (%s), so a running agent hears of it at its next turn", res.Failure())
	}
	return Act{Action: ActStart, Why: why}
}
