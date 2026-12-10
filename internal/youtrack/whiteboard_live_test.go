package youtrack

import (
	"encoding/json"
	"slices"
	"testing"

	y "github.com/skyterra/y-crdt"
)

// staleDoc is a live copy built when the board held cards 576-1 and 576-2
// and an arrow between them, as the server builds it.
func staleDoc(t *testing.T) *y.Doc {
	t.Helper()
	doc := y.NewDoc("", false, nil, nil, false)
	doc.Transact(func(*y.Transaction) {
		nodes, edges := docMap(doc, "nodes"), docMap(doc, "edges")
		nodes.Set("576-1", y.NewYMap(map[string]any{"type": "CardNode", "label": "Old text", "x": 0, "y": 0, "colorId": y.Null, "description": y.Null, "showDescription": false}))
		nodes.Set("576-2", y.NewYMap(map[string]any{"type": "CardNode", "label": "Gone", "x": 0, "y": 150}))
		edges.Set("580-1", y.NewYMap(map[string]any{"source": "576-1", "target": "576-2", "type": "ONE_WAY"}))
	}, nil)
	return doc
}

// board is the board as the REST API has it after yt changed it: 576-1
// edited, 576-2 removed with its arrow, 576-3 added with an arrow to it.
func board(t *testing.T) liveCanvas {
	t.Helper()
	var b liveCanvas
	err := json.Unmarshal([]byte(`{
		"cards": [
			{"id": "576-1", "nodeType": {"id": "CardNode"}, "label": "New text", "description": "A note", "showDescription": true, "colorId": "11", "x": 400, "y": 12.5},
			{"id": "576-3", "nodeType": {"id": "TicketNode"}, "ticketId": "2-17", "x": 0, "y": 300, "width": 0, "height": 0}
		],
		"links": [
			{"id": "580-2", "type": {"id": "ONE_WAY"}, "linkPrototype": null, "sourceCard": {"id": "576-1"}, "targetCard": {"id": "576-3"}}
		]
	}`), &b)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestReconcileMakesLiveCopyMatchBoard(t *testing.T) {
	doc := staleDoc(t)
	var s WhiteboardSync
	doc.Transact(func(*y.Transaction) { s = reconcile(doc, board(t), nil) }, nil)

	if want := (WhiteboardSync{Added: 2, Updated: 1, Removed: 2}); s != want {
		t.Errorf("sync = %+v, want %+v", s, want)
	}
	nodes, edges := docMap(doc, "nodes"), docMap(doc, "edges")
	if got := sorted(nodes.Keys()); !slices.Equal(got, []string{"576-1", "576-3"}) {
		t.Errorf("nodes = %v", got)
	}
	if got := edges.Keys(); !slices.Equal(got, []string{"580-2"}) {
		t.Errorf("edges = %v", got)
	}
	edited := nodes.Get("576-1").(*y.YMap)
	for key, want := range map[string]any{"label": "New text", "description": "A note", "showDescription": true, "colorId": "11", "x": 400, "y": 12.5} {
		if got := edited.Get(key); !sameValue(got, want) {
			t.Errorf("576-1 %s = %v, want %v", key, got, want)
		}
	}
	added := nodes.Get("576-3").(*y.YMap)
	if added.Get("type") != "TicketNode" || added.Get("ticketId") != "2-17" {
		t.Errorf("576-3 = %v", added.ToJson())
	}
	arrow := edges.Get("580-2").(*y.YMap)
	if arrow.Get("source") != "576-1" || arrow.Get("target") != "576-3" || arrow.Get("type") != "ONE_WAY" {
		t.Errorf("580-2 = %v", arrow.ToJson())
	}

	// Once in step, nothing changes.
	doc.Transact(func(*y.Transaction) { s = reconcile(doc, board(t), nil) }, nil)
	if s.Changed() {
		t.Errorf("second sync = %+v, want no change", s)
	}
}

func sorted(s []string) []string {
	slices.Sort(s)
	return s
}

// A command syncs only what it changed: a card someone moves in the web app
// reaches the copy before REST, and must not be moved back.
func TestReconcileScopeLeavesOtherCards(t *testing.T) {
	doc := staleDoc(t)
	b := board(t)
	// 576-1 is in the copy at 0,0 and in REST at 400,12.5: being moved.
	scope := &SyncScope{Cards: []string{"576-2"}} // the command removed 576-2
	var s WhiteboardSync
	doc.Transact(func(*y.Transaction) { s = reconcile(doc, b, scope) }, nil)

	if want := (WhiteboardSync{Removed: 2}); s != want {
		t.Errorf("sync = %+v, want %+v (576-2 and its arrow)", s, want)
	}
	nodes := docMap(doc, "nodes")
	if got := nodes.Keys(); !slices.Equal(got, []string{"576-1"}) {
		t.Errorf("nodes = %v, want 576-1 alone: 576-3 is out of scope", got)
	}
	if got := nodes.Get("576-1").(*y.YMap).Get("x"); !sameValue(got, 0) {
		t.Errorf("576-1 x = %v, want 0 left as the web app has it", got)
	}
}
