package web

import (
	"html/template"
	"net/http"

	"github.com/andreasphil/one/lib/config"
	"github.com/andreasphil/one/lib/note"
)

type noteCard struct {
	Title   string
	Slug    string
	Icon    string
	Excerpt string
}

func mapToNoteCards(notes []note.Note, renderer markdownRenderer) []noteCard {
	m := make([]noteCard, 0, len(notes))

	for _, n := range notes {
		m = append(m, noteCard{
			Title:   n.Title,
			Slug:    n.Slug(),
			Icon:    n.Icon,
			Excerpt: renderer.excerpt(n.Content()),
		})
	}

	return m
}

func getNotes(provider NotesProvider, configProvider ConfigProvider, renderer markdownRenderer) handler {
	type getNotesData struct {
		Notes []noteCard
	}

	render := compileTemplate[getNotesData](provider, configProvider, "get_notes.html")

	return func(w http.ResponseWriter, r *http.Request) error {
		notes := mapToNoteCards(note.Flat(provider.Notes()), renderer)

		return render(w, r, data[getNotesData]{
			Title: "Notes",
			Data:  getNotesData{Notes: notes},
		})
	}
}

func getNote(provider NotesProvider, configProvider ConfigProvider, renderer markdownRenderer) handler {
	type getNoteData struct {
		Note        note.Note
		HTML        template.HTML
		Connections []note.Note
	}

	render := compileTemplate[getNoteData](provider, configProvider, "get_note.html")

	return func(w http.ResponseWriter, r *http.Request) error {
		slug := r.PathValue("slug")

		n, found := note.FindBySlug(provider.Notes(), slug)
		if !found {
			return httpStatusErrorf(http.StatusNotFound, "note %v not found", slug)
		}

		html, err := renderer.render(n.Content())
		if err != nil {
			return httpStatusErrorf(http.StatusUnprocessableEntity, "failed to render note to html: %v", err)
		}

		return render(w, r, data[getNoteData]{
			Title:    n.Title,
			Saveable: config.Saved{Kind: config.KindNote, Value: n.Slug()},
			Data: getNoteData{
				Note:        n,
				HTML:        html,
				Connections: note.Connections(provider.Notes(), n),
			},
		})
	}
}
