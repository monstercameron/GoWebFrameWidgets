//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWerks/validate"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

type typedFormIssueRecord struct {
	Price  float64
	Active bool
	Date   string
}

type typedFormIssueFieldError struct{}

func (typedFormIssueFieldError) Error() string { return "rejected" }
func (typedFormIssueFieldError) FieldErrors() map[string]string {
	return map[string]string{"price": "price was rejected"}
}

func TestTypedFormRendersBoundNumberCheckboxAndDate(t *testing.T) {
	ctx := context.Background()
	initial := typedFormIssueRecord{Price: 12.5, Active: true, Date: "2026-12-20"}
	model := validate.NewTypedForm(ctx, initial)
	price := validate.RegisterField(model, "price", rx.NewLens(func(v typedFormIssueRecord) float64 { return v.Price }, func(v *typedFormIssueRecord, n float64) { v.Price = n }))
	active := validate.RegisterField(model, "active", rx.NewLens(func(v typedFormIssueRecord) bool { return v.Active }, func(v *typedFormIssueRecord, b bool) { v.Active = b }))
	date := validate.RegisterField(model, "date", rx.NewLens(func(v typedFormIssueRecord) string { return v.Date }, func(v *typedFormIssueRecord, s string) { v.Date = s }))
	dateAdapter := date.StringAdapter(func(s string) (string, error) { return s, nil }, func(s string) string { return s })
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return TypedForm(ctx, TypedFormOpts[typedFormIssueRecord]{Model: model, Form: FormOpts{Common: kit.Common{ID: "typed"}}, Fields: []TypedFormField[typedFormIssueRecord]{
			{Field: Field{Name: "price", Kind: FieldNumber, Label: kit.Lit("Price")}, Binding: BindTypedField(validate.FloatFieldAdapter(price))},
			{Field: Field{Name: "active", Kind: FieldCheckbox, Label: kit.Lit("Active")}, Binding: BindTypedField(active.StringAdapter(func(s string) (bool, error) { return s == "true", nil }, func(v bool) string {
				if v {
					return "true"
				}
				return ""
			}))},
			{Field: Field{Name: "date", Kind: FieldDate, Label: kit.Lit("Date")}, Binding: BindTypedField(dateAdapter)},
		}})
	})
	if len(dom.QueryAll("form")) != 1 {
		t.Fatal("typed form did not render")
	}
	dom.QueryAll("#typed-price")[0].Input("13.25")
	testkit.NewUser(dom.Env()).Click(dom.QueryAll("#typed-active")[0])
	dom.QueryAll("#typed-date")[0].Input("2026-12-21")
	got := model.Peek()
	if got.Price != 13.25 || got.Active || got.Date != "2026-12-21" {
		t.Fatalf("got typed record %+v, want updated number, checkbox and date", got)
	}
}

func TestTypedFormBindingPreservesModelDuringIncompleteEdit(t *testing.T) {
	ctx := context.Background()
	model := validate.NewTypedForm(ctx, typedFormIssueRecord{Price: 12.5, Active: true, Date: "2026-12-20"})
	price := validate.RegisterField(model, "price", rx.NewLens(func(v typedFormIssueRecord) float64 { return v.Price }, func(v *typedFormIssueRecord, n float64) { v.Price = n }))
	adapter := validate.FloatFieldAdapter(price)
	binding := BindTypedField(adapter)
	binding.Set("12e")
	if got := model.Peek().Price; got != 12.5 {
		t.Fatalf("got model price %v, want 12.5 while edit is incomplete", got)
	}
	if got := binding.Error(rx.Untracked()); got == "" {
		t.Fatal("incomplete edit did not set a parse error")
	}
	binding.Set("13.75")
	if got := binding.Error(rx.Untracked()); got != "" {
		t.Fatalf("got error %q after correcting the number, want none", got)
	}
	if got := model.Peek().Price; got != 13.75 {
		t.Fatalf("got model price %v, want 13.75 after valid edit", got)
	}
}

