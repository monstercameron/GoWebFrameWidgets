//go:build !js || !wasm

package kit

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func TestButtonLeadingDrawsCallerIconAndNamesIconOnly(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Button(ctx, ButtonOpts{Common: Common{ID: "b"}, Label: Lit("Undo"), IconOnly: true,
			Leading: func(context.Context) h.Node { return h.Elem("svg", h.TestID("mark")) }})
	})
	if !dom.ByTestID("mark").Exists() {
		t.Fatalf("got no Leading icon in %s, want it inside the button", dom.HTML())
	}
	if got, _ := dom.ByRole("button", "Undo").Attr("aria-label"); got != "Undo" {
		t.Errorf("got aria-label %q on an icon-only button with Leading, want Undo", got)
	}
}

func TestButtonLocalHrefGoesThroughRouter(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(
			Button(ctx, ButtonOpts{Label: Lit("Floor"), Href: "/floor"}),
			Button(ctx, ButtonOpts{Label: Lit("Docs"), Href: "https://example.com/docs"}))
	})
	if got, _ := dom.ByRole("link", "Floor").Attr("href"); !strings.HasSuffix(got, "/floor") {
		t.Errorf("got href %q for an in-app path, want one ending /floor", got)
	}
	if got, _ := dom.ByRole("link", "Docs").Attr("href"); got != "https://example.com/docs" {
		t.Errorf("got href %q for a full URL, want it unchanged", got)
	}
}

func TestSelectOptionsFnFollowsTheSignal(t *testing.T) {
	n := rx.New(1)
	opts := func(t *rx.Track) []Option {
		out := []Option{{Value: "1", Label: Lit("D1")}}
		if n.Get(t) > 1 {
			out = append(out, Option{Value: "2", Label: Lit("D2"), Attrs: []h.Item{h.TestID("opt-2")}})
		}
		return out
	}
	value := rx.New("")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Select(ctx, SelectOpts{Label: Lit("Table"), Value: value, Placeholder: Lit("Choose"), OptionsFn: opts})
	})
	count := func() int { return len(dom.QueryAll("option")) }
	if got, want := count(), 2; got != want {
		t.Fatalf("got %d options before the change, want %d (placeholder and D1)", got, want)
	}
	n.Set(2)
	dom.Flush()
	if got, want := count(), 3; got != want {
		t.Fatalf("got %d options after the change, want %d", got, want)
	}
	if !dom.ByTestID("opt-2").Exists() {
		t.Errorf("got no Option.Attrs on the new option, want its test id")
	}
}

func TestSelectOptionsFnWithOptionsIsAProblem(t *testing.T) {
	o := SelectOpts{Label: Lit("T"), Value: rx.New(""), Options: []Option{{Value: "a", Label: Lit("A")}}, OptionsFn: func(*rx.Track) []Option { return nil }}
	if p := o.problems(); len(p) == 0 {
		t.Errorf("got no problems for OptionsFn with Options, want one")
	}
	only := SelectOpts{Label: Lit("T"), Value: rx.New(""), Placeholder: Lit("Choose"), OptionsFn: func(*rx.Track) []Option { return nil }}
	if p := only.problems(); len(p) != 0 {
		t.Errorf("got problems %v for a lone OptionsFn, want none", p)
	}
	only.Searchable = true
	if p := only.problems(); len(p) != 0 {
		t.Errorf("got problems %v for a searchable OptionsFn, want none", p)
	}
}

func TestSegmentedOptionAttrsReachTheOption(t *testing.T) {
	v := rx.New("a")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Segmented(ctx, SegmentedOpts{Label: Lit("Pick"), Value: v, Options: []Option{
			{Value: "a", Label: Lit("A"), Attrs: []h.Item{h.TestID("seg-a")}}, {Value: "b", Label: Lit("B")}}})
	})
	if !dom.ByTestID("seg-a").Exists() {
		t.Errorf("got no Option.Attrs on a segmented option in %s, want the test id", dom.HTML())
	}
}
