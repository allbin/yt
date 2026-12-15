package youtrack

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"sync"
)

// membershipConcurrency bounds how many sprint-issue lookups run in parallel
// when deriving an issue's board membership.
const membershipConcurrency = 8

// ListSprintIssues returns the readable IDs of the issues on a board's sprint.
func (c *Client) ListSprintIssues(agileID, sprintID string) ([]string, error) {
	path := fmt.Sprintf("/api/agiles/%s/sprints/%s/issues",
		url.PathEscape(agileID), url.PathEscape(sprintID))
	params := url.Values{"fields": {"idReadable"}, "$top": {"500"}}

	data, err := c.get(path, params)
	if err != nil {
		return nil, fmt.Errorf("list sprint issues: %w", err)
	}

	var refs []struct {
		IDReadable string `json:"idReadable"`
	}
	if err := json.Unmarshal(data, &refs); err != nil {
		return nil, fmt.Errorf("parse sprint issues: %w", err)
	}

	ids := make([]string, 0, len(refs))
	for _, r := range refs {
		if r.IDReadable != "" {
			ids = append(ids, r.IDReadable)
		}
	}
	return ids, nil
}

// AddIssueToSprint places an issue on a board's sprint. Adding an issue that is
// already on the sprint is a no-op on the server side.
func (c *Client) AddIssueToSprint(agileID, sprintID, idReadable string) error {
	path := fmt.Sprintf("/api/agiles/%s/sprints/%s/issues",
		url.PathEscape(agileID), url.PathEscape(sprintID))
	body := struct {
		IDReadable string `json:"idReadable"`
	}{IDReadable: idReadable}
	if err := c.post(path, body); err != nil {
		return fmt.Errorf("add %s to sprint: %w", idReadable, err)
	}
	return nil
}

// RemoveIssueFromSprint removes an issue from a board's sprint. issueID may be
// readable (KOM-29): the endpoint takes only the database id (2-9011) and
// answers a readable one with "Entity with id KOM-29 not found", so it is
// looked up first.
func (c *Client) RemoveIssueFromSprint(agileID, sprintID, issueID string) error {
	dbID, err := c.issueDatabaseID(issueID)
	if err != nil {
		return fmt.Errorf("remove %s from sprint: %w", issueID, err)
	}
	path := fmt.Sprintf("/api/agiles/%s/sprints/%s/issues/%s",
		url.PathEscape(agileID), url.PathEscape(sprintID), url.PathEscape(dbID))
	if err := c.delete(path); err != nil {
		return fmt.Errorf("remove %s from sprint: %w", issueID, err)
	}
	return nil
}

// sprintScan is one board/sprint to check for an issue. On a sprintless
// board the sprint is the implicit one and is not reported.
type sprintScan struct {
	board, kind, sprint string
	agileID, sprintID   string
	sprintless          bool
}

func scansOf(b *Agile) []sprintScan {
	var scans []sprintScan
	for _, s := range b.SprintList() {
		scans = append(scans, sprintScan{b.Name, b.Kind(), s.Name, b.ID, s.ID, b.Sprintless()})
	}
	return scans
}

// IssueBoards derives which boards an issue is on, whatever their kind: it
// lists boards whose projects include the issue's project, then scans those
// boards' sprints for the issue. A sprintless board's implicit sprint holds
// everything its query, projects or manual adds put on it. The returned
// memberships preserve board/sprint order. Returns an empty slice when the
// issue is on no scanned board.
func (c *Client) IssueBoards(issueID string) ([]BoardMembership, error) {
	boards, err := c.ListBoards()
	if err != nil {
		return nil, err
	}

	prefix := projectPrefix(issueID)
	var scans []sprintScan
	for i := range boards {
		b := &boards[i]
		if prefix != "" && !b.HasProject(prefix) {
			continue
		}
		scans = append(scans, scansOf(b)...)
	}
	if len(scans) == 0 {
		return nil, nil
	}

	sprintIDs, err := c.scanSprints(scans)
	if err != nil {
		return nil, err
	}

	var out []BoardMembership
	for i, s := range scans {
		if containsFold(sprintIDs[i], issueID) {
			m := BoardMembership{Board: s.board, Kind: s.kind}
			if !s.sprintless {
				m.Sprint = s.sprint
			}
			out = append(out, m)
		}
	}
	return out, nil
}

// BoardIssues returns the readable IDs of the issues on any of a board's
// sprints, deduplicated, in first-seen sprint order.
func (c *Client) BoardIssues(board *Agile) ([]string, error) {
	scans := scansOf(board)
	sprintIDs, err := c.scanSprints(scans)
	if err != nil {
		return nil, err
	}

	seen := map[string]bool{}
	var out []string
	for _, ids := range sprintIDs {
		for _, id := range ids {
			if !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	return out, nil
}

// scanSprints lists each scan's sprint issues concurrently (bounded), so
// latency is roughly one round-trip regardless of sprint count. Results are
// indexed like scans.
func (c *Client) scanSprints(scans []sprintScan) ([][]string, error) {
	ids := make([][]string, len(scans))
	errs := make([]error, len(scans))
	sem := make(chan struct{}, membershipConcurrency)
	var wg sync.WaitGroup
	for i := range scans {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			ids[i], errs[i] = c.ListSprintIssues(scans[i].agileID, scans[i].sprintID)
		}(i)
	}
	wg.Wait()

	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}
	return ids, nil
}

// projectPrefix extracts the project short name from a readable issue ID, e.g.
// "AX-812" -> "AX". Returns "" when the ID has no separator.
func projectPrefix(issueID string) string {
	if i := strings.LastIndex(issueID, "-"); i > 0 {
		return issueID[:i]
	}
	return ""
}

func containsFold(ids []string, target string) bool {
	for _, id := range ids {
		if strings.EqualFold(id, target) {
			return true
		}
	}
	return false
}
