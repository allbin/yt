package cmd

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/allbin/yt/internal/youtrack"
	"github.com/allbin/yt/internal/ywebsocket/ywstest"
	y "github.com/skyterra/y-crdt"
)

// fakeWhiteboards mimics /api/planningCanvases for one board, 579-1 "Plan",
// in the API's own shapes: cards with nodeType, ticket and label; links with
// type, linkPrototype and source/target cards. Like the real server it
// accepts a second card for an issue already on the board and a second arrow
// between the same cards. live is the web app's live copy of the board, built
// before the test adds its cards.
type fakeWhiteboards struct {
	t          *testing.T
	failLinks  bool // POST of an arrow fails
	failTicket bool // no ticket for the live copy
	omitLinks  bool // the board comes back without its links
	live       *ywstest.Server
	cards     []map[string]any
	links     []map[string]any
	updates   []map[string]any // bodies POSTed to a card
	nextID    int
}

func newFakeWhiteboards(t *testing.T) (*fakeWhiteboards, youtrack.API) {
	t.Helper()
	f := &fakeWhiteboards{t: t, nextID: 100, live: ywstest.New()}
	srv := httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(srv.Close)
	return f, youtrack.NewClient(srv.URL, "token")
}

func (f *fakeWhiteboards) id() string {
	f.nextID++
	return fmt.Sprintf("576-%d", f.nextID)
}

func (f *fakeWhiteboards) addNote(text string, x, y float64) string {
	id := f.id()
	f.cards = append(f.cards, map[string]any{"id": id, "nodeType": map[string]any{"id": "CardNode"}, "label": text, "x": x, "y": y})
	return id
}

func (f *fakeWhiteboards) addIssue(issue string, x, y float64) string {
	id := f.id()
	f.cards = append(f.cards, map[string]any{"id": id, "nodeType": map[string]any{"id": "TicketNode"},
		"ticket": map[string]any{"idReadable": issue, "summary": "Summary of " + issue}, "x": x, "y": y})
	return id
}

func (f *fakeWhiteboards) addLink(from, to, kind, linkType string) string {
	id := "580-" + f.id()
	l := map[string]any{"id": id, "type": map[string]any{"id": kind},
		"sourceCard": map[string]any{"id": from}, "targetCard": map[string]any{"id": to}}
	if linkType != "" {
		l["linkPrototype"] = map[string]any{"name": linkType, "sourceToTarget": "is required for"}
	}
	f.links = append(f.links, l)
	return id
}

func (f *fakeWhiteboards) serve(w http.ResponseWriter, r *http.Request) {
	const board = "/api/planningCanvases/579-1"
	path := r.URL.Path
	switch {
	case path == "/api/wsTickets/newTicket" && f.failTicket:
		w.WriteHeader(http.StatusForbidden)
	case path == "/api/wsTickets/newTicket":
		f.write(w, map[string]any{"ticket": "t-1"})
	case path == "/ws/planningCanvases/579-1" && r.URL.Query().Get("ticket") == "t-1":
		f.live.ServeHTTP(w, r)
	case r.Method == http.MethodGet && path == "/api/planningCanvases":
		f.write(w, []map[string]any{{"id": "579-1", "name": "Plan"}, {"id": "579-2", "name": "Retro"}})
	case r.Method == http.MethodGet && path == board:
		// Like the server, an empty board has empty lists, not null.
		board := map[string]any{"id": "579-1", "name": "Plan", "cards": f.cards, "links": f.links}
		for _, k := range []string{"cards", "links"} {
			if board[k].([]map[string]any) == nil {
				board[k] = []map[string]any{}
			}
		}
		if f.omitLinks {
			delete(board, "links")
		}
		f.write(w, board)
	case r.Method == http.MethodPost && path == board+"/cards":
		var body map[string]any
		f.decode(r, &body)
		body["id"] = f.id()
		if t, ok := body["ticket"].(map[string]any); ok {
			t["summary"] = "Summary of " + t["idReadable"].(string)
		}
		f.cards = append(f.cards, body)
		f.write(w, body)
	case r.Method == http.MethodPost && strings.HasPrefix(path, board+"/cards/"):
		var body map[string]any
		f.decode(r, &body)
		f.updates = append(f.updates, body)
		for _, c := range f.cards {
			if c["id"] == strings.TrimPrefix(path, board+"/cards/") {
				maps.Copy(c, body)
			}
		}
	case r.Method == http.MethodDelete && strings.HasPrefix(path, board+"/cards/"):
		id := strings.TrimPrefix(path, board+"/cards/")
		f.cards = deleteByID(f.cards, id)
		var kept []map[string]any
		for _, l := range f.links {
			if l["sourceCard"].(map[string]any)["id"] != id && l["targetCard"].(map[string]any)["id"] != id {
				kept = append(kept, l)
			}
		}
		f.links = kept
	case r.Method == http.MethodPost && path == board+"/links" && f.failLinks:
		w.WriteHeader(http.StatusInternalServerError)
	case r.Method == http.MethodPost && path == board+"/links":
		var body map[string]any
		f.decode(r, &body)
		body["id"] = "580-" + f.id()
		f.links = append(f.links, body)
		f.write(w, body)
	case r.Method == http.MethodDelete && strings.HasPrefix(path, board+"/links/"):
		f.links = deleteByID(f.links, strings.TrimPrefix(path, board+"/links/"))
	default:
		f.t.Errorf("unexpected request %s %s", r.Method, path)
		w.WriteHeader(http.StatusNotFound)
	}
}

