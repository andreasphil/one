package note

import (
	"regexp"
	"strings"
	"time"

	"github.com/andreasphil/one/util"
)

var normalizeExp = regexp.MustCompile(`[^\wäöüß]+`)

// Note kind ----------------------------------------------

type Kind int

const (
	KindStandalone Kind = iota
	KindDaily
	KindChild
)

// Tags ---------------------------------------------------

type Tag struct{ name string }

func NewTag(name string) Tag {
	return Tag{name: strings.TrimPrefix(name, "#")}
}

func (t Tag) Name() string {
	return t.name
}

func (t Tag) String() string {
	return "#" + t.name
}

func (t Tag) Equal(other Tag) bool {
	return t == other
}

// Note ---------------------------------------------------

type Note struct {
	Title      string
	Kind       Kind
	Date       time.Time
	HasQuote   bool
	HasSnippet bool
	Icon       string
	Tags       util.Set[Tag]
	Links      util.Set[string]
	Children   []Note
	Raw        string
}

func New(title string) Note {
	return Note{
		Title: title,
		Tags:  util.NewSet[Tag](),
		Links: util.NewSet[string](),
	}
}

func Slug(input string) string {
	slug := strings.ToLower(input)
	slug = normalizeExp.ReplaceAllString(slug, "-")
	return strings.Trim(slug, "-")
}

func (n Note) Slug() string {
	date := ""
	if !n.Date.IsZero() {
		date = n.Date.Format("2006-01-02")
	}

	if n.IsDailyNote() {
		return date
	}

	title := Slug(n.Title)
	if date == "" {
		return title
	}

	return date + "-" + title
}

func (n Note) Content() string {
	_, content, _ := strings.Cut(n.Raw, "\n")
	return strings.TrimSpace(content)
}

func (n Note) IsEmpty() bool {
	return len(n.Children) == 0 && len(n.Content()) == 0
}

func (n Note) SortedTags() []Tag {
	return sortedTags(n.Tags)
}

func (n Note) IsTagged() bool {
	return n.Tags.Len() > 0
}

func (n Note) IsDailyNote() bool {
	return n.Kind == KindDaily
}

func (n Note) IsChildNote() bool {
	return n.Kind == KindChild
}

func (n Note) IsStandalone() bool {
	return n.Kind == KindStandalone
}

func (n Note) IsBoard() bool {
	return n.Tags.Has(NewTag("board"))
}

func (n Note) String() string {
	var raw strings.Builder
	raw.WriteString(n.Raw)

	for _, child := range n.Children {
		raw.WriteString(child.Raw)
	}

	return raw.String()
}
