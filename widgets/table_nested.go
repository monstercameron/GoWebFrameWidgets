package widgets

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/virtual"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// Rows below rows. The table stays a plain table and each parent row has a
// button with aria-expanded, instead of role="treegrid": the links, menus and
// buttons in the cells keep their place in the tab order and their own keys,
// table reading commands keep working, and touch screen readers, which do not
// support treegrid, meet nothing but buttons. A table row may not carry
// aria-level, so a nested row says which row it is in.

var (
	// The data-level rules repeat on purpose: the depth is a number for calc(),
	// and a level past the last one keeps its indent so a phone has room left.
	nestLevels = []css.Rule{
		css.AttrSel(`[data-level="0"]`, css.Decls("--w-depth: 0")), css.AttrSel(`[data-level="1"]`, css.Decls("--w-depth: 1")),
		css.AttrSel(`[data-level="2"]`, css.Decls("--w-depth: 2")), css.AttrSel(`[data-level="3"]`, css.Decls("--w-depth: 3")),
		css.AttrSel(`[data-level="4"]`, css.Decls("--w-depth: 4")), css.AttrSel(`[data-level="5"]`, css.Decls("--w-depth: 5")),
	}
	nestRow = ds.Lazy{Build: func() css.Sheet {
		return css.Style(append(slices.Clone(nestLevels),
			css.Decls("--w-mark: var(--fw-space-lg); --w-indent: calc(var(--w-depth) * var(--fw-space-lg))"),
			css.Media(ds.Coarse, css.Decls("--w-mark: var(--fw-touch-target)")),
			// A stacked row is indented as a whole, and its values line up
			// under the name rather than under the button. The checkbox shares
			// the line of the name.
			css.Media(ds.BelowMD, css.AttrSel(`[data-stack="true"]`, css.Decls("display: grid; grid-template-columns: minmax(0, 1fr) auto; --w-indent: 0rem; padding-inline-start: calc(var(--w-depth) * var(--fw-space-md))"))))...)
	}}
	nestTd = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Media(ds.BelowMD, css.AttrSel(`[data-nest="name"]`, css.Decls("grid-area: 1 / 1; justify-content: flex-start; text-align: start"), css.Before(css.Decls("content: none")))),
			css.Media(ds.BelowMD, css.AttrSel(`[data-nest="select"]`, css.Decls("grid-area: 1 / 2; align-items: center"))),
			css.Media(ds.BelowMD, css.AttrSel(`[data-plain="true"]`, css.Decls("font-weight: var(--fw-weight-semibold)"))),
			css.Media(ds.BelowMD, css.AttrSel(`[data-nest="value"]`, css.Decls("grid-column: 1 / -1; padding-inline-start: calc(var(--fw-space-sm) + var(--w-mark) + var(--fw-space-2xs))"))))
	}}
	nestCell = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; align-items: center; gap: var(--fw-space-2xs); min-width: 0; padding-inline-start: var(--w-indent)"))
	}}
	nestMark = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: none; width: var(--w-mark)"))
	}}
	nestToggle = ds.Lazy{Build: func() css.Sheet {
		return plainButton(css.Decls("display: inline-flex; align-items: center; justify-content: center; min-height: var(--fw-space-lg); padding: 0; border-radius: var(--fw-radius-sm)"),
			pointerHover(css.Decls("background: var(--fw-subtle-hover); color: var(--fw-blue)")),
			// A windowed row has a fixed height that the touch target may not swell.
			css.AttrSel(`[data-windowed="true"]`, css.Decls("min-height: 0; height: calc(var(--w-row-height) - var(--fw-border-width))")))
	}}
	nestBody = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("min-width: 0; overflow-wrap: break-word"),
			css.AttrSel(`[data-windowed="true"]`, css.Decls("overflow: hidden; text-overflow: ellipsis")))
	}}
)

// nestDepths is the number of levels that get an indent of their own.
const nestDepths = 6

