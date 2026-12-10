package cmd

import (
	"fmt"

	"github.com/allbin/yt/internal/format"
	"github.com/allbin/yt/internal/youtrack"
	"github.com/spf13/cobra"
)

var whiteboardDeleteYes bool

var whiteboardCreateCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create an empty whiteboard",
	Long: `Create an empty whiteboard owned by you and pinned to your whiteboard list,
as the web app does. Only you can open it until you share it in YouTrack.`,
	Example: `  yt whiteboard create "Release plan"`,
	Args:    cobra.ExactArgs(1),
	RunE:    runWhiteboardCreate,
}

var whiteboardRenameCmd = &cobra.Command{
	Use:     "rename <board> <name>",
	Short:   "Rename a whiteboard",
	Long:    `Give a whiteboard a new name.`,
	Example: `  yt whiteboard rename 579-1 "Release plan 2027"`,
	Args:    cobra.ExactArgs(2),
	RunE:    runWhiteboardRename,
}

var whiteboardDeleteCmd = &cobra.Command{
	Use:   "delete <board>",
	Short: "Delete a whiteboard",
	Long: `Delete a whiteboard with all its cards and arrows. It cannot be undone, so
--yes is required, and the board is named by id, URL or whole name, never a
part of it. The issues and articles on it, and their links, stay as
they are.`,
	Example: `  yt whiteboard delete 579-4 --yes`,
	Args:    cobra.ExactArgs(1),
	RunE:    runWhiteboardDelete,
}

var whiteboardSyncCmd = &cobra.Command{
	Use:   "sync <board>",
	Short: "Make the web app show a whiteboard's current cards",
	Long: `Make the web app show a whiteboard's current cards and arrows.

The web app draws a board from a live copy the server makes when the board is
first opened, and does not follow later REST changes. A change made through
the REST API alone, such as by yt up to v0.2.0, is saved but does not show
there. The server may rebuild the copy later, adding such cards but keeping
removed ones; sync then only removes.
Sync adds to the copy the cards and arrows it lacks, removes the ones the
board no longer has, and updates the text, note, colour and position of the
rest. Whoever has the board open sees the change at once.

Commands that change a board sync what they changed by themselves; run this
to repair a board, or after one of them reports that the sync failed. Run it
while no one is editing the board in the web app: a card someone is moving
or removing that very moment can be put back as it was.`,
	Example: `  yt whiteboard sync 579-11
  yt wb sync "Release plan" --json`,
	Args: cobra.ExactArgs(1),
	RunE: runWhiteboardSync,
}

func init() {
	whiteboardCmd.AddCommand(whiteboardCreateCmd, whiteboardRenameCmd, whiteboardDeleteCmd, whiteboardSyncCmd)
	whiteboardDeleteCmd.Flags().BoolVar(&whiteboardDeleteYes, "yes", false, "confirm the permanent delete")
}

func runWhiteboardCreate(cmd *cobra.Command, args []string) error {
	client, err := apiFactory()
	if err != nil {
		return err
	}
	wb, err := client.CreateWhiteboard(args[0])
	if err != nil {
		return err
	}
	if jsonOutput {
		return format.JSON(cmd.OutOrStdout(), wb)
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "Created whiteboard %s %s\n", wb.ID, wb.Name)
	return err
}

func runWhiteboardRename(cmd *cobra.Command, args []string) error {
	wb, client, err := whiteboardAndClient(args[0], youtrack.MatchPart)
	if err != nil {
		return err
	}
	if err := client.RenameWhiteboard(wb.ID, args[1]); err != nil {
		return err
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "Renamed whiteboard %s from %q to %q\n", wb.ID, wb.Name, args[1])
	return err
}

func runWhiteboardSync(cmd *cobra.Command, args []string) error {
	wb, client, err := whiteboardAndClient(args[0], youtrack.MatchPart)
	if err != nil {
		return err
	}
	s, err := client.SyncWhiteboard(wb.ID, nil)
	if err != nil {
		return err
	}
	w := cmd.OutOrStdout()
	if jsonOutput {
		return format.JSON(w, s)
	}
	if !s.Changed() {
		_, err = fmt.Fprintf(w, "Whiteboard %s %s was already in sync\n", wb.ID, wb.Name)
		return err
	}
	_, err = fmt.Fprintf(w, "Synced whiteboard %s %s: %d added, %d updated, %d removed\n", wb.ID, wb.Name, s.Added, s.Updated, s.Removed)
	return err
}

func runWhiteboardDelete(cmd *cobra.Command, args []string) error {
	wb, client, err := whiteboardAndClient(args[0], youtrack.MatchWhole)
	if err != nil {
		return err
	}
	if !whiteboardDeleteYes {
		return fmt.Errorf("deleting whiteboard %s %q with its %d cards cannot be undone; rerun with --yes", wb.ID, wb.Name, len(wb.Cards))
	}
	if err := client.DeleteWhiteboard(wb.ID); err != nil {
		return err
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "Deleted whiteboard %s %s\n", wb.ID, wb.Name)
	return err
}
