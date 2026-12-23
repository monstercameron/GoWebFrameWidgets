//go:build !js || !wasm

package widgets

import (
	"context"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	glyphpkg "github.com/monstercameron/GoWebFrameWidgets/widgets/glyph"
)

// every builds each widget with options that hold nothing.
func every(ctx context.Context) map[string]func() h.Node {
	return map[string]func() h.Node{
		"AvatarGroup":      func() h.Node { return AvatarGroup(ctx, AvatarGroupOpts{}) },
		"Conversation":     func() h.Node { return Conversation(ctx, ConversationOpts{}) },
		"DashboardGrid":    func() h.Node { return DashboardGrid(ctx, DashboardGridOpts{}) },
		"ExpressionEditor": func() h.Node { return ExpressionEditor(ctx, ExpressionEditorOpts{}) },
		"FilterBar":        func() h.Node { return FilterBar(ctx, FilterBarOpts{}) },
		"FlowSteps":        func() h.Node { return FlowSteps(ctx, FlowStepsOpts{}) },
		"DashboardFlow":    func() h.Node { return DashboardFlow(ctx, DashboardFlowOpts{}) },
		"Icon":             func() h.Node { return Icon(ctx, IconOpts{}) },
		"Glyph":            func() h.Node { return glyphpkg.Glyph(ctx, glyphpkg.Opts{}) },
		"ImageGallery":     func() h.Node { return ImageGallery(ctx, ImageGalleryOpts{}) },
		"Lightbox":         func() h.Node { return NewLightbox(ctx, LightboxOpts{}).Node(ctx) },
		"MatrixTable":      func() h.Node { return MatrixTable(ctx, MatrixTableOpts{}) },
		"DataGrid":         func() h.Node { return DataGrid(ctx, DataGridOpts[string]{}) },
		"NodeEditor":       func() h.Node { return NodeEditor(ctx, NodeEditorOpts{}) },
		"PeriodPicker":     func() h.Node { return PeriodPicker(ctx, PeriodPickerOpts{}) },
		"RecordList":       func() h.Node { return RecordList(ctx, RecordListOpts[string]{}) },
		"RecordRow":        func() h.Node { return RecordRow(ctx, RecordRowOpts{}) },
		"SelectionBar":     func() h.Node { return SelectionBar(ctx, SelectionBarOpts{}) },
		"ReviewQueue":      func() h.Node { return ReviewQueue(ctx, ReviewQueueOpts{}) },
		"ChangeReview":     func() h.Node { return ChangeReview(ctx, ChangeReviewOpts{}) },
		"RuleBuilder":      func() h.Node { return RuleBuilder(ctx, RuleBuilderOpts{}) },
		"StatusPipeline":   func() h.Node { return StatusPipeline(ctx, StatusPipelineOpts{}) },
		"TransferList":     func() h.Node { return TransferList(ctx, TransferListOpts{}) },
		"TreeSelect":       func() h.Node { return TreeSelect(ctx, TreeSelectOpts{}) },
		"Board":            func() h.Node { return Board(ctx, BoardOpts[string]{}) },
		"UploadQueue":      func() h.Node { return UploadQueue(ctx, UploadQueueOpts{}) },
		"ImportWizard":     func() h.Node { return ImportWizard(ctx, ImportWizardOpts{}) },
		"Repeater":         func() h.Node { return Repeater(ctx, RepeaterOpts[int, string]{}) },
		"EditablePanel":    func() h.Node { return EditablePanel(ctx, EditablePanelOpts{}) },
		"SortableList":     func() h.Node { return SortableList(ctx, SortableListOpts[string]{}) },
		"SplitButton":      func() h.Node { return SplitButton(ctx, SplitButtonOpts{}) },
		"TokenField":       func() h.Node { return TokenField(ctx, TokenFieldOpts{}) },
		"Accordion":        func() h.Node { return Accordion(ctx, AccordionOpts{}) },
		"Alert":            func() h.Node { return Alert(ctx, AlertOpts{}) },
		"AppShell":         func() h.Node { return AppShell(ctx, AppShellOpts{}) },
		"Banner":           func() h.Node { return Banner(ctx, BannerOpts{}) },
		"Callout":          func() h.Node { return Callout(ctx, CalloutOpts{}) },
		"Card":             func() h.Node { return Card(ctx, CardOpts{}) },
		"Carousel":         func() h.Node { return Carousel(ctx, CarouselOpts{}) },
		"CodeBlock":        func() h.Node { return CodeBlock(ctx, CodeBlockOpts{}) },
		"Container":        func() h.Node { return Container(ctx, ContainerOpts{}) },
		"CopyField":        func() h.Node { return CopyField(ctx, CopyFieldOpts{}) },
		"DataTable":        func() h.Node { return DataTable(ctx, DataTableOpts[string]{}) },
		"DateRangePicker":  func() h.Node { return DateRangePicker(ctx, DateRangePickerOpts{}) },
		"Divider":          func() h.Node { return Divider(ctx, DividerOpts{}) },
		"FeatureGrid":      func() h.Node { return FeatureGrid(ctx, FeatureGridOpts{}) },
		"FileDrop":         func() h.Node { return FileDrop(ctx, FileDropOpts{}) },
		"Footer":           func() h.Node { return Footer(ctx, FooterOpts{}) },
		"Grid":             func() h.Node { return Grid(ctx, GridOpts{}) },
		"Hero":             func() h.Node { return Hero(ctx, HeroOpts{}) },
		"HoverCard":        func() h.Node { return HoverCard(ctx, HoverCardOpts{}) },
		"IndexList":        func() h.Node { return IndexList(ctx, IndexListOpts{}) },
		"List":             func() h.Node { return List(ctx, ListOpts{}) },
		"LanguageSwitch":   func() h.Node { return LanguageSwitch(ctx, LanguageSwitchOpts{}) },
		"ModeToggle":       func() h.Node { return NewModeToggle(ctx, ModeToggleOpts{}).Node(ctx) },
		"NavBar":           func() h.Node { return NavBar(ctx, NavBarOpts{}) },
		"NavRail":          func() h.Node { return NavRail(ctx, NavRailOpts{}) },
		"BottomBar":        func() h.Node { return BottomBar(ctx, BottomBarOpts{}) },
		"PageHeader":       func() h.Node { return PageHeader(ctx, PageHeaderOpts{}) },
		"SpecSection":      func() h.Node { return SpecSection(ctx, SpecSectionOpts{}) },
		"SkipLink":         func() h.Node { return SkipLink(ctx, SkipLinkOpts{}) },
		"Stack":            func() h.Node { return Stack(ctx, StackOpts{}) },
		"StatGrid":         func() h.Node { return StatGrid(ctx, StatGridOpts{}) },
		"Avatar":           func() h.Node { return Avatar(ctx, AvatarOpts{}) },
		"Badge":            func() h.Node { return Badge(ctx, BadgeOpts{}) },
		"BackToTop":        func() h.Node { return NewBackToTop(ctx, BackToTopOpts{}).Button(ctx, kit.Lit("Back to top")) },
		"SectionNav":       func() h.Node { return NewSectionNav(ctx, nil, SectionNavOpts{}).Node(ctx, kit.Lit("On this page")) },
		"Breadcrumbs":      func() h.Node { return Breadcrumbs(ctx, BreadcrumbsOpts{}) },
		"Calendar":         func() h.Node { return Calendar(ctx, CalendarOpts{}) },
		"CommandPalette":   func() h.Node { return CommandPalette(ctx, CommandOpts{}) },
		"ContextMenu":      func() h.Node { return ContextMenu(ctx, ContextMenuOpts{}) },
		"Descriptions":     func() h.Node { return Descriptions(ctx, DescriptionsOpts{}) },
		"Embed":            func() h.Node { return Embed(ctx, EmbedOpts{}) },
		"Dialog":           func() h.Node { return Dialog(ctx, DialogOpts{}) },
		"Video":            func() h.Node { return Video(ctx, VideoOpts{}) },
		"Drawer":           func() h.Node { return Drawer(ctx, DrawerOpts{}) },
		"EmptyState":       func() h.Node { return EmptyState(ctx, EmptyOpts{}) },
		"Form":             func() h.Node { return Form(ctx, FormOpts[struct{}]{}) },
		"Fields":           func() h.Node { return Fields(ctx, FieldsOpts[struct{}]{}) },
		"Menu":             func() h.Node { return Menu(ctx, MenuOpts{}) },
		"Menubar":          func() h.Node { return Menubar(ctx, MenubarOpts{}) },
		"Pagination":       func() h.Node { return Pagination(ctx, PaginationOpts{}) },
		"Panel":            func() h.Node { return Panel(ctx, PanelOpts{}) },
		"Popover":          func() h.Node { return Popover(ctx, PopoverOpts{}) },
		"ShowMore":         func() h.Node { return ShowMore(ctx, ShowMoreOpts[string]{}) },
		"Skeleton":         func() h.Node { return Skeleton(ctx, SkeletonOpts{}) },
		"Spinner":          func() h.Node { return Spinner(ctx, SpinnerOpts{}) },
		"SplitPane":        func() h.Node { return SplitPane(ctx, SplitOpts{}) },
		"Spotlight":        func() h.Node { return NewSpotlight(ctx, SpotlightOpts{}).Node(ctx) },
		"Stat":             func() h.Node { return Stat(ctx, StatOpts{}) },
		"Stepper":          func() h.Node { return Stepper(ctx, StepperOpts{}) },
		"Table":            func() h.Node { return Table(ctx, TableOpts[string]{}) },
		"Tabs":             func() h.Node { return Tabs(ctx, TabsOpts{}) },
		"TagInput":         func() h.Node { return TagInput(ctx, TagInputOpts{}) },
		"Timeline":         func() h.Node { return Timeline(ctx, TimelineOpts{}) },
		"Toaster":          func() h.Node { return NewToaster(ctx, ToasterOpts{}).Node(ctx) },
		"Toolbar":          func() h.Node { return Toolbar(ctx, ToolbarOpts{}) },
		"Tooltip":          func() h.Node { return Tooltip(ctx, TooltipOpts{}) },
		"Tree":             func() h.Node { return Tree(ctx, TreeOpts{}) },
		"VirtualList":      func() h.Node { return VirtualList(ctx, VirtualListOpts{}) },
	}
}

