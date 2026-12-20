package widgets

import (
	"context"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/virtual"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// VirtualListOpts configures a single-selection VirtualList.
type VirtualListOpts struct {
	kit.Common
	Label      kit.Text                        // accessible name, unless AriaLabel is set
	Items      *rx.KeyedList[string, ListItem] // key by ListItem.ID, unique and non-empty
	Rows       int                             // visible rows, default 6
	Overscan   int                             // extra rows on each side, default 3
	Layout     RowLayout                       // single line or two lines, defaults to single
	Selected   *rx.Signal[string]              // selected ID, kept internally when nil
	Ref        *VirtualListRef                 // exposes programmatic scrolling
	Empty      kit.Text
	OnSelect   func(id string) // the user changed the selection
	OnActivate func(id string) // Enter or double click
}

// RowLayout selects the fixed height and text arrangement of virtual rows.
type RowLayout string

const (
	// RowSingle keeps all text on one line, preserving the original layout.
	RowSingle RowLayout = "single"
	// RowTwoLine gives the primary and secondary text separate lines.
	RowTwoLine RowLayout = "two-line"
)

// ScrollAlign selects how ScrollToID places an item in the viewport.
type ScrollAlign string

const (
	// ScrollNearest moves only when the item is outside the viewport.
	ScrollNearest ScrollAlign = "nearest"
	// ScrollStart places the item at the start edge of the viewport.
	ScrollStart ScrollAlign = "start"
	// ScrollCenter places the item in the center of the viewport.
	ScrollCenter ScrollAlign = "center"
)

// VirtualListRef provides programmatic access to a rendered VirtualList.
type VirtualListRef struct{ list *virtualList }

// ScrollToID scrolls an existing item into view without changing selection.
// It returns false when the list is not mounted or the ID is absent.
func (r *VirtualListRef) ScrollToID(id string, align ScrollAlign) bool {
	if r == nil || r.list == nil || id == "" {
		return false
	}
	v := r.list
	i := v.Items.IndexOf(rx.Untracked(), id)
	if i < 0 {
		return false
	}
	rows := v.Rows
	if rows < 1 {
		rows = virtualRows
	}
	itemTop := float64(i) * v.height
	itemBottom := itemTop + v.height
	viewTop := v.top.Peek()
	viewHeight := float64(rows) * v.height
	viewBottom := viewTop + viewHeight
	next := viewTop
	switch align {
	case ScrollStart:
		next = itemTop
	case ScrollCenter:
		next = itemTop - (viewHeight-v.height)/2
	case ScrollNearest, "":
		if itemTop < viewTop {
			next = itemTop
		} else if itemBottom > viewBottom {
			next = itemBottom - viewHeight
		}
	default:
		return false
	}
	maxTop := float64(max(0, v.Items.PeekLen()-rows)) * v.height
	next = min(max(0, next), maxTop)
	v.top.Set(next)
	block := "nearest"
	if align == ScrollStart {
		block = "start"
	}
	if align == ScrollCenter {
		block = "center"
	}
	rx.AfterCommit(v.ctx, func() {
		v.box.Find("#" + v.optionID(id)).ScrollIntoView(h.ScrollOpts{Block: block, Inline: "nearest"})
	})
	return true
}

const (
	virtualRows     = 6
	virtualOverscan = 3
)

var (
	virtualBox = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("position: relative; overflow-y: auto; overflow-x: hidden; overflow-anchor: none; box-sizing: content-box; min-width: 0; height: var(--w-height); border: var(--fw-line-default); border-radius: var(--fw-radius-md); color: var(--fw-fg); background: var(--fw-surface); font-size: var(--c-text); font-variant-numeric: tabular-nums"),
			ds.FocusRing)
	}}
	virtualSpace = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: relative; height: var(--w-total)"))
	}}
	virtualWindow = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: absolute; inset-inline: 0; top: var(--w-offset)"))
	}}
	virtualOption = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("box-sizing: border-box; display: flex; align-items: center; gap: var(--fw-space-xs); padding-inline: var(--fw-space-sm); border-block-end: var(--fw-line-subtle); white-space: nowrap; overflow: hidden; cursor: pointer"),
			css.AttrSel(`[data-row-layout="two-line"]`, css.Decls("align-items: center; white-space: normal")),
			motion(css.Transition("var(--fw-transition-fill), var(--fw-transition-shadow)")),
			pointerHover(css.Decls("background: var(--fw-subtle-hover)")),
			css.Active(css.Decls("box-shadow: var(--fw-shadow-inset)")),
			css.AttrSel(`[aria-selected="true"]`, css.Decls("background: var(--fw-accent-tint); font-weight: var(--fw-weight-semibold)")),
			css.AttrSel(`[data-active="true"]`, css.Decls("outline: var(--fw-line-focus); outline-offset: calc(-1 * var(--fw-focus-width))")),
			css.AttrSel(`[aria-disabled="true"]`, css.Decls(disabledLook+"; background: none; box-shadow: none")))
	}}
	virtualLabel = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("min-width: 0; overflow: hidden; text-overflow: ellipsis"))
	}}
	virtualDetail = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("min-width: 0; overflow: hidden; text-overflow: ellipsis; font-size: var(--fw-text-sm); color: var(--fw-muted)"))
	}}
	virtualTextStack = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex: 1; align-items: baseline; gap: var(--fw-space-xs); min-width: 0"),
			css.AttrSel(`[data-row-layout="two-line"]`, css.Decls("flex-direction: column; align-items: stretch; gap: 0")))
	}}
	virtualEmpty = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; align-items: center; min-height: 100%; padding-inline: var(--fw-space-sm); overflow-wrap: anywhere; color: var(--fw-muted)"))
	}}
)

