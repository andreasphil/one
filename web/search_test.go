package web_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/andreasphil/one/lib/note"
	"github.com/andreasphil/one/lib/search"
	"github.com/andreasphil/one/web"
	"github.com/google/go-cmp/cmp"
)

const searchNotes = `# Groceries

Buy **milk** and eggs.

# Reading list

Books to read.

# 01.02.2026

Standup at 9.

## Groceries run

Went to the store for milk.
`

func TestGetSearchWithoutQueryShowsOnlySearchBox(t *testing.T) {
	router, _ := newTestRouter(t, searchNotes)

	rec := get(t, router, "/search/")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()

	assertContainsAll(t, body,
		"<title>Search - One</title>",
		`id="searchbox"`,
		`value=""`,
		"Recent",
	)

	for _, unwanted := range []string{"result for", "results for", "No search results."} {
		if strings.Contains(body, unwanted) {
			t.Errorf("body contains %q, want no result section without a query:\n%s", unwanted, body)
		}
	}
}

func TestGetSearchMarksSearchActiveInNavigation(t *testing.T) {
	router, _ := newTestRouter(t, searchNotes)

	rec := get(t, router, "/search/")

	if n := strings.Count(rec.Body.String(), `aria-current="page"`); n != 1 {
		t.Errorf("active nav entry = %d, want 1, body:\n%s", n, rec.Body.String())
	}
}

func TestGetSearchListsMatchingNotes(t *testing.T) {
	router, _ := newTestRouter(t, searchNotes)

	rec := get(t, router, "/search/?query=milk")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	assertGolden(t, "search_results.html", rec.Body.String())
}

func TestGetSearchRendersResultContentAsHTML(t *testing.T) {
	router, _ := newTestRouter(t, searchNotes)

	rec := get(t, router, "/search/?query=eggs")

	assertContainsAll(t, rec.Body.String(),
		"<p>Buy <strong>milk</strong> and eggs.</p>",
	)
}

func TestGetSearchCountIsSingularForOneResult(t *testing.T) {
	router, _ := newTestRouter(t, searchNotes)

	rec := get(t, router, "/search/?query=Books")

	body := rec.Body.String()

	assertContainsAll(t, body, "1 result for")

	if strings.Contains(body, "1 results for") {
		t.Errorf("body contains %q, want the singular result count:\n%s", "1 results for", body)
	}
}

func TestGetSearchKeepsQueryInSearchBox(t *testing.T) {
	router, _ := newTestRouter(t, searchNotes)

	rec := get(t, router, "/search/?query=milk")

	assertContainsAll(t, rec.Body.String(), `value="milk"`)
}

func TestGetSearchShowsQueryInTitle(t *testing.T) {
	router, _ := newTestRouter(t, searchNotes)

	rec := get(t, router, "/search/?query=milk")

	assertContainsAll(t, rec.Body.String(), `<title>Search for &#34;milk&#34; - One</title>`)
}

func TestGetSearchEscapesQuery(t *testing.T) {
	router, _ := newTestRouter(t, searchNotes)

	rec := get(t, router, "/search/?query=%3Cscript%3Ealert(1)%3C%2Fscript%3E")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()

	assertContainsAll(t, body, "&lt;script&gt;alert(1)&lt;/script&gt;")

	if strings.Contains(body, "<script>alert(1)</script>") {
		t.Errorf("body contains the unescaped query, want it escaped:\n%s", body)
	}
}

func TestGetSearchShowsDateOfChildNotes(t *testing.T) {
	router, _ := newTestRouter(t, searchNotes)

	rec := get(t, router, "/search/?query=store")

	assertContainsAll(t, rec.Body.String(),
		`<a href="/notes/2026-02-01-groceries-run/">Groceries run</a>`,
		"(01.02.2026)",
	)
}

func TestGetSearchOmitsDateOfDailyNote(t *testing.T) {
	router, _ := newTestRouter(t, searchNotes)

	rec := get(t, router, "/search/?query=Standup")

	body := rec.Body.String()

	assertContainsAll(t, body, `<a href="/notes/2026-02-01/">01.02.2026</a>`)

	if strings.Contains(body, "(on 01.02.2026)") {
		t.Errorf("body repeats the date of the daily note, want it omitted:\n%s", body)
	}
}

