package main

import (
	"strings"

	"github.com/aki-colt/lightstack/cmd/desktop/internal/shelf"
)

func (x *screen) shelfIndex() shelf.Index {
	if x.data.Collections == nil {
		return shelf.Index{}
	}
	return shelf.New(x.data.Collections.Folders)
}

func collectionNameError(value string) string {
	name := strings.TrimSpace(value)
	if name == "" || len(name) > 96 {
		return tr("collections.enterACollectionNameUpTo")
	}
	return ""
}
