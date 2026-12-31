package scenario

import "sort"

// Scanner is an established secret scanner: gitleaks, through its adapter.
type Scanner interface {
	// Scan returns each secret a file under dir holds, the file named relative
	// to dir. A finding names its rule and never the secret.
	Scan(dir string) ([]Secret, error)
}

// secretsOf returns each secret the scenario's files hold, by file and line.
func secretsOf(sc Scanner, s *Scenario) ([]Secret, error) {
	found, err := sc.Scan(s.Dir)
	if err != nil {
		return nil, &SourceError{Source: "the secret scan of " + s.Name, Err: err}
	}
	sort.Slice(found, func(i, j int) bool {
		if found[i].File != found[j].File {
			return found[i].File < found[j].File
		}
		return found[i].Line < found[j].Line
	})
	return found, nil
}
