package youtrack

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Whiteboards are not in YouTrack's published REST API. The web app reads and
// writes them under /api/planningCanvases ("planning canvas" is the internal
// name), with cards under /cards and arrows under /links, and accepts a
// permanent token there. JetBrains may change these endpoints without notice.

// Whiteboard is a canvas of cards joined by arrows.
type Whiteboard struct {
	ID     string            `json:"id"`
	Name   string            `json:"name"`
	Owner  *User             `json:"owner,omitempty"`
	Pinned bool              `json:"pinned"`
	Cards  []WhiteboardCard  `json:"cards,omitempty"`
	Arrows []WhiteboardArrow `json:"arrows,omitempty"`
}

// CardKind is what a card holds.
type CardKind string

const (
	CardNote    CardKind = "card"    // text in a box
	CardText    CardKind = "text"    // free text, no box
	CardIssue   CardKind = "issue"   // an existing issue
	CardArticle CardKind = "article" // an existing article
	CardImage   CardKind = "image"
	CardWidget  CardKind = "widget"
)

// nodeTypes maps each kind to the API's node type id.
var nodeTypes = map[CardKind]string{
	CardNote:    "CardNode",
	CardText:    "TextNode",
	CardIssue:   "TicketNode",
	CardArticle: "ArticleNode",
	CardImage:   "ImageNode",
	CardWidget:  "WidgetNode",
}

func kindOf(nodeType string) CardKind {
	for k, v := range nodeTypes {
		if v == nodeType {
			return k
		}
	}
	return CardKind(nodeType)
}

// WhiteboardCard is one card. X and Y are its top-left corner on the canvas;
// a Width or Height of 0 means the card sizes itself. Color is a colour name
// (see CardColorID), the API's colorId for a swatch yt has no name for, or ""
// for none.
type WhiteboardCard struct {
	ID      string       `json:"id"`
	Kind    CardKind     `json:"kind"`
	Text    string       `json:"text,omitempty"`
	Note    string       `json:"note,omitempty"`
	Issue   *CardEntity  `json:"issue,omitempty"`
	Article *CardEntity  `json:"article,omitempty"`
	Widget  *BoardWidget `json:"widget,omitempty"`
	Color   string       `json:"color,omitempty"`
	X       float64      `json:"x"`
	Y       float64      `json:"y"`
	Width   float64      `json:"width,omitempty"`
	Height  float64      `json:"height,omitempty"`
}

// CardEntity is the issue or article a card shows.
type CardEntity struct {
	IDReadable string `json:"idReadable"`
	Summary    string `json:"summary"`
	Resolved   bool   `json:"resolved,omitempty"`
}

// BoardWidget is a dashboard widget placed on the board, such as an issue
// list. Title and Query come from its settings, where the widget has them.
type BoardWidget struct {
	ID    string `json:"id"`             // the widget's id, such as 276-5
	Name  string `json:"name,omitempty"` // such as "Issue List"
	Title string `json:"title,omitempty"`
	Query string `json:"query,omitempty"`
}

// Name is how the card is referred to in one line: the issue or article ID,
// its text, or the widget's name.
func (c WhiteboardCard) Name() string {
	switch {
	case c.Issue != nil:
		return c.Issue.IDReadable
	case c.Article != nil:
		return c.Article.IDReadable
	case c.Text != "":
		return c.Text
	case c.Widget != nil && c.Widget.Name != "":
		return c.Widget.Name
	}
	return string(c.Kind) + " " + c.ID
}

// WhiteboardArrow joins two cards. An arrow with a LinkType is an issue link
// between two issue cards: YouTrack draws it by itself when both issues are on
// the board, and it reads From LinkType-phrase To.
type WhiteboardArrow struct {
	ID       string    `json:"id"`
	Type     ArrowType `json:"type"`
	From     string    `json:"from"` // card id
	To       string    `json:"to"`   // card id
	LinkType string    `json:"linkType,omitempty"`
	Phrase   string    `json:"phrase,omitempty"` // e.g. "is required for"
}

