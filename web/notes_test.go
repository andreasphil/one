package web_test

import (
	"flag"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/andreasphil/one/lib/config"
	"github.com/andreasphil/one/lib/note"
	"github.com/andreasphil/one/web"
	"github.com/google/go-cmp/cmp"
)

var update = flag.Bool("update", false, "update the golden files in testdata/")

type fakeNotesProvider []note.Note

func (f fakeNotesProvider) Notes() []note.Note { return f }

type fakeConfigProvider struct{ config config.Config }

func (f *fakeConfigProvider) Config() config.Config { return f.config }

func (f *fakeConfigProvider) UpdateConfig(update func(config.Config) config.Config) error {
	f.config = update(f.config)
	return nil
}

func parseNotes(t *testing.T, markdown string) []note.Note {
	t.Helper()

	notes, err := note.Parse(strings.NewReader(markdown))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	return notes
}

func newTestRouter(t *testing.T, markdown string) (http.Handler, []note.Note) {
	t.Helper()

	notes := parseNotes(t, markdown)
	router := web.NewRouter(web.RouterArgs{Notes: fakeNotesProvider(notes), Config: &fakeConfigProvider{}})

	return router, notes
}

func get(t *testing.T, handler http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func assertContainsAll(t *testing.T, body string, want ...string) {
	t.Helper()

	for _, w := range want {
		if !strings.Contains(body, w) {
			t.Errorf("body does not contain %q, got:\n%s", w, body)
		}
	}
}

func assertGolden(t *testing.T, name string, got string) {
	t.Helper()

	path := filepath.Join("testdata", name)

	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("MkdirAll(%q) error = %v", filepath.Dir(path), err)
		}

		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatalf("WriteFile(%q) error = %v", path, err)
		}

		return
	}

	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v (run `go test ./web -update` to create it)", path, err)
	}

	if diff := cmp.Diff(string(want), got); diff != "" {
		t.Errorf("%s mismatch (-want +got), run `go test ./web -update` to accept:\n%s", path, diff)
	}
}

func contentOf(t *testing.T, body string) string {
	t.Helper()

	start := strings.Index(body, "<main>")
	end := strings.LastIndex(body, "</aside>")
	if start < 0 || end < start {
		t.Fatalf("body has no <main> element and right sidebar, got:\n%s", body)
	}

	return body[start:end]
}

func TestNewRouterRedirectsRootToNotesList(t *testing.T) {
	router, _ := newTestRouter(t, "")

	rec := get(t, router, "/")

	if rec.Code != http.StatusTemporaryRedirect {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusTemporaryRedirect)
	}

	if loc := rec.Header().Get("Location"); loc != "/notes/" {
		t.Errorf("Location = %q, want %q", loc, "/notes/")
	}
}

func TestGetNotesListsAllNotes(t *testing.T) {
	router, _ := newTestRouter(t, "# First note\n\nHello.\n\n# Second note #tag\n\nWorld.\n")

	rec := get(t, router, "/notes/")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	assertGolden(t, "notes_list.html", rec.Body.String())
}

func TestGetNotesListsChildNotes(t *testing.T) {
	router, _ := newTestRouter(t,
		"# 01.02.2026\n\nStandup at 9.\n\n## Groceries run\n\nWent to the store.\n\n# Reading list\n\nBooks.\n")

	rec := get(t, router, "/notes/")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	assertGolden(t, "notes_list_with_children.html", rec.Body.String())
}

func TestGetNotesListsChildNotesFlatInNavigation(t *testing.T) {
	router, _ := newTestRouter(t,
		"# 01.02.2026\n\nStandup at 9.\n\n## Groceries run\n\nWent to the store.\n\n# Reading list\n\nBooks.\n")

	rec := get(t, router, "/notes/")

	body := rec.Body.String()
	nav := body[strings.Index(body, `<nav class="navigation" id="navigation">`):strings.Index(body, "</aside>")]

	assertContainsAll(t, nav,
		"Recent",
		`href="/notes/2026-02-01-groceries-run/"`,
	)

	// The sidebar is flat, so it only has the list of links at the top, the
	// saved items, and the list of notes below it, with nothing nested inside.
	if n := strings.Count(nav, "<ul>"); n != 3 {
		t.Errorf("lists in the navigation = %d, want 3 (it should be flat):\n%s", n, nav)
	}
}

func TestGetNotesShowsExcerpts(t *testing.T) {
	router, _ := newTestRouter(t, "# First note\n\nHello **world**, this is\nthe excerpt.\n")

	rec := get(t, router, "/notes/")

	assertContainsAll(t, contentOf(t, rec.Body.String()), "Hello world, this is the excerpt.")
}

func TestGetNotesOmitsExcerptForEmptyNote(t *testing.T) {
	router, _ := newTestRouter(t, "# Empty note\n")

	rec := get(t, router, "/notes/")

	content := contentOf(t, rec.Body.String())

	assertContainsAll(t, content, "Empty note")

	if strings.Contains(content, "clamp") {
		t.Errorf("content has an excerpt, want none for a note without content:\n%s", content)
	}
}

