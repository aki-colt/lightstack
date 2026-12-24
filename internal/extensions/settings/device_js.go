package settings

import (
	"errors"
	"syscall/js"
)

func read(key string) (value string) {
	// Accessing localStorage itself can throw when storage is disabled.
	defer func() {
		if recover() != nil {
			value = ""
		}
	}()
	return js.Global().Get("Reflect").Call("get", js.Global(), "localStorage").Call("getItem", key).String()
}

func write(key, value string) (err error) {
	defer func() {
		if recover() != nil {
			err = errors.New("browser preferences unavailable")
		}
	}()
	js.Global().Get("Reflect").Call("get", js.Global(), "localStorage").Call("setItem", key, value)
	return nil
}
