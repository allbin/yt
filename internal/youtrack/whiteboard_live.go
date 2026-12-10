package youtrack

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/allbin/yt/internal/ywebsocket"
	y "github.com/skyterra/y-crdt"
)

// The web app does not draw a whiteboard from the REST API. It draws a live
// copy, a Yjs document it syncs over a WebSocket at /ws/planningCanvases/<id>.
// The server builds that document from the cards and arrows the first time a
// client connects. From then on every client writes each change twice, to
// the REST API and to the document, and a change made through the REST API
// alone is stored but not shown. The server may build the document again at
// some later connection (board 579-11 got a second true in isInitialized),
// writing the REST cards over it but leaving cards and arrows REST no longer
// has: a sync after that removes them and adds nothing.
//
// SyncWhiteboard closes that gap: it makes the live copy match the REST
// API. Every yt command that changes a board calls it after its REST calls,
// for what it changed only: someone moving or removing another card in the
// web app at the same moment writes the copy before REST, and a sync of the
// whole board would undo that. The document holds a map "nodes" of cards and a map "edges" of
// arrows, each keyed by the card or arrow id, with the fields below.

// WhiteboardSync counts what SyncWhiteboard changed in the web app's copy.
type WhiteboardSync struct {
	Added   int `json:"added"`
	Updated int `json:"updated"`
	Removed int `json:"removed"`
}

// Changed reports whether the copy differed from the board at all.
func (s WhiteboardSync) Changed() bool { return s.Added+s.Updated+s.Removed > 0 }

// SyncScope names the cards and arrows a change touched, by id. An arrow
// that ends at a card in Cards is in scope too, so removing a card takes the
// arrows the server removed with it.
type SyncScope struct {
	Cards  []string
	Arrows []string
}

func (s *SyncScope) hasCard(id string) bool  { return s == nil || slices.Contains(s.Cards, id) }
func (s *SyncScope) hasArrow(id string) bool { return s == nil || slices.Contains(s.Arrows, id) }

// liveTimeout bounds one sync: connecting, reading the copy and storing the
// changes.
var liveTimeout = 30 * time.Second

// liveCard and liveLink are the REST fields the live copy holds.
type liveCard struct {
	ID       string `json:"id"`
	NodeType struct {
		ID string `json:"id"`
	} `json:"nodeType"`
	Label           *string `json:"label"`
	Description     *string `json:"description"`
	ShowDescription bool    `json:"showDescription"`
	ColorID         *string `json:"colorId"`
	X               float64 `json:"x"`
	Y               float64 `json:"y"`
	Width           float64 `json:"width"`
	Height          float64 `json:"height"`
	TicketID        *string `json:"ticketId"`
	ArticleID       *string `json:"articleId"`
	ImageID         *string `json:"imageId"`
	Image           *struct {
		URL *string `json:"url"`
	} `json:"image"`
	Widget *struct {
		ID     string `json:"id"`
		Key    string `json:"key"`
		Widget idRef  `json:"widget"`
	} `json:"widgetEmbedding"`
}

type liveLink struct {
	ID   string `json:"id"`
	Type struct {
		ID string `json:"id"`
	} `json:"type"`
	LinkPrototype *idRef `json:"linkPrototype"`
	SourceCard    idRef  `json:"sourceCard"`
	TargetCard    idRef  `json:"targetCard"`
}

// liveCanvas holds pointers so an answer without cards or links is told
// apart from an empty board: read as empty, it would remove everything.
type liveCanvas struct {
	Cards *[]liveCard `json:"cards"`
	Links *[]liveLink `json:"links"`
}

const liveFields = "cards(id,nodeType(id),label,description,showDescription,colorId,x,y,width,height," +
	"ticketId,articleId,imageId,image(url),widgetEmbedding(id,key,widget(id)))," +
	"links(id,type(id),linkPrototype(id),sourceCard(id),targetCard(id))"

