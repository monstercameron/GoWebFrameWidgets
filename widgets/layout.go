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
// column. It is read from a token because a media query cannot use var().
var belowSplit = below("--fw-bp-split")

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
	Fit  Fit
	Tag  string // div, main, section, header, footer or nav; div when unset
	Body func(context.Context) h.Node
}

var (
	// The outer element carries the gutter and centres the column, so no margin is needed.
	containerStyle = ds.Lazy{Build: func() css.Sheet {
		return sized("display: flex; justify-content: center; width: 100%; min-width: 0; padding-inline: var(--fw-gutter-site); box-sizing: border-box; color: var(--fw-fg)")
	}}
	containerInner = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("width: 100%; min-width: 0",
			ds.Attr(`[data-fit=""]`, "max-width: calc(var(--fw-size-page-site) - 2 * var(--fw-gutter-site))"),
			ds.Attr(`[data-fit="reading"]`, "max-width: var(--fw-size-measure)"),
			ds.Attr(`[data-fit="wide"]`, "max-width: var(--fw-page-wide)"),
			ds.Attr(`[data-fit="full"]`, "max-width: none"))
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
	items := append(box(ctx, o.Common, id, containerStyle.Sheet()), h.Div(containerInner.Sheet(), h.Attr("data-fit", string(o.Fit)), content(ctx, o.Body)))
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
	Items   []func(context.Context) h.Node
	Row     bool // side by side instead of one under another
	Wrap    bool // a row flows onto more lines
	Gap     Gap
	Between bool // a row spreads its items to both ends
	Grid    bool // equal columns that fit the width instead of a flow
	Columns int  // a grid has this many columns, up to 4; it fits the width when 0
}

var stackStyle = ds.Lazy{Build: func() css.Sheet {
	return sized("display: flex; flex-direction: column; --w-gap: var(--fw-space-md); gap: var(--w-gap); min-width: 0; max-width: 100%; font-size: var(--fw-text-flow, var(--c-text)); color: var(--fw-fg)",
		ds.Attr(`[data-gap="none"]`, "--w-gap: 0"), ds.Attr(`[data-gap="xs"]`, "--w-gap: var(--fw-space-xs)"), ds.Attr(`[data-gap="sm"]`, "--w-gap: var(--fw-space-sm)"),
		ds.Attr(`[data-gap="lg"]`, "--w-gap: var(--fw-space-lg)"), ds.Attr(`[data-gap="xl"]`, "--w-gap: var(--fw-space-xl)"), ds.Attr(`[data-gap="links"]`, "--w-gap: var(--fw-space-links)"),
		ds.Attr(`[data-row="true"]`, "flex-direction: row; align-items: center"),
		ds.Attr(`[data-wrap="true"]`, "flex-wrap: wrap"),
		ds.Attr(`[data-between="true"]`, "justify-content: space-between"),
		ds.Attr(`[data-grid="true"]`, "display: grid; align-items: start; grid-template-columns: var(--fw-cols-cards)"),
		ds.Attr(`[data-columns="2"]`, "grid-template-columns: var(--fw-cols-two)"),
		ds.Attr(`[data-columns="3"]`, "grid-template-columns: var(--fw-cols-three)"),
		ds.Attr(`[data-columns="4"]`, "grid-template-columns: var(--fw-cols-stats)"),
		css.Media(ds.BelowMD, css.AttrSel(`[data-columns]`, ds.Decl("grid-template-columns: var(--fw-cols-one)")...)))
}}

// Stack lays things out in a column or a row with a gap from the spacing scale,
// or in a grid of equal columns that become one column on phones.
func Stack(ctx context.Context, o StackOpts) h.Node {
	if ds.Dev {
		var p []string
		if o.Columns != 0 && !o.Grid {
			p = append(p, "Columns needs Grid")
		}
		if o.Columns < 0 || o.Columns > 4 {
			p = append(p, "Columns is 1 to 4")
		}
		warn("Stack", o.Common, append(p, unknownValue("Gap", o.Gap, GapMD, GapNone, GapXS, GapSM, GapLG, GapXL, GapLinks)...))
	}
	id := o.ElementID(ctx, "stack")
	items := append(box(ctx, o.Common, id, stackStyle.Sheet()), h.Attr("data-gap", string(o.Gap)),
		h.Attr("data-row", strconv.FormatBool(o.Row)), h.Attr("data-wrap", strconv.FormatBool(o.Wrap)),
		h.Attr("data-between", strconv.FormatBool(o.Between)), h.Attr("data-grid", strconv.FormatBool(o.Grid)))
	if o.Grid && o.Columns > 1 {
		items = append(items, h.Attr("data-columns", strconv.Itoa(min(o.Columns, 4))))
	}
	return o.Themed(h.Div(append(items, children(ctx, o.Items)...)...), true)
}

