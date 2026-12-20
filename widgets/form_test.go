//go:build !js || !wasm

package widgets

import (
	"context"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func mountForm(t *testing.T, o FormOpts) *testkit.TestDOM {
	t.Helper()
	o.ID = "order"
	return testkit.Mount(t, func(ctx context.Context) h.Node { return Form(ctx, o) })
}

func TestFormSubmitOnlyActiveFields(t *testing.T) {
	state := NewFormState(map[string]string{
		"token": "secret", "title": "heading", "note": "saved", "qty": "9",
	})
	disabled, locked, busy := rx.New(true), rx.New(false), rx.New(false)
	var submitted []map[string]string
	var checked, invalid []string
	validate := func(name string) func(string, func(string) string) kit.Text {
		return func(string, func(string) string) kit.Text {
			checked = append(checked, name)
			return kit.Text{}
		}
	}
	dom := mountForm(t, FormOpts{
		Common: kit.Common{Disabled: locked.Get}, Busy: busy.Get, State: state, ErrorSummary: true,
		Fields: []Field{
			{Name: "title", Kind: FieldHeading, Label: kit.Lit("Details")},
			{Name: "kind", Label: kit.Lit("Kind"), Default: "basic"},
			{Name: "note", Label: kit.Lit("Note"), Validate: validate("note"),
				Hidden: func(_ *rx.Track, values func(string) string) bool { return values("kind") != "custom" }},
			{Name: "qty", Kind: FieldNumber, Label: kit.Lit("Quantity"), Disabled: disabled.Get, Validate: validate("qty")},
		},
		OnSubmit: func(values map[string]string) map[string]kit.Text {
			submitted = append(submitted, values)
			if len(submitted) == 1 {
				return map[string]kit.Text{"kind": {}, "note": kit.Lit("hidden"), "qty": kit.Lit("disabled"), "token": kit.Lit("unknown")}
			}
			return nil
		},
		OnInvalid: func(names []string) { invalid = names },
	})
	form := dom.QueryAll("form")[0]
	form.Submit()
	if want := map[string]string{"kind": "basic"}; len(submitted) != 1 || !maps.Equal(submitted[0], want) {
		t.Fatalf("got submissions %v, want just %v", submitted, want)
	}
	if len(checked) != 0 || len(invalid) != 0 || len(dom.QueryAll(`[role="alert"]`)) != 0 {
		t.Fatalf("got checks %v and errors %v, want no inactive fields", checked, invalid)
	}
	if state.Get("note") != "saved" || state.Get("qty") != "9" || state.Get("token") != "secret" {
		t.Errorf("got state %v, want inactive values preserved", state.Values())
	}
	disabled.Set(false)
	locked.Set(true)
	dom.Flush()
	for _, id := range []string{"#order-kind", "#order-qty", "#order-qty-inc", "#order-qty-dec"} {
		if _, ok := dom.QueryAll(id)[0].Attr("disabled"); !ok {
			t.Errorf("got enabled %s, want disabled by parent", id)
		}
	}
	form.Submit()
	locked.Set(false)
	busy.Set(true)
	dom.Flush()
	form.Submit()
	busy.Set(false)
	dom.Flush()
	if len(submitted) != 1 || len(checked) != 0 {
		t.Errorf("got submissions %v and checks %v while locked or busy, want unchanged", submitted, checked)
	}
	dom.QueryAll("#order-kind")[0].Input("custom")
	form.Submit()
	want := map[string]string{"kind": "custom", "note": "saved", "qty": "9"}
	if len(submitted) != 2 || !maps.Equal(submitted[1], want) || !slices.Equal(checked, []string{"note", "qty"}) {
		t.Errorf("got submissions %v and checks %v, want second submission %v and both checks", submitted, checked, want)
	}
}

func TestFormNumberEditAndSubmit(t *testing.T) {
	state := &FormState{}
	var submitted, edits, invalid []string
	dom := mountForm(t, FormOpts{
		State: state, ErrorSummary: true, ResetLabel: kit.Lit("Reset"),
		Fields: []Field{{Name: "qty", Label: kit.Lit("Quantity"), Kind: FieldNumber, Required: true,
			Min: kit.F(1), Max: kit.F(3), Step: 0.1}},
		OnChange:  func(name, s string) { edits = append(edits, name+"="+s) },
		OnInvalid: func(names []string) { invalid = names },
		OnSubmit: func(values map[string]string) map[string]kit.Text {
			submitted = append(submitted, values["qty"])
			return nil
		},
	})
	user := testkit.NewUser(dom.Env())
	input := dom.QueryAll("#order-qty")[0]
	if got := input.Value(); got != "" {
		t.Fatalf("got initial number %q, want empty", got)
	}
	user.Click(input)
	input.Input("1.20")
	input.Submit()
	if !slices.Equal(submitted, []string{"1.20"}) {
		t.Fatalf("got submissions %q before blur, want [1.20]", submitted)
	}
	user.Clear(input)
	user.Tab()
	if input.Value() != "" || state.Get("qty") != "" {
		t.Fatalf("got text %q and state %q after clearing and blur, want empty", input.Value(), state.Get("qty"))
	}
	input.Submit()
	if len(submitted) != 1 || !slices.Equal(invalid, []string{"qty"}) || dom.FocusedID() != "order-qty" {
		t.Errorf("got submissions %q, invalid %v, focus %q, want one submission and invalid quantity focused", submitted, invalid, dom.FocusedID())
	}
	if !strings.Contains(dom.Text(), "This field is required.") || len(dom.QueryAll(`[role="alert"]`)) != 1 {
		t.Errorf("got %q, want required error and summary", dom.Text())
	}
	dom.QueryAll("#order-qty-inc")[0].Click()
	if got := state.Get("qty"); got != "1" || input.Value() != got || len(dom.QueryAll(`[role="alert"]`)) != 0 {
		t.Errorf("got state %q and text %q, want step to minimum and summary cleared", got, dom.Text())
	}
	input.Submit()
	if want := []string{"1.20", "1"}; !slices.Equal(submitted, want) {
		t.Errorf("got submissions %q, want %q", submitted, want)
	}
	if want := []string{"qty=1.20", "qty=", "qty=1"}; !slices.Equal(edits, want) {
		t.Errorf("got edits %q, want %q", edits, want)
	}
	state.Set("qty", "1.00")
	dom.Flush()
	if got := input.Value(); got != "1.00" || len(edits) != 3 {
		t.Errorf("got value %q and edits %q, want external 1.00 and no extra edit", got, edits)
	}
	state.Reset()
	dom.Flush()
	if got := input.Value(); got != "" {
		t.Errorf("got reset input %q, want empty", got)
	}
}

func TestFormNumberValidation(t *testing.T) {
	for _, tc := range []struct {
		name, value, wantError string
	}{
		{"minimum", "0.99", "Enter 1 or more."},
		{"maximum", "3.01", "Enter 3 or less."},
		{"invalid", "1e", "Enter a number."},
		{"nonfinite", "NaN", "Enter a number."},
		{"infinite", "-Inf", "Enter a number."},
		{"overflow", "1e500", "Enter a number."},
		{"hexadecimal", "0x1p1", "Enter a number."},
		{"optional cleared", "", ""},
		{"lower bound", "1.00", ""},
		{"upper bound", "3", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got map[string]string
			dom := mountForm(t, FormOpts{
				Live: true,
				Fields: []Field{{Name: "qty", Label: kit.Lit("Quantity"), Kind: FieldNumber,
					Default: "2", Min: kit.F(1), Max: kit.F(3)}},
				OnSubmit: func(v map[string]string) map[string]kit.Text { got = v; return nil },
			})
			input := dom.QueryAll("#order-qty")[0]
			user := testkit.NewUser(dom.Env())
			user.Click(input)
			input.Input(tc.value)
			if !strings.Contains(dom.Text(), tc.wantError) {
				t.Errorf("got live text %q, want %q", dom.Text(), tc.wantError)
			}
			input.Change(tc.value)
			user.Tab()
			input.Submit()
			if tc.wantError != "" {
				if got != nil || !strings.Contains(dom.Text(), tc.wantError) {
					t.Errorf("got submission %v and text %q, want rejected with %q", got, dom.Text(), tc.wantError)
				}
			} else if want := map[string]string{"qty": tc.value}; !maps.Equal(got, want) {
				t.Errorf("got submission %v, want %v", got, want)
			}
		})
	}
}

