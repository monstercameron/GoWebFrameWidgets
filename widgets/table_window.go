package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/virtual"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// tableWindow keeps scroll and focus positions relative to the current page.
// Only DOM indexes include the preceding pages and the header.
type tableWindow[T any] struct {
	ref          h.ElRef
	height       float64
	top, heading *rx.Signal[float64]
	span         *rx.Memo[virtual.Range]
	anchor       string
	first, focus int
}

func newTableWindow[T any](ctx context.Context, o TableOpts[T], visible rx.Getter[[]tableRecord[T]], offset rx.Getter[int]) *tableWindow[T] {
	if o.WindowRows <= 0 {
		return nil
	}
	height := o.RowHeight
	if height <= 0 {
		height = ds.Pixels("--fw-touch-target")
	}
	w := &tableWindow[T]{height: height, top: rx.New(0.0), heading: rx.New(height), focus: -1}
	w.span = rx.NewMemo(ctx, func(t *rx.Track) virtual.Range {
		return virtual.ComputeRange(w.top.Get(t), float64(o.WindowRows)*height, height, len(visible(t)), o.Overscan)
	})
	previousPage := 0
	rx.WatchSync(ctx, func(t *rx.Track) {
		rows := visible(t)
		page := offset(t)
		changedPage := page != previousPage
		previousPage = page
		if len(rows) == 0 {
			w.anchor, w.first, w.focus = "", 0, -1
			w.top.Set(0)
			return
		}
		if !changedPage && w.anchor == "" {
			return
		}
		at := 0
		if !changedPage {
			if w.first < len(rows) && rows[w.first].key == w.anchor {
				return
			}
			for i := range rows {
				if rows[i].key == w.anchor {
					at = i
					break
				}
			}
		}
		w.first, w.anchor = at, rows[at].key
		w.focus = -1
		w.top.Set(float64(at) * height)
		w.reveal(ctx, page+at+2, false)
	})
	return w
}

func (w *tableWindow[T]) reveal(ctx context.Context, index int, focus bool) {
	rx.AfterCommit(ctx, func() {
		row := w.ref.Find(`tbody tr[aria-rowindex="` + strconv.Itoa(index) + `"]`)
		if row == nil {
			return
		}
		row.ScrollIntoView(h.ScrollOpts{Block: "nearest", Inline: "nearest"})
		if focus {
			row.Focus()
		}
	})
}

func (w *tableWindow[T]) controls(ctx context.Context, o TableOpts[T], visible rx.Getter[[]tableRecord[T]], offset rx.Getter[int]) []h.Item {
	// A sticky heading remains visible while the caption scrolls away.
	// Measure the actual caption because translations can wrap on narrow screens.
	caption := -1.0
	return []h.Item{
		h.Ref(&w.ref), h.Attr("data-windowed", "true"),
		css.BindPx("--w-heading", w.heading.Get),
		css.BindPx("--w-window", func(*rx.Track) float64 { return float64(o.WindowRows+1) * w.height }),
		css.BindPx("--w-row-height", func(*rx.Track) float64 { return w.height }),
		h.OnScroll(func(e h.Event) {
			if caption < 0 {
				caption = w.ref.Find("caption").BoundingRect().Height
			}
			top := max(0, e.ScrollTop()-caption)
			w.top.Set(top)
			rows := visible(rx.Untracked())
			at := min(int(top/w.height), len(rows)-1)
			// Programmatic scrolling follows keyboard focus. Keep that key
			// anchored until the user scrolls it outside the viewport.
			if w.focus >= at && w.focus < min(len(rows), at+o.WindowRows) && w.focus >= 0 {
				at = w.focus
			}
			if at >= 0 {
				w.first, w.anchor = at, rows[at].key
			}
		}, h.Passive()),
		h.OnKeyDown(func(e h.Event) {
			if o.IsDisabled(rx.Untracked()) || e.TargetEditable() || e.IsComposing() || e.CtrlKey() || e.MetaKey() || e.AltKey() {
				return
			}
			rows := visible(rx.Untracked())
			total := len(rows)
			if total == 0 {
				return
			}
			current := min(w.focus, total-1)
			if current < 0 && w.first > 0 {
				current = w.first
			}
			next := current
			switch e.Key() {
			case "Home":
				next = 0
			case "End":
				next = total - 1
			case "ArrowDown":
				next = min(total-1, current+1)
			case "ArrowUp":
				next = max(0, current-1)
			case "PageDown":
				next = min(total-1, current+o.WindowRows)
			case "PageUp":
				next = max(0, current-o.WindowRows)
			default:
				return
			}
			e.PreventDefault()
			caption = w.ref.Find("caption").BoundingRect().Height
			w.heading.Set(w.ref.Find("thead").BoundingRect().Height)
			w.focus = next
			w.first, w.anchor = next, rows[next].key
			span := w.span.Peek()
			if next < span.Start || next >= span.End {
				w.top.Set(float64(next) * w.height)
			}
			w.reveal(ctx, offset(rx.Untracked())+next+2, true)
		}),
	}
}
