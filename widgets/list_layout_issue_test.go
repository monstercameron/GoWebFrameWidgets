//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"

	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestListDisabledClickKeepsEnabledTabStop(t *testing.T) {
	selected := kit.NewList()
	var events int
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return List(ctx, ListOpts{Common: kit.Common{ID: "l"}, Selection: SelectSingle, Selected: selected,
			Items:    []ListItem{{ID: "a", Label: kit.Lit("A")}, {ID: "b", Label: kit.Lit("B"), Disabled: true}, {ID: "c", Label: kit.Lit("C")}},
			OnSelect: func([]string) { events++ }})
	})
	rows := dom.QueryAll("[role=option]")
	rows[1].Click()
	if got, present := rows[0].Attr("tabindex"); got != "0" || !present {
		t.Errorf("enabled tab stop got %q (%v), want 0", got, present)
	}
	if got := selected.Peek(); len(got) != 0 || events != 0 {
		t.Errorf("disabled click selected %v and fired %d callbacks, want none", got, events)
	}
	dom.QueryAll("[role=listbox]")[0].KeyDown("ArrowDown")
	if got, _ := rows[2].Attr("tabindex"); got != "0" {
		t.Errorf("after arrow navigation tab stop = %q, want 0", got)
	}
}

func TestListLeadingTrailingAndEmpty(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return List(ctx, ListOpts{Items: []ListItem{{ID: "a", Label: kit.Lit("Long translated label"), Meta: kit.Lit("old"),
			Leading:  func(context.Context) h.Node { return h.Span(h.Aria("hidden", "true"), h.T("avatar")) },
			Trailing: func(context.Context) h.Node { return h.Span(h.T("badge")) }}}})
	})
	row := dom.QueryAll("li")[0]
	if got := row.Text(); !strings.Contains(got, "avatar") || !strings.Contains(got, "badge") || !strings.Contains(got, "Long translated label") {
		t.Errorf("rich row text = %q, missing content", got)
	}
	if got := row.Text(); strings.Contains(got, "old") {
		t.Errorf("trailing builder did not replace Meta fallback: %q", got)
	}
	empty := testkit.Mount(t, func(ctx context.Context) h.Node { return List(ctx, ListOpts{Empty: kit.Lit("Empty")}) })
	if len(empty.QueryAll("[role=option]")) != 0 || !empty.ByText("Empty").Exists() {
		t.Errorf("empty list has options or lacks message")
	}
}