// tableNesting is the place of a row among rows below rows.
type tableNesting struct {
	level int    // 0 for a top-level row
	rows  int    // the rows below it that the filters keep
	in    string // the name of the row above
	path  string // the keys above it
}

func sameNesting(a, b *tableNesting) bool {
	return a == b || a != nil && b != nil && *a == *b
}

type tableNode[T any] struct {
	tableRecord[T]
	children []*tableNode[T]
}

// nestedRead follows one row below a keyed row through the edits of that row.
type nestedRead[T any] struct {
	up   rx.Read[T]
	rows func(T) []T
	key  func(T) string
	id   string
	last T // what a row that has just gone still shows until it leaves the page
}

func (r *nestedRead[T]) find(up T) T {
	for _, v := range r.rows(up) {
		if r.key(v) == r.id {
			r.last = v
			break
		}
	}
	return r.last
}

func (r *nestedRead[T]) Get(t *rx.Track) T { return r.find(r.up.Get(t)) }

func (r *nestedRead[T]) Peek() T { return r.find(r.up.Peek()) }

// nestFilter is the search and the column filters in use; nil when there are none.
type nestFilter[T any] struct {
	query  string
	facets []func(T) bool
}

// nestView is the hierarchy after filtering and sorting.
type nestView[T any] struct {
	filter *nestFilter[T]
	roots  []*tableNode[T]
	open   map[string]bool // rows that must be open to show a match
	rows   int
}

// nestClosed holds the rows closed by hand while a filter keeps them open. It
// belongs to that filter and is void under the next one.
type nestClosed struct {
	by   any
	keys map[string]bool
}

type nestLines[T any] struct {
	rows   []tableRecord[T]
	starts []int // where each top-level row begins, and the end
}

// tableNest is the state DataTable adds to its table when it has SubRows.
type tableNest[T any] struct {
	columns  []Column[T]
	column   int // the column that holds the buttons and the indent
	key      func(T) string
	sub      func(T) []T
	expanded *rx.Signal[[]string]
	onToggle func(string, bool)
	all      *rx.Memo[*nestView[T]]
	seen     *rx.Memo[*nestView[T]]
	opened   *rx.Memo[map[string]bool]
	closed   *rx.Signal[nestClosed]
}

func newTableNest[T any](ctx context.Context, o DataTableOpts[T], rows *rx.Signal[[]T], records rx.Getter[[]tableRecord[T]]) *tableNest[T] {
	n := &tableNest[T]{columns: o.Columns, key: o.Key, sub: o.SubRows, expanded: sliceSignal(o.ExpandedIDs), onToggle: o.OnToggle, closed: rx.NewEqual(nestClosed{}, nil)}
	if n.key == nil {
		n.key = tableKey(o.Columns)
	}
	n.column = max(0, slices.IndexFunc(o.Columns, func(c Column[T]) bool { return c.RowHeader }))
	n.all = rx.NewMemoEqual(ctx, nil, func(t *rx.Track) *nestView[T] {
		var top []tableRecord[T]
		if records != nil {
			top = slices.Clone(records(t))
			for i := range top {
				top[i].value = top[i].read.Get(t)
			}
		} else {
			snapshot := &tableSnapshot[T]{rows: rows.Get(t)}
			top = make([]tableRecord[T], len(snapshot.rows))
			for i, row := range snapshot.rows {
				top[i] = tableRecord[T]{key: n.key(row), value: row, source: snapshot}
			}
		}
		return n.build(top)
	})
	n.opened = rx.NewMemoEqual(ctx, nil, func(t *rx.Track) map[string]bool {
		keys := n.expanded.Get(t)
		set := make(map[string]bool, len(keys))
		for _, k := range keys {
			set[k] = true
		}
		return set
	})
	return n
}