func TestGetSearchOmitsDateOfUndatedNote(t *testing.T) {
	router, _ := newTestRouter(t, searchNotes)

	rec := get(t, router, "/search/?query=Books")

	if body := rec.Body.String(); strings.Contains(body, "(on ") {
		t.Errorf("body shows a date for a note without one, want none:\n%s", body)
	}
}

func TestGetSearchWithoutResultsShowsFallback(t *testing.T) {
	router, _ := newTestRouter(t, searchNotes)

	rec := get(t, router, "/search/?query=nonexistent")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	assertGolden(t, "search_no_results.html", rec.Body.String())
}

func TestGetSearchWithNoNotesShowsFallback(t *testing.T) {
	router, _ := newTestRouter(t, "")

	rec := get(t, router, "/search/?query=anything")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	assertContainsAll(t, rec.Body.String(), "0 results for", "No search results.")
}

func TestGetSearchSupportsQuerySyntax(t *testing.T) {
	type testcase struct {
		name     string
		query    string
		expected string
	}

	testcases := []testcase{
		{name: "words in any order", query: "eggs+buy", expected: "1 result for"},
		{name: "exact phrase", query: "%22to+read%22", expected: "1 result for"},
		{name: "tag", query: "%23shopping", expected: "2 results for"},
		{name: "note property", query: "has%3Atag", expected: "2 results for"},
		{name: "negation", query: "milk+-%23shopping", expected: "0 results for"},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			router, _ := newTestRouter(t, searchTaggedNotes)

			rec := get(t, router, "/search/?query="+tc.query)

			assertContainsAll(t, rec.Body.String(), tc.expected)
		})
	}
}

const searchTaggedNotes = `# Groceries

Buy milk and eggs. #shopping

# Reading list

Books to read.

## Groceries run

Went to the store for milk. #shopping
`

func TestGetSearchShowsInvalidQuery(t *testing.T) {
	router, _ := newTestRouter(t, searchNotes)

	rec := get(t, router, "/search/?query=%22milk")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()

	assertContainsAll(t, body,
		`data-fallback-for="error"`,
		"Something's wrong with this search.",
		"invalid query: unclosed quote at 0",
		`value="&#34;milk"`,
	)

	for _, unwanted := range []string{"results for", "No search results.", "Recent searches"} {
		if strings.Contains(body, unwanted) {
			t.Errorf("body contains %q, want only the error for an invalid query:\n%s", unwanted, body)
		}
	}
}

func TestGetSearchPassesMatchesToTheClient(t *testing.T) {
	type testcase struct {
		name     string
		query    string
		expected string
	}

	testcases := []testcase{
		{
			name:     "words and tags",
			query:    "eggs+%23shopping",
			expected: `{"groceries":[{"kind":"text","value":"eggs","caseSensitive":false},{"kind":"tag","value":"shopping","caseSensitive":true}]}`,
		},
		{
			name:     "case-sensitive words",
			query:    "Buy",
			expected: `{"groceries":[{"kind":"text","value":"Buy","caseSensitive":true}]}`,
		},
		{
			name:     "without negated terms",
			query:    "eggs+-books",
			expected: `{"groceries":[{"kind":"text","value":"eggs","caseSensitive":false}]}`,
		},
		{
			name:     "without duplicates",
			query:    "eggs+eggs",
			expected: `{"groceries":[{"kind":"text","value":"eggs","caseSensitive":false}]}`,
		},
		{
			name:     "without properties",
			query:    "eggs+has%3Atag",
			expected: `{"groceries":[{"kind":"text","value":"eggs","caseSensitive":false}]}`,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			router, _ := newTestRouter(t, searchTaggedNotes)

			rec := get(t, router, "/search/?query="+tc.query)

			assertContainsAll(t, rec.Body.String(),
				`<script type="application/json" id="clientState.SearchMatches">`+tc.expected+`</script>`,
			)
		})
	}
}

