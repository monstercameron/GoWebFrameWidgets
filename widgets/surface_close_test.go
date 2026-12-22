//go:build !js || !wasm

package widgets

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestBeforeCloseKeepsTheSurfaceOpen(t *testing.T) {
	allow := false
	var asked []CloseReason
	var changes []bool
	open := rx.New(true)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Drawer(ctx, DrawerOpts{SurfaceOpts: SurfaceOpts{Open: open, Title: kit.Lit("Edit"), Dismissible: true, CloseOnOutside: true,
			Actions:      []Action{{ID: "keep", Label: kit.Lit("Keep"), Keep: true}, {ID: "cancel", Label: kit.Lit("Cancel")}},
			OnOpenChange: func(v bool) { changes = append(changes, v) },
			BeforeClose:  func(r CloseReason) bool { asked = append(asked, r); return allow }}})
	})
	dom.Flush()
	changes = nil
	scrimClass, _ := css.MergeSheets(scrim.Sheet())
	button := func(i int) *testkit.TestEl { return dom.QueryAll(`[role="dialog"] button`)[i] }
	tries := []func(){
		func() { dom.QueryAll(`[role="dialog"]`)[0].KeyDown("Escape") },
		func() { dom.QueryAll("." + scrimClass)[0].Click() },
		func() { button(0).Click() },
		func() { button(1).Click() }, // Keep: does not close, so it does not ask
		func() { button(2).Click() },
	}
	for i, try := range tries {
		try()
		dom.Flush()
		if !open.Peek() || len(dom.QueryAll(`[role="dialog"]`)) != 1 {
			t.Fatalf("try %d closed the drawer though BeforeClose said no", i)
		}
	}
	if want := []CloseReason{CloseByEscape, CloseByOutside, CloseByButton, CloseByAction}; !slices.Equal(asked, want) {
		t.Fatalf("asked %v, want %v", asked, want)
	}
	if len(changes) != 0 {
		t.Fatalf("OnOpenChange ran with %v while the drawer stayed open", changes)
	}
	allow = true
	tries[0]()
	dom.Flush()
	if open.Peek() || !slices.Equal(changes, []bool{false}) {
		t.Fatalf("after yes: open=%t changes=%v, want closed and one false", open.Peek(), changes)
	}
	asked = nil
	open.Set(true)
	dom.Flush()
	open.Set(false)
	dom.Flush()
	if len(asked) != 0 {
		t.Fatalf("setting Open asked %v, want no question", asked)
	}
}

func TestBeforeCloseKeepsKeepOnEscapeAndTheBackdropRule(t *testing.T) {
	asked := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Dialog(ctx, DialogOpts{Alert: true, SurfaceOpts: SurfaceOpts{Open: rx.New(true), Title: kit.Lit("Edit"), Dismissible: true, CloseOnOutside: true, KeepOnEscape: true,
			BeforeClose: func(CloseReason) bool { asked++; return true }}})
	})
	dom.Flush()
	scrimClass, _ := css.MergeSheets(scrim.Sheet())
	dom.QueryAll(`[role="alertdialog"]`)[0].KeyDown("Escape")
	dom.QueryAll("." + scrimClass)[0].Click()
	dom.Flush()
	if asked != 0 || len(dom.QueryAll(`[role="alertdialog"]`)) != 1 {
		t.Fatalf("asked %d times, want 0: neither Escape nor the backdrop closes this alert", asked)
	}
}

func TestInitialFocusStartsInAFieldOfTheBody(t *testing.T) {
	field := &h.ElRef{}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Dialog(ctx, DialogOpts{SurfaceOpts: SurfaceOpts{TriggerLabel: kit.Lit("Open"), Title: kit.Lit("Edit"), Dismissible: true, InitialFocus: field,
			Body: func(ctx context.Context) h.Node {
				return kit.TextField(ctx, kit.TextFieldOpts{Common: kit.Common{ID: "first", Attrs: []h.Item{h.Ref(field)}}, Label: kit.Lit("Name"), Value: rx.New("")})
			}}})
	})
	for range 2 {
		testkit.NewUser(dom.Env()).Click(dom.QueryAll("button")[0])
		dom.Flush()
		if got := dom.FocusedID(); got != "first" {
			t.Fatalf("focus = %q, want the field", got)
		}
		dom.QueryAll(`[role="dialog"]`)[0].KeyDown("Escape")
		dom.Flush()
	}
}

func TestDrawerIsADivWithTheEdgeAndWayItEnters(t *testing.T) {
	for _, c := range []struct {
		edge        Edge
		side, slide string
	}{{EdgeEnd, "end", "left"}, {EdgeStart, "start", "right"}, {EdgeTop, "top", "down"}, {EdgeBottom, "bottom", "up"}} {
		dom := testkit.Mount(t, func(ctx context.Context) h.Node {
			return Drawer(ctx, DrawerOpts{SurfaceOpts: SurfaceOpts{Open: rx.New(true), Title: kit.Lit("Edit")}, Edge: c.edge, NarrowEdge: EdgeBottom})
		})
		dom.Flush()
		if len(dom.QueryAll("aside")) != 0 {
			t.Fatal("an aside may not have the role dialog")
		}
		panel := dom.QueryAll(`div[role="dialog"]`)[0]
		side, _ := panel.Attr("data-side")
		slide, _ := panel.Attr("data-slide")
		if side != c.side || slide != c.slide {
			t.Errorf("Edge %q: side %q slide %q, want %q %q", c.edge, side, slide, c.side, c.slide)
		}
	}
	if EdgeStart.enters(true) != EdgeEnd.enters(false) || EdgeEnd.enters(true) != EdgeStart.enters(false) {
		t.Error("start and end do not swap in a right-to-left page")
	}
}