func TestFormSummaryTracksEligibleErrors(t *testing.T) {
	state := NewFormState(nil)
	hide, disable := rx.New(false), rx.New(false)
	var invalid []string
	dom := mountForm(t, FormOpts{
		State: state, ErrorSummary: true, ResetLabel: kit.Lit("Reset"),
		Fields: []Field{
			{Name: "z", Label: kit.Lit("Zone"), Hidden: func(t *rx.Track, _ func(string) string) bool { return hide.Get(t) }},
			{Name: "a", Label: kit.Lit("Area"), Disabled: disable.Get},
		},
		OnSubmit: func(map[string]string) map[string]kit.Text {
			return map[string]kit.Text{"a": kit.Lit("Check area"), "z": kit.Lit("Check zone"), "missing": kit.Lit("Other")}
		},
		OnInvalid: func(names []string) { invalid = names },
	})
	form := dom.QueryAll("form")[0]
	form.Submit()
	if !slices.Equal(invalid, []string{"z", "a"}) || !strings.Contains(dom.Text(), "Fields to fix: 2") {
		t.Fatalf("got invalid %v, text %q, want two errors in field order", invalid, dom.Text())
	}
	hide.Set(true)
	dom.Flush()
	if strings.Contains(dom.Text(), "Zone") || !strings.Contains(dom.Text(), "Fields to fix: 1") {
		t.Errorf("got %q, want only area error", dom.Text())
	}
	disable.Set(true)
	dom.Flush()
	if len(dom.QueryAll(`[role="alert"]`)) != 0 || strings.Contains(dom.Text(), "Check area") {
		t.Errorf("got %q, want no errors for inactive fields", dom.Text())
	}
	form.Submit()
	if !state.Error(rx.Untracked(), "z").Zero() || !state.Error(rx.Untracked(), "a").Zero() {
		t.Error("got retained server errors for excluded fields, want no errors")
	}
	disable.Set(false)
	hide.Set(false)
	dom.Flush()
	form.Submit()
	state.Reset()
	dom.Flush()
	if len(dom.QueryAll(`[role="alert"]`)) != 0 {
		t.Errorf("got summary after external reset %q, want none", dom.Text())
	}
	form.Submit()
	dom.ByRole("button", "Reset").Click()
	if len(dom.QueryAll(`[role="alert"]`)) != 0 {
		t.Errorf("got summary after reset button %q, want none", dom.Text())
	}
}