// A widget given nothing warns, and renders instead of crashing the page.
func TestZeroOptionsDoNotPanic(t *testing.T) {
	ctx, owner := rx.NewRootContext(context.Background())
	defer owner.Dispose()
	for name, render := range every(ctx) {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("got panic %v, want a rendered node", r)
				}
			}()
			if render() == nil {
				t.Error("got nil, want a node")
			}
		})
	}
}

func TestTwoOfAWidgetShareNoIDs(t *testing.T) {
	for name := range every(context.Background()) {
		t.Run(name, func(t *testing.T) {
			dom := testkit.Mount(t, func(ctx context.Context) h.Node {
				render := every(ctx)[name]
				return h.Div(render(), render())
			})
			seen := map[string]bool{}
			for _, el := range dom.QueryAllHandles("[id]") {
				id, _ := el.(interface{ GetAttr(string) (string, bool) }).GetAttr("id")
				if seen[id] {
					t.Errorf("id %q is used twice", id)
				}
				seen[id] = true
			}
		})
	}
}

// Space between widgets belongs to whatever lays them out. A menu's separator
// and a tree's guide line are spaced inside their own widget. An auto margin adds
// none, and that of a surface's body only takes back its room for a focus ring.
func TestWidgetsSetNoMargins(t *testing.T) {
	// scroll-margin adds no space: it only says where a scroll to the element stops.
	margin := regexp.MustCompile(`(?:^|[^a-z-])margin[a-z-]*:\s*([^;"]+)`)
	files, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if !strings.HasSuffix(f.Name(), ".go") || strings.HasSuffix(f.Name(), "_test.go") {
			continue
		}
		src, err := os.ReadFile(f.Name())
		if err != nil {
			t.Fatal(err)
		}
		exempt := false // inside the menuSep declaration, which spans two lines
		for line := range strings.Lines(string(src)) {
			if exempt {
				exempt = false
				continue
			}
			if strings.Contains(line, "menuSep ") {
				exempt = true
				continue
			}
			if strings.Contains(line, `[data-guides="true"]`) || strings.Contains(line, "--w-ring: ") {
				continue
			}
			for _, m := range margin.FindAllStringSubmatch(line, -1) {
				if v := strings.TrimSpace(m[1]); v != "0" && v != "auto" {
					t.Errorf("%s: %q adds space around a widget; use gap in the parent", f.Name(), m[0])
				}
			}
		}
	}
}

