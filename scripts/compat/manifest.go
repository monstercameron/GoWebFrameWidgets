// Command manifest compares the public Go API and design-token names in two
// source trees. It intentionally uses only the standard library so release
// checks do not add dependencies to the widget module.
package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	base := flag.String("base", "", "released source tree")
	head := flag.String("head", ".", "proposed source tree")
	migration := flag.String("migration", "", "migration note file")
	packages := flag.String("packages", "kit,widgets,charts,ds", "comma-separated public package directories")
	flag.Parse()
	if *base == "" {
		fail("-base is required")
	}
	owned := map[string]bool{}
	for _, p := range strings.Split(*packages, ",") {
		owned[strings.TrimSpace(p)] = true
	}
	a, err := readManifest(*base, owned)
	if err != nil {
		fail("read base manifest: %v", err)
	}
	b, err := readManifest(*head, owned)
	if err != nil {
		fail("read head manifest: %v", err)
	}
	notes := map[string]bool{}
	if *migration != "" {
		data, err := os.ReadFile(*migration)
		if err != nil {
			fail("read migration notes: %v", err)
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(strings.TrimPrefix(line, "-"))
			if line != "" && !strings.HasPrefix(line, "#") {
				notes[line] = true
			}
		}
	}
	changes, breaking := diff(a, b, notes)
	for _, change := range changes {
		fmt.Println(change)
	}
	if len(breaking) > 0 {
		os.Exit(1)
	}
}

func diff(a, b map[string]string, notes map[string]bool) ([]string, []string) {
	var changes, breaking []string
	for key, old := range a {
		if cur, ok := b[key]; !ok || cur != old {
			if !notes[key] {
				changes = append(changes, key+" (missing migration note)")
				breaking = append(breaking, key)
			} else {
				changes = append(changes, key+" (documented)")
			}
		}
	}
	for key := range b {
		if _, ok := a[key]; !ok {
			changes = append(changes, key+" (added)")
		}
	}
	sort.Strings(changes)
	sort.Strings(breaking)
	return changes, breaking
}

func readManifest(root string, owned map[string]bool) (map[string]string, error) {
	out := make(map[string]string)
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if path != root && (entry.Name() == ".git" || entry.Name() == "node_modules" || entry.Name() == "vendor") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if !owned[filepath.ToSlash(strings.Split(filepath.ToSlash(rel), "/")[0])] {
			return nil
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			return err
		}
		pkg := filepath.ToSlash(filepath.Dir(rel))
		if pkg == "." {
			pkg = ""
		}
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gen.Specs {
				var name string
				switch x := spec.(type) {
				case *ast.TypeSpec:
					name = x.Name.Name
				case *ast.ValueSpec:
					for i, n := range x.Names {
						if !ast.IsExported(n.Name) {
							continue
						}
						var text strings.Builder
						if x.Type != nil {
							if err := printer.Fprint(&text, fset, x.Type); err != nil {
								return err
							}
						}
						if i < len(x.Values) {
							if err := printer.Fprint(&text, fset, x.Values[i]); err != nil {
								return err
							}
						}
						out["api:"+pkg+"."+n.Name] = text.String()
					}
				}
				if name == "" || !ast.IsExported(name) {
					continue
				}
				var text strings.Builder
				if err := printer.Fprint(&text, fset, spec); err != nil {
					return err
				}
				out["api:"+pkg+"."+name] = text.String()
				if ts, ok := spec.(*ast.TypeSpec); ok {
					if st, ok := ts.Type.(*ast.StructType); ok {
						comparable := true
						for _, field := range st.Fields.List {
							if !isComparableType(field.Type) {
								comparable = false
							}
							for _, ident := range field.Names {
								if ast.IsExported(ident.Name) {
									var t strings.Builder
									if err := printer.Fprint(&t, fset, field.Type); err != nil {
										return err
									}
									out["field:"+pkg+"."+name+"."+ident.Name] = t.String()
								}
							}
						}
						out["comparable:"+pkg+"."+name] = fmt.Sprint(comparable)
					}
				}
			}
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || !ast.IsExported(fn.Name.Name) {
				continue
			}
			var text strings.Builder
			if err := printer.Fprint(&text, fset, fn.Type); err != nil {
				return err
			}
			name := fn.Name.Name
			if fn.Recv != nil {
				var recv strings.Builder
				if err := printer.Fprint(&recv, fset, fn.Recv.List[0].Type); err != nil {
					return err
				}
				name = recv.String() + "." + name
			}
			out["api:"+pkg+"."+name] = text.String()
		}
		if strings.HasPrefix(filepath.Base(rel), "tables") && pkg == "ds" {
			for _, decl := range file.Decls {
				gen, ok := decl.(*ast.GenDecl)
				if !ok {
					continue
				}
				for _, spec := range gen.Specs {
					v, ok := spec.(*ast.ValueSpec)
					if !ok {
						continue
					}
					for i, ident := range v.Names {
						if !strings.HasSuffix(ident.Name, "Table") {
							continue
						}
						if i >= len(v.Values) {
							continue
						}
						lit, ok := v.Values[i].(*ast.BasicLit)
						if !ok {
							continue
						}
						value, err := strconvUnquote(lit.Value)
						if err != nil {
							return err
						}
						for _, line := range strings.Split(value, "\n") {
							if at := strings.IndexByte(line, '|'); at > 0 {
								key := "token:" + line[:at]
								if ident.Name != "themedTable" && ident.Name != "fixedTable" {
									key = "token:" + ident.Name + ":" + line[:at]
								}
								out[key] = line[at+1:]
							}
						}
					}
				}
			}
		}
		return nil
	})
	return out, err
}

func isComparableType(expr ast.Expr) bool {
	switch typ := expr.(type) {
	case *ast.ArrayType:
		if typ.Len == nil {
			return false
		}
		return isComparableType(typ.Elt)
	case *ast.MapType, *ast.FuncType:
		return false
	case *ast.StructType:
		for _, field := range typ.Fields.List {
			if !isComparableType(field.Type) {
				return false
			}
		}
		return true
	case *ast.ParenExpr:
		return isComparableType(typ.X)
	case *ast.Ident:
		return true
	case *ast.SelectorExpr, *ast.StarExpr, *ast.InterfaceType, *ast.ChanType:
		return true
	case *ast.IndexExpr:
		return isComparableType(typ.X)
	case *ast.IndexListExpr:
		return isComparableType(typ.X)
	default:
		return true
	}
}

func strconvUnquote(s string) (string, error) {
	if strings.HasPrefix(s, "`") && strings.HasSuffix(s, "`") {
		return s[1 : len(s)-1], nil
	}
	return "", fmt.Errorf("expected raw string, got %q", s)
}

func fail(format string, args ...any) { fmt.Fprintf(os.Stderr, format+"\n", args...); os.Exit(2) }
