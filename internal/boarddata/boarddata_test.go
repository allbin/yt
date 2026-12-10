package boarddata

import (
	"io"
	"testing"

	"github.com/allbin/yt/internal/youtrack"
)

type mockAPI struct {
	board       *youtrack.Agile
	issues      []youtrack.Issue
	sprintBoard *youtrack.SprintBoard
	boardErr    error
	issuesErr   error
	sbErr       error
	stateSet    string
}

func (m *mockAPI) GetIssue(string) (*youtrack.Issue, error)         { return nil, nil }
func (m *mockAPI) ListIssues(string, int) ([]youtrack.Issue, error) { return m.issues, m.issuesErr }
func (m *mockAPI) ListIssuesCompact(string, int) ([]youtrack.IssueCompact, error) {
	return nil, nil
}
func (m *mockAPI) ListBoards() ([]youtrack.Agile, error)           { return nil, nil }
func (m *mockAPI) GetBoard(string) (*youtrack.Agile, error)        { return m.board, m.boardErr }
func (m *mockAPI) GetBoardForView(string) (*youtrack.Agile, error) { return m.board, m.boardErr }
func (m *mockAPI) ListProjects() ([]youtrack.Project, error)       { return nil, nil }
func (m *mockAPI) CurrentUser() (*youtrack.User, error)            { return nil, nil }
func (m *mockAPI) ResolveUser(string) (string, error)              { return "", nil }
func (m *mockAPI) UpdateIssueFields(string, map[string]string, []youtrack.FieldUpdate) error {
	return nil
}
func (m *mockAPI) ListComments(string) ([]youtrack.Comment, error)              { return nil, nil }
func (m *mockAPI) AddComment(string, string) (*youtrack.Comment, error)         { return nil, nil }
func (m *mockAPI) CreateIssue(youtrack.NewIssue) (*youtrack.Issue, error)       { return nil, nil }
func (m *mockAPI) ListTags(string) ([]youtrack.Tag, error)                      { return nil, nil }
func (m *mockAPI) CreateTag(string) (*youtrack.Tag, error)                      { return nil, nil }
func (m *mockAPI) AddTag(string, string) error                                  { return nil }
func (m *mockAPI) RemoveTag(string, string) error                               { return nil }
func (m *mockAPI) GetIssueStates(string) ([]youtrack.StateBundleElement, error) { return nil, nil }
func (m *mockAPI) SetIssueState(_ string, state string) error                   { m.stateSet = state; return nil }
func (m *mockAPI) GetSprintBoard(string, string) (*youtrack.SprintBoard, error) {
	return m.sprintBoard, m.sbErr
}
func (m *mockAPI) ListSprintIssues(string, string) ([]string, error)      { return nil, nil }
func (m *mockAPI) AddIssueToSprint(string, string, string) error          { return nil }
func (m *mockAPI) RemoveIssueFromSprint(string, string, string) error     { return nil }
func (m *mockAPI) IssueBoards(string) ([]youtrack.BoardMembership, error) { return nil, nil }
func (m *mockAPI) BoardIssues(*youtrack.Agile) ([]string, error)          { return nil, nil }
func (m *mockAPI) ListBoardIssues(*youtrack.Agile, *youtrack.Sprint, string) ([]youtrack.Issue, error) {
	return m.issues, m.issuesErr
}
func (m *mockAPI) ListFieldActivities(youtrack.FieldActivityFilter) ([]youtrack.FieldActivity, error) {
	return nil, nil
}
func (m *mockAPI) ListAttachments(string) ([]youtrack.Attachment, error) { return nil, nil }
func (m *mockAPI) DownloadAttachment(string, io.Writer) error            { return nil }
func (m *mockAPI) GetFieldValues(string, string) ([]youtrack.BundleValue, error) {
	return nil, nil
}
func (m *mockAPI) GetProjectFieldValues(string, string) ([]youtrack.BundleValue, error) {
	return nil, nil
}
func (m *mockAPI) ListProjectFields(string) ([]youtrack.ProjectField, error) { return nil, nil }
func (m *mockAPI) ListFieldNames(string) ([]string, error)                   { return nil, nil }
func (m *mockAPI) ListIssueFields(string) ([]youtrack.ProjectField, error)   { return nil, nil }
func (m *mockAPI) AddBundleValue(youtrack.ProjectField, string) error        { return nil }
func (m *mockAPI) UploadAttachments(string, []youtrack.UploadFile) ([]youtrack.Attachment, error) {
	return nil, nil
}
func (m *mockAPI) ListLinkTypes() ([]youtrack.LinkType, error)                  { return nil, nil }
func (m *mockAPI) CreateLink(string, string, string) error                      { return nil }
func (m *mockAPI) RemoveLink(string, string, string) error                      { return nil }
func (m *mockAPI) GetArticle(string) (*youtrack.Article, error)                 { return nil, nil }
func (m *mockAPI) ListArticles(string, int) ([]youtrack.Article, error)         { return nil, nil }
func (m *mockAPI) ListChildArticles(string, int) ([]youtrack.Article, error)    { return nil, nil }
func (m *mockAPI) ArticlesMentioning(string) ([]youtrack.ArticleRef, error)     { return nil, nil }
func (m *mockAPI) CreateArticle(youtrack.NewArticle) (*youtrack.Article, error) { return nil, nil }
func (m *mockAPI) UpdateArticle(string, youtrack.ArticleUpdate) (string, error) { return "", nil }
func (m *mockAPI) SubArticles(string) ([]youtrack.ArticleRef, error)          { return nil, nil }
func (m *mockAPI) DeleteArticle(string) error                                   { return nil }

