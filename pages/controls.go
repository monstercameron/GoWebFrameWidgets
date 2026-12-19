package pages

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

var ctlPage = ds.Page()

// installCmd is the command the header offers to copy.
const installCmd = "go get github.com/monstercameron/GoWebFrameWidgets@latest"

// The Controls page is a workbench: a short header, then a sidebar with the
// theme and an index, beside every control at once. Each control has its own
// labelled section with a live preview, every parameter as a real labelled
// input named after its Go field, the Go code, and the API table. So a person
// can scan it and an agent can read it, from the text or the accessibility
// tree, and know every control and everything it can change.
var (
	headWrap  = ds.SX("display: flex; flex-direction: column; gap: var(--fw-space-md); padding-block: var(--fw-space-lg) var(--fw-space-md)")
	headKick  = ds.SX("margin: 0; font-family: var(--fw-font-display); font-size: var(--fw-text-base); font-weight: var(--fw-weight-medium); color: var(--fw-muted)")
	headTitle = ds.SX("margin: 0; font-family: var(--fw-font-display); font-size: var(--fw-text-display); font-weight: var(--fw-weight-semibold); line-height: var(--fw-leading-display); letter-spacing: var(--fw-tracking-display)")
	headLead  = ds.SX("margin: 0; max-width: var(--fw-size-measure); font-size: var(--fw-text-lead); line-height: var(--fw-leading-normal); color: var(--fw-fg-soft)")

	install     = ds.SX("display: flex; align-items: center; gap: var(--fw-space-sm); max-width: var(--fw-size-measure); padding-block: var(--fw-space-2xs); padding-inline: var(--fw-space-md) var(--fw-space-2xs); background: var(--fw-code-bg); color: var(--fw-code-fg); border-radius: var(--fw-radius-sm)")
	installCode = ds.SX("flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-family: var(--fw-font-code); font-size: var(--fw-text-sm)")
	installArt  = ds.SX("color: var(--fw-muted); user-select: none")

	statStrip = ds.SX("display: grid; grid-template-columns: var(--fw-cols-stats); gap: var(--fw-border-width); margin: 0; padding: 0; list-style: none; background: var(--fw-border); border: var(--fw-line-rule)",
		css.Media(ds.BelowMD, ds.Decl("grid-template-columns: var(--fw-cols-stats-narrow)")...))
	statCell  = ds.SX("display: flex; flex-direction: column-reverse; gap: var(--fw-space-2xs); padding: var(--fw-space-sm) var(--fw-space-md); background: var(--fw-bg)")
	statValue = ds.SX("font-family: var(--fw-font-display); font-size: var(--fw-text-2xl); font-weight: var(--fw-weight-semibold); line-height: var(--fw-leading-none); font-variant-numeric: tabular-nums")
	statLabel = ds.SX("font-size: var(--fw-text-sm); color: var(--fw-muted)")

	bench = ds.SX("display: grid; grid-template-columns: var(--fw-cols-bench); gap: var(--fw-space-lg) var(--fw-space-column); align-items: start; padding-top: var(--fw-space-md); border-top: var(--fw-line-rule)",
		css.Media(ds.BelowLG, ds.Decl("grid-template-columns: var(--fw-cols-one)")...))
	// The sidebar sticks under the top bar and scrolls on its own.
	side = ds.SX("position: sticky; top: calc(var(--fw-size-bar) + var(--fw-space-md)); max-height: calc(var(--fw-size-viewport) - var(--fw-size-bar) - var(--fw-space-lg)); overflow-y: auto; display: flex; flex-direction: column; gap: var(--fw-space-lg); min-width: 0; padding-inline-end: var(--fw-space-xs)",
		css.Media(ds.BelowLG, ds.Decl("position: static; max-height: none; overflow: visible; padding-inline-end: 0")...),
		css.Media(ds.Short, ds.Decl("position: static; max-height: none; overflow: visible")...))
	sideBlock = ds.SX("display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0")
	sideTitle = ds.SX("margin: 0; font-family: var(--fw-font-display); font-size: var(--fw-text-xl); font-weight: var(--fw-weight-semibold); line-height: var(--fw-leading-tight)")
	sideNote  = ds.SX("margin: 0; font-size: var(--fw-text-sm); line-height: var(--fw-leading-normal); color: var(--fw-muted)")

	index     = ds.SX("display: flex; flex-direction: column; margin: 0; padding: 0; list-style: none; border-top: var(--fw-line-subtle)")
	indexItem = ds.SX("border-bottom: var(--fw-line-subtle)")
	indexBtn  = ds.SX("display: flex; width: 100%; align-items: baseline; justify-content: space-between; gap: var(--fw-space-sm); padding: var(--fw-space-xs) var(--fw-space-2xs); font: inherit; font-size: var(--fw-text-md); text-align: start; color: var(--fw-fg); background: none; border: none; cursor: pointer",
		ds.Hover("background: var(--fw-subtle-hover)"), ds.FocusRing, ds.Touch())
	indexCtor = ds.SX("font-family: var(--fw-font-code); font-size: var(--fw-text-xs); color: var(--fw-muted)")

	controls  = ds.SX("display: flex; flex-direction: column; gap: var(--fw-space-section); min-width: 0")
	ctlSect   = ds.SX("display: flex; flex-direction: column; gap: var(--fw-space-md); min-width: 0; scroll-margin-top: calc(var(--fw-size-bar) + var(--fw-space-md))")
	ctlHead   = ds.SX("display: flex; flex-wrap: wrap; align-items: baseline; gap: var(--fw-space-xs) var(--fw-space-md); padding-bottom: var(--fw-space-xs); border-bottom: var(--fw-line-rule)")
	ctlTitle  = ds.SX("margin: 0; font-family: var(--fw-font-display); font-size: var(--fw-text-2xl); font-weight: var(--fw-weight-semibold); line-height: var(--fw-leading-tight)")
	ctlSig    = ds.SX("font-family: var(--fw-font-code); font-size: var(--fw-text-sm); color: var(--fw-fg-soft)")
	ctlParams = ds.SX("display: inline-flex; gap: var(--fw-space-2xs); margin-inline-start: auto; font-size: var(--fw-text-sm); color: var(--fw-muted)")
)

