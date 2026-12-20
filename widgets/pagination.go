package widgets

import (
	"context"
	"math"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// PaginationOpts parameterises Pagination. Pages count from 1.
type PaginationOpts struct {
	kit.Common
	Label      kit.Text // names the landmark; "Pagination" when unset
	Page       *rx.Signal[int]
	Pages      int            // how many there are
	PagesFn    rx.Getter[int] // reactive count, overrides Pages
	Siblings   int            // numbers either side of the current page; 1 when 0
	Boundaries int            // numbers kept at each end; 1 when 0
	FirstLast  bool           // buttons for the first and last page
	NoPrevNext bool
	Compact    bool     // "page 2 of 9" instead of numbers
	SyncBounds bool     // write a newly out-of-range page back when PagesFn changes, without OnChange
	Jump       bool     // show a direct page entry and commit button
	JumpLabel  kit.Text // accessible label of the direct page entry
	OnChange   func(page int)
}

var (
	pageList = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-2xs); margin: 0; padding: 0; list-style: none"))
	}}
	pageGap = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-block; min-width: var(--c-icon); text-align: center; color: var(--fw-muted)"))
	}}
	pageNow = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("padding: 0 var(--fw-space-xs); font-variant-numeric: tabular-nums"))
	}}
)

// pageNumbers lists the pages to offer, 0 standing for a gap. A gap only hides
// two numbers or more, and the row keeps its length near the ends.
func pageNumbers(page, pages, siblings, boundaries int) []int {
	if pages < 1 {
		return nil
	}
	span := boundaries + 2*siblings + 2
	// With this few pages, a gap would stand in for a single number.
	if pages <= span+boundaries+1 {
		all := make([]int, pages)
		for i := range all {
			all[i] = i + 1
		}
		return all
	}
	low, high := page-siblings, page+siblings
	switch {
	case low <= boundaries+2:
		low, high = 1, max(high, span)
	case high >= pages-boundaries-1:
		low, high = min(low, pages-span+1), pages
	}
	var out []int
	for n := 1; n <= pages; n++ {
		switch {
		case n <= boundaries || n > pages-boundaries || n >= low && n <= high:
			out = append(out, n)
		case len(out) > 0 && out[len(out)-1] != 0:
			out = append(out, 0)
		}
	}
	return out
}

