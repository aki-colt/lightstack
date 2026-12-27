package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/aki-colt/lightstack/internal/locale"
	"github.com/aki-colt/lightstack/internal/wire"
	"github.com/egoist/mygo/ui"
)

// Include source files for other targets so a missing key fails even when
// only the host platform is tested.
func TestMessageReferences(t *testing.T) {
	for _, glob := range []string{"*.go", "../../internal/client/*.go"} {
		files, err := filepath.Glob(glob)
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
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
	wait("Display and collections")
}
