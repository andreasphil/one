package search

type MatchKind string

const (
	MatchText MatchKind = "text"
	MatchTag  MatchKind = "tag"
)

// Should mirror SearchMatch in web/static/scripts/lib/types.ts.
type Match struct {
	Kind          MatchKind `json:"kind"`
	Value         string    `json:"value"`
	CaseSensitive bool      `json:"caseSensitive"`
}

type Filter[T any] func(T) (bool, []Match)

func Not[T any](filter Filter[T]) Filter[T] {
	return func(item T) (bool, []Match) {
		ok, _ := filter(item)
		return !ok, nil
	}
}

type FilterChain[T any] []Filter[T]

type Result[T any] struct {
	Item    T
	Matches []Match
}

func (c FilterChain[T]) Apply(item T) (bool, []Match) {
	if len(c) == 0 {
		return false, nil
	}

	var result []Match

	for _, f := range c {
		ok, m := f(item)
		if !ok {
			return false, nil
		}

		result = append(result, m...)
	}

	return true, result
}

func Search[T any](items []T, chain FilterChain[T]) []Result[T] {
	found := []Result[T]{}

	for _, item := range items {
		if ok, m := chain.Apply(item); ok {
			found = append(found, Result[T]{Item: item, Matches: m})
		}
	}

	return found
}
