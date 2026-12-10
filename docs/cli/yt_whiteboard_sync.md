## yt whiteboard sync

Make the web app show a whiteboard's current cards

### Synopsis

Make the web app show a whiteboard's current cards and arrows.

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
or removing that very moment can be put back as it was.

```
yt whiteboard sync <board> [flags]
```

### Examples

```
  yt whiteboard sync 579-11
  yt wb sync "Release plan" --json
```

### Options

```
  -h, --help   help for sync
```

### Options inherited from parent commands

```
      --json   output raw JSON
```

### SEE ALSO

* [yt whiteboard](yt_whiteboard.md)	 - Show or edit whiteboards