// build reads the rows below each top-level row. A key is used once: a second
// row with it is left out, which also ends a row that contains itself.
func (n *tableNest[T]) build(top []tableRecord[T]) *nestView[T] {
	out := &nestView[T]{roots: make([]*tableNode[T], 0, len(top))}
	seen := make(map[string]bool, len(top))
	for _, r := range top {
		if seen[r.key] {
			continue
		}
		seen[r.key] = true
		r.nest = &tableNesting{}
		out.roots = append(out.roots, &tableNode[T]{tableRecord: r})
	}
	var grow func(up *tableNode[T])
	grow = func(up *tableNode[T]) {
		out.rows++
		values := n.sub(up.value)
		if len(values) == 0 {
			return
		}
		name, path := n.name(up.value), up.nest.path+"\x00"+up.key
		for _, v := range values {
			k := n.key(v)
			if seen[k] {
				continue
			}
			seen[k] = true
			r := tableRecord[T]{key: k, value: v, source: up.source, nest: &tableNesting{level: up.nest.level + 1, in: name, path: path}}
			if up.read != nil {
				r.read = &nestedRead[T]{up: up.read, rows: n.sub, key: n.key, id: k, last: v}
			}
			up.children = append(up.children, &tableNode[T]{tableRecord: r})
		}
		up.nest.rows = len(up.children)
		for _, child := range up.children {
			grow(child)
		}
	}
	for _, root := range out.roots {
		grow(root)
	}
	return out
}

// name is what a row is called in the labels of its controls.
func (n *tableNest[T]) name(row T) string {
	if n.column < len(n.columns) && n.columns[n.column].Value != nil {
		return n.columns[n.column].Value(row)
	}
	for _, c := range n.columns {
		if c.Value != nil {
			return c.Value(row)
		}
	}
	return n.key(row)
}

// each visits every row at every level.
func (v *nestView[T]) each(visit func(tableRecord[T])) {
	var walk func([]*tableNode[T])
	walk = func(nodes []*tableNode[T]) {
		for _, node := range nodes {
			visit(node.tableRecord)
			walk(node.children)
		}
	}
	walk(v.roots)
}

// filter keeps the rows that match and the rows above them. A row whose own
// text is searched for keeps the rows below it too, since they are in what was
// asked for; the column filters hold for each row by itself.
func (n *tableNest[T]) filter(v *nestView[T], f *nestFilter[T]) *nestView[T] {
	if f == nil {
		return v
	}
	out := &nestView[T]{filter: f, open: make(map[string]bool)}
	hasText := func(row T) bool {
		return f.query == "" || slices.ContainsFunc(n.columns, func(c Column[T]) bool {
			return c.Value != nil && strings.Contains(strings.ToLower(c.Value(row)), f.query)
		})
	}
	var prune func(nodes []*tableNode[T], within bool) ([]*tableNode[T], bool)
	prune = func(nodes []*tableNode[T], within bool) (kept []*tableNode[T], show bool) {
		for _, node := range nodes {
			text := hasText(node.value)
			pass := !slices.ContainsFunc(f.facets, func(keep func(T) bool) bool { return !keep(node.value) })
			children, showBelow := prune(node.children, within || f.query != "" && text)
			self := pass && (text || within)
			if !self && len(children) == 0 {
				continue
			}
			if len(children) > 0 && (showBelow || !self) {
				out.open[node.key] = true
				show = true
			}
			show = show || pass && text
			copied := &tableNode[T]{tableRecord: node.tableRecord, children: children}
			nest := *node.nest
			nest.rows = len(children)
			copied.nest = &nest
			kept = append(kept, copied)
			out.rows++
		}
		return kept, show
	}
	out.roots, _ = prune(v.roots, false)
	return out
}

// sorted orders the rows of each parent among themselves.
func (v *nestView[T]) sorted(compare func(a, b T) int) *nestView[T] {
	if compare == nil {
		return v
	}
	var sort func([]*tableNode[T]) []*tableNode[T]
	sort = func(nodes []*tableNode[T]) []*tableNode[T] {
		out := make([]*tableNode[T], len(nodes))
		for i, node := range nodes {
			out[i] = &tableNode[T]{tableRecord: node.tableRecord, children: sort(node.children)}
		}
		slices.SortStableFunc(out, func(a, b *tableNode[T]) int { return compare(a.value, b.value) })
		return out
	}
	next := *v
	next.roots = sort(v.roots)
	return &next
}