func TestEveryCatalogueHasTheSameKeys(t *testing.T) {
	en := Catalog("en")
	for _, locale := range []string{"es", "ar"} {
		other := Catalog(locale)
		if len(other) != len(en) {
			t.Errorf("%s has %d messages, en has %d", locale, len(other), len(en))
		}
		for key := range en {
			if other[key] == "" {
				t.Errorf("%s has no message for %s", locale, key)
			}
		}
	}
}

func TestPageNumbers(t *testing.T) {
	tests := []struct {
		page, pages int
		want        []int
	}{
		{1, 0, nil},
		{1, 1, []int{1}},
		{4, 7, []int{1, 2, 3, 4, 5, 6, 7}},
		{1, 9, []int{1, 2, 3, 4, 5, 0, 9}},
		{5, 9, []int{1, 0, 4, 5, 6, 0, 9}},
		{9, 9, []int{1, 0, 5, 6, 7, 8, 9}},
	}
	for _, tt := range tests {
		if got := pageNumbers(tt.page, tt.pages, 1, 1); !slices.Equal(got, tt.want) {
			t.Errorf("page %d of %d: got %v, want %v", tt.page, tt.pages, got, tt.want)
		}
	}
	// No gap ever stands in for one number.
	for pages := 1; pages < 30; pages++ {
		for page := 1; page <= pages; page++ {
			got := pageNumbers(page, pages, 1, 1)
			for i := 1; i < len(got)-1; i++ {
				if got[i] == 0 && got[i+1]-got[i-1] < 3 {
					t.Errorf("page %d of %d: gap hides one number in %v", page, pages, got)
				}
			}
			if !slices.Contains(got, page) {
				t.Errorf("page %d of %d is missing from %v", page, pages, got)
			}
		}
	}
}

