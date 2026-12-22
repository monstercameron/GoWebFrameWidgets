//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestLayoutIssueContainerGutterAndAlignment(t *testing.T) {
	narrow := GutterCompact
	align := AlignStart
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Container(ctx, ContainerOpts{Common: kit.Common{AriaLabel: kit.Lit("Primary")}, Fit: FitFull, Gutter: GutterNone, NarrowGutter: &narrow, ColumnAlign: &align, Tag: "nav", Body: func(context.Context) h.Node { return h.T("Links") }})
	})
	html := dom.HTML()
	for _, want := range []string{`<nav`, `aria-label="Primary"`, `data-fit="full"`, `data-gutter="none"`, `data-gutter-narrow="compact"`, `data-column-align="start"`} {
		if !strings.Contains(html, want) {
			t.Errorf("got %q, want %q", html, want)
		}
	}
}

func TestLayoutIssueStackExplicitSingleColumn(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Stack(ctx, StackOpts{Grid: true, Columns: 1, Items: []func(context.Context) h.Node{func(context.Context) h.Node { return h.T("one") }}})
	})
	if html := dom.HTML(); !strings.Contains(html, `data-columns="1"`) {
		t.Errorf("got %q, want explicit single column", html)
	}
}

func TestLayoutIssueDividerSemanticsAndRuleOverride(t *testing.T) {
	vertical := testkit.Mount(t, func(ctx context.Context) h.Node { return Divider(ctx, DividerOpts{Vertical: true}) })
	if html := vertical.HTML(); !strings.Contains(html, `role="separator"`) || !strings.Contains(html, `aria-orientation="vertical"`) {
		t.Errorf("got %q, want vertical separator semantics", html)
	}
	decorative := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Divider(ctx, DividerOpts{Decorative: true, Strong: true, RuleStyle: RuleDashed})
	})
	if html := decorative.HTML(); strings.Contains(html, `role="separator"`) || !strings.Contains(html, `data-rule="dashed"`) {
		t.Errorf("got %q, want decorative dashed rule without separator role", html)
	}
	start := AlignStart
	labeled := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Divider(ctx, DividerOpts{Label: kit.Lit("Long guide label"), LabelAlign: &start})
	})
	if html := labeled.HTML(); !strings.Contains(html, `aria-orientation="horizontal"`) || strings.Count(html, "Long guide label") != 1 {
		t.Errorf("got %q, want one labelled semantic separator", html)
	}
}

func TestLayoutIssuePageHeaderCompactActionsKeepHeadingLevel(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return PageHeader(ctx, PageHeaderOpts{Title: kit.Lit("Quarterly report"), HeadingLevel: 4, Density: HeaderCompact, ActionPlacement: ActionsBesideTitle,
			Actions: []Action{{ID: "export", Label: kit.Lit("Export")}, {ID: "share", Label: kit.Lit("Share")}}})
	})
	html := dom.HTML()
	if !strings.Contains(html, `<h4`) || !strings.Contains(html, `data-density="compact"`) || !strings.Contains(html, "Export") || !strings.Contains(html, "Share") {
		t.Errorf("got %q, want compact h4 with both commands", html)
	}
}

func TestLayoutIssueSpecSectionNameWithoutEmptyHeading(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return SpecSection(ctx, SpecSectionOpts{Common: kit.Common{AriaLabel: kit.Lit("Build instructions")}, RuleStyle: RuleSubtle, TopPadding: ptrPadding(PaddingLg)})
	})
	html := dom.HTML()
	if !strings.Contains(html, `aria-label="Build instructions"`) || strings.Contains(html, `<h`) {
		t.Errorf("got %q, want named section without an empty heading", html)
	}
}

func TestLayoutIssueHeroOmitsAbsentTracks(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Hero(ctx, HeroOpts{Title: kit.Lit("Build"), Layout: HeroStacked, TitleMeasure: TitleMeasureTitle})
	})
	html := dom.HTML()
	for _, want := range []string{`data-has-controls="false"`, `data-has-visual="false"`, `data-layout="stacked"`, `data-title-measure="title"`} {
		if !strings.Contains(html, want) {
			t.Errorf("got %q, want %q", html, want)
		}
	}
}

func ptrPadding(p Padding) *Padding { return &p }

func TestLayoutIssueStackFillNarrowStretchesRowChildren(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Stack(ctx, StackOpts{Row: true, FillNarrow: true, Items: []func(context.Context) h.Node{func(context.Context) h.Node { return h.T("one") }}})
	})
	if html := dom.HTML(); !strings.Contains(html, `data-fill-narrow="true"`) {
		t.Errorf("got %q, want the fill-narrow marker", html)
	}
	var column bool
	for _, rule := range stackStyle.Sheet().StyleEntries() {
		column = column || strings.Contains(strings.ReplaceAll(rule.CSS, " ", ""), `[data-row="true"][data-fill-narrow="true"]{flex-direction:column`)
	}
	if !column {
		t.Error("got no narrow column for a fill-narrow row, want flex-direction column below BelowMD")
	}
	if globals := css.RenderGlobalCSS(ds.Globals()); !strings.Contains(globals, `[data-row="true"][data-fill-narrow="true"] > *`) {
		t.Error("got no global child rule, want the fill-narrow children to take the full width")
	}
}
