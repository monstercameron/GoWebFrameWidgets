package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

var ctlPage = ds.Lazy{Build: func() css.Sheet { return ds.Page() }}

// installCmd is the command the header offers to copy.
const installCmd = "go get github.com/monstercameron/GoWebFrameWidgets@latest"

// The Controls page is a workbench: a short header, then a sidebar with the
// theme and an index, beside every control at once. Each control has its own
// labelled section with a live preview, every parameter as a real labelled
// input named after its Go field, the Go code, and the API table. So a person
// can scan it and an agent can read it, from the text or the accessibility
// tree, and know every control and everything it can change.
var (
	headWrap = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-md); padding-block: var(--fw-space-lg) var(--fw-space-md)"))
	}}
	headKick = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-family: var(--fw-font-display); font-size: var(--fw-text-base); font-weight: var(--fw-weight-medium); color: var(--fw-muted)"))
	}}
	headTitle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-family: var(--fw-font-display); font-size: var(--fw-text-display); font-weight: var(--fw-weight-semibold); line-height: var(--fw-leading-display); letter-spacing: var(--fw-tracking-display)"))
	}}
	headLead = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; max-width: var(--fw-size-measure); font-size: var(--fw-text-lead); line-height: var(--fw-leading-normal); color: var(--fw-fg-soft)"))
	}}

	install = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; align-items: center; gap: var(--fw-space-sm); max-width: var(--fw-size-measure); padding-block: var(--fw-space-2xs); padding-inline: var(--fw-space-md) var(--fw-space-2xs); background: var(--fw-code-bg); color: var(--fw-code-fg); border-radius: var(--fw-radius-sm)"))
	}}
	installCode = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-family: var(--fw-font-code); font-size: var(--fw-text-sm)"))
	}}
	installArt = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("color: var(--fw-muted); user-select: none")) }}

	statStrip = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; grid-template-columns: var(--fw-cols-stats); gap: var(--fw-border-width); margin: 0; padding: 0; list-style: none; background: var(--fw-border); border: var(--fw-line-rule)"),
			css.Media(ds.BelowMD, css.Decls("grid-template-columns: var(--fw-cols-stats-narrow)")))
	}}
	statCell = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column-reverse; gap: var(--fw-space-2xs); padding: var(--fw-space-sm) var(--fw-space-md); background: var(--fw-bg)"))
	}}
	statValue = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-family: var(--fw-font-display); font-size: var(--fw-text-2xl); font-weight: var(--fw-weight-semibold); line-height: var(--fw-leading-none); font-variant-numeric: tabular-nums"))
	}}
	statLabel = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("font-size: var(--fw-text-sm); color: var(--fw-muted)")) }}

	bench = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; grid-template-columns: var(--fw-cols-bench); gap: var(--fw-space-lg) var(--fw-space-column); align-items: start; padding-top: var(--fw-space-md); border-top: var(--fw-line-rule)"),
			css.Media(ds.BelowLG, css.Decls("grid-template-columns: var(--fw-cols-one)")))
	}}
	// The sidebar sticks under the top bar and scrolls on its own.
	side = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: sticky; top: calc(var(--fw-size-bar) + var(--fw-space-md)); max-height: calc(var(--fw-size-viewport) - var(--fw-size-bar) - var(--fw-space-lg)); overflow-y: auto; display: flex; flex-direction: column; gap: var(--fw-space-lg); min-width: 0; padding-inline-end: var(--fw-space-xs)"),
			css.Media(ds.BelowLG, css.Decls("display: contents")),
			css.Media(ds.Short, css.Decls("position: static; max-height: none; overflow: visible")))
	}}
	sideBlock = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0"))
	}}
	sideTitle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-family: var(--fw-font-display); font-size: var(--fw-text-xl); font-weight: var(--fw-weight-semibold); line-height: var(--fw-leading-tight)"))
	}}
	sideNote = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-size: var(--fw-text-sm); line-height: var(--fw-leading-normal); color: var(--fw-muted)"))
	}}

	index = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; margin: 0; padding: 0; list-style: none; border-top: var(--fw-line-subtle)"))
	}}
	indexItem = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("border-bottom: var(--fw-line-subtle)")) }}
	indexBtn  = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; width: 100%; align-items: baseline; justify-content: space-between; gap: 0 var(--fw-space-sm); min-width: 0; padding: var(--fw-space-xs) var(--fw-space-2xs); font: inherit; font-size: var(--fw-text-md); text-align: start; color: var(--fw-fg); background: none; border: none; cursor: pointer"),
			css.Hover(css.Decls("background: var(--fw-subtle-hover)")), ds.FocusRing, ds.Touch())
	}}
	// Both parts of an entry may break anywhere, so a long constructor such as
	// widgets.CommandPalette wraps under the name instead of running past the
	// sidebar.
	indexName = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("min-width: 0; overflow-wrap: anywhere")) }}
	indexCtor = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("min-width: 0; overflow-wrap: anywhere; font-family: var(--fw-font-code); font-size: var(--fw-text-xs); color: var(--fw-muted)"))
	}}

	controls = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-section); min-width: 0"))
	}}
	ctlSect = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-md); min-width: 0; scroll-margin-top: calc(var(--fw-size-bar) + var(--fw-space-md))"),
			css.Media(ds.BelowLG, css.Decls("scroll-margin-top: calc(var(--fw-size-bar-wrapped) + var(--fw-size-browse) + var(--fw-space-md))")),
			css.Media(ds.BelowMD, css.Decls("scroll-margin-top: calc(var(--fw-size-browse) + var(--fw-space-md))")),
			css.Media(ds.Short, css.Decls("scroll-margin-top: var(--fw-space-md)")))
	}}
	ctlHead = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: baseline; gap: var(--fw-space-xs) var(--fw-space-md); padding-bottom: var(--fw-space-xs); border-bottom: var(--fw-line-rule)"))
	}}
	ctlTitle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-family: var(--fw-font-display); font-size: var(--fw-text-2xl); font-weight: var(--fw-weight-semibold); line-height: var(--fw-leading-tight)"))
	}}
	ctlSig = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-family: var(--fw-font-code); font-size: var(--fw-text-sm); color: var(--fw-fg-soft)"))
	}}
	ctlParams = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-flex; gap: var(--fw-space-2xs); margin-inline-start: auto; font-size: var(--fw-text-sm); color: var(--fw-muted)"))
	}}
)

