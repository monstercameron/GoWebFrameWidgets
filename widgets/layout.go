package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// belowSplit is the width under which the site's two-column layouts become one
// column. It is read from a token, when a sheet is built, because a media query
// cannot use var() and the token follows ds.Config.Breakpoints.
func belowSplit() string { return below("--fw-bp-split") }

// below is a media query for the widths under a breakpoint token.
func below(token string) string { return "(width < " + ds.Value(token) + ")" }

// atLeast is a media query for the widths from a breakpoint token up.
func atLeast(token string) string { return "(min-width: " + ds.Value(token) + ")" }

// children runs builders into nodes.
func children(ctx context.Context, list []func(context.Context) h.Node) []h.Item {
	items := make([]h.Item, 0, len(list))
	for _, b := range list {
		if b != nil {
			items = append(items, b(ctx))
		}
	}
	return items
}

// ---- Container -----------------------------------------------------------------

// Fit is how wide a Container lets its content grow.
type Fit string

// The widths of a Container.
const (
	FitSite    Fit = ""        // the site's page column
	FitReading Fit = "reading" // a comfortable line of text
	FitWide    Fit = "wide"    // the wide page column of large screens
	FitFull    Fit = "full"    // the whole width, with only the gutter
)

// ContainerOpts parameterises Container.
type ContainerOpts struct {
	kit.Common
	Fit          Fit
	Tag          string // div, main, section, header, footer or nav; div when unset
	Body         func(context.Context) h.Node
	Gutter       Gutter
	NarrowGutter *Gutter
	ColumnAlign  *Align
}

// Gutter is the inline inset used by a Container.
type Gutter string

// The Container gutter presets.
const (
	GutterSite    Gutter = ""
	GutterNone    Gutter = "none"
	GutterCompact Gutter = "compact"
	GutterRoomy   Gutter = "roomy"
)

var (
	// The outer element carries the gutter and centres the column, so no margin is needed.
	containerStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: flex; justify-content: var(--w-column-align, center); width: 100%; min-width: 0; padding-inline: var(--w-gutter, var(--fw-gutter-site)); box-sizing: border-box; color: var(--fw-fg)"),
			css.AttrSel(`[data-gutter="none"]`, css.Decls("--w-gutter: 0")), css.AttrSel(`[data-gutter="compact"]`, css.Decls("--w-gutter: var(--fw-space-sm)")), css.AttrSel(`[data-gutter="roomy"]`, css.Decls("--w-gutter: var(--fw-space-lg)")),
			css.AttrSel(`[data-column-align="start"]`, css.Decls("--w-column-align: flex-start")), css.AttrSel(`[data-column-align="end"]`, css.Decls("--w-column-align: flex-end")),
			css.Media(ds.BelowMD, css.AttrSel(`[data-gutter-narrow="none"]`, css.Decls("--w-gutter: 0")), css.AttrSel(`[data-gutter-narrow="compact"]`, css.Decls("--w-gutter: var(--fw-space-sm)")), css.AttrSel(`[data-gutter-narrow="roomy"]`, css.Decls("--w-gutter: var(--fw-space-lg)"))),
			css.Media(ds.BelowMD, css.AttrSel(`[data-gutter-narrow=""]`, css.Decls("--w-gutter: var(--fw-gutter-site)"))))
	}}
	containerInner = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("width: 100%; min-width: 0"),
			css.AttrSel(`[data-fit=""]`, css.Decls("max-width: calc(var(--fw-size-page-site) - 2 * var(--w-gutter, var(--fw-gutter-site)))")),
			css.AttrSel(`[data-fit="reading"]`, css.Decls("max-width: var(--fw-size-measure)")),
			css.AttrSel(`[data-fit="wide"]`, css.Decls("max-width: var(--fw-page-wide)")),
			css.AttrSel(`[data-fit="full"]`, css.Decls("max-width: none")))
	}}
)

// Container centres its content in a column with the site's fluid gutter. It
// sets no vertical space: whatever lays out the page spaces it.
func Container(ctx context.Context, o ContainerOpts) h.Node {
	if ds.Dev {
		warn("Container", o.Common, append(unknownValue("Fit", o.Fit, FitSite, FitReading, FitWide, FitFull), unknownValue("Tag", o.Tag, "", "div", "main", "section", "header", "footer", "nav")...))
	}
	id := o.ElementID(ctx, "container")
	tag := o.Tag
	if tag == "" {
		tag = "div"
	}
	items := append(box(ctx, o.Common, id, containerStyle.Sheet()), h.Attr("data-gutter", string(o.Gutter)), h.Attr("data-fit", string(o.Fit)))
	if o.NarrowGutter != nil {
		items = append(items, h.Attr("data-gutter-narrow", string(*o.NarrowGutter)))
	}
	if o.ColumnAlign != nil {
		align := string(*o.ColumnAlign)
		if *o.ColumnAlign == AlignStart {
			align = "start"
		}
		items = append(items, h.Data("column-align", align))
	}
	items = append(items, h.Div(containerInner.Sheet(), h.Attr("data-motion-items", ""), h.Attr("data-fit", string(o.Fit)), content(ctx, o.Body)))
	return o.Themed(h.Elem(tag, items...), true)
}

