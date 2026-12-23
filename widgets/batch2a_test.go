//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWerks/validate"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// #321: BottomBar "/" item is only current on "/".
func TestBottomBarRootHrefExactMatch(t *testing.T) {
	items := []BottomBarItem{
		{ID: "home", Label: kit.Lit("Home"), Icon: "H", Href: "/"},
		{ID: "accounts", Label: kit.Lit("Accounts"), Icon: "A", Href: "/accounts"},
	}
	for _, tc := range []struct {
		path string
		want string
	}{
		{"/", "Home"},
		{"/accounts", "Accounts"},
		{"/accounts/checking", "Accounts"},
		{"/unknown", ""},
	} {
		t.Run(tc.path, func(t *testing.T) {
			got := marked(t, tc.path, items...)
			if tc.want == "" {
				if len(got) != 0 {
					t.Errorf("path %s: got %v, want none", tc.path, got)
				}
				return
			}
			if len(got) != 1 || got[0] != tc.want {
				t.Errorf("path %s: got %v, want [%s]", tc.path, got, tc.want)
			}
		})
	}
}

// #306: parsePxLength parses literal CSS pixel lengths and rejects relative expressions.
func TestParsePxLength(t *testing.T) {
	tests := []struct {
		raw  string
		want float64
		ok   bool
	}{
		{"", 0, true},
		{"  ", 0, true},
		{"0", 0, true},
		{"0px", 0, true},
		{"56px", 56, true},
		{" 56.5px ", 56.5, true},
		{"3.5rem", 0, false},
		{"calc(var(--fw-size-bottom-bar) + env(safe-area-inset-bottom))", 0, false},
		{"-10px", 0, false},
		{"NaNpx", 0, false},
		{"Infpx", 0, false},
	}
	for _, tc := range tests {
		t.Run(tc.raw, func(t *testing.T) {
			got, ok := parsePxLength(tc.raw)
			if got != tc.want || ok != tc.ok {
				t.Errorf("parsePxLength(%q) = (%v, %v), want (%v, %v)", tc.raw, got, ok, tc.want, tc.ok)
			}
		})
	}
}

// #308, #306: fitSubmenuOffsets keeps nested menus inside the viewport and clear of a BottomBar.
func TestFitSubmenuOffsets(t *testing.T) {
	tests := []struct {
		name                            string
		anchor, popup                   overlayRect
		vw, vh                          float64
		posX, posY, gap, pad, bottomBar float64
		rtl                             bool
		wantInViewport                  bool
		wantBelow                       bool
		wantAbove                       bool
	}{
		{
			name:   "desktop fits right",
			anchor: overlayRect{left: 100, top: 80, right: 260, bottom: 112, w: 160, h: 32},
			popup:  overlayRect{w: 180, h: 120}, vw: 1280, vh: 720,
			posX: 268, posY: 80, gap: 8, pad: 8, wantInViewport: true,
		},
		{
			name:   "phone 360px right-edge menu opens below inside viewport",
			anchor: overlayRect{left: 152, top: 100, right: 352, bottom: 136, w: 200, h: 36},
			popup:  overlayRect{w: 196, h: 160}, vw: 360, vh: 740,
			posX: -52, posY: 100, gap: 8, pad: 8, wantInViewport: true, wantBelow: true,
		},
		{
			name:   "phone 360px RTL opens below inside viewport",
			anchor: overlayRect{left: 8, top: 100, right: 208, bottom: 136, w: 200, h: 36},
			popup:  overlayRect{w: 196, h: 160}, vw: 360, vh: 740,
			posX: 216, posY: 100, gap: 8, pad: 8, rtl: true, wantInViewport: true, wantBelow: true,
		},
		{
			name:   "short viewport opens above when below clips",
			anchor: overlayRect{left: 152, top: 500, right: 352, bottom: 536, w: 200, h: 36},
			popup:  overlayRect{w: 196, h: 160}, vw: 360, vh: 580,
			posX: -52, posY: 500, gap: 8, pad: 8, wantInViewport: true, wantAbove: true,
		},
		{
			name:   "phone 360x800 with 56px BottomBar flips submenu above parent entry",
			anchor: overlayRect{left: 152, top: 550, right: 352, bottom: 586, w: 200, h: 36},
			popup:  overlayRect{w: 196, h: 160}, vw: 360, vh: 800,
			posX: -52, posY: 550, gap: 8, pad: 12, bottomBar: 56, wantInViewport: true, wantAbove: true,
		},
		{
			name:   "phone 360x800 with 56px BottomBar clamps tall submenu above bar",
			anchor: overlayRect{left: 152, top: 380, right: 352, bottom: 416, w: 200, h: 36},
			popup:  overlayRect{w: 196, h: 420}, vw: 360, vh: 800,
			posX: -52, posY: 380, gap: 8, pad: 12, bottomBar: 56, wantInViewport: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			x, y := fitSubmenuOffsets(tc.anchor, tc.popup, tc.vw, tc.vh, tc.posX, tc.posY, tc.gap, tc.pad, tc.bottomBar, tc.rtl)
			if tc.wantInViewport {
				if x < tc.pad || x+tc.popup.w > tc.vw-tc.pad {
					t.Errorf("x=%v (right=%v) outside [%v, %v]", x, x+tc.popup.w, tc.pad, tc.vw-tc.pad)
				}
				maxBottom := tc.vh - tc.pad - tc.bottomBar
				if y < tc.pad || y+tc.popup.h > maxBottom {
					t.Errorf("y=%v (bottom=%v) outside [%v, %v]", y, y+tc.popup.h, tc.pad, maxBottom)
				}
			}
			if tc.wantBelow && y < tc.anchor.bottom {
				t.Errorf("got y=%v, want submenu below anchor bottom=%v", y, tc.anchor.bottom)
			}
			if tc.wantAbove && y+tc.popup.h > tc.anchor.top {
				t.Errorf("got y+h=%v, want submenu above anchor top=%v", y+tc.popup.h, tc.anchor.top)
			}
		})
	}
}

