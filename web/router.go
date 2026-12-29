package web

import (
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"

	"github.com/andreasphil/one/lib/config"
	"github.com/andreasphil/one/lib/note"
	"github.com/andreasphil/one/util"
)

//go:embed static
var staticFS embed.FS

type NotesProvider interface {
	Notes() []note.Note
}

type ConfigProvider interface {
	Config() config.Config
	UpdateConfig(update func(config.Config) config.Config) error
}

type RouterArgs struct {
	Notes       NotesProvider
	Config      ConfigProvider
	Attachments fs.FS
	Errors      io.Writer
}

func NewRouter(args RouterArgs) http.Handler {
	markdownRenderer := newMarkdownRenderer(func(target string) (string, bool) {
		return note.ResolveSlug(args.Notes.Notes(), target)
	})

	errw := args.Errors
	if errw == nil {
		errw = io.Discard
	}

	configProvider := args.Config

	router := http.NewServeMux()

	router.Handle("/{$}", http.RedirectHandler("/notes/", http.StatusTemporaryRedirect))
	router.HandleFunc("GET /notes/{$}", handle(errw, getNotes(args.Notes, configProvider, markdownRenderer)))
	router.HandleFunc("GET /notes/{slug}/{$}", handle(errw, getNote(args.Notes, configProvider, markdownRenderer)))
	router.HandleFunc("GET /search/{$}", handle(errw, getSearch(args.Notes, configProvider, markdownRenderer)))
	router.HandleFunc("GET /tags/{$}", handle(errw, getTags(args.Notes, configProvider)))
	router.HandleFunc("GET /tags/{tag}/{$}", handle(errw, getTag(args.Notes, configProvider, markdownRenderer)))
	router.Handle("POST /saved/{$}", http.NewCrossOriginProtection().Handler(handle(errw, postSaved(configProvider))))

	router.Handle("/static/", http.FileServerFS(staticFS))

	if args.Attachments != nil {
		router.HandleFunc("GET /attachments/{path...}", handle(errw, getAttachment(args.Attachments)))
	}

	return router
}

type httpStatusError struct {
	error
	status int
}

func httpStatusErrorf(status int, format string, v ...any) error {
	return httpStatusError{error: fmt.Errorf(format, v...), status: status}
}

type handler func(w http.ResponseWriter, r *http.Request) error

func handle(errw io.Writer, h handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		util.Debugf(errw, "%v %v %v", r.Method, r.URL.EscapedPath(), util.FormatNestedMap(r.URL.Query()))

		err := h(w, r)
		if err == nil {
			return
		}

		status := http.StatusInternalServerError
		if statusErr, ok := errors.AsType[httpStatusError](err); ok {
			status = statusErr.status
		}

		util.Errorf(errw, "[%v] %v", status, err)

		msg := err.Error()
		if status >= 500 {
			msg = http.StatusText(status)
		}

		http.Error(w, msg, status)
	}
}
