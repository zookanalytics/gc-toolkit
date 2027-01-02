package town

import (
	"archive/tar"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/git"
)

// configRefused is a commit whose city config does not load, with what the
// check said.
type configRefused struct{ said string }

func (e *configRefused) Error() string { return "the config does not load: " + e.said }

// checkConfig loads the city's config as it would stand with commit in the
// root, on a copy of the city, before the root moves: the controller keeps its
// old config when a reload fails, but a command that loads the config from the
// root meets a file that does not load. The copy holds the commit's tree,
// links to the root's top-level entries the tree does not hold, such as the
// rig checkouts, and a copy of .gc/site.toml, as the checkout reconcile builds
// one for a rig's incoming tree (assets/scripts/reconcile-rig-checkouts.sh).
// A config that does not load is a *configRefused, whether or not the root's
// own loads, and a check that could not run is any other error.
func (l *Landing) checkConfig(root, commit string) error {
	dir, err := os.MkdirTemp("", "town-config-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	city := filepath.Join(dir, "city")
	if err := copyCity(root, commit, city); err != nil {
		return fmt.Errorf("the copy of the city with %s was not made, so its config was not checked: %w", commit, err)
	}
	res := l.Config.ValidateConfig(city)
	if res.Err != nil || res.Code < 0 {
		return fmt.Errorf("the config check of %s did not run: %s", commit, res.Failure())
	}
	if res.Code != 0 {
		var said []string
		for _, line := range strings.Split(strings.TrimSpace(res.Output), "\n") {
			if line = strings.TrimSpace(line); line != "" && !strings.Contains(line, ": warning: ") {
				said = append(said, line)
			}
		}
		if len(said) == 0 {
			said = []string{fmt.Sprintf("gc config show --validate exited %d", res.Code)}
		}
		return &configRefused{said: strings.Join(said, "; ")}
	}
	return nil
}

// copyCity writes commit's tree into city, links each top-level entry of the
// root the tree does not hold but its .git and .gc, and copies the root's
// .gc/site.toml.
func copyCity(root, commit, city string) error {
	if err := os.MkdirAll(filepath.Join(city, ".gc"), 0o755); err != nil {
		return err
	}
	archive, err := git.Output(root, "archive", "--format=tar", commit)
	if err != nil {
		return err
	}
	if err := untar(strings.NewReader(archive), city); err != nil {
		return err
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	for _, e := range entries {
		name := e.Name()
		if name == ".git" || name == ".gc" {
			continue
		}
		if _, err := os.Lstat(filepath.Join(city, name)); err == nil {
			continue
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err := os.Symlink(filepath.Join(root, name), filepath.Join(city, name)); err != nil {
			return err
		}
	}
	site, err := os.ReadFile(filepath.Join(root, ".gc", "site.toml"))
	switch {
	case errors.Is(err, os.ErrNotExist):
		return nil
	case err != nil:
		return err
	}
	return os.WriteFile(filepath.Join(city, ".gc", "site.toml"), site, 0o644)
}

// untar writes a tar stream git archive made into dir.
func untar(r io.Reader, dir string) error {
	t := tar.NewReader(r)
	for {
		h, err := t.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		name := filepath.Clean(h.Name)
		if name == "." || strings.HasPrefix(name, "..") || filepath.IsAbs(name) {
			continue
		}
		path := filepath.Join(dir, name)
		switch h.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(path, 0o755); err != nil {
				return err
			}
		case tar.TypeSymlink:
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return err
			}
			if err := os.Symlink(h.Linkname, path); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return err
			}
			f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(h.Mode)&0o777)
			if err != nil {
				return err
			}
			if _, err := io.Copy(f, t); err != nil {
				_ = f.Close()
				return err
			}
			if err := f.Close(); err != nil {
				return err
			}
		}
	}
}
