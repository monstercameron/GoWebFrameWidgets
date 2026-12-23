package widgets

import (
	"context"
	"slices"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// railKey tells the entries of a list apart by ID. The entries that share an ID,
// or have none, are told apart by their place among each other, so data with a
// mistake in it is still drawn; development builds warn about it.
type railKey struct {
	id  string
	nth int
}

// railRow is a group or an item with its key.
type railRow[T any] struct {
	key railKey
	v   T
}

func railRows[T any](list []T, id func(T) string) []railRow[T] {
	rows, seen := make([]railRow[T], len(list)), make(map[string]int, len(list))
	for i, v := range list {
		k := id(v)
		rows[i] = railRow[T]{railKey{k, seen[k]}, v}
		seen[k]++
	}
	return rows
}

func railRowKey[T any](r railRow[T]) railKey { return r.key }

// railElement is what an item cannot change in place: a new address or a new
// state of Disabled needs another element.
type railElement struct {
	href     string
	disabled bool
}

// liveGroups draws the groups of GroupsFn and keeps up with them.
func (r *rail) liveGroups(ctx context.Context) h.Node {
	r.links = map[string]*h.ElRef{}
	return h.ForSlice(func(t *rx.Track) []railRow[NavGroup] {
		groups := r.o.GroupsFn(t)
		// The rows change once this returns, so it is the last moment at which
		// the focus is where the user left it.
		r.keepFocus(ctx, groups)
		rows := railRows(groups, func(g NavGroup) string { return g.ID })
		return slices.DeleteFunc(rows, func(g railRow[NavGroup]) bool { return len(g.v.Items) == 0 })
	}, railRowKey[NavGroup], sameItem[railRow[NavGroup]], r.liveGroup)
}

func (r *rail) liveGroup(ctx context.Context, group rx.Read[railRow[NavGroup]], pos rx.Read[int]) h.Node {
	titled := func(t *rx.Track) bool { return !group.Get(t).v.Label.Zero() }
	collapsible := func(t *rx.Track) bool { return titled(t) && group.Get(t).v.Collapsible }
	initial := group.Peek().v
	open := signal(initial.Open, true)
	openFor := func(t *rx.Track) *rx.Signal[bool] {
		if s := group.Get(t).v.Open; s != nil {
			return s
		}
		return open
	}
	hasCurrent := func(t *rx.Track) bool {
		return r.groupHasCurrent(ctx, -1, group.Get(t).v, t)
	}
	if initial.Collapsible && hasCurrent(rx.Untracked()) && !open.Peek() {
		open.Set(true)
	}
	rx.WatchSync(ctx, func(t *rx.Track) {
		g := group.Get(t).v
		if g.Collapsible && hasCurrent(t) {
			s := openFor(t)
			if !s.Peek() {
				s.Set(true)
			}
		}
	})
	hid := func(t *rx.Track) string {
		if !titled(t) {
			return ""
		}
		return r.id + "-g" + strconv.Itoa(pos.Get(t))
	}
	lid := func(t *rx.Track) string {
		if !collapsible(t) {
			return ""
		}
		return hid(t) + "-list"
	}
	return h.Div(colTight.Sheet(),
		h.If(func(t *rx.Track) bool { return titled(t) && !collapsible(t) }, func(ctx context.Context) h.Node {
			return h.P(railHead.Sheet(), h.BindAttr("id", hid), css.When(r.collapsed.Get, ds.SrOnly),
				h.Text(func(t *rx.Track) string { return group.Get(t).v.Label.Getter(ctx)(t) }))
		}),
		h.If(collapsible, func(ctx context.Context) h.Node {
			expanded := func(t *rx.Track) bool { return openFor(t).Get(t) }
			return h.Button(railHeadBtn.Sheet(), h.Type("button"), h.BindAttr("id", hid),
				h.BindAttr("aria-controls", lid), h.BindAttr("aria-expanded", flag(expanded)),
				css.When(r.collapsed.Get, ds.SrOnly),
				h.Click(func() {
					s := openFor(rx.Untracked())
					s.Set(!s.Peek())
				}),
				h.Span(h.Text(func(t *rx.Track) string { return group.Get(t).v.Label.Getter(ctx)(t) })),
				chevron(expanded))
		}),
		h.Ul(railGroup.Sheet(), h.BindAttr("id", lid), h.BindAttr("aria-labelledby", hid),
			h.HiddenIf(func(t *rx.Track) bool { return collapsible(t) && !openFor(t).Get(t) }),
			h.ForSlice(func(t *rx.Track) []railRow[NavItem] {
				return railRows(group.Get(t).v.Items, func(it NavItem) string { return it.ID })
			}, railRowKey[NavItem], sameItem[railRow[NavItem]], func(_ context.Context, row rx.Read[railRow[NavItem]], _ rx.Read[int]) h.Node {
				return h.Li(r.liveItem(row))
			})))
}

// liveItem draws an item, and draws it again only when it needs another element.
func (r *rail) liveItem(row rx.Read[railRow[NavItem]]) h.Node {
	return h.ForSlice(func(t *rx.Track) []railElement {
		it := row.Get(t).v
		return []railElement{{it.Href, it.Disabled}}
	}, func(e railElement) railElement { return e }, func(a, b railElement) bool { return a == b },
		func(ctx context.Context, _ rx.Read[railElement], _ rx.Read[int]) h.Node {
			live := rx.NewMemoEqual(ctx, sameItem[NavItem], func(t *rx.Track) NavItem { return row.Get(t).v })
			id := live.Peek().ID
			return r.item(ctx, live.Peek(), live, func(p railPlace) bool { return id != "" && p.id == id })
		})
}

// keepFocus gives the focus back once the rail has changed to groups. A browser
// drops the focus of an element that it moves, and an item that changes groups or
// address is drawn as a new element.
func (r *rail) keepFocus(ctx context.Context, groups []NavGroup) {
	if ds.Dev {
		for _, p := range r.o.groupProblems("GroupsFn", groups) {
			ds.Warn("widgets.NavRail: " + p + ".")
		}
	}
	before := r.shown
	r.shown = nil
	enabled := map[string]bool{}
	for _, g := range groups {
		for _, it := range g.Items {
			r.shown = append(r.shown, it.ID)
			enabled[it.ID] = !it.Disabled
		}
	}
	for id := range r.links {
		if !enabled[id] {
			delete(r.links, id)
		}
	}
	held := r.root.Find("[data-nav-item]:focus")
	if held == nil {
		return
	}
	id := held.Data("nav-item")
	rx.AfterCommit(ctx, func() {
		if link := r.links[railHeir(before, id, enabled)]; link != nil && focusLost() {
			focusInPlace(link)
		}
	})
}

// railHeir is the item that has the focus after a change: held if it can still
// have it, or else the nearest item after it, or before it, that can.
func railHeir(before []string, held string, enabled map[string]bool) string {
	if enabled[held] {
		return held
	}
	at := slices.Index(before, held)
	for i := at + 1; i < len(before); i++ {
		if enabled[before[i]] {
			return before[i]
		}
	}
	for i := at - 1; i >= 0; i-- {
		if enabled[before[i]] {
			return before[i]
		}
	}
	return ""
}
