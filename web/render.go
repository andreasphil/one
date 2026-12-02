package web

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"net/http"
	"strings"

	"github.com/andreasphil/one/lib/config"
	"github.com/andreasphil/one/lib/note"
)

//go:embed templates
var templatesFS embed.FS

const recentNotesLimit = 20

type data[T any] struct {
	CurrentURL  string
	NotesMeta   []noteMeta
	RecentNotes []noteMeta
	Tags        []string
	Saved       []savedLink
	IsSaved     bool

	Title    string
	Saveable config.Saved
	Data     T
}

type renderFunc[T any] func(http.ResponseWriter, *http.Request, data[T]) error

func newRenderFunc[T any](provider NotesProvider, store ConfigStore, name string) renderFunc[T] {
	icons, err := loadIcons(templatesFS, "templates/icons/*.svg")
	if err != nil {
		panic(err)
	}

	var hasAside bool

	helpers := template.FuncMap{
		"hasAside":   func() bool { return hasAside },
		"hasPrefix":  strings.HasPrefix,
		"icon":       icons.icon,
		"iconSprite": func() template.HTML { return icons.sprite },

		"dict": func(values ...any) (map[string]any, error) {
			if len(values)%2 != 0 {
				return nil, fmt.Errorf("dict: odd number of arguments")
			}

			d := make(map[string]any, len(values)/2)

			for i := 0; i < len(values); i += 2 {
				key, ok := values[i].(string)
				if !ok {
					return nil, fmt.Errorf("dict: keys must be strings")
				}

				d[key] = values[i+1]
			}

			return d, nil
		},
	}

	t := template.Must(template.New("").Funcs(helpers).ParseFS(templatesFS, "templates/shared/*.html"))
	template.Must(t.ParseFS(templatesFS, "templates/components/*.html"))
	template.Must(t.ParseFS(templatesFS, fmt.Sprintf("templates/%v", name)))
	hasAside = hasContent(t, "aside")

	return func(w http.ResponseWriter, r *http.Request, data data[T]) error {
		notes := provider.Notes()
		cfg := store.Config()

		data.CurrentURL = r.URL.Path
		data.NotesMeta = mapToNoteMeta(note.Flat(notes))
		data.RecentNotes = data.NotesMeta[:min(recentNotesLimit, len(data.NotesMeta))]
		data.Tags = mapToTags(notes)
		data.Saved = mapToSavedLinks(cfg.Saved, notes)
		data.IsSaved = cfg.IsSaved(data.Saveable)

		var buf bytes.Buffer
		if err := t.ExecuteTemplate(&buf, name, data); err != nil {
			return fmt.Errorf("failed to render page template: %w", err)
		}
		_, err := buf.WriteTo(w)

		return err
	}
}

func hasContent(t *template.Template, name string) bool {
	tmpl := t.Lookup(name)
	return tmpl != nil && tmpl.Tree != nil && len(tmpl.Tree.Root.Nodes) > 0
}
