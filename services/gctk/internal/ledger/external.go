package ledger

import "fmt"

// AddExternal makes x hold the bead id, by bd's cross-repository dependency, a
// blocks edge from id onto x's reference. bd writes the edge whatever the store
// x's project names holds, and judges it on each read ([External]). bd answers a
// repeat of the same edge with exit 0 and no second edge. An edge write that
// exits non-zero has failed.
func (l *Ledger) AddExternal(id string, x External) error {
	if out, err := l.store.AddEdge(id, x.Ref(), EdgeBlocks); err != nil {
		return landed(fmt.Sprintf("the edge from %s onto %s", id, x.Ref()), out, err)
	}
	return nil
}

// Config reads key from the store's config, empty when the config sets none. A
// read that fails returns its *ReadError.
func (l *Ledger) Config(key string) (string, error) { return l.store.Config(key) }

// SetConfig sets key to value in the store's config, as one `gc bd config set`,
// whose exit decides whether it landed.
func (l *Ledger) SetConfig(key, value string) error {
	if out, err := l.store.SetConfig(key, value); err != nil {
		return landed("the config write of "+key, out, err)
	}
	return nil
}

// Ship gives provides:<capability> to the one bead of the store that carries
// export:<capability>, as one `gc bd ship --force`, whose exit decides whether
// it landed. bd refuses it while no bead, or more than one, carries the export
// label, and exits 0 on a bead that carries the provides label already.
func (l *Ledger) Ship(capability string) error {
	if out, err := l.store.Ship(capability); err != nil {
		return landed("the ship of "+capability, out, err)
	}
	return nil
}
