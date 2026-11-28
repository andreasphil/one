package note_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/andreasphil/one/lib/note"
	"github.com/andreasphil/one/util"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestParseSplitsNotesOnHeadings(t *testing.T) {
	type testcase struct {
		name     string
		input    string
		expected []note.Note
	}

	testcases := []testcase{
		{
			name:  "simple note",
			input: "# Note 1\n\nLine 1\n\nLine 2\n",
			expected: []note.Note{
				{
					Title: "Note 1",
					Raw:   "# Note 1\n\nLine 1\n\nLine 2\n",
				},
			},
		},
		{
			name:  "two notes",
			input: "# Note 1\n\nLine 1\n\nLine 2\n\n# Note 2\n\nLine 3\n\nLine 4\n",
			expected: []note.Note{
				{
					Title: "Note 1",
					Raw:   "# Note 1\n\nLine 1\n\nLine 2\n\n",
				},
				{
					Title: "Note 2",
					Raw:   "# Note 2\n\nLine 3\n\nLine 4\n",
				},
			},
		},
		{
			name:  "simple note with sub headings",
			input: "# Note 1\n\nLine 1\n\nLine 2\n\n## Child Note 1\n\nLine 3\n\nLine 4\n\n# Note 2\n\nLine 5\n\nLine 6\n",
			expected: []note.Note{
				{
					Title: "Note 1",
					Raw:   "# Note 1\n\nLine 1\n\nLine 2\n\n## Child Note 1\n\nLine 3\n\nLine 4\n\n",
				},
				{
					Title: "Note 2",
					Raw:   "# Note 2\n\nLine 5\n\nLine 6\n",
				},
			},
		},
		{
			name:  "daily note",
			input: "# 01.01.2026\n\nLine 1\n\nLine 2\n",
			expected: []note.Note{
				{
					Title: "01.01.2026",
					Kind:  note.KindDaily,
					Raw:   "# 01.01.2026\n\nLine 1\n\nLine 2\n",
					Date:  time.Date(2026, time.January, 01, 0, 0, 0, 0, time.UTC),
				},
			},
		},
		{
			name:  "note with one child note",
			input: "# 01.01.2026\n\nLine 1\n\nLine 2\n\n## Child Note 1\n\nLine 3\n\nLine 4\n\n# 02.01.2026\n\nLine 5\n\nLine 6\n",
			expected: []note.Note{
				{
					Title: "01.01.2026",
					Kind:  note.KindDaily,
					Raw:   "# 01.01.2026\n\nLine 1\n\nLine 2\n\n",
					Date:  time.Date(2026, time.January, 01, 0, 0, 0, 0, time.UTC),
					Children: []note.Note{
						{
							Title: "Child Note 1",
							Kind:  note.KindChild,
							Raw:   "## Child Note 1\n\nLine 3\n\nLine 4\n\n",
							Date:  time.Date(2026, time.January, 01, 0, 0, 0, 0, time.UTC),
						},
					},
				},
				{
					Title: "02.01.2026",
					Kind:  note.KindDaily,
					Raw:   "# 02.01.2026\n\nLine 5\n\nLine 6\n",
					Date:  time.Date(2026, time.January, 02, 0, 0, 0, 0, time.UTC),
				},
			},
		},
		{
			name:  "note with multiple child notes",
			input: "# 01.01.2026\n\nLine 1\n\nLine 2\n\n## Child Note 1\n\nLine 3\n\nLine 4\n\n## Child Note 2\n\nLine 5\n\nLine 6\n\n# 02.01.2026\n\nLine 7\n\nLine 8\n",
			expected: []note.Note{
				{
					Title: "01.01.2026",
					Kind:  note.KindDaily,
					Raw:   "# 01.01.2026\n\nLine 1\n\nLine 2\n\n",
					Date:  time.Date(2026, time.January, 01, 0, 0, 0, 0, time.UTC),
					Children: []note.Note{
						{
							Title: "Child Note 1",
							Kind:  note.KindChild,
							Raw:   "## Child Note 1\n\nLine 3\n\nLine 4\n\n",
							Date:  time.Date(2026, time.January, 01, 0, 0, 0, 0, time.UTC),
						},
						{
							Title: "Child Note 2",
							Kind:  note.KindChild,
							Raw:   "## Child Note 2\n\nLine 5\n\nLine 6\n\n",
							Date:  time.Date(2026, time.January, 01, 0, 0, 0, 0, time.UTC),
						},
					},
				},
				{
					Title: "02.01.2026",
					Kind:  note.KindDaily,
					Raw:   "# 02.01.2026\n\nLine 7\n\nLine 8\n",
					Date:  time.Date(2026, time.January, 02, 0, 0, 0, 0, time.UTC),
				},
			},
		},
		{
			name:  "note with fenced code block",
			input: "# 01.01.2026\n\nLine 1\n\n```\n\n# Block comment\n\n```\n",
			expected: []note.Note{
				{
					Title:      "01.01.2026",
					Kind:       note.KindDaily,
					Raw:        "# 01.01.2026\n\nLine 1\n\n```\n\n# Block comment\n\n```\n",
					HasSnippet: true,
					Date:       time.Date(2026, time.January, 01, 0, 0, 0, 0, time.UTC),
				},
			},
		},
		{
			name:  "level 1 heading in fenced code block",
			input: "# Note 1\n\n```\n# Not a new note\n```\n",
			expected: []note.Note{
				{
					Title:      "Note 1",
					Raw:        "# Note 1\n\n```\n# Not a new note\n```\n",
					HasSnippet: true,
				},
			},
		},
		{
			name:  "level 2 heading in fenced code block",
			input: "# 01.01.2026\n\n```\n## Not a child note\n```\n",
			expected: []note.Note{
				{
					Title:      "01.01.2026",
					Kind:       note.KindDaily,
					Raw:        "# 01.01.2026\n\n```\n## Not a child note\n```\n",
					HasSnippet: true,
					Date:       time.Date(2026, time.January, 01, 0, 0, 0, 0, time.UTC),
				},
			},
		},
		{
			name:  "fenced code block with info string",
			input: "# Note 1\n\n```js\n# Not a new note\n```\n",
			expected: []note.Note{
				{
					Title:      "Note 1",
					Raw:        "# Note 1\n\n```js\n# Not a new note\n```\n",
					HasSnippet: true,
				},
			},
		},
		{
			name:  "nested fenced code block",
			input: "# Note 1\n\n````\n```\n# Not a new note\n```\n````\n",
			expected: []note.Note{
				{
					Title:      "Note 1",
					Raw:        "# Note 1\n\n````\n```\n# Not a new note\n```\n````\n",
					HasSnippet: true,
				},
			},
		},
		{
			name:  "fenced code block with more than 3 backticks",
			input: "# Note 1\n\n````\n# Not a new note\n````\n\n# Note 2\n",
			expected: []note.Note{
				{
					Title:      "Note 1",
					Raw:        "# Note 1\n\n````\n# Not a new note\n````\n\n",
					HasSnippet: true,
				},
				{
					Title: "Note 2",
					Raw:   "# Note 2\n",
				},
			},
		},
		{
			name:  "fence closed by a longer fence",
			input: "# Note 1\n\n```\n# Not a new note\n`````\n\n# Note 2\n",
			expected: []note.Note{
				{
					Title:      "Note 1",
					Raw:        "# Note 1\n\n```\n# Not a new note\n`````\n\n",
					HasSnippet: true,
				},
				{
					Title: "Note 2",
					Raw:   "# Note 2\n",
				},
			},
		},
		{
			name:  "fence with info string does not close a block",
			input: "# Note 1\n\n```\n```js\n# Not a new note\n```\n",
			expected: []note.Note{
				{
					Title:      "Note 1",
					Raw:        "# Note 1\n\n```\n```js\n# Not a new note\n```\n",
					HasSnippet: true,
				},
			},
		},
		{
			name:  "backticks in info string do not open a block",
			input: "# Note 1\n\n```a`b\n\n# Note 2\n",
			expected: []note.Note{
				{
					Title: "Note 1",
					Raw:   "# Note 1\n\n```a`b\n\n",
				},
				{
					Title: "Note 2",
					Raw:   "# Note 2\n",
				},
			},
		},
		{
			name:  "no trailing newline",
			input: "# Note 1",
			expected: []note.Note{
				{
					Title: "Note 1",
					Raw:   "# Note 1\n",
				},
			},
		},
	}

	ignoreTags := cmpopts.IgnoreFields(note.Note{}, "Tags", "Links", "Icon")

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := note.Parse(strings.NewReader(tc.input))
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}

			if len(result) != len(tc.expected) {
				t.Fatalf("Parse(%q) = %d notes, want %d", tc.input, len(result), len(tc.expected))
			}

			if diff := cmp.Diff(tc.expected, result, ignoreTags); diff != "" {
				t.Errorf("Parse(%q) mismatch (-want +got):\n%s", tc.input, diff)
			}
		})
	}
}

