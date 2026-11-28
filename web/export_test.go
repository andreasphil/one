package web

type (
	NoteMeta         = noteMeta
	NoteDate         = noteDate
	SearchResult     = searchResult
	MarkdownRenderer = markdownRenderer
)

var (
	NewNoteMeta         = newNoteMeta
	MapToNoteMeta       = mapToNoteMeta
	MapToTags           = mapToTags
	NewMarkdownRenderer = newMarkdownRenderer
	NewSearchResult     = newSearchResult
	MapToSearchResults  = mapToSearchResults
)

func (m markdownRenderer) Excerpt(input string) string { return m.excerpt(input) }
