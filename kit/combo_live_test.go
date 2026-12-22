//go:build !js || !wasm

package kit

import (
	"context"
	"slices"
	"strconv"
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
	testkit.NewUser(dom.Env()).Click(in)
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

func TestMultiSelectNoBatchLeavesOutTheActions(t *testing.T) {
	for _, noBatch := range []bool{false, true} {
		dom := testkit.Mount(t, func(ctx context.Context) h.Node {
			return MultiSelect(ctx, MultiSelectOpts{Label: Lit("Tags"), Values: NewList("a"), Options: []Option{{Value: "a", Label: Lit("Alpha")}}, NoBatch: noBatch})
		})
		names := make([]string, 0, 3)
		for _, b := range dom.QueryAll("button") {
			names = append(names, b.Text())
		}
		want := []string{"\u00d7", "Select visible", "Clear all"}
		if noBatch {
			want = want[:1]
		}
		if !slices.Equal(names, want) {
			t.Errorf("NoBatch %v: got buttons %q, want %q", noBatch, names, want)
		}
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
	before := retries
	dom.ByRole("button", "Retry").Click()
	if retries != before+1 {
		t.Fatal("retry did not reissue OnInput")
	}
	failed.Set(false)
}

func TestComboboxHiddenOptionsCannotCommit(t *testing.T) {
	for _, custom := range []bool{false, true} {
		for _, failed := range []bool{false, true} {
			value := rx.New("")
			dom := testkit.Mount(t, func(ctx context.Context) h.Node {
				return Combobox(ctx, ComboboxOpts{Label: Lit("City"), Value: value, AllowCustom: custom,
					Options: []Option{{Value: "ber", Label: Lit("Berlin")}},
					Loading: func(*rx.Track) bool { return !failed }, LoadError: func(*rx.Track) bool { return failed }, LoadErrorText: Lit("Network error")})
			})
			in := dom.ByRole("combobox")
			in.Input("Berlin")
			in.KeyDown("ArrowDown")
			if active, _ := in.Attr("aria-activedescendant"); active != "" || len(dom.QueryAll("[role=option]")) != 0 {
				t.Fatalf("hidden option remained active %q", active)
			}
			in.KeyDown("Enter")
			want := ""
			if custom {
				want = "Berlin"
			}
			if got := value.Peek(); got != want {
				t.Fatalf("custom %v, failed %v got %q, want %q", custom, failed, got, want)
			}
		}
	}
}

func TestComboboxLateResultsRespectEscape(t *testing.T) {
	rows := rx.NewEqual([]Option{{Value: "ber", Label: Lit("Berlin")}}, nil)
	value := rx.New("ber")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Combobox(ctx, ComboboxOpts{Label: Lit("City"), Value: value, OptionsFn: rows.Get, AllowCustom: true})
	})
	in := dom.ByRole("combobox")
	id := attrOf(t, in, "id")
	in.Input("Ca")
	rows.Set([]Option{{Value: "cai", Label: Lit("Cairo")}})
	dom.Flush()
	dom.ByRole("combobox").KeyDown("Escape")
	rows.Set(nil)
	dom.Flush()
	in = dom.ByRole("combobox")
	if got := in.Value(); got != "Berlin" || value.Peek() != "ber" || attrOf(t, in, "id") != id || attrOf(t, in, "aria-expanded") != "false" {
		t.Fatalf("late results after Escape got %q (%q), want closed Berlin field with stable id %q", got, value.Peek(), id)
	}
}

func TestMultiSelectPendingAndDisabledBatch(t *testing.T) {
	values := NewList("a")
	rows := rx.NewEqual([]Option{{Value: "a", Label: Lit("Alpha")}, {Value: "b", Label: Lit("Beta")}}, nil)
	disabled, loading, failed := rx.New(true), rx.New(false), rx.New(false)
	calls := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return MultiSelect(ctx, MultiSelectOpts{Common: Common{Disabled: disabled.Get}, Label: Lit("Tags"), Values: values,
			OptionsFn: rows.Get, DropMissing: true, Loading: loading.Get, LoadError: failed.Get, OnChange: func([]string) { calls++ }})
	})
	blocked := func() {
		t.Helper()
		dom.Flush()
		dom.ByRole("button", "Select visible").Click()
		if got := values.Peek(); calls != 0 || !slices.Equal(got, []string{"a"}) {
			t.Fatalf("got %v with %d changes, want only a and no changes", got, calls)
		}
	}
	blocked()
	disabled.Set(false)
	loading.Set(true)
	rows.Set([]Option{{Value: "b", Label: Lit("Beta")}})
	blocked()
	failed.Set(true)
	loading.Set(false)
	blocked()
	failed.Set(false)
	dom.Flush()
	if got := values.Peek(); calls != 1 || len(got) != 0 {
		t.Fatalf("got %v and %d changes, want one drop on success", got, calls)
	}
}