// ControlsPage is the control workbench: every control on one page, each live
// and configurable, under a theme every control on the page follows. mode is
// the colour mode in effect, which the theme preview needs.
func ControlsPage(ctx context.Context, mode rx.Getter[string]) h.Node {
	toasts, copy := copier(ctx)
	theme := newThemeLab()
	labs := controlLabs()
	refs := make([]h.ElRef, len(labs))

	entries := make([]h.Item, 0, len(labs)+1)
	entries = append(entries, index)
	sections := make([]h.Item, 0, len(labs)+1)
	sections = append(sections, controls)
	for i, l := range labs {
		ref := &refs[i]
		ctor := constructor(l)
		entries = append(entries, h.Li(indexItem,
			h.Button(indexBtn, h.Type("button"), h.Click(func() { ref.ScrollIntoView(h.ScrollOpts{Block: "start"}) }),
				h.Span(h.T(l.name)), h.Span(indexCtor, h.T(ctor)))))
		title := "control-" + l.id + "-title"
		sections = append(sections, h.Section(ctlSect, h.ID("control-"+l.id), h.Aria("labelledby", title), h.Ref(ref),
			h.Div(ctlHead,
				h.H2(ctlTitle, h.ID(title), h.T(l.name)),
				h.Code(ctlSig, h.T(ctor+"(ctx, "+ctor+"Opts{…}) h.Node")),
				h.Span(ctlParams, h.Span(kit.Msg("ctl.params").Node(ctx)), h.Span(ds.TNum, h.T(strconv.Itoa(len(l.params)))))),
			l.form(ctx, func(*rx.Track) bool { return true }, copy)))
	}

	items := []h.Item{ctlPage}
	items = append(items, theme.props(mode)...)
	items = append(items,
		h.Header(headWrap,
			h.P(headKick, kit.Msg("ctl.kicker").Node(ctx)),
			h.H1(headTitle, kit.Msg("ctl.title").Node(ctx)),
			h.P(headLead, kit.Msg("ctl.lead").Node(ctx)),
			h.Div(install,
				h.Code(installCode, h.Span(installArt, h.Aria("hidden", "true"), h.T("$ ")), h.T(installCmd)),
				kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "copy-install", Size: kit.SizeSm}, Variant: kit.Secondary,
					Label: kit.Msg("ctl.copy"), OnClick: func() { copy(installCmd) }})),
			stats(ctx, len(labs))),
		h.Div(bench,
			h.Aside(side, kit.Msg("ctl.side").Attr(ctx, "aria-label"),
				h.Section(sideBlock, h.Aria("labelledby", "theme-title"),
					h.H2(sideTitle, h.ID("theme-title"), kit.Msg("theme.title").Node(ctx)),
					h.P(sideNote, kit.Msg("theme.note").Node(ctx)),
					theme.form(ctx, copy)),
				h.Nav(sideBlock, h.Aria("labelledby", "index-title"),
					h.H2(sideTitle, h.ID("index-title"), kit.Msg("ctl.index").Node(ctx)),
					h.Ul(entries...))),
			h.Div(sections...)),
		toasts)
	return h.Main(items...)
}

// constructor is the kit function a lab's code calls, such as kit.Button.
func constructor(l *lab) string {
	code := l.code(rx.Untracked(), l)
	if i := strings.Index(code, "kit."); i >= 0 {
		code = code[i:]
	}
	name, _, _ := strings.Cut(code, "(")
	return name
}

// stats is the strip of figures in the header. Every figure is counted from
// the library itself.
func stats(ctx context.Context, nControls int) h.Node {
	cell := func(n int, label string) h.Node {
		return h.Li(statCell, h.Span(statLabel, kit.Msg(label).Node(ctx)), h.Span(statValue, h.T(strconv.Itoa(n))))
	}
	return h.Ul(statStrip,
		cell(nControls, "ctl.stat.controls"),
		cell(len(widgetLabs()), "ctl.stat.widgets"),
		cell(len(ds.Themed())+len(ds.Fixed()), "ctl.stat.tokens"),
		cell(len(ds.Modes), "ctl.stat.modes"))
}

// Header is the title block at the top of a page.
func Header(ctx context.Context, title, lead kit.Text) h.Node {
	return h.Div(h.H1(tokTitle, title.Node(ctx)), h.P(tokLead, lead.Node(ctx)))
}
