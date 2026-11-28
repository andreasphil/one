package note

import (
	"strings"

	"github.com/andreasphil/one/lib/search"
)

func FilterHasTag(tag Tag) search.Filter[Note] {
	return func(n Note) (bool, []search.Match) {
		return n.Tags.Has(tag), nil
	}
}

func FilterIsTagged() search.Filter[Note] {
	return func(n Note) (bool, []search.Match) {
		return n.IsTagged(), nil
	}
}

func FilterHasQuote() search.Filter[Note] {
	return func(n Note) (bool, []search.Match) {
		return n.HasQuote, nil
	}
}

func FilterHasSnippet() search.Filter[Note] {
	return func(n Note) (bool, []search.Match) {
		return n.HasSnippet, nil
	}
}

func FilterExactPhrase(phrase string, caseSensitive bool) search.Filter[Note] {
	if !caseSensitive {
		phrase = strings.ToLower(phrase)
	}

	return func(n Note) (bool, []search.Match) {
		noteRaw := n.Raw
		if !caseSensitive {
			noteRaw = strings.ToLower(noteRaw)
		}

		if strings.Contains(noteRaw, phrase) {
			return true, nil
		}

		return false, nil
	}
}
