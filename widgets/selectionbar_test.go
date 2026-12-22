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

func mountBar(t *testing.T, o SelectionBarOpts) *testkit.TestDOM {
	t.Helper()
	o.Common.ID = "bar"
	return testkit.Mount(t, func(ctx context.Context) h.Node { return SelectionBar(ctx, o) })
}

func chosen(keys ...string) *rx.Signal[[]string] {
	return rx.NewEqual(keys, slices.Equal[[]string])
}

func TestSelectionBarCountIsAPoliteLiveRegionAndFollowsTheSelection(t *testing.T) {
	selected := chosen()
	dom := mountBar(t, SelectionBarOpts{Selected: selected, Open: rx.New(true)})
	count := dom.ByRole("status")
	if live, _ := count.Attr("aria-live"); live != "polite" {
		t.Fatalf("aria-live = %q, want polite", live)
	}
	if got := count.Text(); got != "Nothing selected" {
		t.Fatalf("count = %q, want Nothing selected", got)
	}
	selected.Set([]string{"a"})
	dom.Flush()
	if got := dom.ByRole("status").Text(); got != "1 selected" {
		t.Fatalf("count = %q, want 1 selected", got)
	}
	selected.Set([]string{"a", "b", "c"})
	dom.Flush()
	if got := dom.ByRole("status").Text(); got != "3 selected" {
		t.Fatalf("count = %q, want 3 selected", got)
	}
}

func TestSelectionBarCountWords(t *testing.T) {
	dom := mountBar(t, SelectionBarOpts{Selected: chosen("a", "b"), Open: rx.New(true), Count: func(n int) kit.Text { return kit.Lit(strings.Repeat("x", n) + " rows") }})
	if got := dom.ByRole("status").Text(); got != "xx rows" {
		t.Fatalf("count = %q, want the Count words", got)
	}
}

func TestSelectionBarActionsAreDisabledWhileNothingIsChosen(t *testing.T) {
	selected := chosen()
	var reported []string
	dom := mountBar(t, SelectionBarOpts{Selected: selected, Open: rx.New(true),
		Commands: []SelectionAction{
			{Action: Action{ID: "done", Label: kit.Lit("Mark done")}},
			{Action: Action{Label: kit.Lit("Move")}, Children: []MenuEntry{{ID: "move-a", Label: kit.Lit("To A")}}},
		},
		OnAction: func(id string, keys []string) { reported = append(reported, id+":"+strings.Join(keys, ",")) }})
	disabled := func() (button, menu bool) {
		_, button = dom.ByRole("button", "Mark done").Attr("disabled")
		_, menu = dom.QueryAll("button[aria-haspopup]")[0].Attr("disabled")
		return
	}
	if button, menu := disabled(); !button || !menu {
		t.Errorf("with nothing chosen the button is disabled %t and the menu %t, want both", button, menu)
	}
	dom.ByRole("button", "Mark done").Click()
	if len(reported) != 0 {
		t.Fatalf("a disabled action reported %q", reported)
	}
	selected.Set([]string{"a", "b"})
	dom.Flush()
	if button, menu := disabled(); button || menu {
		t.Errorf("with rows chosen the button is disabled %t and the menu %t, want neither", button, menu)
	}
	dom.ByRole("button", "Mark done").Click()
	if want := []string{"done:a,b"}; !slices.Equal(reported, want) {
		t.Fatalf("OnAction got %q, want %q", reported, want)
	}
}

func TestSelectionBarSelectAllAndClear(t *testing.T) {
	selected := chosen()
	dom := mountBar(t, SelectionBarOpts{Selected: selected, Open: rx.New(true), All: rx.Const([]string{"a", "b", "c"})})
	dom.ByRole("button", "Select all").Click()
	if got := selected.Peek(); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Fatalf("selected = %q after Select all, want every key", got)
	}
	dom.Flush()
	dom.ByRole("button", "Clear selection").Click()
	if got := selected.Peek(); len(got) != 0 {
		t.Fatalf("selected = %q after Clear selection, want none", got)
	}
}

func TestSelectionBarHidesSelectAllWithoutAll(t *testing.T) {
	dom := mountBar(t, SelectionBarOpts{Selected: chosen(), Open: rx.New(true)})
	if dom.ByRole("button", "Select all").Exists() {
		t.Fatal("Select all is shown without All")
	}
}

