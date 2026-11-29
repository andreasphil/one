package web_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/andreasphil/one/lib/config"
	"github.com/andreasphil/one/web"
)

func post(t *testing.T, handler http.Handler, path string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func save(t *testing.T, handler http.Handler, kind string, value string, saved bool) *httptest.ResponseRecorder {
	t.Helper()

	return post(t, handler, "/saved/", url.Values{
		"kind":  {kind},
		"value": {value},
		"saved": {fmt.Sprint(saved)},
	})
}

func navOf(t *testing.T, body string) string {
	t.Helper()

	start := strings.Index(body, `<nav class="navigation" id="navigation">`)
	end := strings.Index(body, "</aside>")
	if start < 0 || end < start {
		t.Fatalf("body has no navigation, got:\n%s", body)
	}

	return body[start:end]
}

type fakeConfigStore struct{ config config.Config }

func (f *fakeConfigStore) Config() config.Config { return f.config }

func (f *fakeConfigStore) UpdateConfig(update func(config.Config) config.Config) error {
	f.config = update(f.config)
	return nil
}

func assertCurrentSavedLink(t *testing.T, nav, href, title string) {
	t.Helper()

	link := regexp.MustCompile(`href="` + regexp.QuoteMeta(href) + `"\s+title="` + regexp.QuoteMeta(title) + `"\s+aria-current="page"`)
	if !link.MatchString(nav) {
		t.Errorf("saved link %q is not marked as the current page:\n%s", title, nav)
	}
}

func newSavedTestRouter(t *testing.T, saved ...config.Saved) (http.Handler, *fakeConfigStore) {
	t.Helper()

	store := &fakeConfigStore{config: config.Config{Saved: saved}}
	router := web.NewRouter(web.RouterArgs{Notes: fakeNotesProvider(parseNotes(t, tagNotes)), Config: store})

	return router, store
}

func TestSavedShowsFallbackWhenEmpty(t *testing.T) {
	router, _ := newSavedTestRouter(t)

	nav := navOf(t, get(t, router, "/notes/").Body.String())

	assertContainsAll(t, nav, "Saved", `fallback-for="empty"`, "Nothing saved yet.")
}

func TestSavedListsItemsInSidebar(t *testing.T) {
	router, _ := newSavedTestRouter(t,
		config.Saved{Kind: config.KindNote, Value: "reading-list"},
		config.Saved{Kind: config.KindTag, Value: "groceries"},
		config.Saved{Kind: config.KindSearch, Value: "milk & eggs"},
	)

	nav := navOf(t, get(t, router, "/notes/").Body.String())

	assertContainsAll(t, nav,
		`href="/notes/reading-list/"`,
		"Reading list",
		`href="/tags/groceries/"`,
		`href="/search/?query=milk&#43;%26&#43;eggs"`,
		"milk &amp; eggs",
	)

	if strings.Contains(nav, "Nothing saved yet.") {
		t.Errorf("navigation shows the empty state despite saved items:\n%s", nav)
	}
}

func TestSavedItemsAreSortedAlphabetically(t *testing.T) {
	router, _ := newSavedTestRouter(t,
		config.Saved{Kind: config.KindSearch, Value: "milk"},
		config.Saved{Kind: config.KindNote, Value: "reading-list"},
		config.Saved{Kind: config.KindTag, Value: "Books"},
		config.Saved{Kind: config.KindTag, Value: "groceries"},
	)

	nav := navOf(t, get(t, router, "/notes/").Body.String())

	want := []string{`title="Books"`, `title="groceries"`, `title="milk"`, `title="Reading list"`}
	last := -1

	for _, w := range want {
		i := strings.Index(nav, w)
		if i < last {
			t.Fatalf("saved items are not in alphabetical order, want %v:\n%s", want, nav)
		}
		last = i
	}
}

func TestSavedSkipsNotesThatNoLongerExist(t *testing.T) {
	router, _ := newSavedTestRouter(t, config.Saved{Kind: config.KindNote, Value: "deleted-note"})

	nav := navOf(t, get(t, router, "/notes/").Body.String())

	if strings.Contains(nav, "deleted-note") {
		t.Errorf("navigation links to a missing note:\n%s", nav)
	}
}

func TestSavedMarksCurrentPageInSidebar(t *testing.T) {
	router, _ := newSavedTestRouter(t,
		config.Saved{Kind: config.KindSearch, Value: "milk"},
		config.Saved{Kind: config.KindTag, Value: "books"},
	)

	nav := navOf(t, get(t, router, "/search/?query=milk").Body.String())

	assertCurrentSavedLink(t, nav, "/search/?query=milk", "milk")

	if n := strings.Count(nav, `aria-current="page"`); n != 2 {
		t.Errorf("active nav entries = %d, want 2 (search link and saved search)", n)
	}
}

func TestSavedSearchIsRecognizedDespiteSurroundingSpaces(t *testing.T) {
	router, _ := newSavedTestRouter(t, config.Saved{Kind: config.KindSearch, Value: "milk"})

	body := get(t, router, "/search/?query=milk%20").Body.String()

	assertContainsAll(t, mainOf(t, body), `aria-pressed="true"`, `name="value" value="milk"`)
	assertCurrentSavedLink(t, navOf(t, body), "/search/?query=milk", "milk")
}

func TestSaveTagRedirectsBackAndShowsItAsSaved(t *testing.T) {
	router, store := newSavedTestRouter(t)

	rec := save(t, router, "tag", "groceries", true)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusSeeOther)
	}

	if loc := rec.Header().Get("Location"); loc != "/tags/groceries/" {
		t.Errorf("Location = %q, want %q", loc, "/tags/groceries/")
	}

	if !store.config.IsSaved(config.Saved{Kind: config.KindTag, Value: "groceries"}) {
		t.Errorf("tag was not saved, config = %+v", store.config)
	}

	main := mainOf(t, get(t, router, "/tags/groceries/").Body.String())

	assertContainsAll(t, main,
		`aria-pressed="true"`,
		`data-tooltip="Remove from saved"`,
		`name="saved" value="false"`,
	)
}