func TestParseOnlyTreatsExactDatesAsDailyNotes(t *testing.T) {
	type testcase struct {
		name         string
		input        string
		expectedKind note.Kind
		expectDate   bool
	}

	testcases := []testcase{
		{
			name:         "title is exactly a date",
			input:        "# 01.01.2026\n\nLine 1\n",
			expectedKind: note.KindDaily,
			expectDate:   true,
		},
		{
			name:         "title starts with a date",
			input:        "# 01.01.2026 Standup\n\nLine 1\n",
			expectedKind: note.KindStandalone,
		},
		{
			name:         "title ends with a date",
			input:        "# Standup 01.01.2026\n\nLine 1\n",
			expectedKind: note.KindStandalone,
		},
		{
			name:         "title is a date with an emoji",
			input:        "# 01.01.2026 \U0001F4CB\n\nLine 1\n",
			expectedKind: note.KindDaily,
			expectDate:   true,
		},
		{
			name:         "title is not a valid date",
			input:        "# 32.01.2026\n\nLine 1\n",
			expectedKind: note.KindStandalone,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := note.Parse(strings.NewReader(tc.input))
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}

			if len(result) == 0 {
				t.Fatalf("Parse(%q) = 0 notes, want at least 1", tc.input)
			}

			if got := result[0].Kind; got != tc.expectedKind {
				t.Errorf("Parse(%q) kind = %v, want %v", tc.input, got, tc.expectedKind)
			}

			if got := !result[0].Date.IsZero(); got != tc.expectDate {
				t.Errorf("Parse(%q) has date = %v, want %v", tc.input, got, tc.expectDate)
			}
		})
	}
}