// ArrowType is what an arrow is. A type the API adds later keeps its API
// name, and counts as neither plain nor an issue link.
type ArrowType string

const (
	ArrowOneWay    ArrowType = "one-way"
	ArrowTwoWay    ArrowType = "two-way"
	ArrowIssueLink ArrowType = "issue-link"
)

var arrowTypes = map[string]ArrowType{"ONE_WAY": ArrowOneWay, "TWO_WAY": ArrowTwoWay, "PROTOTYPED": ArrowIssueLink}

// IsPlain reports whether the arrow is a drawing only, safe to add and remove
// without touching any issue.
func (a WhiteboardArrow) IsPlain() bool { return a.Type == ArrowOneWay || a.Type == ArrowTwoWay }

// rawCanvas, rawCard and rawLink are the API's shapes.
type rawCanvas struct {
	ID     string    `json:"id"`
	Name   string    `json:"name"`
	Owner  *User     `json:"owner"`
	Pinned bool      `json:"pinned"`
	Cards  []rawCard `json:"cards"`
	Links  []rawLink `json:"links"`
}

type rawCard struct {
	ID       string `json:"id"`
	NodeType struct {
		ID string `json:"id"`
	} `json:"nodeType"`
	Label       *string  `json:"label"`
	Description *string  `json:"description"`
	ColorID     *string  `json:"colorId"`
	X           float64  `json:"x"`
	Y           float64  `json:"y"`
	Width       float64  `json:"width"`
	Height      float64  `json:"height"`
	Ticket      *rawItem `json:"ticket"`
	Article     *rawItem `json:"article"`
	Widget      *struct {
		Widget   idRef  `json:"widget"`
		Settings string `json:"settings"`
	} `json:"widgetEmbedding"`
}

type rawItem struct {
	IDReadable string `json:"idReadable"`
	Summary    string `json:"summary"`
	Resolved   *int64 `json:"resolved"`
}

type rawLink struct {
	ID   string `json:"id"`
	Type struct {
		ID string `json:"id"`
	} `json:"type"`
	LinkPrototype *struct {
		Name           string `json:"name"`
		SourceToTarget string `json:"sourceToTarget"`
	} `json:"linkPrototype"`
	SourceCard idRef `json:"sourceCard"`
	TargetCard idRef `json:"targetCard"`
}

const (
	whiteboardBasicFields = "id,name,owner(login,fullName),pinned"
	whiteboardCardFields  = "id,nodeType(id),label,description,colorId,x,y,width,height," +
		"ticket(idReadable,summary,resolved),article(idReadable,summary),widgetEmbedding(widget(id),settings)"
	whiteboardLinkFields = "id,type(id),linkPrototype(name,sourceToTarget),sourceCard(id),targetCard(id)"
	whiteboardFields     = whiteboardBasicFields +
		",cards(" + whiteboardCardFields + "),links(" + whiteboardLinkFields + ")"
)

func (r rawCanvas) whiteboard() *Whiteboard {
	wb := &Whiteboard{ID: r.ID, Name: r.Name, Owner: r.Owner, Pinned: r.Pinned}
	for _, c := range r.Cards {
		wb.Cards = append(wb.Cards, c.card())
	}
	for _, l := range r.Links {
		wb.Arrows = append(wb.Arrows, l.arrow())
	}
	return wb
}

func (r rawCard) card() WhiteboardCard {
	c := WhiteboardCard{ID: r.ID, Kind: kindOf(r.NodeType.ID), X: r.X, Y: r.Y, Width: r.Width, Height: r.Height}
	if r.Label != nil {
		c.Text = *r.Label
	}
	if r.Description != nil {
		c.Note = *r.Description
	}
	if r.ColorID != nil && *r.ColorID != "" {
		c.Color = cardColorName(*r.ColorID)
	}
	if r.Ticket != nil {
		c.Issue = r.Ticket.entity()
	}
	if r.Article != nil {
		c.Article = r.Article.entity()
	}
	if r.Widget != nil {
		c.Widget = &BoardWidget{ID: r.Widget.Widget.ID}
		c.Widget.Title, c.Widget.Query = widgetSettings(r.Widget.Settings)
	}
	return c
}

