//go:build !js || !wasm

package widgets

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func mark(id string) func(context.Context) h.Node {
	return func(context.Context) h.Node { return h.Elem("svg", h.TestID(id)) }
}

func TestCardHeaderActionsSitBesideTheTitle(t *testing.T) {
	var ran []string
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Card(ctx, CardOpts{Title: kit.Lit("Waitlist"), OnAction: func(id string) { ran = append(ran, id) },
			HeaderActions: []Action{{ID: "add", Label: kit.Lit("Add"), Variant: kit.Secondary, Attrs: []h.Item{h.TestID("add")}}}})
	})
	dom.ByTestID("add").Click()
	if len(ran) != 1 || ran[0] != "add" {
		t.Errorf("got actions %v after pressing a header action, want [add]", ran)
	}
}

func TestActionFormSubmitsTheNamedForm(t *testing.T) {
	var sent int
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(
			h.Form(h.ID("f"), h.Submit(func() { sent++ })),
			Card(ctx, CardOpts{Title: kit.Lit("C"), Actions: []Action{{ID: "go", Label: kit.Lit("Save"), Form: "f", Leading: mark("lead"), Attrs: []h.Item{h.TestID("go")}}}}))
	})
	btn := dom.ByTestID("go")
	if got, _ := btn.Attr("form"); got != "f" {
		t.Errorf("got form attribute %q, want f", got)
	}
	if got, _ := btn.Attr("type"); got != "submit" {
		t.Errorf("got type %q, want submit", got)
	}
	btn.Click()
	if sent != 1 {
		t.Errorf("got %d submissions after pressing the button, want 1", sent)
	}
	if !dom.ByTestID("lead").Exists() {
		t.Errorf("got no Action.Leading icon, want it in the button")
	}
}

func TestStatItemNoteAndAttrs(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return StatGrid(ctx, StatGridOpts{Items: []StatItem{{Label: kit.Lit("Open"), Value: kit.Lit("13"), Note: kit.Lit("of 26 tables"), Attrs: []h.Item{h.TestID("stat-open")}}}})
	})
	if !dom.ByTestID("stat-open").Exists() {
		t.Fatalf("got no StatItem.Attrs in %s, want the test id", dom.HTML())
	}
	if got := dom.ByTestID("stat-open").Text(); !strings.Contains(got, "of 26 tables") {
		t.Errorf("got cell text %q, want the Note inside it", got)
	}
}

func TestTabAttrsReachTheTabButton(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Tabs(ctx, TabsOpts{Label: kit.Lit("Rooms"), Tabs: []Tab{
			{ID: "a", Label: kit.Lit("Dining"), Attrs: []h.Item{h.TestID("tab-a")}, Body: func(context.Context) h.Node { return h.Div() }}}})
	})
	if got, _ := dom.ByTestID("tab-a").Attr("role"); got != "tab" {
		t.Errorf("got role %q on the element with Tab.Attrs, want tab", got)
	}
}

func TestMenuAndEmptyStateLeading(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(
			Menu(ctx, MenuOpts{Label: kit.Lit("Theme"), IconOnly: true, Leading: mark("menu-mark"), Items: []MenuEntry{{ID: "x", Label: kit.Lit("X")}}}),
			EmptyState(ctx, EmptyOpts{Title: kit.Lit("Nothing"), Leading: mark("empty-mark")}))
	})
	for _, id := range []string{"menu-mark", "empty-mark"} {
		if !dom.ByTestID(id).Exists() {
			t.Errorf("got no %s in %s, want the caller's icon", id, dom.HTML())
		}
	}
}

