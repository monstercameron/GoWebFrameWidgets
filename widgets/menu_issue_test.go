//go:build !js || !wasm

package widgets

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func assertMenuLink(t *testing.T, html, triggerID string) {
	t.Helper()
	var trigger string
	for _, tag := range regexp.MustCompile(`<[^>]+>`).FindAllString(html, -1) {
		if strings.Contains(tag, `id="`+triggerID+`"`) {
			trigger = tag
			break
		}
	}
	controls := regexp.MustCompile(`aria-controls="([^"]+)"`).FindStringSubmatch(trigger)
	if len(controls) != 2 {
		t.Fatalf("trigger %s has no aria-controls: %s", triggerID, html)
	}
	var panel string
	for _, tag := range regexp.MustCompile(`<[^>]+>`).FindAllString(html, -1) {
		if strings.Contains(tag, `id="`+controls[1]+`"`) {
			panel = tag
			break
		}
	}
	if panel == "" || !strings.Contains(panel, `aria-labelledby="`+triggerID+`"`) {
		t.Fatalf("trigger %s controls panel %s with wrong aria-labelledby: %s", triggerID, controls[1], html)
	}
}

func TestMenuTriggerIDKeepsARIAReferencesUnique(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(
			Menu(ctx, MenuOpts{Common: kit.Common{ID: "first-wrapper", Attrs: []h.Item{h.TestID("first")}}, TriggerID: "first-trigger", Label: kit.Lit("First"), Items: []MenuEntry{{ID: "one", Label: kit.Lit("One")}}}),
			Menu(ctx, MenuOpts{Common: kit.Common{ID: "second-wrapper", Attrs: []h.Item{h.TestID("second")}}, TriggerID: "second-trigger", Label: kit.Lit("Second"), Items: []MenuEntry{{ID: "two", Label: kit.Lit("Two")}}}),
		)
	})
	if html := dom.HTML(); !strings.Contains(html, `id="first-trigger"`) || !strings.Contains(html, `id="second-trigger"`) {
		t.Fatalf("got trigger markup %s, want both caller IDs", html)
	}
	dom.ByTestID("first").Click()
	dom.ByTestID("second").Click()
	dom.Flush()
	html := dom.HTML()
	for _, triggerID := range []string{"first-trigger", "second-trigger"} {
		assertMenuLink(t, html, triggerID)
	}
}

func TestMenuSubmenuSelectsLeafAndReportsOnlyLeaf(t *testing.T) {
	choice := rx.New("metric")
	var reported []string
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Menu(ctx, MenuOpts{Common: kit.Common{Attrs: []h.Item{h.TestID("open")}}, Label: kit.Lit("Units"), OnSelect: func(id string) { reported = append(reported, id) }, Items: []MenuEntry{
			{ID: "units", Label: kit.Lit("Units"), Children: []MenuEntry{
				{ID: "metric", Label: kit.Lit("Metric"), Disabled: rx.Const(true), Radio: true, Checked: func(t *rx.Track) bool { return choice.Get(t) == "metric" }, OnSelect: func() { choice.Set("metric") }},
				{ID: "imperial", Label: kit.Lit("Imperial"), Radio: true, Checked: func(t *rx.Track) bool { return choice.Get(t) == "imperial" }, OnSelect: func() { choice.Set("imperial") }},
			}},
		}})
	})
	dom.ByTestID("open").Click()
	dom.Flush()
	items := dom.QueryAll(`ul [aria-haspopup="menu"]`)
	if len(items) != 1 {
		t.Fatalf("got %d submenu triggers, want one", len(items))
	}
	items[0].Click()
	dom.Flush()
	leaf := dom.QueryAll(`[role="menuitemradio"]`)
	if len(leaf) != 2 {
		t.Fatalf("got %d radio items, want two", len(leaf))
	}
	leaf[1].Click()
	dom.Flush()
	if got := strings.Join(reported, ","); got != "imperial" {
		t.Fatalf("got reports %q, want only the selected leaf", got)
	}
	if choice.Peek() != "imperial" {
		t.Fatalf("got selection %q, want imperial", choice.Peek())
	}
	items = dom.QueryAll(`ul [aria-haspopup="menu"]`)
	items[0].Click()
	dom.Flush()
	checked := map[string]string{}
	for _, item := range dom.QueryAll(`[role="menuitemradio"]`) {
		label := strings.TrimLeft(strings.TrimSpace(item.Text()), "●✓ ")
		state, _ := item.Attr("aria-checked")
		checked[label] = state
	}
	if checked["Metric"] != "false" || checked["Imperial"] != "true" {
		t.Fatalf("got radio states %v after reopening, want only Imperial checked", checked)
	}
	if got := strings.Join(reported, ","); got != "imperial" {
		t.Fatalf("got reports %q after reopening, want no parent or repeat report", got)
	}
}