// widgetSettings reads a widget's title and query from its settings: JSON
// holding the widget's own config as a JSON string. An issue list keeps its
// project in context and extra search text in search. Settings it cannot
// read give nothing; the widget is still shown by name.
func widgetSettings(settings string) (title, query string) {
	var outer struct {
		Config string `json:"customWidgetConfig"`
	}
	if json.Unmarshal([]byte(settings), &outer) != nil || outer.Config == "" {
		return "", ""
	}
	var cfg struct {
		Title   string `json:"title"`
		Search  string `json:"search"`
		Context *struct {
			Query string `json:"query"`
		} `json:"context"`
	}
	if json.Unmarshal([]byte(outer.Config), &cfg) != nil {
		return "", ""
	}
	var parts []string
	if cfg.Context != nil && cfg.Context.Query != "" {
		parts = append(parts, cfg.Context.Query)
	}
	if cfg.Search != "" {
		parts = append(parts, cfg.Search)
	}
	return cfg.Title, strings.Join(parts, " ")
}

// nameWidgets fills in the names of the widgets on the board from the list
// of installed widgets. The list sits under /api/admin; where the user may
// not read it, widgets keep their ids alone.
func (c *Client) nameWidgets(wb *Whiteboard) error {
	if !slices.ContainsFunc(wb.Cards, func(card WhiteboardCard) bool { return card.Widget != nil }) {
		return nil
	}
	data, err := c.get("/api/admin/widgets/general", url.Values{"fields": {"id,name"}, "$top": {"-1"}})
	if hasStatus(err, http.StatusForbidden) || isNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("list widgets: %w", err)
	}
	var widgets []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(data, &widgets); err != nil {
		return fmt.Errorf("parse widgets: %w", err)
	}
	for _, card := range wb.Cards {
		if card.Widget == nil {
			continue
		}
		for _, w := range widgets {
			if w.ID == card.Widget.ID {
				card.Widget.Name = w.Name
			}
		}
	}
	return nil
}

func (r rawItem) entity() *CardEntity {
	return &CardEntity{IDReadable: r.IDReadable, Summary: r.Summary, Resolved: r.Resolved != nil}
}

func (r rawLink) arrow() WhiteboardArrow {
	a := WhiteboardArrow{ID: r.ID, Type: arrowTypes[r.Type.ID], From: r.SourceCard.ID, To: r.TargetCard.ID}
	if a.Type == "" {
		a.Type = ArrowType(r.Type.ID)
	}
	if r.LinkPrototype != nil {
		a.LinkType = r.LinkPrototype.Name
		a.Phrase = r.LinkPrototype.SourceToTarget
	}
	return a
}

// whiteboardPageSize is how many whiteboards ListWhiteboards reads per request.
var whiteboardPageSize = 100

// ListWhiteboards returns every whiteboard the user can open, their own and
// those shared with them, without cards.
func (c *Client) ListWhiteboards() ([]Whiteboard, error) {
	params := url.Values{"fields": {whiteboardBasicFields}, "sort": {"true"}, "$top": {strconv.Itoa(whiteboardPageSize)}}
	var all []Whiteboard
	for skip := 0; ; skip += whiteboardPageSize {
		params.Set("$skip", strconv.Itoa(skip))
		data, err := c.get("/api/planningCanvases", params)
		if err != nil {
			return nil, fmt.Errorf("list whiteboards: %w", err)
		}
		var page []rawCanvas
		if err := json.Unmarshal(data, &page); err != nil {
			return nil, fmt.Errorf("parse whiteboards: %w", err)
		}
		for _, r := range page {
			all = append(all, *r.whiteboard())
		}
		if len(page) < whiteboardPageSize {
			return all, nil
		}
	}
}

// whiteboardIDPattern matches a whiteboard's id, such as 579-1.
var whiteboardIDPattern = regexp.MustCompile(`^\d+-\d+$`)

// Match says how a name or a card's text is matched.
type Match int

