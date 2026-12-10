## yt whiteboard remove

Remove cards from a whiteboard

### Synopsis

Remove cards from a whiteboard, with the arrows that touch them. A removed
note card's text is gone; removing an issue or article card leaves the issue
or article, and its links, as they are. Every card is looked up before any is
removed, so a mistyped one removes nothing.

```
yt whiteboard remove <board> <card>... [flags]
```

### Examples

```
  yt wb remove "Release plan" "Old idea" PROJ-12
```

### Options

```
  -h, --help   help for remove
```

### Options inherited from parent commands

```
      --json   output raw JSON
```

### SEE ALSO

* [yt whiteboard](yt_whiteboard.md)	 - Show or edit whiteboards

