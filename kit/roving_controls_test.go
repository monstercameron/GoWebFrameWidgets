//go:build !js || !wasm

package kit

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func TestRovingEnabledEndpoints(t *testing.T) {
	opts := []Option{{Value: "a"}, {Value: "b", Disabled: true}, {Value: "c"}}
	if got := firstEnabled(opts); got != 0 {
		t.Errorf("got first enabled index %d, want 0", got)
	}
	if got := lastEnabled(opts); got != 2 {
		t.Errorf("got last enabled index %d, want 2", got)
	}
	if got := enabledFrom(opts, 0, 1); got != 2 {
		t.Errorf("got next enabled index %d, want 2", got)
	}
	if got := enabledFrom(opts, 2, 1); got != -1 {
		t.Errorf("got wrapped index %d, want -1", got)
	}
}

func TestToggleGroupLimitsBlockChanges(t *testing.T) {
	values := NewList("a")
	called := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return ToggleGroup(ctx, ToggleGroupOpts{Label: Lit("Filters"), Values: values, Multiple: true, RequireOne: true, MaxSelections: 1,
			Options: []Option{{Value: "a", Label: Lit("A")}, {Value: "b", Label: Lit("B")}}, OnChange: func([]string) { called++ }})
	})
	dom.ByText("A").Click()
	dom.ByText("B").Click()
	if got := values.Peek(); len(got) != 1 || got[0] != "a" {
		t.Errorf("got values %v, want [a]", got)
	}
	if called != 0 {
		t.Errorf("got %d change callbacks, want 0", called)
	}
	if dom.ByText("The selection limit has been reached.") == nil {
		t.Error("got no accessible maximum-selection feedback")
	}
}

func TestToggleGroupVerticalRovingFocus(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return ToggleGroup(ctx, ToggleGroupOpts{Label: Lit("Tools"), Values: NewList(), Orientation: Vertical,
			Options: []Option{{Value: "a", Label: Lit("A")}, {Value: "b", Label: Lit("B")}}})
	})
	buttons := dom.QueryAll("button")
	buttons[0].KeyDown("ArrowDown")
	if got := attrOf(t, buttons[1], "tabindex"); got != "0" {
		t.Errorf("got second button tabindex %q, want 0", got)
	}
}

func TestSegmentedRTLReversesHorizontalArrows(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Segmented(ctx, SegmentedOpts{Label: Lit("الفترة"), Value: rx.New("a"), RightToLeft: true,
			Options: []Option{{Value: "a", Label: Lit("يوم")}, {Value: "b", Label: Lit("أسبوع")}}})
	})
	buttons := dom.QueryAll("button")
	buttons[0].KeyDown("ArrowLeft")
	if got := attrOf(t, buttons[1], "tabindex"); got != "0" {
		t.Errorf("got second RTL button tabindex %q, want 0", got)
	}
}

func TestSegmentedWrappedArabicLabelsRender(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Segmented(ctx, SegmentedOpts{Label: Lit("الفترة"), Value: rx.New("day"), Wrap: true, EqualWidth: true, RightToLeft: true,
			Options: []Option{{Value: "day", Label: Lit("يوم عمل"), Description: Lit("الفترة اليومية")}, {Value: "month", Label: Lit("ملخص نهاية الشهر الطويل")}}})
	})
	if got := len(dom.QueryAll("button")); got != 2 {
		t.Errorf("got %d wrapped Arabic choices, want 2", got)
	}
}

func TestSegmentedRovingFocusSkipsDisabled(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Segmented(ctx, SegmentedOpts{Label: Lit("Period"), Value: rx.New("a"), Orientation: Horizontal,
			Options: []Option{{Value: "a", Label: Lit("A")}, {Value: "b", Label: Lit("B"), Disabled: true}, {Value: "c", Label: Lit("C")}}})
	})
	buttons := dom.QueryAll("button")
	buttons[0].KeyDown("ArrowRight")
	if got := attrOf(t, buttons[2], "tabindex"); got != "0" {
		t.Errorf("got C tabindex %q, want 0", got)
	}
	buttons[2].KeyDown("Home")
	if got := attrOf(t, buttons[0], "tabindex"); got != "0" {
		t.Errorf("got A tabindex %q after Home, want 0", got)
	}
}

func TestSegmentedOptionsFnRefreshes(t *testing.T) {
	options := []Option{{Value: "a", Label: Lit("A")}, {Value: "b", Label: Lit("B")}, {Value: "c", Label: Lit("C")}}
	changed := rx.New(false)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Segmented(ctx, SegmentedOpts{Label: Lit("Period"), Value: rx.New("a"), OptionsFn: func(t *rx.Track) []Option { changed.Get(t); return options }})
	})
	dom.QueryAll("button")[0].KeyDown("ArrowRight")
	options = []Option{{Value: "a", Label: Lit("A")}, {Value: "b", Label: Lit("B")}, {Value: "c", Label: Lit("C")}, {Value: "d", Label: Lit("D")}, {Value: "e", Label: Lit("E")}}
	changed.Set(true)
	buttons := dom.QueryAll("button")
	if got := len(buttons); got != 5 {
		t.Errorf("got %d buttons after option refresh, want 5", got)
	}
	if got := attrOf(t, buttons[1], "tabindex"); got != "0" {
		t.Errorf("got focused B tabindex %q after refresh, want 0", got)
	}
}
