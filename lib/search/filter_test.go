package search_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/andreasphil/one/lib/note"
	"github.com/andreasphil/one/lib/search"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func searchResultTitles(notes []note.Note) []string {
	titles := make([]string, len(notes))
	for i, n := range notes {
		titles[i] = n.Title
	}

	return titles
}

func parseNotes(t *testing.T, input string) []note.Note {
	t.Helper()

	notes, err := note.Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	return notes
}

const searchFixture = `# Groceries

Buy milk and eggs.

# Reading list

Books to read: SICP, TAOCP.

# 01.01.2026

Standup at 9.

## Groceries run

Went to the store for milk.
`

func resultTitles(results []search.Result[note.Note]) []string {
	titles := make([]string, len(results))
	for i, r := range results {
		titles[i] = r.Item.Title
	}

	return titles
}

func matching(matches int) search.Filter[note.Note] {
	return func(note.Note) (bool, []search.Match) {
		if matches == 0 {
			return true, nil
		}

		return true, make([]search.Match, matches)
	}
}

func rejecting() search.Filter[note.Note] {
	return func(note.Note) (bool, []search.Match) {
		return false, nil
	}
}

func withTitle(titles ...string) search.Filter[note.Note] {
	return func(n note.Note) (bool, []search.Match) {
		return slices.Contains(titles, n.Title), nil
	}
}

func TestNot(t *testing.T) {
	type testcase struct {
		name     string
		filter   search.Filter[note.Note]
		expected bool
	}

	testcases := []testcase{
		{
			name:     "rejects what the filter matches",
			filter:   matching(0),
			expected: false,
		},
		{
			name:     "matches what the filter rejects",
			filter:   rejecting(),
			expected: true,
		},
		{
			name:     "cancels out when applied twice",
			filter:   search.Not(rejecting()),
			expected: false,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			got, _ := search.Not(tc.filter)(note.New("Any"))

			if got != tc.expected {
				t.Errorf("Not(filter)(note) = %v, want %v", got, tc.expected)
			}
		})
	}
}

func TestNotDiscardsMatches(t *testing.T) {
	_, got := search.Not(rejecting())(note.New("Any"))

	if len(got) != 0 {
		t.Errorf("Not(filter)(note) matches = %d, want 0", len(got))
	}
}

func TestFilterChainApply(t *testing.T) {
	type testcase struct {
		name        string
		chain       search.FilterChain[note.Note]
		expected    bool
		expectedLen int
	}

	testcases := []testcase{
		{
			name:     "does not match for an empty chain",
			chain:    search.FilterChain[note.Note]{},
			expected: false,
		},
		{
			name:     "does not match for a nil chain",
			chain:    nil,
			expected: false,
		},
		{
			name:     "matches if the only filter matches",
			chain:    search.FilterChain[note.Note]{matching(0)},
			expected: true,
		},
		{
			name:     "does not match if the only filter rejects",
			chain:    search.FilterChain[note.Note]{rejecting()},
			expected: false,
		},
		{
			name:     "matches if every filter matches",
			chain:    search.FilterChain[note.Note]{matching(0), matching(0)},
			expected: true,
		},
		{
			name:     "does not match if a later filter rejects",
			chain:    search.FilterChain[note.Note]{matching(0), rejecting()},
			expected: false,
		},
		{
			name:     "does not match if an earlier filter rejects",
			chain:    search.FilterChain[note.Note]{rejecting(), matching(0)},
			expected: false,
		},
		{
			name:        "collects the matches of a single filter",
			chain:       search.FilterChain[note.Note]{matching(2)},
			expected:    true,
			expectedLen: 2,
		},
		{
			name:        "collects the matches of every filter",
			chain:       search.FilterChain[note.Note]{matching(1), matching(2)},
			expected:    true,
			expectedLen: 3,
		},
		{
			name:        "skips filters that match without reporting matches",
			chain:       search.FilterChain[note.Note]{matching(1), matching(0), matching(2)},
			expected:    true,
			expectedLen: 3,
		},
		{
			name:     "matches without matches if no filter reports any",
			chain:    search.FilterChain[note.Note]{matching(0), matching(0)},
			expected: true,
		},
		{
			name:     "discards the matches collected before a rejection",
			chain:    search.FilterChain[note.Note]{matching(2), rejecting()},
			expected: false,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			got, gotMatches := tc.chain.Apply(note.New("Any"))

			if got != tc.expected {
				t.Errorf("Apply(note) = %v, want %v", got, tc.expected)
			}

			if len(gotMatches) != tc.expectedLen {
				t.Errorf("Apply(note) matches = %d, want %d", len(gotMatches), tc.expectedLen)
			}
		})
	}
}