func TestSmallHelpers(t *testing.T) {
	for _, tt := range []struct{ got, want string }{
		{count(5, 0), "5"}, {count(120, 0), "99+"}, {count(10, 9), "9+"},
		{initials("Ada Lovelace"), "AL"}, {initials("ada"), "A"}, {initials("  "), "?"},
		{delta(4), "\u2191 +4"}, {delta(-2), "\u2193 -2"}, {delta(0), "= 0"},
	} {
		if tt.got != tt.want {
			t.Errorf("got %q, want %q", tt.got, tt.want)
		}
	}
	if got, want := trail(6, 3), []int{0, -1, 4, 5}; !slices.Equal(got, want) {
		t.Errorf("trail: got %v, want %v", got, want)
	}
	if got, want := unique([]string{"a", "b", "a"}), []string{"a", "b"}; !slices.Equal(got, want) {
		t.Errorf("unique: got %v, want %v", got, want)
	}
}

func TestTableView(t *testing.T) {
	columns := []Column[string]{{ID: "v", Value: func(s string) string { return s }}}
	rows := []string{"10", "9", "100", "Bore", "apex"}
	for _, tt := range []struct {
		query, sort string
		descending  bool
		want        []string
	}{
		{"", "", false, rows},
		{"", "v", false, []string{"9", "10", "100", "apex", "Bore"}},
		{"", "v", true, []string{"Bore", "apex", "100", "10", "9"}},
		{"  BOR ", "v", false, []string{"Bore"}},
		{"zzz", "", false, []string{}},
	} {
		if got := view(rows, columns, tt.query, tt.sort, tt.descending); !slices.Equal(got, tt.want) {
			t.Errorf("view(%q, %q, %v): got %v, want %v", tt.query, tt.sort, tt.descending, got, tt.want)
		}
	}
}

