package main

import (
	"github.com/aki-colt/lightstack/internal/wire"
	"slices"
)

func favoriteDrop(edge wire.Membership, target string, available []string) wire.CollectionEdit {
	if target == "" || edge.ID == "" || target == membershipKey(edge) || !slices.Contains(available, target) {
		return wire.CollectionEdit{}
	}
	return wire.CollectionEdit{Action: "linkItem", Edge: edge.ID, Destination: target}
}