func TestGetNotesShowsIcons(t *testing.T) {
	router, _ := newTestRouter(t,
		"# \U0001F389 Party Planning\n\nLet us celebrate.\n\n# Plain note\n\nNo icon here.\n")

	rec := get(t, router, "/notes/")

	content := contentOf(t, rec.Body.String())

	assertContainsAll(t, content, `data-content="`+"\U0001F389"+`"`)

	if n := strings.Count(content, `class="glow"`); n != 1 {
		t.Errorf("icon = %d, want 1, content:\n%s", n, content)
	}
}

func TestGetNotesWithNoNotesShowsEmptyState(t *testing.T) {
	router, _ := newTestRouter(t, "")

	rec := get(t, router, "/notes/")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	assertContainsAll(t, contentOf(t, rec.Body.String()),
		`data-has-fallback="empty"`,
		"0 notes",
		"Welcome!",
	)
}

func TestGetNoteRendersUndatedNote(t *testing.T) {
	router, notes := newTestRouter(t, "# My Guide #golang\n\nSome helpful content.\n")
	slug := notes[0].Slug()

	rec := get(t, router, "/notes/"+slug+"/")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	assertGolden(t, "note_undated.html", rec.Body.String())
}

func TestGetNoteRendersDailyNoteWithChild(t *testing.T) {
	router, notes := newTestRouter(t, "# 01.02.2026\n\nDaily content.\n\n## Child A\n\nChild content.\n")
	root := notes[0]

	rec := get(t, router, "/notes/"+root.Slug()+"/")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()

	// The formatted date is the one piece of the page that is not literally in
	// the fixture, so assert it by hand before pinning the rest.
	wantDate := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC).Format("02.01.2006 (Mon)")
	assertContainsAll(t, body, wantDate)

	assertGolden(t, "note_daily_with_child.html", body)
}

func TestGetNoteRendersEmptyDailyNoteWithChild(t *testing.T) {
	router, notes := newTestRouter(t, "# 01.02.2026\n\n## Child A\n\nChild content.\n")
	root := notes[0]

	rec := get(t, router, "/notes/"+root.Slug()+"/")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	assertGolden(t, "note_daily_empty_with_child.html", rec.Body.String())
}

func TestGetNoteResolvesWikiLinks(t *testing.T) {
	router, _ := newTestRouter(t,
		"# 01.02.2026\n\nSee [[Child A]], [[01.02.2026]] and [[nope]].\n\n## Child A\n\nChild content.\n")

	rec := get(t, router, "/notes/2026-02-01/")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	assertContainsAll(t, rec.Body.String(),
		`<a class="wikilink" href="/notes/2026-02-01-child-a/">Child A</a>`,
		`<a class="wikilink" href="/notes/2026-02-01/">01.02.2026</a>`,
		`<a class="wikilink unresolved" href="/notes/nope/">nope</a>`,
	)
}

func TestGetNoteChildLinksBackToParentDate(t *testing.T) {
	router, notes := newTestRouter(t, "# 01.02.2026\n\nDaily content.\n\n## Child A\n\nChild content.\n")
	child := notes[0].Children[0]

	rec := get(t, router, "/notes/"+child.Slug()+"/")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()

	assertContainsAll(t, body,
		"<p>Child content.</p>",
		`href="/notes/2026-02-01/"`,
	)
}

func TestGetNoteWithoutContentShowsFallback(t *testing.T) {
	router, notes := newTestRouter(t, "# Empty Note\n")
	slug := notes[0].Slug()

	rec := get(t, router, "/notes/"+slug+"/")

	assertContainsAll(t, rec.Body.String(), "This note has no text.")
}

func TestGetNoteHighlightsCodeBlocks(t *testing.T) {
	router, notes := newTestRouter(t, "# Code\n\n```go\nfunc main() {}\n```\n")
	slug := notes[0].Slug()

	rec := get(t, router, "/notes/"+slug+"/")

	assertContainsAll(t, rec.Body.String(), `<pre class="chroma">`, `<span class="kd">func</span>`, `<span class="nf">main</span>`)
}

func TestGetNoteLeavesCodeBlocksWithoutLanguageUnhighlighted(t *testing.T) {
	router, notes := newTestRouter(t, "# Code\n\n```\nfunc main() {}\n```\n")
	slug := notes[0].Slug()

	rec := get(t, router, "/notes/"+slug+"/")

	assertContainsAll(t, rec.Body.String(), "<pre><code>func main() {}")
}

