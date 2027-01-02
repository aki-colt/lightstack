// Package wire contains only portable projections and client commands.
package wire

import (
	"github.com/aki-colt/lightstack/internal/extensions/settings"
	"github.com/aki-colt/lightstack/internal/subtitle"
)

const Protocol = 1

type ServerIdentity struct {
	Product, ID string
	Protocol    int
}

type DiskEntry struct {
	Name, Item, Stamp string
	Directory         bool
	Size, Modified    int64
}
type DiskView struct {
	Path    string
	Entries []DiskEntry
}
type Upload struct {
	CollectionIDs                                               []string `json:",omitempty"`
	Relative                                                    string   `json:",omitempty"`
	Physical                                                    bool     `json:",omitempty"`
	OutputName                                                  string   `json:",omitempty"`
	FolderRevision                                              string   `json:",omitempty"`
	Operation, Destination, Title, Author, Alias, Tags, Summary string
	Year                                                        int
	Folders                                                     []string
	Count                                                       int
}
type Bookmark struct {
	ID, Name, Description string
	Position, Revision    int64
}
type Download struct {
	ID, Title, Status, Destination, Message, Item string
	Created                                       int64
}
type Command struct {
	ThemeZIP                                  []byte         `json:",omitempty"`
	SubtitleID                                string         `json:",omitempty"`
	Shelf                                     string         `json:",omitempty"`
	Target                                    string         `json:",omitempty"`
	Invitation                                string         `json:",omitempty"`
	CollectionID                              string         `json:",omitempty"`
	NewCollection                             bool           `json:",omitempty"`
	DirectoriesOnly                           bool           `json:",omitempty"`
	To                                        string         `json:",omitempty"`
	Stamp                                     string         `json:",omitempty"`
	Upload                                    Upload         `json:",omitzero"`
	Collection                                CollectionEdit `json:",omitzero"`
	JobTitle                                  string         `json:",omitempty"`
	FolderRevision                            string         `json:",omitempty"`
	HitIndex                                  int            `json:",omitempty"`
	ImageID                                   string         `json:",omitempty"`
	Destination                               string         `json:",omitempty"`
	FolderPath                                string         `json:",omitempty"`
	Roots                                     []ScanRoot     `json:",omitempty"`
	Sources                                   []string       `json:",omitempty"`
	Query                                     string         `json:",omitempty"`
	Page                                      int            `json:",omitempty"`
	Operation                                 string         `json:",omitempty"`
	Bookmark                                  Bookmark       `json:",omitzero"`
	Op, Item, Folder, Edge, Revision, Preview string
	Position, Epoch, Seq                      int64
	Enabled                                   bool
	Sort                                      string
}
type Membership struct{ ID, Folder, Item, FolderID string }
type Item struct {
	CoverID          string `json:",omitempty"`
	Unsorted         bool   `json:",omitempty"`
	Directory        string `json:",omitempty"`
	MetadataRevision string `json:",omitempty"`
	Resume           int64  `json:",omitempty"`
	ExternalURL      string `json:",omitempty"`
	Deferred         bool   `json:",omitempty"`
	ID, Title, Kind  string
	Author           string `json:",omitempty"`
	Alias            string `json:",omitempty"`
	Tags             string `json:",omitempty"`
	Summary          string `json:",omitempty"`
	Year             int
	Pages            int64
	DurationMS       int64 `json:",omitempty"`
}
type Detail struct {
	AudioRisk string     `json:",omitempty"`
	Subtitles *Subtitles `json:",omitempty"`
	Picture   []byte     `json:",omitempty"`
	Text      string
	Comments  []Comment
	Captions  []Cue
}
type Comment struct {
	MS   int64
	Text string
}
type Cue struct {
	Start, End int64
	Text       string
}
type SubtitleTrack struct {
	ID, Name string
	Matched  bool
}
type Subtitles struct {
	Tracks                 []SubtitleTrack
	Choice, Active         string
	Unavailable, Truncated bool
	Script                 *subtitle.Script `json:",omitempty"`
	Cues                   []Cue            `json:",omitempty"`
}
type Reply struct {
	ThemeRevision           string            `json:",omitempty"`
	HasAddons               bool              `json:",omitempty"`
	AddonData               []byte            `json:",omitempty"`
	Shelf                   string            `json:",omitempty"`
	Family                  *Family           `json:",omitempty"`
	FamilyMarks             []FamilyMark      `json:",omitempty"`
	Disk                    *DiskView         `json:",omitempty"`
	DiskRoots               []string          `json:",omitempty"`
	CanEditMedia            bool              `json:",omitempty"`
	Collections             *Collections      `json:",omitempty"`
	InactiveMemberships     []Membership      `json:",omitempty"`
	CatalogFavoritesEnabled bool              `json:",omitempty"`
	Links                   []Item            `json:",omitempty"`
	DownloadsEnabled        bool              `json:",omitempty"`
	Job                     *Download         `json:",omitempty"`
	Downloads               []Download        `json:",omitempty"`
	Palette                 *settings.Palette `json:",omitempty"`
	FolderRevision          string            `json:",omitempty"`
	CanManageFolders        bool              `json:",omitempty"`
	Folders                 *FolderView       `json:",omitempty"`
	SourceWarning           bool              `json:",omitempty"`
	SourceRevision          string            `json:",omitempty"`
	DiscoveryTitle          string            `json:",omitempty"`
	Providers               []Provider        `json:",omitempty"`
	Results                 []SourceResult    `json:",omitempty"`
	DeviceID                string            `json:",omitempty"`
	ExpiresAt               int64             `json:",omitempty"`
	Devices                 []Device          `json:",omitempty"`
	Metadata                *Item             `json:",omitempty"`
	Unavailable             int               `json:",omitempty"`
	Destinations            []string          `json:",omitempty"`
	Imported                *Item             `json:",omitempty"`
	Bookmark                Bookmark          `json:",omitzero"`
	Bookmarks               []Bookmark        `json:",omitempty"`
	ViewID                  string            `json:",omitempty"`
	Account                 string
	Items                   []Item
	Memberships             []Membership
	Extension               settings.View
	Enabled                 bool
	Sort                    string
	Detail
	Position, Epoch, Seq int64
	Preview              string
}
type Login struct {
	Account, Key string
	Remember     bool   `json:",omitempty"`
	DeviceName   string `json:",omitempty"`
}
