package note_test

import (
	"strings"
	"testing"

	"github.com/andreasphil/one/lib/note"
	"github.com/andreasphil/one/lib/search"
	"github.com/andreasphil/one/util"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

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

func applies(f search.Filter[note.Note], n note.Note) bool {
	ok, _ := f(n)
	return ok
}

func tagged(title string, tags ...string) note.Note {
	values := make([]note.Tag, 0, len(tags))
	for _, tag := range tags {
		values = append(values, note.NewTag(tag))
	}

	return note.Note{Title: title, Tags: util.NewSetFrom(values)}
}

func TestFilterHasTag(t *testing.T) {
	type testcase struct {
		name     string
		note     note.Note
		tag      note.Tag
		expected bool
	}

	testcases := []testcase{
		{
			name:     "matches a note carrying the tag",
			note:     tagged("A", "work"),
			tag:      note.NewTag("work"),
			expected: true,
		},
		{
			name:     "matches one of several tags",
			note:     tagged("A", "work", "idea", "recipe"),
			tag:      note.NewTag("idea"),
			expected: true,
		},
		{
			name:     "does not match a note carrying other tags",
			note:     tagged("A", "work"),
			tag:      note.NewTag("idea"),
			expected: false,
		},
		{
			name:     "does not match an untagged note",
			note:     note.New("A"),
			tag:      note.NewTag("work"),
			expected: false,
		},
		{
			name:     "does not match a tag the note's tag starts with",
			note:     tagged("A", "workshop"),
			tag:      note.NewTag("work"),
			expected: false,
		},
		{
			name:     "does not match a tag that starts with the note's tag",
			note:     tagged("A", "work"),
			tag:      note.NewTag("workshop"),
			expected: false,
		},
		{
			name:     "accepts the tag name with a leading hash",
			note:     tagged("A", "work"),
			tag:      note.NewTag("#work"),
			expected: true,
		},
		{
			name:     "distinguishes tags differing in case",
			note:     tagged("A", "Work"),
			tag:      note.NewTag("work"),
			expected: false,
		},
		{
			name:     "does not match a note with a nil tag set",
			note:     note.Note{Title: "A"},
			tag:      note.NewTag("work"),
			expected: false,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			got := applies(note.FilterHasTag(tc.tag), tc.note)

			if got != tc.expected {
				t.Errorf("FilterHasTag(%v)(note) = %v, want %v", tc.tag, got, tc.expected)
			}
		})
	}
}

func TestFilterIsTagged(t *testing.T) {
	type testcase struct {
		name     string
		note     note.Note
		expected bool
	}

	testcases := []testcase{
		{
			name:     "matches a note with one tag",
			note:     tagged("A", "work"),
			expected: true,
		},
		{
			name:     "matches a note with several tags",
			note:     tagged("A", "work", "idea"),
			expected: true,
		},
		{
			name:     "does not match a note with no tags",
			note:     note.New("A"),
			expected: false,
		},
		{
			name:     "does not match a note with a nil tag set",
			note:     note.Note{Title: "A"},
			expected: false,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			got := applies(note.FilterIsTagged(), tc.note)

			if got != tc.expected {
				t.Errorf("FilterIsTagged()(note) = %v, want %v", got, tc.expected)
			}
		})
	}
}

func TestFilterExactPhrase(t *testing.T) {
	type testcase struct {
		name     string
		phrase   string
		expected []string
	}

	testcases := []testcase{
		{
			name:     "matches in the title",
			phrase:   "Reading",
			expected: []string{"Reading list"},
		},
		{
			name:     "matches in the content",
			phrase:   "Standup",
			expected: []string{"01.01.2026"},
		},
		{
			name:     "matches a substring of a word",
			phrase:   "roceri",
			expected: []string{"Groceries", "Groceries run"},
		},
		{
			name:     "ignores case of the phrase",
			phrase:   "READING",
			expected: []string{"Reading list"},
		},
		{
			name:     "ignores case of the note",
			phrase:   "sicp",
			expected: []string{"Reading list"},
		},
		{
			name:     "matches across words",
			phrase:   "milk and eggs",
			expected: []string{"Groceries"},
		},
		{
			name:     "returns child notes as results of their own",
			phrase:   "store",
			expected: []string{"Groceries run"},
		},
		{
			name:     "does not match a parent for content of its children",
			phrase:   "Went to the store",
			expected: []string{"Groceries run"},
		},
		{
			name:     "does not match when the phrase is not contained exactly",
			phrase:   "milkeggs",
			expected: []string{},
		},
		{
			name:     "does not match approximately",
			phrase:   "grocerys",
			expected: []string{},
		},
		{
			name:     "does not match a phrase nothing contains",
			phrase:   "nonexistent",
			expected: []string{},
		},
		{
			name:   "matches every note for an empty phrase",
			phrase: "",
			expected: []string{
				"Groceries", "Reading list", "01.01.2026", "Groceries run",
			},
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			notes := parseNotes(t, searchFixture)
			chain := search.FilterChain[note.Note]{note.FilterExactPhrase(tc.phrase, false)}

			got := resultTitles(search.Search(note.Flat(notes), chain))

			if diff := cmp.Diff(tc.expected, got, cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("FilterExactPhrase(%q, false) mismatch (-want +got):\n%s", tc.phrase, diff)
			}
		})
	}
}

