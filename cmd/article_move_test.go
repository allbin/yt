package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/allbin/yt/internal/youtrack"
)

// fakeKB mimics a YouTrack knowledge base as a move between projects sees
// it, as tried on the live server: an article keeps its database id, it and
// every sub-article get a new number in the new project, the old readable ID
// keeps resolving, and an article whose parent is in another project is
// refused.
type fakeKB struct {
	t        *testing.T
	projects []youtrack.Project
	articles []*kbArticle
	aliases  map[string]*kbArticle // readable IDs from before a move
	next     map[string]int        // next article number per project
	updates  int
}

type kbArticle struct {
	id      string
	project string
	num     int
	parent  *kbArticle
}

func (a *kbArticle) readable() string { return fmt.Sprintf("%s-A-%d", a.project, a.num) }

// newFakeKB holds AX-A-8 with sub-articles AX-A-9 and AX-A-10, AX-A-11 under
// AX-A-10, a lone AX-A-12, and FB-A-1.
func newFakeKB(t *testing.T) (*fakeKB, youtrack.API) {
	t.Helper()
	f := &fakeKB{
		t:        t,
		projects: []youtrack.Project{{ID: "0-29", ShortName: "AX"}, {ID: "0-33", ShortName: "FB"}},
		aliases:  map[string]*kbArticle{},
		next:     map[string]int{"AX": 13, "FB": 2},
	}
	guide := f.add("AX", 8, nil)
	f.add("AX", 9, guide)
	f.add("AX", 11, f.add("AX", 10, guide))
	f.add("AX", 12, nil)
	f.add("FB", 1, nil)
	srv := httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(srv.Close)
	return f, youtrack.NewClient(srv.URL, "token")
}

func (f *fakeKB) add(project string, num int, parent *kbArticle) *kbArticle {
	a := &kbArticle{id: fmt.Sprintf("109-%d", len(f.articles)), project: project, num: num, parent: parent}
	f.articles = append(f.articles, a)
	return a
}

// find looks an article up by database id, readable ID, or a readable ID it
// had before a move.
func (f *fakeKB) find(ref string) *kbArticle {
	for _, a := range f.articles {
		if a.id == ref || a.readable() == ref {
			return a
		}
	}
	return f.aliases[ref]
}

func (f *fakeKB) children(a *kbArticle) []*kbArticle {
	var out []*kbArticle
	for _, c := range f.articles {
		if c.parent == a {
			out = append(out, c)
		}
	}
	return out
}

// renumber gives a and its sub-articles numbers in project, parents first.
func (f *fakeKB) renumber(a *kbArticle, project string) {
	f.aliases[a.readable()] = a
	a.project, a.num = project, f.next[project]
	f.next[project]++
	for _, c := range f.children(a) {
		f.renumber(c, project)
	}
}

func (f *fakeKB) json(a *kbArticle) map[string]any {
	ref := func(a *kbArticle) map[string]any {
		return map[string]any{"id": a.id, "idReadable": a.readable(), "hasChildren": len(f.children(a)) > 0}
	}
	var parent any
	if a.parent != nil {
		parent = ref(a.parent)
	}
	children := []any{}
	for i, c := range f.children(a) {
		r := ref(c)
		r["ordinal"] = i
		children = append(children, r)
	}
	out := ref(a)
	out["project"] = map[string]any{"shortName": a.project}
	out["parentArticle"] = parent
	out["childArticles"] = children
	return out
}