// ---- Divider -------------------------------------------------------------------

// DividerOpts parameterises Divider.
type DividerOpts struct {
	kit.Common
	Label    kit.Text // words in the middle of the rule
	Vertical bool
	Strong   bool // the dark rule the site draws above its sections
}

var (
	dividerStyle = ds.Lazy{Build: func() css.Sheet {
		return sized("display: flex; align-items: center; gap: var(--fw-space-sm); min-width: 0; color: var(--fw-muted); font-size: var(--fw-text-sm)",
			ds.Attr(`[data-vertical="true"]`, "flex-direction: column; align-self: stretch; min-height: var(--fw-control-icon)"))
	}}
	dividerRule = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("flex: 1; min-width: 0; border: none; border-top: var(--fw-line-subtle); margin: 0",
			ds.Attr(`[data-rule="strong"]`, "border-top: var(--fw-line-rule)"),
			ds.Attr(`[data-rule="vertical"]`, "border-top: none; border-inline-start: var(--fw-line-subtle)"),
			ds.Attr(`[data-rule="vertical-strong"]`, "border-top: none; border-inline-start: var(--fw-line-rule)"))
	}}
)

// Divider is a rule between things, with words in the middle if you like.
func Divider(ctx context.Context, o DividerOpts) h.Node {
	if ds.Dev {
		warn("Divider", o.Common, nil)
	}
	id := o.ElementID(ctx, "divider")
	rule := func() h.Node {
		kind := "line"
		switch {
		case o.Vertical && o.Strong:
			kind = "vertical-strong"
		case o.Vertical:
			kind = "vertical"
		case o.Strong:
			kind = "strong"
		}
		return h.Hr(dividerRule.Sheet(), h.Aria("hidden", "true"), h.Attr("data-rule", kind))
	}
	items := append(box(ctx, o.Common, id, dividerStyle.Sheet()), h.Attr("data-vertical", strconv.FormatBool(o.Vertical)))
	if o.Label.Zero() {
		items = append(items, h.Role("separator"), rule())
	} else {
		items = append(items, rule(), h.Span(o.Label.Node(ctx)), rule())
	}
	return o.Themed(h.Div(items...), true)
}

// ---- Section -------------------------------------------------------------------

// SpecSectionOpts parameterises SpecSection.
type SpecSectionOpts struct {
	kit.Common
	Title        kit.Text
	Note         kit.Text // a short line under the title
	HeadingLevel int      // heading level, 2 when unset
	Full         bool     // the content runs the full width under the title
	Plain        bool     // no rule above
	Body         func(context.Context) h.Node
}

var (
	specStyle = ds.Lazy{Build: func() css.Sheet {
		return sized("display: grid; grid-template-columns: var(--fw-cols-spec); gap: var(--fw-space-md) var(--fw-space-column); min-width: 0; padding-top: var(--fw-space-rule); border-top: var(--fw-line-rule); color: var(--fw-fg); font-size: var(--fw-text-flow, var(--c-text))",
			ds.Attr(`[data-full="true"]`, "grid-template-columns: var(--fw-cols-one)"),
			ds.Attr(`[data-plain="true"]`, "border-top: none; padding-top: 0"),
			css.Media(belowSplit, ds.Decl("grid-template-columns: var(--fw-cols-one)")...))
	}}
	specTitle = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("margin: 0; font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); font-size: var(--fw-text-spec); line-height: var(--fw-leading-spec)")
	}}
	specNote = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("margin: 0; padding-top: var(--fw-space-note); font-size: var(--fw-text-md); color: var(--fw-muted); max-width: var(--fw-size-note)")
	}}
	specBody = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex-direction: column; gap: var(--fw-space-md); min-width: 0")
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
	items := append(box(ctx, o.Common, id, specStyle.Sheet()), h.Attr("data-full", strconv.FormatBool(o.Full)), h.Attr("data-plain", strconv.FormatBool(o.Plain)))
	if !o.Title.Zero() && o.AriaLabel.Zero() {
		items = append(items, h.Aria("labelledby", id+"-title"))
	}
	items = append(items, h.Div(
		when(!o.Title.Zero(), func() h.Node {
			return heading(headLevel(o.HeadingLevel, 2), specTitle.Sheet(), h.ID(id+"-title"), o.Title.Node(ctx))
		}),
		text(ctx, o.Note, "p", specNote.Sheet())),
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
	Title        kit.Text
	Lead         kit.Text
	Eyebrow      kit.Text
	HeadingLevel int // heading level, 1 when unset
	Trailing     func(context.Context) h.Node
}

