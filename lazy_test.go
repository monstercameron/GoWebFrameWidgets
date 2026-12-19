package assets_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// sheetBuilders are the calls that compile a style sheet.
var sheetBuilders = map[string]bool{"SX": true, "Style": true, "csx": true, "tcsx": true, "bsx": true, "sized": true, "SizedSheet": true}

// TestComponentSheetsAreLazy keeps component styles out of start-up code. A
// package variable set by ds.SX or css.Style is compiled when the program
// starts and is always linked; a ds.Lazy variable costs nothing until its
// component renders, so an application pays only for what it uses.
func TestComponentSheetsAreLazy(t *testing.T) {
	for _, dir := range []string{"kit", "widgets", "charts"} {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, path := range files {
			if strings.HasSuffix(path, "_test.go") {
				continue
			}
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, path, src, 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range f.Decls {
				gd, ok := d.(*ast.GenDecl)
				if !ok || gd.Tok != token.VAR {
					continue
				}
				for _, s := range gd.Specs {
					for i, v := range s.(*ast.ValueSpec).Values {
						call, ok := v.(*ast.CallExpr)
						if !ok {
							continue
						}
						name := ""
						switch fn := call.Fun.(type) {
						case *ast.Ident:
							name = fn.Name
						case *ast.SelectorExpr:
							name = fn.Sel.Name
						}
						if sheetBuilders[name] && !s.(*ast.ValueSpec).Names[i].IsExported() {
							t.Errorf("%s: %s is built at start-up; declare it as ds.Lazy{Build: func() css.Sheet { return ... }} and use .Sheet()",
								fset.Position(v.Pos()), s.(*ast.ValueSpec).Names[i].Name)
						}
					}
				}
			}
		}
	}
}
