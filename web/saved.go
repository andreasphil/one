package web

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"

	"github.com/andreasphil/one/lib/config"
)

type ConfigStore interface {
	Config() config.Config
	UpdateConfig(update func(config.Config) config.Config) error
}

type memoryConfigStore struct {
	mu     sync.Mutex
	config config.Config
}

func (s *memoryConfigStore) Config() config.Config {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.config
}

func (s *memoryConfigStore) UpdateConfig(update func(config.Config) config.Config) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.config = update(s.config)
	return nil
}

func postSaved(store ConfigStore) handler {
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

		err = store.UpdateConfig(func(c config.Config) config.Config {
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
