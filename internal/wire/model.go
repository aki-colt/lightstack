// Package wire contains only portable projections and client commands.
package wire

import "github.com/aki-colt/lightstack/internal/extensions/settings"

type Bookmark struct {
	ID, Name, Description string
	Position, Revision    int64
}
type Command struct {
	Operation                                 string   `json:",omitempty"`
	Bookmark                                  Bookmark `json:",omitzero"`
	Op, Item, Folder, Edge, Revision, Preview string
	Position, Epoch, Seq                      int64
	Enabled                                   bool
	Sort                                      string
}
type Membership struct{ ID, Folder, Item string }
type Item struct {
	ID, Title, Kind string
	Year            int
	Pages           int64
	DurationMS      int64 `json:",omitempty"`
}
type Detail struct {
	Picture  []byte `json:",omitempty"`
	Text     string
	Comments []Comment
	Captions []Cue
}
type Comment struct {
	MS   int64
	Text string
}
type Cue struct {
	Start, End int64
	Text       string
}
type Reply struct {
	Bookmark    Bookmark   `json:",omitzero"`
	Bookmarks   []Bookmark `json:",omitempty"`
	ViewID      string     `json:",omitempty"`
	Account     string
	Items       []Item
	Memberships []Membership
	Extension   settings.View
	Enabled     bool
	Sort        string
	Detail
	Position, Epoch, Seq int64
	Preview              string
}
type Login struct{ Account, Key string }
