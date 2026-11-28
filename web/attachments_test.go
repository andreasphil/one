package web_test

import (
	"net/http"
	"testing"
	"testing/fstest"

	"github.com/andreasphil/one/web"
)

func TestGetAttachment(t *testing.T) {
	attachments := fstest.MapFS{
		"cat.png":           {Data: []byte("cat")},
		"2026/pets/dog.png": {Data: []byte("dog")},
	}

	router := web.NewRouter(web.RouterArgs{
		Notes:       fakeNotesProvider(nil),
		Attachments: attachments,
	})

	type testcase struct {
		name   string
		path   string
		status int
		body   string
	}

	testcases := []testcase{
		{"file", "/attachments/cat.png", http.StatusOK, "cat"},
		{"file in subfolder", "/attachments/2026/pets/dog.png", http.StatusOK, "dog"},
		{"missing file", "/attachments/nope.png", http.StatusNotFound, ""},
		{"folder", "/attachments/2026/", http.StatusNotFound, ""},
		{"attachments root", "/attachments/", http.StatusNotFound, ""},
		{"path traversal", "/attachments/..%2f..%2fetc/passwd", http.StatusNotFound, ""},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			rec := get(t, router, tc.path)

			if rec.Code != tc.status {
				t.Fatalf("GET %v status = %v, want %v", tc.path, rec.Code, tc.status)
			}

			if tc.body != "" && rec.Body.String() != tc.body {
				t.Errorf("GET %v body = %q, want %q", tc.path, rec.Body.String(), tc.body)
			}
		})
	}
}

func TestGetAttachmentWithoutAttachments(t *testing.T) {
	router := web.NewRouter(web.RouterArgs{Notes: fakeNotesProvider(nil)})

	if rec := get(t, router, "/attachments/cat.png"); rec.Code != http.StatusNotFound {
		t.Errorf("status = %v, want %v", rec.Code, http.StatusNotFound)
	}
}

func TestGetNoteWithAttachments(t *testing.T) {
	router, _ := newTestRouter(t, "# Trip\n\n![Beach](./attachments/beach.jpg)\n\n![](./attachments/waves.mp4)\n")

	rec := get(t, router, "/notes/trip/")

	assertContainsAll(t, rec.Body.String(),
		`<img src="/attachments/beach.jpg" alt="Beach">`,
		`<video controls preload="metadata" src="/attachments/waves.mp4"></video>`,
	)
}
