package cmd

import (
	"fmt"
	"strings"

	"github.com/allbin/yt/internal/format"
	"github.com/allbin/yt/internal/youtrack"
	"github.com/spf13/cobra"
)

var (
	updateState        string
	updateAssignee     string
	updatePriority     string
	updateType         string
	updateSubsystem    string
	updateSummary      string
	updateDescription  string
	updateTags         []string
	updateRemoveTags   []string
	updateCreateTag    bool
	updateFields       []string
	updateAddFields    []string
	updateRemoveFields []string
	updateBoard        string
	updateSprint       string
)

var updateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update a YouTrack issue",
	Long: `Update fields on a YouTrack issue.

Use --field to set any custom field by name, as "Name=Value". Values with
spaces need no escaping beyond shell quoting. Repeat --field with the same name
to set several values on a multi-value field; the list replaces the current
values. An empty value clears the field. To keep the current values of a
multi-value field, use --add-field and --remove-field instead.

--state, --assignee, --priority, --type and --subsystem are shorthands for
--field on those fields, so --subsystem also replaces. Assignee accepts "me",
a login or a name.

Values are checked against the field's allowed values before anything is
written ("yt project fields PROJ" lists them), and summary, description and
fields are saved in one request: either all of them change or none do.

--tag and --remove-tag name tags by their whole name: the exact name first,
then a case-insensitive match when only one tag has it. A name with no tag is
an error that lists the closest tags; --create-tag creates it instead. Tags
are written by ID and read back afterwards, so a tag that did not stick is an
error. Nothing goes through YouTrack's command language, so multi-word values
need only shell quoting; braces are refused.

The description accepts "@path" to read from a file or "-" to read from stdin,
which avoids shell mangling of multi-line text.

Use --board (with optional --sprint) to also place the issue on an agile board.

After a successful update the issue is fetched and displayed.

-s is the summary, as on "yt issue create"; the state has only --state.
Before v0.4.0, -s set the state and -S the summary. So that a script written
for the old flags does not retitle an issue to a state's name, a summary equal
to one of the issue's State values is refused unless --state is also given.
-S, -p (priority) and -t (type) still work but are deprecated.`,
	Example: `  # set state
  yt issue update PROJ-123 --state "In Progress"

  # update summary
  yt issue update PROJ-123 -s "New title"

  # update description
  yt issue update PROJ-123 -d "Updated description"

  # set assignee and priority
  yt issue update PROJ-123 -a me --priority Critical

  # set type
  yt issue update PROJ-123 --type Bug

  # set a multi-word value
  yt issue update PROJ-123 --type "User Story"

  # set subsystem
  yt issue update PROJ-123 --subsystem "Management UI"

  # set several values on a multi-value field
  yt issue update PROJ-123 --field "Subsystem=API" --field "Subsystem=Management UI"

  # add to / remove from a multi-value field, keeping other values
  yt issue update PROJ-123 --add-field "Subsystem=API" --remove-field "Subsystem=Mobile"

  # clear a field
  yt issue update PROJ-123 --field "Subsystem="

  # set arbitrary custom field
  yt issue update PROJ-123 --field "Severity=Critical"

  # add tags, including a multi-word one
  yt issue update PROJ-123 --tag tech-debt --tag "To be discussed"

  # create a tag that does not exist yet and apply it
  yt issue update PROJ-123 --tag "needs triage" --create-tag

  # remove a tag
  yt issue update PROJ-123 --remove-tag obsolete

  # read the description from a file
  yt issue update PROJ-123 -d @notes.md

  # place the issue on a board's current sprint
  yt issue update AX-812 --board AllTix

  # several changes at once
  yt issue update PROJ-123 -s "New title" --state "In Progress" -a me`,
	Args: cobra.ExactArgs(1),
	RunE: runIssueUpdate,
}

