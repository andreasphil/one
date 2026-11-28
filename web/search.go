package web

import (
	"fmt"
	"net/http"

	"github.com/andreasphil/one/lib/note"
	"github.com/andreasphil/one/lib/search"
)

func getSearch(provider NotesProvider, renderer markdownRenderer) handler {
	type getSearchData struct {
		Results []searchResult
		Query   string
		Error   string
	}

	render := newRenderFunc[getSearchData](provider, "get_search.html")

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

		results, err := mapToSearchResults(search.Search(note.Flat(provider.Notes()), chain), renderer)
		if err != nil {
			return httpStatusErrorf(http.StatusUnprocessableEntity, "failed to render note to html: %v", err)
		}

		return render(w, r, data[getSearchData]{
			Title: title,
			Data:  getSearchData{Results: results, Query: query},
		})
	}
}