const (
	// MatchPart takes a whole name first, then a part only one has.
	MatchPart Match = iota
	// MatchWhole takes a whole name only. Commands that delete use it, so a
	// retry after a partial failure cannot land on a similarly named target.
	MatchWhole
)

// GetWhiteboard finds a whiteboard by URL (https://<host>/whiteboards/579-1),
// id (579-1) or name, and returns it with its cards and arrows. A name matches
// ignoring case, as m says.
func (c *Client) GetWhiteboard(ref string, m Match) (*Whiteboard, error) {
	id, err := c.whiteboardID(ref, m)
	if err != nil {
		return nil, err
	}
	data, err := c.get("/api/planningCanvases/"+url.PathEscape(id), url.Values{"fields": {whiteboardFields}})
	if isNotFound(err) {
		return nil, fmt.Errorf("whiteboard %s not found, or not shared with you", id)
	}
	if err != nil {
		return nil, fmt.Errorf("get whiteboard %s: %w", id, err)
	}
	var r rawCanvas
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("parse whiteboard: %w", err)
	}
	wb := r.whiteboard()
	if err := c.nameWidgets(wb); err != nil {
		return nil, err
	}
	return wb, nil
}

func (c *Client) whiteboardID(ref string, m Match) (string, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return "", fmt.Errorf("empty whiteboard name")
	}
	if u, err := url.Parse(ref); err == nil && u.Host != "" && (u.Scheme == "http" || u.Scheme == "https") {
		return c.whiteboardIDFromURL(ref, u)
	}
	if whiteboardIDPattern.MatchString(ref) {
		return ref, nil
	}
	boards, err := c.ListWhiteboards()
	if err != nil {
		return "", err
	}
	wb, err := MatchWhiteboard(boards, ref, m)
	if err != nil {
		return "", err
	}
	return wb.ID, nil
}

// whiteboardIDFromURL reads the id from a whiteboard URL of the configured
// instance. A URL of another instance is refused: its id would name a
// different board here.
func (c *Client) whiteboardIDFromURL(ref string, u *url.URL) (string, error) {
	base, err := url.Parse(c.baseURL)
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(u.Host, base.Host) || !strings.HasPrefix(u.Path, base.Path+"/") {
		return "", fmt.Errorf("%q is not on %s, the YouTrack yt is configured for", ref, c.baseURL)
	}
	segs := strings.Split(strings.Trim(strings.TrimPrefix(u.Path, base.Path), "/"), "/")
	for i, s := range segs {
		if s == "whiteboards" && i+1 < len(segs) && whiteboardIDPattern.MatchString(segs[i+1]) {
			return segs[i+1], nil
		}
	}
	return "", fmt.Errorf("no whiteboard id in %q; expected a URL like https://<host>/whiteboards/579-1", ref)
}

// MatchWhiteboard picks the whiteboard named name, ignoring case: the one
// whose whole name it is, or with MatchPart, the only one whose name contains
// it. Two whiteboards with the same name are refused, to be named by id.
func MatchWhiteboard(boards []Whiteboard, name string, m Match) (*Whiteboard, error) {
	var whole, partial []Whiteboard
	for _, b := range boards {
		switch {
		case strings.EqualFold(b.Name, name):
			whole = append(whole, b)
		case m == MatchPart && strings.Contains(strings.ToLower(b.Name), strings.ToLower(name)):
			partial = append(partial, b)
		}
	}
	found := whole
	if len(whole) == 0 {
		found = partial
	}
	switch len(found) {
	case 1:
		return &found[0], nil
	case 0:
		return nil, fmt.Errorf("no whiteboard named %q; \"yt whiteboard list\" shows the ones you can open", name)
	}
	names := make([]string, len(found))
	for i, b := range found {
		names[i] = fmt.Sprintf("%s (%s)", b.Name, b.ID)
	}
	return nil, fmt.Errorf("%q matches %d whiteboards: %s; pass the id", name, len(found), strings.Join(names, ", "))
}

