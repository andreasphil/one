package web

import (
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/andreasphil/one/lib/config"
	"github.com/andreasphil/one/lib/note"
)

// Should mirror SavedLink in static/scripts/lib/types.ts.
type savedLink struct {
	Kind  config.Kind
	Title string
	URL   string
}

func mapToSavedLinks(saved []config.Saved, notes []note.Note) []savedLink {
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

		m = append(m, savedLink{Kind: s.Kind, Title: title, URL: savedURL(s)})
	}

	slices.SortStableFunc(m, func(a, b savedLink) int {
		return strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
	})

	return m
}

func postSaved(configProvider ConfigProvider) handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		item := config.Saved{
			Kind:  config.Kind(r.PostFormValue("kind")),
			Value: strings.TrimSpace(r.PostFormValue("value")),
		}

		if !item.Valid() {
			return httpStatusErrorf(http.StatusBadRequest, "invalid saved item %v %q", item.Kind, item.Value)
		}

		saved, err := strconv.ParseBool(r.PostFormValue("saved"))
		if err != nil {
			return httpStatusErrorf(http.StatusBadRequest, "invalid saved state %q", r.PostFormValue("saved"))
		}

		err = configProvider.UpdateConfig(func(c config.Config) config.Config {
			if saved {
				return c.WithSaved(item)
			}
			return c.WithoutSaved(item)
		})
		if err != nil {
			return err
		}

		http.Redirect(w, r, savedURL(item), http.StatusSeeOther)
		return nil
	}
}

func savedURL(s config.Saved) string {
	switch s.Kind {
	case config.KindNote:
		return "/notes/" + url.PathEscape(s.Value) + "/"
	case config.KindTag:
		return "/tags/" + url.PathEscape(s.Value) + "/"
	default:
		return "/search/?" + url.Values{"query": {s.Value}}.Encode()
	}
}
