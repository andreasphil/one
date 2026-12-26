package web

import (
	"net/http"

	"github.com/andreasphil/one/lib/config"
	"github.com/andreasphil/one/lib/note"
	"github.com/andreasphil/one/lib/search"
)

type getTagData struct {
	Results []searchResult
	Tag     string
}

func getTags(provider NotesProvider, configProvider ConfigProvider) handler {
	render := compileTemplate[getTagData](provider, configProvider, "get_tags.html")

	return func(w http.ResponseWriter, r *http.Request) error {
		return render(w, r, data[getTagData]{Title: "Tags"})
	}
}

func getTag(provider NotesProvider, configProvider ConfigProvider, renderer markdownRenderer) handler {
	render := compileTemplate[getTagData](provider, configProvider, "get_tags.html")

	return func(w http.ResponseWriter, r *http.Request) error {
		tag := note.NewTag(r.PathValue("tag"))

		notes := search.Search(note.Flat(provider.Notes()), search.FilterChain[note.Note]{note.FilterHasTag(tag)})

		results, err := mapToSearchResults(notes, renderer)
		if err != nil {
			return httpStatusErrorf(http.StatusUnprocessableEntity, "failed to render note to html: %v", err)
		}

		if len(results) == 0 {
			w.WriteHeader(http.StatusNotFound)
		}

		title := tag.String()

		return render(w, r, data[getTagData]{
			Title:    title,
			Saveable: config.Saved{Kind: config.KindTag, Value: tag.Name()},
			Data:     getTagData{Results: results, Tag: tag.Name()},
		})
	}
}
