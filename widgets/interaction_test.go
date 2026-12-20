//go:build !js || !wasm

package widgets

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestLiveTree(t *testing.T) {
	locale, disabled := rx.New("en"), rx.New(false)
	calls := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		ctx = i18n.WithLocaleSignal(ctx, locale)
		child := kit.Fn(func(t *rx.Track) string {
			if locale.Get(t) == "es" {
				return "Libro"
			}
			return "Book"
		})
		return Tree(ctx, TreeOpts{Common: kit.Common{ID: "files", Disabled: disabled.Get}, Label: kit.Lit("Files"),
			Nodes:    []TreeItem{{ID: "root", Label: kit.Lit("Documents"), Children: []TreeItem{{ID: "file", Label: child}}}, {ID: "end", Label: kit.Lit("End")}},
			OnSelect: func([]string) { calls++ }})
	})
	nodes := func() []*testkit.TestEl { dom.Flush(); return dom.QueryAll("[role=treeitem]") }
	nodes()[0].KeyDown("ArrowRight")
	if got := len(nodes()); got != 3 {
		t.Fatalf("expanded %d nodes, want 3", got)
	}
	nodes()[1].Click()
	locale.Set("es")
	nodes()[0].KeyDown("l")
	if got, _ := nodes()[1].Attr("tabindex"); got != "0" {
		t.Errorf("translated match tabindex %q, want 0", got)
	}
	disabled.Set(true)
	nodes()[2].Click()
	nodes()[0].KeyDown("ArrowLeft")
	nodes()[0].KeyDown("Enter")
	disabled.Set(false)
	if got := len(nodes()); got != 3 || calls != 1 {
		t.Fatalf("got %d nodes, %d selections, want 3, 1", got, calls)
	}
	if got, _ := nodes()[1].Attr("aria-selected"); got != "true" || nodes()[1].Text() != "Libro" {
		t.Fatalf("selection %q, text %q, want true, Libro", got, nodes()[1].Text())
	}
}

func TestWidgetLocks(t *testing.T) {
	parent, child := rx.New(false), rx.New(false)
	count := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		c := kit.Common{ID: "hover", Disabled: parent.Get}
		buttons := actions(ctx, []Action{{ID: "update", Label: kit.Lit("Update"), Disabled: child.Get, OnClick: func() { count++ }}}, c, nil, nil)
		return h.Div(h.Div(buttons...), HoverCard(ctx, HoverCardOpts{Common: c, Label: kit.Lit("Inspect"), Text: kit.Lit("Content"), Href: "/docs"}))
	})
	u := testkit.NewUser(dom.Env())
	trigger := dom.QueryAll("#hover")[0]
	if got, _ := trigger.Attr("aria-describedby"); got != "" {
		t.Errorf("unmounted card reference %q", got)
	}
	u.Click(trigger)
	dom.Flush()
	if got, _ := trigger.Attr("aria-describedby"); got != "hover-card" || len(dom.QueryAll("#hover-card")) != 1 {
		t.Fatalf("open card reference %q, want hover-card", got)
	}
	for _, pair := range [][2]bool{{true, false}, {false, true}, {true, true}, {false, false}} {
		parent.Set(pair[0])
		child.Set(pair[1])
		dom.Flush()
		u.Click(dom.QueryAll("button")[0])
		if pair[0] {
			if got, _ := trigger.Attr("href"); got != "" {
				t.Errorf("disabled href %q, want empty", got)
			}
			if got, _ := trigger.Attr("aria-expanded"); got != "false" {
				t.Errorf("disabled card expanded %q, want false", got)
			}
		}
	}
	if count != 1 {
		t.Errorf("button click count %d, want 1", count)
	}
}

func TestNavigationKeepsStateOnLocaleChange(t *testing.T) {
	locale := rx.New("en")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		ctx = i18n.WithLocaleSignal(ctx, locale)
		return h.Div(Tabs(ctx, TabsOpts{Label: kit.Lit("Views"), Tabs: []Tab{{ID: "one", Label: kit.Lit("One")}, {ID: "two", Label: kit.Lit("Two")}, {ID: "three", Label: kit.Lit("Three"), Disabled: true}}}),
			Stepper(ctx, StepperOpts{Label: kit.Lit("Steps"), Steps: []Step{{Title: kit.Lit("A")}, {Title: kit.Lit("B")}}, NonLinear: true, NoActions: true}))
	})
	dom.QueryAll("[role=tab]")[1].Click()
	dom.QueryAll("ol button")[1].Click()
	locale.Set("es")
	dom.Flush()
	if got, _ := dom.QueryAll("[role=tab]")[1].Attr("aria-selected"); got != "true" {
		t.Errorf("selected tab %q, want true", got)
	}
	if _, ok := dom.QueryAll("[role=tab]")[2].Attr("disabled"); !ok {
		t.Error("disabled tab is interactive")
	}
	if got, _ := dom.QueryAll("ol button")[1].Attr("aria-current"); got != "step" {
		t.Errorf("current step %q, want step", got)
	}
}