func TestFilterChainApplyStopsAtTheFirstRejection(t *testing.T) {
	calls := 0
	counting := func(note.Note) (bool, []search.Match) {
		calls++
		return true, nil
	}

	chain := search.FilterChain[note.Note]{rejecting(), counting}

	if ok, _ := chain.Apply(note.New("Any")); ok {
		t.Error("Apply(note) = true, want false")
	}

	if calls != 0 {
		t.Errorf("Apply(note) called %d filters after a rejection, want 0", calls)
	}
}

func TestSearch(t *testing.T) {
	type testcase struct {
		name     string
		chain    search.FilterChain[note.Note]
		expected []string
	}

	testcases := []testcase{
		{
			name:  "returns every note if the chain matches everything",
			chain: search.FilterChain[note.Note]{matching(0)},
			expected: []string{
				"Groceries", "Reading list", "01.01.2026", "Groceries run",
			},
		},
		{
			name:     "returns no results if the chain rejects everything",
			chain:    search.FilterChain[note.Note]{rejecting()},
			expected: []string{},
		},
		{
			name:     "returns no results for an empty chain",
			chain:    search.FilterChain[note.Note]{},
			expected: []string{},
		},
		{
			name:     "returns only the notes the chain matches",
			chain:    search.FilterChain[note.Note]{withTitle("Reading list")},
			expected: []string{"Reading list"},
		},
		{
			name:     "returns child notes of non-matching parents as results of their own",
			chain:    search.FilterChain[note.Note]{withTitle("Groceries run")},
			expected: []string{"Groceries run"},
		},
		{
			name:     "applies every filter in the chain",
			chain:    search.FilterChain[note.Note]{withTitle("Groceries", "Reading list"), withTitle("Groceries")},
			expected: []string{"Groceries"},
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			notes := parseNotes(t, searchFixture)

			got := resultTitles(search.Search(note.Flat(notes), tc.chain))

			if diff := cmp.Diff(tc.expected, got, cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("Search(notes, chain) mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSearchVisitsChildrenDepthFirst(t *testing.T) {
	input := `# 01.01.2026

Note about x.

## Child 1

About x.

## Child 2

About x.

# 02.01.2026

Also about x.
`

	notes := parseNotes(t, input)

	got := resultTitles(search.Search(note.Flat(notes), search.FilterChain[note.Note]{matching(0)}))
	want := []string{
		"01.01.2026", "Child 1", "Child 2", "02.01.2026",
	}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Search(notes, chain) mismatch (-want +got):\n%s", diff)
	}
}

func TestSearchReturnsMatchesWithEachResult(t *testing.T) {
	notes := parseNotes(t, searchFixture)
	chain := search.FilterChain[note.Note]{matching(1), matching(2)}

	got := search.Search(note.Flat(notes), chain)
	if len(got) == 0 {
		t.Fatal("Search(notes, chain) returned no results, want all notes")
	}

	for _, r := range got {
		if len(r.Matches) != 3 {
			t.Errorf("Search(notes, chain) matches for %q = %d, want 3", r.Item.Title, len(r.Matches))
		}
	}
}

func TestSearchHandlesEmptyInput(t *testing.T) {
	chain := search.FilterChain[note.Note]{matching(0)}

	t.Run("empty slice", func(t *testing.T) {
		if got := search.Search([]note.Note{}, chain); len(got) != 0 {
			t.Errorf("Search([], chain) = %v, want no results", resultTitles(got))
		}
	})

	t.Run("nil slice", func(t *testing.T) {
		if got := search.Search(nil, chain); len(got) != 0 {
			t.Errorf("Search(nil, chain) = %v, want no results", resultTitles(got))
		}
	})
}

func TestSearchDoesNotModifyInput(t *testing.T) {
	notes := parseNotes(t, searchFixture)
	before := parseNotes(t, searchFixture)

	search.Search(note.Flat(notes), search.FilterChain[note.Note]{matching(0)})

	if diff := cmp.Diff(searchResultTitles(before), searchResultTitles(notes)); diff != "" {
		t.Errorf("Search() modified its input (-before +after):\n%s", diff)
	}

	if got, want := len(notes[2].Children), len(before[2].Children); got != want {
		t.Errorf("Search() changed children = %d, want %d", got, want)
	}
}
