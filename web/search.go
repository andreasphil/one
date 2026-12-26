package web

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/andreasphil/one/lib/config"
	"github.com/andreasphil/one/lib/note"
	"github.com/andreasphil/one/lib/search"
)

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
