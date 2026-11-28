package search

import "errors"

var ErrInvalidFieldValue = errors.New("invalid query: unsupported field value")

// Vocabulary defines how the segments of a parsed query translate into filters.
// Fields not listed in Fields are treated as words.
type Vocabulary[T any] struct {
	Word   func(value string) Filter[T]
	Phrase func(value string) Filter[T]
	Fields map[string]func(value string) (Filter[T], error)
}

func Compile[T any](q ParsedQuery, v Vocabulary[T]) (FilterChain[T], error) {
	chain := make(FilterChain[T], 0, len(q.Segments))

	for _, s := range q.Segments {
		f, err := compileSegment(s, v)
		if err != nil {
			return nil, err
		}

		if s.Negated {
			f = Not(f)
		}

		chain = append(chain, f)
	}

	return chain, nil
}

func compileSegment[T any](s QuerySegment, v Vocabulary[T]) (Filter[T], error) {
	switch s.Kind {
	case KindPhrase:
		return v.Phrase(s.Value), nil

	case KindField:
		if field, ok := v.Fields[s.Field]; ok {
			return field(s.Value)
		}

		return v.Word(s.Field + ":" + s.Value), nil

	default:
		return v.Word(s.Value), nil
	}
}