// ---- Stack ---------------------------------------------------------------------

// Gap is the space between the things in a Stack, from the spacing scale.
type Gap string

// The gaps.
const (
	GapMD    Gap = ""
	GapNone  Gap = "none"
	GapXS    Gap = "xs"
	GapSM    Gap = "sm"
	GapLG    Gap = "lg"
	GapXL    Gap = "xl"
	GapLinks Gap = "links" // the space between links in a row
)

// StackOpts parameterises Stack.
type StackOpts struct {
	kit.Common
	Items          []func(context.Context) h.Node
	Row            bool // side by side instead of one under another
	Wrap           bool // a row flows onto more lines
	Gap            Gap
	Between        bool // a row spreads its items to both ends
	FillNarrow     bool // below BelowMD a row becomes a column of full-width children; needs Row
	Grid           bool // equal columns that fit the width instead of a flow
	Columns        int  // a grid has this many columns, up to 4; it fits the width when 0
	Direction      Direction
	AlignItems     AlignItems
	JustifyContent JustifyContent
	RowGap         *Gap
	ColumnGap      *Gap
	Responsive     ResponsiveColumns
}

// FlowDirection is one responsive Stack direction.
type FlowDirection string

// The Stack directions.
const (
	DirectionAuto   FlowDirection = ""
	DirectionRow    FlowDirection = "row"
	DirectionColumn FlowDirection = "column"
)

// Direction sets Stack flow at the base, medium and large breakpoints.
type Direction struct {
	Base FlowDirection
	MD   FlowDirection
	LG   FlowDirection
}

// AlignItems positions Stack children across the cross axis.
type AlignItems string

const (
	AlignItemsDefault AlignItems = ""
	AlignItemsStart   AlignItems = "start"
	AlignItemsCenter  AlignItems = "center"
	AlignItemsEnd     AlignItems = "end"
	AlignItemsStretch AlignItems = "stretch"
)

// JustifyContent positions Stack children along the main axis.
type JustifyContent string

const (
	JustifyDefault JustifyContent = ""
	JustifyStart   JustifyContent = "start"
	JustifyCenter  JustifyContent = "center"
	JustifyEnd     JustifyContent = "end"
	JustifyBetween JustifyContent = "between"
	JustifyAround  JustifyContent = "around"
)

