package format

import (
	"cmp"
	"fmt"
	"io"
	"math"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"

	"github.com/allbin/yt/internal/youtrack"
)

func WhiteboardList(w io.Writer, boards []youtrack.Whiteboard) error {
	if len(boards) == 0 {
		_, err := fmt.Fprintln(w, StyleDim.Render("No whiteboards found."))
		return err
	}

	t := newTable("ID", "NAME", "OWNER").
		StyleFunc(func(row, col int) lipgloss.Style {
			s := lipgloss.NewStyle().Padding(0, 1)
			if row == table.HeaderRow {
				return s.Bold(true).Foreground(ColorAccent)
			}
			if col == 1 {
				return s.Bold(true)
			}
			return s
		})
	for _, b := range boards {
		t.Row(b.ID, b.Name, userName(b.Owner))
	}

	_, err := fmt.Fprintln(w, t.Render())
	return err
}

// Whiteboard renders the cards in reading order, top to bottom and left to
// right, then the arrows between them by card name.
func Whiteboard(w io.Writer, wb *youtrack.Whiteboard) error {
	ew := &errWriter{w: w}

	ew.printf("%s  %s\n", StyleID.Render(wb.ID), StyleBold.Render(wb.Name))
	if wb.Owner != nil {
		ew.printf("  %s %s\n", StyleLabel.Render("Owner"), userName(wb.Owner))
	}

	ew.println()
	if len(wb.Cards) == 0 {
		ew.println(StyleDim.Render("No cards."))
		return ew.err
	}
	cards := slices.Clone(wb.Cards)
	slices.SortStableFunc(cards, func(a, b youtrack.WhiteboardCard) int {
		return cmp.Or(cmp.Compare(a.Y, b.Y), cmp.Compare(a.X, b.X))
	})
	idWidth := 0
	for _, c := range cards {
		idWidth = max(idWidth, len(c.ID))
	}
	ew.println(StyleBold.Render(fmt.Sprintf("Cards (%d)", len(cards))))
	for _, c := range cards {
		id := StyleID.Render(c.ID) + strings.Repeat(" ", idWidth-len(c.ID))
		line := cardLine(c)
		if c.Color != "" {
			line += "  " + StyleDim.Render("["+c.Color+"]")
		}
		ew.printf("  %s  %s  %s\n", id, line, StyleDim.Render(position(c.X, c.Y)))
		if c.Note != "" {
			indent := strings.Repeat(" ", idWidth+4)
			for line := range strings.SplitSeq(strings.TrimSpace(c.Note), "\n") {
				ew.printf("%s%s\n", indent, StyleDim.Render(line))
			}
		}
	}

	if len(wb.Arrows) > 0 {
		ew.println()
		ew.println(StyleBold.Render(fmt.Sprintf("Arrows (%d)", len(wb.Arrows))))
		for _, a := range wb.Arrows {
			ew.printf("  %s\n", arrowLine(wb, a))
		}
	}
	return ew.err
}

func cardLine(c youtrack.WhiteboardCard) string {
	entity := func(e *youtrack.CardEntity, kind string) string {
		s := StyleBold.Render(e.IDReadable) + " " + e.Summary
		if e.Resolved {
			s += StyleDim.Render(" (resolved)")
		}
		return StyleDim.Render(kind+" ") + s
	}
	switch {
	case c.Issue != nil:
		return entity(c.Issue, "issue")
	case c.Article != nil:
		return entity(c.Article, "article")
	case c.Widget != nil:
		s := StyleDim.Render("widget ") + StyleBold.Render(cmp.Or(c.Widget.Name, c.Widget.ID))
		if c.Widget.Title != "" {
			s += " " + c.Widget.Title
		}
		if c.Widget.Query != "" {
			s += " " + StyleDim.Render(c.Widget.Query)
		}
		return s
	case c.Kind == youtrack.CardNote:
		return c.Text
	}
	return StyleDim.Render(string(c.Kind)+" ") + c.Text
}

func arrowLine(wb *youtrack.Whiteboard, a youtrack.WhiteboardArrow) string {
	name := func(id string) string {
		if c := wb.Card(id); c != nil {
			return truncate(c.Name(), 40)
		}
		return id
	}
	from, to := StyleBold.Render(name(a.From)), StyleBold.Render(name(a.To))
	switch {
	case a.Type == youtrack.ArrowIssueLink:
		return fmt.Sprintf("%s %s %s  %s", from, cmp.Or(a.Phrase, a.LinkType), to, StyleDim.Render("(issue link)"))
	case a.Type == youtrack.ArrowTwoWay:
		return from + " <-> " + to
	case a.Type != youtrack.ArrowOneWay:
		return fmt.Sprintf("%s -> %s  %s", from, to, StyleDim.Render("("+string(a.Type)+")"))
	}
	return from + " -> " + to
}

func truncate(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n-1]) + "…"
}

func position(x, y float64) string {
	return fmt.Sprintf("at %g,%g", math.Round(x), math.Round(y))
}
