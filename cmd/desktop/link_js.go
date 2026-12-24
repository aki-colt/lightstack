package main

import "syscall/js"

func openCatalogLink(address string) error {
	js.Global().Call("open", address, "_blank", "noopener,noreferrer")
	return nil
}
