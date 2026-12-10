## yt whiteboard delete

Delete a whiteboard

### Synopsis

Delete a whiteboard with all its cards and arrows. It cannot be undone, so
--yes is required, and the board is named by id, URL or whole name, never a
part of it. The issues and articles on it, and their links, stay as
they are.

```
yt whiteboard delete <board> [flags]
```

### Examples

```
  yt whiteboard delete 579-4 --yes
```

### Options

```
  -h, --help   help for delete
      --yes    confirm the permanent delete
```

### Options inherited from parent commands

```
      --json   output raw JSON
```

### SEE ALSO

* [yt whiteboard](yt_whiteboard.md)	 - Show or edit whiteboards

