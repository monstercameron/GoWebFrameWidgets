package pages

import (
	"context"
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
	if _, err := parser.ParseFile(token.NewFileSet(), "", src, 0); err != nil {
		t.Errorf("%s with %s: generated code does not parse: %v\n%s", l.id, state, err, code)
	}
	return code
}

func TestLabsDemonstrateEvents(t *testing.T) {
	for _, l := range append(controlLabs(), widgetLabs()...) {
		t.Run(l.id, func(t *testing.T) {
			if len(l.byKey) != len(l.params) {
				t.Fatal("two parameters share a key")
			}
			checkCode(t, l, "defaults")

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
