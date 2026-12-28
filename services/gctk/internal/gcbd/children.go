package gcbd

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// beadID is the form of a bead id a query can hold: the characters an id bd
// mints carries, so no quote can end the query's literal.
var beadID = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// closedChildrenQuery is each closed bead with a parent-child edge onto one of
// the beads in the list it is given, with that bead. bd keeps a bead's edges in
// the table beside its row, dependencies for its issues table and
// wisp_dependencies for its wisps table, and an edge's far bead in one of three
// columns. The far bead is COALESCE of the three, as bd's listing reads it
// (DepTargetExpr in internal/storage/sqlbuild/sqlbuild.go, beads 581c4b783), so
// the query names the beads bd's --parent filter selects by their edge.
const closedChildrenQuery = "SELECT d.issue_id AS id, " +
	"COALESCE(d.depends_on_issue_id, d.depends_on_wisp_id, d.depends_on_external) AS parent " +
	"FROM dependencies d JOIN issues i ON i.id = d.issue_id " +
	"WHERE d.type = 'parent-child' AND i.status = 'closed' " +
	"AND COALESCE(d.depends_on_issue_id, d.depends_on_wisp_id, d.depends_on_external) IN (%[1]s) " +
	"UNION ALL SELECT d.issue_id AS id, " +
	"COALESCE(d.depends_on_issue_id, d.depends_on_wisp_id, d.depends_on_external) AS parent " +
	"FROM wisp_dependencies d JOIN wisps w ON w.id = d.issue_id " +
	"WHERE d.type = 'parent-child' AND w.status = 'closed' " +
	"AND COALESCE(d.depends_on_issue_id, d.depends_on_wisp_id, d.depends_on_external) IN (%[1]s)"

// ClosedChildIDs reads the id of each closed bead with a parent-child edge onto
// one of parents, by the parent its edge names, each parent's ids in id order.
// It reads every plane of the store, wisps among them, in one `gc bd sql` for
// every IDBatch parents. A parent with no closed bead under it is left out.
// bd's --parent listing also selects a bead whose id extends a parent's with a
// dot and that has no parent-child edge at all, and this read leaves that bead
// out. An id a query cannot hold, a read that fails and a row that does not
// read are each a *ReadError, never an empty answer.
func (c *Client) ClosedChildIDs(parents []string) (map[string][]string, error) {
	names := slices.Compact(slices.Sorted(slices.Values(parents)))
	out := map[string][]string{}
	for _, p := range names {
		if !beadID.MatchString(p) {
			return nil, &ReadError{Reason: fmt.Sprintf("the bead id %q carries a character the children query cannot hold", p)}
		}
	}
	for batch := range slices.Chunk(names, IDBatch) {
		quoted := make([]string, len(batch))
		for i, p := range batch {
			quoted[i] = "'" + p + "'"
		}
		raw, err := c.strictArray("bd", "sql", "--json", fmt.Sprintf(closedChildrenQuery, strings.Join(quoted, ",")))
		if err != nil {
			return nil, err
		}
		var rows []struct {
			ID     string  `json:"id"`
			Parent *string `json:"parent"`
		}
		if err := json.Unmarshal(raw, &rows); err != nil {
			return nil, &ReadError{Reason: "the children query's rows did not decode: " + err.Error()}
		}
		for _, r := range rows {
			if r.ID == "" || r.Parent == nil || !slices.Contains(batch, *r.Parent) {
				return nil, &ReadError{Reason: fmt.Sprintf("the children query answered a row that does not read: id %q, parent %s", r.ID, quotedOrNull(r.Parent))}
			}
			out[*r.Parent] = append(out[*r.Parent], r.ID)
		}
	}
	for p, ids := range out {
		out[p] = slices.Compact(slices.Sorted(slices.Values(ids)))
	}
	return out, nil
}

// quotedOrNull is s quoted, or null for none.
func quotedOrNull(s *string) string {
	if s == nil {
		return "null"
	}
	return fmt.Sprintf("%q", *s)
}
