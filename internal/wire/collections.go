package wire

// Collections and Memberships refer to one consistent account snapshot.
type Collections struct {
	Revision string
	Folders  []CollectionFolder
}

type CollectionFolder struct {
	ID      string
	Name    string
	Parents []string // An empty string denotes the root.
	Count   int      // Direct membership count across all paths to this folder.
}

type CollectionEdit struct {
	Revision, Action, Name, Parent, Destination, Edge string
	ID                                                string
}
