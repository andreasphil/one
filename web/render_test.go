package web_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/andreasphil/one/lib/note"
	"github.com/andreasphil/one/util"
	"github.com/andreasphil/one/web"
	"github.com/google/go-cmp/cmp"
)

func TestMapToNoteMetaFields(t *testing.T) {
	date := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)

	type testcase struct {
		name     string
		note     note.Note
		expected web.NoteMeta
	}

	testcases := []testcase{
		{
			name:     "maps title and slug",
			note:     note.Note{Title: "Hello World"},
			expected: web.NoteMeta{Title: "Hello World", Slug: "hello-world"},
		},
		{
			name:     "maps daily note",
			note:     note.Note{Title: "01.02.2026", Kind: note.KindDaily, Date: date},
			expected: web.NoteMeta{Title: "01.02.2026", Slug: "2026-02-01", Date: "2026-02-01", IsDailyNote: true},
		},
		{
			name:     "maps child note",
			note:     note.Note{Title: "Groceries run", Kind: note.KindChild, Date: date},
			expected: web.NoteMeta{Title: "Groceries run", Slug: "2026-02-01-groceries-run", Date: "2026-02-01", IsChildNote: true},
		},
		{
			name:     "maps empty note",
			note:     note.Note{},
			expected: web.NoteMeta{},
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			got := web.MapToNoteMeta([]note.Note{tc.note})

			if diff := cmp.Diff([]web.NoteMeta{tc.expected}, got); diff != "" {
				t.Errorf("MapToNoteMeta() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMapToNoteMetaOmitsZeroDate(t *testing.T) {
	got, err := json.Marshal(web.MapToNoteMeta([]note.Note{{Title: "Hello World"}}))
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	if strings.Contains(string(got), "Date") {
		t.Errorf("json.Marshal(MapToNoteMeta()) = %s, want no date", got)
	}
}

func TestMapToNoteMeta(t *testing.T) {
	date := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)

	notes := note.Flat([]note.Note{
		{Title: "Root 1"},
		{
			Title: "01.02.2026",
			Kind:  note.KindDaily,
			Date:  date,
			Children: []note.Note{
				{Title: "Child 1", Kind: note.KindChild, Date: date},
				{Title: "Child 2", Kind: note.KindChild, Date: date},
			},
		},
		{Title: "Root 3"},
	})

	t.Run("maps every note, keeping the order of the input", func(t *testing.T) {
		got := web.MapToNoteMeta(notes)

		want := []web.NoteMeta{
			{Title: "Root 1", Slug: "root-1"},
			{Title: "01.02.2026", Slug: "2026-02-01", Date: "2026-02-01", IsDailyNote: true},
			{Title: "Child 1", Slug: "2026-02-01-child-1", Date: "2026-02-01", IsChildNote: true},
			{Title: "Child 2", Slug: "2026-02-01-child-2", Date: "2026-02-01", IsChildNote: true},
			{Title: "Root 3", Slug: "root-3"},
		}

		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("MapToNoteMeta() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("returns an empty slice for no notes", func(t *testing.T) {
		for name, notes := range map[string][]note.Note{"nil": nil, "empty": {}} {
			t.Run(name, func(t *testing.T) {
				got := web.MapToNoteMeta(notes)

				if got == nil {
					t.Fatalf("MapToNoteMeta(%s) = nil, want a non-nil slice", name)
				}

				if len(got) != 0 {
					t.Errorf("MapToNoteMeta(%s) = %+v, want an empty slice", name, got)
				}
			})
		}
	})

	t.Run("serializes an empty slice to an empty JSON array", func(t *testing.T) {
		got, err := json.Marshal(web.MapToNoteMeta(nil))
		if err != nil {
			t.Fatalf("json.Marshal() error = %v", err)
		}

		if string(got) != "[]" {
			t.Errorf("json.Marshal(MapToNoteMeta(nil)) = %q, want %q", got, "[]")
		}
	})
}

func TestMapToTags(t *testing.T) {
	notes := []note.Note{
		{Title: "Root 1", Tags: util.NewSetFrom([]note.Tag{note.NewTag("work"), note.NewTag("Idea")})},
		{
			Title: "Root 2",
			Tags:  util.NewSetFrom([]note.Tag{note.NewTag("work")}),
			Children: []note.Note{
				{Title: "Child 1", Kind: note.KindChild, Tags: util.NewSetFrom([]note.Tag{note.NewTag("recipe")})},
			},
		},
	}

	t.Run("collects unique tags of notes and children without the leading #", func(t *testing.T) {
		got := web.MapToTags(notes)
		want := []string{"Idea", "recipe", "work"}

		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("MapToTags() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("returns an empty slice for no notes", func(t *testing.T) {
		for name, notes := range map[string][]note.Note{"nil": nil, "empty": {}} {
			t.Run(name, func(t *testing.T) {
				got := web.MapToTags(notes)

				if got == nil {
					t.Fatalf("MapToTags(%s) = nil, want a non-nil slice", name)
				}

				if len(got) != 0 {
					t.Errorf("MapToTags(%s) = %+v, want an empty slice", name, got)
				}
			})
		}
	})

	t.Run("serializes an empty slice to an empty JSON array", func(t *testing.T) {
		got, err := json.Marshal(web.MapToTags(nil))
		if err != nil {
			t.Fatalf("json.Marshal() error = %v", err)
		}

		if string(got) != "[]" {
			t.Errorf("json.Marshal(MapToTags(nil)) = %q, want %q", got, "[]")
		}
	})
}