type virtualList struct {
	VirtualListOpts
	ctx     context.Context
	id      string
	box     h.ElRef
	height  float64
	top     *rx.Signal[float64]
	cursor  *rx.Signal[string]
	focused *rx.Signal[bool]
	visible *rx.Memo[virtual.Range]
	active  *rx.Memo[string]
}

// VirtualList presents a large keyed list in a fixed-height window. Layout
// chooses one- or two-line rows. Arrow keys, Home, End, Page Up, Page Down and a typed letter move
// focus. A click or Space selects. Enter and double click also activate.
// Use a unique, whitespace-free ID for each item, and key Items by that ID.
func VirtualList(ctx context.Context, o VirtualListOpts) h.Node {
	if ds.Dev {
		warn("VirtualList", o.Common, o.problems())
	}
	v := newVirtualList(ctx, o)
	return v.Themed(h.Div(colTight.Sheet(), v.viewport(ctx), hint(ctx, v.Common, v.id)), true)
}

func newVirtualList(ctx context.Context, o VirtualListOpts) *virtualList {
	if o.Items == nil {
		o.Items = rx.NewKeyedListEqual(nil, func(it ListItem) string { return it.ID }, nil)
	}
	if o.Rows <= 0 {
		o.Rows = virtualRows
	}
	if o.Overscan <= 0 {
		o.Overscan = virtualOverscan
	}
	if o.Layout != RowTwoLine {
		o.Layout = RowSingle
	}
	if o.Empty.Zero() {
		o.Empty = kit.Msg("wg.nodata")
	}
	if o.Label.Zero() {
		o.Label = kit.Msg("wg.select")
	}
	o.Selected = signal(o.Selected, "")
	v := &virtualList{
		VirtualListOpts: o, ctx: ctx, id: o.ElementID(ctx, "virtual"),
		height: ds.Pixels("--fw-touch-target"), top: rx.New(0.0),
		cursor: rx.New(""), focused: rx.New(false),
	}
	if o.Layout == RowTwoLine {
		v.height *= 2
	}
	if o.Ref != nil {
		o.Ref.list = v
		v.Ref = o.Ref
	} else {
		v.Ref = &VirtualListRef{list: v}
	}
	v.visible = rx.NewMemo(ctx, func(t *rx.Track) virtual.Range {
		return virtual.ComputeRange(v.top.Get(t), float64(o.Rows)*v.height, v.height, o.Items.Len(t), 0)
	})
	v.active = rx.NewMemo(ctx, v.activeID)
	// The browser clamps scrollTop as the collection shrinks. Match that
	// immediately so a quick refill cannot jump back to a stale offset.
	rx.WatchSync(ctx, func(t *rx.Track) {
		limit := float64(max(0, o.Items.Len(t)-o.Rows)) * v.height
		if v.top.Peek() > limit {
			v.top.Set(limit)
		}
	})
	return v
}

