package settings

import (
	"errors"
	"github.com/aki-colt/lightstack/internal/locale"
	"slices"
)

const languageKey = "lightstack-language"

func Language() string { return read(languageKey) }

func SaveLanguage(tag string) error {
	if !slices.Contains(locale.Languages(), tag) {
		return errors.New("unknown language")
	}
	return write(languageKey, tag)
}