func TestSelectionBarDropsKeysThatLeaveAll(t *testing.T) {
	all := rx.NewEqual([]string{"a", "b", "c"}, slices.Equal[[]string])
	selected := chosen("a", "c")
	mountBar(t, SelectionBarOpts{Selected: selected, Open: rx.New(true), All: all.Get})
	all.Set([]string{"a", "b"})
	if got := selected.Peek(); !slices.Equal(got, []string{"a"}) {
		t.Fatalf("selected = %q, want c to leave with the list", got)
	}
}

func TestSelectionBarEscapeClosesItUnlessSomethingElseUsedTheKey(t *testing.T) {
	open := rx.New(true)
	dom := mountBar(t, SelectionBarOpts{Selected: chosen("a"), Open: open})
	key := testkit.EventData{Key: "Escape"}
	dom.DispatchDocumentEventData("keydown", testkit.EventData{Key: "Enter"})
	if !open.Peek() {
		t.Fatal("another key closed the bar")
	}
	dom.DispatchDocumentEventData("keydown", key)
	if open.Peek() {
		t.Fatal("Escape left the bar open")
	}
	if data, _ := dom.ByRole("group").Attr("data-open"); data != "false" {
		t.Fatalf("data-open = %q after Escape, want false", data)
	}
}

func TestSelectionBarIsFixedOnlyOnRequest(t *testing.T) {
	for fixed, want := range map[bool]string{true: `data-fixed="true"`, false: `data-fixed="false"`} {
		html := mountBar(t, SelectionBarOpts{Selected: chosen(), Open: rx.New(true), Fixed: fixed}).HTML()
		if !strings.Contains(html, want) || !strings.Contains(html, `data-selection-bar="true"`) {
			t.Errorf("Fixed %t: got %q, want %q and data-selection-bar", fixed, html, want)
		}
	}
}

func TestSelectionBarWithoutSignalsRendersNothing(t *testing.T) {
	if html := mountBar(t, SelectionBarOpts{}).HTML(); strings.Contains(html, "data-selection-bar") {
		t.Fatalf("got %q, want nothing without Selected and Open", html)
	}
}

func TestSelectionBarProblems(t *testing.T) {
	got := SelectionBarOpts{Commands: []SelectionAction{{Action: Action{ID: "x"}}, {Action: Action{Label: kit.Lit("M"), Href: "/m"}, Children: []MenuEntry{{ID: "a"}}}}}.problems()
	for _, want := range []string{"Open is nil", "Selected is nil", `action "x" has no Label`, "Children and Href"} {
		if !slices.ContainsFunc(got, func(p string) bool { return strings.Contains(p, want) }) {
			t.Errorf("got problems %q, want one containing %q", got, want)
		}
	}
}

func TestSelectionBarCatalogHasEveryKeyInEveryLocale(t *testing.T) {
	en := SelectionBarCatalog("en")
	for _, locale := range []string{"es", "ar"} {
		catalog := SelectionBarCatalog(locale)
		for key := range en {
			if catalog[key] == "" || catalog[key] == en[key] {
				t.Errorf("%s: %s is %q, want a translation", locale, key, catalog[key])
			}
		}
		if len(catalog) != len(en) {
			t.Errorf("%s has %d keys, want %d", locale, len(catalog), len(en))
		}
	}
}

func mountRow(t *testing.T, o RecordRowOpts) *testkit.TestDOM {
	t.Helper()
	return testkit.Mount(t, func(ctx context.Context) h.Node { return RecordRow(ctx, o) })
}

func TestRecordRowHrefMakesTheTitleALink(t *testing.T) {
	html := mountRow(t, RecordRowOpts{Title: kit.Lit("Rent"), Description: kit.Lit("Monthly"), Href: "/accounts/rent"}).HTML()
	for _, want := range []string{`<a`, `href="/accounts/rent"`, `data-row-link="true"`, `>Rent<`, `data-opens="true"`} {
		if !strings.Contains(html, want) {
			t.Errorf("got %q, want it to contain %q", html, want)
		}
	}
	if strings.Contains(html, "<button") {
		t.Errorf("got %q, want the row to hold no button of its own", html)
	}
}

