package youtrack

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestListSprintIssues(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/agiles/A1/sprints/S1/issues" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("$top") != "500" {
			t.Errorf("$top = %q, want 500", r.URL.Query().Get("$top"))
		}
		if err := json.NewEncoder(w).Encode([]map[string]string{
			{"idReadable": "AX-1"},
			{"idReadable": "AX-2"},
		}); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()

	client := NewClient(srv.URL, "token")
	ids, err := client.ListSprintIssues("A1", "S1")
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 2 || ids[0] != "AX-1" || ids[1] != "AX-2" {
		t.Errorf("ids = %v, want [AX-1 AX-2]", ids)
	}
}

func TestAddIssueToSprint(t *testing.T) {
	var gotPath, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := NewClient(srv.URL, "token")
	if err := client.AddIssueToSprint("A1", "S1", "AX-812"); err != nil {
		t.Fatal(err)
	}
	if gotPath != "/api/agiles/A1/sprints/S1/issues" {
		t.Errorf("path = %q", gotPath)
	}
	if !strings.Contains(gotBody, `"idReadable":"AX-812"`) {
		t.Errorf("body = %q, want idReadable AX-812", gotBody)
	}
}

// The sprint-issue endpoint takes only the database id; a readable one is
// answered with 404 "Entity with id KOM-29 not found".
func TestRemoveIssueFromSprint(t *testing.T) {
	var deleted string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/issues/KOM-29":
			_, _ = io.WriteString(w, `{"id":"2-9011"}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/api/agiles/A1/sprints/S1/issues/2-9011":
			deleted = r.URL.Path
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"error":"Not Found","error_description":"Entity with id KOM-29 not found"}`)
		}
	}))
	defer srv.Close()

	client := NewClient(srv.URL, "token")
	if err := client.RemoveIssueFromSprint("A1", "S1", "KOM-29"); err != nil {
		t.Fatal(err)
	}
	if deleted == "" {
		t.Error("no DELETE by database id")
	}
}

func TestIssueBoards(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/agiles":
			// Two boards: AllTix (project AX) and Other (project OT).
			if err := json.NewEncoder(w).Encode([]Agile{
				{
					ID:            "A1",
					Name:          "AllTix",
					Projects:      []Project{{ShortName: "AX"}},
					CurrentSprint: &Sprint{ID: "S2", Name: "2025-06"},
					Sprints:       []Sprint{{ID: "S1", Name: "2025-05"}, {ID: "S2", Name: "2025-06"}},
				},
				{
					ID:       "A2",
					Name:     "Other",
					Projects: []Project{{ShortName: "OT"}},
					Sprints:  []Sprint{{ID: "S9", Name: "x"}},
				},
				{
					// Sprintless, query-based: its one implicit sprint holds the matches.
					ID:              "A3",
					Name:            "AllTix Webticket",
					Projects:        []Project{{ShortName: "AX"}},
					CurrentSprint:   &Sprint{ID: "S0", Name: "First sprint"},
					SprintsSettings: &SprintsSettings{DisableSprints: true, ExplicitQuery: "Subsystem: Webticket"},
				},
			}); err != nil {
				t.Error(err)
			}
		case strings.HasPrefix(r.URL.Path, "/api/agiles/A1/sprints/S1/"):
			writeIDs(t, w, "AX-1")
		case strings.HasPrefix(r.URL.Path, "/api/agiles/A1/sprints/S2/"):
			writeIDs(t, w, "AX-812", "AX-3")
		case strings.HasPrefix(r.URL.Path, "/api/agiles/A3/sprints/S0/"):
			writeIDs(t, w, "AX-812")
		default:
			t.Errorf("unexpected path %q (Other board should be filtered out by project)", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := NewClient(srv.URL, "token")
	boards, err := client.IssueBoards("AX-812")
	if err != nil {
		t.Fatal(err)
	}
	if len(boards) != 2 {
		t.Fatalf("memberships = %v, want 2", boards)
	}
	if boards[0].Board != "AllTix" || boards[0].Sprint != "2025-06" || boards[0].Kind != BoardSprints {
		t.Errorf("membership = %+v, want AllTix/2025-06 (sprints)", boards[0])
	}
	// The sprintless board reports its kind and no sprint.
	if boards[1].Board != "AllTix Webticket" || boards[1].Sprint != "" || boards[1].Kind != BoardQuery {
		t.Errorf("membership = %+v, want AllTix Webticket (query, no sprint)", boards[1])
	}
}

func TestIssueBoardsPropagatesSprintError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/agiles":
			if err := json.NewEncoder(w).Encode([]Agile{{
				ID:       "A1",
				Name:     "AllTix",
				Projects: []Project{{ShortName: "AX"}},
				Sprints:  []Sprint{{ID: "S1", Name: "a"}, {ID: "S2", Name: "b"}},
			}}); err != nil {
				t.Error(err)
			}
		case strings.HasPrefix(r.URL.Path, "/api/agiles/A1/sprints/S2/"):
			w.WriteHeader(http.StatusInternalServerError)
		default:
			writeIDs(t, w, "AX-1")
		}
	}))
	defer srv.Close()

	client := NewClient(srv.URL, "token")
	if _, err := client.IssueBoards("AX-812"); err == nil {
		t.Fatal("expected error to propagate from a failing sprint scan")
	}
}

func writeIDs(t *testing.T, w http.ResponseWriter, ids ...string) {
	t.Helper()
	refs := make([]map[string]string, len(ids))
	for i, id := range ids {
		refs[i] = map[string]string{"idReadable": id}
	}
	if err := json.NewEncoder(w).Encode(refs); err != nil {
		t.Error(err)
	}
}

func TestProjectPrefix(t *testing.T) {
	tests := map[string]string{
		"AX-812":    "AX",
		"PROJ-1":    "PROJ",
		"FOO-BAR-9": "FOO-BAR",
		"nodelim":   "",
		"-5":        "",
	}
	for in, want := range tests {
		if got := projectPrefix(in); got != want {
			t.Errorf("projectPrefix(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestBoardIssues(t *testing.T) {
	sprintIssues := map[string][]string{
		"/api/agiles/A1/sprints/S1/issues": {"AX-1", "AX-2"},
		"/api/agiles/A1/sprints/S2/issues": {"AX-2", "AX-3"},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ids, ok := sprintIssues[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		refs := make([]map[string]string, len(ids))
		for i, id := range ids {
			refs[i] = map[string]string{"idReadable": id}
		}
		if err := json.NewEncoder(w).Encode(refs); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()

	board := &Agile{ID: "A1", Name: "AllTix", Sprints: []Sprint{{ID: "S1"}, {ID: "S2"}}}
	ids, err := NewClient(srv.URL, "token").BoardIssues(board)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(ids, ",") != "AX-1,AX-2,AX-3" {
		t.Errorf("ids = %v, want AX-1,AX-2,AX-3 deduplicated", ids)
	}
}

func TestBoardIssuesSprintError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()

	board := &Agile{ID: "A1", Sprints: []Sprint{{ID: "S1"}}}
	if _, err := NewClient(srv.URL, "token").BoardIssues(board); err == nil {
		t.Error("want error when a sprint lookup fails")
	}
}
