//go:build !js || !wasm

package widgets

import (
	"context"
	"maps"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWerks/validate"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

type formTestValues map[string]string

type formTestOptions struct {
	Values             formTestValues
	Fields             []Field
	Locked             rx.Getter[bool]
	Busy               rx.Getter[bool]
	Live, ErrorSummary bool
	ResetLabel         kit.Text
	OnSubmit           func(context.Context, formTestValues) error
	OnInvalid          func([]string)
	OnChange           func(string, string)
}

func formTestModel(ctx context.Context, initial formTestValues, fields []Field) (*validate.TypedForm[formTestValues], []FormField[formTestValues]) {
	if initial == nil {
		initial = make(formTestValues)
	}
	model := validate.NewTypedForm(ctx, maps.Clone(initial))
	bound := make([]FormField[formTestValues], 0, len(fields))
	for _, field := range fields {
		if field.Name == "" {
			bound = append(bound, FormField[formTestValues]{Field: field})
			continue
		}
		name := field.Name
		registered := validate.RegisterField(model, name, rx.NewLens(
			func(values formTestValues) string { return values[name] },
			func(values *formTestValues, value string) {
				updated := maps.Clone(*values)
				updated[name] = value
				*values = updated
			},
		))
		adapter := registered.StringAdapter(func(value string) (string, error) { return value, nil }, func(value string) string { return value })
		bound = append(bound, FormField[formTestValues]{Field: field, Binding: BindTypedField(adapter)})
	}
	return model, bound
}

func mountForm(t *testing.T, o formTestOptions) (*testkit.TestDOM, *validate.TypedForm[formTestValues]) {
	t.Helper()
	var model *validate.TypedForm[formTestValues]
	var fields []FormField[formTestValues]
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		model, fields = formTestModel(ctx, o.Values, o.Fields)
		return Form(ctx, FormOpts[formTestValues]{
			Common: kit.Common{ID: "order", Disabled: o.Locked}, Model: model,
			Fields: fields, Busy: o.Busy, Live: o.Live, ErrorSummary: o.ErrorSummary,
			ResetLabel: o.ResetLabel, OnSubmit: o.OnSubmit, OnInvalid: o.OnInvalid,
			OnChange: o.OnChange,
		})
	})
	return dom, model
}

func TestFormSubmitUsesWholeModelAndSkipsInactiveValidation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		initial := formTestValues{"token": "secret", "kind": "basic", "note": "saved", "qty": "9"}
		disabled, locked, busy := rx.New(true), rx.New(false), rx.New(false)
		var snapshots []formTestValues
		var checked []string
		validateField := func(name string) func(string, func(string) string) kit.Text {
			return func(string, func(string) string) kit.Text { checked = append(checked, name); return kit.Text{} }
		}
		dom, model := mountForm(t, formTestOptions{
			Values: initial, Locked: locked.Get, Busy: busy.Get, ErrorSummary: true,
			Fields: []Field{
				{Name: "title", Kind: FieldHeading, Label: kit.Lit("Details")},
				{Name: "kind", Label: kit.Lit("Kind")},
				{Name: "note", Label: kit.Lit("Note"), Validate: validateField("note"), Hidden: func(_ *rx.Track, values func(string) string) bool { return values("kind") != "custom" }},
				{Name: "qty", Kind: FieldNumber, Label: kit.Lit("Quantity"), Disabled: disabled.Get, Validate: validateField("qty")},
			},
			OnSubmit: func(_ context.Context, values formTestValues) error {
				snapshots = append(snapshots, maps.Clone(values))
				return nil
			},
		})
		form := dom.QueryAll("form")[0]
		form.Submit()
		synctest.Wait()
		want := maps.Clone(initial)
		if len(snapshots) != 1 || !maps.Equal(snapshots[0], want) {
			t.Fatalf("got snapshots %v, want whole model %v", snapshots, want)
		}
		if len(checked) != 0 {
			t.Fatalf("got validation calls %v, want hidden and disabled fields skipped", checked)
		}
		disabled.Set(false)
		locked.Set(true)
		dom.Flush()
		form.Submit()
		locked.Set(false)
		busy.Set(true)
		dom.Flush()
		form.Submit()
		busy.Set(false)
		dom.Flush()
		if len(snapshots) != 1 || len(checked) != 0 {
			t.Errorf("got snapshots %v and checks %v while locked or busy, want unchanged", snapshots, checked)
		}
		dom.QueryAll("#order-kind")[0].Input("custom")
		form.Submit()
		synctest.Wait()
		want["kind"] = "custom"
		if len(snapshots) != 2 || !maps.Equal(snapshots[1], want) || !slices.Equal(checked, []string{"note", "qty"}) {
			t.Errorf("got snapshots %v and checks %v, want whole snapshot %v and active field checks", snapshots, checked, want)
		}
		if model.Peek()["token"] != "secret" {
			t.Error("whole model lost an unrendered record value")
		}
	})
}

