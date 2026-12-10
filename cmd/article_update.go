package cmd

import (
	"fmt"
	"io"
	"strings"

	"github.com/allbin/yt/internal/format"
	"github.com/allbin/yt/internal/youtrack"
	"github.com/spf13/cobra"
)

var (
	articleUpdateSummary    string
	articleUpdateContent    string
	articleUpdateAppend     string
	articleUpdateParent     string
	articleUpdateProject    string
	articleUpdateTags       []string
	articleUpdateRemoveTags []string
	articleUpdateCreateTag  bool
)

var articleUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Change an article's title, content, place, project, or tags",
	Long: `Change a knowledge base article's title, replace or append to its content,
move it under another article or to another project's knowledge base, or add
and remove tags. Title, content, parent and project are saved in one request;
tags follow, and are read back after.

--content replaces the whole content. --append adds text after the current
content, separated by a blank line: it reads the article and writes it back,
so an edit someone saves between the two is lost. For notes several people
write at once, give each their own sub-article.

--parent moves the article, with its sub-articles, under another article in
the same project; --parent none moves it to the top level of its project.

--project moves the article, with all its sub-articles, to another project's
knowledge base (by short name). Each moved article gets a new ID in that
project (PROJ-A-8 becomes OTHER-A-4); the old ID keeps resolving to it. A
sub-article whose parent stays behind lands at the top level, unless --parent
names an article in the target project. A --parent in any other project is
refused, as is --parent into another project without --project.

--tag and --remove-tag match tag names as "yt issue update" does: an unknown
name errors with the closest tags, and --create-tag creates it instead.

--content and --append accept "@path" to read a file or "-" to read stdin.`,
	Example: `  # rename
  yt article update PROJ-A-12 -s "Planning 2026-11-03"

  # replace the content from a file
  yt article update PROJ-A-12 -c @notes.md

  # append a section
  yt article update PROJ-A-12 --append "## Decisions
- ship PROJ-123 this sprint"

  # move under a notes page, and tag it
  yt article update PROJ-A-12 --parent PROJ-A-3 --tag meeting

  # move to the top level
  yt article update PROJ-A-12 --parent none

  # move to another project's knowledge base, sub-articles included
  yt article update PROJ-A-12 --project OTHER

  # move under an article in that project
  yt article update PROJ-A-12 --project OTHER --parent OTHER-A-2`,
	Args: cobra.ExactArgs(1),
	RunE: runArticleUpdate,
}

func init() {
	articleCmd.AddCommand(articleUpdateCmd)
	f := articleUpdateCmd.Flags()
	f.StringVarP(&articleUpdateSummary, "summary", "s", "", "new title")
	f.StringVarP(&articleUpdateContent, "content", "c", "", "replace content (@file or - for stdin)")
	f.StringVar(&articleUpdateAppend, "append", "", "append to content (@file or - for stdin)")
	f.StringVar(&articleUpdateParent, "parent", "", `move under this article ("none": to the top level)`)
	f.StringVarP(&articleUpdateProject, "project", "p", "", "move to this project's knowledge base (short name)")
	f.StringArrayVar(&articleUpdateTags, "tag", nil, "add tag (repeatable)")
	f.StringArrayVar(&articleUpdateRemoveTags, "remove-tag", nil, "remove tag (repeatable)")
	f.BoolVar(&articleUpdateCreateTag, "create-tag", false, "create --tag names that do not exist yet")
	articleUpdateCmd.MarkFlagsMutuallyExclusive("content", "append")
	articleUpdateCmd.MarkFlagsOneRequired("summary", "content", "append", "parent", "project", "tag", "remove-tag")
}

func runArticleUpdate(cmd *cobra.Command, args []string) error {
	id, err := articleIDArg(args[0])
	if err != nil {
		return err
	}

	var u youtrack.ArticleUpdate
	if cmd.Flags().Changed("summary") {
		if strings.TrimSpace(articleUpdateSummary) == "" {
			return fmt.Errorf("--summary cannot be empty")
		}
		u.Summary = &articleUpdateSummary
	}
	if cmd.Flags().Changed("content") {
		content, err := readTextArg(articleUpdateContent, cmd.InOrStdin())
		if err != nil {
			return err
		}
		u.Content = &content
	}

	client, err := apiFactory()
	if err != nil {
		return err
	}

	// Everything is resolved before the first write, so a bad parent,
	// project or tag changes nothing.
	if cmd.Flags().Changed("append") {
		addition, err := readTextArg(articleUpdateAppend, cmd.InOrStdin())
		if err != nil {
			return err
		}
		current, err := client.GetArticle(id)
		if err != nil {
			return err
		}
		content := appendContent(current.Content, addition)
		u.Content = &content
	}
	var move *articleMove
	if cmd.Flags().Changed("parent") || cmd.Flags().Changed("project") {
		var parent *string
		if cmd.Flags().Changed("parent") {
			parent = &articleUpdateParent
		}
		if move, err = planMove(client, id, articleUpdateProject, parent, &u); err != nil {
			return err
		}
	}
	tags, err := planTags(client, articleUpdateTags, articleUpdateCreateTag, articleUpdateRemoveTags)
	if err != nil {
		return err
	}

	if u.Summary != nil || u.Content != nil || u.Move || u.ProjectID != "" {
		if id, err = client.UpdateArticle(id, u); err != nil {
			return err
		}
	}
	added, err := tags.apply(client, id)
	if err != nil {
		return err
	}

	article, err := client.GetArticle(id)
	if err != nil {
		return err
	}
	if err := verifyTags(id, article.Tags, added, tags.remove); err != nil {
		return err
	}

	w := cmd.OutOrStdout()
	if u.ProjectID != "" {
		return writeMove(w, client, move, article)
	}
	if jsonOutput {
		return format.JSON(w, article)
	}
	_, err = fmt.Fprintf(w, "Updated %s %s\n", article.IDReadable, article.Summary)
	return err
}

