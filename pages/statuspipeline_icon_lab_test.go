//go:build !js || !wasm

package pages

import (
	"context"
	"go/parser"
	"go/token"
	"reflect"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func TestStatusPipelineAndIconLabSnippetsAndReference(t *testing.T) {
	for _, tc := range []struct {
		name string
		make func() *lab
		ref  []refRow
		want []string
	}{
		{"pipeline", statusPipelineLab, statusPipelineRef(), []string{"Label", "Summary", "Stages", "Layout", "OnAction"}},
		{"icon", iconLab, iconRef(), []string{"Name", "Label", "Decorative", "MirrorRTL"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := tc.make()
			for _, p := range l.params {
				if p.kind == pFlag {
					p.on.Set(true)
				}
			}
			code := l.code(rx.Untracked(), l)
			if _, err := parser.ParseFile(token.NewFileSet(), "", "package p\nfunc _() {\n"+code+"\n}", 0); err != nil {
				t.Fatalf("generated code does not parse: %v\n%s", err, code)
			}
			for _, field := range tc.want {
				if !containsOption(tc.ref, field) {
					t.Errorf("reference rows omit %s", field)
				}
			}
		})
	}
}

func TestStatusPipelineAndIconLabPreviews(t *testing.T) {
	for _, tc := range []struct {
		name string
		make func() *lab
		want []string
	}{
		{"pipeline", statusPipelineLab, []string{"This device", "Ready", "Transport", "Offline", "Remote service", "Unknown", "Retry connection"}},
		{"icon", iconLab, []string{"Save changes", "Navigate"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := tc.make()
			bundle := i18n.NewBundle("en")
			bundle.AddMessages("en", Catalog("en"))
			dom := testkit.Mount(t, func(ctx context.Context) h.Node { return l.preview(i18n.WithBundle(ctx, bundle), l) })
			for _, text := range tc.want {
				if !strings.Contains(dom.Text(), text) {
					t.Errorf("preview text %q missing from %q", text, dom.Text())
				}
			}
		})
	}
	l := iconLab()
	dom := testkit.Mount(t, func(ctx context.Context) h.Node { return l.preview(ctx, l) })
	buttons := dom.QueryAll("button")
	if len(buttons) < 2 {
		t.Fatalf("got %d buttons in Icon preview, want labeled and icon-only actions", len(buttons))
	}
	if label, _ := buttons[1].Attr("aria-label"); label != "Open search" {
		t.Errorf("got icon-only action label %q, want Open search", label)
	}
	if labels := dom.QueryAll(`[role="img"]`); len(labels) != 1 {
		t.Errorf("got %d named symbols in Icon preview, want one named back arrow", len(labels))
	}
}

func TestStatusPipelineAndIconOptionFieldsAreReferenced(t *testing.T) {
	for _, tc := range []struct {
		name string
		typ  reflect.Type
		ref  []refRow
	}{
		{"StatusPipelineOpts", reflect.TypeOf(widgets.StatusPipelineOpts{}), statusPipelineRef()},
		{"IconOpts", reflect.TypeOf(widgets.IconOpts{}), iconRef()},
	} {
		for i := 0; i < tc.typ.NumField(); i++ {
			field := tc.typ.Field(i)
			if field.Anonymous {
				continue
			}
			if !containsOption(tc.ref, field.Name) {
				t.Errorf("%s reference omits option %s", tc.name, field.Name)
			}
		}
	}
}
