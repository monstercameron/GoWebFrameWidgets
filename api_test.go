package assets_test

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// slotType is the type of every field that holds nodes.
const slotType = "func(context.Context) h.Node"

// slotNames are named for the place the node takes in the widget.
var slotNames = map[string]bool{"Header": true, "Body": true, "Footer": true, "Side": true, "Media": true, "Trailing": true}

// TestPublicOptionsFollowTheAPIRules parses the three component packages and
// checks the naming rules of AGENTS.md ("API rules"): a slot holds a builder,
// a set of buttons is []Action, and a struct has one link field.
func TestPublicOptionsFollowTheAPIRules(t *testing.T) {
	for _, dir := range []string{"kit", "widgets", "charts"} {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, path := range files {
			if strings.HasSuffix(path, "_test.go") {
				continue
			}
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			ast.Inspect(f, func(n ast.Node) bool {
				spec, ok := n.(*ast.TypeSpec)
				if !ok || !spec.Name.IsExported() {
					return true
				}
				st, ok := spec.Type.(*ast.StructType)
				if !ok {
					return true
				}
				names := map[string]bool{}
				for _, field := range st.Fields.List {
					var typ bytes.Buffer
					if err := printer.Fprint(&typ, fset, field.Type); err != nil {
						t.Fatal(err)
					}
					for _, name := range field.Names {
						if !name.IsExported() {
							continue
						}
						names[name.Name] = true
						where := dir + "." + spec.Name.Name + "." + name.Name
						switch got := typ.String(); {
						case slotNames[name.Name] && got != slotType:
							t.Errorf("%s is %s, want %s: a slot holds a builder", where, got, slotType)
						case (name.Name == "Actions" || name.Name == "HeaderActions") && got != "[]Action":
							t.Errorf("%s is %s, want []Action: buttons go in Actions, a node in Trailing", where, got)
						}
					}
				}
				if names["Route"] && names["Href"] {
					t.Errorf("%s.%s has both Route and Href: a link has one field, Href", dir, spec.Name.Name)
				}
				return true
			})
		}
	}
}
