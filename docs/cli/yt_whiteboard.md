## yt whiteboard

Show or edit whiteboards

### Synopsis

Show a whiteboard: its cards in reading order (top to bottom, left to right)
with their card ids and positions, then the arrows between them. Without a
board, list the whiteboards you can open.

The board is a name (case-insensitive; a part of the name works when only one
whiteboard has it), an id (579-1) or a whiteboard URL
(https://<host>/whiteboards/579-1).

A card is a note (text in a box), a free text label, an existing issue or an
existing article. Widgets added in YouTrack, such as an issue list, show with
their name and query; yt can move and remove them, not add them. Commands
that take a card accept its card id (576-12), the issue or article ID it
shows (PROJ-12), its whole text or widget name, or a part of the text only
one card has; commands that remove take the whole text only.

An arrow is plain (one way or both ways) or an issue link. YouTrack draws an
issue link between two issue cards on the board by itself; create and remove
those with "yt link" and "yt unlink".

The web app draws a board from a live copy the server makes when the board is
first opened, and does not follow later REST changes. Every yt command that
changes a board also updates that copy, so the change shows in the web app at
once, also to anyone who has the board open. "yt wb sync" repairs a board
changed by an older yt or another REST client.

Whiteboards are not in YouTrack's published REST API; yt uses the endpoints
the web app uses, which JetBrains may change without notice.

```
yt whiteboard [board] [flags]
```

### Examples

```
  # list whiteboards
  yt whiteboard

  # show one
  yt wb "Release plan"
  yt wb 579-1 --json
```

### Options

```
  -h, --help   help for whiteboard
```

### Options inherited from parent commands

```
      --json   output raw JSON
```

### SEE ALSO

* [yt](yt.md)	 - YouTrack CLI
* [yt whiteboard add](yt_whiteboard_add.md)	 - Add cards to a whiteboard
* [yt whiteboard connect](yt_whiteboard_connect.md)	 - Draw an arrow between two cards
* [yt whiteboard create](yt_whiteboard_create.md)	 - Create an empty whiteboard
* [yt whiteboard delete](yt_whiteboard_delete.md)	 - Delete a whiteboard
* [yt whiteboard disconnect](yt_whiteboard_disconnect.md)	 - Remove the arrows between two cards
* [yt whiteboard edit](yt_whiteboard_edit.md)	 - Change a card's text, note, colour or position
* [yt whiteboard list](yt_whiteboard_list.md)	 - List whiteboards
* [yt whiteboard remove](yt_whiteboard_remove.md)	 - Remove cards from a whiteboard
* [yt whiteboard rename](yt_whiteboard_rename.md)	 - Rename a whiteboard
* [yt whiteboard sync](yt_whiteboard_sync.md)	 - Make the web app show a whiteboard's current cards

