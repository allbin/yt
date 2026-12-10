## yt whiteboard edit

Change a card's text, note or position

### Synopsis

Change a card's text (note and text cards only: an issue or article card
shows its summary), its note (--note "" removes it), or move it with --at X,Y.

```
yt whiteboard edit <board> <card> [flags]
```

### Examples

```
  yt wb edit "Release plan" "Ship the API" --text "Ship the API v2"
  yt wb edit "Release plan" 576-12 --note "Blocked on review" --at 400,120
```

### Options

```
      --at string     move to X,Y
  -h, --help          help for edit
      --note string   new note ("" removes it)
      --text string   new text
```

### Options inherited from parent commands

```
      --json   output raw JSON
```

### SEE ALSO

* [yt whiteboard](yt_whiteboard.md)	 - Show or edit whiteboards

