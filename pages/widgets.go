package pages

import (
	"context"
	"slices"

	"github.com/monstercameron/GoWebFrameWerks/h"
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

// WidgetsPage is the widget lab: one widget at a time, every option adjustable,
// and the Go code that builds it ready to copy.
func WidgetsPage(ctx context.Context, rc *router.Context, filter *Filter) h.Node {
	return h.Main(ctlPage,
		Header(ctx, kit.Msg("w.title"), kit.Msg("w.lead")),
		WidgetLab(ctx, filter),
	)
}

// WidgetLab is the picker and the form of the picked widget. Only that widget is
// built, so overlays and hotkeys of the others stay out of the page.
func WidgetLab(ctx context.Context, filter *Filter) h.Node {
	labs := widgetLabs()
	selected := rx.New(labs[0].id)
	// The picked widget stays inside the filtered category.
	rx.WatchSync(ctx, func(t *rx.Track) {
		list := inCategory(labs, filter.Type.Get(t))
		now := selected.Peek()
		if len(list) > 0 && !slices.ContainsFunc(list, func(l *lab) bool { return l.id == now }) {
			selected.Set(list[0].id)
		}
	})
	same := func(a, b string) bool { return a == b }
	self := func(s string) string { return s }

	picker := h.ForSlice(func(t *rx.Track) []string { return []string{filter.Type.Get(t)} }, self, same,
		func(ctx context.Context, category rx.Read[string], _ rx.Read[int]) h.Node {
			list := inCategory(labs, category.Peek())
			opts := make([]kit.Option, len(list))
			for i, l := range list {
				opts[i] = kit.Option{Value: l.id, Label: kit.Lit(l.name)}
			}
			return kit.Segmented(ctx, kit.SegmentedOpts{Common: kit.Common{ID: "widget-picker"}, Label: kit.Msg("w.pick"), Value: selected, Options: opts, Wrap: true})
		})

	toasts, copy := copier(ctx)
	form := h.ForSlice(func(t *rx.Track) []string { return []string{selected.Get(t)} }, self, same,
		func(ctx context.Context, id rx.Read[string], _ rx.Read[int]) h.Node {
			i := slices.IndexFunc(labs, func(l *lab) bool { return l.id == id.Peek() })
			return labs[max(i, 0)].form(ctx, func(*rx.Track) bool { return true }, copy)
		})

	return h.Section(ds.Panel, ds.ColStack,
		h.H3(ds.PlateTitle, kit.Msg("w.lab").Node(ctx)),
		h.P(ds.Muted, kit.Msg("lab.note").Node(ctx)),
		picker, form, toasts)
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