func TestParseOnlyCreatesChildrenInDailyNotes(t *testing.T) {
	t.Run("creates children in a daily note", func(t *testing.T) {
		result, err := note.Parse(strings.NewReader("# 01.01.2026\n\n## Standup\n\nLine 1\n"))
		if err != nil {
			t.Fatalf("Parse() error = %v", err)
		}

		if len(result[0].Children) != 1 {
			t.Fatalf("Children = %d, want 1", len(result[0].Children))
		}

		child := result[0].Children[0]

		if !child.IsChildNote() {
			t.Errorf("child kind = %v, want %v", child.Kind, note.KindChild)
		}

		if !child.Date.Equal(result[0].Date) {
			t.Errorf("child Date = %v, want %v", child.Date, result[0].Date)
		}
	})

	t.Run("does not create children in a note that only starts with a date", func(t *testing.T) {
		result, err := note.Parse(strings.NewReader("# 01.01.2026 Standup\n\n## Not a child\n\nLine 1\n"))
		if err != nil {
			t.Fatalf("Parse() error = %v", err)
		}

		if len(result[0].Children) != 0 {
			t.Errorf("Children = %d, want 0: %v", len(result[0].Children), result[0].Children)
		}
	})

	t.Run("gives a child whose title is a date its own slug", func(t *testing.T) {
		result, err := note.Parse(strings.NewReader("# 02.01.2026\n\n## 01.01.2026\n\nLine 1\n"))
		if err != nil {
			t.Fatalf("Parse() error = %v", err)
		}

		if len(result[0].Children) == 0 {
			t.Fatalf("Children = 0, want 1")
		}

		child := result[0].Children[0]

		if child.IsDailyNote() {
			t.Errorf("child IsDailyNote() = true, want false")
		}

		if child.Slug() == result[0].Slug() {
			t.Errorf("child Slug() = %q, want it to differ from its parent", child.Slug())
		}
	})
}