func TestGetNoteSortsTags(t *testing.T) {
	router, notes := newTestRouter(t, "# Tagged Note\n\n#delta #Bravo #echo #alpha #charlie\n")
	slug := notes[0].Slug()

	rec := get(t, router, "/notes/"+slug+"/")

	_, tags, _ := strings.Cut(rec.Body.String(), `<div class="tags">`)
	tags, _, _ = strings.Cut(tags, "</div>")

	var got []string
	for _, link := range strings.Split(tags, "</a>") {
		if _, name, ok := strings.Cut(link, `/">`); ok {
			got = append(got, name)
		}
	}

	want := []string{"alpha", "Bravo", "charlie", "delta", "echo"}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("tags mismatch (-want +got):\n%s", diff)
	}
}

func TestGetNoteWithoutTagsShowsFallback(t *testing.T) {
	router, notes := newTestRouter(t, "# Untagged Note\n\nSome content.\n")
	slug := notes[0].Slug()

	rec := get(t, router, "/notes/"+slug+"/")

	assertContainsAll(t, rec.Body.String(), "This note has no tags.")
}

func TestGetNoteWithIconShowsGlow(t *testing.T) {
	router, notes := newTestRouter(t, "# \U0001F389 Party Planning\n\nLet's celebrate.\n")
	slug := notes[0].Slug()

	rec := get(t, router, "/notes/"+slug+"/")

	assertContainsAll(t, rec.Body.String(),
		"<title>Party Planning - One</title>",
		`data-content="`+"\U0001F389"+`"`,
	)
}

func TestGetNoteNotFoundReturns404(t *testing.T) {
	router, _ := newTestRouter(t, "# Only Note\n\nContent.\n")

	rec := get(t, router, "/notes/does-not-exist/")

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}

	assertContainsAll(t, rec.Body.String(), "does-not-exist")
}

func TestGetNoteMarksActiveNoteInNavigation(t *testing.T) {
	router, notes := newTestRouter(t, "# First note\n\nHello.\n\n# Second note\n\nWorld.\n")

	rec := get(t, router, "/notes/"+notes[0].Slug()+"/")

	if n := strings.Count(rec.Body.String(), `aria-current="page"`); n != 1 {
		t.Errorf("active nav entry = %d, want 1, body:\n%s", n, rec.Body.String())
	}
}

func TestNewRouterServesStaticAssets(t *testing.T) {
	router, _ := newTestRouter(t, "")

	rec := get(t, router, "/static/styles/styles.css")

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestGetNoteRendersConnections(t *testing.T) {
	router, _ := newTestRouter(t, "# A\n\nSee [[B]]\n\n# B\n\n# C\n\nBack to [[A]]\n\n# D\n")

	body := get(t, router, "/notes/a/").Body.String()
	assertContainsAll(t, body, `href="/notes/b/"`, `href="/notes/c/"`)

	if !strings.Contains(body, "Connections") {
		t.Errorf("connections are not shown, got:\n%s", body)
	}

	body = get(t, router, "/notes/d/").Body.String()
	if strings.Contains(body, "Connections") {
		t.Errorf("connections are shown without connections, got:\n%s", body)
	}
}

func TestGetNoteWithHTML(t *testing.T) {
	router, _ := newTestRouter(t, "# Jokes\n\n<details>\n<summary>Knock knock</summary>\n\nWho's **there**?\n\n</details>\n\nPress <kbd>Space</kbd>\n")

	rec := get(t, router, "/notes/jokes/")

	assertContainsAll(t, rec.Body.String(),
		"<details>\n<summary>Knock knock</summary>",
		"<p>Who’s <strong>there</strong>?</p>",
		"<kbd>Space</kbd>",
	)
}

func TestGetNoteWithAttachments(t *testing.T) {
	router, _ := newTestRouter(t, "# Trip\n\n![Beach](./attachments/beach.jpg)\n\n![](./attachments/waves.mp4)\n")

	rec := get(t, router, "/notes/trip/")

	assertContainsAll(t, rec.Body.String(),
		`<img src="/attachments/beach.jpg" alt="Beach">`,
		`<video controls preload="metadata" src="/attachments/waves.mp4"></video>`,
	)
}

func TestGetNoteLinksTagsToTagRoute(t *testing.T) {
	router, _ := newTestRouter(t, tagNotes)

	rec := get(t, router, "/notes/groceries/")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	assertContainsAll(t, rec.Body.String(), `<a class="tag" href="/tags/groceries/">`)
}

func TestGetNoteMarksBoards(t *testing.T) {
	testcases := []struct {
		name     string
		input    string
		expected bool
	}{
		{name: "note tagged as board", input: "# Living room\n\nIdeas #board\n\n- Lamp\n", expected: true},
		{name: "regular note", input: "# Living room\n\nIdeas\n\n- Lamp\n", expected: false},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			router, _ := newTestRouter(t, tc.input)

			body := contentOf(t, get(t, router, "/notes/living-room/").Body.String())

			if got := strings.Contains(body, "data-board"); got != tc.expected {
				t.Errorf("note is rendered as board = %v, want %v, got:\n%s", got, tc.expected, body)
			}
		})
	}
}
