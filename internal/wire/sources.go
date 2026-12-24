package wire

type Provider struct {
	ID, Label string
	Enabled   bool
}
type Hit struct {
	Tags                          string `json:",omitempty"`
	ImageID                       string `json:",omitempty"`
	Title, Author, Publisher, URL string
	Year                          int
}
type SourceResult struct {
	ID, Status string
	Page       int
	More       bool
	Hits       []Hit
}