func TestParseErrors(t *testing.T) {
	type testcase struct {
		name    string
		input   string
		wantErr error
	}

	testcases := []testcase{
		{
			name:    "content before the first heading",
			input:   "test\n\n# Note 1",
			wantErr: note.ErrMissingHeading,
		},
		{
			name:    "unclosed fenced code block",
			input:   "# Note 1\n\n```\ncode block",
			wantErr: note.ErrUnclosedFence,
		},
		{
			name:    "fenced code block closed by a shorter fence",
			input:   "# Note 1\n\n````\ncode block\n```\n",
			wantErr: note.ErrUnclosedFence,
		},
		{
			name:  "closed fenced code block",
			input: "# Note 1\n\n```\ncode block\n```\n",
		},
		{
			name:  "heading only",
			input: "# Note 1\n",
		},
		{
			name:  "empty input",
			input: "",
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := note.Parse(strings.NewReader(tc.input))

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("Parse(%q) error = %v, want %v", tc.input, err, tc.wantErr)
			}
		})
	}
}

func TestParseReportsWhereAnUnclosedFenceStarts(t *testing.T) {
	input := "# Note 1\n\n```\ncode\n```\n\n# Note 2\n\n````\ncode block\n```\n"
	_, err := note.Parse(strings.NewReader(input))

	want := "invalid notes file content, fenced code block was not closed at line 9"
	if err == nil || err.Error() != want {
		t.Errorf("Parse(%q) error = %v, want %q", input, err, want)
	}
}

func TestParseReturnsNoNotesForEmptyInput(t *testing.T) {
	result, err := note.Parse(strings.NewReader(""))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if len(result) != 0 {
		t.Errorf("Parse(\"\") = %d notes, want 0", len(result))
	}
}

func TestParseExtractsTags(t *testing.T) {
	type testcase struct {
		name     string
		input    string
		expected util.Set[note.Tag]
	}

	testcases := []testcase{
		{
			name:     "no tags",
			input:    "# Note 1\n\nLine 1\n",
			expected: util.NewSet[note.Tag](),
		},
		{
			name:     "tag in title",
			input:    "# Note 1 #tag\n",
			expected: util.NewSetFrom([]note.Tag{note.NewTag("tag")}),
		},
		{
			name:     "tag in body",
			input:    "# Note 1\n\nLine 1 #tag\n",
			expected: util.NewSetFrom([]note.Tag{note.NewTag("tag")}),
		},
		{
			name:     "multiple tags",
			input:    "# Note 1 #tag_1\n\nLine 1 #tag_2\n",
			expected: util.NewSetFrom([]note.Tag{note.NewTag("tag_1"), note.NewTag("tag_2")}),
		},
		{
			name:     "multiple tags in one line",
			input:    "# Note 1\n\nLine #tag_1 1 #tag_2\n",
			expected: util.NewSetFrom([]note.Tag{note.NewTag("tag_1"), note.NewTag("tag_2")}),
		},
		{
			name:     "duplicate tags",
			input:    "# Note 1\n\nLine 1 #tag_1\n\nLine 2 #tag_1",
			expected: util.NewSetFrom([]note.Tag{note.NewTag("tag_1")}),
		},
		{
			name:     "tags in fenced code block",
			input:    "# Note 1\n\n```\n#tag_in_code\n```\n",
			expected: util.NewSet[note.Tag](),
		},
		{
			name:     "tags in the info string of a fenced code block",
			input:    "# Note 1\n\n``` #tag_in_info\ncode\n```\n",
			expected: util.NewSet[note.Tag](),
		},
		{
			name:     "at the start of a line",
			input:    "# Note 1\n\n#tag_1 Line 1",
			expected: util.NewSetFrom([]note.Tag{note.NewTag("tag_1")}),
		},
		{
			name:     "anchors in links",
			input:    "# Note 1\n\n[A link](https://example.com/#not_a_tag)",
			expected: util.NewSet[note.Tag](),
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := note.Parse(strings.NewReader(tc.input))
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}

			if len(result) == 0 {
				t.Fatalf("Parse(%q) = 0 notes, want at least 1", tc.input)
			}

			if diff := cmp.Diff(tc.expected, result[0].Tags); diff != "" {
				t.Errorf("Parse(%q) tags mismatch (-want +got):\n%s", tc.input, diff)
			}
		})
	}
}

