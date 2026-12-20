//go:build !js || !wasm

package pages

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func TestVirtualListLab(t *testing.T) {
	l := virtualListLab()
	b := i18n.NewBundle("en")
	for _, locale := range []string{"en", "es", "ar"} {
		b.AddMessages(locale, widgets.Catalog(locale))
	}
	mux := router.New()
	var changeLocale func(string)
	mux.Handle("/", func(ctx context.Context, _ *router.Context) h.Node {
		changeLocale = func(locale string) { i18n.SetLocale(ctx, locale) }
		return l.preview(ctx, l)
	})
	a := app.New(mux, app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en", "es", "ar"}, Bundle: b}))
	dom := testkit.RoundTripHydrate(t, a, "/")
	if got := len(dom.QueryAll("[role=option]")); got != 9 {
		t.Fatalf("preview got %d options, want 9", got)
	}
	box := dom.ByRole("listbox")
	if id, _ := box.Attr("id"); id != "demo-virtuallist" {
		t.Errorf("preview ID = %q, want demo-virtuallist", id)
	}
	box.KeyDown("End")
	box.KeyDown("Enter")
	for _, event := range []string{`OnSelect("10000")`, `OnActivate("10000")`} {
		if !strings.Contains(l.log.Peek(), event) {
			t.Errorf("log = %q, want %q", l.log.Peek(), event)
		}
	}
	for _, locale := range []string{"en", "es", "ar"} {
		changeLocale(locale)
		dom.Flush()
		msg := widgets.Catalog(locale)
		if got, _ := box.Attr("aria-label"); got != msg["wg.pagination"] {
			t.Errorf("%s label = %q, want %q", locale, got, msg["wg.pagination"])
		}
		want := strings.ReplaceAll(msg["wg.page"], "{n}", "10000")
		if got := dom.QueryAll("[aria-posinset=10000]")[0].Text(); !strings.Contains(got, want) {
			t.Errorf("%s row = %q, want %q", locale, got, want)
		}
	}
	l.byKey["rows"].str.Set("3")
	l.byKey["overscan"].str.Set("1")
	l.byKey["items"].str.Set("100")
	l.byKey["selected"].str.Set("3")
	code := checkCode(t, l, "small window")
	for _, want := range []string{"make([]widgets.ListItem, 100)", "Rows: 3,", "Overscan: 1,", `Selected: rx.New("3")`, "return it.ID"} {
		if !strings.Contains(code, want) {
			t.Errorf("generated code = %q, want %q", code, want)
		}
	}
}
