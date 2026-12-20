//go:build !js || !wasm

package widgets

import (
	"context"
	"slices"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestTransferListMovesSelectedItemsInSourceOrderAndKeepsLocked(t *testing.T) {
	value := rx.NewEqual([]string{"mill", "gauge"}, func(a, b []string) bool { return slices.Equal(a, b) })
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return TransferList(ctx, TransferListOpts{Common: kit.Common{ID: "equipment"}, Items: []TransferItem{{ID: "lathe", Label: kit.Lit("Lathe")}, {ID: "mill", Label: kit.Lit("Mill"), Disabled: true}, {ID: "drill", Label: kit.Lit("Drill")}, {ID: "gauge", Label: kit.Lit("Gauge")}}, Value: value, LeftLabel: kit.Lit("Available"), RightLabel: kit.Lit("Selected"), MoveRight: kit.Lit("Move right"), MoveLeft: kit.Lit("Move left"), MovedLabel: kit.Lit("items moved")})
	})
	inputs := dom.QueryAll(`[role="checkbox"]`)
	if len(inputs) != 4 {
		t.Fatalf("checkboxes %d, want 3 available and 1 selected", len(inputs))
	}
	inputs[0].Click()
	for _, button := range dom.QueryAll("button") {
		if button.Text() == "Move right" {
			button.Click()
		}
	}
	if got := value.Peek(); !slices.Equal(got, []string{"lathe", "mill", "gauge"}) {
		t.Fatalf("value %v, want [lathe mill gauge] in source order with locked value retained", got)
	}
	if got := dom.QueryAll("[role=status]")[0].Text(); got == "" {
		t.Fatal("moved count was not announced")
	}
}

func TestTransferListFiltersWithoutChangingControlledValue(t *testing.T) {
	value := rx.NewEqual([]string{"lathe"}, func(a, b []string) bool { return slices.Equal(a, b) })
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return TransferList(ctx, TransferListOpts{Items: []TransferItem{{ID: "lathe", Label: kit.Lit("Lathe")}, {ID: "drill", Label: kit.Lit("Drill press")}, {ID: "mill", Label: kit.Lit("Mill")}}, Value: value, LeftLabel: kit.Lit("Available"), RightLabel: kit.Lit("Selected"), MoveRight: kit.Lit("Move right"), MoveLeft: kit.Lit("Move left"), MovedLabel: kit.Lit("items moved")})
	})
	searches := dom.QueryAll(`[role="searchbox"]`)
	searches[0].Input("Drill")
	rows := dom.QueryAll(`[role="checkbox"]`)
	if len(rows) != 2 {
		t.Fatalf("visible checkboxes %d, want one available and one selected", len(rows))
	}
	if got := rows[0].Text(); got != "Drill press" {
		t.Fatalf("filtered available row %q, want Drill press", got)
	}
	if got := value.Peek(); !slices.Equal(got, []string{"lathe"}) {
		t.Fatalf("value during search %v, want [lathe]", got)
	}
}
