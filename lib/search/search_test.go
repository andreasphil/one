package search_test

import (
	"errors"
	"testing"

	"github.com/andreasphil/one/lib/search"
	"github.com/google/go-cmp/cmp"
)

func TestParseSearch(t *testing.T) {
	type testcase struct {
		name     string
		query    string
		expected search.ParsedQuery
	}

	testcases := []testcase{
		// words + basics
		{
			name:  "nothing",
			query: "",
			expected: search.ParsedQuery{
				Segments: []search.QuerySegment{},
			},
		},
		{
			name:  "single word",
			query: "one",
			expected: search.ParsedQuery{
				Segments: []search.QuerySegment{
					{Kind: search.KindWord, Value: "one", Negated: false},
				},
			},
		},
		{
			name:  "multiple words",
			query: "one two",
			expected: search.ParsedQuery{
				Segments: []search.QuerySegment{
					{Kind: search.KindWord, Value: "one", Negated: false},
					{Kind: search.KindWord, Value: "two", Negated: false},
				},
			},
		},
		{
			name:  "irregular whitespace",
			query: " one   two ",
			expected: search.ParsedQuery{
				Segments: []search.QuerySegment{
					{Kind: search.KindWord, Value: "one", Negated: false},
					{Kind: search.KindWord, Value: "two", Negated: false},
				},
			},
		},
		{
			name:  "line breaks and tabs",
			query: "one\ntwo\tthree",
			expected: search.ParsedQuery{
				Segments: []search.QuerySegment{
					{Kind: search.KindWord, Value: "one", Negated: false},
					{Kind: search.KindWord, Value: "two", Negated: false},
					{Kind: search.KindWord, Value: "three", Negated: false},
				},
			},
		},
		{
			name:  "non-ASCII characters",
			query: "Äpfel Früchte",
			expected: search.ParsedQuery{
				Segments: []search.QuerySegment{
					{Kind: search.KindWord, Value: "Äpfel", Negated: false},
					{Kind: search.KindWord, Value: "Früchte", Negated: false},
				},
			},
		},
		// phrases
		{
			name:  "exact phrase",
			query: `"one two"`,
			expected: search.ParsedQuery{
				Segments: []search.QuerySegment{
					{Kind: search.KindPhrase, Value: `one two`, Negated: false},
				},
			},
		},
		{
			name:  "mix of phrase and words",
			query: `one "two three" four`,
			expected: search.ParsedQuery{
				Segments: []search.QuerySegment{
					{Kind: search.KindWord, Value: "one", Negated: false},
					{Kind: search.KindPhrase, Value: "two three", Negated: false},
					{Kind: search.KindWord, Value: "four", Negated: false},
				},
			},
		},
		{
			name:  "irregular whitespace inside phrase",
			query: `" one  two "`,
			expected: search.ParsedQuery{
				Segments: []search.QuerySegment{
					{Kind: search.KindPhrase, Value: ` one  two `, Negated: false},
				},
			},
		},
		{
			name:  "empty phrase",
			query: `""`,
			expected: search.ParsedQuery{
				Segments: []search.QuerySegment{
					{Kind: search.KindPhrase, Value: "", Negated: false},
				},
			},
		},
		// field
		{
			name:  "field",
			query: "one:two",
			expected: search.ParsedQuery{
				Segments: []search.QuerySegment{
					{Kind: search.KindField, Field: "one", Value: "two", Negated: false},
				},
			},
		},
		{
			name:  "multiple fields",
			query: "one:two three:four",
			expected: search.ParsedQuery{
				Segments: []search.QuerySegment{
					{Kind: search.KindField, Field: "one", Value: "two", Negated: false},
					{Kind: search.KindField, Field: "three", Value: "four", Negated: false},
				},
			},
		},
		{
			name:  "fields, words, and phrases",
			query: `one two:three "four five"`,
			expected: search.ParsedQuery{
				Segments: []search.QuerySegment{
					{Kind: search.KindWord, Value: "one", Negated: false},
					{Kind: search.KindField, Field: "two", Value: "three", Negated: false},
					{Kind: search.KindPhrase, Value: "four five", Negated: false},
				},
			},
		},
		{
			name:  "field in phrase",
			query: `"one:two"`,
			expected: search.ParsedQuery{
				Segments: []search.QuerySegment{
					{Kind: search.KindPhrase, Value: "one:two", Negated: false},
				},
			},
		},
		// Negation
		{
			name:  "negated word",
			query: "-not_this",
			expected: search.ParsedQuery{
				Segments: []search.QuerySegment{
					{Kind: search.KindWord, Value: "not_this", Negated: true},
				},
			},
		},
		{
			name:  "negated phrase",
			query: `-"not this"`,
			expected: search.ParsedQuery{
				Segments: []search.QuerySegment{
					{Kind: search.KindPhrase, Value: "not this", Negated: true},
				},
			},
		},
		{
			name:  "negated field",
			query: "-not:this",
			expected: search.ParsedQuery{
				Segments: []search.QuerySegment{
					{Kind: search.KindField, Field: "not", Value: "this", Negated: true},
				},
			},
		},
		{
			name:  "inside a word",
			query: "one-two",
			expected: search.ParsedQuery{
				Segments: []search.QuerySegment{
					{Kind: search.KindWord, Value: "one-two", Negated: false},
				},
			},
		},
		{
			name:  "inside a phrase",
			query: `"one-two"`,
			expected: search.ParsedQuery{
				Segments: []search.QuerySegment{
					{Kind: search.KindPhrase, Value: "one-two", Negated: false},
				},
			},
		},
		{
			name:  "inside a field",
			query: "one-two:three-four",
			expected: search.ParsedQuery{
				Segments: []search.QuerySegment{
					{Kind: search.KindField, Field: "one-two", Value: "three-four", Negated: false},
				},
			},
		},
		{
			name:  "does not negate other segments",
			query: "one -two three",
			expected: search.ParsedQuery{
				Segments: []search.QuerySegment{
					{Kind: search.KindWord, Value: "one", Negated: false},
					{Kind: search.KindWord, Value: "two", Negated: true},
					{Kind: search.KindWord, Value: "three", Negated: false},
				},
			},
		},
		{
			name:  "trailing dash",
			query: "one- two",
			expected: search.ParsedQuery{
				Segments: []search.QuerySegment{
					{Kind: search.KindWord, Value: "one-", Negated: false},
					{Kind: search.KindWord, Value: "two", Negated: false},
				},
			},
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			got, _ := search.ParseSearch(tc.query)

			if diff := cmp.Diff(tc.expected, got); diff != "" {
				t.Errorf("ParseSearch(%v) mismatch (-want +got):\n%s", tc.query, diff)
			}
		})
	}
}

