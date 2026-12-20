//go:build !js || !wasm

package widgets

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWerks/validate"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestFormAsyncResetRejectsStaleResult(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started := make(chan context.Context, 1)
		release := make(chan error, 1)
		dom, model := mountForm(t, formTestOptions{ResetLabel: kit.Lit("Reset"), Values: formTestValues{"name": "before"}, Fields: []Field{{Name: "name", Label: kit.Lit("Name"), Required: true}},
			OnSubmit: func(ctx context.Context, _ formTestValues) error { started <- ctx; return <-release },
		})
		dom.QueryAll("form")[0].Submit()
		save := <-started
		dom.ByRole("button", "Reset").Click()
		if !errors.Is(save.Err(), context.Canceled) {
			t.Fatalf("got save context error %v after reset, want canceled", save.Err())
		}
		release <- errors.New("stale save failed")
		synctest.Wait()
		if got := model.Peek()["name"]; got != "before" {
			t.Fatalf("got reset value %q, want before", got)
		}
		if len(dom.QueryAll(`[aria-busy="true"]`)) != 0 {
			t.Fatal("stale result left the form busy")
		}
		if len(dom.QueryAll(`[role="alert"]`)) != 0 {
			t.Fatal("stale result added an error after reset")
		}
	})
}

func TestFormAsyncSubmissionIsNonBlockingAndMapsErrors(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started := make(chan struct{})
		release := make(chan error, 1)
		var calls atomic.Int32
		dom, _ := mountForm(t, formTestOptions{Values: formTestValues{"name": "gauge"}, Fields: []Field{{Name: "name", Label: kit.Lit("Name"), Required: true}},
			OnSubmit: func(_ context.Context, values formTestValues) error {
				calls.Add(1)
				if values["name"] != "gauge" {
					t.Errorf("got snapshot %v, want name gauge", values)
				}
				close(started)
				return <-release
			},
		})
		form := dom.QueryAll("form")[0]
		form.Submit()
		<-started
		if len(dom.QueryAll(`[aria-busy="true"]`)) == 0 {
			t.Fatal("async submission did not set busy")
		}
		form.Submit()
		if got := calls.Load(); got != 1 {
			t.Fatalf("got %d submissions while busy, want 1", got)
		}
		release <- errors.New("save failed")
		synctest.Wait()
		if len(dom.QueryAll(`[aria-busy="true"]`)) != 0 || len(dom.QueryAll(`[role="alert"]`)) == 0 {
			t.Fatal("rejected save did not clear busy and show a form error")
		}
	})
}

func TestFormCustomRendererSharesModelAndChangeLifecycle(t *testing.T) {
	ctx := context.Background()
	model, _ := formTestModel(ctx, formTestValues{"special": "start"}, nil)
	var binding FieldBinding
	changes := 0
	field := Field{Name: "special", Label: kit.Lit("Special"), Render: func(_ context.Context, value FieldBinding) h.Node { binding = value; return h.Span() }}
	testkitMountFormWithFields(t, model, []FormField[formTestValues]{{Field: field, Binding: BindTypedField(formTestStringAdapter(model, "special"))}}, func(string, string) { changes++ })
	if binding.ID != "order-special" || binding.Error == nil || binding.Ref == nil || binding.Value.Peek() != "start" {
		t.Fatalf("got incomplete custom binding %+v", binding)
	}
	binding.Set("edited")
	if got := model.Peek()["special"]; got != "edited" || changes != 1 {
		t.Errorf("got model value %q and %d changes, want edited and one change", got, changes)
	}
}

func formTestStringAdapter(model *validate.TypedForm[formTestValues], name string) *validate.StringFieldAdapter[formTestValues, string] {
	field := validate.RegisterField(model, name, rx.NewLens(
		func(values formTestValues) string { return values[name] },
		func(values *formTestValues, value string) {
			updated := make(formTestValues, len(*values)+1)
			for key, current := range *values {
				updated[key] = current
			}
			updated[name] = value
			*values = updated
		},
	))
	return field.StringAdapter(func(value string) (string, error) { return value, nil }, func(value string) string { return value })
}

func testkitMountFormWithFields(t *testing.T, model *validate.TypedForm[formTestValues], fields []FormField[formTestValues], onChange func(string, string)) *testkit.TestDOM {
	t.Helper()
	return testkit.Mount(t, func(ctx context.Context) h.Node {
		return Form(ctx, FormOpts[formTestValues]{Common: kit.Common{ID: "order"}, Model: model, Fields: fields, Live: true, OnChange: onChange})
	})
}