// #307: Forced-colors rules exist on NavRail and Tabs sheets.
func TestForcedColorsRulesPresent(t *testing.T) {
	mux := router.New()
	mux.Handle("/", func(ctx context.Context, _ *router.Context) h.Node {
		return h.Div(
			NavRail(ctx, NavRailOpts{Groups: []NavGroup{{Items: []NavItem{{ID: "a", Label: kit.Lit("A")}}}}}),
			Tabs(ctx, TabsOpts{Slide: true, Tabs: []Tab{{ID: "t1", Label: kit.Lit("One"), Body: func(context.Context) h.Node { return h.T("1") }}}}),
		)
	})
	norm := strings.ReplaceAll(testkit.RenderSSR(t, app.New(mux), "/").HTML, " ", "")
	for _, want := range []string{"forced-colors:active", "Highlight", "Canvas", "forced-color-adjust:none"} {
		if !strings.Contains(norm, strings.ReplaceAll(want, " ", "")) {
			t.Errorf("SSR HTML/CSS missing %q", want)
		}
	}
}

// #311 & #310: Form HeadingLevel (including folded) and button Leading icons.
func TestFormHeadingLevelAndLeadingIcons(t *testing.T) {
	icon := func(id string) func(context.Context) h.Node {
		return func(context.Context) h.Node { return h.Span(h.Data("icon", id), h.T("*")) }
	}
	render := func(level int) *testkit.TestDOM {
		return testkit.Mount(t, func(ctx context.Context) h.Node {
			model := validate.NewTypedForm(ctx, formTestValues{})
			name := BindTypedField(formTestStringAdapter(model, "name"))
			return Form(ctx, FormOpts[formTestValues]{
				Model:        model,
				HeadingLevel: level,
				SubmitLabel:  kit.Lit("Save"), SubmitLeading: icon("submit"),
				ResetLabel: kit.Lit("Reset"), ResetLeading: icon("reset"),
				CancelLabel: kit.Lit("Cancel"), CancelLeading: icon("cancel"),
				Fields: []FormField[formTestValues]{
					{Field: Field{Kind: FieldHeading, Label: kit.Lit("Plain group")}},
					{Field: Field{Kind: FieldHeading, Label: kit.Lit("Folded group"), Fold: true}},
					{Field: Field{Name: "name", Label: kit.Lit("Name")}, Binding: name},
				},
			})
		})
	}
	def := render(0)
	if got := len(def.QueryAll("h4")); got != 2 {
		t.Errorf("default HeadingLevel: got %d h4 headings, want 2", got)
	}
	custom := render(3)
	if got := len(custom.QueryAll("h3")); got != 2 {
		t.Errorf("HeadingLevel 3: got %d h3 headings, want 2", got)
	}
	for _, want := range []string{"submit", "reset", "cancel"} {
		if got := len(custom.QueryAll(`[data-icon="` + want + `"]`)); got != 1 {
			t.Errorf("missing leading icon %q (got %d)", want, got)
		}
	}
	if p := (formOpts{Fields: []formField{{Field: Field{Name: "a", Label: kit.Lit("A")}}}, HeadingLevel: 9}).problems(); len(p) == 0 {
		t.Error("expected warning for HeadingLevel 9")
	}
}

