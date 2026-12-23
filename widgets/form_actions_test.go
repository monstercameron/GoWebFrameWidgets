//go:build !js || !wasm

package widgets

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// mountFormWith mounts a form with one text field, changed by set.
func mountFormWith(t *testing.T, set func(*FormOpts[formTestValues])) *testkit.TestDOM {
	t.Helper()
	return testkit.Mount(t, func(ctx context.Context) h.Node {
		model, fields := formTestModel(ctx, nil, []Field{{Name: "name", Label: kit.Lit("Name")}})
		o := FormOpts[formTestValues]{Common: kit.Common{ID: "f"}, Model: model, Fields: fields,
			OnSubmit: func(context.Context, formTestValues) error { return nil }}
		set(&o)
		return Form(ctx, o)
	})
}

func TestFormActionsComeFirstAndNeverSubmit(t *testing.T) {
	pressed := 0
	list := []Action{{ID: "later", Label: kit.Lit("Not now"), Variant: kit.Ghost, OnClick: func() { pressed++ }}, {ID: "delete", Label: kit.Lit("Delete"), Form: "f"}}
	dom := mountFormWith(t, func(o *FormOpts[formTestValues]) {
		o.Actions, o.CancelLabel, o.ResetLabel = list, kit.Lit("Cancel"), kit.Lit("Reset")
	})
	var got []string
	for _, b := range dom.QueryAll("form button") {
		kind, _ := b.Attr("type")
		got = append(got, strings.TrimSpace(b.Text())+" "+kind)
		if _, has := b.Attr("form"); has {
			t.Errorf("got a form attribute on %q, want none", b.Text())
		}
	}
	want := []string{"Not now button", "Delete button", "Cancel button", "Reset button", "Submit submit"}
	if !slices.Equal(got, want) {
		t.Errorf("got buttons %q, want %q", got, want)
	}
	if list[1].Form != "f" {
		t.Error("the caller's list was changed")
	}
	dom.QueryAll("form button")[0].Click()
	if pressed != 1 {
		t.Errorf("got %d clicks reported, want 1", pressed)
	}
}

func TestFormActionsAreOffWhileBusy(t *testing.T) {
	busy, off := rx.New(false), rx.New(false)
	dom := mountFormWith(t, func(o *FormOpts[formTestValues]) {
		o.Busy, o.CancelLabel = busy.Get, kit.Lit("Cancel")
		o.Actions = []Action{{ID: "a", Label: kit.Lit("A")}, {ID: "b", Label: kit.Lit("B"), Disabled: off.Get}}
	})
	check := func(state string, want ...bool) {
		t.Helper()
		for i, b := range dom.QueryAll("form button")[:3] {
			_, got := b.Attr("disabled")
			if got != want[i] {
				t.Errorf("%s: got disabled %v for %q, want %v", state, got, b.Text(), want[i])
			}
		}
	}
	check("idle", false, false, false)
	busy.Set(true)
	dom.Flush()
	check("busy", true, true, false)
	busy.Set(false)
	off.Set(true)
	dom.Flush()
	check("one disabled by its own getter", false, true, false)
}

func TestFormRowOfButtons(t *testing.T) {
	summary := func(context.Context) h.Node { return h.P(h.ID("sum"), h.T("14 records")) }
	for _, tc := range []struct {
		name    string
		set     func(*FormOpts[formTestValues])
		buttons int
		sticky  bool
	}{
		{"plain", func(o *FormOpts[formTestValues]) {}, 1, false},
		{"sticky", func(o *FormOpts[formTestValues]) { o.StickyActions = true }, 1, true},
		{"no submit", func(o *FormOpts[formTestValues]) { o.HideSubmit, o.CancelLabel = true, kit.Lit("Cancel") }, 1, false},
		{"no buttons", func(o *FormOpts[formTestValues]) { o.HideSubmit = true }, 0, false},
		{"no buttons to stick", func(o *FormOpts[formTestValues]) { o.HideSubmit, o.StickyActions = true, true }, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			html := mountFormWith(t, func(o *FormOpts[formTestValues]) { tc.set(o); o.BeforeActions = summary }).HTML()
			if got := strings.Count(html, "<button"); got != tc.buttons {
				t.Errorf("got %d buttons, want %d", got, tc.buttons)
			}
			if got := strings.Contains(html, "data-form-sticky") && strings.Contains(html, "data-form-actions"); got != tc.sticky {
				t.Errorf("got sticky %v, want %v", got, tc.sticky)
			}
			field, sum := strings.Index(html, "<input"), strings.Index(html, `id="sum"`)
			if sum < field || tc.buttons > 0 && sum > strings.Index(html, "<button") {
				t.Errorf("BeforeActions is not between the fields and the buttons:\n%s", html)
			}
		})
	}
}

func TestFormActionsProblems(t *testing.T) {
	base := FormOpts[formTestValues]{OnSubmit: func(context.Context, formTestValues) error { return nil },
		Fields: []FormField[formTestValues]{{Field: Field{Name: "a", Label: kit.Lit("A")}}}}
	for _, tc := range []struct {
		name string
		set  func(*FormOpts[formTestValues])
		want string
	}{
		{"complete", func(o *FormOpts[formTestValues]) {
			o.Actions, o.StickyActions, o.HideSubmit = []Action{{Label: kit.Lit("Later")}}, true, true
		}, ""},
		{"no label", func(o *FormOpts[formTestValues]) { o.Actions = []Action{{ID: "x"}} }, "Actions[0] has no Label"},
		{"form", func(o *FormOpts[formTestValues]) { o.Actions = []Action{{Label: kit.Lit("X"), Form: "f"}} }, "Actions[0] sets Form"},
		{"nothing to stick", func(o *FormOpts[formTestValues]) { o.StickyActions, o.HideSubmit = true, true }, "StickyActions"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := base
			tc.set(&o)
			got := strings.Join(o.plain().problems(), "; ")
			if tc.want == "" && got != "" || !strings.Contains(got, tc.want) {
				t.Errorf("got problems %q, want %q", got, tc.want)
			}
		})
	}
}
