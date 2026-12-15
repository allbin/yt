# yt

CLI for JetBrains YouTrack.

## Install

```bash
go install github.com/allbin/yt@latest
```

## Configuration

Set environment variables:

```bash
export YOUTRACK_URL=https://youtrack.example.com
export YOUTRACK_TOKEN=perm:your-token-here
```

Or create `~/.config/yt/config.yaml`:

```yaml
url: https://youtrack.example.com
token: perm:your-token-here
```

## Usage

```bash
# Fetch an issue (or auto-detect from git branch)
yt issue PROJ-123
yt issue

# Create, update, comment
yt issue create -p PROJ -s "Fix login bug"
yt issue update PROJ-123 --state "In Progress" -a me
yt issue comment PROJ-123 -m "Started working on this"

# List and filter issues
yt issue list -p PROJ -s "In Progress" -a me
yt issue list -q "tag: {Ready for QA} sort by: updated desc"
yt issue list -p PROJ -n 500 --json --compact   # one small object per issue

# Agile boards
yt board list
yt board HållKoll -a me
yt board HållKoll -s "In Review" --json
yt board 124-66            # by id or URL, for a board missing from the list
yt board https://example.youtrack.cloud/agiles/124-66/current

# Knowledge base articles
yt article list -p PROJ                    # tree of a project's articles
yt article list -q "mentions: PROJ-123"
yt article PROJ-A-12
yt article create --parent PROJ-A-3 -s "Planning 2026-11-03" -c @notes.md
yt article update PROJ-A-12 --append "- follow up in PROJ-123"
yt article update PROJ-A-12 --parent PROJ-A-3 --tag meeting
yt article update PROJ-A-12 --project OTHER   # move to another knowledge base, sub-articles too
yt attachment upload PROJ-A-12 whiteboard.jpg

# Git integration
yt branch PROJ-123         # creates proj-123-slugified-summary
yt branch PROJ-123 --no-slug

# Projects
yt project list

# Comments and history
yt issue comments PROJ-123
yt issue comment edit PROJ-123 4-3431 -m "Corrected text"
yt issue comment delete PROJ-123 4-3431 --yes
yt issue history PROJ-123 --kind field,comment
```

All commands support `--json` for structured output.
A board argument is a name (case-insensitive), id or URL. `yt board list` shows
only boards shared with you and leaves out one private to its owner; pass that
one by id or URL.

## Setup

```bash
# Shell completions (auto-detects shell)
yt install completion

# Claude Code skill
yt install skill
```

## Development

Requires Go 1.27+ and [just](https://github.com/casey/just).

```bash
just build    # build binary
just test     # run tests
just lint     # golangci-lint
just check    # lint + test
just docs     # regenerate CLI reference docs
just install  # go install
```
