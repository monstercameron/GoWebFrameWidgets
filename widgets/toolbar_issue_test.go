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

func TestToolbarChoiceIsExclusiveAndReactive(t *testing.T) {
	choice := rx.New("center")
	hold, peak, disabled := rx.New(false), rx.New(true), rx.New(false)
	rightRuns := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Toolbar(ctx, ToolbarOpts{
			Common: kit.Common{ID: "alignment"}, Label: kit.Lit("Alignment"), Vertical: true, NoLoop: true,
			GroupGap: GapLG,
			Items: []ToolItem{
				{ID: "left", Label: kit.Lit("Align left"), Choice: choice},
				{ID: "center", Label: kit.Lit("Align center"), Choice: choice},
				{ID: "right", Label: kit.Lit("Align right"), Choice: choice, OnClick: func() { rightRuns++ }},
				{Separator: true},
				{ID: "hold", Label: kit.Lit("Hold"), Pressed: hold},
				{ID: "peak", Label: kit.Lit("Peak"), Pressed: peak, Disabled: disabled.Get},
			},
		})
	})
	buttons := dom.QueryAll("#alignment button")
	if len(buttons) != 5 {
		t.Fatalf("buttons = %d, want 5", len(buttons))
	}
	separators := dom.QueryAll(`#alignment [role="separator"]`)
	if len(separators) != 1 {
		t.Fatalf("separators = %d, want 1", len(separators))
	}
	if gap, _ := separators[0].Attr("data-group-gap"); gap != string(GapLG) {
		t.Fatalf("separator group gap = %q, want %q", gap, GapLG)
	}
	buttons[0].KeyDown("ArrowDown")
	if tabindex, _ := buttons[1].Attr("tabindex"); tabindex != "0" {
		t.Fatalf("vertical ArrowDown tabindex = %q, want 0 on next enabled tool", tabindex)
	}
	buttons[1].KeyDown("ArrowDown")
	buttons[2].KeyDown("ArrowDown")
	if tabindex, _ := buttons[3].Attr("tabindex"); tabindex != "0" {
		t.Fatalf("ArrowDown past separator and disabled Peak tabindex = %q, want 0 on Hold", tabindex)
	}
	buttons[2].Click()
	buttons[2].Click()
	if got := choice.Peek(); got != "right" {
		t.Fatalf("choice after repeated selection = %q, want right", got)
	}
	if rightRuns != 2 {
		t.Fatalf("right callback count = %d, want 2", rightRuns)
	}
	pressed := 0
	for i := 0; i < 3; i++ {
		if value, _ := buttons[i].Attr("aria-pressed"); value == "true" {
			pressed++
		}
	}
	if pressed != 1 {
		t.Fatalf("exclusive pressed count = %d, want 1", pressed)
	}
	choice.Set("left")
	if value, _ := buttons[0].Attr("aria-pressed"); value != "true" {
		t.Fatalf("left aria-pressed = %q after external update, want true", value)
	}
	disabled.Set(true)
	buttons[4].Click()
	if !peak.Peek() {
		t.Fatal("disabled Peak changed its independent state")
	}
	if got := (ToolbarOpts{Label: kit.Lit("Tools"), Items: []ToolItem{{ID: "x", Label: kit.Lit("X"), Pressed: hold, Choice: choice}}}).problems(); len(got) == 0 {
		t.Fatal("Choice and Pressed conflict was not diagnosed")
	}
}