func deleteByID(items []map[string]any, id string) []map[string]any {
	var kept []map[string]any
	for _, it := range items {
		if it["id"] != id {
			kept = append(kept, it)
		}
	}
	return kept
}

func (f *fakeWhiteboards) decode(r *http.Request, v any) {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fakeWhiteboards) write(w http.ResponseWriter, v any) {
	if err := json.NewEncoder(w).Encode(v); err != nil {
		f.t.Fatal(err)
	}
}

func TestWhiteboardAddFromPlacesRightAndConnects(t *testing.T) {
	f, api := newFakeWhiteboards(t)
	start := f.addNote("Ship the API", 0, 0)
	run := setupTest(t, api)

	if _, err := run("wb", "add", "plan", "--issue", "ax-1", "--issue", "AX-2", "--from", "ship"); err != nil {
		t.Fatal(err)
	}

	added := f.cards[1:]
	if len(added) != 2 || len(f.links) != 2 {
		t.Fatalf("added %d cards and %d arrows, want 2 and 2", len(added), len(f.links))
	}
	first, second := added[0], added[1]
	if first["ticket"].(map[string]any)["idReadable"] != "AX-1" {
		t.Errorf("first card = %v, want issue AX-1", first["ticket"])
	}
	// Both sit right of the start card, the second below the first.
	if first["x"].(float64) <= 240 || second["x"] != first["x"] || second["y"].(float64) <= first["y"].(float64) {
		t.Errorf("placed at %v,%v and %v,%v; want a column right of the start card", first["x"], first["y"], second["x"], second["y"])
	}
	for i, l := range f.links {
		if l["sourceCard"].(map[string]any)["id"] != start || l["targetCard"].(map[string]any)["id"] != added[i]["id"] {
			t.Errorf("arrow %d = %v, want from %s to %s", i, l, start, added[i]["id"])
		}
	}
}

func TestWhiteboardAddRefusesIssueOnBoard(t *testing.T) {
	f, api := newFakeWhiteboards(t)
	f.addIssue("AX-1", 0, 0)
	run := setupTest(t, api)

	_, err := run("wb", "add", "579-1", "--issue", "AX-2", "--issue", "ax-1")
	if err == nil || !strings.Contains(err.Error(), "already on Plan") {
		t.Errorf("err = %v, want AX-1 refused as already on the board", err)
	}
	if len(f.cards) != 1 {
		t.Errorf("board has %d cards, want nothing added", len(f.cards))
	}
}

func TestWhiteboardConnectRefusesSecondArrow(t *testing.T) {
	f, api := newFakeWhiteboards(t)
	a, b := f.addNote("A", 0, 0), f.addNote("B", 400, 0)
	f.addLink(b, a, "ONE_WAY", "")
	run := setupTest(t, api)

	if _, err := run("wb", "connect", "Plan", "A", "B"); err == nil || !strings.Contains(err.Error(), "already connected") {
		t.Errorf("err = %v, want refused", err)
	}
	if len(f.links) != 1 {
		t.Errorf("%d arrows, want 1", len(f.links))
	}
}

