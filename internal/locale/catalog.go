// Package locale provides immutable catalogs shared by the client and Web shell.
package locale

import (
	"embed"
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"sync/atomic"
)

const Default = "zh-CN"

//go:embed messages/*.json
var messages embed.FS

var catalogs = load()
var current atomic.Pointer[string]

func load() map[string]map[string]string {
	files, err := messages.ReadDir("messages")
	if err != nil {
		panic(err)
	}
	all := map[string]map[string]string{}
	for _, f := range files {
		b, err := messages.ReadFile("messages/" + f.Name())
		if err != nil {
			panic(err)
		}
		var entries map[string]string
		if err = json.Unmarshal(b, &entries); err != nil {
			panic(err)
		}
		all[strings.TrimSuffix(f.Name(), ".json")] = entries
	}
	return all
}

func Languages() []string    { return slices.Sorted(maps.Keys(catalogs)) }
func Name(tag string) string { return catalogs[tag]["language.name"] }
func Select(tag string) bool {
	if catalogs[tag] == nil {
		return false
	}
	current.Store(&tag)
	return true
}
func Current() string {
	if v := current.Load(); v != nil {
		return *v
	}
	return Default
}
func Text(key string) string {
	if v := catalogs[Current()][key]; v != "" {
		return v
	}
	if v := catalogs[Default][key]; v != "" {
		return v
	}
	return key
}

// Error keeps sentinel identities stable across language switches.
type Error string

func (e Error) Error() string { return Text(string(e)) }

// Shell returns only startup messages, independent of the server's locale.
func Shell() map[string]map[string]string {
	out := map[string]map[string]string{}
	for tag, dict := range catalogs {
		out[tag] = map[string]string{}
		for key, v := range dict {
			if strings.HasPrefix(key, "shell.") {
				out[tag][key] = v
			}
		}
	}
	return out
}

// Builtin translates only a bundled extension's original label. Custom titles
// and user-authored data must retain their exact spelling.
func Builtin(value, key string) string {
	if value == catalogs[Default][key] {
		return Text(key)
	}
	return value
}