func (f *fakeKB) serve(w http.ResponseWriter, r *http.Request) {
	ref, isArticle := strings.CutPrefix(r.URL.Path, "/api/articles/")
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/api/admin/projects":
		f.write(w, f.projects)
	case isArticle && f.find(ref) == nil:
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"Not Found","error_description":"Can't find article with id ` + ref + `"}`))
	case r.Method == http.MethodGet && isArticle:
		f.write(w, f.json(f.find(ref)))
	case r.Method == http.MethodPost && isArticle:
		f.update(w, r, f.find(ref))
	default:
		f.t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusNotFound)
	}
}

func (f *fakeKB) update(w http.ResponseWriter, r *http.Request, a *kbArticle) {
	// A map, as "parentArticle": null (to the top level) differs from no
	// parentArticle (stay).
	var body map[string]json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		f.t.Fatal(err)
	}
	f.updates++
	var parentRef, projectRef *struct {
		ID string `json:"id"`
	}
	parent, project := a.parent, a.project
	if raw, ok := body["parentArticle"]; ok {
		if err := json.Unmarshal(raw, &parentRef); err != nil {
			f.t.Fatal(err)
		}
		parent = nil
		if parentRef != nil {
			parent = f.find(parentRef.ID)
		}
	}
	if raw, ok := body["project"]; ok {
		if err := json.Unmarshal(raw, &projectRef); err != nil {
			f.t.Fatal(err)
		}
		for _, p := range f.projects {
			if p.ID == projectRef.ID {
				project = p.ShortName
			}
		}
	}
	if parent != nil && parent.project != project {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"invalid_properties","error_description":"Child article should have the same project as the parent article"}`))
		return
	}
	a.parent = parent
	if project != a.project {
		f.renumber(a, project)
	}
	f.write(w, map[string]any{"idReadable": a.readable()})
}

func (f *fakeKB) write(w http.ResponseWriter, v any) {
	if err := json.NewEncoder(w).Encode(v); err != nil {
		f.t.Fatal(err)
	}
}

func TestArticleMoveTopLevel(t *testing.T) {
	_, api := newFakeKB(t)
	run := setupTest(t, api)

	out, err := run("article", "update", "AX-A-8", "--project", "fb", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		IDReadable       string                `json:"idReadable"`
		MovedFrom        string                `json:"movedFrom"`
		MovedSubArticles []youtrack.ArticleRef `json:"movedSubArticles"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	var subs []string
	for _, s := range got.MovedSubArticles {
		subs = append(subs, s.IDReadable)
	}
	if got.IDReadable != "FB-A-2" || got.MovedFrom != "AX-A-8" || strings.Join(subs, " ") != "FB-A-3 FB-A-4 FB-A-5" {
		t.Errorf("got %s from %s with %v, want FB-A-2 from AX-A-8 with FB-A-3 FB-A-4 FB-A-5", got.IDReadable, got.MovedFrom, subs)
	}
}

func TestArticleMoveUnderParent(t *testing.T) {
	f, api := newFakeKB(t)
	run := setupTest(t, api)

	out, err := run("article", "update", "AX-A-10", "--project", "FB", "--parent", "FB-A-1")
	if err != nil {
		t.Fatal(err)
	}
	if want := "Moved AX-A-10 -> FB-A-2 (1 sub-article)\n"; out != want {
		t.Errorf("out = %q, want %q", out, want)
	}
	if p := f.find("FB-A-2").parent; p == nil || p.readable() != "FB-A-1" {
		t.Errorf("FB-A-2 is under %v, want FB-A-1", p)
	}
}

// A sub-article whose parent stays behind leaves it in the same request: the
// server refuses a parent in another project.
func TestArticleMoveSubArticle(t *testing.T) {
	f, api := newFakeKB(t)
	run := setupTest(t, api)

	out, err := run("article", "update", "AX-A-10", "--project", "FB")
	if err != nil {
		t.Fatal(err)
	}
	if want := "Moved AX-A-10 -> FB-A-2 (1 sub-article; now top level; its parent AX-A-8 stays in AX)\n"; out != want {
		t.Errorf("out = %q, want %q", out, want)
	}
	if a := f.find("AX-A-10"); a.readable() != "FB-A-2" || a.parent != nil {
		t.Errorf("AX-A-10 is now %s under %v, want FB-A-2 at the top level", a.readable(), a.parent)
	}
}

func TestArticleMoveRefusesParentElsewhere(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{"parent outside --project", []string{"--project", "FB", "--parent", "AX-A-12"}, "pass a --parent in FB"},
		{"parent in another project without --project", []string{"--parent", "FB-A-1"}, "add --project FB"},
		{"unknown project", []string{"--project", "NOPE"}, `no project "NOPE"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, api := newFakeKB(t)
			run := setupTest(t, api)

			_, err := run(append([]string{"article", "update", "AX-A-8"}, tt.args...)...)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("err = %v, want it to say %q", err, tt.wantErr)
			}
			if f.updates != 0 {
				t.Errorf("%d updates sent, want none", f.updates)
			}
		})
	}
}