// #310: EditablePanel and Conversation Leading icons on built-in buttons.
func TestEditablePanelAndConversationLeadingIcons(t *testing.T) {
	icon := func(id string) func(context.Context) h.Node {
		return func(context.Context) h.Node { return h.Span(h.Data("icon", id), h.T("*")) }
	}
	editing := rx.New(false)
	ed := testkit.Mount(t, func(ctx context.Context) h.Node {
		return EditablePanel(ctx, EditablePanelOpts{
			Title: kit.Lit("Memo"), Editing: editing,
			EditLeading: icon("edit"), SaveLeading: icon("save"), CancelLeading: icon("cancel"),
			Summary: func(context.Context) h.Node { return h.P(h.T("Summary")) },
			Editor:  func(context.Context) h.Node { return h.P(h.T("Editor")) },
			OnSave:  func() bool { return true },
		})
	})
	if len(ed.QueryAll(`[data-icon="edit"]`)) != 1 {
		t.Errorf("EditablePanel missing EditLeading icon")
	}
	editing.Set(true)
	ed.Flush()
	if len(ed.QueryAll(`[data-icon="save"]`)) != 1 || len(ed.QueryAll(`[data-icon="cancel"]`)) != 1 {
		t.Errorf("EditablePanel missing SaveLeading/CancelLeading icons")
	}

	conv := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Conversation(ctx, ConversationOpts{
			Label: kit.Lit("Chat"), Busy: rx.Const(true),
			SendLeading: icon("send"), CancelLeading: icon("stop"),
			OnSend: func(string, []ConversationAttachment) {}, OnCancel: func() {},
		})
	})
	if len(conv.QueryAll(`[data-icon="send"]`)) != 1 || len(conv.QueryAll(`[data-icon="stop"]`)) != 1 {
		t.Errorf("Conversation missing SendLeading/CancelLeading icons")
	}
}

// #313: Tab.Leading, MenuEntry.Leading (plus Children + Attrs), Command.Leading.
func TestLeadingOnTabMenuAndCommand(t *testing.T) {
	icon := func(id string) func(context.Context) h.Node {
		return func(context.Context) h.Node { return h.Span(h.Data("icon", id), h.T("*")) }
	}
	if !menuHasLead([]MenuEntry{{ID: "x", Label: kit.Lit("X"), Leading: icon("x")}}) {
		t.Error("menuHasLead returned false for entry with Leading")
	}
	tabsDOM := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Tabs(ctx, TabsOpts{Tabs: []Tab{{ID: "a", Label: kit.Lit("Alpha"), Leading: icon("tab-a"), Body: func(context.Context) h.Node { return h.T("A") }}}})
	})
	if len(tabsDOM.QueryAll(`[data-icon="tab-a"]`)) != 1 {
		t.Error("Tabs did not render Tab.Leading")
	}
	open := rx.New(true)
	cmdDOM := testkit.Mount(t, func(ctx context.Context) h.Node {
		return CommandPalette(ctx, CommandOpts{Open: open, Commands: []Command{{ID: "c1", Label: kit.Lit("Open"), Leading: icon("cmd-1")}}})
	})
	if len(cmdDOM.QueryAll(`[data-icon="cmd-1"]`)) != 1 {
		t.Error("CommandPalette did not render Command.Leading")
	}
	// Verify MenuEntry with Children preserves Attrs and renders Leading.
	menuDOM := testkit.Mount(t, func(ctx context.Context) h.Node {
		menu := a11y.NewMenu(ctx, a11y.MenuOptions{Items: []a11y.MenuItem{{Label: "More"}}})
		menu.Show()
		entries := []MenuEntry{{ID: "sub", Label: kit.Lit("Sub"), Leading: icon("sub-lead"), Attrs: []h.Item{h.Data("entry", "sub")}, Children: []MenuEntry{{ID: "leaf", Label: kit.Lit("Leaf")}}}}
		_, commands, before := menuModel(ctx, entries, nil, nil)
		return menuPanel(menu, commands, before, &h.ElRef{}, a11y.BottomStart, false, nil, "", "--fw-space-xs", nil, func() {}, kit.Common{})
	})
	if len(menuDOM.QueryAll(`[data-entry="sub"]`)) != 1 {
		t.Error("MenuEntry with Children ignored Attrs")
	}
	if len(menuDOM.QueryAll(`[data-icon="sub-lead"]`)) != 1 {
		t.Error("MenuEntry with Children did not render Leading")
	}
}