func TestFormDefaultsSurviveRemount(t *testing.T) {
	state := NewFormState(map[string]string{"empty": "", "initial": "7.00"})
	fields := []Field{
		{Name: "empty", Kind: FieldNumber, Label: kit.Lit("Empty"), Default: "9"},
		{Name: "initial", Kind: FieldNumber, Label: kit.Lit("Initial"), Default: "8"},
		{Name: "other", Kind: FieldNumber, Label: kit.Lit("Other"), Default: "2"},
		{Name: "range", Kind: FieldSlider, Label: kit.Lit("Range"), Min: kit.F(3), Max: kit.F(8)},
	}
	opts := FormOpts{State: state, Fields: fields, OnSubmit: func(map[string]string) map[string]kit.Text { return nil }}
	want := map[string]string{"empty": "", "initial": "7.00", "other": "2", "range": "3"}
	t.Run("first mount", func(t *testing.T) {
		dom := mountForm(t, opts)
		if got := state.Values(); !maps.Equal(got, want) {
			t.Fatalf("got initial values %v, want %v", got, want)
		}
		dom.QueryAll("#order-initial")[0].Input("4")
		dom.QueryAll("#order-other")[0].Input("")
	})
	dom := mountForm(t, opts)
	if state.Get("initial") != "4" || state.Get("other") != "" {
		t.Errorf("got values %v, want edits retained after remount", state.Values())
	}
	state.Reset()
	dom.Flush()
	if got := state.Values(); !maps.Equal(got, want) {
		t.Errorf("got reset values %v, want %v", got, want)
	}
	for name, v := range want {
		if got := dom.QueryAll("#order-" + name)[0].Value(); got != v {
			t.Errorf("got reset control %s=%q, want %q", name, got, v)
		}
	}
}

func TestFormSummaryFocusWithStructuredNames(t *testing.T) {
	dom := mountForm(t, FormOpts{
		ErrorSummary: true,
		Fields: []Field{
			{Name: "items[0].code", Label: kit.Lit("Code"), Required: true},
			{Name: "items[0].qty", Label: kit.Lit("Quantity"), Kind: FieldNumber, Required: true},
		},
		OnSubmit: func(map[string]string) map[string]kit.Text { return nil },
	})
	dom.QueryAll("form")[0].Submit()
	if got := dom.FocusedID(); got != "order-items[0].code" {
		t.Errorf("got focus %q, want first invalid field", got)
	}
	dom.ByRole("button", "Quantity").Click()
	if got := dom.FocusedID(); got != "order-items[0].qty" {
		t.Errorf("got focus %q, want quantity", got)
	}
	dom.QueryAll("input")[0].Input("A")
	if !strings.Contains(dom.Text(), "Fields to fix: 1") || len(dom.QueryAll(`[role="alert"] button`)) != 1 {
		t.Errorf("got %q, want just the remaining quantity error", dom.Text())
	}
}