func TestLoadQueryPath(t *testing.T) {
	api := &mockAPI{
		board:  &youtrack.Agile{ID: "b1", Name: "Board", CurrentSprint: &youtrack.Sprint{ID: "s1", Name: "Sprint 1"}},
		issues: []youtrack.Issue{{IDReadable: "T-1"}},
	}
	f := New(api)

	r, err := f.Load("Board", "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if r.Board == nil || r.Board.ID != "b1" {
		t.Error("expected board")
	}
	if len(r.Issues) != 1 {
		t.Errorf("issues = %d, want 1", len(r.Issues))
	}
	if r.SprintBoard != nil {
		t.Error("expected no sprint board on query path")
	}
}

func TestLoadSprintBoardPath(t *testing.T) {
	sb := &youtrack.SprintBoard{
		Columns: []youtrack.SprintBoardColumn{
			{Cells: []youtrack.BoardCell{{Issues: []youtrack.Issue{{IDReadable: "T-1"}, {IDReadable: "T-2"}}}}},
		},
	}
	api := &mockAPI{
		board: &youtrack.Agile{
			ID:               "b1",
			Name:             "Board",
			CurrentSprint:    &youtrack.Sprint{ID: "s1", Name: "Sprint 1"},
			SwimlaneSettings: &youtrack.AgileSwimlaneSetting{Enabled: true},
		},
		sprintBoard: sb,
	}
	f := New(api)

	r, err := f.Load("Board", "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if r.SprintBoard == nil {
		t.Fatal("expected sprint board")
	}
	if len(r.Issues) != 2 {
		t.Errorf("flattened issues = %d, want 2", len(r.Issues))
	}
}

func TestRefresh(t *testing.T) {
	board := &youtrack.Agile{ID: "b1", Name: "Board", CurrentSprint: &youtrack.Sprint{ID: "s1", Name: "Sprint 1"}}
	api := &mockAPI{issues: []youtrack.Issue{{IDReadable: "T-1"}}}
	f := New(api)

	r, err := f.Refresh(board, "")
	if err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if len(r.Issues) != 1 {
		t.Errorf("issues = %d, want 1", len(r.Issues))
	}
}

func TestSetStateAndRefresh(t *testing.T) {
	board := &youtrack.Agile{ID: "b1", Name: "Board", CurrentSprint: &youtrack.Sprint{ID: "s1", Name: "Sprint 1"}}
	api := &mockAPI{issues: []youtrack.Issue{{IDReadable: "T-1"}}}
	f := New(api)

	r, err := f.SetStateAndRefresh("T-1", "Done", board, "")
	if err != nil {
		t.Fatalf("SetStateAndRefresh: %v", err)
	}
	if api.stateSet != "Done" {
		t.Errorf("state not set: %q", api.stateSet)
	}
	if len(r.Issues) != 1 {
		t.Errorf("issues = %d, want 1", len(r.Issues))
	}
}

func TestResolveSprintByName(t *testing.T) {
	sb := &youtrack.SprintBoard{
		Columns: []youtrack.SprintBoardColumn{
			{Cells: []youtrack.BoardCell{{Issues: []youtrack.Issue{{IDReadable: "T-1"}}}}},
		},
	}
	api := &mockAPI{
		board: &youtrack.Agile{
			ID:               "b1",
			Name:             "Board",
			Sprints:          []youtrack.Sprint{{ID: "s1", Name: "Sprint 1"}, {ID: "s2", Name: "Sprint 2"}},
			SwimlaneSettings: &youtrack.AgileSwimlaneSetting{Enabled: true},
		},
		sprintBoard: sb,
	}
	f := New(api)

	r, err := f.Load("Board", "Sprint 2")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if r.SprintBoard == nil {
		t.Error("expected sprint board with named sprint")
	}
}
func (m *mockAPI) UpdateComment(string, string, string) (*youtrack.Comment, error) { return nil, nil }
func (m *mockAPI) DeleteComment(string, string) error                              { return nil }
func (m *mockAPI) History(string) ([]youtrack.HistoryEntry, error)                 { return nil, nil }
func (m *mockAPI) GetComment(string, string) (*youtrack.Comment, error)            { return nil, nil }

func (m *mockAPI) ListWhiteboards() ([]youtrack.Whiteboard, error)       { return nil, nil }
func (m *mockAPI) GetWhiteboard(string, youtrack.Match) (*youtrack.Whiteboard, error)    { return nil, nil }
func (m *mockAPI) CreateWhiteboard(string) (*youtrack.Whiteboard, error) { return nil, nil }
func (m *mockAPI) RenameWhiteboard(string, string) error                 { return nil }
func (m *mockAPI) DeleteWhiteboard(string) error                         { return nil }
func (m *mockAPI) AddCard(string, youtrack.NewCard) (*youtrack.WhiteboardCard, error) {
	return nil, nil
}
func (m *mockAPI) UpdateCard(string, string, youtrack.CardUpdate) error { return nil }
func (m *mockAPI) RemoveCard(string, string) error                      { return nil }
func (m *mockAPI) AddArrow(string, string, string, bool) (*youtrack.WhiteboardArrow, error) {
	return nil, nil
}
func (m *mockAPI) RemoveArrow(string, string) error { return nil }
func (m *mockAPI) SyncWhiteboard(string, *youtrack.SyncScope) (*youtrack.WhiteboardSync, error) {
	return &youtrack.WhiteboardSync{}, nil
}
