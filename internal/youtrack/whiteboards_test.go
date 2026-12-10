package youtrack

import (
	"strings"
	"testing"
)

func TestFindCard(t *testing.T) {
	wb := &Whiteboard{Name: "Plan", Cards: []WhiteboardCard{
		{ID: "576-1", Kind: CardNote, Text: "Ship the API"},
		{ID: "576-2", Kind: CardNote, Text: "Ship"},
		{ID: "576-3", Kind: CardIssue, Issue: &CardEntity{IDReadable: "AX-12"}},
		{ID: "576-4", Kind: CardText, Text: "Migrate clients"},
		{ID: "576-5", Kind: CardNote, Text: "Migrate servers"},
	}}
	tests := []struct {
		ref     string
		want    string
		wantErr string
	}{
		{ref: "576-4", want: "576-4"},
		{ref: "ax-12", want: "576-3"},
		{ref: "ship", want: "576-2"},    // a whole text beats a part of another
		{ref: "the api", want: "576-1"}, // the only card with this part
		{ref: "migrate", wantErr: "matches 2 cards"},
		{ref: "nothing", wantErr: "no card"},
	}
	for _, tt := range tests {
		t.Run(tt.ref, func(t *testing.T) {
			c, err := wb.FindCard(tt.ref)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("err = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if c.ID != tt.want {
				t.Errorf("found %s, want %s", c.ID, tt.want)
			}
		})
	}
}

func TestPlaceRightOfStepsDownPastTakenSpace(t *testing.T) {
	from := WhiteboardCard{ID: "1", Kind: CardNote, Text: "Start"}
	wb := &Whiteboard{Cards: []WhiteboardCard{
		from,
		// Right where a card right of Start would go.
		{ID: "2", Kind: CardIssue, Issue: &CardEntity{IDReadable: "AX-1"}, X: 400, Y: 0},
	}}

	w, h := NewCardSize(NewCard{Kind: CardIssue})
	x, y := wb.PlaceRightOf(from, w, h)
	if x != 400 {
		t.Errorf("x = %g, want 400: the start card's width plus the gap", x)
	}
	if wb.overlaps(x, y, w, h) || y <= 132 {
		t.Errorf("placed at %g,%g, which overlaps the issue card at 400,0", x, y)
	}
}