// CreateWhiteboard creates a whiteboard owned by the current user, pinned to
// their whiteboard list as the web app does.
func (c *Client) CreateWhiteboard(name string) (*Whiteboard, error) {
	me, err := c.CurrentUser()
	if err != nil {
		return nil, err
	}
	body := map[string]any{"name": name, "owner": map[string]string{"login": me.Login}, "pinned": true}
	data, err := c.postJSON("/api/planningCanvases?fields="+url.QueryEscape(whiteboardBasicFields), body)
	if err != nil {
		return nil, fmt.Errorf("create whiteboard: %w", err)
	}
	var r rawCanvas
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("parse created whiteboard: %w", err)
	}
	return r.whiteboard(), nil
}

func (c *Client) RenameWhiteboard(id, name string) error {
	if err := c.post("/api/planningCanvases/"+url.PathEscape(id), map[string]string{"name": name}); err != nil {
		return fmt.Errorf("rename whiteboard %s: %w", id, err)
	}
	return nil
}

func (c *Client) DeleteWhiteboard(id string) error {
	if err := c.delete("/api/planningCanvases/" + url.PathEscape(id)); err != nil {
		return fmt.Errorf("delete whiteboard %s: %w", id, err)
	}
	return nil
}

// NewCard is what AddCard places. Text is the text of a note or text card;
// IssueID and ArticleID are readable IDs for an issue or article card.
type NewCard struct {
	Kind      CardKind
	Text      string
	Note      string // shown under a note card's text
	Color     string // a colour name (see CardColorID); "" for none
	IssueID   string
	ArticleID string
	X, Y      float64
}

func (c *Client) AddCard(boardID string, n NewCard) (*WhiteboardCard, error) {
	body := map[string]any{
		"$type":    "PlanningCanvasNode",
		"nodeType": map[string]string{"id": nodeTypes[n.Kind]},
		"x":        n.X,
		"y":        n.Y,
	}
	switch n.Kind {
	case CardIssue:
		body["ticket"] = map[string]string{"idReadable": n.IssueID}
	case CardArticle:
		body["article"] = map[string]string{"idReadable": n.ArticleID}
	default:
		body["label"] = n.Text
	}
	if n.Note != "" {
		body["description"] = n.Note
		body["showDescription"] = true
	}
	colorID, err := CardColorID(n.Color)
	if err != nil {
		return nil, err
	}
	if colorID != "" {
		body["colorId"] = colorID
	}
	path := fmt.Sprintf("/api/planningCanvases/%s/cards?fields=%s", url.PathEscape(boardID), url.QueryEscape(whiteboardCardFields))
	data, err := c.postJSON(path, body)
	if err != nil {
		return nil, fmt.Errorf("add card: %w", err)
	}
	var r rawCard
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("parse added card: %w", err)
	}
	card := r.card()
	return &card, nil
}

// CardUpdate is what UpdateCard changes; a nil field is left as is. An empty
// Note removes the note; an empty Color, or "none", removes the colour.
type CardUpdate struct {
	Text  *string
	Note  *string
	Color *string // a colour name (see CardColorID)
	X, Y  *float64
}

func (c *Client) UpdateCard(boardID, cardID string, u CardUpdate) error {
	body := map[string]any{"$type": "PlanningCanvasNode"}
	if u.Text != nil {
		body["label"] = *u.Text
	}
	if u.Note != nil {
		if *u.Note == "" {
			body["description"] = nil
			body["showDescription"] = false
		} else {
			body["description"] = *u.Note
			body["showDescription"] = true
		}
	}
	if u.Color != nil {
		colorID, err := CardColorID(*u.Color)
		if err != nil {
			return err
		}
		// null, as on a card never coloured; the web app sends "".
		body["colorId"] = nil
		if colorID != "" {
			body["colorId"] = colorID
		}
	}
	if u.X != nil {
		body["x"] = *u.X
	}
	if u.Y != nil {
		body["y"] = *u.Y
	}
	path := fmt.Sprintf("/api/planningCanvases/%s/cards/%s", url.PathEscape(boardID), url.PathEscape(cardID))
	if err := c.post(path, body); err != nil {
		return fmt.Errorf("update card %s: %w", cardID, err)
	}
	return nil
}

