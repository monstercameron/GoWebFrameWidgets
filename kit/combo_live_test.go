//go:build !js || !wasm

package kit

import (
	"context"
	"slices"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func TestComboboxLiveOptionsRefreshKeepsQuery(t *testing.T) {
	rows := rx.NewEqual([]Option{{Value: "old", Label: Lit("Old result")}}, nil)
	value := rx.New("")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Combobox(ctx, ComboboxOpts{Common: Common{ID: "live"}, Label: Lit("Search"), Value: value,
			OptionsFn: func(t *rx.Track) []Option { return rows.Get(t) }, Filter: true})
	})
	in := dom.ByRole("combobox")
	in.Click()
	in.Input("new")
	rows.Set([]Option{{Value: "new", Label: Lit("New result")}})
	dom.Flush()
	if got := dom.QueryAll(`[role="option"]`); len(got) != 1 || got[0].Text() != "New result" {
		t.Fatalf("live options did not refresh for retained query: %s", dom.HTML())
	}
	if got := dom.FocusedID(); got != "live" {
		t.Fatalf("focus moved to %q during refresh, want live", got)
	}
}

func TestComboboxLiveOptionsCallerCanDiscardOutOfOrderReplies(t *testing.T) {
	rows := rx.NewEqual([]Option{{Value: "seed", Label: Lit("Seed")}}, nil)
	request := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Combobox(ctx, ComboboxOpts{Common: Common{ID: "ordered"}, Label: Lit("Search"), Value: rx.New(""), Filter: true,
			OptionsFn: func(t *rx.Track) []Option { return rows.Get(t) },
			OnInput:   func(string) { request++ }})
	})
	in := dom.ByRole("combobox")
	in.Input("first")
	first := request
	in.Input("second")
	second := request
	resolve := func(id int, result []Option) {
		if id == request {
			rows.Set(result)
		}
	}
	resolve(second, []Option{{Value: "new", Label: Lit("Newest")}})
	resolve(first, []Option{{Value: "old", Label: Lit("Stale")}})
	dom.Flush()
	if got := dom.QueryAll(`[role="option"]`); len(got) != 1 || got[0].Text() != "Newest" {
		t.Fatalf("out-of-order response replaced the latest result: %s", dom.HTML())
	}
}

func TestMultiSelectBatchSelectionHonoursDisabledAndMax(t *testing.T) {
	values := NewList("a")
	calls := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return MultiSelect(ctx, MultiSelectOpts{Common: Common{ID: "batch"}, Label: Lit("Tags"), Values: values, Max: 2,
			Options: []Option{{Value: "a", Label: Lit("Alpha")}, {Value: "b", Label: Lit("Beta")}, {Value: "c", Label: Lit("Gamma"), Disabled: true}, {Value: "d", Label: Lit("Delta")}},
			Filter:  true, OnChange: func([]string) { calls++ }})
	})
	dom.ByRole("button", "Select visible").Click()
	if got, want := values.Peek(), []string{"a", "b"}; !slices.Equal(got, want) {
		t.Fatalf("got batch values %v, want %v", got, want)
	}
	if calls != 1 {
		t.Fatalf("got %d batch callbacks, want one", calls)
	}
	dom.ByRole("button", "Clear all").Click()
	if len(values.Peek()) != 0 || calls != 2 {
		t.Fatalf("clear all got %v and %d callbacks", values.Peek(), calls)
	}
}

func TestMultiSelectRefreshRetainsAndRemovesHiddenValues(t *testing.T) {
	rows := rx.NewEqual([]Option{{Value: "old", Label: Lit("Old choice")}}, nil)
	values := NewList("old")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return MultiSelect(ctx, MultiSelectOpts{Common: Common{ID: "retained"}, Label: Lit("Tags"), Values: values, Filter: true,
			OptionsFn: func(t *rx.Track) []Option { return rows.Get(t) }, OnInput: func(string) {
				rows.Set([]Option{{Value: "new", Label: Lit("New choice")}})
			}})
	})
	in := dom.ByRole("combobox")
	in.Input("new")
	dom.Flush()
	if !slices.Equal(values.Peek(), []string{"old"}) {
		t.Fatalf("refresh discarded hidden selection: %v", values.Peek())
	}
	if got := dom.QueryAll(`[role="option"]`); len(got) != 1 || got[0].Text() != "New choice" {
		t.Fatalf("new options not rendered: %s", dom.HTML())
	}
	dom.ByRole("combobox").Input("")
	dom.ByRole("combobox").KeyDown("Backspace")
	if len(values.Peek()) != 0 {
		t.Fatalf("Backspace did not remove hidden selection: %v", values.Peek())
	}
}

func TestMultiSelectChipLimitExpandsLargeSelection(t *testing.T) {
	values := make([]string, 50)
	options := make([]Option, 50)
	for i := range values {
		values[i] = string(rune('A' + i))
		options[i] = Option{Value: values[i], Label: Lit("Choice " + values[i])}
	}
	selected := NewList(values...)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return MultiSelect(ctx, MultiSelectOpts{Common: Common{ID: "many"}, Label: Lit("Many"), Values: selected, Options: options, ChipLimit: 3})
	})
	if got := len(dom.QueryAll("button")); got != 6 {
		t.Fatalf("got %d buttons with three visible chips, want six", got)
	}
	dom.QueryAll("button")[3].Click()
	if got := len(dom.QueryAll("button")); got != 53 {
		t.Fatalf("got %d buttons after expansion, want 53", got)
	}
}

func TestComboboxLoadErrorRetryAndEscapeDoNotCommit(t *testing.T) {
	value := rx.New("")
	loading := rx.New(false)
	failed := rx.New(false)
	retries := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Combobox(ctx, ComboboxOpts{Common: Common{ID: "retry"}, Label: Lit("Search"), Value: value,
			Options: []Option{{Value: "a", Label: Lit("Alpha")}}, Loading: loading.Get, LoadError: failed.Get, LoadErrorText: Lit("Network failed"),
			OnInput: func(string) { retries++ }})
	})
	in := dom.ByRole("combobox")
	in.Input("Al")
	dom.ByRole("option", "Alpha").Click()
	if value.Peek() != "a" {
		t.Fatalf("got committed value %q, want a", value.Peek())
	}
	value.Set("")
	in.Input("pending")
	loading.Set(true)
	in.KeyDown("Escape")
	if value.Peek() != "" {
		t.Fatalf("Escape committed pending text %q", value.Peek())
	}
	loading.Set(false)
	failed.Set(true)
	in.KeyDown("ArrowDown")
	if !dom.ByText("Network failed").Exists() {
		t.Fatal("load error is missing")
	}
	dom.ByRole("button", "Retry").Click()
	if retries == 0 {
		t.Fatal("retry did not reissue OnInput")
	}
	failed.Set(false)
}
