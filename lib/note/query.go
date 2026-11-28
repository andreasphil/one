package note

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/andreasphil/one/lib/search"
)

var queryVocabulary = search.Vocabulary[Note]{
	Word:   queryWord,
	Phrase: queryText,
	Fields: map[string]func(string) (search.Filter[Note], error){
		"has": queryHas,
	},
}

// Query compiles a search query into filters for notes. Words and phrases match
// the note's text, ignoring case unless they contain uppercase letters. Words
// starting with "#" match tags, "has:tag", "has:quote", and "has:snippet" match
// notes with any tag, a quote, or a snippet. A leading "-" negates a segment.
func Query(query string) (search.FilterChain[Note], error) {
	parsed, err := search.ParseQuery(query)
	if err != nil {
		return nil, err
	}

	return search.Compile(parsed, queryVocabulary)
}

func queryWord(value string) search.Filter[Note] {
	if tag, ok := strings.CutPrefix(value, "#"); ok && tag != "" {
		return FilterHasTag(NewTag(tag))
	}

	return queryText(value)
}

func queryText(value string) search.Filter[Note] {
	return FilterExactPhrase(value, strings.ContainsFunc(value, unicode.IsUpper))
}

func queryHas(value string) (search.Filter[Note], error) {
	switch value {
	case "tag":
		return FilterIsTagged(), nil
	case "quote":
		return FilterHasQuote(), nil
	case "snippet":
		return FilterHasSnippet(), nil
	default:
		return nil, fmt.Errorf("%w: has:%s", search.ErrInvalidFieldValue, value)
	}
}