func TestFormNumberEditValidationAndSubmit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var submitted []formTestValues
		var edits, invalid []string
		dom, model := mountForm(t, formTestOptions{
			ErrorSummary: true, ResetLabel: kit.Lit("Reset"), Fields: []Field{{Name: "qty", Label: kit.Lit("Quantity"), Kind: FieldNumber, Required: true, Min: kit.F(1), Max: kit.F(3), Step: 0.1}},
			OnChange: func(name, value string) { edits = append(edits, name+"="+value) }, OnInvalid: func(names []string) { invalid = names },
			OnSubmit: func(_ context.Context, values formTestValues) error {
				submitted = append(submitted, maps.Clone(values))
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
		synctest.Wait()
		if len(submitted) != 1 || submitted[0]["qty"] != "1.20" {
			t.Fatalf("got submissions %v before blur, want accepted 1.20", submitted)
		}
		user.Clear(input)
		user.Tab()
		if input.Value() != "" || model.Peek()["qty"] != "" {
			t.Fatalf("got text %q and model %q after clearing, want empty", input.Value(), model.Peek()["qty"])
		}
		input.Submit()
		if len(submitted) != 1 || !slices.Equal(invalid, []string{"qty"}) || dom.FocusedID() != "order-qty" {
			t.Errorf("got submissions %v, invalid %v, focus %q, want required quantity focused", submitted, invalid, dom.FocusedID())
		}
		if !strings.Contains(dom.Text(), "This field is required.") || len(dom.QueryAll(`[role="alert"]`)) != 1 {
			t.Errorf("got %q, want required error and summary", dom.Text())
		}
		dom.QueryAll("#order-qty-inc")[0].Click()
		if got := model.Peek()["qty"]; got != "1" || input.Value() != got || len(dom.QueryAll(`[role="alert"]`)) != 0 {
			t.Errorf("got model %q and text %q, want minimum and cleared summary", got, dom.Text())
		}
		input.Submit()
		synctest.Wait()
		if len(submitted) != 2 || submitted[1]["qty"] != "1" {
			t.Errorf("got submissions %v, want valid minimum", submitted)
		}
		if want := []string{"qty=1.20", "qty=", "qty=1"}; !slices.Equal(edits, want) {
			t.Errorf("got edits %q, want %q", edits, want)
		}
	})
}

func TestFormNumberValidation(t *testing.T) {
	for _, tc := range []struct{ name, value, wantError string }{
		{"minimum", "0.99", "Enter 1 or more."}, {"maximum", "3.01", "Enter 3 or less."}, {"invalid", "1e", "Enter a number."},
		{"nonfinite", "NaN", "Enter a number."}, {"infinite", "-Inf", "Enter a number."}, {"overflow", "1e500", "Enter a number."},
		{"hexadecimal", "0x1p1", "Enter a number."}, {"optional cleared", "", ""}, {"lower bound", "1.00", ""}, {"upper bound", "3", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var got formTestValues
				dom, _ := mountForm(t, formTestOptions{Live: true, Values: formTestValues{"qty": "2"}, Fields: []Field{{Name: "qty", Label: kit.Lit("Quantity"), Kind: FieldNumber, Min: kit.F(1), Max: kit.F(3)}}, OnSubmit: func(_ context.Context, values formTestValues) error { got = maps.Clone(values); return nil }})
				input := dom.QueryAll("#order-qty")[0]
				user := testkit.NewUser(dom.Env())
				user.Click(input)
				input.Input(tc.value)
				if tc.wantError != "" && !strings.Contains(dom.Text(), tc.wantError) {
					t.Errorf("got live text %q, want %q", dom.Text(), tc.wantError)
				}
				input.Change(tc.value)
				user.Tab()
				input.Submit()
				if tc.wantError != "" {
					if got != nil || !strings.Contains(dom.Text(), tc.wantError) {
						t.Errorf("got submission %v and text %q, want rejection with %q", got, dom.Text(), tc.wantError)
					}
				} else {
					synctest.Wait()
					if got == nil || got["qty"] != tc.value {
						t.Errorf("got submission %v, want qty %q", got, tc.value)
					}
				}
			})
		})
	}
}

