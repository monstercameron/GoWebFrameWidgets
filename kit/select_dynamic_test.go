//go:build !js || !wasm

package kit

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func TestDynamicSearchableSelectRefreshAndMissingPolicy(t *testing.T) {
	value := rx.New("b")
	rows := rx.NewEqual([]Option{{Value: "a", Label: Lit("Alpha"), Group: Lit("Letters")}, {Value: "b", Label: Lit("Beta"), Group: Lit("Letters")}}, nil)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Select(ctx, SelectOpts{Common: Common{ID: "pick"}, Label: Lit("Pick"), Value: value, OptionsFn: rows.Get, Searchable: true, Clearable: true, ClearMissing: true})
	})
	input := dom.QueryAll("#pick")[0]
	if input.Value() != "Beta" {
		t.Fatalf("initial label %q, want Beta", input.Value())
	}
	input.Input("Be")
	user := testkit.NewUser(dom.Env())
	user.Press(input, "ArrowDown")
	oldActive, _ := input.Attr("aria-activedescendant")
	rows.Set([]Option{{Value: "c", Label: Lit("Celsius")}})
	dom.Flush()
	if value.Peek() != "" {
		t.Fatalf("removed selection %q, want empty", value.Peek())
	}
	if got := dom.QueryAll("[role=option]"); len(got) != 0 {
		t.Fatalf("stale options remain: %s", dom.HTML())
	}
	if oldActive != "" {
		if stale := dom.QueryAll("#" + oldActive); len(stale) != 0 {
			t.Fatalf("removed active option still referenced: %s", oldActive)
		}
	}
}

func TestDynamicSearchableSelectRetainsDraftFocusAndValidActiveOption(t *testing.T) {
	value := rx.New("a")
	rows := rx.NewEqual([]Option{{Value: "a", Label: Lit("Alpha")}, {Value: "b", Label: Lit("Beta")}}, nil)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Select(ctx, SelectOpts{Common: Common{ID: "pick"}, Label: Lit("Pick"), Value: value, OptionsFn: rows.Get, Searchable: true, Required: true})
	})
	user := testkit.NewUser(dom.Env())
	input := dom.QueryAll("#pick")[0]
	user.Click(input)
	input.Input("Be")
	user.Press(input, "ArrowDown")
	rows.Set([]Option{{Value: "b", Label: Lit("Beta updated")}, {Value: "c", Label: Lit("Celsius")}})
	dom.Flush()

	input = dom.QueryAll("#pick")[0]
	if dom.FocusedID() != "pick" {
		t.Fatalf("focused element %q, want pick", dom.FocusedID())
	}
	if got := input.Value(); got != "Be" {
		t.Fatalf("draft query %q, want Be", got)
	}
	if got, _ := input.Attr("aria-expanded"); got != "true" {
		t.Fatalf("expanded %q, want true", got)
	}
	if got, _ := input.Attr("aria-required"); got != "true" {
		t.Fatalf("required %q, want true", got)
	}
	active, _ := input.Attr("aria-activedescendant")
	if active == "" || len(dom.QueryAll("#"+active)) != 1 {
		t.Fatalf("active descendant %q does not identify a rendered option: %s", active, dom.HTML())
	}

	rows.Set([]Option{{Value: "b", Label: Lit("Beta updated"), Disabled: true}, {Value: "c", Label: Lit("Celsius")}})
	dom.Flush()
	input = dom.QueryAll("#pick")[0]
	active, _ = input.Attr("aria-activedescendant")
	if active != "" {
		t.Fatalf("disabled active option still referenced by %q", active)
	}
}

func TestDynamicSelectRefreshClosedLabel(t *testing.T) {
	rows := rx.NewEqual([]Option{{Value: "a", Label: Lit("Alpha")}}, nil)
	value := rx.New("a")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Select(ctx, SelectOpts{Common: Common{ID: "country"}, Label: Lit("Country"), Value: value, OptionsFn: rows.Get, Searchable: true, ClearMissing: true, Required: true})
	})
	rows.Set([]Option{{Value: "a", Label: Lit("Updated")}})
	if got := dom.QueryAll("#country")[0].Value(); got != "Updated" {
		t.Fatalf("got %q, want refreshed label", got)
	}
	rows.Set(nil)
	if got := dom.QueryAll("#country")[0].Value(); got != "" {
		t.Fatalf("got %q, want empty after removal", got)
	}
	if _, ok := dom.QueryAll("#country")[0].Attr("required"); !ok {
		t.Fatal("required attribute missing")
	}
}
