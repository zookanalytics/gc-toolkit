package arm

import (
	"fmt"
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
	name := agent[strings.LastIndex(agent, "/")+1:]
	is := func(role string) bool { return name == role || strings.HasSuffix(name, "."+role) }
	switch {
	case is("mechanik"):
		return FormRoute, nil
	case is("refinery"), is("keeper"):
		return FormAssignee, nil
	}
	return "", refuse("%s takes no bead handed to it: a hand-off goes to the mechanik, which takes a route, or to a refinery or the keeper, which take the assignee, each by the qualified name gc agent list prints. Send a pool its work on a formula instead", agent)
}

// handOff hands an armed bead nothing holds to the named agent its arm names,
// and clears the arm (deliver).
func (a *Arms) handOff(id string, r *ledger.Record, arm *record.Arm, opts StartOptions) Act {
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
