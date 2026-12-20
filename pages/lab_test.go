package pages

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/rx"
)

func checkCode(t *testing.T, l *lab, state string) string {
	t.Helper()
	code := l.code(rx.Untracked(), l)
	src := "package p\nfunc _() {\n" + code + "\n}\n"
	file, err := parser.ParseFile(token.NewFileSet(), "", src, 0)
	if err != nil {
		t.Errorf("%s with %s: generated code does not parse: %v\n%s", l.id, state, err, code)
		return code
	}
	// Parsing succeeds even if a struct literal sets the same option twice.
	ast.Inspect(file, func(node ast.Node) bool {
		lit, ok := node.(*ast.CompositeLit)
		if !ok {
			return true
		}
		seen := make(map[string]bool)
		for _, elt := range lit.Elts {
			pair, ok := elt.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			if key, ok := pair.Key.(*ast.Ident); ok {
				if seen[key.Name] {
					t.Errorf("%s with %s: duplicate %s in generated code", l.id, state, key.Name)
				}
				seen[key.Name] = true
			}
		}
		return true
	})
	return code
}

func TestLabConstructorsMatchGeneratedCalls(t *testing.T) {
	for _, family := range []struct {
		labs []*lab
		ctor func(*lab) string
	}{{controlLabs(), constructor}, {widgetLabs(), widgetCtor}, {chartLabs(), chartCtor}} {
		for _, l := range family.labs {
			ctor := family.ctor(l)
			if code := l.code(rx.Untracked(), l); !strings.Contains(code, ctor+"(ctx,") {
				t.Errorf("%s header names %q, generated code uses %s", l.id, ctor, code)
			}
		}
	}
}

func TestLabsDemonstrateEvents(t *testing.T) {
	for _, l := range append(controlLabs(), widgetLabs()...) {
		t.Run(l.id, func(t *testing.T) {
			if len(l.byKey) != len(l.params) {
				t.Fatal("two parameters share a key")
			}
			defaults := checkCode(t, l, "defaults")

			events := 0
			for _, p := range l.params {
				if p.group == "events" || p.group == "rawevents" {
					events++
				}
				if p.kind == pFlag {
					p.on.Set(true)
				}
			}
			if events == 0 {
				t.Fatal("no event demo")
			}
			code := checkCode(t, l, "every switch on")
			for _, p := range l.params {
				// The button's long press also needs a duration.
				if p.group != "events" || p.key == "onLongPress" {
					continue
				}
				want := p.label + ":"
				if l.id == "rating" && p.key == "onChange" {
					if !strings.Contains(defaults, "OnChange: func(stars int)") || strings.Contains(defaults, "OnFractionalChange:") {
						t.Errorf("integer rating needs only the integer change handler:\n%s", defaults)
					}
					if strings.Contains(code, "OnChange:") || strings.Contains(code, "Value: stars") {
						t.Errorf("fractional rating includes integer state or callback:\n%s", code)
					}
					want = "OnFractionalChange: func(score float64)"
				}
				if p.key == "onValue" {
					want = "rx.WatchSync"
				}
				if !strings.Contains(code, want) {
					t.Errorf("code lacks %s\n%s", want, code)
				}
			}
			if l.id != "button" && !strings.Contains(code, "Attrs: []h.Item{") {
				t.Errorf("code lacks the browser events\n%s", code)
			}

			for _, p := range l.params {
				switch p.kind {
				case pChoice:
					def := p.str.Peek()
					for _, o := range p.opts {
						p.str.Set(o.Value)
						checkCode(t, l, p.key+"="+o.Value)
					}
					p.str.Set(def)
				case pText:
					def := p.str.Peek()
					p.str.Set(`a // "b" } )`)
					checkCode(t, l, p.key+" holding punctuation")
					p.str.Set(def)
				}
			}

			ctx, owner := rx.NewRootContext(context.Background())
			defer owner.Dispose()
			l.preview(ctx, l)
		})
	}
}