type formTestFieldErrors map[string]string

func (e formTestFieldErrors) Error() string                  { return "save rejected" }
func (e formTestFieldErrors) FieldErrors() map[string]string { return e }

func TestFormSummaryTracksEligibleErrors(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hide, disable := rx.New(false), rx.New(false)
		dom, model := mountForm(t, formTestOptions{Values: formTestValues{"z": "", "a": ""}, ErrorSummary: true, ResetLabel: kit.Lit("Reset"),
			Fields: []Field{{Name: "z", Label: kit.Lit("Zone"), Hidden: func(t *rx.Track, _ func(string) string) bool { return hide.Get(t) }}, {Name: "a", Label: kit.Lit("Area"), Disabled: disable.Get}},
			OnSubmit: func(context.Context, formTestValues) error {
				return formTestFieldErrors{"a": "Check area", "z": "Check zone", "missing": "Other"}
			},
		})
		form := dom.QueryAll("form")[0]
		form.Submit()
		synctest.Wait()
		if !strings.Contains(dom.Text(), "Fields to fix: 2") {
			t.Fatalf("got %q, want two eligible server errors", dom.Text())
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
		synctest.Wait()
		if got := model.Peek(); got["z"] != "" || got["a"] != "" {
			t.Errorf("got whole model %v, want values preserved", got)
		}
		disable.Set(false)
		hide.Set(false)
		dom.Flush()
		form.Submit()
		synctest.Wait()
		dom.ByRole("button", "Reset").Click()
		dom.Flush()
		if len(dom.QueryAll(`[role="alert"]`)) != 0 {
			t.Errorf("got summary after reset %q, want none", dom.Text())
		}
	})
}

func TestFormDefaultsSurviveRemount(t *testing.T) {
	ctx := context.Background()
	model, fields := formTestModel(ctx, formTestValues{"empty": "", "initial": "7.00", "other": "2", "range": "3"}, []Field{
		{Name: "empty", Kind: FieldNumber, Label: kit.Lit("Empty"), Default: "9"}, {Name: "initial", Kind: FieldNumber, Label: kit.Lit("Initial"), Default: "8"},
		{Name: "other", Kind: FieldNumber, Label: kit.Lit("Other"), Default: "2"}, {Name: "range", Kind: FieldSlider, Label: kit.Lit("Range"), Min: kit.F(3), Max: kit.F(8)},
	})
	want := formTestValues{"empty": "", "initial": "7.00", "other": "2", "range": "3"}
	mount := func() *testkit.TestDOM {
		return testkit.Mount(t, func(ctx context.Context) h.Node {
			return Form(ctx, FormOpts[formTestValues]{Common: kit.Common{ID: "order"}, Model: model, Fields: fields})
		})
	}
	dom := mount()
	if got := model.Peek(); !maps.Equal(got, want) {
		t.Fatalf("got initial values %v, want %v", got, want)
	}
	dom.QueryAll("#order-initial")[0].Input("4")
	dom.QueryAll("#order-other")[0].Input("")
	dom = mount()
	if got := model.Peek(); got["initial"] != "4" || got["other"] != "" {
		t.Errorf("got values %v, want edits retained after remount", got)
	}
	model.Reset()
	dom.Flush()
	if got := model.Peek(); !maps.Equal(got, want) {
		t.Errorf("got reset values %v, want %v", got, want)
	}
	for name, value := range want {
		if got := dom.QueryAll("#order-" + name)[0].Value(); got != value {
			t.Errorf("got reset control %s=%q, want %q", name, got, value)
		}
	}
}

func TestFormSummaryFocusWithStructuredNames(t *testing.T) {
	dom, _ := mountForm(t, formTestOptions{ErrorSummary: true, Fields: []Field{{Name: "items[0].code", Label: kit.Lit("Code"), Required: true}, {Name: "items[0].qty", Label: kit.Lit("Quantity"), Kind: FieldNumber, Required: true}}})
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
