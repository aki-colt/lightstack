package wire

type ScanRoot struct {
	Path    string
	Storage bool
	Offline bool `json:",omitempty"`
}

type FolderView struct {
	Path, Parent, Revision string
	Children               []string
	Roots                  []ScanRoot
}