// Pagination moves through numbered pages.
func Pagination(ctx context.Context, o PaginationOpts) h.Node {
	if ds.Dev {
		warn("Pagination", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "pages")
	page := signal(o.Page, 1)
	total := func(t *rx.Track) int {
		if o.PagesFn != nil {
			return max(1, o.PagesFn(t))
		}
		return max(1, o.Pages)
	}
	current := func(t *rx.Track) int { return min(max(page.Get(t), 1), total(t)) }
	if o.SyncBounds {
		rx.WatchSync(ctx, func(t *rx.Track) {
			value, count := page.Get(t), total(t)
			bounded := min(max(value, 1), count)
			if bounded != value {
				page.Set(bounded)
			}
		})
	}
	siblings, boundaries := o.Siblings, o.Boundaries
	if siblings <= 0 {
		siblings = 1
	}
	if boundaries <= 0 {
		boundaries = 1
	}
	goTo := func(n int) {
		n = min(max(n, 1), total(rx.Untracked()))
		if n == current(rx.Untracked()) {
			return
		}
		page.Set(n)
		if o.OnChange != nil {
			o.OnChange(n)
		}
	}
	step := func(key, icon string, target func() int, off func(t *rx.Track) bool) h.Node {
		disabled := func(t *rx.Track) bool { return o.IsDisabled(t) || off(t) }
		return h.Li(kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: disabled},
			Variant: kit.Ghost, IconOnly: true, Icon: icon, Label: kit.Msg(key), OnClick: func() { goTo(target()) }}))
	}
	atStart := func(t *rx.Track) bool { return current(t) <= 1 }
	atEnd := func(t *rx.Track) bool { return current(t) >= total(t) }
	prev, next, first, last := "\u2039", "\u203a", "\u00ab", "\u00bb"
	if rtl(ctx) {
		prev, next, first, last = next, prev, last, first
	}

	list := []h.Item{pageList.Sheet()}
	if o.FirstLast {
		list = append(list, step("wg.first", first, func() int { return 1 }, atStart))
	}
	if !o.NoPrevNext {
		list = append(list, step("wg.prev", prev, func() int { return current(rx.Untracked()) - 1 }, atStart))
	}
	if o.Jump {
		raw := rx.New("")
		jump := func() {
			value, err := strconv.Atoi(raw.Peek())
			if err != nil || value < 1 || value > total(rx.Untracked()) {
				return
			}
			goTo(value)
		}
		label := o.JumpLabel
		if label.Zero() {
			label = kit.Msg("wg.pagejump")
		}
		list = append(list, h.Li(pageJump.Sheet(), kit.NumberField(ctx, kit.NumberFieldOpts{
			Common: kit.Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled}, Label: label, RawValue: raw,
			OnChange: func(value float64) {
				if math.Trunc(value) == value && value >= 1 && value <= float64(total(rx.Untracked())) {
					goTo(int(value))
				}
			},
		}), kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled}, Variant: kit.Ghost, Label: kit.Msg("wg.go"), OnClick: jump})))
	}
	if o.Compact {
		locale := i18n.Locale(ctx)
		list = append(list, h.Li(pageNow.Sheet(), feedback.Change(o.Common, current, "fade"), h.Aria("live", "polite"), h.Text(func(t *rx.Track) string {
			locale(t)
			return kit.Msg("wg.pageof", i18n.Str("page", strconv.Itoa(current(t))), i18n.Str("pages", strconv.Itoa(total(t)))).Resolve(ctx)
		})))
	} else {
		// Keys are the page numbers; each gap gets its own negative key.
		list = append(list, h.ForSlice(func(t *rx.Track) []int {
			nums := pageNumbers(current(t), total(t), siblings, boundaries)
			for i, n := range nums {
				if n == 0 {
					nums[i] = -i
				}
			}
			return nums
		}, func(n int) int { return n }, func(a, b int) bool { return a == b },
			func(ctx context.Context, row rx.Read[int], _ rx.Read[int]) h.Node {
				n := row.Peek()
				if n < 0 {
					return h.Li(pageGap.Sheet(), h.Aria("hidden", "true"), o.SizeAttr(), h.T("\u2026"))
				}
				here := func(t *rx.Track) bool { return current(t) == n }
				return h.Li(kit.Button(ctx, kit.ButtonOpts{
					Common: kit.Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled,
						AriaLabel: kit.Msg("wg.page", i18n.Str("n", strconv.Itoa(n))),
						Attrs: []h.Item{feedback.Enter(o.Common, here, "scale"), h.BindAttr("aria-current", func(t *rx.Track) string {
							if here(t) {
								return "page"
							}
							return ""
						})}},
					Variant: kit.Ghost, Pressed: here, Label: kit.Lit(strconv.Itoa(n)), OnClick: func() { goTo(n) },
				}))
			}))
	}
	if !o.NoPrevNext {
		list = append(list, step("wg.next", next, func() int { return current(rx.Untracked()) + 1 }, atEnd))
	}
	if o.FirstLast {
		list = append(list, step("wg.last", last, func() int { return total(rx.Untracked()) }, atEnd))
	}
	name := o.Label
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
	}
	if name.Zero() {
		name = kit.Msg("wg.pagination")
	}
	nav := append(o.MotionItems(), root.Sheet(), h.ID(id), o.SizeAttr(), name.Attr(ctx, "aria-label"))
	nav = append(nav, o.Attrs...)
	nav = append(nav, h.Ul(list...), hint(ctx, o.Common, id))
	return o.Themed(h.Nav(nav...), true)
}

var pageJump = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: inline-flex; align-items: end; gap: var(--fw-space-2xs); min-width: 0"),
		css.AttrSel(`input`, css.Decls("width: var(--fw-size-chip-input); max-width: 100%")))
}}
