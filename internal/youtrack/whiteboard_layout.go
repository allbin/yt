package youtrack

import (
	"math"
	"strings"
	"unicode/utf8"
)

// The web app draws cards at these sizes; a card's own width and height of 0
// mean it sizes itself. A note card's height grows with its text, so its
// height is estimated from the text's length.
const (
	issueCardWidth    = 360
	issueCardHeight   = 132
	articleCardWidth  = 340
	articleCardHeight = 72
	noteCardWidth     = 240
	noteCardHeight    = 70
	noteLineHeight    = 20
	noteLineChars     = 26 // characters per line in a note card
	textCharWidth     = 8  // width of one character of a text card
	textHeight        = 24
	otherCardWidth    = 320
	otherCardHeight   = 200

	// cardGapX and cardGapY are the space left between a new card and its
	// neighbours: enough for an arrow and its head to stay readable.
	cardGapX = 160
	cardGapY = 80
)

// Size returns the card's width and height on the canvas, its own when set,
// otherwise what the web app draws for its kind.
func (c WhiteboardCard) Size() (w, h float64) {
	w, h = defaultSize(c.Kind, c.Text, c.Note)
	if c.Width > 0 {
		w = c.Width
	}
	if c.Height > 0 {
		h = c.Height
	}
	return w, h
}

func defaultSize(kind CardKind, text, note string) (w, h float64) {
	switch kind {
	case CardIssue:
		return issueCardWidth, issueCardHeight
	case CardArticle:
		return articleCardWidth, articleCardHeight
	case CardNote:
		extra := textLines(text) - 1
		if note != "" {
			extra += textLines(note)
		}
		return noteCardWidth, noteCardHeight + float64(extra)*noteLineHeight
	case CardText:
		return float64(max(utf8.RuneCountInString(text), 1) * textCharWidth), textHeight
	}
	return otherCardWidth, otherCardHeight
}

// textLines counts the lines s wraps to in a note card, each line break
// starting a new one.
func textLines(s string) int {
	n := 0
	for line := range strings.SplitSeq(s, "\n") {
		n += max(1, int(math.Ceil(float64(utf8.RuneCountInString(line))/noteLineChars)))
	}
	return n
}

// PlaceBelow returns where a new card goes when nothing says where: under
// every card on the board, lined up with the leftmost one. The first card of
// an empty board goes at 0,0.
func (wb *Whiteboard) PlaceBelow() (x, y float64) {
	if len(wb.Cards) == 0 {
		return 0, 0
	}
	x, bottom := math.Inf(1), math.Inf(-1)
	for _, c := range wb.Cards {
		_, h := c.Size()
		x = math.Min(x, c.X)
		bottom = math.Max(bottom, c.Y+h)
	}
	return x, bottom + cardGapY
}

// PlaceRightOf returns where a new card of size w×h goes to sit right of from:
// level with it, or lower down the first spot where it overlaps no card.
func (wb *Whiteboard) PlaceRightOf(from WhiteboardCard, w, h float64) (x, y float64) {
	fw, _ := from.Size()
	x, y = from.X+fw+cardGapX, from.Y
	for wb.overlaps(x, y, w, h) {
		y += cardGapY
	}
	return x, y
}

// overlaps reports whether a w×h box at x,y comes closer than cardGapY to any
// card.
func (wb *Whiteboard) overlaps(x, y, w, h float64) bool {
	const pad = cardGapY
	for _, c := range wb.Cards {
		cw, ch := c.Size()
		if x < c.X+cw+pad && c.X < x+w+pad && y < c.Y+ch+pad && c.Y < y+h+pad {
			return true
		}
	}
	return false
}

// NewCardSize returns the size a card about to be added will have.
func NewCardSize(n NewCard) (w, h float64) {
	return defaultSize(n.Kind, n.Text, n.Note)
}