func TestTypedFormAsyncSubmitUsesAcceptedSnapshot(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := context.Background()
		model := validate.NewTypedForm(ctx, typedFormIssueRecord{Price: 12.5})
		price := validate.RegisterField(model, "price", rx.NewLens(func(v typedFormIssueRecord) float64 { return v.Price }, func(v *typedFormIssueRecord, n float64) { v.Price = n }))
		started := make(chan float64, 1)
		release := make(chan error, 1)
		dom := testkit.Mount(t, func(ctx context.Context) h.Node {
			return TypedForm(ctx, TypedFormOpts[typedFormIssueRecord]{Model: model, OnSubmit: func(_ context.Context, snapshot typedFormIssueRecord) error {
				started <- snapshot.Price
				return <-release
			}, Form: FormOpts{
				Common: kit.Common{ID: "typed-save"}, ResetLabel: kit.Lit("Reset"),
				OnSubmit: func(map[string]string) map[string]kit.Text {
					t.Error("typed submit also invoked a metadata callback")
					return nil
				},
				OnSubmitAsync: func(context.Context, map[string]string) error {
					t.Error("typed submit dispatched two saves")
					return nil
				},
			}, Fields: []TypedFormField[typedFormIssueRecord]{{Field: Field{Name: "price", Kind: FieldNumber, Label: kit.Lit("Price")}, Binding: BindTypedField(validate.FloatFieldAdapter(price))}}})
		})
		form := dom.QueryAll("form")[0]
		form.Submit()
		if got := <-started; got != 12.5 {
			t.Fatalf("got submitted snapshot %v, want 12.5", got)
		}
		price.Set(99)
		close(release)
		synctest.Wait()
		if got := model.Peek().Price; got != 99 {
			t.Fatalf("got model value %v after successful save, want later edit 99", got)
		}
		if state := dom.QueryAll(`[aria-busy="true"]`); len(state) != 0 {
			t.Fatalf("got %d busy markers after save, want none", len(state))
		}
	})
}

func TestTypedFormAsyncErrorsApplyOnlyToCurrentTask(t *testing.T) {
	for _, tc := range []struct {
		name      string
		reset     bool
		edit      bool
		wantError string
	}{
		{name: "current rejection", wantError: "price was rejected"},
		{name: "reset makes response stale", reset: true},
		{name: "edit makes response stale", edit: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx := context.Background()
				model := validate.NewTypedForm(ctx, typedFormIssueRecord{Price: 12.5})
				price := validate.RegisterField(model, "price", rx.NewLens(func(v typedFormIssueRecord) float64 { return v.Price }, func(v *typedFormIssueRecord, n float64) { v.Price = n }))
				binding := BindTypedField(validate.FloatFieldAdapter(price))
				release := make(chan error, 1)
				started := make(chan struct{})
				dom := testkit.Mount(t, func(ctx context.Context) h.Node {
					return TypedForm(ctx, TypedFormOpts[typedFormIssueRecord]{Model: model, OnSubmit: func(context.Context, typedFormIssueRecord) error {
						close(started)
						return <-release
					}, Form: FormOpts{
						Common: kit.Common{ID: "typed-save"}, ResetLabel: kit.Lit("Reset"),
						OnSubmit: func(map[string]string) map[string]kit.Text {
							t.Error("typed submit also invoked a metadata callback")
							return nil
						},
						OnSubmitAsync: func(context.Context, map[string]string) error {
							t.Error("typed submit dispatched two saves")
							return nil
						},
					}, Fields: []TypedFormField[typedFormIssueRecord]{{Field: Field{Name: "price", Kind: FieldNumber, Label: kit.Lit("Price")}, Binding: binding}}})
				})
				dom.QueryAll("form")[0].Submit()
				<-started
				if tc.reset {
					dom.ByRole("button", "Reset").Click()
				}
				if tc.edit {
					binding.Set("14.75")
				}
				release <- typedFormIssueFieldError{}
				synctest.Wait()
				if got := price.Error(rx.Untracked()); got != tc.wantError {
					t.Fatalf("got field error %q, want %q", got, tc.wantError)
				}
				if tc.wantError != "" && !strings.Contains(dom.HTML(), tc.wantError) {
					t.Errorf("numeric field did not display the server error %q", tc.wantError)
				}
				if tc.reset && model.Peek().Price != 12.5 {
					t.Fatalf("got reset value %v, want 12.5", model.Peek().Price)
				}
				if tc.edit && model.Peek().Price != 14.75 {
					t.Fatalf("got edited value %v, want 14.75", model.Peek().Price)
				}
			})
		})
	}
}