func TestSurfaceChecksKnowTheNarrowEdgeAndInitialFocus(t *testing.T) {
	if !ds.Dev {
		t.Skip("warnings are left out of a production build")
	}
	warnings := func(o DrawerOpts) string {
		var got []string
		defer ds.SetWarnSink(func(m string) { got = append(got, m) })()
		o.Title, o.Open = kit.Lit("Edit"), rx.New(false)
		testkit.Mount(t, func(ctx context.Context) h.Node { return Drawer(ctx, o) })
		return strings.Join(got, "\n")
	}
	ref := &h.ElRef{}
	for _, c := range []struct {
		name, want string
		o          DrawerOpts
	}{
		{"height of the narrow sheet", "", DrawerOpts{NarrowEdge: EdgeBottom, Height: SheetHeightTall}},
		{"width of the wide drawer", "", DrawerOpts{NarrowEdge: EdgeBottom, SurfaceOpts: SurfaceOpts{Width: WidthLg}}},
		{"height never used", "Height only applies", DrawerOpts{NarrowEdge: EdgeStart, Height: SheetHeightFull}},
		{"width never used", "Width only applies", DrawerOpts{Edge: EdgeTop, NarrowEdge: EdgeBottom, SurfaceOpts: SurfaceOpts{Width: WidthSm}}},
		{"unknown edge", "NarrowEdge", DrawerOpts{NarrowEdge: "left"}},
		{"two initial focuses", "InitialFocus wins", DrawerOpts{SurfaceOpts: SurfaceOpts{InitialFocus: ref, InitialFocusActionID: "x"}}},
	} {
		got := warnings(c.o)
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: warnings %q, want %q", c.name, got, c.want)
		}
	}
}

func TestAppShellHideSideTrigger(t *testing.T) {
	open := rx.New(false)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		body := func(id string) func(context.Context) h.Node {
			return func(context.Context) h.Node { return h.P(h.T(id)) }
		}
		return AppShell(ctx, AppShellOpts{Common: kit.Common{ID: "shell"}, NarrowSide: NarrowSideDrawer, HideSideTrigger: true, SideOpen: open, SideLabel: kit.Lit("Sections"),
			Header: func(ctx context.Context) h.Node {
				return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "more"}, Label: kit.Lit("More"), OnClick: func() { open.Set(true) }})
			}, Side: body("side"), Main: body("main")})
	})
	if n := len(dom.QueryAll("button")); n != 1 {
		t.Fatalf("%d buttons, want only the app's own", n)
	}
	user := testkit.NewUser(dom.Env())
	user.Click(dom.QueryAll("#more")[0])
	dom.Flush()
	panels := dom.QueryAll(`[role="dialog"]`)
	if len(panels) != 1 {
		t.Fatal("SideOpen did not open the drawer")
	}
	panels[0].KeyDown("Escape")
	dom.Flush()
	// tests/browser/surfaces.mjs checks that the focus returns to the opener.
	if open.Peek() {
		t.Fatal("Escape did not close the drawer")
	}
}

func TestRecordListRulesSitBetweenRows(t *testing.T) {
	type rec struct{ ID, Title string }
	list := rx.NewEqual([]rec{{"a", "One"}, {"b", "Two"}}, slices.Equal[[]rec])
	draws := map[string]int{}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return RecordList(ctx, RecordListOpts[rec]{Label: kit.Lit("Bills"), Items: list.Get, Key: func(r rec) string { return r.ID },
			Row: func(_ context.Context, r rec) RecordRowOpts {
				draws[r.ID]++
				return RecordRowOpts{Title: kit.Lit(r.Title), Variant: RecordRowDivided}
			}})
	})
	ul := dom.QueryAll("ul")[0]
	if name, _ := ul.Attr("aria-label"); name != "Bills" {
		t.Errorf("list name %q, want Bills", name)
	}
	if n := len(dom.QueryAll(`ul li [data-listed="true"]`)); n != 2 {
		t.Fatalf("%d listed rows, want 2", n)
	}
	list.Set([]rec{{"a", "One"}, {"b", "Changed"}, {"c", "Three"}})
	dom.Flush()
	if !strings.Contains(ul.Text(), "Changed") || draws["a"] != 1 || draws["b"] != 2 || draws["c"] != 1 {
		t.Errorf("text %q draws %v, want only the changed row drawn again", ul.Text(), draws)
	}
	if globals := css.RenderGlobalCSS(ds.Globals()); !strings.Contains(globals, "[data-record-list] > li + li") {
		t.Error("no rule between the rows of a record list")
	}
}
