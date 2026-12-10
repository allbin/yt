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

func init() {
	whiteboardCmd.AddCommand(whiteboardCreateCmd, whiteboardRenameCmd, whiteboardDeleteCmd)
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