// #314: CommandPalette Rank, GroupHeadings, CommandsFn.
func TestCommandPaletteRankHeadingsAndDynamic(t *testing.T) {
	entries := []resolvedCommand{
		{command: Command{ID: "kw"}, label: "Settings", searchText: "Settings open"},
		{command: Command{ID: "prefix"}, label: "Open file", searchText: "Open file"},
		{command: Command{ID: "tie"}, label: "Open tab", searchText: "Open tab"},
	}
	got := commandFilterAndRank(entries, "open", nil, func(c Command, text, q string) int {
		if strings.HasPrefix(strings.ToLower(c.ID), "p") || strings.HasPrefix(strings.ToLower(c.ID), "t") {
			return 10
		}
		return 1
	})
	if len(got) != 3 || got[0].command.ID != "prefix" || got[1].command.ID != "tie" || got[2].command.ID != "kw" {
		t.Fatalf("unexpected rank order: %+v", got)
	}

	cmds := rx.NewEqual([]Command{
		{ID: "a", Label: kit.Lit("First"), Group: kit.Lit("Nav")},
		{ID: "b", Label: kit.Lit("Second"), Group: kit.Lit("Nav")},
		{ID: "c", Label: kit.Lit("Third"), Group: kit.Lit("Tools")},
	}, nil)
	open := rx.New(true)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return CommandPalette(ctx, CommandOpts{Open: open, GroupHeadings: true, CommandsFn: cmds.Get})
	})
	headings := dom.QueryAll(`li[role="presentation"]`)
	if len(headings) != 2 || headings[0].Text() != "Nav" || headings[1].Text() != "Tools" {
		t.Fatalf("got %d headings, want Nav and Tools", len(headings))
	}
	cmds.Set(append(cmds.Peek(), Command{ID: "d", Label: kit.Lit("Fourth"), Group: kit.Lit("Tools")}))
	dom.Flush()
	if opts := dom.QueryAll(`li[role="option"]`); len(opts) != 4 {
		t.Fatalf("after CommandsFn update: got %d options, want 4", len(opts))
	}

	// Update same command ID with new OnRun, Shortcut, and Leading.
	runs := []string{}
	iconV := func(id string) func(context.Context) h.Node {
		return func(context.Context) h.Node { return h.Span(h.Data("lead", id), h.T(id)) }
	}
	liveCmds := rx.NewEqual([]Command{
		{ID: "x", Label: kit.Lit("Execute"), Shortcut: "Ctrl+1", Leading: iconV("v1"), OnRun: func() { runs = append(runs, "v1") }},
	}, nil)
	liveOpen := rx.New(true)
	liveDOM := testkit.Mount(t, func(ctx context.Context) h.Node {
		return CommandPalette(ctx, CommandOpts{Open: liveOpen, CommandsFn: liveCmds.Get})
	})
	if len(liveDOM.QueryAll(`[data-lead="v1"]`)) != 1 || !strings.Contains(liveDOM.Text(), "Ctrl+1") {
		t.Fatalf("initial command missing v1 lead or Ctrl+1 shortcut: %q", liveDOM.Text())
	}
	liveCmds.Set([]Command{
		{ID: "x", Label: kit.Lit("Execute"), Shortcut: "Ctrl+2", Leading: iconV("v2"), OnRun: func() { runs = append(runs, "v2") }},
	})
	liveDOM.Flush()
	if len(liveDOM.QueryAll(`[data-lead="v2"]`)) != 1 || !strings.Contains(liveDOM.Text(), "Ctrl+2") || strings.Contains(liveDOM.Text(), "Ctrl+1") {
		t.Fatalf("updated command did not render v2 lead / Ctrl+2 shortcut: %q", liveDOM.Text())
	}
	liveDOM.QueryAll(`li[role="option"]`)[0].Click()
	liveDOM.Flush()
	if len(runs) != 1 || runs[0] != "v2" {
		t.Fatalf("click ran %v, want [v2]", runs)
	}
}

