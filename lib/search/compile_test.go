package search_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/andreasphil/one/lib/search"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

var errTooLong = fmt.Errorf("%w: too long", search.ErrInvalidFieldValue)

var stringVocabulary = search.Vocabulary[string]{
	Word: func(value string) search.Filter[string] {
		return func(s string) (bool, []search.Match) {
			return strings.Contains(s, value), nil
		}
	},
	Phrase: func(value string) search.Filter[string] {
		return func(s string) (bool, []search.Match) {
			return s == value, nil
		}
	},
	Fields: map[string]func(string) (search.Filter[string], error){
		"len": func(value string) (search.Filter[string], error) {
			if len(value) > 1 {
				return nil, errTooLong
			}

			return func(s string) (bool, []search.Match) {
				return fmt.Sprint(len(s)) == value, nil
			}, nil
		},
	},
}

var stringItems = []string{"apple", "banana", "cherry", "date", "red apple", "10:30"}

func compileAndSearch(t *testing.T, query string) ([]string, error) {
	t.Helper()

	parsed, err := search.ParseQuery(query)
	if err != nil {
		t.Fatalf("ParseQuery(%q) error = %v", query, err)
	}

	chain, err := search.Compile(parsed, stringVocabulary)
	if err != nil {
		return nil, err
	}

	results := search.Search(stringItems, chain)
	items := make([]string, len(results))
	for i, r := range results {
		items[i] = r.Item
	}

	return items, nil
}

func TestCompile(t *testing.T) {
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
			name:     "finds items containing a word",
			query:    "apple",
			expected: []string{"apple", "red apple"},
		},
		{
			name:     "finds items containing every word",
			query:    "apple red",
			expected: []string{"red apple"},
		},
		{
			name:     "finds items matching a phrase",
			query:    `"apple"`,
			expected: []string{"apple"},
		},
		{
			name:     "finds items matching a field",
			query:    "len:4",
			expected: []string{"date"},
		},
		{
			name:     "excludes items matching a negated word",
			query:    "a -apple",
			expected: []string{"banana", "date"},
		},
		{
			name:     "excludes items matching a negated phrase",
			query:    `apple -"apple"`,
			expected: []string{"red apple"},
		},
		{
			name:     "excludes items matching a negated field",
			query:    "a -len:5",
			expected: []string{"banana", "date", "red apple"},
		},
		{
			name:     "searches for unknown fields as words",
			query:    "10:30",
			expected: []string{"10:30"},
		},
		{
			name:     "excludes unknown fields as words",
			query:    "0 -10:30",
			expected: []string{},
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := compileAndSearch(t, tc.query)
			if err != nil {
				t.Fatalf("Compile() error = %v", err)
			}

			if diff := cmp.Diff(tc.expected, got, cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("Compile(%q) mismatch (-want +got):\n%s", tc.query, diff)
			}
		})
	}
}

func TestCompileReturnsFieldErrors(t *testing.T) {
	for _, query := range []string{"len:10", "apple -len:10"} {
		t.Run(query, func(t *testing.T) {
			_, err := compileAndSearch(t, query)

			if !errors.Is(err, search.ErrInvalidFieldValue) {
				t.Errorf("Compile(%q) error = %v, want %v", query, err, search.ErrInvalidFieldValue)
			}
		})
	}
}