func TestContextMenuTargetPresetAndPlacementArePublic(t *testing.T) {
	disabled := rx.New(false)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return ContextMenu(ctx, ContextMenuOpts{Common: kit.Common{Disabled: disabled.Get}, TriggerID: "context-target", TargetStyle: ContextTargetOutlined, Placement: a11y.Bottom, Offset: "--fw-space-xs", Label: kit.Lit("Area"), Target: func(context.Context) h.Node { return h.T("Target") }, Items: []MenuEntry{{ID: "open", Label: kit.Lit("Open")}}})
	})
	if html := dom.HTML(); !strings.Contains(html, `id="context-target"`) {
		t.Fatalf("got context target markup %s, want caller ID", html)
	}
	target := dom.QueryAll(`[id="context-target"]`)
	if len(target) != 1 {
		t.Fatalf("got %d context targets, want one", len(target))
	}
	target[0].KeyDown("ContextMenu")
	dom.Flush()
	assertMenuLink(t, dom.HTML(), "context-target")
	disabled.Set(true)
	dom.Flush()
	if html := dom.HTML(); strings.Contains(html, `aria-expanded="true"`) || !strings.Contains(html, `aria-disabled="true"`) {
		t.Fatalf("got target state after disabling an open context menu: %s", html)
	}
	target = dom.QueryAll(`[id="context-target"]`)
	target[0].KeyDown("ContextMenu")
	dom.Flush()
	if strings.Contains(dom.HTML(), `aria-expanded="true"`) {
		t.Fatalf("disabled context target reopened its menu: %s", dom.HTML())
	}
}

func TestMenubarMenuDisableClosesOnceAndKeepsItsID(t *testing.T) {
	disabled := rx.New(false)
	var closes int
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Menubar(ctx, MenubarOpts{Label: kit.Lit("Tools"), OnOpenChange: func(id string, open bool) {
			if id == "middle" && !open {
				closes++
			}
		}, Menus: []BarMenu{
			{ID: "first", TriggerID: "first-trigger", Label: kit.Lit("First"), Items: []MenuEntry{{ID: "one", Label: kit.Lit("One")}}},
			{ID: "middle", TriggerID: "middle-trigger", Label: kit.Lit("Middle"), Disabled: disabled.Get, Items: []MenuEntry{{ID: "two", Label: kit.Lit("Two")}}},
			{ID: "last", TriggerID: "last-trigger", Label: kit.Lit("Last"), Items: []MenuEntry{{ID: "three", Label: kit.Lit("Three")}}},
		}})
	})
	middle := dom.QueryAll(`[id="middle-trigger"]`)
	if len(middle) != 1 {
		t.Fatalf("got %d middle triggers, want one", len(middle))
	}
	middle[0].Click()
	dom.Flush()
	assertMenuLink(t, dom.HTML(), "middle-trigger")
	disabled.Set(true)
	dom.Flush()
	if closes != 1 {
		t.Fatalf("got %d close events, want one", closes)
	}
	if html := dom.HTML(); !strings.Contains(html, `id="middle-trigger"`) || !strings.Contains(html, `aria-disabled="true"`) {
		t.Fatalf("got disabled menubar markup %s, want the disabled trigger ID and state", html)
	}
}

func TestMenubarAllDisabledHasNoTabStop(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Menubar(ctx, MenubarOpts{Common: kit.Common{Disabled: rx.Const(true)}, Label: kit.Lit("Tools"), Menus: []BarMenu{
			{ID: "first", Label: kit.Lit("First"), Items: []MenuEntry{{ID: "one", Label: kit.Lit("One")}}},
			{ID: "last", Label: kit.Lit("Last"), Items: []MenuEntry{{ID: "two", Label: kit.Lit("Two")}}},
		}})
	})
	triggers := dom.QueryAll(`[role="menuitem"]`)
	if len(triggers) != 2 {
		t.Fatalf("got %d menubar triggers, want two", len(triggers))
	}
	for _, trigger := range triggers {
		if tab, _ := trigger.Attr("tabindex"); tab != "-1" {
			t.Errorf("got tabindex %q for a disabled trigger, want -1", tab)
		}
		if _, ok := trigger.Attr("disabled"); !ok {
			t.Errorf("got no disabled attribute, want the trigger disabled")
		}
	}
}

func TestMenubarTracksAvailableTriggers(t *testing.T) {
	off := [3]*rx.Signal[bool]{rx.New(true), rx.New(false), rx.New(false)}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		menus := make([]BarMenu, len(off))
		for i, id := range []string{"first", "middle", "last"} {
			menus[i] = BarMenu{ID: id, TriggerID: id + "-menu", Disabled: off[i].Get, Label: kit.Lit(id), Items: []MenuEntry{{ID: "open", Label: kit.Lit("Open")}}}
		}
		return Menubar(ctx, MenubarOpts{Common: kit.Common{ID: "my-menus"}, Label: kit.Lit("Tools"), Menus: menus})
	})
	if role, _ := dom.QueryAll("#my-menus")[0].Attr("role"); role != "menubar" {
		t.Fatalf("got role %q, want menubar", role)
	}
	check := func(want int) {
		t.Helper()
		for i, trigger := range dom.QueryAll("#my-menus button") {
			tab, _ := trigger.Attr("tabindex")
			if (tab == "0") != (i == want) {
				t.Errorf("trigger %d got tabindex %q, want active index %d", i, tab, want)
			}
		}
	}
	check(1)
	off[1].Set(true)
	check(2)
	off[2].Set(true)
	check(-1)
	off[0].Set(false)
	check(0)
	off[2].Set(false)
	dom.QueryAll("#first-menu")[0].KeyDown("ArrowRight")
	check(2)
	dom.QueryAll("#last-menu")[0].KeyDown("Home")
	check(0)
}