func TestFilterExactPhraseCaseSensitive(t *testing.T) {
	type testcase struct {
		name     string
		phrase   string
		expected []string
	}

	testcases := []testcase{
		{
			name:     "matches a phrase in the same case",
			phrase:   "SICP",
			expected: []string{"Reading list"},
		},
		{
			name:     "does not match a phrase in a different case",
			phrase:   "sicp",
			expected: []string{},
		},
		{
			name:     "does not match a title in a different case",
			phrase:   "reading",
			expected: []string{},
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			notes := parseNotes(t, searchFixture)
			chain := search.FilterChain[note.Note]{note.FilterExactPhrase(tc.phrase, true)}

			got := resultTitles(search.Search(note.Flat(notes), chain))

			if diff := cmp.Diff(tc.expected, got, cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("FilterExactPhrase(%q, true) mismatch (-want +got):\n%s", tc.phrase, diff)
			}
		})
	}
}

func TestFilterExactPhraseTreatsPhraseLiterally(t *testing.T) {
	type testcase struct {
		name     string
		phrase   string
		expected []string
	}

	input := `# Regex

Matching .* is fun (sometimes).

# Plain

Matching everything is fun.
`

	testcases := []testcase{
		{
			name:     "does not treat the phrase as a pattern",
			phrase:   ".*",
			expected: []string{"Regex"},
		},
		{
			name:     "matches parentheses literally",
			phrase:   "(sometimes)",
			expected: []string{"Regex"},
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			notes := parseNotes(t, input)
			chain := search.FilterChain[note.Note]{note.FilterExactPhrase(tc.phrase, false)}

			got := resultTitles(search.Search(note.Flat(notes), chain))

			if diff := cmp.Diff(tc.expected, got, cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("FilterExactPhrase(%q, false) mismatch (-want +got):\n%s", tc.phrase, diff)
			}
		})
	}
}

const quoteAndSnippetFixture = `# Plain

Nothing special, 1 > 0.

# Quote

> Someone said something

# Snippet

` + "```" + `
a > b
` + "```" + `

# Both

> Quote

` + "```go" + `
x := 1
` + "```" + `
`

func TestFilterHasQuote(t *testing.T) {
	notes := parseNotes(t, quoteAndSnippetFixture)
	got := resultTitles(search.Search(note.Flat(notes), search.FilterChain[note.Note]{note.FilterHasQuote()}))

	if diff := cmp.Diff([]string{"Quote", "Both"}, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestFilterHasSnippet(t *testing.T) {
	notes := parseNotes(t, quoteAndSnippetFixture)
	got := resultTitles(search.Search(note.Flat(notes), search.FilterChain[note.Note]{note.FilterHasSnippet()}))

	if diff := cmp.Diff([]string{"Snippet", "Both"}, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestFilterExactPhraseReturnsThePhraseAsMatch(t *testing.T) {
	notes := parseNotes(t, searchFixture)

	_, got := note.FilterExactPhrase("milk", false)(notes[0])

	want := []search.Match{{Kind: search.MatchText, Value: "milk", CaseSensitive: false}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("FilterExactPhrase(%q, false) matches mismatch (-want +got):\n%s", "milk", diff)
	}
}

func TestFilterExactPhraseReturnsNoMatchForAnEmptyPhrase(t *testing.T) {
	notes := parseNotes(t, searchFixture)

	ok, got := note.FilterExactPhrase("", false)(notes[0])

	if !ok || len(got) != 0 {
		t.Errorf("FilterExactPhrase(\"\", false) = %v, %v, want true and no matches", ok, got)
	}
}

func TestFilterExactPhraseReturnsNoMatchWhenNotFound(t *testing.T) {
	notes := parseNotes(t, searchFixture)

	ok, got := note.FilterExactPhrase("nonexistent", false)(notes[0])

	if ok || len(got) != 0 {
		t.Errorf("FilterExactPhrase(%q, false) = %v, %v, want false and no matches", "nonexistent", ok, got)
	}
}

func TestFilterHasTagReturnsTheTagAsMatch(t *testing.T) {
	_, got := note.FilterHasTag(note.NewTag("shopping"))(tagged("Groceries", "shopping"))

	want := []search.Match{{Kind: search.MatchTag, Value: "shopping", CaseSensitive: true}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("FilterHasTag(shopping) matches mismatch (-want +got):\n%s", diff)
	}
}

func TestFilterHasTagReturnsNoMatchWhenNotTagged(t *testing.T) {
	ok, got := note.FilterHasTag(note.NewTag("shopping"))(tagged("Groceries"))

	if ok || len(got) != 0 {
		t.Errorf("FilterHasTag(shopping) = %v, %v, want false and no matches", ok, got)
	}
}