func init() {
	issueCmd.AddCommand(updateCmd)
	updateCmd.Flags().StringVar(&updateState, "state", "", "set issue state")
	updateCmd.Flags().StringVarP(&updateAssignee, "assignee", "a", "", "set assignee (supports 'me')")
	updateCmd.Flags().StringVarP(&updatePriority, "priority", "p", "", "set priority")
	updateCmd.Flags().StringVarP(&updateType, "type", "t", "", "set issue type")
	updateCmd.Flags().StringVar(&updateSubsystem, "subsystem", "", "set subsystem, replacing current values (see --add-field)")
	updateCmd.Flags().StringVarP(&updateSummary, "summary", "s", "", "set issue summary")
	// -S was the summary before -s took it over from --state; it lives on as
	// a hidden, deprecated alias.
	updateCmd.Flags().StringVarP(&updateSummary, summaryAlias, "S", "", "set issue summary")
	_ = updateCmd.Flags().MarkHidden(summaryAlias)
	_ = updateCmd.Flags().MarkShorthandDeprecated(summaryAlias, "use -s or --summary")
	_ = updateCmd.Flags().MarkShorthandDeprecated("priority", "use --priority (on create, -p is the project)")
	_ = updateCmd.Flags().MarkShorthandDeprecated("type", "use --type (on create, -t is a tag)")
	updateCmd.Flags().StringVarP(&updateDescription, "description", "d", "", "set issue description")
	updateCmd.Flags().StringArrayVar(&updateTags, "tag", nil, "add tag (repeatable)")
	updateCmd.Flags().StringArrayVar(&updateRemoveTags, "remove-tag", nil, "remove tag (repeatable)")
	updateCmd.Flags().BoolVar(&updateCreateTag, "create-tag", false, "create --tag names that do not exist yet")
	updateCmd.Flags().StringArrayVar(&updateFields, "field", nil, `set custom field as "Name=Value" (repeatable)`)
	updateCmd.Flags().StringArrayVar(&updateAddFields, "add-field", nil, `add a value to a multi-value field, as "Name=Value" (repeatable)`)
	updateCmd.Flags().StringArrayVar(&updateRemoveFields, "remove-field", nil, `remove a value from a multi-value field, as "Name=Value" (repeatable)`)
	updateCmd.Flags().StringVar(&updateBoard, "board", "", "add the issue to this agile board (name, id or URL)")
	updateCmd.Flags().StringVar(&updateSprint, "sprint", "", "sprint for --board (default: current)")

	_ = updateCmd.RegisterFlagCompletionFunc("state", completeFieldValues("State"))
	_ = updateCmd.RegisterFlagCompletionFunc("priority", completeFieldValues("Priority"))
	_ = updateCmd.RegisterFlagCompletionFunc("type", completeFieldValues("Type"))
	_ = updateCmd.RegisterFlagCompletionFunc("subsystem", completeFieldValues("Subsystem"))
	_ = updateCmd.RegisterFlagCompletionFunc("field", completeFieldFlag(true))
	_ = updateCmd.RegisterFlagCompletionFunc("add-field", completeFieldFlag(true))
	_ = updateCmd.RegisterFlagCompletionFunc("remove-field", completeFieldFlag(true))
}

// summaryAlias is the hidden flag behind the deprecated -S.
const summaryAlias = "summary-S"