var stackStyle = ds.Lazy{Build: func() css.Sheet {
	return kit.SizedSheet(css.Decls("display: flex; flex-direction: column; --w-gap: var(--fw-space-md); --w-row-gap: var(--w-gap); --w-column-gap: var(--w-gap); row-gap: var(--w-row-gap); column-gap: var(--w-column-gap); min-width: 0; max-width: 100%; font-size: var(--fw-text-flow, var(--c-text)); color: var(--fw-fg)"),
		css.AttrSel(`[data-gap="none"]`, css.Decls("--w-gap: 0")), css.AttrSel(`[data-gap="xs"]`, css.Decls("--w-gap: var(--fw-space-xs)")), css.AttrSel(`[data-gap="sm"]`, css.Decls("--w-gap: var(--fw-space-sm)")),
		css.AttrSel(`[data-gap="lg"]`, css.Decls("--w-gap: var(--fw-space-lg)")), css.AttrSel(`[data-gap="xl"]`, css.Decls("--w-gap: var(--fw-space-xl)")), css.AttrSel(`[data-gap="links"]`, css.Decls("--w-gap: var(--fw-space-links)")),
		css.AttrSel(`[data-row="true"]`, css.Decls("flex-direction: row; align-items: center")),
		// The children's full width is a global rule (ds.Globals), see stackRules.
		css.Media(ds.BelowMD, css.AttrSel(`[data-row="true"]`, css.AttrSel(`[data-fill-narrow="true"]`, css.Decls("flex-direction: column; align-items: stretch")))),
		css.AttrSel(`[data-direction="row"]`, css.Decls("flex-direction: row")), css.AttrSel(`[data-direction="column"]`, css.Decls("flex-direction: column")),
		css.AttrSel(`[data-row-gap="none"]`, css.Decls("--w-row-gap: 0")), css.AttrSel(`[data-row-gap="xs"]`, css.Decls("--w-row-gap: var(--fw-space-xs)")), css.AttrSel(`[data-row-gap="sm"]`, css.Decls("--w-row-gap: var(--fw-space-sm)")), css.AttrSel(`[data-row-gap="md"]`, css.Decls("--w-row-gap: var(--fw-space-md)")), css.AttrSel(`[data-row-gap="lg"]`, css.Decls("--w-row-gap: var(--fw-space-lg)")), css.AttrSel(`[data-row-gap="xl"]`, css.Decls("--w-row-gap: var(--fw-space-xl)")), css.AttrSel(`[data-row-gap="links"]`, css.Decls("--w-row-gap: var(--fw-space-links)")),
		css.AttrSel(`[data-column-gap="none"]`, css.Decls("--w-column-gap: 0")), css.AttrSel(`[data-column-gap="xs"]`, css.Decls("--w-column-gap: var(--fw-space-xs)")), css.AttrSel(`[data-column-gap="sm"]`, css.Decls("--w-column-gap: var(--fw-space-sm)")), css.AttrSel(`[data-column-gap="md"]`, css.Decls("--w-column-gap: var(--fw-space-md)")), css.AttrSel(`[data-column-gap="lg"]`, css.Decls("--w-column-gap: var(--fw-space-lg)")), css.AttrSel(`[data-column-gap="xl"]`, css.Decls("--w-column-gap: var(--fw-space-xl)")), css.AttrSel(`[data-column-gap="links"]`, css.Decls("--w-column-gap: var(--fw-space-links)")),
		css.AttrSel(`[data-wrap="true"]`, css.Decls("flex-wrap: wrap")),
		css.AttrSel(`[data-between="true"]`, css.Decls("justify-content: space-between")),
		css.AttrSel(`[data-grid="true"]`, css.Decls("display: grid; align-items: start; grid-template-columns: var(--fw-cols-cards)")),
		css.AttrSel(`[data-columns="2"]`, css.Decls("grid-template-columns: var(--fw-cols-two)")),
		css.AttrSel(`[data-columns="1"]`, css.Decls("grid-template-columns: var(--fw-cols-one)")),
		css.AttrSel(`[data-columns="3"]`, css.Decls("grid-template-columns: var(--fw-cols-three)")),
		css.AttrSel(`[data-columns="4"]`, css.Decls("grid-template-columns: var(--fw-cols-stats)")),
		css.Media(ds.BelowMD, css.AttrSel(`[data-columns]`, css.Decls("grid-template-columns: var(--fw-cols-one)"))),
		css.Media(ds.BelowMD, css.AttrSel(`[data-responsive-cols-base="1"]`, css.Decls("grid-template-columns: var(--fw-cols-one)")), css.AttrSel(`[data-responsive-cols-base="2"]`, css.Decls("grid-template-columns: var(--fw-cols-two)")), css.AttrSel(`[data-responsive-cols-base="3"]`, css.Decls("grid-template-columns: var(--fw-cols-three)")), css.AttrSel(`[data-responsive-cols-base="4"]`, css.Decls("grid-template-columns: var(--fw-cols-stats)"))),
		css.Media(ds.AtMD, css.AttrSel(`[data-direction-md="row"]`, css.Decls("flex-direction: row")), css.AttrSel(`[data-direction-md="column"]`, css.Decls("flex-direction: column")), css.AttrSel(`[data-responsive-cols-md="1"]`, css.Decls("grid-template-columns: var(--fw-cols-one)")), css.AttrSel(`[data-responsive-cols-md="2"]`, css.Decls("grid-template-columns: var(--fw-cols-two)")), css.AttrSel(`[data-responsive-cols-md="3"]`, css.Decls("grid-template-columns: var(--fw-cols-three)")), css.AttrSel(`[data-responsive-cols-md="4"]`, css.Decls("grid-template-columns: var(--fw-cols-stats)"))),
		css.Media(ds.AtLG, css.AttrSel(`[data-direction-lg="row"]`, css.Decls("flex-direction: row")), css.AttrSel(`[data-direction-lg="column"]`, css.Decls("flex-direction: column")), css.AttrSel(`[data-responsive-cols-lg="1"]`, css.Decls("grid-template-columns: var(--fw-cols-one)")), css.AttrSel(`[data-responsive-cols-lg="2"]`, css.Decls("grid-template-columns: var(--fw-cols-two)")), css.AttrSel(`[data-responsive-cols-lg="3"]`, css.Decls("grid-template-columns: var(--fw-cols-three)")), css.AttrSel(`[data-responsive-cols-lg="4"]`, css.Decls("grid-template-columns: var(--fw-cols-stats)"))),
		css.AttrSel(`[data-align-items="start"]`, css.Decls("align-items: flex-start")), css.AttrSel(`[data-align-items="center"]`, css.Decls("align-items: center")), css.AttrSel(`[data-align-items="end"]`, css.Decls("align-items: flex-end")), css.AttrSel(`[data-align-items="stretch"]`, css.Decls("align-items: stretch")),
		css.AttrSel(`[data-justify="start"]`, css.Decls("justify-content: flex-start")), css.AttrSel(`[data-justify="center"]`, css.Decls("justify-content: center")), css.AttrSel(`[data-justify="end"]`, css.Decls("justify-content: flex-end")), css.AttrSel(`[data-justify="between"]`, css.Decls("justify-content: space-between")), css.AttrSel(`[data-justify="around"]`, css.Decls("justify-content: space-around")))
}}

