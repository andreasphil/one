package web

import (
	"embed"
	"io"
	"io/fs"
	"net/http"

	"github.com/andreasphil/one/lib/note"
)

//go:embed static
var staticFS embed.FS

type NotesProvider interface {
	Notes() []note.Note
}

type RouterArgs struct {
	Notes       NotesProvider
	Config      ConfigStore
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

	store := args.Config
	if store == nil {
		store = &memoryConfigStore{}
	}

	router := http.NewServeMux()

	router.Handle("/{$}", http.RedirectHandler("/notes/", http.StatusTemporaryRedirect))
	router.HandleFunc("GET /notes/{$}", handle(errw, getNotes(args.Notes, store, markdownRenderer)))
	router.HandleFunc("GET /notes/{slug}/{$}", handle(errw, getNote(args.Notes, store, markdownRenderer)))
	router.HandleFunc("GET /search/{$}", handle(errw, getSearch(args.Notes, store, markdownRenderer)))
	router.HandleFunc("GET /tags/{$}", handle(errw, getTags(args.Notes, store)))
	router.HandleFunc("GET /tags/{tag}/{$}", handle(errw, getTag(args.Notes, store, markdownRenderer)))
	router.Handle("POST /saved/{$}", http.NewCrossOriginProtection().Handler(handle(errw, postSaved(store))))

	router.Handle("/static/", http.FileServerFS(staticFS))

	if args.Attachments != nil {
		router.HandleFunc("GET /attachments/{path...}", handle(errw, getAttachment(args.Attachments)))
	}

	return router
}
