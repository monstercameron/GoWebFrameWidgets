//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestIconNamedAndDecorativeSemantics(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(
			Icon(ctx, IconOpts{Name: IconArrowLeft, Label: kit.Lit("Go back"), MirrorRTL: true}),
			Icon(ctx, IconOpts{Name: IconRefresh, Decorative: true}),
		)
	})
	html := dom.HTML()
	svgs := dom.QueryAll("svg")
	if len(svgs) != 2 {
		t.Fatalf("got %d SVGs in %s, want two symbols", len(svgs), html)
	}
	if role, _ := svgs[0].Attr("role"); role != "img" {
		t.Errorf("got named symbol role %q, want img", role)
	}
	if label, _ := svgs[0].Attr("aria-label"); label != "Go back" {
		t.Errorf("got named symbol label %q, want Go back", label)
	}
	if hidden, _ := svgs[1].Attr("aria-hidden"); hidden != "true" {
		t.Fatalf("got %s, want one decorative SVG hidden from assistive technology", html)
	}
	if !strings.Contains(html, `data-icon="arrow-left"`) || !strings.Contains(html, `<path d="M19 12H5 M12 19l-7-7 7-7"`) {
		t.Fatalf("got %s, want a typed SVG path", html)
	}
}

func TestDedicatedIconBuilderChoosesItsOwnShape(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return ArrowLeftIcon(ctx, IconOpts{Common: kit.Common{Size: kit.SizeLg}, Name: IconCloud, Label: kit.Lit("Back"), MirrorRTL: true})
	})
	svg := dom.QueryAll("svg")[0]
	if name, _ := svg.Attr("data-icon"); name != string(IconArrowLeft) {
		t.Fatalf("got dedicated builder symbol %q, want %q", name, IconArrowLeft)
	}
	if size, _ := svg.Attr("data-size"); size != string(kit.SizeLg) {
		t.Errorf("got size %q, want inherited token size %q", size, kit.SizeLg)
	}
}

func TestIconZeroValueUsesSafeInformationSymbol(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node { return Icon(ctx, IconOpts{}) })
	if got := dom.QueryAll(`svg[data-icon="info"]`); len(got) != 1 {
		t.Fatalf("got %d fallback information symbols in %s, want one safe zero-value icon", len(got), dom.HTML())
	}
}

func TestIconCompositionKeepsActionNamesOnControls(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(
			kit.Button(ctx, kit.ButtonOpts{Label: kit.Lit("Save changes"), Leading: func(ctx context.Context) h.Node {
				return Icon(ctx, IconOpts{Name: IconCheck, Decorative: true})
			}}),
			kit.Button(ctx, kit.ButtonOpts{Label: kit.Lit("Open search"), IconOnly: true, Leading: func(ctx context.Context) h.Node {
				return Icon(ctx, IconOpts{Name: IconSearch, Decorative: true})
			}}),
		)
	})
	buttons := dom.QueryAll("button")
	if len(buttons) != 2 {
		t.Fatalf("got %d controls in %s, want two actions", len(buttons), dom.HTML())
	}
	if label, _ := buttons[1].Attr("aria-label"); label != "Open search" {
		t.Errorf("got icon-only action name %q, want Open search", label)
	}
	svgs := dom.QueryAll("svg")
	if len(svgs) < 2 {
		t.Fatalf("got %d SVGs, want the two supplied decorative symbols", len(svgs))
	}
	for i := range 2 {
		if hidden, _ := svgs[i].Attr("aria-hidden"); hidden != "true" {
			t.Errorf("got supplied symbol %d aria-hidden=%q, want true", i, hidden)
		}
	}
}

func TestStatusPipelineKeepsStagesIndependentAndActionsLocal(t *testing.T) {
	local := rx.New(StatusStageReady)
	transport := rx.New(StatusStageOffline)
	remote := rx.New(StatusStageUnknown)
	var actions []string
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return StatusPipeline(ctx, StatusPipelineOpts{Label: kit.Lit("Sync state"), Stages: []StatusStage{
			{ID: "local", Title: kit.Lit("This device"), Value: kit.Fn(func(t *rx.Track) string { return string(local.Get(t)) }), State: local.Get},
			{ID: "transport", Title: kit.Lit("Transport"), Value: kit.Fn(func(t *rx.Track) string { return string(transport.Get(t)) }), State: transport.Get,
				Action: &StatusPipelineAction{ID: "retry", Label: kit.Lit("Retry")}},
			{ID: "remote", Title: kit.Lit("Remote service"), Value: kit.Fn(func(t *rx.Track) string { return string(remote.Get(t)) }), State: remote.Get},
		}, OnAction: func(stageID, actionID string) { actions = append(actions, stageID+":"+actionID) }})
	})
	if got := dom.Text(); !strings.Contains(got, "ready") || !strings.Contains(got, "offline") || !strings.Contains(got, "unknown") {
		t.Fatalf("got %q, want three simultaneous independent states", got)
	}
	transport.Set(StatusStageReady)
	html := dom.HTML()
	if !strings.Contains(html, `data-stage="transport" data-state="ready"`) || !strings.Contains(html, `data-stage="remote" data-state="unknown"`) {
		t.Fatalf("got %s, want only the transport state changed", html)
	}
	if strings.Count(html, `aria-live="polite"`) != 3 || strings.Count(html, `aria-atomic="true"`) != 3 {
		t.Fatalf("got %s, want one atomic polite status region per stage", html)
	}
	buttons := dom.QueryAll("button")
	if len(buttons) != 1 || buttons[0].Text() != "Retry" {
		t.Fatalf("got %d retry controls, want one stage-local action", len(buttons))
	}
	buttons[0].Click()
	if len(actions) != 1 || actions[0] != "transport:retry" {
		t.Fatalf("got actions %v, want only transport:retry", actions)
	}
}

func TestStatusPipelineUsesOneAccessibleGroupName(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return StatusPipeline(ctx, StatusPipelineOpts{Common: kit.Common{AriaLabel: kit.Lit("Fallback name")}, Label: kit.Lit("Sync status")})
	})
	groups := dom.QueryAll(`[role="group"]`)
	if len(groups) != 1 {
		t.Fatalf("got %d pipeline groups, want one", len(groups))
	}
	if label, _ := groups[0].Attr("aria-label"); label != "Sync status" {
		t.Fatalf("got group label %q, want the widget Label", label)
	}
	if got := strings.Count(dom.HTML(), `aria-label="`); got != 1 {
		t.Fatalf("got %d accessible group names in %s, want exactly one", got, dom.HTML())
	}
}
