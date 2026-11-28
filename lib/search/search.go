package search

import (
	"errors"
	"fmt"
	"unicode"
)

type QuerySegment struct {
	Kind    QuerySegmentKind
	Field   string
	Value   string
	Negated bool
}

type QuerySegmentKind int

const (
	KindWord QuerySegmentKind = iota
	KindPhrase
	KindField
)

type ParsedQuery struct {
	Segments []QuerySegment
}

var ErrDoubleNegation = errors.New("invalid query: double negation")
var ErrMalformedField = errors.New("invalid query: invalid field value")
var ErrMalformedQuotes = errors.New("invalid query: phrase search not surrounded by whitespace")
var ErrMissingFieldName = errors.New("invalid query: field is missing name")
var ErrQuotedField = errors.New("invalid query: fields don't support phrases")
var ErrUnclosedQuote = errors.New("invalid query: unclosed quote")
var ErrUnfinishedNegation = errors.New("invalid query: unfinished negation")

type scanState int

const (
	outside scanState = iota
	inToken
	inValue
	inPhrase
	afterPhrase
	afterDash
)

func ParseSearch(query string) (ParsedQuery, error) {
	query = query + " "
	segments := []QuerySegment{}

	var start int
	var fieldname string
	var negated bool
	state := outside

	for i, r := range query {
		colon := r == ':'
		dash := r == '-'
		quote := r == '"'
		space := unicode.IsSpace(r)

		switch state {
		case outside:
			if colon {
				return ParsedQuery{}, fmt.Errorf("%w at %d", ErrMissingFieldName, i)
			} else if dash {
				state = afterDash
			} else if quote {
				negated = false
				start = i + 1
				state = inPhrase
			} else if !space {
				negated = false
				start = i
				state = inToken
			}

		case afterDash:
			if colon {
				return ParsedQuery{}, fmt.Errorf("%w at %d", ErrMissingFieldName, i)
			} else if dash {
				return ParsedQuery{}, fmt.Errorf("%w at %d", ErrDoubleNegation, i)
			} else if space {
				return ParsedQuery{}, fmt.Errorf("%w at %d", ErrUnfinishedNegation, i-1)
			} else if quote {
				negated = true
				start = i + 1
				state = inPhrase
			} else {
				negated = true
				start = i
				state = inToken
			}

		case inToken:
			if quote {
				return ParsedQuery{}, fmt.Errorf("%w at %d", ErrMalformedQuotes, i)
			} else if colon {
				fieldname = query[start:i]
				start = i + 1
				state = inValue
			} else if space {
				state = outside
				segments = append(segments, QuerySegment{
					Kind: KindWord, Value: query[start:i], Negated: negated,
				})
			}

		case inValue:
			if colon {
				return ParsedQuery{}, fmt.Errorf("%w at %d", ErrMalformedField, i)
			} else if quote {
				return ParsedQuery{}, fmt.Errorf("%w at %d", ErrQuotedField, i)
			} else if space {
				state = outside
				segments = append(segments, QuerySegment{
					Kind: KindField, Field: fieldname, Value: query[start:i], Negated: negated,
				})
			}

		case inPhrase:
			if quote {
				state = afterPhrase
				segments = append(segments, QuerySegment{
					Kind: KindPhrase, Value: query[start:i], Negated: negated,
				})
			}

		case afterPhrase:
			if !space {
				return ParsedQuery{}, fmt.Errorf("%w at %d", ErrMalformedQuotes, i)
			} else {
				state = outside
			}
		}
	}

	if state == inPhrase {
		return ParsedQuery{}, fmt.Errorf("%w at %d", ErrUnclosedQuote, start-1)
	}

	return ParsedQuery{Segments: segments}, nil
}
