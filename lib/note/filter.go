package note

import (
	"strings"

	"github.com/andreasphil/one/lib/search"
)

func FilterHasTag(tag Tag) search.Filter[Note] {
	return func(n Note) (bool, []search.Match) {
		if !n.Tags.Has(tag) {
			return false, nil
		}

		return true, []search.Match{{Kind: search.MatchTag, Value: tag.Name(), CaseSensitive: true}}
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

	var matches []search.Match
	if phrase != "" {
		matches = []search.Match{{Kind: search.MatchText, Value: phrase, CaseSensitive: caseSensitive}}
	}

	return func(n Note) (bool, []search.Match) {
		noteRaw := n.Raw
		if !caseSensitive {
			noteRaw = strings.ToLower(noteRaw)
		}

		if !strings.Contains(noteRaw, phrase) {
			return false, nil
		}

		return true, matches
	}
}
