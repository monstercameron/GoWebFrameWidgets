//go:build !js || !wasm

package widgets

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestPopoverCustomTriggerForwardsStateAndEscape(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Popover(ctx, PopoverOpts{Common: kit.Common{ID: "inspect"}, Label: kit.Lit("Inspect"),
			Trigger: func(ctx context.Context, attrs []h.Item) h.Node {
				return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Attrs: attrs}, Label: kit.Lit("Inspect")})
			}, Body: func(context.Context) h.Node { return h.P(h.T("Details")) }})
	})
	trigger := dom.QueryAll("#inspect")[0]
	testkit.NewUser(dom.Env()).Click(trigger)
	dom.Flush()
	if got, _ := trigger.Attr("aria-expanded"); got != "true" {
		t.Fatalf("expanded after custom trigger click = %q, want true", got)
	}
	if got, _ := trigger.Attr("aria-controls"); got != "inspect-panel" || len(dom.QueryAll("#inspect-panel")) != 1 {
		t.Fatalf("panel relationship = %q, panel count %d", got, len(dom.QueryAll("#inspect-panel")))
	}
	trigger.KeyDown("Escape")
	dom.Flush()
	if got, _ := trigger.Attr("aria-expanded"); got != "false" {
		t.Fatalf("expanded after Escape = %q, want false", got)
	}
	if got := dom.FocusedID(); got != "inspect" {
		t.Fatalf("focus after Escape = %q, want inspect", got)
	}
}

func TestTooltipKeepsDescriptionWhilePointerLeavesFocusedTrigger(t *testing.T) {
	var changes []bool
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Tooltip(ctx, TooltipOpts{Common: kit.Common{ID: "zero"}, Label: kit.Lit("Zero"), Text: kit.Lit("Set zero"), Hoverable: true,
			OnOpenChange: func(open bool) { changes = append(changes, open) }})
	})
	trigger := dom.QueryAll("#zero")[0]
	testkit.NewUser(dom.Env()).Click(trigger)
	trigger.MouseEnter()
	dom.Flush()
	trigger.MouseLeave()
	dom.Flush()
	if got, _ := trigger.Attr("aria-describedby"); got != "zero-tip" {
		t.Fatalf("description after pointer exit while focused = %q, want zero-tip", got)
	}
	if len(dom.QueryAll("[data-tip-width]")) != 1 {
		t.Fatal("focused tooltip was hidden when the pointer left")
	}
	trigger.KeyDown("Escape")
	dom.Flush()
	if len(changes) != 2 || !changes[0] || changes[1] {
		t.Fatalf("open change callbacks = %v, want [true false]", changes)
	}
	if got, _ := trigger.Attr("aria-describedby"); got != "zero-tip" || dom.QueryAll("#zero-tip")[0].Text() != "Set zero" {
		t.Fatalf("description after Escape = %q, want retained accessible description", got)
	}
}

func TestHoverCardPressModeAndControlledOpen(t *testing.T) {
	open := rx.New(false)
	calls := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return HoverCard(ctx, HoverCardOpts{Common: kit.Common{ID: "profile"}, Open: open,
			TriggerMode: HoverCardTriggerPress, Label: kit.Lit("Ada"), Text: kit.Lit("Engineer"), Immediate: true,
			OnOpenChange: func(bool) { calls++ }})
	})
	trigger := dom.QueryAll("#profile")[0]
	if len(dom.QueryAll("#profile-card")) != 0 {
		t.Fatal("press mode opened on focus")
	}
	testkit.NewUser(dom.Env()).Click(trigger)
	dom.Flush()
	if !open.Peek() || calls != 1 {
		t.Fatalf("after press open=%v callback count=%d, want true and 1", open.Peek(), calls)
	}
	trigger.Click()
	dom.Flush()
	if open.Peek() || calls != 2 {
		t.Fatalf("after second press open=%v callback count=%d, want false and 2", open.Peek(), calls)
	}
}
