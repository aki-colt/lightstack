package locale

import (
	"regexp"
	"slices"
	"testing"
)

func TestCatalogs(t *testing.T) {
	if len(Languages()) < 2 {
		t.Fatal("missing languages")
	}
	format := regexp.MustCompile("%[0-9.+-]*[sdvwf]")
	for tag, dict := range catalogs {
		if len(dict) != len(catalogs[Default]) {
			t.Errorf("%s: extra or missing messages", tag)
		}
		for key, source := range catalogs[Default] {
			target := dict[key]
			if target == "" || !slices.Equal(format.FindAllString(source, -1), format.FindAllString(target, -1)) {
				t.Errorf("%s: invalid %q", tag, key)
			}
		}
	}
	defer Select(Default)
	if !Select("en") || Text("nav.collections") != "Collections" {
		t.Fatal("English")
	}
	if Select("unknown") || Text("nav.collections") != "Collections" {
		t.Fatal("invalid language")
	}
	if !Select("zh-CN") || Text("nav.collections") != "收藏夹" {
		t.Fatal("Chinese")
	}
}
