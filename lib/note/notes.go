package note

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/andreasphil/one/util"
)

func find(notes []Note, match func(Note) bool) (Note, bool) {
	var found Note
	ok := false

	Walk(notes, func(note Note) bool {
		if !match(note) {
			return true
		}

		found = note
		ok = true
		return false
	})

	return found, ok
}

func Walk(notes []Note, fn func(Note) bool) bool {
	for _, note := range notes {
		if !fn(note) {
			return false
		}

		for _, child := range note.Children {
			if !fn(child) {
				return false
			}
		}
	}

	return true
}

func Flat(notes []Note) []Note {
	flat := make([]Note, 0, Count(notes))

	Walk(notes, func(note Note) bool {
		flat = append(flat, note)
		return true
	})

	return flat
}

func FindBySlug(notes []Note, slug string) (Note, bool) {
	return find(notes, func(note Note) bool {
		return note.Slug() == slug
	})
}

func ResolveSlug(notes []Note, target string) (string, bool) {
	slug := Slug(target)

	n, found := find(notes, func(note Note) bool {
		return Slug(note.Title) == slug || note.Slug() == slug
	})

	if !found {
		return slug, false
	}

	return n.Slug(), true
}

func Tags(notes []Note) []Tag {
	tags := util.NewSet[Tag]()

	Walk(notes, func(note Note) bool {
		tags.Add(note.Tags.Values()...)
		return true
	})

	return sortedTags(tags)
}

func sortedTags(tags util.Set[Tag]) []Tag {
	values := tags.Values()
	slices.SortFunc(values, func(a Tag, b Tag) int {
		return cmp.Or(
			cmp.Compare(strings.ToLower(a.Name()), strings.ToLower(b.Name())),
			cmp.Compare(a.Name(), b.Name()),
		)
	})

	return values
}

func Connections(notes []Note, target Note) []Note {
	slug := target.Slug()
	connected := map[string]Note{}

	for _, link := range target.Links.Values() {
		if linked, ok := ResolveSlug(notes, link); ok {
			if n, ok := FindBySlug(notes, linked); ok {
				connected[linked] = n
			}
		}
	}

	Walk(notes, func(n Note) bool {
		for _, link := range n.Links.Values() {
			if linked, ok := ResolveSlug(notes, link); ok && linked == slug {
				connected[n.Slug()] = n
				break
			}
		}

		return true
	})

	delete(connected, slug)

	result := slices.Collect(maps.Values(connected))
	slices.SortStableFunc(result, compare)

	return result
}

func compare(a Note, b Note) int {
	return cmp.Or(
		b.Date.Compare(a.Date),
		cmp.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title)),
	)
}

func Sort(notes []Note) ([]Note, bool) {
	isSorted := slices.IsSortedFunc(notes, compare)
	if !isSorted {
		slices.SortStableFunc(notes, compare)
	}

	return notes, !isSorted
}

func Merge(notes []Note, incoming []Note) ([]Note, bool) {
	isSorted := slices.IsSortedFunc(notes, compare)
	merged := slices.Concat(notes, incoming)

	if isSorted {
		slices.SortStableFunc(merged, compare)
	}

	return merged, isSorted
}

func String(notes []Note) string {
	if len(notes) == 0 {
		return ""
	}

	rawNotes := make([]string, len(notes))
	for i, note := range notes {
		rawNotes[i] = strings.TrimRight(note.String(), "\n")
	}

	return strings.Join(rawNotes, "\n\n") + "\n"
}

func Count(notes []Note) int {
	count := 0

	for _, note := range notes {
		count += 1 + len(note.Children)
	}

	return count
}
