package web

import (
	"io"
	"io/fs"
	"net/http"
)

func getAttachment(attachments fs.FS) handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		name := r.PathValue("path")

		f, err := attachments.Open(name)
		if err != nil {
			return httpStatusErrorf(http.StatusNotFound, "attachment %v not found", name)
		}
		defer f.Close()

		info, err := f.Stat()
		if err != nil || info.IsDir() {
			return httpStatusErrorf(http.StatusNotFound, "attachment %v not found", name)
		}

		content, ok := f.(io.ReadSeeker)
		if !ok {
			return httpStatusErrorf(http.StatusInternalServerError, "attachment %v is not seekable", name)
		}

		http.ServeContent(w, r, info.Name(), info.ModTime(), content)

		return nil
	}
}
