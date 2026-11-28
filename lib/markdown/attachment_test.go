package markdown_test

import (
	"bytes"
	"testing"

	"github.com/andreasphil/one/lib/markdown"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
)

func TestAttachmentExtension(t *testing.T) {
	p := parser.New(parser.WithExtensions(markdown.NewAttachmentParser("/attachments/")))
	r := html.New(html.WithExtensions(markdown.MediaHTMLRenderer))

	type testcase struct {
		name     string
		input    string
		expected string
	}

	testcases := []testcase{
		{"image", "![a cat](./attachments/cat.png)", `<p><img src="/attachments/cat.png" alt="a cat"></p>`},
		{"image without dot prefix", "![](attachments/cat.png)", `<p><img src="/attachments/cat.png" alt=""></p>`},
		{"nested folder", "![](./attachments/2026/pets/cat.png)", `<p><img src="/attachments/2026/pets/cat.png" alt=""></p>`},
		{"special characters", "![](<./attachments/my cat.png>)", `<p><img src="/attachments/my%20cat.png" alt=""></p>`},
		{"link", "[spec](./attachments/spec.pdf)", `<p><a href="/attachments/spec.pdf">spec</a></p>`},
		{"other relative path", "![](./images/cat.png)", `<p><img src="./images/cat.png" alt=""></p>`},
		{"absolute path", "![](/attachments/cat.png)", `<p><img src="/attachments/cat.png" alt=""></p>`},
		{"external url", "[x](https://example.com/attachments/x)", `<p><a href="https://example.com/attachments/x">x</a></p>`},
		{"similar folder name", "![](./attachments-old/cat.png)", `<p><img src="./attachments-old/cat.png" alt=""></p>`},
		{
			"video",
			"![A clip](./attachments/clip.mp4)",
			`<p><video controls preload="metadata" src="/attachments/clip.mp4">A clip</video></p>`,
		},
		{
			"video with uppercase extension and title",
			`![](./attachments/clip.MOV "Holiday")`,
			`<p><video controls preload="metadata" src="/attachments/clip.MOV" title="Holiday"></video></p>`,
		},
		{
			"audio",
			"![](./attachments/voice/memo.m4a)",
			`<p><audio controls preload="metadata" src="/attachments/voice/memo.m4a"></audio></p>`,
		},
		{
			"external video",
			"![](https://example.com/clip.webm?t=10)",
			`<p><video controls preload="metadata" src="https://example.com/clip.webm?t=10"></video></p>`,
		},
		{"linked media stays a link", "[clip](./attachments/clip.mp4)", `<p><a href="/attachments/clip.mp4">clip</a></p>`},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer

			src := []byte(tc.input)
			if err := r.Render(&buf, src, p.Parse(src)); err != nil {
				t.Fatalf("Render(%q) error = %v", tc.input, err)
			}

			if got := string(bytes.TrimSpace(buf.Bytes())); got != tc.expected {
				t.Errorf("Render(%q) = %q, want %q", tc.input, got, tc.expected)
			}
		})
	}
}
