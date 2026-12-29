package web

import (
	"fmt"
	"html/template"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/andreasphil/one/lib/config"
	"github.com/andreasphil/one/lib/note"
	"github.com/andreasphil/one/lib/search"
)

type searchResult struct {
	Title string
	Slug  string
	Date  time.Time
	HTML  template.HTML
}

func mapToSearchResults(found []search.Result[note.Note], renderer markdownRenderer) ([]searchResult, error) {
	m := make([]searchResult, 0, len(found))

	for _, r := range found {
		n := r.Item

		html, err := renderer.render(n.Content())
		if err != nil {
			return nil, err
		}

		result := searchResult{Title: n.Title, Slug: n.Slug(), HTML: html}
		if n.IsChildNote() {
			result.Date = n.Date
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

func getSearch(provider NotesProvider, configProvider ConfigProvider, renderer markdownRenderer) handler {
	type getSearchData struct {
		Results []searchResult
		Matches map[string][]search.Match
		Query   string
		Error   string
	}

	render := compileTemplate[getSearchData](provider, configProvider, "get_search.html")

	return func(w http.ResponseWriter, r *http.Request) error {
		query := r.URL.Query().Get("query")

		title := "Search"
		if query != "" {
			title += fmt.Sprintf(` for "%v"`, query)
		}

		chain, err := note.Query(query)
		if err != nil {
			return render(w, r, data[getSearchData]{
				Title: title,
				Data:  getSearchData{Query: query, Error: err.Error()},
			})
		}

		found := search.Search(note.Flat(provider.Notes()), chain)

		results, err := mapToSearchResults(found, renderer)
		if err != nil {
			return httpStatusErrorf(http.StatusUnprocessableEntity, "failed to render note to html: %v", err)
		}

		return render(w, r, data[getSearchData]{
			Title:    title,
			Saveable: config.Saved{Kind: config.KindSearch, Value: strings.TrimSpace(query)},
			Data:     getSearchData{Results: results, Matches: mapToSearchMatches(found), Query: query},
		})
	}
}