func TestWhiteboardDisconnectLeavesIssueLink(t *testing.T) {
	tests := []struct {
		name, linkType, wantErr string
	}{
		{"named link", "Depend", `yt unlink AX-1 "is required for" AX-2`},
		// No name read back: still an issue link by its type, never deleted.
		{"unnamed link", "", "is an issue link"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, api := newFakeWhiteboards(t)
			a, b := f.addIssue("AX-1", 0, 0), f.addIssue("AX-2", 500, 0)
			f.addLink(a, b, "PROTOTYPED", tt.linkType)
			if tt.linkType == "" {
				delete(f.links[0], "linkPrototype")
			}
			run := setupTest(t, api)

			_, err := run("wb", "disconnect", "Plan", "AX-1", "AX-2")
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("err = %v, want %q", err, tt.wantErr)
			}
			if len(f.links) != 1 {
				t.Errorf("%d arrows, want the issue link kept", len(f.links))
			}
		})
	}
}

func TestWhiteboardAddReportsCardWhenArrowFails(t *testing.T) {
	f, api := newFakeWhiteboards(t)
	f.addNote("Start", 0, 0)
	f.failLinks = true
	run := setupTest(t, api)

	_, err := run("wb", "add", "Plan", "Next", "--from", "Start", "--json")
	if err == nil || !strings.Contains(err.Error(), `added 576-102 "Next"`) || !strings.Contains(err.Error(), "yt wb connect") {
		t.Errorf("err = %v, want the added card named with how to connect it", err)
	}
}

func TestWhiteboardAddRefusesEmptyFrom(t *testing.T) {
	f, api := newFakeWhiteboards(t)
	f.addNote("Start", 0, 0)
	run := setupTest(t, api)

	if _, err := run("wb", "add", "Plan", "Next", "--from", ""); err == nil || !strings.Contains(err.Error(), "--from is empty") {
		t.Errorf("err = %v, want empty --from refused", err)
	}
	if len(f.cards) != 1 {
		t.Errorf("%d cards, want nothing added", len(f.cards))
	}
}

func TestWhiteboardViewNamesArrowEnds(t *testing.T) {
	f, api := newFakeWhiteboards(t)
	a, b := f.addNote("Ship the API", 0, 0), f.addIssue("AX-2", 400, 0)
	f.addLink(a, b, "TWO_WAY", "")
	run := setupTest(t, api)

	out, err := run("wb", "Plan")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"AX-2 Summary of AX-2", "Ship the API <-> AX-2"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}

func TestWhiteboardViewShowsColour(t *testing.T) {
	f, api := newFakeWhiteboards(t)
	f.addNote("API", 0, 0)
	f.cards[0]["colorId"] = "29"
	run := setupTest(t, api)

	out, err := run("wb", "Plan")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "[blue]") {
		t.Errorf("output lacks the card's colour:\n%s", out)
	}
	out, err = run("wb", "Plan", "--json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"color": "blue"`) {
		t.Errorf("JSON lacks the card's colour:\n%s", out)
	}
}

func TestWhiteboardAddSetsColour(t *testing.T) {
	f, api := newFakeWhiteboards(t)
	run := setupTest(t, api)

	if _, err := run("wb", "add", "Plan", "API", "--color", "Light-Blue"); err != nil {
		t.Fatal(err)
	}
	if got := f.cards[0]["colorId"]; got != "25" {
		t.Errorf("colorId = %v, want 25 (light-blue)", got)
	}
}

func TestWhiteboardEditColour(t *testing.T) {
	tests := []struct {
		color string
		want  any
	}{
		{"dark-blue", "4"},
		{"", nil}, // removes it
	}
	for _, tt := range tests {
		t.Run(tt.color, func(t *testing.T) {
			f, api := newFakeWhiteboards(t)
			f.addNote("API", 0, 0)
			run := setupTest(t, api)

			if _, err := run("wb", "edit", "Plan", "API", "--color", tt.color); err != nil {
				t.Fatal(err)
			}
			if len(f.updates) != 1 {
				t.Fatalf("%d updates, want 1", len(f.updates))
			}
			got, ok := f.updates[0]["colorId"]
			if !ok || got != tt.want {
				t.Errorf("colorId = %v (sent: %v), want %v", got, ok, tt.want)
			}
		})
	}
}

