package cmd

import (
	"cmp"
	"fmt"

	"github.com/allbin/yt/internal/youtrack"
	"github.com/spf13/cobra"
)

var wbConnectBoth bool

var whiteboardConnectCmd = &cobra.Command{
	Use:   "connect <board> <from> <to>",
	Short: "Draw an arrow between two cards",
	Long: `Draw an arrow from one card to another, or with --both an arrow with a head
at each end. Two cards already joined by a plain arrow are refused, since
the board would show both.

The arrow is a drawing only. To link two issues, use "yt link": YouTrack then
draws the link between their cards by itself.`,
	Example: `  yt wb connect "Release plan" "Ship the API" "Migrate clients"
  yt wb connect "Release plan" PROJ-12 PROJ-14 --both`,
	Args: cobra.ExactArgs(3),
	RunE: runWhiteboardConnect,
}

var whiteboardDisconnectCmd = &cobra.Command{
	Use:   "disconnect <board> <card> <card>",
	Short: "Remove the arrows between two cards",
	Long: `Remove the plain arrows between two cards, in either direction. An arrow that
is an issue link is left alone: remove the link with "yt unlink", and the
arrow goes with it.`,
	Example: `  yt wb disconnect "Release plan" "Ship the API" "Migrate clients"`,
	Args:    cobra.ExactArgs(3),
	RunE:    runWhiteboardDisconnect,
}

func init() {
	whiteboardCmd.AddCommand(whiteboardConnectCmd, whiteboardDisconnectCmd)
	whiteboardConnectCmd.Flags().BoolVar(&wbConnectBoth, "both", false, "arrow heads at both ends")
}

// cardPair resolves two distinct cards on the board.
func cardPair(wb *youtrack.Whiteboard, a, b string, m youtrack.Match) (*youtrack.WhiteboardCard, *youtrack.WhiteboardCard, error) {
	from, err := wb.FindCard(a, m)
	if err != nil {
		return nil, nil, err
	}
	to, err := wb.FindCard(b, m)
	if err != nil {
		return nil, nil, err
	}
	if from.ID == to.ID {
		return nil, nil, fmt.Errorf("%q and %q are the same card %s", a, b, from.ID)
	}
	return from, to, nil
}

func runWhiteboardConnect(cmd *cobra.Command, args []string) error {
	wb, client, err := whiteboardAndClient(args[0], youtrack.MatchPart)
	if err != nil {
		return err
	}
	from, to, err := cardPair(wb, args[1], args[2], youtrack.MatchPart)
	if err != nil {
		return err
	}
	for _, a := range wb.ArrowsBetween(from.ID, to.ID) {
		if a.IsPlain() {
			return fmt.Errorf("%s and %s are already connected (arrow %s); nothing added", from.Name(), to.Name(), a.ID)
		}
	}
	err = changeBoard(client, wb, func(scope *youtrack.SyncScope) error {
		arrow, err := client.AddArrow(wb.ID, from.ID, to.ID, wbConnectBoth)
		if err != nil {
			return err
		}
		scope.Arrows = append(scope.Arrows, arrow.ID)
		return nil
	})
	if err != nil {
		return err
	}
	sep := "->"
	if wbConnectBoth {
		sep = "<->"
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "Connected %s %s %s\n", from.Name(), sep, to.Name())
	return err
}

func runWhiteboardDisconnect(cmd *cobra.Command, args []string) error {
	wb, client, err := whiteboardAndClient(args[0], youtrack.MatchWhole)
	if err != nil {
		return err
	}
	a, b, err := cardPair(wb, args[1], args[2], youtrack.MatchWhole)
	if err != nil {
		return err
	}
	between := wb.ArrowsBetween(a.ID, b.ID)
	var plain []youtrack.WhiteboardArrow
	for _, arrow := range between {
		if arrow.IsPlain() {
			plain = append(plain, arrow)
		}
	}
	if len(plain) == 0 {
		return noPlainArrow(wb, a, b, between)
	}
	err = changeBoard(client, wb, func(scope *youtrack.SyncScope) error {
		for _, arrow := range plain {
			scope.Arrows = append(scope.Arrows, arrow.ID)
			if err := client.RemoveArrow(wb.ID, arrow.ID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "Disconnected %s and %s\n", a.Name(), b.Name())
	return err
}

// noPlainArrow explains why nothing joining a and b can be disconnected: no
// arrow at all, an issue link (removed with yt unlink), or an arrow of a type
// yt does not know and so leaves alone.
func noPlainArrow(wb *youtrack.Whiteboard, a, b *youtrack.WhiteboardCard, between []youtrack.WhiteboardArrow) error {
	if len(between) == 0 {
		return fmt.Errorf("no arrow between %s and %s", a.Name(), b.Name())
	}
	arrow := between[0]
	if arrow.Type != youtrack.ArrowIssueLink {
		return fmt.Errorf("the arrow between %s and %s is of type %q, which yt does not remove; remove it in YouTrack", a.Name(), b.Name(), arrow.Type)
	}
	relation := cmp.Or(arrow.Phrase, arrow.LinkType)
	src, dst := wb.Card(arrow.From), wb.Card(arrow.To)
	if relation == "" || src == nil || dst == nil {
		return fmt.Errorf("the arrow between %s and %s is an issue link; remove it with yt unlink", a.Name(), b.Name())
	}
	return fmt.Errorf("the arrow between %s and %s is the issue link %q; remove it with: yt unlink %s %q %s",
		a.Name(), b.Name(), relation, src.Name(), relation, dst.Name())
}