func (v *virtualList) viewport(ctx context.Context) h.Node {
	o := v.VirtualListOpts
	items := box(ctx, o.Common, v.id, virtualBox.Sheet())
	if o.AriaLabel.Zero() {
		items = append(items, o.Label.Attr(ctx, "aria-label"))
	}
	items = append(items, h.Ref(&v.box),
		h.BindAttr("role", func(t *rx.Track) string {
			if o.Items.Len(t) == 0 {
				return "group"
			}
			return "listbox"
		}),
		h.BindAttr("aria-disabled", flag(o.IsDisabled)),
		h.BindAttr("tabindex", func(t *rx.Track) string {
			if o.IsDisabled(t) || o.Items.Len(t) == 0 {
				return "-1"
			}
			return "0"
		}),
		h.BindAttr("aria-activedescendant", func(t *rx.Track) string {
			if key := v.active.Get(t); key != "" {
				return v.optionID(key)
			}
			return ""
		}),
		h.OnFocus(func(h.Event) { v.focused.Set(true) }),
		h.OnBlur(func(h.Event) { v.focused.Set(false) }),
		h.OnScroll(func(e h.Event) { v.top.Set(e.ScrollTop()) }, h.Passive()),
		h.OnKeyDown(func(e h.Event) { v.keyDown(ctx, e) }),
		css.BindPx("--w-height", func(t *rx.Track) float64 {
			return v.height * float64(max(1, min(o.Rows, o.Items.Len(t))))
		}),
		h.Attr("data-row-layout", string(o.Layout)),
		h.Div(virtualSpace.Sheet(), css.BindPx("--w-total", func(t *rx.Track) float64 { return v.visible.Get(t).TotalHeight }),
			h.Div(virtualWindow.Sheet(), css.BindPx("--w-offset", func(t *rx.Track) float64 {
				return float64(max(0, v.visible.Get(t).Start-o.Overscan)) * v.height
			}), h.ForSlice(v.keys, func(k string) string { return k }, func(a, b string) bool { return a == b }, v.row))),
		h.If(func(t *rx.Track) bool { return o.Items.Len(t) == 0 }, func(ctx context.Context) h.Node {
			return h.Div(virtualEmpty.Sheet(), h.Role("status"), o.Empty.Node(ctx))
		}))
	return h.Div(items...)
}

// keys reads only the window. The pinned virtual.List snapshots every row
// before slicing, even on scroll. Content changes bind directly to each key.
func (v *virtualList) keys(t *rx.Track) []string {
	v.Items.OrderVersion(t)
	r := v.visible.Get(t)
	start := max(0, r.Start-v.Overscan)
	n := v.Items.Len(t)
	end := r.End + min(v.Overscan, n-r.End)
	keys := make([]string, 0, max(0, end-start))
	for i := start; i < end; i++ {
		if it, ok := v.Items.PeekAt(i); ok {
			keys = append(keys, it.ID)
		}
	}
	return keys
}

func (v *virtualList) optionID(key string) string { return v.id + "-option-" + key }

// activeID keeps the listbox focus on a mounted, enabled option, including
// after a wheel scroll, removal or reordering. Selection survives scrolling.
func (v *virtualList) activeID(t *rx.Track) string {
	if v.IsDisabled(t) {
		return ""
	}
	v.Items.OrderVersion(t)
	r := v.visible.Get(t)
	for _, key := range [...]string{v.cursor.Get(t), v.Selected.Get(t)} {
		if i := v.Items.IndexOf(t, key); key != "" && i >= r.Start && i < r.End {
			if it, ok := v.Items.Get(t, key); ok && !it.Disabled {
				return key
			}
		}
	}
	for i := r.Start; i < r.End; i++ {
		if it, ok := v.Items.At(t, i); ok && !it.Disabled {
			return it.ID
		}
	}
	return ""
}

