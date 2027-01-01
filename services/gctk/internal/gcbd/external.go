package gcbd

import (
	"bytes"
	"encoding/json"
	"strings"
)

// External is bd's cross-repository dependency: a blocks edge onto the
// reference external:<project>:<capability>, which holds its bead until a bead
// labeled provides:<capability> has closed in the store the project's
// external_projects entry names (beads' docs/core-concepts/dependencies.md,
// "Cross-Repo Dependencies"). bd resolves it whenever it reads, with no sweep:
// while it is unmet, bd ready leaves the bead out, bd blocked lists it with the
// reference among its blockers, and bd refuses the bead's claim and its close.
// A project the store's config does not name, or a store that does not answer,
// leaves it unmet (externaldeps.Store in beads v1.4.2's
// internal/storage/externaldeps). bd stores no blocked mark for it, and a show
// row leaves the edge out while a list row carries it.
type External struct {
	Project    string
	Capability string
}

// externalPrefix opens every reference bd reads as a cross-repository
// dependency, a malformed one included, which bd leaves unmet.
const externalPrefix = "external:"

// IsExternal reports whether id is a cross-repository dependency's reference,
// as bd tells one (isExternalReference in internal/storage/externaldeps).
func IsExternal(id string) bool { return strings.HasPrefix(id, externalPrefix) }

// ParseExternal reads a reference as bd parses it (parseReference in
// internal/storage/externaldeps), and reports false for one bd leaves unmet as
// malformed: a project or a capability that is empty.
func ParseExternal(id string) (External, bool) {
	if !IsExternal(id) {
		return External{}, false
	}
	parts := strings.SplitN(id, ":", 3)
	if len(parts) != 3 || parts[1] == "" || parts[2] == "" {
		return External{}, false
	}
	return External{Project: parts[1], Capability: parts[2]}, true
}

// Ref is the reference a dependency onto e names.
func (e External) Ref() string { return externalPrefix + e.Project + ":" + e.Capability }

// ProvidesLabel is the label that meets a dependency on e once the bead that
// carries it closes. bd reserves it for bd ship, which refuses a label add of
// it.
func (e External) ProvidesLabel() string { return "provides:" + e.Capability }

// ExportLabel is the label bd ship finds the capability's bead by: it adds
// provides:<capability> to the one bead that carries export:<capability>.
func (e External) ExportLabel() string { return "export:" + e.Capability }

// Lists reports whether the blocked listing names blocker as holding id.
func (s *BlockedSet) Lists(id, blocker string) bool {
	for _, b := range s.listed[id] {
		if b == blocker {
			return true
		}
	}
	return false
}

// Config reads key with `gc bd config get <key> --json` from the store the
// client reads. bd answers a key the store's config does not set with an empty
// value and exit 0. A read that fails or does not decode returns a *ReadError.
func (c *Client) Config(key string) (string, error) {
	var stderr bytes.Buffer
	cmd := c.command("bd", "config", "get", key, "--json")
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", &ReadError{Reason: "gc bd config get " + key + " did not read: " + failure(out, stderr.String())}
	}
	var setting struct {
		Value *string `json:"value"`
	}
	if err := json.Unmarshal(Scrub(out), &setting); err != nil || setting.Value == nil {
		return "", &ReadError{Reason: "gc bd config get " + key + " did not answer a value"}
	}
	return *setting.Value, nil
}

// SetConfig runs one `gc bd config set <key> <value>`, returning its combined
// output. bd writes a key it keeps in the config file, such as an
// external_projects entry, into the config.yaml of the store the client reads,
// leaving its other keys as they are.
func (c *Client) SetConfig(key, value string) (string, error) {
	out, err := c.command("bd", "config", "set", key, value).CombinedOutput()
	return strings.TrimRight(string(out), "\n"), err
}

// Ship runs one `gc bd ship <capability> --force --json`, returning its
// combined output. bd refuses it when no bead, or more than one, carries
// export:<capability>, and exits 0 on a bead that carries
// provides:<capability> already (runShip in beads v1.4.2's cmd/bd/ship.go).
func (c *Client) Ship(capability string) (string, error) {
	out, err := c.command("bd", "ship", capability, "--force", "--json").CombinedOutput()
	return strings.TrimRight(string(out), "\n"), err
}
