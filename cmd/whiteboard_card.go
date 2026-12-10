package cmd

import (
	"fmt"
	"slices"
	"strings"

	"github.com/allbin/yt/internal/format"
	"github.com/allbin/yt/internal/youtrack"
	"github.com/spf13/cobra"
)

var (
	wbAddIssues   []string
	wbAddArticles []string
	wbAddPlain    bool
	wbAddNote     string
	wbAddAt       string
	wbAddFrom     string
	wbAddColor    string

	wbEditText  string
	wbEditNote  string
	wbEditAt    string
	wbEditColor string
)

var whiteboardAddCmd = &cobra.Command{
	Use:   "add <board> [text]",
	Short: "Add cards to a whiteboard",
	Long: `Add a note card with text, a free text label (--plain), or existing issues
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
it back.`,
	Example: `  # a note card
  yt wb add "Release plan" "Ship the API first"

  # a note with more detail, right of another card and connected from it
  yt wb add "Release plan" "Migrate clients" --from "Ship the API" --note "One client per sprint"

  # put issues on the board, in a column right of a card, each with an arrow from it
  yt wb add "Release plan" --issue PROJ-12 --issue PROJ-14 --from "Migrate clients"

  # an article at an exact spot
  yt wb add 579-1 --article PROJ-A-3 --at 0,400

  # a blue card
  yt wb add "Architecture" "API gateway" --color blue`,
	Args: cobra.RangeArgs(1, 2),
	RunE: runWhiteboardAdd,
}

var whiteboardEditCmd = &cobra.Command{
	Use:   "edit <board> <card>",
	Short: "Change a card's text, note, colour or position",
	Long: `Change a card's text (note and text cards only: an issue or article card
shows its summary), its note (--note "" removes it), its colour (--color ""
or --color none removes it; "yt wb add --help" names the colours), or move it
with --at X,Y.`,
	Example: `  yt wb edit "Release plan" "Ship the API" --text "Ship the API v2"
  yt wb edit "Release plan" 576-12 --note "Blocked on review" --at 400,120
  yt wb edit "Architecture" "API gateway" --color dark-blue
  yt wb edit "Architecture" PROJ-12 --color none`,
	Args: cobra.ExactArgs(2),
	RunE: runWhiteboardEdit,
}

var whiteboardRemoveCmd = &cobra.Command{
	Use:     "remove <board> <card>...",
	Aliases: []string{"rm"},
	Short:   "Remove cards from a whiteboard",
	Long: `Remove cards from a whiteboard, with the arrows that touch them. A removed
note card's text is gone; removing an issue or article card leaves the issue
or article, and its links, as they are. Every card is looked up before any is
removed, so a mistyped one removes nothing.`,
	Example: `  yt wb remove "Release plan" "Old idea" PROJ-12`,
	Args:    cobra.MinimumNArgs(2),
	RunE:    runWhiteboardRemove,
}

func init() {
	whiteboardCmd.AddCommand(whiteboardAddCmd, whiteboardEditCmd, whiteboardRemoveCmd)

	f := whiteboardAddCmd.Flags()
	f.StringArrayVar(&wbAddIssues, "issue", nil, "add this issue (repeatable)")
	f.StringArrayVar(&wbAddArticles, "article", nil, "add this article (repeatable)")
	f.BoolVar(&wbAddPlain, "plain", false, "add the text as a free label, without a card box")
	f.StringVar(&wbAddNote, "note", "", "longer note shown under a note card's text")
	f.StringVar(&wbAddAt, "at", "", "position X,Y of the card's top-left corner")
	f.StringVar(&wbAddFrom, "from", "", "place right of this card and draw an arrow from it")
	f.StringVar(&wbAddColor, "color", "", "fill colour, such as blue or light-green")
	whiteboardAddCmd.MarkFlagsMutuallyExclusive("at", "from")

	f = whiteboardEditCmd.Flags()
	f.StringVar(&wbEditText, "text", "", "new text")
	f.StringVar(&wbEditNote, "note", "", `new note ("" removes it)`)
	f.StringVar(&wbEditAt, "at", "", "move to X,Y")
	f.StringVar(&wbEditColor, "color", "", `new fill colour ("" or none removes it)`)
	whiteboardEditCmd.MarkFlagsOneRequired("text", "note", "at", "color")
}

// addedCards is the JSON form of what "yt whiteboard add" made.
type addedCards struct {
	Cards  []youtrack.WhiteboardCard  `json:"cards"`
	Arrows []youtrack.WhiteboardArrow `json:"arrows,omitempty"`
}