// ControlsPage is the control workbench: every control on one page, each live
// and configurable, under a theme every control on the page follows. mode is
// the colour mode in effect, which the theme preview needs.
func ControlsPage(ctx context.Context, mode rx.Getter[string]) h.Node {
	toasts, copy := copier(ctx)
	theme := newThemeLab()
	labs := withKinds(controlLabs(), controlKindOf)
	b := newBrowse(ctx, router.From(ctx), browseSpec{prefix: "ctl", section: "control", kinds: controlKinds, ctor: constructor,
		sig: func(ctor string, _ *lab) string { return ctor + "(ctx, " + ctor + "Opts{…}) h.Node" }}, labs)

	items := []h.Item{ctlPage.Sheet()}
	items = append(items, ds.Bind(theme.config, mode)...)
	items = append(items,
		h.Header(headWrap.Sheet(),
			h.P(headKick.Sheet(), kit.Msg("ctl.kicker").Node(ctx)),
			h.H1(headTitle.Sheet(), kit.Msg("ctl.title").Node(ctx)),
			h.P(headLead.Sheet(), kit.Msg("ctl.lead").Node(ctx)),
			h.Div(install.Sheet(),
				h.Code(installCode.Sheet(), h.Span(installArt.Sheet(), h.Aria("hidden", "true"), h.T("$ ")), h.T(installCmd)),
				kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "copy-install", Size: kit.SizeSm}, Variant: kit.Secondary,
					Label: kit.Msg("ctl.copy"), OnClick: func() { copy(installCmd, nil) }})),
			stats(ctx, len(labs))),
		h.Div(bench.Sheet(),
			h.Aside(side.Sheet(), kit.Msg("ctl.side").Attr(ctx, "aria-label"),
				b.searchBlock(ctx),
				b.filterBlock(ctx),
				h.Section(sideBlock.Sheet(), h.Aria("labelledby", "theme-title"),
					h.H2(sideTitle.Sheet(), h.ID("theme-title"), kit.Msg("theme.title").Node(ctx)),
					h.P(sideNote.Sheet(), kit.Msg("theme.note").Node(ctx)),
					theme.form(ctx, copy)),
				h.Nav(sideBlock.Sheet(), h.Aria("labelledby", "index-title"),
					h.H2(sideTitle.Sheet(), h.ID("index-title"), kit.Msg("ctl.index").Node(ctx)),
					b.index(ctx))),
			b.sections(ctx, copy)),
		toasts)
	return h.Main(items...)
}

// constructor is the kit function a lab's code calls, such as kit.Button.
func constructor(l *lab) string {
	switch l.id {
	case "date":
		return "kit.DateField"
	case "money":
		return "kit.Money"
	case "number", "color", "file", "currency", "duration":
		return "kit." + l.name + "Field"
	case "radio":
		return "kit.RadioGroup"
	case "textfield":
		return "kit.TextField"
	}
	return "kit." + l.name
}

// stats is the strip of figures in the header. Every figure is counted from
// the library itself.
func stats(ctx context.Context, nControls int) h.Node {
	cell := func(n int, label string) h.Node {
		return h.Li(statCell.Sheet(), h.Span(statLabel.Sheet(), kit.Msg(label).Node(ctx)), h.Span(statValue.Sheet(), h.T(strconv.Itoa(n))))
	}
	return h.Ul(statStrip.Sheet(),
		cell(nControls, "ctl.stat.controls"),
		cell(len(widgetLabs()), "ctl.stat.widgets"),
		cell(len(ds.Themed())+len(ds.Fixed()), "ctl.stat.tokens"),
		cell(len(ds.Modes), "ctl.stat.modes"))
}

// Header is the title block at the top of a page.
func Header(ctx context.Context, title, lead kit.Text) h.Node {
	return h.Div(h.H1(tokTitle.Sheet(), title.Node(ctx)), h.P(tokLead.Sheet(), lead.Node(ctx)))
}