// Stack lays things out in a column or a row with a gap from the spacing scale,
// or in a grid of equal columns that become one column on phones.
func Stack(ctx context.Context, o StackOpts) h.Node {
	if ds.Dev {
		var p []string
		if o.Columns != 0 && !o.Grid {
			p = append(p, "Columns needs Grid")
		}
		if o.FillNarrow && !o.Row {
			p = append(p, "FillNarrow needs Row")
		}
		if o.Columns < 0 || o.Columns > 4 {
			p = append(p, "Columns is 1 to 4")
		}
		if o.Responsive.Base < 0 || o.Responsive.Base > 4 || o.Responsive.MD < 0 || o.Responsive.MD > 4 || o.Responsive.LG < 0 || o.Responsive.LG > 4 {
			p = append(p, "Responsive column counts are 0 to 4")
		}
		warn("Stack", o.Common, append(p, unknownValue("Gap", o.Gap, GapMD, GapNone, GapXS, GapSM, GapLG, GapXL, GapLinks)...))
	}
	id := o.ElementID(ctx, "stack")
	items := append(box(ctx, o.Common, id, stackStyle.Sheet()), h.Attr("data-gap", string(o.Gap)),
		h.Attr("data-row", strconv.FormatBool(o.Row)), h.Attr("data-wrap", strconv.FormatBool(o.Wrap)),
		h.Attr("data-between", strconv.FormatBool(o.Between)), h.Attr("data-grid", strconv.FormatBool(o.Grid)))
	if o.FillNarrow {
		items = append(items, h.Attr("data-fill-narrow", "true"))
	}
	if o.Grid && o.Columns > 0 {
		items = append(items, h.Attr("data-columns", strconv.Itoa(min(o.Columns, 4))))
	}
	if o.Direction.Base != "" {
		items = append(items, h.Attr("data-direction", string(o.Direction.Base)))
	}
	if o.Direction.MD != "" {
		items = append(items, h.Attr("data-direction-md", string(o.Direction.MD)))
	}
	if o.Direction.LG != "" {
		items = append(items, h.Attr("data-direction-lg", string(o.Direction.LG)))
	}
	if o.AlignItems != "" {
		items = append(items, h.Attr("data-align-items", string(o.AlignItems)))
	}
	if o.JustifyContent != "" {
		items = append(items, h.Attr("data-justify", string(o.JustifyContent)))
	}
	if o.RowGap != nil {
		items = append(items, h.Attr("data-row-gap", string(*o.RowGap)))
	}
	if o.ColumnGap != nil {
		items = append(items, h.Attr("data-column-gap", string(*o.ColumnGap)))
	}
	for _, column := range []struct {
		key   string
		count int
	}{{"base", o.Responsive.Base}, {"md", o.Responsive.MD}, {"lg", o.Responsive.LG}} {
		key, count := column.key, column.count
		if count >= 1 && count <= 4 {
			items = append(items, h.Attr("data-responsive-cols-"+key, strconv.Itoa(count)))
		}
	}
	return o.Themed(h.Div(append(items, children(ctx, o.Items)...)...), true)
}

// ---- Divider -------------------------------------------------------------------

// DividerOpts parameterises Divider.
type DividerOpts struct {
	kit.Common
	Label      kit.Text // words in the middle of the rule
	Vertical   bool
	Strong     bool // the dark rule the site draws above its sections
	Decorative bool
	RuleStyle  RuleStyle
	LabelAlign *Align
	LabelGap   *Gap
}

// RuleStyle selects the Divider line token.
type RuleStyle string

// The Divider rule presets.
const (
	RuleSubtle  RuleStyle = "subtle"
	RuleDefault RuleStyle = "rule"
	RuleStrong  RuleStyle = "strong"
	RuleHeavy   RuleStyle = "heavy"
	RuleDashed  RuleStyle = "dashed"
)

var (
	dividerStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: flex; align-items: center; gap: var(--fw-space-sm); min-width: 0; color: var(--fw-muted); font-size: var(--fw-text-sm)"),
			css.AttrSel(`[data-label-align="start"]`, css.Decls("justify-content: flex-start")), css.AttrSel(`[data-label-align="center"]`, css.Decls("justify-content: center")), css.AttrSel(`[data-label-align="end"]`, css.Decls("justify-content: flex-end")),
			css.AttrSel(`[data-label-gap="none"]`, css.Decls("gap: 0")), css.AttrSel(`[data-label-gap="xs"]`, css.Decls("gap: var(--fw-space-xs)")), css.AttrSel(`[data-label-gap="md"]`, css.Decls("gap: var(--fw-space-md)")), css.AttrSel(`[data-label-gap="lg"]`, css.Decls("gap: var(--fw-space-lg)")), css.AttrSel(`[data-label-gap="xl"]`, css.Decls("gap: var(--fw-space-xl)")),
			css.AttrSel(`[data-vertical="true"]`, css.Decls("flex-direction: column; align-self: stretch; min-height: var(--fw-control-icon)")))
	}}
	dividerRule = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: 1; min-width: 0; border: none; border-top: var(--fw-line-subtle); margin: 0"),
			css.AttrSel(`[data-rule="rule"]`, css.Decls("border-top: var(--fw-line-rule)")), css.AttrSel(`[data-rule="strong"]`, css.Decls("border-top: var(--fw-line-rule)")), css.AttrSel(`[data-rule="heavy"]`, css.Decls("border-top: var(--fw-line-heavy)")), css.AttrSel(`[data-rule="dashed"]`, css.Decls("border-top: var(--fw-line-dashed)")),
			css.AttrSel(`[data-vertical-rule="subtle"]`, css.Decls("border-top: none; border-inline-start: var(--fw-line-subtle)")),
			css.AttrSel(`[data-vertical-rule="rule"]`, css.Decls("border-top: none; border-inline-start: var(--fw-line-rule)")), css.AttrSel(`[data-vertical-rule="strong"]`, css.Decls("border-top: none; border-inline-start: var(--fw-line-rule)")),
			css.AttrSel(`[data-vertical-rule="heavy"]`, css.Decls("border-top: none; border-inline-start: var(--fw-line-heavy)")),
			css.AttrSel(`[data-vertical-rule="dashed"]`, css.Decls("border-top: none; border-inline-start: var(--fw-line-dashed)")))
	}}
)