func runWhiteboardAdd(cmd *cobra.Command, args []string) error {
	// An unset shell variable passed as --from "$CARD" must not fall back to
	// another placement.
	for _, name := range []string{"from", "at"} {
		if f := cmd.Flags().Lookup(name); f.Changed && strings.TrimSpace(f.Value.String()) == "" {
			return fmt.Errorf("--%s is empty", name)
		}
	}
	cards, err := newCards(args[1:])
	if err != nil {
		return err
	}
	wb, client, err := whiteboardAndClient(args[0], youtrack.MatchPart)
	if err != nil {
		return err
	}
	if err := refuseDuplicates(wb, cards); err != nil {
		return err
	}

	// from is a copy: appending the new cards may move the board's slice.
	var from *youtrack.WhiteboardCard
	if wbAddFrom != "" {
		c, err := wb.FindCard(wbAddFrom, youtrack.MatchPart)
		if err != nil {
			return err
		}
		f := *c
		from = &f
	}
	if wbAddAt != "" {
		x, y, err := parsePoint(wbAddAt)
		if err != nil {
			return err
		}
		cards[0].X, cards[0].Y = x, y
	}

	var out addedCards
	err = changeBoard(client, wb, func(scope *youtrack.SyncScope) error {
		err := addCards(cmd, client, wb, cards, from, &out)
		for _, c := range out.Cards {
			scope.Cards = append(scope.Cards, c.ID)
		}
		for _, a := range out.Arrows {
			scope.Arrows = append(scope.Arrows, a.ID)
		}
		return err
	})
	// What was added is shown even when the sync failed after it, so the
	// cards are known and not added again.
	if jsonOutput && (err == nil || len(out.Cards) > 0) {
		if jerr := format.JSON(cmd.OutOrStdout(), out); jerr != nil && err == nil {
			return jerr
		}
	}
	return err
}

// addCards adds cards to wb, from from with an arrow to each when from is
// set, recording what it made in out.
func addCards(cmd *cobra.Command, client youtrack.API, wb *youtrack.Whiteboard, cards []youtrack.NewCard, from *youtrack.WhiteboardCard, out *addedCards) error {
	w := cmd.OutOrStdout()
	for _, n := range cards {
		switch {
		case from != nil:
			cw, ch := youtrack.NewCardSize(n)
			n.X, n.Y = wb.PlaceRightOf(*from, cw, ch)
		case wbAddAt == "":
			n.X, n.Y = wb.PlaceBelow()
		}
		card, err := client.AddCard(wb.ID, n)
		if err != nil {
			return addFailed(*out, err)
		}
		// Later cards are placed around this one.
		wb.Cards = append(wb.Cards, *card)
		out.Cards = append(out.Cards, *card)
		if !jsonOutput {
			if _, err := fmt.Fprintf(w, "Added %s at %g,%g\n", cardLabel(*card), card.X, card.Y); err != nil {
				return err
			}
		}
		if from == nil {
			continue
		}
		arrow, err := client.AddArrow(wb.ID, from.ID, card.ID, false)
		if err != nil {
			return addFailed(*out, fmt.Errorf("arrow to card %s: %w; draw it with: yt wb connect %s %s %s", card.ID, err, wb.ID, from.ID, card.ID))
		}
		out.Arrows = append(out.Arrows, *arrow)
		if !jsonOutput {
			if _, err := fmt.Fprintf(w, "Connected %s -> %s\n", from.Name(), card.Name()); err != nil {
				return err
			}
		}
	}
	return nil
}

// addFailed reports a failure part way through an add, naming the cards
// already on the board so a retry does not add them twice.
func addFailed(done addedCards, err error) error {
	if len(done.Cards) == 0 {
		return err
	}
	ids := make([]string, len(done.Cards))
	for i, c := range done.Cards {
		ids[i] = cardLabel(c)
	}
	return fmt.Errorf("added %s, then failed: %w", strings.Join(ids, ", "), err)
}

// newCards turns the add command's text argument and flags into the cards to
// add, refusing combinations that make no sense before anything is read.
func newCards(text []string) ([]youtrack.NewCard, error) {
	entities := len(wbAddIssues) + len(wbAddArticles)
	switch {
	case len(text) == 0 && entities == 0:
		return nil, fmt.Errorf("give the card's text, or --issue or --article")
	case len(text) > 0 && entities > 0:
		return nil, fmt.Errorf("give either text or --issue/--article, not both; add them in separate commands")
	case entities > 0 && (wbAddPlain || wbAddNote != ""):
		return nil, fmt.Errorf("--plain and --note apply to a text card only; an issue or article card shows its own summary")
	case wbAddPlain && wbAddNote != "":
		return nil, fmt.Errorf("--note applies to a note card, not a --plain label")
	case wbAddAt != "" && entities > 1:
		return nil, fmt.Errorf("--at places a single card; drop it to stack the cards, or add them one at a time")
	}
	if _, err := youtrack.CardColorID(wbAddColor); err != nil {
		return nil, err
	}

	if len(text) > 0 {
		if strings.TrimSpace(text[0]) == "" {
			return nil, fmt.Errorf("the card's text is empty")
		}
		kind := youtrack.CardNote
		if wbAddPlain {
			kind = youtrack.CardText
		}
		return []youtrack.NewCard{{Kind: kind, Text: text[0], Note: wbAddNote, Color: wbAddColor}}, nil
	}
	var cards []youtrack.NewCard
	for _, id := range wbAddIssues {
		cards = append(cards, youtrack.NewCard{Kind: youtrack.CardIssue, IssueID: strings.ToUpper(id), Color: wbAddColor})
	}
	for _, id := range wbAddArticles {
		id, err := articleIDArg(id)
		if err != nil {
			return nil, err
		}
		cards = append(cards, youtrack.NewCard{Kind: youtrack.CardArticle, ArticleID: id, Color: wbAddColor})
	}
	return cards, nil
}

