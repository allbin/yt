## yt whiteboard edit

Change a card's text, note, colour or position

### Synopsis

Change a card's text (note and text cards only: an issue or article card
shows its summary), its note (--note "" removes it), its colour (--color ""
or --color none removes it; "yt wb add --help" names the colours), or move it
with --at X,Y.

```
yt whiteboard edit <board> <card> [flags]
```

### Examples

```
  yt wb edit "Release plan" "Ship the API" --text "Ship the API v2"
  yt wb edit "Release plan" 576-12 --note "Blocked on review" --at 400,120
  yt wb edit "Architecture" "API gateway" --color dark-blue
  yt wb edit "Architecture" PROJ-12 --color none
```

### Options

```
      --at string      move to X,Y
      --color string   new fill colour ("" or none removes it)
  -h, --help           help for edit
      --note string    new note ("" removes it)
      --text string    new text
```

### Options inherited from parent commands

```
      --json   output raw JSON
```

### SEE ALSO

* [yt whiteboard](yt_whiteboard.md)	 - Show or edit whiteboards