func TestParseSearchErrors(t *testing.T) {
	type testcase struct {
		name     string
		query    string
		expected error
	}

	testcases := []testcase{
		{
			name:     "on unclosed quote",
			query:    `one "two three`,
			expected: search.ErrUnclosedQuote,
		},
		{
			name:     "on quote in in text",
			query:    `one"two"`,
			expected: search.ErrMalformedQuotes,
		},
		{
			name:     "on text immediately after quote",
			query:    `"one"two`,
			expected: search.ErrMalformedQuotes,
		},
		{
			name:     "on missing field name",
			query:    "one :two",
			expected: search.ErrMissingFieldName,
		},
		{
			name:     "on malformed field value",
			query:    "one:two:three",
			expected: search.ErrMalformedField,
		},
		{
			name:     "on quoted fields",
			query:    `one:"two"`,
			expected: search.ErrQuotedField,
		},
		{
			name:     "on double negation",
			query:    "--one",
			expected: search.ErrDoubleNegation,
		},
		{
			name:     "on stray negation",
			query:    "one - two",
			expected: search.ErrUnfinishedNegation,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := search.ParseSearch(tc.query)

			if !errors.Is(err, tc.expected) {
				t.Errorf("ParseSearch(%q) error = %v, want %v", tc.query, err, tc.expected)
			}
		})
	}
}