// Divider is a rule between things, with words in the middle if you like.
func Divider(ctx context.Context, o DividerOpts) h.Node {
	if ds.Dev {
		warn("Divider", o.Common, nil)
	}
	id := o.ElementID(ctx, "divider")
	rule := func() h.Node {
		kind := string(o.RuleStyle)
		if kind == "" {
			kind = string(RuleSubtle)
			if o.Strong {
				kind = string(RuleDefault)
			}
		}
		if o.Vertical {
			return h.Hr(dividerRule.Sheet(), h.Aria("hidden", "true"), h.Data("vertical-rule", kind))
		}
		return h.Hr(dividerRule.Sheet(), h.Aria("hidden", "true"), h.Attr("data-rule", kind))
	}
	items := append(box(ctx, o.Common, id, dividerStyle.Sheet()), h.Attr("data-vertical", strconv.FormatBool(o.Vertical)))
	if o.LabelAlign != nil {
		items = append(items, h.Attr("data-label-align", string(*o.LabelAlign)))
	}
	if o.LabelGap != nil {
		items = append(items, h.Attr("data-label-gap", string(*o.LabelGap)))
	}
	if o.Label.Zero() || o.Decorative {
		if !o.Decorative {
			orientation := "horizontal"
			if o.Vertical {
				orientation = "vertical"
			}
			items = append(items, h.Role("separator"), h.Aria("orientation", orientation))
		}
		items = append(items, rule())
	} else {
		orientation := "horizontal"
		if o.Vertical {
			orientation = "vertical"
		}
		items = append(items, h.Role("separator"), h.Aria("orientation", orientation))
		label := h.Span(o.Label.Node(ctx))
		switch {
		case o.LabelAlign != nil && *o.LabelAlign == AlignStart:
			items = append(items, label, rule(), rule())
		case o.LabelAlign != nil && *o.LabelAlign == AlignEnd:
			items = append(items, rule(), rule(), label)
		default:
			items = append(items, rule(), label, rule())
		}
	}
	return o.Themed(h.Div(items...), true)
}

// ---- Section -------------------------------------------------------------------

// SpecSectionOpts parameterises SpecSection.
type SpecSectionOpts struct {
	kit.Common
	Title         kit.Text
	Note          kit.Text // a short line under the title
	HeadingLevel  int      // heading level, 2 when unset
	Full          bool     // the content runs the full width under the title
	Plain         bool     // no rule above
	Body          func(context.Context) h.Node
	HeadingWidth  HeadingWidth
	RuleStyle     RuleStyle
	TopPadding    *Padding
	HeaderActions []Action
	OnAction      func(string)
}

// HeadingWidth is the relative width of a SpecSection heading track.
type HeadingWidth string

// The SpecSection heading track presets.
const (
	HeadingWidthSpec    HeadingWidth = ""
	HeadingWidthEqual   HeadingWidth = "equal"
	HeadingWidthCompact HeadingWidth = "compact"
)

var (
	specStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: grid; grid-template-columns: var(--fw-cols-spec); gap: var(--fw-space-md) var(--fw-space-column); min-width: 0; padding-top: var(--fw-space-rule); border-top: var(--fw-line-rule); color: var(--fw-fg); font-size: var(--fw-text-flow, var(--c-text))"),
			css.AttrSel(`[data-heading-width="equal"]`, css.Decls("grid-template-columns: var(--fw-cols-two)")), css.AttrSel(`[data-heading-width="compact"]`, css.Decls("grid-template-columns: var(--fw-cols-bench)")),
			css.AttrSel(`[data-full="true"]`, css.Decls("grid-template-columns: var(--fw-cols-one)")),
			css.AttrSel(`[data-rule-style="none"]`, css.Decls("border-top: none")), css.AttrSel(`[data-rule-style="subtle"]`, css.Decls("border-top: var(--fw-line-subtle)")), css.AttrSel(`[data-rule-style="strong"]`, css.Decls("border-top: var(--fw-line-rule)")), css.AttrSel(`[data-rule-style="heavy"]`, css.Decls("border-top: var(--fw-line-heavy)")),
			css.AttrSel(`[data-top-padding=""]`, css.Decls("padding-top: var(--fw-space-rule)")), css.AttrSel(`[data-top-padding="md"]`, css.Decls("padding-top: var(--fw-space-rule)")), css.AttrSel(`[data-top-padding="none"]`, css.Decls("padding-top: 0")), css.AttrSel(`[data-top-padding="sm"]`, css.Decls("padding-top: var(--fw-space-sm)")), css.AttrSel(`[data-top-padding="lg"]`, css.Decls("padding-top: var(--fw-space-lg)")),
			css.AttrSel(`[data-plain="true"]`, css.Decls("border-top: none; padding-top: 0")),
			// The attribute is always set. A plain rule would lose to the widths above.
			css.Media(belowSplit(), css.AttrSel(`[data-heading-width]`, css.Decls("grid-template-columns: var(--fw-cols-one)"))))
	}}
	specTitle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); font-size: var(--fw-text-spec); line-height: var(--fw-leading-spec)"))
	}}
	specNote = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; padding-top: var(--fw-space-note); font-size: var(--fw-text-md); color: var(--fw-muted); max-width: var(--fw-size-note)"))
	}}
	specBody = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-md); min-width: 0"))
	}}
)