func TestParseExtractsLinks(t *testing.T) {
	type testcase struct {
		name     string
		input    string
		expected util.Set[string]
	}

	testcases := []testcase{
		{
			name:     "no links",
			input:    "# Note 1\n\nLine 1\n",
			expected: util.NewSet[string](),
		},
		{
			name:     "link in body",
			input:    "# Note 1\n\nSee [[Note 2]]\n",
			expected: util.NewSetFrom([]string{"Note 2"}),
		},
		{
			name:     "multiple links in one line",
			input:    "# Note 1\n\n[[Note 2]] and [[Note 3]]\n",
			expected: util.NewSetFrom([]string{"Note 2", "Note 3"}),
		},
		{
			name:     "duplicate links",
			input:    "# Note 1\n\n[[Note 2]]\n\n[[Note 2]]\n",
			expected: util.NewSetFrom([]string{"Note 2"}),
		},
		{
			name:     "empty link",
			input:    "# Note 1\n\n[[]]\n",
			expected: util.NewSet[string](),
		},
		{
			name:     "link in fenced code block",
			input:    "# Note 1\n\n```\n[[Note 2]]\n```\n",
			expected: util.NewSet[string](),
		},
		{
			name:     "link in the info string of a fenced code block",
			input:    "# Note 1\n\n``` [[Note 2]]\ncode\n```\n",
			expected: util.NewSet[string](),
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := note.Parse(strings.NewReader(tc.input))
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}

			if diff := cmp.Diff(tc.expected, result[0].Links); diff != "" {
				t.Errorf("Parse(%q) links mismatch (-want +got):\n%s", tc.input, diff)
			}
		})
	}

	t.Run("links of child notes do not belong to the parent", func(t *testing.T) {
		result, err := note.Parse(strings.NewReader("# 01.02.2026\n\n[[A]]\n\n## Child\n\n[[B]]\n"))
		if err != nil {
			t.Fatalf("Parse() error = %v", err)
		}

		if diff := cmp.Diff(util.NewSetFrom([]string{"A"}), result[0].Links); diff != "" {
			t.Errorf("parent links mismatch (-want +got):\n%s", diff)
		}

		if diff := cmp.Diff(util.NewSetFrom([]string{"B"}), result[0].Children[0].Links); diff != "" {
			t.Errorf("child links mismatch (-want +got):\n%s", diff)
		}
	})
}

func TestParseExtractsDate(t *testing.T) {
	type testcase struct {
		name     string
		input    string
		expected time.Time
	}

	testcases := []testcase{
		{
			name:     "with date",
			input:    "# 23.11.2025\n",
			expected: time.Date(2025, time.November, 23, 0, 0, 0, 0, time.UTC),
		},
		{
			name:     "with invalid date",
			input:    "# 33.11.2025\n",
			expected: time.Time{},
		},
		{
			name:     "no date",
			input:    "# Note 1\n\nLine 1\n",
			expected: time.Time{},
		},
		{
			name:     "date mixed with text",
			input:    "# Test 23.11.2025 - test\n",
			expected: time.Time{},
		},
		{
			name:     "date in note body",
			input:    "# Note 1\n\nLine 23.11.2025\n",
			expected: time.Time{},
		},
		{
			name:     "child note dates",
			input:    "# Note 1\n\n ## 23.11.2025\n",
			expected: time.Time{},
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := note.Parse(strings.NewReader(tc.input))
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}

			if len(result) == 0 {
				t.Fatalf("Parse(%q) = 0 notes, want at least 1", tc.input)
			}

			if diff := cmp.Diff(tc.expected, result[0].Date); diff != "" {
				t.Errorf("Parse(%q) date mismatch (-want +got):\n%s", tc.input, diff)
			}
		})
	}
}

func TestParseExtractsIcon(t *testing.T) {
	type testcase struct {
		name     string
		input    string
		expected string
	}

	testcases := []testcase{
		{
			name:     "no emoji",
			input:    "# Note 1\n\nLine 1\n",
			expected: "",
		},
		{
			name:     "emoji in title",
			input:    "# 🎉 Note 1\n",
			expected: "🎉",
		},
		{
			name:     "emoji in body",
			input:    "# Note 1\n\nLine 1 🎯\n",
			expected: "🎯",
		},
		{
			name:     "picks first emoji when multiple are included",
			input:    "# 🎉 Note 1\n\nLine 1 🎯\n",
			expected: "🎉",
		},
		{
			name:     "child note inherits no icon from parent",
			input:    "# 01.01.2026\n\n🎉 Line 1\n\n## Child Note 1\n\nLine 2\n",
			expected: "🎉",
		},
		{
			name:     "ignores emoji in fenced code block",
			input:    "# Note 1\n\n```\n🎉\n```\n\n🚀 Line 1\n",
			expected: "🚀",
		},
		{
			name:     "ignores emoji in the info string of a fenced code block",
			input:    "# Note 1\n\n``` 🎉\ncode\n```\n\n🚀 Line 1\n",
			expected: "🚀",
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := note.Parse(strings.NewReader(tc.input))
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}

			if len(result) == 0 {
				t.Fatalf("Parse(%q) = 0 notes, want at least 1", tc.input)
			}

			if diff := cmp.Diff(tc.expected, result[0].Icon); diff != "" {
				t.Errorf("Parse(%q) icon mismatch (-want +got):\n%s", tc.input, diff)
			}
		})
	}
}

