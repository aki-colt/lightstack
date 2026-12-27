package wire

type Invitation struct {
	ID, From, To string
}

type Family struct {
	Owner              string
	Members            []string
	Incoming, Outgoing []Invitation
}

type FamilyMark struct {
	Author string
	Mark   Bookmark
}
