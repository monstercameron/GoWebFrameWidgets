//go:build !js || !wasm

package kit

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func TestIssue325SegmentedUsesFlexCentering(t *testing.T) {
	sheet := segBtn(cGroupBtn.Sheet())
	var decl string
	for _, entry := range sheet.StyleEntries() {
		decl += entry.CSS
	}
	for _, want := range []string{"display:inline-flex", "align-items:center", "justify-content:center"} {
		if !strings.Contains(strings.ReplaceAll(decl, " ", ""), want) {
			t.Errorf("segBtn CSS missing %q: %s", want, decl)
		}
	}
}

func TestIssue329ButtonExternalAndNewTabHint(t *testing.T) {
	t.Run("External shorthand sets blank target, rel, and spoken hint", func(t *testing.T) {
		dom := testkit.Mount(t, func(ctx context.Context) h.Node {
			return Button(ctx, ButtonOpts{Label: Lit("Docs"), Href: "https://example.com", External: true})
		})
		a := dom.QueryAll("a")[0]
		if got := attrOf(t, a, "target"); got != "_blank" {
			t.Errorf("target got %q, want _blank", got)
		}
		if got := attrOf(t, a, "rel"); got != "noopener noreferrer" {
			t.Errorf("rel got %q, want noopener noreferrer", got)
		}
		if got := a.Text(); !strings.Contains(got, "opens in a new tab") {
			t.Errorf("text got %q, want new-tab hint", got)
		}
	})

	t.Run("Target _self omits rel and new-tab hint", func(t *testing.T) {
		dom := testkit.Mount(t, func(ctx context.Context) h.Node {
			return Button(ctx, ButtonOpts{Label: Lit("Docs"), Href: "https://example.com", Target: "_self"})
		})
		a := dom.QueryAll("a")[0]
		if _, ok := a.Attr("rel"); ok {
			t.Errorf("Target=_self unexpectedly set rel")
		}
		if strings.Contains(a.Text(), "opens in a new tab") {
			t.Errorf("Target=_self unexpectedly emitted new-tab hint: %q", a.Text())
		}
	})

	t.Run("HrefFn with Target _blank and AriaLabel wires aria-describedby hint", func(t *testing.T) {
		url := rx.New("https://example.com")
		dom := testkit.Mount(t, func(ctx context.Context) h.Node {
			return Button(ctx, ButtonOpts{
				Common: Common{AriaLabel: Lit("Open docs")},
				Label:  Lit("Docs"),
				HrefFn: url.Get,
				Target: "_BLANK",
			})
		})
		a := dom.QueryAll("a")[0]
		if got := attrOf(t, a, "rel"); got != "noopener noreferrer" {
			t.Errorf("rel got %q, want noopener noreferrer", got)
		}
		descID, ok := a.Attr("aria-describedby")
		if !ok || descID == "" {
			t.Fatalf("expected aria-describedby on AriaLabel _blank button")
		}
		hint := dom.QueryAll("#" + descID)
		if len(hint) != 1 || !strings.Contains(hint[0].Text(), "new tab") {
			t.Errorf("hint element #%s got %v", descID, hint)
		}
	})
}

func TestIssue330LinkLeadingAndTrailingSlots(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Link(ctx, LinkOpts{
			Label:    Lit("Spec"),
			Href:     "https://example.com/spec",
			External: true,
			NoMark:   true,
			Leading:  func(context.Context) h.Node { return h.Span(h.Attr("data-slot", "lead"), h.T("L")) },
			Trailing: func(context.Context) h.Node { return h.Span(h.Attr("data-slot", "trail"), h.T("T")) },
		})
	})
	a := dom.QueryAll("a")[0]
	if got := attrOf(t, a, "target"); got != "_blank" {
		t.Errorf("target got %q, want _blank", got)
	}
	if got := attrOf(t, a, "rel"); got != "noopener noreferrer" {
		t.Errorf("rel got %q, want noopener noreferrer", got)
	}
	if got := a.Text(); !strings.Contains(got, "opens in a new tab") {
		t.Errorf("expected spoken new-tab hint, got %q", got)
	}
	if strings.Contains(a.Text(), "\u2197") {
		t.Errorf("NoMark=true should suppress default arrow, got %q", a.Text())
	}
	lead := dom.QueryAll(`[data-slot="lead"]`)
	trail := dom.QueryAll(`[data-slot="trail"]`)
	if len(lead) != 1 || len(trail) != 1 {
		t.Fatalf("got lead=%d trail=%d, want 1 each", len(lead), len(trail))
	}
	// Disabled/passive branch keeps slots too.
	domDis := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Link(ctx, LinkOpts{
			Common:   Common{Disabled: func(*rx.Track) bool { return true }},
			Label:    Lit("Spec"),
			Href:     "https://example.com/spec",
			Leading:  func(context.Context) h.Node { return h.Span(h.Attr("data-slot", "lead"), h.T("L")) },
			Trailing: func(context.Context) h.Node { return h.Span(h.Attr("data-slot", "trail"), h.T("T")) },
		})
	})
	if len(domDis.QueryAll(`[data-slot="lead"]`)) != 1 || len(domDis.QueryAll(`[data-slot="trail"]`)) != 1 {
		t.Errorf("passive link missing Leading/Trailing slots")
	}
}
