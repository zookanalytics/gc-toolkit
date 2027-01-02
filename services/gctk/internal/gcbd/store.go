package gcbd

import "time"

// Store is the bead store as the ledger reaches it, and the seam the fake stands
// in at. *Client is the store the city runs, and gcbd/fake's Store is the one a
// domain's tests run on.
type Store interface {
	// Rows reads each bead named, with its own edges, from the store itself, so
	// the read sees a write just made. A read that fails returns a *ReadError,
	// and so does a bead named that it reads no row for, because the store's
	// reply cannot tell a bead it does not hold from one whose lookup failed.
	Rows(ids []string) ([]Bead, error)
	// Blocked reads the store's blocked set once, for Answer to judge beads
	// against. A read that fails returns a *ReadError.
	Blocked() (*BlockedSet, error)
	// Find reads the beads q selects, in the listing's shape: each row's own
	// edges name the far bead and the edge's type, whether or not the store
	// holds the far bead, and carry none of its fields. A bead q names that the
	// store does not hold is left out, since one list query answers for every
	// bead it names. A read that fails returns a *ReadError.
	Find(q Query) ([]Bead, error)
	// Ready reads the beads q selects that the store reports ready, in the
	// listing's shape. A read that fails returns a *ReadError.
	Ready(q ReadyQuery) ([]Bead, error)
	// LastWrites reads the newest write the store records under each actor
	// named, and leaves out an actor it records none by. A read that fails
	// returns a *ReadError.
	LastWrites(actors []string) (map[string]time.Time, error)
	// Dependents reads the beads that have an edge of type typ onto id. Each
	// row is the dependent's own fields with the edge's type, and carries none
	// of its own edges. A read that fails returns a *ReadError, and so does an
	// id the store does not hold.
	Dependents(id, typ string) ([]Bead, error)
	// DependentsOfEach reads, in one read, the beads that have an edge of type
	// typ onto any of ids, each row as Dependents gives it. An id the store
	// does not hold reads no rows when it is one of many. A read that fails
	// returns a *ReadError, and so does a lone id the store does not hold.
	DependentsOfEach(ids []string, typ string) ([]Bead, error)
	// ReadyIDs reads the id of every bead the store reports ready. A read that
	// fails returns a *ReadError.
	ReadyIDs() ([]string, error)
	// ReadComments reads the text of each comment on id's comment thread, in
	// the order the store keeps them. A read that fails returns a *ReadError,
	// and so does an id the store does not hold.
	ReadComments(id string) ([]string, error)
	// Update makes one `gc bd update` of id with args, returning its output.
	// An error is a write that did not land.
	Update(id string, args ...string) (string, error)
	// Comment makes one `gc bd comment` of id that adds text to the bead's
	// comment thread, which bd stamps with the actor the call runs as and the
	// time, returning its output. An error is a write that did not land.
	Comment(id, text string) (string, error)
	// AddEdge makes one `gc bd dep add` of an edge of type typ from id onto
	// target, returning its output. An error is a write that did not land.
	AddEdge(id, target, typ string) (string, error)
	// Unrelate makes one `gc bd dep unrelate` of id and other, which removes
	// the relates-to link between them in both directions, returning its
	// output. An error is a write that did not land.
	Unrelate(id, other string) (string, error)
	// ResolveGate makes one `gc bd gate resolve` of the gate id with reason,
	// returning its output. bd closes the gate with the reason, and exits 0
	// on a gate already closed without changing it, so its exit does not say
	// whose answer the gate holds. An error is a write that did not land.
	ResolveGate(id, reason string) (string, error)
	// Reopen makes one `gc bd reopen` of id with reason, returning its output:
	// bd clears the close and its reason, so what the bead blocked waits on it
	// again. An error is a write that did not land.
	Reopen(id, reason string) (string, error)
	// Create makes one `gc bd create` titled title with args, and returns the
	// new bead's id. An error may still have filed the bead: bd answers a
	// create whose commit result it lost with the same reply and exit as a
	// refusal, so the caller finds the bead before it files again.
	Create(title string, args ...string) (string, error)
	// CreateGate makes one `gc bd gate create` of a gate of type typ, titled
	// title, whose await id is awaitID and which blocks the bead blocks, and
	// returns the gate's id. On a Dolt server bd files the gate, then writes
	// the blocked bead's edge onto it, then commits, so a create that stops
	// between the two leaves a gate that nothing waits on. An error may still
	// have filed the gate, as Create's may.
	CreateGate(typ, awaitID, blocks, title string) (string, error)
	// Prefix reads the id prefix the store gives a bead it files. A read that
	// fails or names none returns a *ReadError.
	Prefix() (string, error)
	// Config reads the value the store's config gives key, empty when it gives
	// none. A read that fails returns a *ReadError.
	Config(key string) (string, error)
	// SetConfig makes one `gc bd config set` of key to value, returning its
	// output. An error is a write that did not land.
	SetConfig(key, value string) (string, error)
	// Ship makes one `gc bd ship <capability> --force`, which adds
	// provides:<capability> to the one bead that carries export:<capability>,
	// open or closed, returning its output. An error is a write that did not
	// land.
	Ship(capability string) (string, error)
}

var _ Store = (*Client)(nil)