// The rows of one panel either all have the leading column or none has, or
// their labels do not line up.
func TestMenuRowsShareTheLeadingColumn(t *testing.T) {
	plain := func(id string) MenuEntry { return MenuEntry{ID: id, Label: kit.Lit(id)} }
	icon := func(e MenuEntry) MenuEntry { e.Icon = "*"; return e }
	check := func(e MenuEntry) MenuEntry { e.Checked = rx.Const(true); return e }
	parent := func(id string, children ...MenuEntry) MenuEntry {
		return MenuEntry{ID: id, Label: kit.Lit(id), Children: children}
	}
	// Leads per panel, outermost first; every submenu is the last entry.
	cases := []struct {
		name  string
		items []MenuEntry
		want  []int
	}{
		{"no icons", []MenuEntry{plain("a"), parent("b", plain("c"))}, []int{0, 0}},
		{"only a submenu", []MenuEntry{parent("b", plain("c"))}, []int{0, 0}},
		{"icon on a plain entry", []MenuEntry{icon(plain("a")), parent("b", plain("c"))}, []int{2, 0}},
		{"icon on the submenu entry", []MenuEntry{plain("a"), icon(parent("b", plain("c")))}, []int{2, 0}},
		{"check on a plain entry", []MenuEntry{check(plain("a")), parent("b", plain("c"))}, []int{2, 0}},
		{"icon only in the nested panel", []MenuEntry{plain("a"), parent("b", icon(plain("c")), parent("d", plain("e")))}, []int{0, 2, 0}},
		{"after a heading and a separator", []MenuEntry{{Heading: true, Label: kit.Lit("H")}, plain("a"), {Separator: true}, parent("b", plain("c"))}, []int{0, 0}},
	}
	surfaces := []struct {
		name   string
		render func(context.Context, []MenuEntry) h.Node
	}{
		{"Menu", func(ctx context.Context, items []MenuEntry) h.Node {
			return Menu(ctx, MenuOpts{TriggerID: "open", Label: kit.Lit("Menu"), Items: items})
		}},
		{"ContextMenu", func(ctx context.Context, items []MenuEntry) h.Node {
			return ContextMenu(ctx, ContextMenuOpts{TriggerID: "open", Label: kit.Lit("Area"), Target: func(context.Context) h.Node { return h.T("Target") }, Items: items})
		}},
		{"Menubar", func(ctx context.Context, items []MenuEntry) h.Node {
			return Menubar(ctx, MenubarOpts{Label: kit.Lit("Bar"), Menus: []BarMenu{{ID: "m", TriggerID: "open", Label: kit.Lit("Menu"), Items: items}}})
		}},
		{"SplitButton", func(ctx context.Context, items []MenuEntry) h.Node {
			return SplitButton(ctx, SplitButtonOpts{Common: kit.Common{ID: "split"}, Label: kit.Lit("Save"), MenuLabel: kit.Lit("More"), Items: items})
		}},
	}
	lead := "." + strings.Join(strings.Fields(menuLead.Sheet().ClassName()), ".")
	for _, s := range surfaces {
		for _, tc := range cases {
			t.Run(s.name+"/"+tc.name, func(t *testing.T) {
				dom := testkit.Mount(t, func(ctx context.Context) h.Node { return s.render(ctx, tc.items) })
				switch s.name {
				case "ContextMenu":
					dom.QueryAll("#open")[0].KeyDown("ContextMenu")
				case "SplitButton":
					dom.QueryAll("#split-menu")[0].Click()
				default:
					dom.QueryAll("#open")[0].Click()
				}
				dom.Flush()
				total := 0
				for depth, want := range tc.want {
					if depth > 0 {
						parents := dom.QueryAll(`ul [aria-haspopup="menu"]`)
						if len(parents) != depth {
							t.Fatalf("got %d submenu entries at depth %d, want %d", len(parents), depth, depth)
						}
						parents[depth-1].Click()
						dom.Flush()
					}
					total += want
					if got := len(dom.QueryAll("ul " + lead)); got != total {
						t.Errorf("got %d leading boxes with %d panels open, want %d: %s", got, depth+1, total, dom.HTML())
					}
				}
			})
		}
	}
}