func TestRecordRowOnOpenMakesTheTitleAButton(t *testing.T) {
	opened := 0
	dom := mountRow(t, RecordRowOpts{Title: kit.Lit("Rent"), OnOpen: func() { opened++ }})
	button := dom.ByRole("button", "Rent")
	if !button.Exists() {
		t.Fatalf("no button named Rent in %q", dom.HTML())
	}
	if kind, _ := button.Attr("type"); kind != "button" {
		t.Errorf("type = %q, want button", kind)
	}
	button.Click()
	if opened != 1 {
		t.Fatalf("OnOpen ran %d times, want 1", opened)
	}
}

func TestRecordRowTitleIsPlainTextByDefault(t *testing.T) {
	html := mountRow(t, RecordRowOpts{Title: kit.Lit("Rent")}).HTML()
	for _, bad := range []string{"<a", "<button", "data-row-link", "data-opens"} {
		if strings.Contains(html, bad) {
			t.Errorf("got %q, want the title to stay inert (found %q)", html, bad)
		}
	}
}

func TestRecordRowMetadataTone(t *testing.T) {
	plain := mountRow(t, RecordRowOpts{Metadata: kit.Lit("Checked Dec 19")}).HTML()
	if strings.Contains(plain, "data-tone=\"warning\"") || !strings.Contains(plain, "Checked Dec 19") {
		t.Errorf("got %q, want muted metadata without a tone", plain)
	}
	toned := mountRow(t, RecordRowOpts{Metadata: kit.Lit("Last checked Oct 2"), MetadataTone: ToneWarning})
	meta := toned.QueryAll(`span[data-tone="warning"]`)
	if len(meta) != 1 {
		t.Fatalf("got %d warning metadata spans in %q, want 1", len(meta), toned.HTML())
	}
	html := toned.HTML()
	if !strings.Contains(html, `aria-hidden="true">!<`) || strings.Index(html, `aria-hidden="true">!<`) > strings.Index(html, "Last checked Oct 2") {
		t.Errorf("got %q, want the tone's icon, hidden from assistive technology, before the text", html)
	}
}

func TestRecordRowMetadataToneFnFollowsState(t *testing.T) {
	tone := rx.New(ToneNeutral)
	dom := mountRow(t, RecordRowOpts{Metadata: kit.Lit("Over its limit"), MetadataToneFn: tone.Get})
	if got := dom.QueryAll(`span[data-tone="none"]`); len(got) != 1 {
		t.Fatalf("got %d muted spans in %q, want 1", len(got), dom.HTML())
	}
	tone.Set(ToneDanger)
	dom.Flush()
	if got := dom.QueryAll(`span[data-tone="danger"]`); len(got) != 1 {
		t.Fatalf("got %d danger spans in %q, want 1", len(got), dom.HTML())
	}
	if !strings.Contains(dom.HTML(), "\u00d7") {
		t.Errorf("got %q, want the danger icon", dom.HTML())
	}
}

func TestRecordRowShowsACheckboxWhileSelecting(t *testing.T) {
	selected, selecting := chosen("b"), rx.New(false)
	dom := mountRow(t, RecordRowOpts{Title: kit.Lit("Rent"), SelectKey: "a", Selected: selected, Selecting: selecting})
	if dom.ByRole("checkbox").Exists() {
		t.Fatal("the checkbox shows while Selecting is false")
	}
	selecting.Set(true)
	dom.Flush()
	box := dom.ByRole("checkbox", "Rent")
	if !box.Exists() {
		t.Fatalf("no checkbox named Rent in %q", dom.HTML())
	}
	box.Click()
	if got := selected.Peek(); !slices.Equal(got, []string{"b", "a"}) {
		t.Fatalf("selected = %q after the click, want a added", got)
	}
	dom.Flush()
	if state, _ := dom.ByRole("checkbox", "Rent").Attr("aria-checked"); state != "true" {
		t.Errorf("aria-checked = %q, want true", state)
	}
	selected.Set([]string{"b"})
	dom.Flush()
	if state, _ := dom.ByRole("checkbox", "Rent").Attr("aria-checked"); state != "false" {
		t.Errorf("aria-checked = %q after the selection dropped a, want false", state)
	}
	dom.ByRole("checkbox", "Rent").Click()
	dom.ByRole("checkbox", "Rent").Click()
	if got := selected.Peek(); !slices.Equal(got, []string{"b"}) {
		t.Fatalf("selected = %q after two clicks, want b alone", got)
	}
}
