package note_test

import (
	"errors"
	"testing"

	"github.com/andreasphil/one/lib/note"
	"github.com/andreasphil/one/lib/search"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

const queryFixture = `# Groceries

Buy Milk and eggs. #errands

# Reading list

Books to read. #books #errands

> Read more

# Work

Fix the #build:

` + "```" + `
make all
` + "```" + `

# Untagged

Nothing about milk here, just #-signs and a
"buy milk" quote.
`

func TestQuery(t *testing.T) {
	type testcase struct {
		name     string
		query    string
		expected []string
	}

	testcases := []testcase{
		{
			name:     "finds nothing for an empty query",
			query:    "",
			expected: []string{},
		},
		{
			name:     "finds notes containing a word",
			query:    "books",
			expected: []string{"Reading list"},
		},
		{
			name:     "finds notes containing every word",
			query:    "milk buy",
			expected: []string{"Groceries", "Untagged"},
		},
		{
			name:     "finds notes containing a phrase",
			query:    `"buy milk"`,
			expected: []string{"Groceries", "Untagged"},
		},
		{
			name:     "ignores case for lowercase words",
			query:    "fix",
			expected: []string{"Work"},
		},
		{
			name:     "respects case for words with uppercase letters",
			query:    "Milk",
			expected: []string{"Groceries"},
		},
		{
			name:     "respects case for phrases with uppercase letters",
			query:    `"buy Milk"`,
			expected: []string{},
		},
		{
			name:     "finds notes with a tag",
			query:    "#errands",
			expected: []string{"Groceries", "Reading list"},
		},
		{
			name:     "does not find tags by partial name",
			query:    "#err",
			expected: []string{},
		},
		{
			name:     "treats a lone hash as text",
			query:    "#",
			expected: []string{"Groceries", "Reading list", "Work", "Untagged"},
		},
		{
			name:     "treats a hash in a phrase as text",
			query:    `"#-signs"`,
			expected: []string{"Untagged"},
		},
		{
			name:     "finds notes with any tag",
			query:    "has:tag",
			expected: []string{"Groceries", "Reading list", "Work"},
		},
		{
			name:     "finds notes with a quote",
			query:    "has:quote",
			expected: []string{"Reading list"},
		},
		{
			name:     "finds notes with a snippet",
			query:    "has:snippet",
			expected: []string{"Work"},
		},
		{
			name:     "excludes notes with a negated tag",
			query:    "milk -#errands",
			expected: []string{"Untagged"},
		},
		{
			name:     "excludes notes with a negated field",
			query:    "-has:tag",
			expected: []string{"Untagged"},
		},
		{
			name:     "excludes notes with a negated phrase",
			query:    `milk -"buy milk"`,
			expected: []string{},
		},
		{
			name:     "searches for unknown fields as text",
			query:    "build:",
			expected: []string{"Work"},
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			chain, err := note.Query(tc.query)
			if err != nil {
				t.Fatalf("Query(%q) error = %v", tc.query, err)
			}

			notes := parseNotes(t, queryFixture)
			got := resultTitles(search.Search(note.Flat(notes), chain))

			if diff := cmp.Diff(tc.expected, got, cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("Query(%q) mismatch (-want +got):\n%s", tc.query, diff)
			}
		})
	}
}

func TestQueryErrors(t *testing.T) {
	type testcase struct {
		name     string
		query    string
		expected error
	}

	testcases := []testcase{
		{
			name:     "unsupported has value",
			query:    "has:link",
			expected: search.ErrInvalidFieldValue,
		},
		{
			name:     "invalid syntax",
			query:    `"unclosed`,
			expected: search.ErrUnclosedQuote,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := note.Query(tc.query)

			if !errors.Is(err, tc.expected) {
				t.Errorf("Query(%q) error = %v, want %v", tc.query, err, tc.expected)
			}
		})
	}
}
