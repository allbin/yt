package tui

import (
	"io"

	"github.com/allbin/yt/internal/youtrack"
)

// mockAPI implements youtrack.API for testing.
type mockAPI struct {
	issue    *youtrack.Issue
	issues   []youtrack.Issue
	comments []youtrack.Comment
	states   []youtrack.StateBundleElement
	board    *youtrack.Agile
	issueErr error
	boardErr error
	stateSet string
}

func (m *mockAPI) GetIssue(string) (*youtrack.Issue, error)         { return m.issue, m.issueErr }
func (m *mockAPI) ListIssues(string, int) ([]youtrack.Issue, error) { return m.issues, nil }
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
func (m *mockAPI) ListComments(string) ([]youtrack.Comment, error)        { return m.comments, nil }
func (m *mockAPI) CreateIssue(youtrack.NewIssue) (*youtrack.Issue, error) { return nil, nil }
func (m *mockAPI) ListTags(string) ([]youtrack.Tag, error)                { return nil, nil }
func (m *mockAPI) CreateTag(string) (*youtrack.Tag, error)                { return nil, nil }
func (m *mockAPI) AddTag(string, string) error                            { return nil }
func (m *mockAPI) RemoveTag(string, string) error                         { return nil }
func (m *mockAPI) AddComment(string, string) (*youtrack.Comment, error)   { return nil, nil }
func (m *mockAPI) GetIssueStates(string) ([]youtrack.StateBundleElement, error) {
	return m.states, nil
}
func (m *mockAPI) SetIssueState(_ string, state string) error {
	m.stateSet = state
	return nil
}
func (m *mockAPI) GetSprintBoard(string, string) (*youtrack.SprintBoard, error) {
	return nil, nil
}
func (m *mockAPI) ListSprintIssues(string, string) ([]string, error)      { return nil, nil }
func (m *mockAPI) AddIssueToSprint(string, string, string) error          { return nil }
func (m *mockAPI) RemoveIssueFromSprint(string, string, string) error     { return nil }
func (m *mockAPI) IssueBoards(string) ([]youtrack.BoardMembership, error) { return nil, nil }
func (m *mockAPI) BoardIssues(*youtrack.Agile) ([]string, error)          { return nil, nil }
func (m *mockAPI) ListBoardIssues(*youtrack.Agile, *youtrack.Sprint, string) ([]youtrack.Issue, error) {
	return m.issues, nil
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
func (m *mockAPI) ListProjectFields(string) ([]youtrack.ProjectField, error)    { return nil, nil }
func (m *mockAPI) ListFieldNames(string) ([]string, error)                      { return nil, nil }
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
func (m *mockAPI) ListIssueFields(string) ([]youtrack.ProjectField, error)      { return nil, nil }
func (m *mockAPI) AddBundleValue(youtrack.ProjectField, string) error           { return nil }
func (m *mockAPI) UploadAttachments(string, []youtrack.UploadFile) ([]youtrack.Attachment, error) {
	return nil, nil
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