var (
	pageHead = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex-direction: column; gap: var(--fw-space-md); min-width: 0; padding-bottom: var(--fw-pad-page-head)")
	}}
	pageTitle = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("margin: 0; font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); font-size: var(--fw-text-display); line-height: var(--fw-leading-page); letter-spacing: var(--fw-tracking-page); max-width: var(--fw-size-title); text-wrap: balance; overflow-wrap: break-word")
	}}
	pageLead = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("margin: 0; font-size: var(--fw-text-lead); line-height: var(--fw-leading-body); color: var(--fw-fg-soft); max-width: var(--fw-size-lead); text-wrap: pretty")
	}}
	pageKick = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("margin: 0; font-family: var(--fw-font-display); font-size: var(--fw-text-base); font-weight: var(--fw-weight-medium); color: var(--fw-muted)")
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
	items := append(box(ctx, o.Common, id, pageHead.Sheet()), text(ctx, o.Eyebrow, "p", pageKick.Sheet()),
		heading(headLevel(o.HeadingLevel, 1), pageTitle.Sheet(), o.Title.Node(ctx)), text(ctx, o.Lead, "p", pageLead.Sheet()))
	if o.Trailing != nil {
		items = append(items, h.Div(rowWrap.Sheet(), o.Trailing(ctx)))
	}
	return o.Themed(h.Header(items...), true)
}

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
}

var (
	heroStyle = ds.Lazy{Build: func() css.Sheet {
		return sized("display: grid; grid-template-columns: var(--fw-cols-hero); grid-template-rows: auto 1fr; gap: var(--fw-space-lg) var(--fw-space-hero); min-width: 0; padding-bottom: var(--fw-space-md); font-size: var(--fw-text-flow, var(--c-text)); color: var(--fw-fg)",
			css.GridTemplateAreas(`"copy visual" "controls visual"`),
			css.Media(belowSplit, css.GridTemplateAreas(`"copy" "visual" "controls"`)),
			css.Media(belowSplit, ds.Decl("grid-template-columns: var(--fw-cols-one)")...))
	}}
	heroCopy = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("grid-area: copy; display: flex; flex-direction: column; gap: var(--fw-space-copy); min-width: 0; padding-top: var(--fw-space-md)")
	}}
	heroCtrl = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("grid-area: controls; display: flex; flex-direction: column; gap: var(--fw-space-lg); min-width: 0")
	}}
	heroVisual = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("grid-area: visual; display: flex; flex-direction: column; gap: var(--fw-space-md); align-self: start; min-width: 0")
	}}
	heroTitle = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("margin: 0; font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); font-size: var(--fw-text-hero); line-height: var(--fw-leading-hero); letter-spacing: var(--fw-tracking-display); max-width: var(--fw-size-hero-title); text-wrap: balance; overflow-wrap: break-word")
	}}
)

// Hero is the opening of a page: the copy, then the controls, beside a visual.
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
	items := append(box(ctx, o.Common, id, heroStyle.Sheet()),
		h.Div(heroCopy.Sheet(), heading(headLevel(o.HeadingLevel, 1), heroTitle.Sheet(), o.Title.Node(ctx)), text(ctx, o.Lead, "p", pageLead.Sheet()), content(ctx, o.Copy)))
	if o.Controls != nil {
		items = append(items, h.Div(heroCtrl.Sheet(), o.Controls(ctx)))
	}
	if o.Visual != nil {
		items = append(items, h.Div(heroVisual.Sheet(), o.Visual(ctx)))
	}
	return o.Themed(h.Section(items...), true)
}
