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
		{ID: "576-6", Kind: CardWidget, Widget: &BoardWidget{ID: "276-5", Name: "Issue List"}},
	}}
	tests := []struct {
		ref     string
		m       Match
		want    string
		wantErr string
	}{
		{ref: "576-4", want: "576-4"},
		{ref: "ax-12", want: "576-3"},
		{ref: "ship", want: "576-2"},    // a whole text beats a part of another
		{ref: "the api", want: "576-1"}, // the only card with this part
		{ref: "migrate", wantErr: "matches 2 cards"},
		{ref: "nothing", wantErr: "no card"},
		{ref: "issue list", m: MatchWhole, want: "576-6"},
		// Commands that delete take no part: "Ship" must not reach "Ship v2"
		// once "Ship" is gone.
		{ref: "the api", m: MatchWhole, wantErr: "no card"},
	}
	for _, tt := range tests {
		t.Run(tt.ref, func(t *testing.T) {
			c, err := wb.FindCard(tt.ref, tt.m)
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

func TestWhiteboardIDRefusesUnsafeReferences(t *testing.T) {
	c := NewClient("https://ours.youtrack.cloud", "token")
	for _, ref := range []string{
		"https://theirs.youtrack.cloud/whiteboards/579-1", // same id names another board here
		"  ",
	} {
		if id, err := c.whiteboardID(ref, MatchPart); err == nil {
			t.Errorf("%q resolved to %s, want refused", ref, id)
		}
	}
	if id, err := c.whiteboardID("https://ours.youtrack.cloud/whiteboards/579-1", MatchPart); err != nil || id != "579-1" {
		t.Errorf("own URL = %q, %v; want 579-1", id, err)
	}
}

func TestMatchWhiteboardRefusesSameName(t *testing.T) {
	boards := []Whiteboard{{ID: "579-1", Name: "Plan"}, {ID: "579-2", Name: "plan"}, {ID: "579-3", Name: "Plan B"}}
	if wb, err := MatchWhiteboard(boards, "Plan", MatchPart); err == nil {
		t.Errorf("picked %s, want two boards named Plan refused", wb.ID)
	}
}

func TestNoteHeightCountsLineBreaks(t *testing.T) {
	_, oneLine := defaultSize(CardNote, "a", "")
	_, threeLines := defaultSize(CardNote, "a\nb\nc", "")
	if threeLines != oneLine+2*noteLineHeight {
		t.Errorf("three short lines = %g high, want %g", threeLines, oneLine+2*noteLineHeight)
	}
}

func TestWidgetSettings(t *testing.T) {
	// An issue list's settings as YouTrack stores them: the widget's config is
	// a JSON string inside the JSON.
	settings := `{"customWidgetConfig":"{\"search\":\"#Unresolved\",\"context\":{\"shortName\":\"FB\",\"query\":\"project: Färdbevis\"},\"title\":\"Open\",\"refreshPeriod\":600}"}`
	title, query := widgetSettings(settings)
	if title != "Open" || query != "project: Färdbevis #Unresolved" {
		t.Errorf("title %q, query %q", title, query)
	}
}
