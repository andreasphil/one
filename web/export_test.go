package web

type (
	NoteMeta         = noteMeta
	SearchResult     = searchResult
	MarkdownRenderer = markdownRenderer
)

var (
	MapToNoteMeta       = mapToNoteMeta
	MapToTags           = mapToTags
	NewMarkdownRenderer = newMarkdownRenderer
	MapToSearchResults  = mapToSearchResults
)

func (m markdownRenderer) Excerpt(input string) string { return m.excerpt(input) }