// #315: PeriodPicker granularity-aware labels and wrapping inline CSS.
func TestPeriodPickerLabelsAndWrap(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return PeriodPicker(ctx, PeriodPickerOpts{
			Layout:       PeriodInline,
			Granularity:  PeriodMonth,
			ReferenceDay: a11y.CalendarDate{Year: 2026, Month: time.May, Day: 1},
			Label:        kit.Lit("Period"),
			Presets: []PeriodPreset{{ID: "m", Label: kit.Lit("Month"), Resolve: func(d a11y.CalendarDate) (a11y.CalendarDate, a11y.CalendarDate) {
				return a11y.CalendarDate{Year: d.Year, Month: d.Month, Day: 1}, a11y.CalendarDate{Year: d.Year, Month: d.Month, Day: a11y.DaysInMonth(d.Year, d.Month)}
			}}},
		})
	})
	btns := dom.QueryAll("button")
	if len(btns) < 2 {
		t.Fatalf("got %d buttons, want at least 2", len(btns))
	}
	prev, _ := btns[0].Attr("aria-label")
	next, _ := btns[1].Attr("aria-label")
	if prev != "Previous month" || next != "Next month" {
		t.Fatalf("got prev=%q next=%q, want Previous month / Next month", prev, next)
	}
	for _, loc := range []string{"en", "es", "ar"} {
		cat := calendarMessages(loc)
		for _, k := range []string{"day", "week", "month", "quarter", "year"} {
			if cat["wg.period.previous."+k] == "" || cat["wg.period.next."+k] == "" {
				t.Errorf("locale %s missing period %s step labels", loc, k)
			}
		}
	}
	mux := router.New()
	mux.Handle("/", func(ctx context.Context, _ *router.Context) h.Node {
		return PeriodPicker(ctx, PeriodPickerOpts{
			Layout: PeriodInline, Granularity: PeriodMonth,
			ReferenceDay: a11y.CalendarDate{Year: 2026, Month: time.May, Day: 1},
			Label:        kit.Lit("Period"),
			Presets: []PeriodPreset{
				{ID: "m", Label: kit.Lit("Month"), Resolve: func(d a11y.CalendarDate) (a11y.CalendarDate, a11y.CalendarDate) {
					return a11y.CalendarDate{Year: d.Year, Month: d.Month, Day: 1}, a11y.CalendarDate{Year: d.Year, Month: d.Month, Day: a11y.DaysInMonth(d.Year, d.Month)}
				}},
				{ID: "y", Label: kit.Lit("Year"), Resolve: func(d a11y.CalendarDate) (a11y.CalendarDate, a11y.CalendarDate) {
					return a11y.CalendarDate{Year: d.Year, Month: time.January, Day: 1}, a11y.CalendarDate{Year: d.Year, Month: time.December, Day: 31}
				}},
			},
		})
	})
	html := strings.ReplaceAll(testkit.RenderSSR(t, app.New(mux), "/").HTML, " ", "")
	if !strings.Contains(html, "white-space:normal") {
		t.Error("PeriodInline CSS should allow wrapping with white-space: normal")
	}
}

