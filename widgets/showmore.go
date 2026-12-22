package widgets

import (
	"context"
	"reflect"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// ShowMoreOpts parameterises ShowMore. The items past Limit are left out
// until the button opens them.
type ShowMoreOpts[T any] struct {
	kit.Common
	Items     rx.Getter[[]T] // the whole collection
	Key       func(T) string // identifies an item; its row is drawn again only when the item changes
	Render    func(context.Context, T) h.Node
	Limit     int                       // items shown while closed; 0 shows them all
	MoreLabel func(hidden int) kit.Text // nil reads "Show {count} more" in the locale
	LessLabel kit.Text                  // zero reads "Show less"
	Open      *rx.Signal[bool]          // whether the items past Limit show; nil keeps it inside
	OnToggle  func(open bool)           // the user opened or closed the items
}

var showMoreRows = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-2xs); min-width: 0"))
}}

// ShowMore renders the first Limit items of a collection and a button that
// shows the rest in place. The button is left out when nothing is hidden. The
// button's aria-controls names the element that holds the items.
func ShowMore[T any](ctx context.Context, o ShowMoreOpts[T]) h.Node {
	if ds.Dev {
		warn("ShowMore", o.Common, o.problems())
	}
	if o.Items == nil || o.Key == nil || o.Render == nil {
		return h.Fragment()
	}
	id := o.ElementID(ctx, "showmore")
	rows := id + "-items"
	more := newShowMore(o.Open, o.Limit, o.OnToggle)
	hidden := func(t *rx.Track) int { return more.hiddenOf(len(o.Items(t))) }
	items := []h.Item{showMoreRows.Sheet(), h.ID(rows)}
	items = append(items, more.rowsFocus()...)
	items = append(items, h.ForSlice(func(t *rx.Track) []T {
		all := o.Items(t)
		if hidden(t) > 0 && !more.open.Get(t) {
			return all[:more.limit]
		}
		return all
	}, o.Key, sameItem[T], func(_ context.Context, item rx.Read[T], _ rx.Read[int]) h.Node {
		return redrawn(item, o.Render)
	}))
	more.watch(ctx, nil)
	button := h.If(func(t *rx.Track) bool { return hidden(t) > 0 }, func(context.Context) h.Node {
		return more.control(ctx, o.Common, id, rows, hidden, o.MoreLabel, o.LessLabel)
	})
	return o.Themed(h.Div(append(box(ctx, o.Common, id, colTight.Sheet()), h.Div(items...), button)...), true)
}

// redrawn draws a keyed row, and draws it again when its item changes. The list
// holds one row and gives it a new key each time, so render runs again for that
// row and for no other.
func redrawn[T any](item rx.Read[T], render func(context.Context, T) h.Node) h.Node {
	drawn := 0
	return h.ForSlice(func(t *rx.Track) []showMoreRow[T] {
		drawn++
		return []showMoreRow[T]{{drawn, item.Get(t)}}
	}, func(r showMoreRow[T]) int { return r.drawn }, func(a, b showMoreRow[T]) bool { return a.drawn == b.drawn },
		func(ctx context.Context, r rx.Read[showMoreRow[T]], _ rx.Read[int]) h.Node {
			return render(ctx, r.Peek().item)
		})
}

// showMoreRow is one drawing of an item.
type showMoreRow[T any] struct {
	drawn int
	item  T
}

// sameItem reports whether an item is unchanged. T need not be comparable.
func sameItem[T any](a, b T) bool { return reflect.DeepEqual(a, b) }

// problems are the checks of ShowMoreOpts.
func (o ShowMoreOpts[T]) problems() []string {
	p := capProblems(o.Limit, o.Open != nil)
	if o.Items == nil {
		p = append(p, "Items is nil, so nothing renders")
	}
	if o.Key == nil {
		p = append(p, "Key is nil; set it to identify each item")
	}
	if o.Render == nil {
		p = append(p, "Render is nil; set it to draw each item")
	}
	return p
}