// SpecSection is the site's ruled spec section: a narrow column with the title and a
// note beside a wide column of content. Full puts the content under the title.
func SpecSection(ctx context.Context, o SpecSectionOpts) h.Node {
	if ds.Dev {
		var p []string
		if o.Title.Zero() && o.AriaLabel.Zero() {
			p = append(p, "has no Title, so the section has no name")
		}
		warn("SpecSection", o.Common, p)
	}
	id := o.ElementID(ctx, "section")
	items := append(box(ctx, o.Common, id, specStyle.Sheet()), h.Attr("data-full", strconv.FormatBool(o.Full)), h.Attr("data-plain", strconv.FormatBool(o.Plain)), h.Attr("data-heading-width", string(o.HeadingWidth)))
	if o.RuleStyle != "" {
		items = append(items, h.Attr("data-rule-style", string(o.RuleStyle)))
	}
	if o.TopPadding != nil {
		items = append(items, h.Attr("data-top-padding", string(*o.TopPadding)))
	}
	if !o.Title.Zero() && o.Common.AriaLabel.Zero() {
		items = append(items, h.Aria("labelledby", id+"-title"))
	}
	var headingItems []h.Item
	if !o.Title.Zero() {
		headingItems = append(headingItems, heading(headLevel(o.HeadingLevel, 2), specTitle.Sheet(), h.ID(id+"-title"), o.Title.Node(ctx)))
	}
	if !o.Note.Zero() {
		headingItems = append(headingItems, text(ctx, o.Note, "p", specNote.Sheet()))
	}
	if len(o.HeaderActions) > 0 {
		headingItems = append(headingItems, h.Div(append([]h.Item{rowWrap.Sheet()}, actions(ctx, o.HeaderActions, o.Common, nil, o.OnAction)...)...))
	}
	items = append(items, h.Div(
		headingItems...),
		h.Div(specBody.Sheet(), content(ctx, o.Body)))
	return o.Themed(h.Section(items...), true)
}

// headLevel is level, or def when it is not a heading level.
func headLevel(level, def int) int {
	if level < 1 || level > 6 {
		return def
	}
	return level
}

// ---- PageHeader ----------------------------------------------------------------

// PageHeaderOpts parameterises PageHeader.
type PageHeaderOpts struct {
	kit.Common
	Title           kit.Text
	Lead            kit.Text
	Eyebrow         kit.Text
	HeadingLevel    int // heading level, 1 when unset
	Trailing        func(context.Context) h.Node
	Actions         []Action
	OnAction        func(string)
	ActionPlacement ActionPlacement
	Density         HeaderDensity
}

// ActionPlacement selects where PageHeader actions sit relative to the title.
type ActionPlacement string

const (
	ActionsBelowLead   ActionPlacement = ""
	ActionsBesideTitle ActionPlacement = "beside-title"
)

// HeaderDensity selects the PageHeader title and vertical spacing preset.
type HeaderDensity string

const (
	HeaderRegular HeaderDensity = ""
	HeaderCompact HeaderDensity = "compact"
)

var (
	pageHead = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-md); min-width: 0; padding-bottom: var(--fw-pad-page-head)"), css.AttrSel(`[data-density="compact"]`, css.Decls("gap: var(--fw-space-sm); padding-bottom: var(--fw-space-md)")))
	}}
	pageTitle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); font-size: var(--fw-text-display); line-height: var(--fw-leading-page); letter-spacing: var(--fw-tracking-page); max-width: var(--fw-size-title); text-wrap: balance; overflow-wrap: break-word"), css.AttrSel(`[data-density="compact"]`, css.Decls("font-size: var(--fw-text-xl); line-height: var(--fw-leading-tight)")))
	}}
	pageLead = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-size: var(--fw-text-lead); line-height: var(--fw-leading-body); color: var(--fw-fg-soft); max-width: var(--fw-size-lead); text-wrap: pretty"))
	}}
	pageKick = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-family: var(--fw-font-display); font-size: var(--fw-text-base); font-weight: var(--fw-weight-medium); color: var(--fw-muted)"))
	}}
)

