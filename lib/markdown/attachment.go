package markdown

import (
	"fmt"
	"io"
	"path"
	"strings"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer"
	"github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/text"
	"github.com/yuin/goldmark/v2/util"
)

// Node ---------------------------------------------------

var KindMedia = ast.NewNodeKind("Media")

type MediaNode struct {
	ast.BaseInline
	Tag         string
	Destination text.SingleLineValue
	Title       text.MultiLineValue
}

func newMediaNode(tag string, img *ast.Image) *MediaNode {
	n := &MediaNode{Tag: tag, Destination: img.Destination, Title: img.Title}
	n.Init(n)
	return n
}

func (n *MediaNode) Kind() ast.NodeKind {
	return KindMedia
}

func (n *MediaNode) Dump(_ []byte) *ast.NodeDump {
	return ast.NewNodeDump(n, map[string]any{"Tag": n.Tag, "Destination": n.Destination})
}

// Parser -------------------------------------------------

// NewAttachmentParser rewrites links and images pointing into the attachments
// folder next to the notes file so they're served from prefix, and turns images
// with a video or audio file extension into media nodes.
func NewAttachmentParser(prefix string) parser.Extension {
	return &attachmentParserExtension{prefix: prefix}
}

type attachmentParserExtension struct {
	prefix string
}

func (e *attachmentParserExtension) ParserOptions(_ *parser.Config) []parser.Option {
	t := &attachmentTransformer{prefix: e.prefix}
	return []parser.Option{
		parser.WithASTTransformers(util.Prioritized[parser.ASTTransformer](t, 999)),
	}
}

type attachmentTransformer struct {
	prefix string
}

func (t *attachmentTransformer) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	src := reader.Source()
	var images []*ast.Image

	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}

		switch n := n.(type) {
		case *ast.Link:
			n.Destination = t.rewrite(n.Destination, src)
		case *ast.Image:
			n.Destination = t.rewrite(n.Destination, src)
			images = append(images, n)
		}

		return ast.WalkContinue, nil
	})

	for _, img := range images {
		replaceWithMedia(img, src)
	}
}

func (t *attachmentTransformer) rewrite(dest text.SingleLineValue, src []byte) text.SingleLineValue {
	value := dest.Value(src)
	rest, ok := strings.CutPrefix(strings.TrimPrefix(value, "./"), "attachments/")
	if !ok {
		return dest
	}

	return text.NewSingleLineValueFromString(t.prefix+rest, text.IdentityDecoder)
}

var mediaTags = map[string]string{
	".mp4":  "video",
	".m4v":  "video",
	".mov":  "video",
	".webm": "video",
	".ogv":  "video",
	".mp3":  "audio",
	".m4a":  "audio",
	".ogg":  "audio",
	".oga":  "audio",
	".opus": "audio",
	".wav":  "audio",
	".flac": "audio",
	".aac":  "audio",
}

func replaceWithMedia(img *ast.Image, src []byte) {
	dest, _, _ := strings.Cut(img.Destination.Value(src), "?")
	dest, _, _ = strings.Cut(dest, "#")

	tag, ok := mediaTags[strings.ToLower(path.Ext(dest))]
	if !ok {
		return
	}

	media := newMediaNode(tag, img)
	for c := img.FirstChild(); c != nil; {
		next := c.NextSibling()
		media.AppendChild(c)
		c = next
	}

	img.Parent().ReplaceChild(img, media)
}

// Renderer -----------------------------------------------

func NewMediaHTMLRenderer() html.Extension {
	return &mediaHTMLRendererExtension{}
}

var MediaHTMLRenderer = NewMediaHTMLRenderer()

type mediaHTMLRendererExtension struct{}

func (e *mediaHTMLRendererExtension) RendererOptions(_ *html.Config) []html.Option {
	return []html.Option{
		html.WithNodeRenderers(map[ast.NodeKind]html.NodeRenderer{
			KindMedia: html.NodeRendererFunc(e.render),
		}),
	}
}

func (e *mediaHTMLRendererExtension) render(
	w io.Writer, src []byte, node ast.Node, entering bool, rc renderer.Context,
) (ast.WalkStatus, error) {
	n, ok := node.(*MediaNode)
	if !ok {
		return ast.WalkStop, fmt.Errorf("expected media node, got %v", node)
	}

	bw := w.(util.BufWriter)

	if !entering {
		_, _ = bw.WriteString("</" + n.Tag + ">")
		return ast.WalkContinue, nil
	}

	_, _ = bw.WriteString("<" + n.Tag + ` controls preload="metadata" src="`)
	if dest := n.Destination.Value(src); !html.IsDangerousURL(dest) {
		_, _ = html.ContextLinkURLWriter(rc).WriteString(dest)
	}
	_ = bw.WriteByte('"')

	if !n.Title.IsEmpty() {
		_, _ = bw.WriteString(` title="`)
		_, _ = n.Title.WriteTo(html.ContextTextWriter(rc), src)
		_ = bw.WriteByte('"')
	}

	_ = bw.WriteByte('>')

	return ast.WalkContinue, nil
}