func TestWhiteboardAddRefusesUnknownColour(t *testing.T) {
	f, api := newFakeWhiteboards(t)
	run := setupTest(t, api)

	_, err := run("wb", "add", "Plan", "API", "--color", "purple")
	if err == nil || !strings.Contains(err.Error(), "allowed: light-gray") {
		t.Errorf("err = %v, want the colours listed", err)
	}
	if len(f.cards) != 0 {
		t.Errorf("%d cards, want nothing added", len(f.cards))
	}
}

// liveNode returns card id's fields in the live copy, or nil when it has none.
func (f *fakeWhiteboards) liveNode(id string) map[string]any {
	var fields map[string]any
	f.live.Do(func(doc *y.Doc) {
		if node, ok := doc.GetMap("nodes").(*y.YMap).Get(id).(*y.YMap); ok {
			fields = node.ToJson().(map[string]any)
		}
	})
	return fields
}

func (f *fakeWhiteboards) liveEdges() []string {
	var keys []string
	f.live.Do(func(doc *y.Doc) { keys = doc.GetMap("edges").(*y.YMap).Keys() })
	return keys
}

func TestWhiteboardChangesReachLiveCopy(t *testing.T) {
	f, api := newFakeWhiteboards(t)
	f.addNote("Start", 0, 0)
	run := setupTest(t, api)

	if _, err := run("wb", "add", "Plan", "Next", "--from", "Start"); err != nil {
		t.Fatal(err)
	}
	next := f.cards[1]["id"].(string)
	if got := f.liveNode(next); got == nil || got["label"] != "Next" || got["type"] != "CardNode" {
		t.Errorf("live copy has %s = %v, want the new card", next, got)
	}
	if got := f.liveEdges(); len(got) != 1 || got[0] != f.links[0]["id"] {
		t.Errorf("live copy has arrows %v, want %v", got, f.links[0]["id"])
	}

	if _, err := run("wb", "edit", "Plan", "Next", "--color", "blue", "--at", "10.5,20"); err != nil {
		t.Fatal(err)
	}
	if got := f.liveNode(next); got["colorId"] != "29" || got["x"] != 10.5 {
		t.Errorf("live copy has %s = %v, want colorId 29 at x 10.5", next, got)
	}

	if _, err := run("wb", "remove", "Plan", "Next"); err != nil {
		t.Fatal(err)
	}
	if got := f.liveNode(next); got != nil {
		t.Errorf("live copy still has the removed card: %v", got)
	}
	if got := f.liveEdges(); len(got) != 0 {
		t.Errorf("live copy still has arrows %v", got)
	}
}

func TestWhiteboardFailedSyncSaysNotToRepeat(t *testing.T) {
	f, api := newFakeWhiteboards(t)
	f.failTicket = true
	run := setupTest(t, api)

	out, err := run("wb", "add", "Plan", "Next", "--json")
	if err == nil {
		t.Fatal("no error, want the failed sync reported")
	}
	// As printed: the ticket's API error must not hide how to recover.
	if msg := formatError(err); !strings.Contains(msg, "saved in YouTrack") || !strings.Contains(msg, "do not repeat it, run: yt wb sync 579-1") {
		t.Errorf("printed %q, want the change called saved, with the sync to run", msg)
	}
	if len(f.cards) != 1 || !strings.Contains(out, f.cards[0]["id"].(string)) {
		t.Errorf("%d cards, JSON %q; want the card added once and shown", len(f.cards), out)
	}
}

// A board read back without its arrows must not be taken as a board with
// none: the sync would remove every arrow from the web app.
func TestWhiteboardSyncKeepsArrowsWhenBoardLacksThem(t *testing.T) {
	f, api := newFakeWhiteboards(t)
	a, b := f.addNote("A", 0, 0), f.addNote("B", 400, 0)
	arrow := f.addLink(a, b, "ONE_WAY", "")
	f.live.Do(func(doc *y.Doc) {
		edge := y.NewYMap(nil)
		doc.GetMap("edges").(*y.YMap).Set(arrow, edge)
		edge.Set("source", a)
		edge.Set("target", b)
	})
	f.omitLinks = true
	run := setupTest(t, api)

	if _, err := run("wb", "edit", "Plan", "A", "--text", "A2"); err == nil || !strings.Contains(err.Error(), "without its cards or arrows") {
		t.Errorf("err = %v, want the incomplete board refused", err)
	}
	if got := f.liveEdges(); len(got) != 1 {
		t.Errorf("live copy has arrows %v, want %s kept", got, arrow)
	}
}
