//go:build !js

package main

import "github.com/egoist/mygo"

func openCatalogLink(address string) error { return mygo.Shell.OpenExternal(address) }
