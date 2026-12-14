package ingest

// VerifiedPage is a web search result whose destination served readable content.
type VerifiedPage struct {
	URL     string `json:"url"`
	Title   string `json:"title"`
	Snippet string `json:"snippet"`
}
