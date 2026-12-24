package main

import (
	"slices"
	"testing"
)

func TestImportChoices(t *testing.T) {
	if !slices.Equal(folderNames(" 星光 , 小说，生活 , "), []string{"星光", "小说", "生活"}) {
		t.Fatal("folder names")
	}
	if title, action := mediaAction("image"); title != "单图" || action != "查看" {
		t.Fatal(title, action)
	}
	if _, ok := parseYear("abcd"); ok {
		t.Fatal("invalid year")
	}
	if year, ok := parseYear(" 2026 "); !ok || year != 2026 {
		t.Fatal("year")
	}
}