func TestFormChecks(t *testing.T) {
	values := func(string) string { return "" }
	low, high := kit.F(1), kit.F(10)
	for _, tt := range []struct {
		field Field
		value string
		wrong bool
	}{
		{Field{Required: true}, "  ", true},
		{Field{}, "", false},
		{Field{Kind: FieldEmail}, "ada", true},
		{Field{Kind: FieldEmail}, "ada@example.com", false},
		{Field{Kind: FieldURL}, "nope", true},
		{Field{MinLength: 3}, "ab", true},
		{Field{MaxLength: 3}, "abcd", true},
		{Field{Kind: FieldNumber, Min: low, Max: high}, "0", true},
		{Field{Kind: FieldNumber, Min: low, Max: high}, "11", true},
		{Field{Kind: FieldNumber, Min: low, Max: high}, "x", true},
		{Field{Kind: FieldNumber, Min: low, Max: high}, "5", false},
		{Field{Validate: func(string, func(string) string) kit.Text { return kit.Lit("no") }}, "x", true},
	} {
		if got := !check(tt.field, tt.value, values).Zero(); got != tt.wrong {
			t.Errorf("%+v with %q: got wrong=%v, want %v", tt.field, tt.value, got, tt.wrong)
		}
	}
}

func TestFormStateResets(t *testing.T) {
	s := &formState{}
	s.init()
	s.prepare(Field{Name: "name", Default: "a"})
	s.Set("name", "b")
	s.SetError("name", kit.Lit("taken"))
	s.Reset(t.Context())
	if got := s.Get("name"); got != "a" {
		t.Errorf("got %q, want the starting value", got)
	}
	if !s.Error(rx.Untracked(), "name").Zero() {
		t.Error("the error is still there")
	}
}

func TestProblems(t *testing.T) {
	ok := kit.Lit("x")
	for name, tt := range map[string]struct {
		got  []string
		want string
	}{
		"surface without title":         {SurfaceOpts{TriggerLabel: ok}.problems(), "Title is empty"},
		"surface never opens":           {SurfaceOpts{Title: ok}.problems(), "nothing can open it"},
		"menu without commands":         {entryProblems([]MenuEntry{{Separator: true}}), "no commands"},
		"tabs with repeated IDs":        {TabsOpts{Tabs: []Tab{{ID: "a", Label: ok}, {ID: "a", Label: ok}}}.problems(), "its own ID"},
		"pagination unconnected":        {PaginationOpts{Pages: 3}.problems(), "Page is nil"},
		"table without key":             {TableOpts[string]{Columns: []Column[string]{{ID: "a", Title: ok}}}.problems(), "Key is nil"},
		"calendar bad date":             {CalendarOpts{Label: ok, Min: "19-12-2026"}.problems(), "not a date"},
		"navbar label without brand":    {NavBarOpts{Brand: ok, BrandLabel: kit.Lit("Home")}.problems(), "does not contain the visible Brand"},
		"navbar brand from common":      {NavBarOpts{Common: kit.Common{AriaLabel: ok}}.problems(), "has no Brand"},
		"navbar link show value":        {NavBarOpts{Brand: ok, Links: []NavLink{{ID: "a", Label: ok, Href: "/", Show: "both"}}}.problems(), "Show \"both\""},
		"navbar current mark":           {NavBarOpts{Brand: ok, CurrentMark: "dots"}.problems(), "CurrentMark \"dots\""},
		"navbar scroll spy no fragment": {NavBarOpts{Brand: ok, ScrollSpy: true, Links: []NavLink{{Label: ok, Href: "/"}}}.problems(), "ScrollSpy has no link"},
		"navbar repeated link ID":       {NavBarOpts{Brand: ok, Links: []NavLink{{ID: "a", Label: ok, Href: "/"}, {ID: "a", Label: ok, Href: "/"}}}.problems(), "its own ID"},
	} {
		if !strings.Contains(strings.Join(tt.got, "; "), tt.want) {
			t.Errorf("%s: got %q, want it to mention %q", name, tt.got, tt.want)
		}
	}
}