func (v *virtualList) row(ctx context.Context, key rx.Read[string], _ rx.Read[int]) h.Node {
	id := key.Peek()
	item := func(t *rx.Track) ListItem {
		it, _ := v.Items.Get(t, id)
		return it
	}
	return h.Div(virtualOption.Sheet(), css.Height(css.Px(v.height)), h.Attr("data-row-layout", string(v.Layout)), h.Role("option"), h.ID(v.optionID(id)),
		h.BindAttr("aria-setsize", func(t *rx.Track) string { return strconv.Itoa(v.Items.Len(t)) }),
		h.BindAttr("aria-posinset", func(t *rx.Track) string { return strconv.Itoa(v.Items.IndexOf(t, id) + 1) }),
		h.BindAttr("aria-selected", flag(func(t *rx.Track) bool { return v.Selected.Get(t) == id })),
		h.BindAttr("aria-disabled", flag(func(t *rx.Track) bool { return v.IsDisabled(t) || item(t).Disabled })),
		h.BindAttr("data-active", flag(func(t *rx.Track) bool { return v.focused.Get(t) && v.active.Get(t) == id })),
		h.On("click", func(h.Event) { v.choose(id, false) }),
		h.On("dblclick", func(h.Event) { v.choose(id, true) }),
		h.Span(listTick.Sheet(), h.Aria("hidden", "true"), h.Text(func(t *rx.Track) string {
			if v.Selected.Get(t) == id {
				return "\u2713"
			}
			return item(t).Icon
		})),
		h.Div(virtualTextStack.Sheet(), h.Attr("data-row-layout", string(v.Layout)),
			h.Span(virtualLabel.Sheet(), h.Text(func(t *rx.Track) string { return item(t).Label.Getter(ctx)(t) })),
			h.Span(virtualDetail.Sheet(), h.Text(func(t *rx.Track) string { return item(t).Text.Getter(ctx)(t) }))),
		h.Span(virtualDetail.Sheet(), h.Text(func(t *rx.Track) string { return item(t).Meta.Getter(ctx)(t) })))
}

func (v *virtualList) choose(id string, activate bool) {
	it, ok := v.Items.Peek(id)
	if id == "" || !ok || it.Disabled || v.IsDisabled(rx.Untracked()) {
		return
	}
	v.cursor.Set(id)
	if v.Selected.Peek() != id {
		v.Selected.Set(id)
		if v.OnSelect != nil {
			v.OnSelect(id)
		}
	}
	if activate && v.OnActivate != nil {
		v.OnActivate(id)
	}
}

func (v *virtualList) keyDown(ctx context.Context, e h.Event) {
	if v.IsDisabled(rx.Untracked()) || e.IsComposing() || e.CtrlKey() || e.MetaKey() || e.AltKey() {
		return
	}
	n := v.Items.PeekLen()
	if n == 0 {
		return
	}
	current := v.active.Peek()
	at := v.Items.IndexOf(rx.Untracked(), current)
	if at < 0 {
		at = v.visible.Peek().Start
	}
	var start int
	step := 1
	key := e.Key()
	switch key {
	case " ", "Spacebar", "Enter":
		e.PreventDefault()
		v.choose(current, key == "Enter")
		return
	case "Home":
		start = 0
	case "End":
		start, step = n-1, -1
	case "ArrowDown":
		start = at + 1
	case "ArrowUp":
		start, step = at-1, -1
	case "PageDown":
		start = at + min(v.Rows, n-1-at)
	case "PageUp":
		start, step = max(0, at-v.Rows), -1
	default:
		if utf8.RuneCountInString(key) != 1 {
			return
		}
		prefix := strings.ToLower(key)
		for i := 0; i < n; i++ {
			idx := (at + 1 + i) % n
			it, ok := v.Items.PeekAt(idx)
			if ok && !it.Disabled && strings.HasPrefix(strings.ToLower(it.Label.Resolve(ctx)), prefix) {
				e.PreventDefault()
				v.move(ctx, idx, it.ID)
				return
			}
		}
		return
	}
	e.PreventDefault()
	for i := start; i >= 0 && i < n; i += step {
		if it, ok := v.Items.PeekAt(i); ok && !it.Disabled {
			v.move(ctx, i, it.ID)
			return
		}
	}
}

func (v *virtualList) move(ctx context.Context, i int, id string) {
	v.cursor.Set(id)
	// Materialize the target before asking the browser to reveal it. Focus
	// remains on the listbox even when the old row leaves the window.
	top := v.top.Peek()
	next := min(max(top, float64(i+1-v.Rows)*v.height), float64(i)*v.height)
	if top == next {
		return
	}
	v.top.Set(next)
	rx.AfterCommit(ctx, func() {
		v.box.Find(`[aria-posinset="` + strconv.Itoa(i+1) + `"]`).ScrollIntoView(h.ScrollOpts{Block: "nearest", Inline: "nearest"})
	})
}
