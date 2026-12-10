## yt whiteboard disconnect

Remove the arrows between two cards

### Synopsis

Remove the plain arrows between two cards, in either direction. An arrow that
is an issue link is left alone: remove the link with "yt unlink", and the
arrow goes with it.

```
yt whiteboard disconnect <board> <card> <card> [flags]
```

### Examples

```
  yt wb disconnect "Release plan" "Ship the API" "Migrate clients"
```

### Options

```
  -h, --help   help for disconnect
```

### Options inherited from parent commands

```
      --json   output raw JSON
```

### SEE ALSO

* [yt whiteboard](yt_whiteboard.md)	 - Show or edit whiteboards

