package wire

type ScanRoot struct {
	Path     string
	Storage  bool
	Primary  bool  `json:",omitempty"`
	Watching bool  `json:",omitempty"`
	ReadOnly bool  `json:",omitempty"`
	Count    int   `json:",omitempty"`
	Pending  int   `json:",omitempty"`
	Ignored  int   `json:",omitempty"`
	Reused   int   `json:",omitempty"`
	Errors   int   `json:",omitempty"`
	Checked  int64 `json:",omitempty"`
	Offline  bool  `json:",omitempty"`
}

type FolderView struct {
	ScanIntervalSeconds    int64 `json:",omitempty"`
	ReadOnly               bool  `json:",omitempty"`
	CanCreate              bool  `json:",omitempty"`
	Watching               bool  `json:",omitempty"`
	Scanning               bool  `json:",omitempty"`
	Path, Parent, Revision string
	Children               []string
	Roots                  []ScanRoot
}