// PageHeader is the title block at the top of a page: an eyebrow, the title,
// a lead paragraph and a row of actions.
func PageHeader(ctx context.Context, o PageHeaderOpts) h.Node {
	if ds.Dev {
		var p []string
		if o.Title.Zero() {
			p = append(p, "Title is empty, so the page has no heading")
		}
		warn("PageHeader", o.Common, p)
	}
	id := o.ElementID(ctx, "pagehead")
	items := append(box(ctx, o.Common, id, pageHead.Sheet()), h.Attr("data-density", string(o.Density)), text(ctx, o.Eyebrow, "p", pageKick.Sheet()))
	title := heading(headLevel(o.HeadingLevel, 1), pageTitle.Sheet(), h.Attr("data-density", string(o.Density)), o.Title.Node(ctx))
	if o.ActionPlacement == ActionsBesideTitle && (len(o.Actions) > 0 || o.Trailing != nil) {
		titleRow := []h.Item{pageTitleRow.Sheet(), title}
		if len(o.Actions) > 0 {
			titleRow = append(titleRow, h.Div(append([]h.Item{rowWrap.Sheet()}, actions(ctx, o.Actions, o.Common, nil, o.OnAction)...)...))
		}
		if o.Trailing != nil {
			titleRow = append(titleRow, o.Trailing(ctx))
		}
		items = append(items, h.Div(titleRow...))
	} else {
		items = append(items, title)
	}
	items = append(items, text(ctx, o.Lead, "p", pageLead.Sheet()))
	if o.ActionPlacement != ActionsBesideTitle && len(o.Actions) > 0 {
		items = append(items, h.Div(append([]h.Item{rowWrap.Sheet()}, actions(ctx, o.Actions, o.Common, nil, o.OnAction)...)...))
	}
	if o.Trailing != nil {
		if o.ActionPlacement != ActionsBesideTitle || len(o.Actions) == 0 {
			items = append(items, h.Div(rowWrap.Sheet(), o.Trailing(ctx)))
		}
	}
	return o.Themed(h.Header(items...), true)
}

var pageTitleRow = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; align-items: start; justify-content: space-between; gap: var(--fw-space-md); flex-wrap: wrap; min-width: 0"))
}}

// ---- Hero ----------------------------------------------------------------------

// HeroOpts parameterises Hero.
type HeroOpts struct {
	kit.Common
	Title        kit.Text
	Lead         kit.Text
	HeadingLevel int                          // heading level, 1 when unset
	Copy         func(context.Context) h.Node // more words under the lead
	Controls     func(context.Context) h.Node // the controls and links under the copy
	Visual       func(context.Context) h.Node // the picture or instrument beside the copy
	Layout       HeroLayout
	NarrowOrder  NarrowOrder
	CopyGap      *Gap
	TitleMeasure TitleMeasure
}

// HeroLayout controls how Hero copy and visual tracks are placed.
type HeroLayout string

const (
	HeroAutomatic   HeroLayout = ""
	HeroVisualStart HeroLayout = "visual-start"
	HeroVisualEnd   HeroLayout = "visual-end"
	HeroStacked     HeroLayout = "stacked"
)

// NarrowOrder selects which Hero region follows the copy on narrow screens.
type NarrowOrder string

const (
	ControlsAfterVisual  NarrowOrder = ""
	ControlsBeforeVisual NarrowOrder = "controls-first"
)

// TitleMeasure selects a token-based Hero title width.
type TitleMeasure string

const (
	TitleMeasureHero  TitleMeasure = ""
	TitleMeasureTitle TitleMeasure = "title"
)

