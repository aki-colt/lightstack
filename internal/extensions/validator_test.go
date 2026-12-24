package extensions

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func extensionDirectory(t *testing.T, files map[string][]byte) string {
	t.Helper()
	dir := t.TempDir()
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestValidateProfiles(t *testing.T) {
	// An unreachable instruction traps if called, but is statically valid.
	trap := module(0)
	for _, tc := range []struct {
		name  string
		files map[string][]byte
		want  []string
	}{
		{"collection", map[string][]byte{"manifest.json": builtin}, []string{"manifest.json", "1.0.0", "page.list", "menu.membership", "command.unlinkWork"}},
		{"catalog", map[string][]byte{"discovery.json": discovery}, []string{"discovery.json", "1.0.0", "page.catalog"}},
		{"theme", map[string][]byte{"theme.json": themeExample}, []string{"theme.json", "1.0.0", "theme.palette"}},
		{"static only", map[string][]byte{
			"manifest.json": logicManifest(trap), "logic.wasm": trap, "discovery.json": discovery, "theme.json": themeExample, "rollback": nil,
		}, []string{"1.1.0", "logic.wasm", "ABI 1", "SHA-256", "page.catalog", "theme.palette", "rollback"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := extensionDirectory(t, tc.files)
			report, err := ValidateDirectory(dir)
			if err != nil {
				t.Fatal(err)
			}
			for _, w := range tc.want {
				if !strings.Contains(report, w) {
					t.Errorf("missing %s in %q", w, report)
				}
			}
			names, err := os.ReadDir(dir)
			if err != nil || len(names) != len(tc.files) {
				t.Fatal("validation created or removed files")
			}
			for name, want := range tc.files {
				b, e := os.ReadFile(filepath.Join(dir, name))
				if e != nil || !bytes.Equal(b, want) {
					t.Fatalf("file changed: %s", name)
				}
			}
		})
	}
}

func TestValidateRejectsInvalidInput(t *testing.T) {
	valid := module(32, 0)
	malformed := module(0xff)
	replace := func(b []byte, from, to string) []byte { return bytes.Replace(b, []byte(from), []byte(to), 1) }
	for _, tc := range []struct {
		name  string
		files map[string][]byte
		want  string
	}{
		{"no package", nil, "manifest.json"},
		{"marker only", map[string][]byte{"rollback": nil}, "manifest.json"},
		{"orphan", map[string][]byte{"logic.wasm": valid, "theme.json": themeExample}, "logic.wasm"},
		{"missing", map[string][]byte{"manifest.json": logicManifest(valid)}, "logic.wasm"},
		{"undeclared", map[string][]byte{"manifest.json": builtin, "logic.wasm": valid}, "logic.wasm"},
		{"digest", map[string][]byte{"manifest.json": logicManifest(valid), "logic.wasm": module(65, 0)}, "SHA-256"},
		{"ABI", map[string][]byte{"manifest.json": logicManifest([]byte("bad")), "logic.wasm": []byte("bad")}, "ABI"},
		{"opcode", map[string][]byte{"manifest.json": logicManifest(malformed), "logic.wasm": malformed}, "logic.wasm"},
		{"duplicate", map[string][]byte{"manifest.json": replace(builtin, "{", "{\"version\":\"1.2.0\",")}, "manifest.json"},
		{"reused version", map[string][]byte{"manifest.json": replace(builtin, "收藏整理", "Collections")}, "version"},
		{"older", map[string][]byte{"manifest.json": version("0.9.9")}, "version"},
		{"unapproved", map[string][]byte{"manifest.json": replace(version("1.2.0"), "memberships.readOwn", "files.read")}, "manifest.json"},
		{"catalog conflict", map[string][]byte{"discovery.json": replace(discovery, "发现", "Catalog")}, "version"},
		{"catalog title", map[string][]byte{"discovery.json": replace(discovery, "发现", "设置")}, "discovery.json"},
		{"theme contrast", map[string][]byte{"theme.json": replace(themeExample, "#814831", "#ffffff")}, "theme.json"},
		{"oversized", map[string][]byte{"theme.json": bytes.Repeat([]byte(" "), maxManifest+1)}, "theme.json"},
		{"empty", map[string][]byte{"manifest.json": builtin, "logic.wasm": nil}, "logic.wasm"},
		{"rollback cannot mask bad package", map[string][]byte{"theme.json": []byte("bad"), "rollback": nil}, "theme.json"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			report, err := ValidateDirectory(extensionDirectory(t, tc.files))
			if err == nil || !strings.Contains(err.Error(), tc.want) || report != "" {
				t.Fatalf("got %q, %v; want error containing %s", report, err, tc.want)
			}
		})
	}
}

func TestValidateFileBoundary(t *testing.T) {
	dir := t.TempDir()
	for _, path := range []string{"", filepath.Join(dir, "missing")} {
		if _, err := ValidateDirectory(path); err == nil {
			t.Fatal("invalid directory accepted")
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "manifest.json"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateDirectory(dir); err == nil || !strings.Contains(err.Error(), "manifest.json") {
		t.Fatal("directory accepted as file", err)
	}
}

func TestValidateRejectsLinks(t *testing.T) {
	target := extensionDirectory(t, map[string][]byte{"theme.json": themeExample})
	for _, name := range []string{"theme.json", ""} {
		dir := t.TempDir()
		link := filepath.Join(dir, "theme.json")
		if name == "" {
			dir = filepath.Join(dir, "root")
			link = dir
		}
		if err := os.Symlink(filepath.Join(target, name), link); err != nil {
			t.Skip(err)
		}
		if _, err := ValidateDirectory(dir); err == nil {
			t.Fatal("symbolic link accepted")
		}
	}
}
