//go:build !js || !wasm

package kit

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func TestButtonNamedFormActionAndSlots(t *testing.T) {
	submits := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Form(h.ID("pay"), h.OnSubmit(func(h.Event) { submits++ }),
			Button(ctx, ButtonOpts{Label: Lit("Save"), Type: TypeSubmit, Name: "intent", Value: "save", Form: "pay",
				Leading:  func(context.Context) h.Node { return h.Span(h.T("L")) },
				Trailing: func(context.Context) h.Node { return h.Span(h.T("T")) }, Align: ButtonAlignStart}),
		)
	})
	button := dom.QueryAll("button")[0]
	for name, want := range map[string]string{"type": "submit", "name": "intent", "value": "save", "form": "pay", "data-content-align": "start"} {
		if got := attrOf(t, button, name); got != want {
			t.Errorf("got %s=%q, want %q", name, got, want)
		}
	}
	if got := button.Text(); got != "LSaveT" {
		t.Errorf("got content %q, want leading, label and trailing content", got)
	}
	button.Click()
	if submits != 1 {
		t.Errorf("got %d form submissions after one submit button activation, want 1", submits)
	}
}

func TestButtonDisabledNamedSubmitDoesNotActivate(t *testing.T) {
	disabled := rx.New(true)
	clicked := false
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Button(ctx, ButtonOpts{Common: Common{Disabled: func(t *rx.Track) bool { return disabled.Get(t) }},
			Label: Lit("Save"), Type: TypeSubmit, Name: "intent", Value: "save", OnClick: func() { clicked = true }})
	})
	button := dom.QueryAll("button")[0]
	if _, ok := button.Attr("disabled"); !ok {
		t.Error("disabled submit button has no disabled attribute")
	}
	button.Click()
	if clicked {
		t.Error("disabled submit button activated its click handler")
	}
}

func TestButtonBusyKeepsIndependentTrailingSlot(t *testing.T) {
	busy := rx.New(false)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Button(ctx, ButtonOpts{Label: Lit("Export"), Leading: func(context.Context) h.Node { return h.Span(h.T("L")) },
			Trailing: func(context.Context) h.Node { return h.Span(h.T("T")) }, Busy: func(t *rx.Track) bool { return busy.Get(t) },
			BusyLabel: Lit("Exporting"), Spinner: SpinnerRing})
	})
	button := dom.QueryAll("button")[0]
	if got := button.Text(); got != "LExportT" {
		t.Fatalf("got idle button content %q, want leading icon, label and trailing slot", got)
	}
	busy.Set(true)
	button = dom.QueryAll("button")[0]
	if got := button.Text(); got != "ExportingT" {
		t.Errorf("got busy button content %q, want spinner, busy label and one trailing slot", got)
	}
	if _, ok := button.Attr("aria-busy"); !ok {
		t.Error("busy button has no aria-busy attribute")
	}
	busy.Set(false)
	button = dom.QueryAll("button")[0]
	if got := button.Text(); got != "LExportT" {
		t.Errorf("got restored button content %q, want leading icon, label and trailing slot", got)
	}
}

func TestButtonDisabledLinkDropsHref(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Button(ctx, ButtonOpts{Common: Common{Disabled: func(*rx.Track) bool { return true }},
			Label: Lit("Open report"), Href: "/reports/annual"})
	})
	link := dom.QueryAll("a")[0]
	if _, ok := link.Attr("href"); ok {
		t.Error("disabled link retained an href")
	}
	if got := attrOf(t, link, "aria-disabled"); got != "true" {
		t.Errorf("got aria-disabled %q, want true", got)
	}
	link.Click()
}