func toSearchResults(notes []note.Note) []search.Result[note.Note] {
	results := make([]search.Result[note.Note], 0, len(notes))
	for _, n := range notes {
		results = append(results, search.Result[note.Note]{Item: n})
	}

	return results
}

func TestMapToSearchResultsFields(t *testing.T) {
	renderer := newTestMarkdownRenderer(nil)
	date := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)

	type testcase struct {
		name     string
		note     note.Note
		expected web.SearchResult
	}

	testcases := []testcase{
		{
			name: "maps title, slug and content",
			note: note.Note{Title: "Groceries", Raw: "# Groceries\n\nBuy **milk**.\n"},
			expected: web.SearchResult{
				Title: "Groceries",
				Slug:  "groceries",
				HTML:  "<p>Buy <strong>milk</strong>.</p>\n",
			},
		},
		{
			name: "maps the date of a child note",
			note: note.Note{Title: "Groceries run", Kind: note.KindChild, Date: date, Raw: "## Groceries run\n"},
			expected: web.SearchResult{
				Title: "Groceries run",
				Slug:  "2026-02-01-groceries-run",
				Date:  date,
			},
		},
		{
			name: "omits the date of a daily note",
			note: note.Note{Title: "01.02.2026", Kind: note.KindDaily, Date: date, Raw: "# 01.02.2026\n"},
			expected: web.SearchResult{
				Title: "01.02.2026",
				Slug:  "2026-02-01",
			},
		},
		{
			name:     "maps empty note",
			note:     note.Note{},
			expected: web.SearchResult{},
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := web.MapToSearchResults(toSearchResults([]note.Note{tc.note}), renderer)
			if err != nil {
				t.Fatalf("MapToSearchResults() error = %v", err)
			}

			if diff := cmp.Diff([]web.SearchResult{tc.expected}, got); diff != "" {
				t.Errorf("MapToSearchResults() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMapToSearchResultsResolvesWikiLinks(t *testing.T) {
	notes := parseNotes(t, "# Groceries\n\nSee [[Reading list]] and [[Nonexistent]].\n\n# Reading list\n\nBooks.\n")
	renderer := newTestMarkdownRenderer(notes)

	results, err := web.MapToSearchResults(toSearchResults(notes[:1]), renderer)
	if err != nil {
		t.Fatalf("MapToSearchResults() error = %v", err)
	}

	html := string(results[0].HTML)

	if !strings.Contains(html, `<a class="wikilink" href="/notes/reading-list/">`) {
		t.Errorf("HTML does not link the existing note, got:\n%s", html)
	}

	if !strings.Contains(html, `<a class="wikilink unresolved" href="/notes/nonexistent/">`) {
		t.Errorf("HTML does not mark the link to the missing note unresolved, got:\n%s", html)
	}
}

func TestMapToSearchResults(t *testing.T) {
	renderer := newTestMarkdownRenderer(nil)

	t.Run("maps each note to a result, without flattening children", func(t *testing.T) {
		notes := parseNotes(t, "# Groceries\n\nBuy milk.\n\n## Groceries run\n\nWent to the store.\n\n# Reading list\n\nBooks.\n")

		results, err := web.MapToSearchResults(toSearchResults(notes), renderer)
		if err != nil {
			t.Fatalf("MapToSearchResults() error = %v", err)
		}

		got := make([]string, 0, len(results))
		for _, result := range results {
			got = append(got, result.Title)
		}

		want := []string{"Groceries", "Reading list"}

		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("MapToSearchResults() titles mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("returns an empty slice for no notes", func(t *testing.T) {
		for name, results := range map[string][]search.Result[note.Note]{"nil": nil, "empty": {}} {
			t.Run(name, func(t *testing.T) {
				got, err := web.MapToSearchResults(results, renderer)
				if err != nil {
					t.Fatalf("MapToSearchResults() error = %v", err)
				}

				if got == nil {
					t.Fatalf("MapToSearchResults(%s) = nil, want a non-nil slice", name)
				}

				if len(got) != 0 {
					t.Errorf("MapToSearchResults(%s) = %+v, want an empty slice", name, got)
				}
			})
		}
	})
}
