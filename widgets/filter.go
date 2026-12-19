package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"gowebframewidgets/ds"
	"gowebframewidgets/kit"
	"gowebframewidgets/version"
)

// Types are the widget type filters.
var Types = [][2]string{
	{"all", "All"}, {"overlay", "Overlays"}, {"navigation", "Navigation"}, {"input", "Input"}, {"feedback", "Feedback"},
}

// Filter is the gallery's filter state, shared with the top bar.
type Filter struct {
	Type   *rx.Signal[string] // "all" or a widget type
	Latest *rx.Signal[bool]   // only widgets added in the current version
}

// NewFilter returns a filter that shows everything.
func NewFilter() *Filter {
	return &Filter{Type: rx.New("all"), Latest: rx.New(false)}
}

func (f *Filter) visible(kind, since string) rx.Getter[bool] {
	return func(t *rx.Track) bool {
		if ty := f.Type.Get(t); ty != "all" && ty != kind {
			return false
		}
		return !f.Latest.Get(t) || since == version.Current
	}
}

// card is a titled panel that hides itself when the type or Latest filter
// excludes it. Hiding, rather than removing, keeps each widget's state alive.
func card(f *Filter, kind, since, title, note string, body ...h.Item) h.Node {
	visible := f.visible(kind, since)
	isNew, label := "false", "since v"+since
	if since == version.Current {
		isNew, label = "true", "new in v"+since
	}
	return h.Div(hiddenAttr, h.BindAttr("data-hidden", func(t *rx.Track) string { return strconv.FormatBool(!visible(t)) }),
		h.Section(append([]h.Item{ds.Panel, ds.ColStack,
			h.Div(cardHeader, el("h3", ds.PlateTitle, title), h.Span(sinceTag, h.Attr("data-new", isNew), h.T(label))),
			el("p", ds.Muted, note)}, body...)...))
}

// el is a one-call element builder for text-only nodes.
func el(tag string, cls css.Sheet, text string) h.Node { return h.Elem(tag, cls, h.T(text)) }

// btn and btnSm are the gallery's buttons, built from the controls kit.
func btn(ctx context.Context, v kit.Variant, label string, fn func()) h.Node {
	return kit.Button(ctx, kit.ButtonOpts{Label: kit.Lit(label), Variant: v, OnClick: fn})
}

func btnSm(ctx context.Context, label string, fn func()) h.Node {
	return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: kit.SizeSm}, Label: kit.Lit(label), Variant: kit.Secondary, OnClick: fn})
}