// open reports whether the rows below key are shown.
func (n *tableNest[T]) open(t *rx.Track, key string) bool {
	if v := n.seen.Get(t); v.open[key] {
		c := n.closed.Get(t)
		return c.by != any(v.filter) || !c.keys[key]
	}
	return n.opened.Get(t)[key]
}

// toggle opens or closes a row. A row that a filter holds open is only closed
// for that filter: what the person opened by hand comes back with the full list.
func (n *tableNest[T]) toggle(key string) {
	if v := n.seen.Peek(); v.open[key] {
		keys := map[string]bool{}
		if c := n.closed.Peek(); c.by == any(v.filter) {
			for k := range c.keys {
				keys[k] = true
			}
		}
		if keys[key] {
			delete(keys, key)
		} else {
			keys[key] = true
		}
		n.closed.Set(nestClosed{by: v.filter, keys: keys})
		return
	}
	now := slices.Clone(n.expanded.Peek())
	on := !slices.Contains(now, key)
	if on {
		now = append(now, key)
	} else {
		now = slices.DeleteFunc(now, func(k string) bool { return k == key })
	}
	n.expanded.Set(now)
	if n.onToggle != nil {
		n.onToggle(key, on)
	}
}

// view filters, sorts, pages and flattens the hierarchy. A page holds
// PageSize top-level rows and whatever is open below them.
func (n *tableNest[T]) view(ctx context.Context, o TableOpts[T], facets []tableFacet[T], size *rx.Signal[string], order *virtual.TableSort) tableResult[T] {
	filter := rx.NewMemo(ctx, func(t *rx.Track) *nestFilter[T] {
		f := &nestFilter[T]{query: strings.ToLower(strings.TrimSpace(o.Query.Get(t)))}
		for _, facet := range facets {
			if want := facet.current.Get(t); want != "" {
				f.facets = append(f.facets, func(row T) bool { return facet.value(row) == want })
			}
		}
		if f.query == "" && len(f.facets) == 0 {
			return nil
		}
		return f
	})
	filtered := rx.NewMemo(ctx, func(t *rx.Track) *nestView[T] { return n.filter(n.all.Get(t), filter.Get(t)) })
	n.seen = rx.NewMemo(ctx, func(t *rx.Track) *nestView[T] {
		st := order.State(t)
		return filtered.Get(t).sorted(tableCompare(o.Columns, st.Column, st.Dir == virtual.SortDesc))
	})
	page := newTablePager(ctx, o, size, func(t *rx.Track) int { return len(n.seen.Get(t).roots) })
	lines := rx.NewMemo(ctx, func(t *rx.Track) *nestLines[T] {
		v := n.seen.Get(t)
		out := &nestLines[T]{starts: make([]int, 0, len(v.roots)+1)}
		var walk func(node *tableNode[T])
		walk = func(node *tableNode[T]) {
			out.rows = append(out.rows, node.tableRecord)
			if len(node.children) > 0 && n.open(t, node.key) {
				for _, child := range node.children {
					walk(child)
				}
			}
		}
		for _, root := range v.roots {
			out.starts = append(out.starts, len(out.rows))
			walk(root)
		}
		out.starts = append(out.starts, len(out.rows))
		return out
	})
	visible := rx.NewMemoEqual(ctx, nil, func(t *rx.Track) []tableRecord[T] {
		all := lines.Get(t)
		from, to := page.span(t, len(all.starts)-1)
		return all.rows[all.starts[from]:all.starts[to]]
	})
	offset := func(t *rx.Track) int {
		all := lines.Get(t)
		from, _ := page.span(t, len(all.starts)-1)
		return all.starts[from]
	}
	// A parent's figures usually include the rows below it, so a footer adds up
	// the top-level rows alone.
	top := func(t *rx.Track, from, to int) []T {
		out := make([]T, 0, to-from)
		for _, root := range n.seen.Get(t).roots[from:to] {
			out = append(out, root.value)
		}
		return out
	}
	footer := TableFooter[T]{Scope: o.TotalsScope}
	switch footer.Scope {
	case TotalsPage:
		footer.values = func(t *rx.Track) []T {
			from, to := page.span(t, len(n.seen.Get(t).roots))
			return top(t, from, to)
		}
	case TotalsMatched:
		footer.values = func(t *rx.Track) []T { return top(t, 0, len(n.seen.Get(t).roots)) }
	default:
		footer.Scope = TotalsAll
		footer.values = func(t *rx.Track) []T {
			roots := n.all.Get(t).roots
			out := make([]T, len(roots))
			for i, root := range roots {
				out[i] = root.value
			}
			return out
		}
	}
	return tableResult[T]{visible: visible.Get, count: func(t *rx.Track) int { return len(lines.Get(t).rows) }, offset: offset, nav: page.nav, footer: footer}
}

