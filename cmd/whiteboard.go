package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/allbin/yt/internal/format"
	"github.com/allbin/yt/internal/youtrack"
	"github.com/spf13/cobra"
)

var whiteboardCmd = &cobra.Command{
	Use:     "whiteboard [board]",
	Aliases: []string{"wb"},
	Short:   "Show or edit whiteboards",
	Long: `Show a whiteboard: its cards in reading order (top to bottom, left to right)
with their card ids and positions, then the arrows between them. Without a
board, list the whiteboards you can open.

The board is a name (case-insensitive; a part of the name works when only one
whiteboard has it), an id (579-1) or a whiteboard URL
(https://<host>/whiteboards/579-1).

A card is a note (text in a box), a free text label, an existing issue or an
existing article. Widgets added in YouTrack, such as an issue list, show with
their name and query; yt can move and remove them, not add them. Commands
that take a card accept its card id (576-12), the issue or article ID it
shows (PROJ-12), its whole text or widget name, or a part of the text only
one card has; commands that remove take the whole text only.

An arrow is plain (one way or both ways) or an issue link. YouTrack draws an
issue link between two issue cards on the board by itself; create and remove
those with "yt link" and "yt unlink".

The web app draws a board from a live copy the server makes when the board is
first opened, and does not follow later REST changes. Every yt command that
changes a board also updates that copy, so the change shows in the web app at
once, also to anyone who has the board open. "yt wb sync" repairs a board
changed by an older yt or another REST client.

Whiteboards are not in YouTrack's published REST API; yt uses the endpoints
the web app uses, which JetBrains may change without notice.`,
	Example: `  # list whiteboards
  yt whiteboard

  # show one
  yt wb "Release plan"
  yt wb 579-1 --json`,
	Args: cobra.MaximumNArgs(1),
	RunE: runWhiteboard,
}

var whiteboardListCmd = &cobra.Command{
	Use:   "list [name]",
	Short: "List whiteboards",
	Long: `List the whiteboards you can open: your own and those shared with you, with
their ids and owners. A name narrows the list to whiteboards whose name
contains it, ignoring case.`,
	Example: `  yt whiteboard list
  yt whiteboard list release --json`,
	Args: cobra.MaximumNArgs(1),
	RunE: runWhiteboardList,
}

func init() {
	rootCmd.AddCommand(whiteboardCmd)
	whiteboardCmd.AddCommand(whiteboardListCmd)
}

func runWhiteboard(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return runWhiteboardList(cmd, nil)
	}
	client, err := apiFactory()
	if err != nil {
		return err
	}
	wb, err := client.GetWhiteboard(args[0], youtrack.MatchPart)
	if err != nil {
		return err
	}
	if jsonOutput {
		return format.JSON(cmd.OutOrStdout(), wb)
	}
	return format.Whiteboard(cmd.OutOrStdout(), wb)
}

func runWhiteboardList(cmd *cobra.Command, args []string) error {
	client, err := apiFactory()
	if err != nil {
		return err
	}
	boards, err := client.ListWhiteboards()
	if err != nil {
		return err
	}
	if len(args) > 0 {
		filter := strings.ToLower(args[0])
		kept := boards[:0]
		for _, b := range boards {
			if strings.Contains(strings.ToLower(b.Name), filter) {
				kept = append(kept, b)
			}
		}
		boards = kept
	}
	if jsonOutput {
		return format.JSON(cmd.OutOrStdout(), boards)
	}
	return format.WhiteboardList(cmd.OutOrStdout(), boards)
}

// changeBoard runs change, which changes wb through the REST API and names
// the cards and arrows it touched in scope, then brings those in the web
// app's live copy of wb in line, also after change failed part way. A failed
// sync is reported apart from change's own error: the change is saved, and
// repeating it would make it twice.
func changeBoard(client youtrack.API, wb *youtrack.Whiteboard, change func(scope *youtrack.SyncScope) error) error {
	var scope youtrack.SyncScope
	err := change(&scope)
	if len(scope.Cards)+len(scope.Arrows) == 0 {
		return err
	}
	if _, serr := client.SyncWhiteboard(wb.ID, &scope); serr != nil {
		serr = fmt.Errorf("the web app does not show this change yet: %w; do not repeat it, run: yt wb sync %s", serr, wb.ID)
		if err != nil {
			return fmt.Errorf("%w; also, %w", err, serr)
		}
		return fmt.Errorf("saved in YouTrack, but %w", serr)
	}
	return err
}

// whiteboardAndClient resolves the board a command names, matching its name
// as m says.
func whiteboardAndClient(ref string, m youtrack.Match) (*youtrack.Whiteboard, youtrack.API, error) {
	client, err := apiFactory()
	if err != nil {
		return nil, nil, err
	}
	wb, err := client.GetWhiteboard(ref, m)
	if err != nil {
		return nil, nil, err
	}
	return wb, client, nil
}

// parsePoint reads a canvas position written "X,Y".
func parsePoint(s string) (x, y float64, err error) {
	xs, ys, ok := strings.Cut(s, ",")
	if ok {
		x, err = strconv.ParseFloat(strings.TrimSpace(xs), 64)
	}
	if ok && err == nil {
		y, err = strconv.ParseFloat(strings.TrimSpace(ys), 64)
	}
	if !ok || err != nil {
		return 0, 0, fmt.Errorf("position %q: want X,Y, such as 400,120", s)
	}
	return x, y, nil
}

// cardLabel names a card in a one-line confirmation.
func cardLabel(c youtrack.WhiteboardCard) string {
	return fmt.Sprintf("%s %q", c.ID, c.Name())
}
