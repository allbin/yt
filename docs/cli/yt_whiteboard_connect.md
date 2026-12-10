## yt whiteboard connect

Draw an arrow between two cards

### Synopsis

Draw an arrow from one card to another, or with --both an arrow with a head
at each end. Two cards already joined by a plain arrow are refused, since
the board would show both.

The arrow is a drawing only. To link two issues, use "yt link": YouTrack then
draws the link between their cards by itself.

```
yt whiteboard connect <board> <from> <to> [flags]
```

### Examples

```
  yt wb connect "Release plan" "Ship the API" "Migrate clients"
  yt wb connect "Release plan" PROJ-12 PROJ-14 --both
```

### Options

```
      --both   arrow heads at both ends
  -h, --help   help for connect
```

### Options inherited from parent commands

```
      --json   output raw JSON
```

### SEE ALSO

* [yt whiteboard](yt_whiteboard.md)	 - Show or edit whiteboards

