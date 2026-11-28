package web

import (
	"encoding/json"
	"html/template"
	"slices"
	"strings"
	"time"

	"github.com/andreasphil/one/lib/config"
	"github.com/andreasphil/one/lib/note"
	"github.com/andreasphil/one/lib/search"
)

// Note meta ----------------------------------------------

type noteDate struct{ time.Time }

func (d noteDate) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.Format("2006-01-02"))
}

func (d noteDate) Equal(other noteDate) bool {
	return d.Time.Equal(other.Time)
}

// Should mirror NoteMeta in static/scripts/lib/types.ts.
type noteMeta struct {
	Title       string
	Slug        string
	Date        noteDate `json:",omitzero"`
	IsDailyNote bool
	IsChildNote bool
}

func newNoteMeta(n note.Note) noteMeta {
	return noteMeta{
		Title:       n.Title,
		Slug:        n.Slug(),
		Date:        noteDate{n.Date},
		IsDailyNote: n.IsDailyNote(),
		IsChildNote: n.IsChildNote(),
	}
}

func mapToNoteMeta(n []note.Note) []noteMeta {
	m := make([]noteMeta, 0, len(n))

	for _, i := range n {
		m = append(m, newNoteMeta(i))
	}

	return m
}

// Note cards ---------------------------------------------

type noteCard struct {
	Title   string
	Slug    string
	Icon    string
	Excerpt string
}

func newNoteCard(n note.Note, renderer markdownRenderer) noteCard {
	return noteCard{
		Title:   n.Title,
		Slug:    n.Slug(),
		Icon:    n.Icon,
		Excerpt: renderer.excerpt(n.Content()),
	}
}

func mapToNoteCards(n []note.Note, renderer markdownRenderer) []noteCard {
	m := make([]noteCard, 0, len(n))

	for _, i := range n {
		m = append(m, newNoteCard(i, renderer))
	}

	return m
}

// Tags ---------------------------------------------------

func mapToTags(n []note.Note) []string {
	tags := note.Tags(n)
	m := make([]string, 0, len(tags))

	for _, tag := range tags {
		m = append(m, tag.Name())
	}

	return m
}

// Saved ------------------------------------------------

// Should mirror SavedLink in static/scripts/lib/types.ts.
type savedLink struct {
	Kind    config.Kind
	Title   string
	URL     string
	Current bool
}

func mapToSavedLinks(saved []config.Saved, notes []note.Note, current config.Saved) []savedLink {
	m := make([]savedLink, 0, len(saved))

	for _, s := range saved {
		title := s.Value

		if s.Kind == config.KindNote {
			n, found := note.FindBySlug(notes, s.Value)
			if !found {
				continue
			}
			title = n.Title
		}

		m = append(m, savedLink{Kind: s.Kind, Title: title, URL: savedURL(s), Current: s == current})
	}

	slices.SortStableFunc(m, func(a, b savedLink) int {
		return strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
	})

	return m
}

// Search results -----------------------------------------

type searchResult struct {
	Title string
	Slug  string
	Date  time.Time
	HTML  template.HTML
}

func newSearchResult(r search.Result[note.Note], renderer markdownRenderer) (searchResult, error) {
	n := r.Item

	html, err := renderer.render(n.Content())
	if err != nil {
		return searchResult{}, err
	}

	var date time.Time
	if n.IsChildNote() {
		date = n.Date
	}

	return searchResult{Title: n.Title, Slug: n.Slug(), Date: date, HTML: html}, nil
}

func mapToSearchResults(r []search.Result[note.Note], renderer markdownRenderer) ([]searchResult, error) {
	m := make([]searchResult, 0, len(r))

	for _, i := range r {
		result, err := newSearchResult(i, renderer)
		if err != nil {
			return nil, err
		}

		m = append(m, result)
	}

	return m, nil
}

func mapToSearchMatches(r []search.Result[note.Note]) map[string][]search.Match {
	m := make(map[string][]search.Match, len(r))

	for _, i := range r {
		m[i.Item.Slug()] = uniqueMatches(i.Matches)
	}

	return m
}

func uniqueMatches(matches []search.Match) []search.Match {
	unique := make([]search.Match, 0, len(matches))

	for _, match := range matches {
		if !slices.Contains(unique, match) {
			unique = append(unique, match)
		}
	}

	return unique
}