// SyncWhiteboard makes the web app's live copy of a board match its cards
// and arrows: it adds what the copy lacks, removes what the board no longer
// has, and updates the text, note, colour and position of the rest. A scope
// limits it to the cards and arrows named; nil syncs the whole board.
func (c *Client) SyncWhiteboard(boardID string, scope *SyncScope) (*WhiteboardSync, error) {
	ticket, err := c.wsTicket()
	if err != nil {
		return nil, err
	}
	liveURL, err := c.liveURL(boardID, ticket)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), liveTimeout)
	defer cancel()
	conn, err := ywebsocket.Dial(ctx, liveURL, nil)
	if err != nil {
		return nil, fmt.Errorf("open the live copy of whiteboard %s: %w", boardID, err)
	}
	defer func() { _ = conn.Close() }()
	// The first client to connect has the server build the copy; it arrives
	// as an update after the sync.
	if err := conn.ReadUntil(ctx, initialized); err != nil {
		return nil, fmt.Errorf("wait for the live copy of whiteboard %s: %w", boardID, err)
	}

	// Read the board after the copy, so a card the web app adds in between
	// is in both and stays.
	data, err := c.get("/api/planningCanvases/"+url.PathEscape(boardID), url.Values{"fields": {liveFields}})
	if err != nil {
		return nil, fmt.Errorf("get whiteboard %s: %w", boardID, err)
	}
	var board liveCanvas
	if err := json.Unmarshal(data, &board); err != nil {
		return nil, fmt.Errorf("parse whiteboard: %w", err)
	}
	if board.Cards == nil || board.Links == nil {
		return nil, fmt.Errorf("whiteboard %s came back without its cards or arrows; the live copy is left as is", boardID)
	}

	var sync WhiteboardSync
	if err := conn.Change(ctx, func(doc *y.Doc) { sync = reconcile(doc, board, scope) }); err != nil {
		return nil, fmt.Errorf("update the live copy of whiteboard %s: %w", boardID, err)
	}
	return &sync, nil
}

// wsTicket gets a one-time ticket that opens a live copy, as the web app
// does before each connection.
func (c *Client) wsTicket() (string, error) {
	data, err := c.postJSON("/api/wsTickets/newTicket?fields=ticket", map[string]any{})
	if err != nil {
		return "", fmt.Errorf("get a ticket for the live whiteboard: %w", err)
	}
	var r struct {
		Ticket string `json:"ticket"`
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return "", fmt.Errorf("parse ticket: %w", err)
	}
	if r.Ticket == "" {
		return "", errors.New("get a ticket for the live whiteboard: the server sent none")
	}
	return r.Ticket, nil
}

func (c *Client) liveURL(boardID, ticket string) (string, error) {
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return "", err
	}
	switch u.Scheme {
	case "https":
		u.Scheme = "wss"
	case "http":
		u.Scheme = "ws"
	default:
		return "", fmt.Errorf("YouTrack URL %q is not http or https", c.baseURL)
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/ws/planningCanvases/" + url.PathEscape(boardID)
	u.RawQuery = url.Values{"ticket": {ticket}}.Encode()
	return u.String(), nil
}

// initialized reports whether the server has built the document: it puts
// true in the array "isInitialized" when done.
func initialized(doc *y.Doc) bool {
	arr := doc.GetArray("isInitialized")
	return arr != nil && arr.GetLength() > 0 && arr.Get(0) == true
}

// reconcile changes the cards and arrows of doc in scope to match board's.
// It runs inside one transaction.
func reconcile(doc *y.Doc, board liveCanvas, scope *SyncScope) WhiteboardSync {
	var s WhiteboardSync
	nodes, edges := docMap(doc, "nodes"), docMap(doc, "edges")

	cards := map[string]bool{}
	for _, card := range *board.Cards {
		cards[card.ID] = true
		if !scope.hasCard(card.ID) {
			continue
		}
		want := card.fields()
		node, ok := nodes.Get(card.ID).(*y.YMap)
		if !ok {
			setMap(doc, nodes, card.ID, want)
			s.Added++
			continue
		}
		changed := false
		for _, key := range syncedNodeKeys {
			if !sameValue(node.Get(key), want[key]) {
				setKey(doc, node, key, want[key])
				changed = true
			}
		}
		if changed {
			s.Updated++
		}
	}
	for _, id := range nodes.Keys() {
		if !cards[id] && scope.hasCard(id) {
			nodes.Delete(id)
			s.Removed++
		}
	}

	links := map[string]bool{}
	for _, link := range *board.Links {
		links[link.ID] = true
		if !scope.hasArrow(link.ID) && !scope.hasCard(link.SourceCard.ID) && !scope.hasCard(link.TargetCard.ID) {
			continue
		}
		if _, ok := edges.Get(link.ID).(*y.YMap); ok {
			continue
		}
		setMap(doc, edges, link.ID, link.fields())
		s.Added++
	}
	for _, id := range edges.Keys() {
		if links[id] {
			continue
		}
		if !scope.hasArrow(id) && !scope.touches(edges.Get(id)) {
			continue
		}
		edges.Delete(id)
		s.Removed++
	}
	return s
}