// articleMove is an article as it was before --project or --parent moved it.
type articleMove struct {
	from       string               // readable ID before the move
	project    string               // project short name before the move
	leftParent *youtrack.ArticleRef // parent left behind in the old project
}

// planMove resolves --project and --parent (nil when not given) into u. The
// server refuses an article whose parent is in another project, so the
// parent must be in the target project, and a sub-article that moves project
// without --parent goes to the top level in the same request.
func planMove(client youtrack.API, id, project string, parent *string, u *youtrack.ArticleUpdate) (*articleMove, error) {
	a, err := client.GetArticle(id)
	if err != nil {
		return nil, err
	}
	move := &articleMove{from: a.IDReadable, project: projectName(a.Project)}
	target := move.project
	if project != "" {
		p, err := findProject(client, project)
		if err != nil {
			return nil, err
		}
		if !strings.EqualFold(p.ShortName, move.project) {
			u.ProjectID = p.ID
			target = p.ShortName
		}
	}

	if parent == nil {
		if u.ProjectID != "" && a.Parent != nil {
			u.Move = true
			move.leftParent = a.Parent
		}
		return move, nil
	}
	u.Move = true
	if strings.EqualFold(*parent, "none") {
		return move, nil
	}
	parentID, err := articleIDArg(*parent)
	if err != nil {
		return nil, err
	}
	p, err := client.GetArticle(parentID)
	if err != nil {
		return nil, err
	}
	if p.ID == a.ID {
		return nil, fmt.Errorf("%s cannot be its own parent", a.IDReadable)
	}
	if in := projectName(p.Project); !strings.EqualFold(in, target) {
		if project != "" {
			return nil, fmt.Errorf("--parent %s is in %s, not %s: pass a --parent in %s, or --parent none", p.IDReadable, in, target, target)
		}
		return nil, fmt.Errorf("--parent %s is in %s and %s in %s: add --project %s to move it there", p.IDReadable, in, a.IDReadable, target, in)
	}
	u.ParentID = p.ID
	return move, nil
}

// findProject finds the project whose short name is name, in any case.
func findProject(client youtrack.API, name string) (*youtrack.Project, error) {
	projects, err := client.ListProjects()
	if err != nil {
		return nil, err
	}
	for _, p := range projects {
		if strings.EqualFold(p.ShortName, name) {
			return &p, nil
		}
	}
	return nil, fmt.Errorf("no project %q (yt project list shows them)", name)
}

func projectName(p *youtrack.Project) string {
	if p == nil {
		return ""
	}
	return p.ShortName
}

// movedArticle is the --json answer to a move to another project: the article
// as it is now, its ID before the move, and every sub-article that moved
// with it, by new ID.
type movedArticle struct {
	*youtrack.Article
	MovedFrom        string                `json:"movedFrom"`
	MovedSubArticles []youtrack.ArticleRef `json:"movedSubArticles"`
}

func writeMove(w io.Writer, client youtrack.API, move *articleMove, article *youtrack.Article) error {
	subs := []youtrack.ArticleRef{}
	if article.HasChildren {
		var err error
		if subs, err = client.SubArticles(article.IDReadable); err != nil {
			return err
		}
	}
	if jsonOutput {
		return format.JSON(w, movedArticle{Article: article, MovedFrom: move.from, MovedSubArticles: subs})
	}
	var notes []string
	if n := len(subs); n == 1 {
		notes = append(notes, "1 sub-article")
	} else if n > 1 {
		notes = append(notes, fmt.Sprintf("%d sub-articles", n))
	}
	if p := move.leftParent; p != nil {
		notes = append(notes, fmt.Sprintf("now top level; its parent %s stays in %s", p.IDReadable, move.project))
	}
	line := fmt.Sprintf("Moved %s -> %s", move.from, article.IDReadable)
	if len(notes) > 0 {
		line += " (" + strings.Join(notes, "; ") + ")"
	}
	_, err := fmt.Fprintln(w, line)
	return err
}

// appendContent joins addition to content with one blank line between them.
func appendContent(content, addition string) string {
	content = strings.TrimRight(content, "\n")
	addition = strings.Trim(addition, "\n")
	if content == "" {
		return addition
	}
	return content + "\n\n" + addition
}