// nestSelect puts the checkbox of a stacked row on the line of its name.
func nestSelect(on bool) h.Item {
	if !on {
		return h.Fragment()
	}
	return h.Items(nestTd.Sheet(), h.Attr("data-nest", "select"))
}

// row marks a row with its depth.
func (n *tableNest[T]) row(item rx.Read[tableRecord[T]]) h.Item {
	return h.Items(nestRow.Sheet(), h.BindAttr("data-level", func(t *rx.Track) string {
		return strconv.Itoa(min(item.Get(t).nest.level, nestDepths-1))
	}))
}

// cell draws the name of a row behind its indent and, when it has rows below
// it, the button that shows them.
func (n *tableNest[T]) cell(ctx context.Context, o TableOpts[T], item rx.Read[tableRecord[T]], content ...h.Item) h.Node {
	k := item.Peek().key
	locale := i18n.Locale(ctx)
	windowed := h.Attr("data-windowed", strconv.FormatBool(o.WindowRows > 0))
	open := func(t *rx.Track) bool { return n.open(t, k) }
	mark := h.IfElse(func(t *rx.Track) bool { return item.Get(t).nest.rows > 0 }, func(ctx context.Context) h.Node {
		label := func(t *rx.Track) string {
			row := item.Get(t)
			return kit.Msg("wg.dt.sub", i18n.Str("row", n.name(tableRecordValue(row, t))), i18n.Str("n", strconv.Itoa(row.nest.rows))).Getter(ctx)(t)
		}
		return h.Button(nestToggle.Sheet(), nestMark.Sheet(), o.SizeAttr(), windowed, h.Type("button"), h.DisabledIf(o.Disabled),
			h.BindAttr("aria-expanded", flag(open)), h.BindAttr("aria-label", label),
			h.On("click", func(e h.Event) {
				e.StopPropagation() // the row may have a click of its own
				if !o.IsDisabled(rx.Untracked()) {
					n.toggle(k)
				}
			}),
			h.Span(treeMark.Sheet(), h.Aria("hidden", "true"), h.BindAttr("data-point", func(t *rx.Track) string {
				switch {
				case open(t):
					return "down"
				case i18n.Dir(locale(t)) == "rtl":
					return "left"
				}
				return "right"
			}), h.T("\u25be")))
	}, func(context.Context) h.Node { return h.Span(nestMark.Sheet()) })
	in := h.If(func(t *rx.Track) bool { return item.Get(t).nest.level > 0 }, func(ctx context.Context) h.Node {
		return h.Span(ds.SrOnly, h.Text(func(t *rx.Track) string {
			return kit.Msg("wg.dt.in", i18n.Str("row", item.Get(t).nest.in)).Getter(ctx)(t)
		}))
	})
	return h.Div(nestCell.Sheet(), mark, h.Div(append([]h.Item{nestBody.Sheet(), windowed}, content...)...), in)
}
