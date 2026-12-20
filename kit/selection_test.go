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

func TestDynamicOptionsRefreshSameKey(t *testing.T) {
	v := rx.New("b")
	rows := rx.NewEqual([]Option{{Value: "a", Label: Lit("Alpha")}, {Value: "b", Label: Lit("Beta")}}, nil)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Select(ctx, SelectOpts{Common: Common{ID: "pick"}, Label: Lit("Pick"), Value: v, Clearable: true, OptionsFn: rows.Get})
	})
	rows.Set([]Option{{Value: "b", Label: Lit("Updated"), Disabled: true, Attrs: []h.Item{h.TestID("new")}}})
	dom.Flush()
	if got := dom.QueryAll("option"); len(got) != 2 || got[1].Text() != "Updated" || !dom.ByTestID("new").Exists() {
		t.Fatalf("options not refreshed: %s", dom.HTML())
	}
	if _, ok := dom.ByTestID("new").Attr("disabled"); !ok {
		t.Error("updated option should be disabled")
	}
	if got := dom.QueryAll("#pick")[0].Value(); got != "b" {
		t.Errorf("selection %q, want b", got)
	}
	dom.QueryAll("#pick-clear")[0].Click()
	if v.Peek() != "" {
		t.Error("clear did not reset dynamic select")
	}
}

func TestDisabledLocalButtonHasNoDestination(t *testing.T) {
	disabled, busy := rx.New(false), rx.New(false)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(Button(ctx, ButtonOpts{Common: Common{ID: "path", Disabled: disabled.Get}, Busy: busy.Get, Label: Lit("Path"), Href: "/local"}),
			Button(ctx, ButtonOpts{Common: Common{ID: "blank"}, Label: Lit("New tab"), Href: "/local", Target: "_blank"}))
	})
	for _, tc := range [][2]bool{{false, false}, {true, false}, {false, true}, {false, false}} {
		disabled.Set(tc[0])
		busy.Set(tc[1])
		dom.Flush()
		got, _ := dom.QueryAll("#path")[0].Attr("href")
		if (got == "") != (tc[0] || tc[1]) {
			t.Errorf("disabled/busy %v, got href %q", tc, got)
		}
	}
	if href, _ := dom.QueryAll("#blank")[0].Attr("href"); href != "/local" {
		t.Errorf("targeted path %q, want /local", href)
	}
}

func TestSelectionSync(t *testing.T) {
	for _, kind := range []string{"native", "searchable", "combobox"} {
		t.Run(kind, func(t *testing.T) {
			value := rx.New("a")
			disabled, invalid := rx.New(false), rx.New(false)
			var calls []string
			dom := testkit.Mount(t, func(ctx context.Context) h.Node {
				c := Common{ID: "pick", Disabled: disabled.Get}
				options := []Option{{Label: Lit("Alpha"), Value: "a"}, {Label: Lit("Beta"), Value: "b"}}
				change := func(v string) { calls = append(calls, v) }
				if kind == "combobox" {
					return Combobox(ctx, ComboboxOpts{Common: c, Value: value, Options: options, Label: Lit("Pick"), Invalid: invalid.Get, Error: Lit("Required"), OnChange: change})
				}
				return Select(ctx, SelectOpts{Common: c, Value: value, Options: options, Label: Lit("Pick"), Searchable: kind == "searchable", Clearable: true, Invalid: invalid.Get, Error: Lit("Required"), OnChange: change})
			})
			el := dom.QueryAll("#pick")[0]
			user := testkit.NewUser(dom.Env())
			check := func(want string) {
				t.Helper()
				dom.Flush()
				if got := el.Value(); got != want {
					t.Errorf("displayed %q, want %q", got, want)
				}
			}
			for _, tc := range []struct{ key, label string }{{"a", "Alpha"}, {"b", "Beta"}, {"", ""}, {"a", "Alpha"}} {
				value.Set(tc.key)
				if kind == "native" {
					check(tc.key)
				} else {
					check(tc.label)
				}
			}
			target, _ := el.Attr("aria-describedby")
			if got := dom.QueryAll("#" + target); len(got) != 1 || got[0].Text() != "" {
				t.Fatalf("missing empty error target %q", target)
			}
			if kind != "native" {
				el.Input("Be")
				invalid.Set(true)
				check("Be")
				if got := dom.QueryAll("#" + target)[0].Text(); got != "Required" {
					t.Errorf("error %q, want Required", got)
				}
				disabled.Set(true)
				check("Alpha")
				if got := len(dom.QueryAll("[role=listbox]")); got != 0 {
					t.Errorf("disabled popup count %d, want 0", got)
				}
			}
			if len(calls) > 0 {
				t.Errorf("programmatic changes emitted %q", calls)
			}
			if kind == "combobox" {
				return
			}
			disabled.Set(true)
			dom.Flush()
			clear := dom.QueryAll("#pick-clear")[0]
			user.Click(clear)
			if value.Peek() != "a" {
				t.Fatal("disabled clear changed value")
			}
			disabled.Set(false)
			dom.Flush()
			user.Click(clear)
			check("")
			user.Click(clear)
			if value.Peek() != "" || !slices.Equal(calls, []string{""}) {
				t.Errorf("got value %q, calls %q, want empty with one event", value.Peek(), calls)
			}
		})
	}
}
