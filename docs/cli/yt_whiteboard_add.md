## yt whiteboard add

Add cards to a whiteboard

### Synopsis

Add a note card with text, a free text label (--plain), or existing issues
(--issue) and articles (--article). --issue and --article repeat to add
several cards in one go. An issue or article already on the board is refused,
so a board never shows it twice.

Placement: --at X,Y puts a single card there (X grows right, Y grows down;
"yt whiteboard <board>" shows each card's position). --from CARD puts the new
cards right of that card, stacked down where the space is taken, and draws an
arrow from it to each. Without either, cards go under everything on the
board, lined up on the left.

--note adds a longer note shown under a note card's text.

--color fills the cards with a colour from the web app's colour picker:
  green, teal, blue, pink   each as pale-, light-, plain, dark- or deep-
                            (pale-blue, light-blue, blue, dark-blue, deep-blue)
  yellow, amber, orange, red, dark-red
  beige, sand, rust, brown, dark-brown
  light-gray, gray, dark-gray, black
Note, text, issue and article cards show it; "yt wb <board>" and --json read
it back.

```
yt whiteboard add <board> [text] [flags]
```

### Examples

```
  # a note card
  yt wb add "Release plan" "Ship the API first"

  # a note with more detail, right of another card and connected from it
  yt wb add "Release plan" "Migrate clients" --from "Ship the API" --note "One client per sprint"

  # put issues on the board, in a column right of a card, each with an arrow from it
  yt wb add "Release plan" --issue PROJ-12 --issue PROJ-14 --from "Migrate clients"

  # an article at an exact spot
  yt wb add 579-1 --article PROJ-A-3 --at 0,400

  # a blue card
  yt wb add "Architecture" "API gateway" --color blue
```

### Options

```
      --article stringArray   add this article (repeatable)
      --at string             position X,Y of the card's top-left corner
      --color string          fill colour, such as blue or light-green
      --from string           place right of this card and draw an arrow from it
  -h, --help                  help for add
      --issue stringArray     add this issue (repeatable)
      --note string           longer note shown under a note card's text
      --plain                 add the text as a free label, without a card box
```

### Options inherited from parent commands

```
      --json   output raw JSON
```

### SEE ALSO

* [yt whiteboard](yt_whiteboard.md)	 - Show or edit whiteboards