// refuseDuplicates errors when an issue or article to add is already on the
// board, or named twice; the server would add it again.
func refuseDuplicates(wb *youtrack.Whiteboard, cards []youtrack.NewCard) error {
	onBoard := map[string]string{} // readable ID -> card id
	for _, c := range wb.Cards {
		if c.Issue != nil {
			onBoard[c.Issue.IDReadable] = c.ID
		}
		if c.Article != nil {
			onBoard[c.Article.IDReadable] = c.ID
		}
	}
	named := map[string]bool{}
	for _, n := range cards {
		id := n.IssueID + n.ArticleID
		if id == "" {
			continue
		}
		if cardID, ok := onBoard[id]; ok {
			return fmt.Errorf("%s is already on %s as card %s; nothing added", id, wb.Name, cardID)
		}
		if named[id] {
			return fmt.Errorf("%s is named twice; nothing added", id)
		}
		named[id] = true
	}
	return nil
}

func runWhiteboardEdit(cmd *cobra.Command, args []string) error {
	flags := cmd.Flags()
	if flags.Changed("color") {
		if _, err := youtrack.CardColorID(wbEditColor); err != nil {
			return err
		}
	}
	wb, client, err := whiteboardAndClient(args[0], youtrack.MatchPart)
	if err != nil {
		return err
	}
	card, err := wb.FindCard(args[1], youtrack.MatchPart)
	if err != nil {
		return err
	}

	var u youtrack.CardUpdate
	if flags.Changed("text") {
		if card.Issue != nil || card.Article != nil {
			return fmt.Errorf("card %s shows %s, whose summary is its text; change the summary with \"yt issue update %[2]s -S\" or \"yt article update %[2]s -s\"", card.ID, card.Name())
		}
		if strings.TrimSpace(wbEditText) == "" {
			return fmt.Errorf("--text is empty; remove the card instead")
		}
		u.Text = &wbEditText
	}
	if flags.Changed("note") {
		if card.Kind != youtrack.CardNote {
			return fmt.Errorf("card %s is a %s card; only note cards have a note", card.ID, card.Kind)
		}
		u.Note = &wbEditNote
	}
	if flags.Changed("color") {
		if card.Kind == youtrack.CardImage || card.Kind == youtrack.CardWidget {
			return fmt.Errorf("card %s is a %s card, which YouTrack shows without a colour", card.ID, card.Kind)
		}
		u.Color = &wbEditColor
	}
	if flags.Changed("at") {
		x, y, err := parsePoint(wbEditAt)
		if err != nil {
			return err
		}
		u.X, u.Y = &x, &y
	}

	err = changeBoard(client, wb, func(scope *youtrack.SyncScope) error {
		scope.Cards = append(scope.Cards, card.ID)
		return client.UpdateCard(wb.ID, card.ID, u)
	})
	if err != nil {
		return err
	}
	if u.Text != nil {
		card.Text = *u.Text
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "Updated %s\n", cardLabel(*card))
	return err
}

func runWhiteboardRemove(cmd *cobra.Command, args []string) error {
	wb, client, err := whiteboardAndClient(args[0], youtrack.MatchWhole)
	if err != nil {
		return err
	}
	var cards []youtrack.WhiteboardCard
	for _, ref := range args[1:] {
		c, err := wb.FindCard(ref, youtrack.MatchWhole)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(cards, func(o youtrack.WhiteboardCard) bool { return o.ID == c.ID }) {
			cards = append(cards, *c)
		}
	}
	return changeBoard(client, wb, func(scope *youtrack.SyncScope) error {
		for _, c := range cards {
			scope.Cards = append(scope.Cards, c.ID)
			if err := client.RemoveCard(wb.ID, c.ID); err != nil {
				return err
			}
			if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Removed %s\n", cardLabel(c)); err != nil {
				return err
			}
		}
		return nil
	})
}
