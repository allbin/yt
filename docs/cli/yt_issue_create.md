## yt issue create

Create a new YouTrack issue

### Synopsis

Create a new issue in the specified YouTrack project. Requires a project
short name and summary. Optionally accepts a description.

The created issue is displayed after creation.

Use --field "Name=Value" to set any custom field; --state, --type,
--priority, --assignee and --subsystem are shorthands for those fields. Repeat --field
with the same name to set several values on a multi-value field. Values are
checked against the project's allowed values ("yt project fields PROJ") and
sent with the create request, so a bad value creates nothing. A field the
project requires and gives no default (often State) must be set; leaving it
out is an error that names the flag and the allowed values.

Use --tag to tag the issue. Tags match as on update: the exact name first,
then a case-insensitive match when only one tag has it; a name with no tag is
an error listing the closest tags, unless --create-tag creates it. Existing
tags go in the create request with the fields; a tag made by --create-tag is
created and applied once the issue exists. All are read back afterwards.

Use --link "relation=ID" to link it to other issues ("yt link types" lists
the relations).

Tags made by --create-tag, links and board placement are applied after the
issue exists. If one of them
fails, the created issue is still printed and the error names its ID: finish
it with "yt issue update" or "yt link" rather than creating it again.

The description accepts "@path" to read from a file or "-" to read from stdin,
which avoids shell mangling of multi-line text.

Use --board (with optional --sprint) to place the new issue on an agile board,
or --like to mirror another issue's board and sprint.

Use --parent <id> to create the issue as a subtask of another issue: it adds
a "subtask of" link to the parent and places the new issue on the parent's
board and sprint in one step -- the common "subtask on the parent's board"
workflow. When --board is also given it overrides the parent's board.

```
yt issue create [flags]
```

### Examples

```
  # create a minimal issue
  yt issue create -p PROJ -s "Fix login bug"

  # create with description
  yt issue create -p PROJ -s "Add dark mode" -d "Support system-level dark mode preference"

  # read the description from a file
  yt issue create -p PROJ -s "Big writeup" -d @notes.md

  # read the description from stdin
  cat notes.md | yt issue create -p PROJ -s "Big writeup" -d -

  # set the state, for a project that requires one
  yt issue create -p PROJ -s "Plan the API" --state Submitted

  # set type and subsystem (quote multi-word values)
  yt issue create -p PROJ -s "Fix API auth" --type "User Story" --subsystem "Management UI"

  # create with custom field
  yt issue create -p PROJ -s "Critical outage" --field "Severity=Critical"

  # several values on a multi-value field
  yt issue create -p PROJ -s "Shared fix" --field "Subsystem=API" --field "Subsystem=Management UI"

  # link to other issues on creation
  yt issue create -p PROJ -s "Follow-up" --link depends-on=PROJ-12 --link relates=PROJ-7

  # create with tags, including a multi-word one
  yt issue create -p PROJ -s "Fix stale state" -t tech-debt -t "To be discussed"

  # place the new issue on a board's current sprint
  yt issue create -p AX -s "Subtask" --board AllTix

  # mirror another issue's board+sprint without linking
  yt issue create -p AX -s "Subtask" --like AX-332

  # create a subtask: link to the parent AND share its board+sprint
  yt issue create -p AX -s "Subtask" --parent AX-332

  # output as JSON
  yt issue create -p PROJ -s "New feature" --json
```

### Options

```
  -a, --assignee string      set assignee (supports 'me')
      --board string         add the issue to this agile board (name, id or URL)
      --create-tag           create --tag names that do not exist yet
  -d, --description string   issue description (@file or - for stdin)
      --field stringArray    set custom field as "Name=Value" (repeatable)
  -h, --help                 help for create
      --like string          mirror another issue's board and sprint
      --link stringArray     link to an issue as "relation=ID", e.g. depends-on=AX-3 (repeatable)
      --parent string        make the issue a subtask of this issue and share its board
      --priority string      set priority
  -p, --project string       project short name (required)
      --sprint string        sprint for --board (default: current)
      --state string         set issue state
      --subsystem string     set subsystem
  -s, --summary string       issue summary (required)
  -t, --tag stringArray      add tag (repeatable)
      --type string          set issue type
```

### Options inherited from parent commands

```
      --json   output raw JSON
```

### SEE ALSO

* [yt issue](yt_issue.md)	 - Show or manage YouTrack issues

