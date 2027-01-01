package fake

import (
	"fmt"
	"slices"
	"strings"
)

// Config answers the value SetConfig gave key, empty for one it gave none, as
// bd answers a key the store's config does not set, unless ConfigErr fails the
// read.
func (s *Store) Config(key string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ConfigErr != nil {
		return "", s.ConfigErr
	}
	return s.config[strings.ToLower(key)], nil
}

// SetConfig sets key to value in the store's config and records the write as
// config-set, unless SetConfigErr fails it. bd's config keys are
// case-insensitive, so a key is kept lowercased.
func (s *Store) SetConfig(key, value string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.SetConfigErr != nil {
		return "", s.SetConfigErr
	}
	if s.config == nil {
		s.config = map[string]string{}
	}
	s.config[strings.ToLower(key)] = value
	s.wrote("config-set", key, []string{value})
	return "", nil
}

// Ship adds provides:<capability> to the one bead that carries
// export:<capability>, open or closed, as bd ship --force does, and records the
// write as ship on that bead. It refuses, writing nothing, when no bead or more
// than one carries the export label, as bd does, and exits 0 with nothing
// written on a bead that carries the provides label already. ShipErr fails it.
func (s *Store) Ship(capability string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ShipErr != nil {
		return "", s.ShipErr
	}
	export, provides := "export:"+capability, "provides:"+capability
	var found []string
	for id, b := range s.rows {
		if slices.Contains(b.Labels, export) {
			found = append(found, id)
		}
	}
	switch len(found) {
	case 0:
		return "", fmt.Errorf("fake store: no issue found with label '%s'", export)
	case 1:
	default:
		return "", fmt.Errorf("fake store: multiple issues found with label '%s'", export)
	}
	b := s.rows[found[0]]
	if slices.Contains(b.Labels, provides) {
		return `{"status":"already_shipped"}`, nil
	}
	b.Labels = append(slices.Clone(b.Labels), provides)
	s.rows[b.ID] = b
	s.wrote("ship", b.ID, []string{capability})
	return `{"status":"shipped"}`, nil
}
