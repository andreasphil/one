package note

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/forPelevin/gomoji"
)

var ErrMissingHeading = errors.New("invalid notes file: file must start with a heading")
var ErrUnclosedFence = errors.New("invalid notes file: unclosed fenced code block")

var tagsExp = regexp.MustCompile(`(?:^|\s)#(\w+)`)
var linksExp = regexp.MustCompile(`\[\[(.+?)\]\]`)
var dateTitleExp = regexp.MustCompile(`^\d{2}\.\d{2}\.\d{4}$`)

type scanState int

const (
	beforeFirstNote scanState = iota
	inNote
	inFence
)

// Parse parses an input into a structured list of notes. The input value
// follows an opinionated subset of markdown, with the following conventions:
//
//   - the file must start with a level one heading (or be empty)
//   - a level 1 heading indicates the start of a new note, with all content
//     until the next level 1 heading considered part of that note, and the
//     content of the heading being the title of the note.
//   - if a level 1 heading is exactly a date in the format of DD.MM.YYYY, the
//     note is considered a "daily note", and will have the Note.Date set to
//     that date. A date anywhere else in the heading has no special meaning.
//   - level 2 headings in daily notes will be added to the children of that
//     note, inheriting its date. Children never have children of their own. In
//     notes without a date, the level 2 heading has no special significance and
//     no child notes will be created.
//   - notes can be tagged. A tag starts with a "#", followed by letters,
//     numbers, and underscores (word characters)
//   - notes can link to other notes with a wiki link, i.e. a target in double
//     square brackets. Links belong to the note (or child note) they appear in.
//   - for code blocks, only fenced code blocks are supported. A fence is 3 or
//     more backticks at the beginning of a line, optionally followed by an
//     info string, which is ignored. The block is closed by a line with at
//     least as many backticks and nothing else, so blocks can be nested by
//     using longer fences on the outside. Tilde fences and code blocks by
//     indentation are not supported.
//
// Parse stores everything on Note that needs parsing context to decide (e.g.
// line position, fence state, the parent note). Methods on Note only derive
// from those fields and never re-parse the markdown.
func Parse(input io.Reader) ([]Note, error) {
	scanner := bufio.NewScanner(input)
	p := noteParser{}
	state := beforeFirstNote
	lineNo := 0

	for scanner.Scan() {
		line := scanner.Text()
		lineNo++

		heading := strings.HasPrefix(line, "# ")
		subheading := strings.HasPrefix(line, "## ")
		fence := openingFenceLen(line) > 0

		switch state {
		case beforeFirstNote:
			if !heading {
				return nil, ErrMissingHeading
			}

			p.startNote(line)
			p.collectMetadata(line)
			state = inNote

		case inNote:
			if fence {
				p.openFence(line, lineNo)
				state = inFence
			} else if heading {
				p.startNote(line)
				p.collectMetadata(line)
			} else if subheading {
				p.startChild(line)
				p.collectMetadata(line)
			} else {
				p.collectMetadata(line)
			}

		case inFence:
			if isClosingFence(line, p.fenceLen) {
				state = inNote
			}
		}

		p.current.Raw += line + "\n"
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	if state == inFence {
		return nil, fmt.Errorf("%w at line %d", ErrUnclosedFence, p.fenceLine)
	}

	return p.notes, nil
}

func ParseFile(path string) ([]Note, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	file, err := os.Open(absPath)
	if err != nil {
		return nil, err
	}

	defer file.Close()

	return Parse(file)
}

type noteParser struct {
	notes     []Note
	root      *Note
	current   *Note
	fenceLen  int
	fenceLine int
}

func (p *noteParser) startNote(line string) {
	p.notes = append(p.notes, newRootNote(strings.TrimPrefix(line, "# ")))
	p.root = last(p.notes)
	p.current = p.root
}

func (p *noteParser) startChild(line string) {
	if !p.root.IsDailyNote() {
		return
	}

	child := New(cleanupTitle(strings.TrimPrefix(line, "## ")))
	child.Kind = KindChild
	child.Date = p.root.Date

	p.root.Children = append(p.root.Children, child)
	p.current = last(p.root.Children)
}

func (p *noteParser) openFence(line string, lineNo int) {
	p.fenceLen = openingFenceLen(line)
	p.fenceLine = lineNo
	p.current.HasSnippet = true
}

func (p *noteParser) collectMetadata(line string) {
	for _, tag := range tagsExp.FindAllStringSubmatch(line, -1) {
		p.current.Tags.Add(NewTag(tag[1]))
	}

	for _, link := range linksExp.FindAllStringSubmatch(line, -1) {
		p.current.Links.Add(link[1])
	}

	if strings.HasPrefix(strings.TrimLeft(line, " \t"), ">") {
		p.current.HasQuote = true
	}

	if p.current.Icon != "" {
		return
	}

	if emojis := gomoji.FindAll(line); len(emojis) > 0 {
		p.current.Icon = emojis[0].Character
	}
}

func last[T ~[]I, I any](slice T) *I {
	if len(slice) == 0 {
		return nil
	}

	return &slice[len(slice)-1]
}

func cleanupTitle(title string) string {
	title = gomoji.RemoveEmojis(title)
	title = tagsExp.ReplaceAllString(title, "")
	return strings.TrimSpace(title)
}

func newRootNote(title string) Note {
	n := New(cleanupTitle(title))

	if !dateTitleExp.MatchString(n.Title) {
		return n
	}

	date, err := time.Parse("02.01.2006", n.Title)
	if err != nil {
		return n
	}

	n.Kind = KindDaily
	n.Date = date

	return n
}

func countBackticks(line string) int {
	return len(line) - len(strings.TrimLeft(line, "`"))
}

func openingFenceLen(line string) int {
	n := countBackticks(line)
	if n < 3 || strings.Contains(line[n:], "`") {
		return 0
	}

	return n
}

func isClosingFence(line string, openingLen int) bool {
	n := countBackticks(line)
	return n >= openingLen && strings.TrimSpace(line[n:]) == ""
}