var (
	heroStyle = ds.Lazy{Build: func() css.Sheet {
		// Use a single selector per layout. A missing slot must not leave a
		// named grid area behind, since it would still contribute a row gap.
		return kit.SizedSheet(css.Decls("display: grid; grid-template-columns: var(--fw-cols-one); gap: var(--fw-space-lg) var(--fw-space-hero); min-width: 0; padding-bottom: var(--fw-space-md); font-size: var(--fw-text-flow, var(--c-text)); color: var(--fw-fg)"),
			css.GridTemplateAreas(`"copy"`),
			css.AttrSel(`[data-tracks="controls"]`, css.Decls("grid-template-areas: 'copy' 'controls'")),
			css.AttrSel(`[data-tracks="visual"]`, css.Decls("grid-template-columns: var(--fw-cols-hero); grid-template-areas: 'copy visual'")),
			css.AttrSel(`[data-tracks="start"]`, css.Decls("grid-template-columns: var(--fw-cols-hero); grid-template-areas: 'visual copy'")),
			css.AttrSel(`[data-tracks="both"]`, css.Decls("grid-template-columns: var(--fw-cols-hero); grid-template-rows: auto 1fr; grid-template-areas: 'copy visual' 'controls visual'")),
			css.AttrSel(`[data-tracks="both-start"]`, css.Decls("grid-template-columns: var(--fw-cols-hero); grid-template-rows: auto 1fr; grid-template-areas: 'visual copy' 'visual controls'")),
			css.AttrSel(`[data-tracks="stack"]`, css.Decls("grid-template-areas: 'copy' 'visual'")),
			css.AttrSel(`[data-tracks="stack-controls"]`, css.Decls("grid-template-areas: 'copy' 'controls' 'visual'")),
			css.Media(belowSplit(),
				css.AttrSel(`[data-narrow="visual"]`, css.Decls("grid-template-columns: var(--fw-cols-one); grid-template-areas: 'copy' 'visual'")),
				css.AttrSel(`[data-narrow="both"]`, css.Decls("grid-template-columns: var(--fw-cols-one); grid-template-rows: auto auto auto; grid-template-areas: 'copy' 'visual' 'controls'")),
				css.AttrSel(`[data-narrow="first"]`, css.Decls("grid-template-columns: var(--fw-cols-one); grid-template-rows: auto auto auto; grid-template-areas: 'copy' 'controls' 'visual'"))))
	}}
	heroCopy = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("grid-area: copy; display: flex; flex-direction: column; gap: var(--w-copy-gap, var(--fw-space-copy)); min-width: 0; padding-top: var(--fw-space-md)"), css.AttrSel(`[data-copy-gap="none"]`, css.Decls("--w-copy-gap: 0")), css.AttrSel(`[data-copy-gap="xs"]`, css.Decls("--w-copy-gap: var(--fw-space-xs)")), css.AttrSel(`[data-copy-gap="sm"]`, css.Decls("--w-copy-gap: var(--fw-space-sm)")), css.AttrSel(`[data-copy-gap="md"]`, css.Decls("--w-copy-gap: var(--fw-space-md)")), css.AttrSel(`[data-copy-gap="lg"]`, css.Decls("--w-copy-gap: var(--fw-space-lg)")), css.AttrSel(`[data-copy-gap="xl"]`, css.Decls("--w-copy-gap: var(--fw-space-xl)")))
	}}
	heroCtrl = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("grid-area: controls; display: flex; flex-direction: column; gap: var(--fw-space-lg); min-width: 0"))
	}}
	heroVisual = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("grid-area: visual; display: flex; flex-direction: column; gap: var(--fw-space-md); align-self: start; min-width: 0"))
	}}
	heroTitle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); font-size: var(--fw-text-hero); line-height: var(--fw-leading-hero); letter-spacing: var(--fw-tracking-display); max-width: var(--fw-size-hero-title); text-wrap: balance; overflow-wrap: break-word"), css.AttrSel(`[data-title-measure="title"]`, css.Decls("max-width: var(--fw-size-title)")))
	}}
)

func heroTracks(o HeroOpts) (string, string) {
	if o.Visual == nil {
		if o.Controls != nil {
			return "controls", "controls"
		}
		return "copy", "copy"
	}
	if o.Controls == nil {
		switch o.Layout {
		case HeroVisualStart:
			return "start", "visual"
		case HeroStacked:
			return "stack", "visual"
		}
		return "visual", "visual"
	}
	if o.Layout == HeroStacked {
		return "stack-controls", "first"
	}
	tracks, narrow := "both", "both"
	if o.Layout == HeroVisualStart {
		tracks = "both-start"
	}
	if o.NarrowOrder == ControlsBeforeVisual {
		narrow = "first"
	}
	return tracks, narrow
}

// Hero opens a page with copy, optional controls and a visual.
// Under the split width the visual comes between the copy and the controls.
func Hero(ctx context.Context, o HeroOpts) h.Node {
	if ds.Dev {
		var p []string
		if o.Title.Zero() {
			p = append(p, "Title is empty, so the page has no heading")
		}
		warn("Hero", o.Common, p)
	}
	id := o.ElementID(ctx, "hero")
	copyItems := []h.Item{heroCopy.Sheet()}
	if o.CopyGap != nil {
		copyItems = append(copyItems, h.Attr("data-copy-gap", string(*o.CopyGap)))
	}
	titleItems := []h.Item{heroTitle.Sheet()}
	if o.TitleMeasure != "" {
		titleItems = append(titleItems, h.Attr("data-title-measure", string(o.TitleMeasure)))
	}
	copyItems = append(copyItems, heading(headLevel(o.HeadingLevel, 1), append(titleItems, o.Title.Node(ctx))...), text(ctx, o.Lead, "p", pageLead.Sheet()), content(ctx, o.Copy))
	tracks, narrow := heroTracks(o)
	items := append(box(ctx, o.Common, id, heroStyle.Sheet()), h.Data("tracks", tracks), h.Data("narrow", narrow), h.Attr("data-layout", string(o.Layout)), h.Attr("data-narrow-order", string(o.NarrowOrder)), h.Attr("data-has-visual", strconv.FormatBool(o.Visual != nil)), h.Attr("data-has-controls", strconv.FormatBool(o.Controls != nil)),
		h.Div(copyItems...))
	controls := func() {
		if o.Controls != nil {
			items = append(items, h.Div(heroCtrl.Sheet(), o.Controls(ctx)))
		}
	}
	visual := func() {
		if o.Visual != nil {
			items = append(items, h.Div(heroVisual.Sheet(), o.Visual(ctx)))
		}
	}
	if o.Layout == HeroStacked || o.NarrowOrder == ControlsBeforeVisual {
		controls()
		visual()
	} else {
		visual()
		controls()
	}
	return o.Themed(h.Section(items...), true)
}
