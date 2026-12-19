package pages

import (
	"context"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"slices"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// Types are the widget categories the top bar filters by.
var Types = []string{"all", "overlay", "navigation", "input", "feedback", "data", "layout"}

// Filter is which widgets the widgets page offers. The top bar writes it.
type Filter struct{ Type *rx.Signal[string] }

// NewFilter starts with every widget.
func NewFilter() *Filter { return &Filter{Type: rx.New("all")} }

func inCategory(labs []*lab, category string) []*lab {
	var out []*lab
	for _, l := range labs {
		if category == "all" || l.category == category {
			out = append(out, l)
		}
	}
	return out
}

// wbCount is the line that says how many widgets the category shows. The rest
// of the layout is the controls page's sheets.
var wbCount = ds.Lazy{Build: func() css.Sheet { return ds.SX("margin: 0; font-size: var(--fw-text-sm); color: var(--fw-muted)") }}

// WidgetsPage is the widget workbench. Every widget is on the page at once, each in
// a section of its own with its constructor, a live preview, every option as a
// labelled input named after its Go field, the Go code and the API table. A
// sticky sidebar filters by category and indexes the sections, so a person can
// scan the page and an agent can read it from the text or the accessibility tree.
func WidgetsPage(ctx context.Context, rc *router.Context, filter *Filter) h.Node {
	toasts, copy := copier(ctx)
	labs := widgetLabs()
	refs := make([]h.ElRef, len(labs))
	self := func(s string) string { return s }
	same := func(a, b string) bool { return a == b }
	shown := func(t *rx.Track, l *lab) bool { c := filter.Type.Get(t); return c == "all" || c == l.category }

	// The index follows the category, so it only lists what the page shows.
	list := h.ForSlice(func(t *rx.Track) []string { return []string{filter.Type.Get(t)} }, self, same,
		func(ctx context.Context, category rx.Read[string], _ rx.Read[int]) h.Node {
			entries := []h.Item{index.Sheet(), kit.Msg("wb.index").Attr(ctx, "aria-label")}
			for _, l := range inCategory(labs, category.Peek()) {
				at := slices.IndexFunc(labs, func(o *lab) bool { return o.id == l.id })
				ref := &refs[at]
				entries = append(entries, h.Li(indexItem.Sheet(),
					h.Button(indexBtn.Sheet(), h.Type("button"), h.Click(func() { ref.ScrollIntoView(h.ScrollOpts{Block: "start"}) }),
						h.Span(h.T(l.name)), h.Span(indexCtor.Sheet(), h.T(widgetCtor(l))))))
			}
			return h.Ul(entries...)
		})

	sections := make([]h.Item, 0, len(labs)+1)
	sections = append(sections, controls.Sheet())
	for i, l := range labs {
		ctor := widgetCtor(l)
		title := "widget-" + l.id + "-title"
		sections = append(sections, h.Section(ctlSect.Sheet(), labHidden.Sheet(), h.ID("widget-"+l.id), h.Aria("labelledby", title), h.Ref(&refs[i]), h.Attr("data-category", l.category),
			h.BindAttr("data-hidden", func(t *rx.Track) string { return strconv.FormatBool(!shown(t, l)) }),
			h.Div(ctlHead.Sheet(),
				h.H2(ctlTitle.Sheet(), h.ID(title), h.T(l.name)),
				h.Code(ctlSig.Sheet(), h.T(widgetSignature(ctor, l))),
				h.Span(ctlParams.Sheet(), h.Span(kit.Msg("ctl.params").Node(ctx)), h.Span(ds.TNum, h.T(strconv.Itoa(len(l.params)))))),
			l.form(ctx, func(*rx.Track) bool { return true }, copy)))
	}

	typeOpts := make([]kit.Option, len(Types))
	for i, t := range Types {
		typeOpts[i] = kit.Option{Value: t, Label: kit.Msg("wb.type." + t)}
	}
	count := kit.Fn(func(t *rx.Track) string {
		return kit.Msg("wb.count", i18n.Str("shown", strconv.Itoa(len(inCategory(labs, filter.Type.Get(t))))), i18n.Str("total", strconv.Itoa(len(labs)))).Resolve(ctx)
	})

	return h.Main(ctlPage.Sheet(),
		h.Header(headWrap.Sheet(),
			h.P(headKick.Sheet(), kit.Msg("wb.kicker").Node(ctx)),
			h.H1(headTitle.Sheet(), kit.Msg("w.title").Node(ctx)),
			h.P(headLead.Sheet(), kit.Msg("wb.lead").Node(ctx))),
		h.Div(bench.Sheet(),
			h.Aside(side.Sheet(), kit.Msg("wb.side").Attr(ctx, "aria-label"),
				h.Section(sideBlock.Sheet(), h.Aria("labelledby", "wb-filter-title"),
					h.H2(sideTitle.Sheet(), h.ID("wb-filter-title"), kit.Msg("wb.filter").Node(ctx)),
					kit.Segmented(ctx, kit.SegmentedOpts{Common: kit.Common{ID: "wb-category", Size: kit.SizeSm}, Label: kit.Msg("wb.filter"), Value: filter.Type, Options: typeOpts, Wrap: true}),
					h.P(wbCount.Sheet(), h.Role("status"), count.Node(ctx))),
				h.Nav(sideBlock.Sheet(), h.Aria("labelledby", "wb-index-title"),
					h.H2(sideTitle.Sheet(), h.ID("wb-index-title"), kit.Msg("wb.index").Node(ctx)),
					list)),
			h.Div(sections...)),
		toasts)
}

// widgetCtor is the widgets function a lab's code calls, such as widgets.Dialog.
func widgetCtor(l *lab) string {
	code := l.code(rx.Untracked(), l)
	if i := strings.Index(code, "widgets."); i >= 0 {
		code = code[i:]
	}
	name, _, _ := strings.Cut(code, "(")
	return name
}

// widgetSignature is how the constructor is written, with its options type.
func widgetSignature(ctor string, l *lab) string {
	opts, result := ctor+"Opts", "h.Node"
	switch l.id {
	case "emptystate":
		opts = "widgets.EmptyOpts"
	case "splitpane":
		opts = "widgets.SplitOpts"
	case "command":
		opts = "widgets.CommandOpts"
	case "table", "datatable":
		opts += "[T]"
	case "toaster", "modetoggle":
		// Their constructors return a handle; its Node method renders it.
		opts = "widgets." + strings.TrimPrefix(ctor, "widgets.New") + "Opts"
		result = "*widgets." + strings.TrimPrefix(ctor, "widgets.New")
	}
	return ctor + "(ctx context.Context, o " + opts + ") " + result
}

// copier puts code on the clipboard and says how that went in a toast.
func copier(ctx context.Context) (h.Node, func(string)) {
	toaster := widgets.NewToaster(ctx, widgets.ToasterOpts{Common: kit.Common{ID: "site-toasts", Size: kit.SizeSm}, Position: widgets.ToastBottom, Max: 1})
	return toaster.Node(ctx), func(code string) {
		ds.Copy(code, func(ok bool) {
			toast := widgets.Toast{ID: "copied", Title: kit.Msg("w.copied"), Tone: widgets.ToneSuccess}
			if !ok {
				toast.Title, toast.Tone = kit.Msg("w.copyfail"), widgets.ToneDanger
			}
			toaster.Show(toast)
		})
	}
}