func TestMultiSelectAtomicResponse(t *testing.T) {
	values := NewList("a")
	loading := rx.New(true)
	rows := rx.NewEqual([]Option{}, nil)
	calls := 0
	var finish func()
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		finish = func() {
			rx.Batch(ctx, func() {
				loading.Set(false)
				rows.Set([]Option{{Value: "a", Label: Lit("Alpha")}})
			})
		}
		return MultiSelect(ctx, MultiSelectOpts{Label: Lit("Tags"), Values: values, OptionsFn: rows.Get,
			DropMissing: true, Loading: loading.Get, OnChange: func([]string) { calls++ }})
	})
	finish()
	dom.Flush()
	if calls != 0 || !slices.Equal(values.Peek(), []string{"a"}) {
		t.Fatalf("got %v with %d changes, want a retained", values.Peek(), calls)
	}
}

// A new label for the chosen value is not something the user typed, so leaving
// the field must not store the old label as custom text.
func TestComboboxRenamedOptionIsNotCustomText(t *testing.T) {
	rows := rx.NewEqual([]Option{{Value: "ber", Label: Lit("Berlin")}}, nil)
	value := rx.New("ber")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(Combobox(ctx, ComboboxOpts{Label: Lit("City"), Value: value, OptionsFn: rows.Get, AllowCustom: true}), h.Button(h.T("Next")))
	})
	in := dom.ByRole("combobox")
	user := testkit.NewUser(dom.Env())
	user.Click(in)
	in.KeyDown("ArrowDown")
	rows.Set([]Option{{Value: "ber", Label: Lit("Berlin (DE)")}})
	dom.Flush()
	if got := in.Value(); got != "Berlin (DE)" || attrOf(t, in, "aria-expanded") != "true" {
		t.Fatalf("got text %q after the rename, want the new label in an open field", got)
	}
	user.Tab()
	if got := value.Peek(); got != "ber" {
		t.Fatalf("got value %q after leaving, want ber", got)
	}
}

func TestSearchableSelectClearMissingKeepsTyping(t *testing.T) {
	rows := rx.NewEqual([]Option{{Value: "a", Label: Lit("Alpha")}, {Value: "b", Label: Lit("Beta")}}, nil)
	value := rx.New("a")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(Select(ctx, SelectOpts{Label: Lit("Pick"), Value: value, OptionsFn: rows.Get, Searchable: true, ClearMissing: true}), h.Button(h.T("Next")))
	})
	in := dom.ByRole("combobox")
	user := testkit.NewUser(dom.Env())
	user.Click(in)
	in.Input("Be")
	rows.Set([]Option{{Value: "b", Label: Lit("Beta")}})
	dom.Flush()
	if got := in.Value(); got != "Be" || value.Peek() != "" {
		t.Fatalf("got text %q and value %q, want the typed Be and no value", got, value.Peek())
	}
	user.Tab()
	if got := in.Value(); got != "" {
		t.Fatalf("got text %q after leaving without a choice, want none", got)
	}
}

func TestMultiSelectChipFollowsItsLabel(t *testing.T) {
	rows := rx.NewEqual([]Option{{Value: "a", Label: Lit("Alpha")}}, nil)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return MultiSelect(ctx, MultiSelectOpts{Label: Lit("Tags"), Values: NewList("a"), OptionsFn: rows.Get})
	})
	for _, step := range []struct {
		rows []Option
		want string
	}{{[]Option{{Value: "a", Label: Lit("Alef")}}, "Remove Alef"}, {nil, "Remove Alef"}} {
		rows.Set(step.rows)
		dom.Flush()
		if !dom.ByRole("button", step.want).Exists() {
			t.Fatalf("got no button %q: %s", step.want, dom.HTML())
		}
	}
}

// BenchmarkSelectVisible measures one batch and reset on an already mounted
// field. Keep the chip limit fixed to separate selection cost from rendering.
func BenchmarkSelectVisible(b *testing.B) {
	for _, n := range []int{50, 1000, 10000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			rows := make([]Option, n)
			for i := range rows {
				v := strconv.Itoa(i)
				rows[i] = Option{Value: v, Label: Lit("Name " + v)}
			}
			selected := NewList()
			dom := testkit.Mount(b, func(ctx context.Context) h.Node {
				return MultiSelect(ctx, MultiSelectOpts{Label: Lit("Directory"), Values: selected, Options: rows, ChipLimit: 2})
			})
			button := dom.ByRole("button", "Select visible")
			b.ReportAllocs()
			for b.Loop() {
				button.Click()
				if len(selected.Peek()) != n {
					b.Fatal("wrong selection size")
				}
				selected.Set(nil)
				dom.Flush()
			}
		})
	}
}