func TestParseCleansUpTitle(t *testing.T) {
	type testcase struct {
		name     string
		input    string
		expected string
	}

	testcases := []testcase{
		{
			name:     "regular title",
			input:    "# Note 1\n\nLine 1\n",
			expected: "Note 1",
		},
		{
			name:     "emoji in title",
			input:    "# 🎉 Note 1\n",
			expected: "Note 1",
		},
		{
			name:     "tag in title",
			input:    "# Note 1 #tag\n",
			expected: "Note 1",
		},
		{
			name:     "multiple tags in title",
			input:    "# Note 1 #tag_1 #tag_2\n",
			expected: "Note 1",
		},
		{
			name:     "tag at the start of title",
			input:    "# #tag Note 1\n",
			expected: "Note 1",
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := note.Parse(strings.NewReader(tc.input))
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}

			if len(result) == 0 {
				t.Fatalf("Parse(%q) = 0 notes, want at least 1", tc.input)
			}

			if diff := cmp.Diff(tc.expected, result[0].Title); diff != "" {
				t.Errorf("Parse(%q) title mismatch (-want +got):\n%s", tc.input, diff)
			}
		})
	}
}

func TestParseCleansUpChildTitle(t *testing.T) {
	type testcase struct {
		name     string
		input    string
		expected string
	}

	testcases := []testcase{
		{
			name:     "regular title",
			input:    "# 03.04.2026\n\n## Child Note 1\n",
			expected: "Child Note 1",
		},
		{
			name:     "emoji in title",
			input:    "# 03.04.2026\n\n## 🎉 Child Note 1",
			expected: "Child Note 1",
		},
		{
			name:     "tag in title",
			input:    "# 03.04.2026\n\n## Child Note 1 #tag",
			expected: "Child Note 1",
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := note.Parse(strings.NewReader(tc.input))
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}

			if len(result) == 0 || len(result[0].Children) == 0 {
				t.Fatalf("Parse(%q) did not produce a child note", tc.input)
			}

			if diff := cmp.Diff(tc.expected, result[0].Children[0].Title); diff != "" {
				t.Errorf("Parse(%q) child title mismatch (-want +got):\n%s", tc.input, diff)
			}
		})
	}
}

func FuzzParse(f *testing.F) {
	seeds := []string{
		"",
		"# Note 1",
		"# Note 1\n\nLine 1\n\nLine 2\n",
		"# Note 1\n\nLine 1\n\n# Note 2\n\nLine 2\n",
		"# 01.01.2026\n\nLine 1\n\n## Child Note 1\n\nLine 2\n",
		"# 01.01.2026 \U0001F4CB #tag\n\nLine 1 #tag_2\n",
		"# Note 1\n\n```\n# Not a new note\n```\n",
		"# Note 1\n\n````\n```\n# Not a new note\n```\n````\n",
		"# Note 1\n\n```js\n## Not a child note\n```\n",
		"# Note 1\n\n```\ncode block",
		"# Note 1\n\n`````md\n````\n```\n# Not a new note\n```\n````\n`````\n",
		"test\n\n# Note 1",
		"# 32.01.2026\n\nLine 1\n",
		"# Note 1\n\nSee [[Reading list]] and [[01.02.2026]].\n",
	}

	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		notes, err := note.Parse(strings.NewReader(input))
		if err != nil {
			return
		}

		serialized := note.String(notes)

		again, err := note.Parse(strings.NewReader(serialized))
		if err != nil {
			t.Fatalf("round-trip of %q produced %q, which does not parse: %v", input, serialized, err)
		}

		if got, want := note.Count(again), note.Count(notes); got != want {
			t.Errorf("round-trip of %q = %d notes, want %d", input, got, want)
		}
	})
}