func TestToasterSharesAManagerAndStampsItems(t *testing.T) {
	var mgr *a11y.ToastManager
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		mgr = a11y.NewToastManager(ctx)
		tt := NewToaster(ctx, ToasterOpts{Manager: mgr, ItemAttrs: []h.Item{h.TestID("toast")}})
		return tt.Node(ctx)
	})
	id := mgr.Push(a11y.ToastItem{Title: "Undone", Message: "Seat order", Level: a11y.ToastError, Duration: -1})
	dom.Flush()
	got := dom.ByTestID("toast")
	if !got.Exists() {
		t.Fatalf("got no toast for an item pushed to the shared manager in %s, want one", dom.HTML())
	}
	if text := got.Text(); !strings.Contains(text, "Undone") || !strings.Contains(text, "Seat order") {
		t.Errorf("got toast text %q, want its title and message", text)
	}
	mgr.Push(a11y.ToastItem{ID: id, Title: "Restored", Level: a11y.ToastSuccess, Duration: -1})
	dom.Flush()
	if got := dom.ByTestID("toast").Text(); !strings.Contains(got, "Restored") || strings.Contains(got, "Undone") {
		t.Errorf("shared replacement %q, want only the new title", got)
	}
}

func TestDialogBodyIsBuiltWhenItOpens(t *testing.T) {
	open := rx.New(false)
	built := 0
	testkit.Mount(t, func(ctx context.Context) h.Node {
		return Dialog(ctx, DialogOpts{SurfaceOpts: SurfaceOpts{Open: open, Title: kit.Lit("T"), Body: func(context.Context) h.Node { built++; return h.Div() }}})
	})
	if built != 0 {
		t.Fatalf("got %d builds before opening, want 0", built)
	}
	open.Set(true)
	if built != 1 {
		t.Errorf("got %d builds after opening, want 1", built)
	}
}

func TestStatGridUsesTwoColumnsOnPhonesWhateverTheColumnCount(t *testing.T) {
	_, rules := css.MergeSheets(statsStyle.Sheet())
	var phone []string
	for _, r := range rules {
		if strings.Contains(r.CSS, "@media") && strings.Contains(r.CSS, "fw-cols-stats-narrow") {
			phone = append(phone, r.CSS)
		}
	}
	if len(phone) == 0 {
		t.Fatalf("got no phone rule in %d rules, want one that sets the narrow columns on the grid itself", len(rules))
	}
	// A bare [data-columns] rule alone would leave the default four columns on phones.
	if !slices.ContainsFunc(phone, func(r string) bool { return !strings.Contains(r, "[data-columns") }) {
		t.Errorf("got only attribute-scoped phone rules %q, want one for the grid without Columns set", phone)
	}
}

func TestMenuRadioEntriesAreRadioItems(t *testing.T) {
	choice := rx.New("night")
	entry := func(id string, radio bool) MenuEntry {
		return MenuEntry{ID: id, Label: kit.Lit(id), Radio: radio, Checked: func(t *rx.Track) bool { return choice.Get(t) == id },
			OnSelect: func() { choice.Set(id) }}
	}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Menu(ctx, MenuOpts{Label: kit.Lit("Theme"), Common: kit.Common{Attrs: []h.Item{h.TestID("trigger")}}, Items: []MenuEntry{
			entry("day", true), entry("night", true), {ID: "hold", Label: kit.Lit("Hold"), Checked: rx.Const(true)}, entry("plain", false)}})
	})
	dom.ByTestID("trigger").Click()
	dom.Flush()
	roles := map[string]string{}
	checked := map[string]string{}
	for _, item := range dom.QueryAll("li") {
		role, _ := item.Attr("role")
		state, _ := item.Attr("aria-checked")
		name := strings.TrimSpace(item.Text())
		name = strings.TrimLeft(name, "\u2713\u25cf ")
		roles[name], checked[name] = role, state
	}
	for name, want := range map[string]string{"day": "menuitemradio", "night": "menuitemradio", "Hold": "menuitemcheckbox", "plain": "menuitemcheckbox"} {
		if roles[name] != want {
			t.Errorf("got role %q for %s in %v, want %q", roles[name], name, roles, want)
		}
	}
	if checked["night"] != "true" || checked["day"] != "false" {
		t.Errorf("got aria-checked %v, want only night checked", checked)
	}
	if html := dom.HTML(); strings.Contains(html, `role="menuitemcheckbox" role=`) || strings.Contains(html, `role="menuitemradio" role=`) {
		t.Errorf("got a repeated role attribute in %s", html)
	}
}
