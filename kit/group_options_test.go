//go:build !js || !wasm

package kit

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func TestGroupLiveChoices(t *testing.T) {
	options := rx.NewEqual([]Option{{Value: "a", Label: Lit("Alpha")}, {Value: "b", Label: Lit("Beta")}}, nil)
	selected := rx.New("b")
	values := NewList("a")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(RadioGroup(ctx, RadioGroupOpts{Common: Common{ID: "plan"}, Name: "level", Legend: Lit("Plan"), Layout: RadioCards, CardColumns: 2, Required: true, Value: selected, OptionsFn: options.Get}),
			CheckboxGroup(ctx, CheckboxGroupOpts{Common: Common{ID: "alerts"}, Name: "notify", Legend: Lit("Alerts"), Values: values, OptionsFn: options.Get, SelectAll: true, Max: 2}))
	})
	options.Set([]Option{{Value: "c", Label: Lit("New")}, {Value: "a", Label: Lit("Renamed"), Disabled: true}})
	dom.Flush()
	if selected.Peek() != "" || !slices.Equal(values.Peek(), []string{"a"}) {
		t.Fatalf("got radio %q and checks %v, want cleared radio and retained a", selected.Peek(), values.Peek())
	}
	if strings.Count(dom.HTML(), "Renamed") != 2 || strings.Contains(dom.HTML(), "Beta") {
		t.Fatalf("stale rows %s", dom.HTML())
	}
	if got := dom.QueryAll("#plan-0"); len(got) != 1 || attrOf(t, got[0], "value") != "a" {
		t.Fatalf("lost stable key %s", dom.HTML())
	}
	dom.QueryAll("#alerts-all")[0].Click()
	if !slices.Equal(values.Peek(), []string{"a", "c"}) {
		t.Fatalf("got %v, want disabled a and new c", values.Peek())
	}
}

func TestCheckboxGroupCappedSelectAll(t *testing.T) {
	v := NewList("locked")
	calls := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return CheckboxGroup(ctx, CheckboxGroupOpts{Common: Common{ID: "cap"}, Name: "choice", Legend: Lit("Select"), Values: v, SelectAll: true, Min: 1, Max: 2, OnChange: func([]string) { calls++ },
			Options: []Option{{Value: "locked", Disabled: true, Label: Lit("Locked")}, {Value: "first", Label: Lit("First")}, {Value: "last", Label: Lit("Last")}}})
	})
	all := dom.QueryAll("#cap-all")[0]
	all.Click()
	if !slices.Equal(v.Peek(), []string{"locked", "first"}) || attrOf(t, all, "aria-checked") != "mixed" {
		t.Fatalf("got %v, want mixed selection locked and first", v.Peek())
	}
	all.Click()
	if !slices.Equal(v.Peek(), []string{"locked"}) || calls != 2 {
		t.Errorf("got %v and %d callbacks, want locked and 2", v.Peek(), calls)
	}
}