// RemoveCard takes a card off the board with its arrows. Removing an issue
// card leaves the issue and its links as they are.
func (c *Client) RemoveCard(boardID, cardID string) error {
	path := fmt.Sprintf("/api/planningCanvases/%s/cards/%s", url.PathEscape(boardID), url.PathEscape(cardID))
	if err := c.delete(path); err != nil {
		return fmt.Errorf("remove card %s: %w", cardID, err)
	}
	return nil
}

// AddArrow draws a plain arrow from one card to another, or between them in
// both directions.
func (c *Client) AddArrow(boardID, from, to string, both bool) (*WhiteboardArrow, error) {
	kind := "ONE_WAY"
	if both {
		kind = "TWO_WAY"
	}
	body := map[string]any{
		"type":       map[string]string{"id": kind},
		"sourceCard": idRef{ID: from},
		"targetCard": idRef{ID: to},
	}
	path := fmt.Sprintf("/api/planningCanvases/%s/links?fields=%s", url.PathEscape(boardID), url.QueryEscape(whiteboardLinkFields))
	data, err := c.postJSON(path, body)
	if err != nil {
		return nil, fmt.Errorf("add arrow: %w", err)
	}
	var r rawLink
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("parse added arrow: %w", err)
	}
	a := r.arrow()
	return &a, nil
}

func (c *Client) RemoveArrow(boardID, arrowID string) error {
	path := fmt.Sprintf("/api/planningCanvases/%s/links/%s", url.PathEscape(boardID), url.PathEscape(arrowID))
	if err := c.delete(path); err != nil {
		return fmt.Errorf("remove arrow %s: %w", arrowID, err)
	}
	return nil
}

// FindCard picks the card ref names: its card id (576-12), the issue or
// article it shows (PROJ-12, PROJ-A-3), its whole text (a widget's name), or
// with MatchPart a part of the text only one card has. Case is ignored.
func (wb *Whiteboard) FindCard(ref string, m Match) (*WhiteboardCard, error) {
	if strings.TrimSpace(ref) == "" {
		return nil, fmt.Errorf("empty card reference")
	}
	var byEntity, byText, byPart []*WhiteboardCard
	lower := strings.ToLower(ref)
	for i := range wb.Cards {
		c := &wb.Cards[i]
		if c.ID == ref {
			return c, nil
		}
		text := c.Text
		if c.Widget != nil {
			text = c.Widget.Name
		}
		switch {
		case c.Issue != nil && strings.EqualFold(c.Issue.IDReadable, ref),
			c.Article != nil && strings.EqualFold(c.Article.IDReadable, ref):
			byEntity = append(byEntity, c)
		case text != "" && strings.EqualFold(text, ref):
			byText = append(byText, c)
		case m == MatchPart && strings.Contains(strings.ToLower(text), lower):
			byPart = append(byPart, c)
		}
	}
	for _, found := range [][]*WhiteboardCard{byEntity, byText, byPart} {
		switch len(found) {
		case 0:
			continue
		case 1:
			return found[0], nil
		}
		names := make([]string, len(found))
		for i, c := range found {
			names[i] = fmt.Sprintf("%s %q", c.ID, c.Name())
		}
		return nil, fmt.Errorf("%q matches %d cards on %s: %s; pass a card id", ref, len(found), wb.Name, strings.Join(names, ", "))
	}
	return nil, fmt.Errorf("no card %q on %s; \"yt whiteboard %s\" lists its cards", ref, wb.Name, wb.ID)
}

// Card returns the card with id, or nil.
func (wb *Whiteboard) Card(id string) *WhiteboardCard {
	for i := range wb.Cards {
		if wb.Cards[i].ID == id {
			return &wb.Cards[i]
		}
	}
	return nil
}

// ArrowsBetween returns the arrows joining a and b, in either direction.
func (wb *Whiteboard) ArrowsBetween(a, b string) []WhiteboardArrow {
	var out []WhiteboardArrow
	for _, arrow := range wb.Arrows {
		if (arrow.From == a && arrow.To == b) || (arrow.From == b && arrow.To == a) {
			out = append(out, arrow)
		}
	}
	return out
}
