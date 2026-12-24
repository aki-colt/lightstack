//go:build !js

package main

import (
	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/egoist/mygo/ui"
)

// Native windows do not have a document accessibility tree.
func readingStatus(wire.Item, *ui.Signal[int64], *ui.Signal[string]) {}
func playbackStatus(wire.Item, *ui.Signal[int64])                    {}
