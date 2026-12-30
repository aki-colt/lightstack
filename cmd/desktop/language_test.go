package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/aki-colt/lightstack/internal/locale"
	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/egoist/mygo/ui"
)

func messageSources(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Type().IsRegular() && strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			files = append(files, path)
		}
		return nil
	})
	return files, err
}

// Include source files for other targets so a missing key fails even when
// only the host platform is tested.
func TestMessageReferences(t *testing.T) {
	for _, root := range []string{".", "../../internal/client"} {
		files, err := messageSources(root)
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			tree, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			ast.Inspect(tree, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				target := ast.Expr(nil)
				switch fn := call.Fun.(type) {
				case *ast.Ident:
					if fn.Name == "tr" {
						target = call.Args[0]
					}
				case *ast.SelectorExpr:
					if name, ok := fn.X.(*ast.Ident); ok && name.Name == "locale" {
						switch fn.Sel.Name {
						case "Text", "Error":
							target = call.Args[0]
						case "Builtin":
							target = call.Args[1]
						}
					}
				}
				if lit, ok := target.(*ast.BasicLit); ok {
					key, _ := strconv.Unquote(lit.Value)
					if locale.Text(key) == key {
						t.Errorf("%s: %s", file, key)
					}
				}
				return true
			})
		}
	}
}

func TestEnglishFamilyNavigation(t *testing.T) {
	defer locale.Select(locale.Current())
	locale.Select("en")
	b := &collectionViewTest{snapshot: wire.Reply{Account: "amy", Family: &wire.Family{Owner: "amy", Members: []string{"amy", "ben"}}, Collections: &wire.Collections{Folders: []wire.CollectionFolder{{ID: "one", Name: "设置", Parents: []string{""}}}}}}
	x := &screen{api: b, instance: t.TempDir()}
	win := ui.NewTester(x.view, 390, 844)
	defer win.Close()
	wait, click := viewActions(t, x, win)
	click("Collections")
	wait("Family collections")
	wait("设置")
	click("Settings")
	wait("Language")
	wait("Interface")
	wait("Collection settings")
}

func TestMessageSourcesIncludeNestedPlatforms(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "internal", "example")
	if err := os.MkdirAll(sub, 0700); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"view_js.go", "view_native.go", "view_test.go", "notes.md"} {
		if err := os.WriteFile(filepath.Join(sub, file), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := messageSources(root)
	if err != nil || !slices.Equal(got, []string{filepath.Join(sub, "view_js.go"), filepath.Join(sub, "view_native.go")}) {
		t.Fatal(got, err)
	}
}
