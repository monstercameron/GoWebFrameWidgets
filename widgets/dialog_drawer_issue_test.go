//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestDialogInitialFocusActionReturnsToTrigger(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Dialog(ctx, DialogOpts{Alert: true, SurfaceOpts: SurfaceOpts{
			TriggerLabel: kit.Lit("Open"), Title: kit.Lit("Confirm change"), InitialFocusActionID: "cancel", CloseOnOutside: true,
			Actions: []Action{{ID: "cancel", Label: kit.Lit("Cancel")}, {ID: "confirm", Label: kit.Lit("Confirm")}},
		}})
	})
	trigger := dom.QueryAll("button")[0]
	triggerID, _ := trigger.Attr("id")
	for range 2 {
		testkit.NewUser(dom.Env()).Click(trigger)
		dom.Flush()
		if got, want := dom.FocusedID(), triggerID+"-action-cancel"; got != want {
			t.Fatalf("focused action = %q, want %q", got, want)
		}
		backdropClass, _ := css.MergeSheets(scrim.Sheet())
		dom.QueryAll("." + backdropClass)[0].Click()
		dom.Flush()
		if len(dom.QueryAll(`[role="alertdialog"]`)) != 1 {
			t.Fatal("alert dialog closed after a backdrop press")
		}
		dom.QueryAll(`[role="alertdialog"]`)[0].KeyDown("Escape")
		dom.Flush()
		if got, want := dom.FocusedID(), triggerID; got != want {
			t.Fatalf("focus after Escape = %q, want trigger %q", got, want)
		}
	}
}

func TestDialogMissingOrDisabledInitialActionFallsBackInside(t *testing.T) {
	disabled := rx.New(true)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Dialog(ctx, DialogOpts{SurfaceOpts: SurfaceOpts{
			Open: rx.New(true), Title: kit.Lit("Confirm change"), InitialFocusActionID: "cancel",
			Actions: []Action{{ID: "cancel", Label: kit.Lit("Cancel"), Disabled: disabled.Get}},
		}})
	})
	dom.Flush()
	if got := dom.FocusedID(); got == "" || got == "dlg-action-cancel" {
		t.Fatalf("focus after disabled requested action = %q, want a focusable element inside dialog", got)
	}

	dom = testkit.Mount(t, func(ctx context.Context) h.Node {
		return Dialog(ctx, DialogOpts{SurfaceOpts: SurfaceOpts{
			Open: rx.New(true), Title: kit.Lit("Confirm change"), InitialFocusActionID: "missing",
			Actions: []Action{{ID: "confirm", Label: kit.Lit("Confirm")}},
		}})
	})
	dom.Flush()
	if got := dom.FocusedID(); got == "" || got == "dlg-action-missing" {
		t.Fatalf("focus after missing requested action = %q, want a focusable element inside dialog", got)
	}
}

func TestSurfaceActionLayoutsAndDrawerHeightsRender(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(
			Dialog(ctx, DialogOpts{SurfaceOpts: SurfaceOpts{Open: rx.New(true), Title: kit.Lit("Dialog"), ActionLayout: ActionLayoutSplit,
				Actions: []Action{{ID: "cancel", Label: kit.Lit("Cancel")}, {ID: "save", Label: kit.Lit("Save")}}}}),
			Drawer(ctx, DrawerOpts{SurfaceOpts: SurfaceOpts{Open: rx.New(true), Title: kit.Lit("Sheet"), Width: WidthFull}, Edge: EdgeBottom, Height: SheetHeightFull}),
		)
	})
	if got, ok := dom.QueryAll(`[data-layout="split"]`)[0].Attr("data-layout"); !ok || got != "split" {
		t.Fatalf("action layout = %q (present %t), want split", got, ok)
	}
	if got, ok := dom.QueryAll(`[data-side="bottom"]`)[0].Attr("data-height"); !ok || got != "full" {
		t.Fatalf("bottom sheet height = %q (present %t), want full", got, ok)
	}
	if got, ok := dom.QueryAll(`[data-side="bottom"]`)[0].Attr("data-width"); !ok || got != "full" {
		t.Fatalf("bottom sheet inline width = %q (present %t), want full", got, ok)
	}
}

func TestSurfaceActionLayoutAndSheetHeightUseResponsiveScrollableStyles(t *testing.T) {
	_, actionRules := css.MergeSheets(actionLayoutStyle.Sheet())
	responsiveStack := false
	for _, rule := range actionRules {
		if strings.Contains(rule.CSS, "@media") && strings.Contains(rule.CSS, "flex-direction:column") {
			responsiveStack = true
		}
	}
	if !responsiveStack {
		t.Fatalf("action layout rules = %v, want a narrow-screen stacked rule", actionRules)
	}
	_, sheetRules := css.MergeSheets(sheetHeight.Sheet(), surfaceBody.Sheet())
	cssText := ""
	for _, rule := range sheetRules {
		cssText += rule.CSS
	}
	for _, want := range []string{"fw-size-sheet-compact", "fw-size-sheet-tall", "fw-size-sheet-full", "overflow-y:auto"} {
		if !strings.Contains(cssText, want) {
			t.Errorf("sheet rules do not contain %q: %s", want, cssText)
		}
	}
}
