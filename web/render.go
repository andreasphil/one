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
var templates embed.FS

const recentNotesLimit = 20

func dict(values ...any) (map[string]any, error) {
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
}

// Should mirror NoteMeta in static/scripts/lib/types.ts.
type noteMeta struct {
	Title       string
	Slug        string
	Date        string `json:",omitempty"`
	IsDailyNote bool
	IsChildNote bool
}

func mapToNoteMeta(notes []note.Note) []noteMeta {
	m := make([]noteMeta, 0, len(notes))

	for _, n := range notes {
		meta := noteMeta{
			Title:       n.Title,
			Slug:        n.Slug(),
			IsDailyNote: n.IsDailyNote(),
			IsChildNote: n.IsChildNote(),
		}

		if !n.Date.IsZero() {
			meta.Date = n.Date.Format("2006-01-02")
		}

		m = append(m, meta)
	}

	return m
}

func mapToTags(notes []note.Note) []string {
	tags := note.Tags(notes)
	m := make([]string, 0, len(tags))

	for _, tag := range tags {
		m = append(m, tag.Name())
	}

	return m
}

type data[T any] struct {
	CurrentURL  string
	NotesMeta   []noteMeta
	RecentNotes []note.Note
	Tags        []string
	Saved       []savedLink
	IsSaved     bool

	Title    string
	Saveable config.Saved
	Data     T
	Aside    template.HTML
}

type renderer[T any] func(http.ResponseWriter, *http.Request, data[T]) error

func compileTemplate[T any](provider NotesProvider, configProvider ConfigProvider, name string) renderer[T] {
	icons, err := loadIcons(templates, "templates/icons/*.svg")
	if err != nil {
		panic(err)
	}

	helpers := template.FuncMap{
		"hasPrefix":  strings.HasPrefix,
		"icon":       icons.icon,
		"iconSprite": func() template.HTML { return icons.sprite },
		"dict":       dict,
	}

	t := template.Must(template.New("").Funcs(helpers).ParseFS(templates,
		"templates/shared/*.html",
		"templates/components/*.html",
		fmt.Sprintf("templates/%v", name)),
	)

	return func(w http.ResponseWriter, r *http.Request, data data[T]) error {
		notes := provider.Notes()
		flat := note.Flat(notes)
		cfg := configProvider.Config()

		data.CurrentURL = r.URL.Path
		data.NotesMeta = mapToNoteMeta(flat)
		data.RecentNotes = flat[:min(recentNotesLimit, len(flat))]
		data.Tags = mapToTags(notes)
		data.Saved = mapToSavedLinks(cfg.Saved, notes)
		data.IsSaved = cfg.IsSaved(data.Saveable)

		var aside bytes.Buffer
		if err := t.ExecuteTemplate(&aside, "aside", data); err != nil {
			return fmt.Errorf("failed to render aside template: %w", err)
		}

		data.Aside = template.HTML(strings.TrimSpace(aside.String()))

		var buf bytes.Buffer
		if err := t.ExecuteTemplate(&buf, name, data); err != nil {
			return fmt.Errorf("failed to render page template: %w", err)
		}

		_, err := buf.WriteTo(w)

		return err
	}
}
