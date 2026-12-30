package ledger

import "context"

// Opener opens a ledger over the store at db, a store's .beads directory,
// which its gc bd calls name by scope, the gc flag of the rig that keeps it
// (gascity.Rig.Scope), and whose every read ends when ctx does. A domain that
// walks every rig's store takes one, so its tests open each store over a fake.
type Opener func(ctx context.Context, db, scope string) (*Ledger, error)

// OpenStore is the Opener over the city's stores: the store adapter pinned to
// db, named by scope ([OpenScopeContext]).
func OpenStore(ctx context.Context, db, scope string) (*Ledger, error) {
	return OpenScopeContext(ctx, db, scope), nil
}