func runIssueUpdate(cmd *cobra.Command, args []string) error {
	id := args[0]

	client, err := apiFactory()
	if err != nil {
		return err
	}

	// REST API: summary and description
	restFields := make(map[string]string)
	if cmd.Flags().Changed("summary") || cmd.Flags().Changed(summaryAlias) {
		restFields["summary"] = updateSummary
	}
	if cmd.Flags().Changed("description") {
		description, err := readTextArg(updateDescription, cmd.InOrStdin())
		if err != nil {
			return err
		}
		restFields["description"] = description
	}

	changes, err := updateFieldChanges(cmd)
	if err != nil {
		return err
	}

	tagsChanged := len(updateTags) > 0 || len(updateRemoveTags) > 0
	boardChanged := cmd.Flags().Changed("board")

	if len(restFields) == 0 && changes.empty() && !tagsChanged && !boardChanged {
		return fmt.Errorf("no fields to update; use --summary, --description, --state, --assignee, --priority, --type, --subsystem, --field, --add-field, --remove-field, --tag, --remove-tag, or --board")
	}

	// Resolved before any write, so a bad value changes nothing.
	var schema []youtrack.ProjectField
	summary, summaryChanged := restFields["summary"]
	if !changes.empty() || summaryChanged {
		if schema, err = client.ListIssueFields(id); err != nil {
			return err
		}
	}
	if summaryChanged && !cmd.Flags().Changed("state") {
		if err := refuseStateAsSummary(schema, summary); err != nil {
			return err
		}
	}
	var updates []youtrack.FieldUpdate
	if !changes.empty() {
		if updates, err = resolveUpdateFields(client, id, schema, changes); err != nil {
			return err
		}
	}
	tags, err := planTags(client, updateTags, updateCreateTag, updateRemoveTags)
	if err != nil {
		return err
	}

	// Summary, description and custom fields go in one request: the server
	// applies all of them or none.
	if len(restFields) > 0 || len(updates) > 0 {
		if err := client.UpdateIssueFields(id, restFields, updates); err != nil {
			return err
		}
	}

	// New tags are created only now, after every check and the field write
	// passed, so a failed update leaves no stray tag behind.
	addTags, err := tags.apply(client, id)
	if err != nil {
		return err
	}

	if boardChanged {
		if err := placeOnBoard(client, id, updateBoard, updateSprint); err != nil {
			return err
		}
	}

	issue, err := client.GetIssue(id)
	if err != nil {
		return err
	}
	if err := verifyTags(issue.IDReadable, issue.Tags, addTags, tags.remove); err != nil {
		return err
	}
	if boardChanged {
		// Best-effort: show resulting board membership; ignore lookup failures.
		if boards, err := client.IssueBoards(id); err == nil {
			issue.Boards = boards
		}
	}

	w := cmd.OutOrStdout()
	if jsonOutput {
		return format.JSON(w, issue)
	}
	return format.Issue(w, issue)
}

// updateFieldChanges collects the custom field flags. --state and the other
// shorthands are assignments to their fields, ahead of --field.
func updateFieldChanges(cmd *cobra.Command) (fieldChanges, error) {
	set, err := parseFieldArgs(updateFields)
	if err != nil {
		return fieldChanges{}, err
	}
	add, err := parseFieldArgs(updateAddFields)
	if err != nil {
		return fieldChanges{}, err
	}
	remove, err := parseFieldArgs(updateRemoveFields)
	if err != nil {
		return fieldChanges{}, err
	}
	shorthands := flagFieldArgs(cmd.Flags(),
		[2]string{"state", "State"},
		[2]string{"assignee", "Assignee"},
		[2]string{"priority", "Priority"},
		[2]string{"type", "Type"},
		[2]string{"subsystem", "Subsystem"},
	)
	return fieldChanges{set: append(shorthands, set...), add: add, remove: remove}, nil
}

// refuseStateAsSummary refuses a summary that names one of the issue's State
// values: before v0.4.0, update's -s set the state, so this is most likely an
// old script or habit, and writing it would retitle the issue.
func refuseStateAsSummary(schema []youtrack.ProjectField, summary string) error {
	state := findField(schema, "State")
	if state == nil {
		return nil
	}
	for _, v := range state.Values {
		if strings.EqualFold(v.Name, strings.TrimSpace(summary)) {
			return fmt.Errorf("%q is a State value, but -s sets the summary (before v0.4.0 it set the state); "+
				"to change the state, use --state %q; to retitle the issue to it anyway, also pass --state",
				summary, v.Name)
		}
	}
	return nil
}

// resolveUpdateFields resolves changes against the issue's fields. The issue
// is read only when add or remove need its current values.
func resolveUpdateFields(client youtrack.API, id string, schema []youtrack.ProjectField, changes fieldChanges) ([]youtrack.FieldUpdate, error) {
	var err error
	var issue *youtrack.Issue
	current := func(name string) []string {
		for _, cf := range issue.CustomFields {
			if cf.Name == name {
				return cf.Values()
			}
		}
		return nil
	}
	if len(changes.add) > 0 || len(changes.remove) > 0 {
		if issue, err = client.GetIssue(id); err != nil {
			return nil, err
		}
	}
	return fieldUpdates(client, schema, changes, current)
}
