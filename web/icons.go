package web

import (
	"fmt"
	"html/template"
	"io/fs"
	"path"
	"regexp"
	"strings"
)

var (
	svgPattern  = regexp.MustCompile(`(?s)^\s*<svg([^>]*)>(.*)</svg>\s*$`)
	attrPattern = regexp.MustCompile(`([\w:-]+)="([^"]*)"`)
)

var spriteSkippedAttrs = map[string]bool{
	"xmlns":  true,
	"width":  true,
	"height": true,
	"class":  true,
}

type icons struct {
	sprite    template.HTML
	viewBoxes map[string]string
}

func loadIcons(fsys fs.FS, pattern string) (icons, error) {
	files, err := fs.Glob(fsys, pattern)
	if err != nil {
		return icons{}, err
	}

	result := icons{viewBoxes: make(map[string]string, len(files))}
	var sprite strings.Builder
	sprite.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" style="display: none" aria-hidden="true">`)

	for _, file := range files {
		content, err := fs.ReadFile(fsys, file)
		if err != nil {
			return icons{}, err
		}

		name := strings.TrimSuffix(path.Base(file), ".svg")
		symbol, viewBox, err := toSymbol(name, string(content))
		if err != nil {
			return icons{}, fmt.Errorf("icon %q: %w", name, err)
		}

		sprite.WriteString(symbol)
		result.viewBoxes[name] = viewBox
	}

	sprite.WriteString("</svg>")
	result.sprite = template.HTML(sprite.String())

	return result, nil
}

func toSymbol(name, svg string) (symbol, viewBox string, err error) {
	match := svgPattern.FindStringSubmatch(svg)
	if match == nil {
		return "", "", fmt.Errorf("not a single svg element")
	}

	var attrs strings.Builder
	for _, attr := range attrPattern.FindAllStringSubmatch(match[1], -1) {
		if attr[1] == "viewBox" {
			viewBox = attr[2]
		}
		if !spriteSkippedAttrs[attr[1]] {
			attrs.WriteString(" ")
			attrs.WriteString(attr[0])
		}
	}

	if viewBox == "" {
		return "", "", fmt.Errorf("missing viewBox")
	}

	symbol = fmt.Sprintf(`<symbol id="icon-%s"%s>%s</symbol>`, name, attrs.String(), match[2])

	return symbol, viewBox, nil
}

func (i icons) icon(name string) (template.HTML, error) {
	viewBox, ok := i.viewBoxes[name]
	if !ok {
		return "", fmt.Errorf("icon: unknown icon %q", name)
	}

	return template.HTML(fmt.Sprintf(
		`<svg viewBox="%s" aria-hidden="true"><use href="#icon-%s"></use></svg>`,
		viewBox, name,
	)), nil
}
