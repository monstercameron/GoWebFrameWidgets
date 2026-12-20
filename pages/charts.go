package pages

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// ChartsPage is the chart workbench, built like the Controls page: every chart
// on one page, each in a section named by an h2, with a live preview, every
// option as a labelled input named after its Go field, the Go code and the API.
func ChartsPage(ctx context.Context, mode rx.Getter[string]) h.Node {
	toasts, copy := copier(ctx)
	theme := newThemeLab()
	labs := chartLabs()
	refs := make([]h.ElRef, len(labs))

	entries := make([]h.Item, 0, len(labs)+1)
	entries = append(entries, index.Sheet())
	sections := make([]h.Item, 0, len(labs)+1)
	sections = append(sections, controls.Sheet())
	for i, l := range labs {
		ref := &refs[i]
		ctor := chartCtor(l)
		entries = append(entries, h.Li(indexItem.Sheet(),
			h.Button(indexBtn.Sheet(), h.Type("button"), h.Click(func() { ref.ScrollIntoView(h.ScrollOpts{Block: "start"}) }),
				h.Span(indexName.Sheet(), h.T(l.name)), h.Span(indexCtor.Sheet(), h.T(ctor)))))
		title := "chart-" + l.id + "-title"
		sections = append(sections, h.Section(ctlSect.Sheet(), h.ID("chart-"+l.id), h.Aria("labelledby", title), h.Ref(ref),
			h.Div(ctlHead.Sheet(),
				h.H2(ctlTitle.Sheet(), h.ID(title), h.T(l.name)),
				h.Code(ctlSig.Sheet(), h.T(ctor+"(ctx, "+ctor+"Opts{…}) h.Node")),
				h.Span(ctlParams.Sheet(), h.Span(kit.Msg("ctl.params").Node(ctx)), h.Span(ds.TNum, h.T(strconv.Itoa(len(l.params)))))),
			l.form(ctx, func(*rx.Track) bool { return true }, copy)))
	}

	items := []h.Item{ctlPage.Sheet()}
	items = append(items, theme.props(mode)...)
	items = append(items,
		h.Header(headWrap.Sheet(),
			h.P(headKick.Sheet(), kit.Msg("chp.kicker").Node(ctx)),
			h.H1(headTitle.Sheet(), kit.Msg("chp.title").Node(ctx)),
			h.P(headLead.Sheet(), kit.Msg("chp.lead").Node(ctx)),
			h.Div(install.Sheet(),
				h.Code(installCode.Sheet(), h.Span(installArt.Sheet(), h.Aria("hidden", "true"), h.T("$ ")), h.T(installCmd)),
				kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "copy-install", Size: kit.SizeSm}, Variant: kit.Secondary,
					Label: kit.Msg("ctl.copy"), OnClick: func() { copy(installCmd) }})),
			chartStats(ctx, len(labs))),
		h.Div(bench.Sheet(),
			h.Aside(side.Sheet(), kit.Msg("chp.side").Attr(ctx, "aria-label"),
				h.Section(sideBlock.Sheet(), h.Aria("labelledby", "theme-title"),
					h.H2(sideTitle.Sheet(), h.ID("theme-title"), kit.Msg("theme.title").Node(ctx)),
					h.P(sideNote.Sheet(), kit.Msg("theme.note").Node(ctx)),
					theme.form(ctx, copy)),
				h.Nav(sideBlock.Sheet(), h.Aria("labelledby", "index-title"),
					h.H2(sideTitle.Sheet(), h.ID("index-title"), kit.Msg("chp.index").Node(ctx)),
					h.Ul(entries...))),
			h.Div(sections...)),
		toasts)
	return h.Main(items...)
}

// chartCtor is the charts function a lab's code calls, such as charts.Line.
func chartCtor(l *lab) string {
	code := l.code(rx.Untracked(), l)
	i := strings.Index(code, "charts.")
	if i < 0 {
		return l.name
	}
	name, _, _ := strings.Cut(code[i:], "(")
	return name
}

func chartStats(ctx context.Context, n int) h.Node {
	cell := func(n int, label string) h.Node {
		return h.Li(statCell.Sheet(), h.Span(statLabel.Sheet(), kit.Msg(label).Node(ctx)), h.Span(statValue.Sheet(), h.T(strconv.Itoa(n))))
	}
	return h.Ul(statStrip.Sheet(),
		cell(n, "chp.stat.charts"),
		cell(len(ds.Modes), "ctl.stat.modes"),
		cell(8, "chp.stat.palette"),
		cell(3, "chp.stat.locales"))
}
