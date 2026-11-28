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