// showMore is what ShowMore, a capped List and a capped IndexList share: the
// limit, the open state, the button, and the focus that closing a row takes
// away.
type showMore struct {
	limit    int
	open     *rx.Signal[bool]
	onToggle func(bool)
	button   *h.ElRef
	within   bool // focus is inside the rows
}

func newShowMore(open *rx.Signal[bool], limit int, onToggle func(bool)) *showMore {
	return &showMore{limit: max(limit, 0), open: signal(open, false), onToggle: onToggle, button: &h.ElRef{}}
}

// hiddenOf is how many of n items are hidden while closed.
func (s *showMore) hiddenOf(n int) int {
	if s.limit <= 0 {
		return 0
	}
	return max(n-s.limit, 0)
}

// shown reports whether the item at index i is shown: the first limit items
// always, the rest while open. Without a limit every item is shown.
func (s *showMore) shown(i int, t *rx.Track) bool {
	return s.limit <= 0 || i < s.limit || s.open.Get(t)
}

// rowsFocus notes, on the element that holds the rows, whether focus is in them.
func (s *showMore) rowsFocus() []h.Item {
	if s.limit <= 0 {
		return nil
	}
	return []h.Item{
		h.On("focusin", func(h.Event) { s.within = true }),
		h.On("focusout", func(h.Event) { s.within = false }),
	}
}

// watch keeps focus on the button when the rows close under it, and runs
// onClose so the caller can fix its own state, such as a roving tab stop.
func (s *showMore) watch(ctx context.Context, onClose func()) {
	if s.limit <= 0 {
		return
	}
	rx.WatchSync(ctx, func(t *rx.Track) {
		if s.open.Get(t) {
			return
		}
		if s.within {
			s.within = false
			s.button.Focus()
		}
		if onClose != nil {
			onClose()
		}
	})
}

// control opens and closes the rows. Its label names the hidden count while
// closed and LessLabel while open. Focus stays on the button.
func (s *showMore) control(ctx context.Context, c kit.Common, id, rows string, hidden rx.Getter[int], more func(int) kit.Text, less kit.Text) h.Node {
	locale := i18n.Locale(ctx)
	if more == nil {
		more = func(n int) kit.Text { return kit.Lit(showMoreCount(ctx, n)) }
	}
	if less.Zero() {
		less = kit.Msg("wg.showless")
	}
	label := kit.Fn(func(t *rx.Track) string {
		locale(t)
		if s.open.Get(t) {
			return less.Resolve(ctx)
		}
		return more(hidden(t)).Resolve(ctx)
	})
	common := inner(c)
	common.ID = id + "-more"
	common.Attrs = []h.Item{h.Ref(s.button), h.BindAttr("aria-expanded", flag(s.open.Get)), h.Aria("controls", rows)}
	return kit.Button(ctx, kit.ButtonOpts{Common: common, Variant: kit.Ghost, Label: label, OnClick: func() {
		open := !s.open.Peek()
		s.open.Set(open)
		s.button.Focus()
		if s.onToggle != nil {
			s.onToggle(open)
		}
	}})
}

// showMoreCount is the default "Show {count} more" text. Without a catalogue
// for the key it reads the English forms.
func showMoreCount(ctx context.Context, n int) string {
	if s := i18n.Plural(ctx, "wg.showmore", float64(n)); s != "wg.showmore" {
		return s
	}
	forms := Plurals("en")["wg.showmore"]
	form := forms.Other
	if n == 1 {
		form = forms.One
	}
	return strings.ReplaceAll(form, "{count}", strconv.Itoa(n))
}

// capProblems are the checks shared by the widgets that can hide part of their items.
func capProblems(limit int, hasOpen bool) []string {
	var p []string
	if limit < 0 {
		p = append(p, "Limit is negative; set 0 to show every item")
	}
	if limit == 0 && hasOpen {
		p = append(p, "Open is set but Limit is 0, so nothing is hidden; set Limit")
	}
	return p
}