func TestUnsaveRemovesItem(t *testing.T) {
	item := config.Saved{Kind: config.KindSearch, Value: "milk"}
	router, store := newSavedTestRouter(t, item)

	rec := save(t, router, "search", "milk", false)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusSeeOther)
	}

	if loc := rec.Header().Get("Location"); loc != "/search/?query=milk" {
		t.Errorf("Location = %q, want %q", loc, "/search/?query=milk")
	}

	if store.config.IsSaved(item) {
		t.Errorf("search is still saved, config = %+v", store.config)
	}
}

func TestSaveRejectsInvalidItems(t *testing.T) {
	type testcase struct {
		name  string
		form  url.Values
		state string
	}

	tests := []testcase{
		{name: "unknown kind", form: url.Values{"kind": {"folder"}, "value": {"x"}, "saved": {"true"}}},
		{name: "empty value", form: url.Values{"kind": {"tag"}, "value": {"  "}, "saved": {"true"}}},
		{name: "missing state", form: url.Values{"kind": {"tag"}, "value": {"books"}}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router, store := newSavedTestRouter(t)

			rec := post(t, router, "/saved/", tc.form)

			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
			}

			if len(store.config.Saved) != 0 {
				t.Errorf("config changed, want it untouched: %+v", store.config)
			}
		})
	}
}

func TestSaveRejectsCrossOriginRequests(t *testing.T) {
	router, store := newSavedTestRouter(t)

	form := url.Values{"kind": {"tag"}, "value": {"books"}, "saved": {"true"}}
	req := httptest.NewRequest(http.MethodPost, "/saved/", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusForbidden)
	}

	if len(store.config.Saved) != 0 {
		t.Errorf("config changed, want it untouched: %+v", store.config)
	}
}

func TestSaveWithoutConfigStoreKeepsItemsInMemory(t *testing.T) {
	router, _ := newTestRouter(t, tagNotes)

	save(t, router, "tag", "books", true)

	nav := navOf(t, get(t, router, "/notes/").Body.String())

	assertContainsAll(t, nav, `href="/tags/books/"`)
}

func TestNoteShowsSaveButtonWithLabel(t *testing.T) {
	router, _ := newSavedTestRouter(t)

	main := mainOf(t, get(t, router, "/notes/reading-list/").Body.String())

	assertContainsAll(t, main,
		`name="kind" value="note"`,
		`name="value" value="reading-list"`,
		`aria-pressed="false"`,
		"Save\n",
	)
}

func TestNoteShowsSavedLabelWhenSaved(t *testing.T) {
	router, _ := newSavedTestRouter(t, config.Saved{Kind: config.KindNote, Value: "reading-list"})

	main := mainOf(t, get(t, router, "/notes/reading-list/").Body.String())

	assertContainsAll(t, main, `aria-pressed="true"`, "Saved\n")
}

func TestSaveButtonHasKeyboardShortcut(t *testing.T) {
	router, _ := newSavedTestRouter(t)

	for _, path := range []string{"/notes/reading-list/", "/tags/books/", "/search/?query=milk"} {
		main := mainOf(t, get(t, router, path).Body.String())
		assertContainsAll(t, main, `data-focuskey="s"`)
	}
}

func TestSearchWithoutQueryHasNoSaveButton(t *testing.T) {
	router, _ := newSavedTestRouter(t)

	main := mainOf(t, get(t, router, "/search/").Body.String())

	if strings.Contains(main, "save-button") {
		t.Errorf("search without a query shows a save button:\n%s", main)
	}
}

func TestRecentNotesAreLimited(t *testing.T) {
	var markdown strings.Builder
	for i := range 25 {
		fmt.Fprintf(&markdown, "# Note %02d\n\nContent.\n\n", i)
	}

	router, _ := newTestRouter(t, markdown.String())

	nav := navOf(t, get(t, router, "/notes/").Body.String())

	assertContainsAll(t, nav, "Recent", "Note 19")

	if strings.Contains(nav, "Note 20") {
		t.Errorf("navigation lists more than 20 recent notes:\n%s", nav)
	}
}
