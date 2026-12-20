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

func TestSplitButtonKeepsActionsSeparateAndRestoresFocus(t *testing.T) {
	var primary, alternative, reports int
	var selectedID string
	var changes []bool
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return SplitButton(ctx, SplitButtonOpts{
			Common: kit.Common{ID: "publish"}, Label: kit.Lit("Publish"), MenuLabel: kit.Lit("More publish options"),
			Items: []MenuEntry{
				{ID: "draft", Label: kit.Lit("Save as draft"), OnSelect: func() { alternative++ }},
				{ID: "notify", Label: kit.Lit("Save and notify")},
			},
			OnClick: func() { primary++ }, OnSelect: func(id string) { reports++; selectedID = id },
			OnOpenChange: func(open bool) { changes = append(changes, open) },
		})
	})

	if !dom.ByRole("button", "Publish").Exists() || !dom.ByRole("button", "More publish options").Exists() {
		t.Fatal("primary action and menu trigger do not have their separate accessible names")
	}
	action := dom.QueryAll("#publish-action")[0]
	trigger := dom.QueryAll("#publish-menu")[0]
	if got, _ := action.Attr("id"); got != "publish-action" {
		t.Fatalf("primary ID = %q, want publish-action", got)
	}
	if got, _ := trigger.Attr("id"); got != "publish-menu" {
		t.Fatalf("menu trigger ID = %q, want publish-menu", got)
	}
	action.Click()
	action.Click()
	if primary != 2 || alternative != 0 {
		t.Fatalf("after primary clicks got primary=%d alternative=%d, want 2 and 0", primary, alternative)
	}

	trigger.Click()
	dom.Flush()
	menu := dom.QueryAll(`[role="menu"]`)
	if len(menu) != 1 {
		t.Fatalf("got %d open menus, want one", len(menu))
	}
	if got := dom.FocusedID(); got == "publish-menu" {
		t.Fatal("menu opening left focus on its trigger, want the first menu item")
	}
	menu[0].KeyDown("Escape")
	dom.Flush()
	if got := dom.FocusedID(); got != "publish-menu" {
		t.Fatalf("focus after Escape = %q, want publish-menu", got)
	}
	if got, _ := trigger.Attr("aria-expanded"); got != "false" {
		t.Fatalf("aria-expanded after Escape = %q, want false", got)
	}

	trigger.Click()
	dom.Flush()
	menuItems := dom.QueryAll(`[role="menuitem"]`)
	if len(menuItems) != 2 {
		t.Fatalf("got %d menu items, want two", len(menuItems))
	}
	menuItems[0].KeyDown("ArrowDown")
	menuItems[1].KeyDown("Enter")
	dom.Flush()
	if primary != 2 || alternative != 0 || reports != 1 || selectedID != "notify" {
		t.Fatalf("after keyboard alternative got primary=%d draft=%d reports=%d id=%q, want 2, 0, 1 and notify", primary, alternative, reports, selectedID)
	}
	if got := dom.FocusedID(); got != "publish-menu" {
		t.Fatalf("focus after selection = %q, want publish-menu", got)
	}
	if got, want := len(changes), 4; got != want {
		t.Fatalf("open state callback count = %d, want %d", got, want)
	}
}

func TestSplitButtonSharesDisabledAndBusyState(t *testing.T) {
	disabled, busy := rx.New(false), rx.New(false)
	primary := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return SplitButton(ctx, SplitButtonOpts{
			Common: kit.Common{ID: "sync", Disabled: disabled.Get}, Label: kit.Lit("Sync"), MenuLabel: kit.Lit("Sync options"),
			Busy: busy.Get, BusyLabel: kit.Lit("Syncing"), Items: []MenuEntry{{ID: "local", Label: kit.Lit("Sync local")}},
			OnClick: func() { primary++ },
		})
	})
	if !dom.ByRole("button", "Sync").Exists() || !dom.ByRole("button", "Sync options").Exists() {
		t.Fatal("primary action and menu trigger do not have their separate accessible names")
	}
	action, trigger := dom.QueryAll("#sync-action")[0], dom.QueryAll("#sync-menu")[0]
	busy.Set(true)
	dom.Flush()
	if _, ok := action.Attr("disabled"); !ok {
		t.Error("busy primary action is enabled")
	}
	if got, _ := action.Attr("aria-busy"); got != "true" {
		t.Errorf("primary aria-busy = %q, want true", got)
	}
	if !dom.ByRole("button", "Syncing").Exists() || !dom.ByRole("button", "Sync options").Exists() {
		t.Error("busy state removed one of the accessible controls")
	}
	if _, ok := trigger.Attr("disabled"); !ok {
		t.Error("busy menu trigger is enabled")
	}
	action.Click()
	trigger.Click()
	if primary != 0 {
		t.Fatalf("busy primary click count = %d, want 0", primary)
	}

	busy.Set(false)
	disabled.Set(true)
	dom.Flush()
	if _, ok := action.Attr("disabled"); !ok {
		t.Error("disabled primary action is enabled")
	}
	if _, ok := trigger.Attr("disabled"); !ok {
		t.Error("disabled menu trigger is enabled")
	}
	action.Click()
	trigger.Click()
	if primary != 0 || len(dom.QueryAll(`[role="menu"]`)) != 0 {
		t.Fatalf("disabled activation got %d primary calls and %d menus, want 0 and 0", primary, len(dom.QueryAll(`[role="menu"]`)))
	}

	disabled.Set(false)
	dom.Flush()
	action.Click()
	if primary != 1 {
		t.Fatalf("enabled primary click count = %d, want 1", primary)
	}
}