// #317: FilterBar OptionsFn (keeping pre-existing choice) and custom Render + ChipLabel.
func TestFilterBarOptionsFnAndCustomRender(t *testing.T) {
	opts := rx.NewEqual([]FilterOption(nil), nil)
	state := NewFilterBarState(FilterBarState{Choices: []FilterChoice{{Facet: "account", Value: "acc-1"}, {Facet: "amount", Value: "20..100"}}})
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return FilterBar(ctx, FilterBarOpts{
			State: state, Preset: FilterBarFolded,
			Facets: []FilterFacet{
				{ID: "account", Label: kit.Lit("Account"), OptionsFn: opts.Get},
				{ID: "amount", Label: kit.Lit("Amount"), ChipLabel: func(_ context.Context, v string) kit.Text { return kit.Lit("Between " + v) },
					Render: func(ctx context.Context, fc FilterFacetControl) h.Node {
						return h.Button(h.ID(fc.ID+"-set"), h.Click(func() { fc.Set([]string{"50..200"}) }), h.T("Set range"))
					}},
			},
		})
	})
	if len(state.Peek().Choices) != 2 {
		t.Fatalf("expected pre-existing choice preserved before options load, got %+v", state.Peek().Choices)
	}
	if !strings.Contains(dom.Text(), "Between 20..100") {
		t.Errorf("expected custom ChipLabel in DOM, got %q", dom.Text())
	}
	opts.Set([]FilterOption{{ID: "acc-1", Label: kit.Lit("Checking")}})
	dom.Flush()
	if !strings.Contains(dom.Text(), "Checking") {
		t.Errorf("expected loaded option label Checking in DOM, got %q", dom.Text())
	}

	// FacetButtons with OptionsFn updates button labels on rename, and ChipLabel wins over option Label.
	btnOpts := rx.NewEqual([]FilterOption{{ID: "a", Label: kit.Lit("Alpha")}}, nil)
	btnState := NewFilterBarState(FilterBarState{Choices: []FilterChoice{{Facet: "tag", Value: "a"}}})
	btnDOM := testkit.Mount(t, func(ctx context.Context) h.Node {
		return FilterBar(ctx, FilterBarOpts{
			State: btnState,
			Facets: []FilterFacet{
				{ID: "tag", Label: kit.Lit("Tag"), OptionsFn: btnOpts.Get, ChipLabel: func(_ context.Context, v string) kit.Text { return kit.Lit("Custom:" + v) }},
			},
		})
	})
	if !strings.Contains(btnDOM.Text(), "Alpha") {
		t.Fatalf("expected initial button label Alpha, got %q", btnDOM.Text())
	}
	if !strings.Contains(btnDOM.Text(), "Custom:a") {
		t.Fatalf("expected ChipLabel to take precedence over option label Alpha, got %q", btnDOM.Text())
	}
	btnOpts.Set([]FilterOption{{ID: "a", Label: kit.Lit("Renamed")}})
	btnDOM.Flush()
	if !strings.Contains(btnDOM.Text(), "Renamed") || strings.Contains(btnDOM.Text(), "Alpha") {
		t.Fatalf("expected FacetButtons label to update to Renamed, got %q", btnDOM.Text())
	}
}

// #318: ExpressionEditor diagnostic excerpt highlights offending UTF-8 range safely.
func TestExpressionDiagExcerpt(t *testing.T) {
	before, mark, after, ok := expressionDiagExcerpt("rent + food * ", ExpressionDiagnostic{Start: 12, End: 14})
	if !ok || before != "rent + food " || mark != "* " || after != "" {
		t.Fatalf("got (%q, %q, %q, %v), want (%q, %q, %q, true)", before, mark, after, ok, "rent + food ", "* ", "")
	}
	if _, _, _, ok := expressionDiagExcerpt("rent", ExpressionDiagnostic{Start: 0, End: 0}); ok {
		t.Error("empty range should return ok=false")
	}
	if _, _, _, ok := expressionDiagExcerpt("rent", ExpressionDiagnostic{Start: 3, End: 2}); ok {
		t.Error("inverted range should return ok=false")
	}
	_, clamped, _, ok := expressionDiagExcerpt("a + b", ExpressionDiagnostic{Start: 4, End: 99})
	if !ok || clamped != "b" {
		t.Fatalf("expected clamped mark %q, got (%q, %v)", "b", clamped, ok)
	}
}