// touches reports whether an arrow read from the copy ends at a card in s.
func (s *SyncScope) touches(edge any) bool {
	m, ok := edge.(*y.YMap)
	if !ok {
		return false
	}
	source, _ := m.Get("source").(string)
	target, _ := m.Get("target").(string)
	return s.hasCard(source) || s.hasCard(target)
}

// setMap sets key in m to a new map holding fields.
func setMap(doc *y.Doc, m *y.YMap, key string, fields map[string]any) {
	inner := y.NewYMap(nil)
	setKey(doc, m, key, inner)
	for _, k := range slices.Sorted(maps.Keys(fields)) {
		setKey(doc, inner, k, fields[k])
	}
}

// setKey sets key in m to v, within the transaction running on doc. It
// builds the map entry as YMap.Set does, because YMap.Set drops floats and
// null without a word.
func setKey(doc *y.Doc, m *y.YMap, key string, v any) {
	var content y.IAbstractContent = y.NewContentAny(y.ArrayAny{v})
	if t, ok := v.(*y.YMap); ok {
		content = y.NewContentType(t)
	}
	left := m.GetMap()[key]
	id := y.GenID(doc.ClientID, y.GetState(doc.Store, doc.ClientID))
	y.NewItem(id, left, y.GetItemLastID(left), nil, nil, m, key, content).Integrate(doc.Trans, 0)
}

func docMap(doc *y.Doc, name string) *y.YMap {
	m, _ := doc.GetMap(name).(*y.YMap)
	return m
}

// syncedNodeKeys are the fields of a card already in the copy that yt keeps
// in step: the ones yt changes. Size is left alone; the web app measures
// cards and stores sizes itself.
var syncedNodeKeys = []string{"label", "description", "showDescription", "colorId", "x", "y"}

// fields is the card as the server writes it into a new copy.
func (c liveCard) fields() map[string]any {
	f := map[string]any{
		"type":            c.NodeType.ID,
		"x":               jsNumber(c.X),
		"y":               jsNumber(c.Y),
		"width":           jsNumber(c.Width),
		"height":          jsNumber(c.Height),
		"label":           orNull(c.Label),
		"description":     orNull(c.Description),
		"showDescription": c.ShowDescription,
		"colorId":         orNull(c.ColorID),
		"ticketId":        orNull(c.TicketID),
		"articleId":       orNull(c.ArticleID),
		"imageId":         orNull(c.ImageID),
		"imageUrl":        y.Null,
	}
	if c.Image != nil {
		f["imageUrl"] = orNull(c.Image.URL)
	}
	if c.Widget != nil {
		f["widgetId"] = c.Widget.Widget.ID
		f["widgetEmbeddingId"] = c.Widget.ID
		f["widgetEmbeddingKey"] = c.Widget.Key
	}
	return f
}

// fields is the arrow as the web app writes it: an issue link names its link
// type in linkId.
func (l liveLink) fields() map[string]any {
	f := map[string]any{
		"source": l.SourceCard.ID,
		"target": l.TargetCard.ID,
		"type":   l.Type.ID,
		"linkId": y.Null,
	}
	if l.LinkPrototype != nil {
		f["linkId"] = l.LinkPrototype.ID
	}
	return f
}

func orNull(s *string) any {
	if s == nil || *s == "" {
		return y.Null
	}
	return *s
}

// jsNumber stores a number as JavaScript's Yjs does: whole numbers that fit
// 31 bits as integers, the rest as floats. An int64 would be read back as a
// BigInt.
func jsNumber(f float64) any {
	if f == math.Trunc(f) && math.Abs(f) <= math.MaxInt32 {
		return int(f)
	}
	return f
}

// sameValue compares a value read from the copy with one yt would write.
// Null, undefined and "" are all no value, and numbers compare by value
// whatever their encoding.
func sameValue(have, want any) bool {
	if hf, ok := number(have); ok {
		wf, ok := number(want)
		return ok && hf == wf
	}
	if isNoValue(have) || isNoValue(want) {
		return isNoValue(have) && isNoValue(want)
	}
	return have == want
}

func number(v any) (float64, bool) {
	switch n := v.(type) {
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case float32:
		return float64(n), true
	case float64:
		return n, true
	}
	return 0, false
}

func isNoValue(v any) bool {
	return v == nil || v == "" || v == y.Null || v == y.Undefined
}
