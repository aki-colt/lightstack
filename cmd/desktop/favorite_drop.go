package main

import (
	"slices"

	"github.com/aki-colt/lightstack/cmd/desktop/internal/shelf"
	"github.com/aki-colt/lightstack/internal/wire"
)

func favoriteDrop(edge wire.Membership, target string, available []string) wire.CollectionEdit {
	if target == "" || edge.ID == "" || target == shelf.MembershipKey(edge) || !slices.Contains(available, target) {
		return wire.CollectionEdit{}
	}
	return wire.CollectionEdit{Action: "linkItem", Edge: edge.ID, Destination: target}
}
