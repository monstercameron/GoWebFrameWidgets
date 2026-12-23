package widgets

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// NavItem is one destination in a NavRail.
type NavItem struct {
	ID    string // unique in the rail; with NavRailOpts.GroupsFn, what an item is kept by
	Label kit.Text
	Icon  string // a glyph, drawn as text; for a drawn icon use Leading with Icon
	Href  string // a path in this app, current while the router is exactly there, or a full URL
	// Command marks an entry that starts something instead of naming a place, such
	// as "New page" at "/pages?open=new". It is never the current one: pressing it
	// runs OnClick and OnSelect, and leaves NavRailOpts.Value as it was.
	Command bool
	// Within marks the item on pages that belong to it but have no item, such as
	// "/duplicates" for the item at "/transactions". It gets the path of the page.
	// While it is true and no item is the current one, the item looks current and
	// has aria-current="true". The first such item wins.
	Within   func(path string) bool
	Badge    kit.Text
	Disabled bool
	OnClick  func()
	Leading  func(context.Context) h.Node // an icon drawn by the caller, such as an SVG, in place of Icon; hidden from assistive tech
}

// NavGroup is a titled run of destinations.
type NavGroup struct {
	// ID is what the group is kept by with NavRailOpts.GroupsFn. Groups without
	// one are kept by their place among the groups without one.
	ID    string
	Label kit.Text
	Items []NavItem
	// Collapsible turns the group heading into a button that folds its items.
	// A collapsible group opens automatically while it holds the current page.
	Collapsible bool
	// Open holds the expanded state of a Collapsible group; nil starts open.
	Open *rx.Signal[bool]
}

// RailPosition controls whether NavRail follows the viewport while scrolling.
type RailPosition string

// The rail positioning modes.
const (
	// RailSticky reserves the default top bar offset while scrolling.
	RailSticky RailPosition = ""
	// RailStatic leaves the rail in normal document flow.
	RailStatic RailPosition = "static"
)

// RailOffset selects the height reserved above a sticky NavRail.
type RailOffset string

// The sticky header offsets.
const (
	// StickyOffsetBar reserves one standard bar height.
	StickyOffsetBar RailOffset = ""
	// StickyOffsetZero puts the sticky rail at the viewport edge.
	StickyOffsetZero RailOffset = "zero"
	// StickyOffsetWrapped reserves room for a wrapped bar.
	StickyOffsetWrapped RailOffset = "wrapped"
)

// CollapsedLabelMode selects the visible fallback for items without icons.
type CollapsedLabelMode string

// The collapsed label treatments.
const (
	// CollapsedLabelFallback shows a clipped label badge for iconless items.
	CollapsedLabelFallback CollapsedLabelMode = ""
	// CollapsedLabelCompact uses a token-sized round badge for iconless items.
	CollapsedLabelCompact CollapsedLabelMode = "compact"
)

// NavRailOpts parameterises NavRail.
type NavRailOpts struct {
	kit.Common
	Label  kit.Text // names the landmark; "Side navigation" when unset
	Groups []NavGroup
	// GroupsFn overrides Groups when the destinations depend on data. Groups and
	// items are kept by ID, so adding, changing, reordering or removing some of them
	// leaves the focus and the rail's scroll position alone. When the item that has
	// the focus goes away, or is disabled, the focus goes to the item after it, or
	// else before it. A group without items is not drawn.
	GroupsFn           rx.Getter[[]NavGroup]
	Value              *rx.Signal[string] // the current item's ID
	Collapsible        bool               // adds a button that narrows the rail to its icons
	Collapsed          *rx.Signal[bool]   // narrow while true; nil keeps it inside
	Header             func(context.Context) h.Node
	Footer             func(context.Context) h.Node
	OnSelect           func(id string)
	Position           RailPosition
	StickyOffset       RailOffset
	CollapsedLabelMode CollapsedLabelMode
	OnCollapseChange   func(bool)
}

var (
	railStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-md); box-sizing: border-box; flex: none; width: var(--fw-size-nav-rail); min-width: 0; padding: var(--fw-space-md) var(--fw-space-sm); font-size: var(--c-text); color: var(--fw-fg); border-inline-end: var(--fw-line-subtle); position: sticky; top: var(--fw-size-bar); align-self: flex-start; max-height: calc(var(--fw-size-viewport) - var(--fw-size-bar)); overflow-y: auto"),
			css.AttrSel(`[data-position="static"]`, css.Decls("position: static; top: auto; max-height: none")),
			css.AttrSel(`[data-sticky-offset="zero"]`, css.Decls("top: 0; max-height: var(--fw-size-viewport)")),
			css.AttrSel(`[data-sticky-offset="wrapped"]`, css.Decls("top: var(--fw-size-bar-wrapped); max-height: calc(var(--fw-size-viewport) - var(--fw-size-bar-wrapped))")),
			css.AttrSel(`[data-collapsed="true"]`, css.Decls("width: var(--fw-size-nav-rail-slim); padding-inline: var(--fw-space-2xs); align-items: center")),
			// The attribute is always set. A plain max-height would lose to the offsets above.
			css.Media(belowSplit(), css.Decls("position: static; width: 100%; border-inline-end: none; border-bottom: var(--fw-line-subtle)"), css.AttrSel(`[data-sticky-offset]`, css.Decls("max-height: none"))),
			css.Media(ds.Short, css.Decls("position: static"), css.AttrSel(`[data-sticky-offset]`, css.Decls("max-height: none"))))
	}}
	railGroup = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-2xs); min-width: 0; margin: 0; padding: 0; list-style: none"))
	}}
	railHead = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; padding: 0 var(--fw-space-xs); font-size: var(--fw-text-xs); font-weight: var(--fw-weight-semibold); color: var(--fw-muted)"))
	}}
	railHeadBtn = ds.Lazy{Build: func() css.Sheet {
		return plainButton(css.Decls("display: flex; align-items: center; justify-content: space-between; gap: var(--fw-space-xs); width: 100%; margin: 0; padding: var(--fw-space-2xs) var(--fw-space-xs); font-size: var(--fw-text-xs); font-weight: var(--fw-weight-semibold); color: var(--fw-muted); text-align: start; border-radius: var(--fw-radius-sm)"),
			pointerHover(css.Decls("color: var(--fw-fg); background: var(--fw-subtle-hover)")), ds.TouchChip())
	}}
	railItem = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; align-items: center; gap: var(--fw-space-sm); min-width: 0; box-sizing: border-box; padding: var(--fw-space-xs) var(--fw-space-sm); font: inherit; font-size: var(--fw-text-base); color: var(--fw-fg-soft); text-align: start; text-decoration: none; background: none; border: none; border-inline-start: var(--fw-border-width-accent) solid transparent; border-radius: 0; cursor: pointer; width: 100%; overflow-wrap: break-word"),
			motion(css.Transition("var(--fw-transition-fill)")),
			pointerHover(css.Decls("background: var(--fw-subtle-hover); color: var(--fw-fg)")),
			css.AttrSel(`[aria-current="page"]`, css.Decls("color: var(--fw-fg); font-weight: var(--fw-weight-semibold); border-inline-start-color: var(--fw-bar-accent); background: var(--fw-surface)")),
			css.AttrSel(`[aria-current="true"]`, css.Decls("color: var(--fw-fg); font-weight: var(--fw-weight-semibold); border-inline-start-color: var(--fw-bar-accent); background: var(--fw-surface)")),
			css.Media("(forced-colors: active)",
				css.Decls("border-inline-start-color: Canvas"),
				css.AttrSel(`[aria-current="page"]`, css.Decls("border-inline-start-color: Highlight")),
				css.AttrSel(`[aria-current="true"]`, css.Decls("border-inline-start-color: Highlight"))),
			css.AttrSel(`[data-slim="true"]`, css.Decls("justify-content: center; gap: var(--fw-space-2xs); padding-inline: 0")),
			css.AttrSel(`[aria-disabled="true"]`, css.Decls(disabledLook)), ds.FocusRing, ds.Touch())
	}}
	// railLeading holds an icon the caller drew, at the size it was drawn.
	railLeading = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-flex; flex: none; align-items: center"))
	}}
	railLabel = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("flex: 1; min-width: 0")) }}
	railBadge = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: none; min-width: var(--fw-size-badge); max-width: var(--fw-size-nav-rail); overflow: hidden; padding: 0 var(--fw-space-2xs); font-size: var(--fw-text-xs); text-align: center; text-overflow: ellipsis; white-space: nowrap; border-radius: var(--fw-radius-full); background: var(--fw-surface-alt); color: var(--fw-fg)"), css.AttrSel(`[data-collapsed="true"]`, css.Decls("width: var(--fw-size-badge); min-width: 0; padding: 0")))
	}}
	railFallback = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: none; place-items: center; flex: none; min-width: var(--fw-size-badge); max-width: var(--fw-size-nav-rail-slim); overflow: hidden; padding-inline: var(--fw-space-2xs); border-radius: var(--fw-radius-sm); background: var(--fw-surface-alt); color: var(--fw-fg); font-size: var(--fw-text-xs); font-weight: var(--fw-weight-semibold); text-overflow: ellipsis; white-space: nowrap"),
			css.AttrSel(`[data-collapsed="true"]`, css.Decls("display: inline-grid")),
			css.AttrSel(`[data-label-mode="compact"]`, css.Decls("width: var(--fw-size-badge); height: var(--fw-size-badge); border-radius: var(--fw-radius-full)")))
	}}
)

// NavRail is the navigation down the side of an application: titled groups of
// destinations with icons and counts, the current one marked, and an optional
// narrow form that keeps only the icons. Under the split width it lies across
// the top of the page instead.
func NavRail(ctx context.Context, o NavRailOpts) h.Node {
	if ds.Dev {
		warn("NavRail", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "rail")
	value := signal(o.Value, "")
	collapsed := signal(o.Collapsed, false)
	name := o.Label
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
	}
	if name.Zero() {
		name = kit.Msg("wg.nav.side")
	}
	items := append(box(ctx, kit.Common{ID: o.ID, Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, Description: o.Description, Motion: o.Motion, Attrs: append([]h.Item{feedback.Change(o.Common, collapsed.Get, "scale")}, o.Attrs...)}, id, railStyle.Sheet()),
		name.Attr(ctx, "aria-label"), h.Attr("data-position", string(o.Position)), h.Attr("data-sticky-offset", string(o.StickyOffset)), h.Attr("data-label-mode", string(o.CollapsedLabelMode)), h.BindAttr("data-collapsed", flag(collapsed.Get)))
	if o.Header != nil {
		items = append(items, o.Header(ctx))
	}
	if o.Collapsible {
		locale := i18n.Locale(ctx)
		items = append(items, kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: kit.SizeSm, Disabled: o.Disabled}, Variant: kit.Ghost, IconOnly: true, Icon: "☰",
			Pressed: collapsed.Get, Label: kit.Fn(func(t *rx.Track) string {
				locale(t)
				if collapsed.Get(t) {
					return kit.Msg("wg.nav.expand").Resolve(ctx)
				}
				return kit.Msg("wg.nav.collapse").Resolve(ctx)
			}), OnClick: func() {
				next := !collapsed.Peek()
				collapsed.Set(next)
				if o.OnCollapseChange != nil {
					o.OnCollapseChange(next)
				}
			}}))
	}
	r := &rail{o: o, id: id, value: value, collapsed: collapsed}
	r.holder = r.within(ctx)
	items = append(items, h.Ref(&r.root), h.OnMount(func(_ context.Context, el *h.ElRef) {
		rx.AfterCommit(ctx, func() { scrollRailCurrentIntoView(el) })
	}))
	if o.GroupsFn != nil {
		items = append(items, r.liveGroups(ctx))
	} else {
		for gi, g := range o.Groups {
			items = append(items, r.group(ctx, gi, g))
		}
	}
	if o.Footer != nil {
		items = append(items, o.Footer(ctx))
	}
	return o.Themed(h.Nav(items...), true)
}

// rail is what the parts of one NavRail share.
type rail struct {
	o         NavRailOpts
	id        string
	value     *rx.Signal[string]
	collapsed *rx.Signal[bool]
	holder    rx.Getter[railPlace] // the item the page is Within while none is current

	// The rest is used only with GroupsFn.
	root  h.ElRef
	shown []string            // the IDs of the items, in the order they were drawn last
	links map[string]*h.ElRef // the items that can have the focus, by ID
}

// railPlace names an item: its group and its place there, from 1, so that the
// zero value is none, and its ID, by which a rail with GroupsFn keeps it.
type railPlace struct {
	group, item int
	id          string
}

// within finds the item that stands for a page without an item of its own.
func (r *rail) within(ctx context.Context) rx.Getter[railPlace] {
	rc := router.From(ctx)
	groups := func(t *rx.Track) []NavGroup {
		if r.o.GroupsFn != nil {
			return r.o.GroupsFn(t)
		}
		return r.o.Groups
	}
	asks := func(g NavGroup) bool {
		return slices.ContainsFunc(g.Items, func(it NavItem) bool { return it.Within != nil })
	}
	if rc == nil || r.o.GroupsFn == nil && !slices.ContainsFunc(r.o.Groups, asks) {
		return func(*rx.Track) railPlace { return railPlace{} }
	}
	return rx.NewMemo(ctx, func(t *rx.Track) railPlace {
		list := groups(t)
		if !slices.ContainsFunc(list, asks) {
			return railPlace{}
		}
		found := railPlace{}
		for gi, g := range list {
			for i, it := range g.Items {
				if r.current(ctx, it)(t) {
					return railPlace{}
				}
				if found == (railPlace{}) && it.Within != nil && !it.Command && it.Within(rc.Path(t)) {
					found = railPlace{gi + 1, i + 1, it.ID}
				}
			}
		}
		return found
	}).Get
}

// current reports whether the page is the item's own: for a path in this app the
// router says so, and otherwise NavRailOpts.Value.
func (r *rail) current(ctx context.Context, it NavItem) rx.Getter[bool] {
	active := router.Active(ctx, it.Href, true)
	return func(t *rx.Track) bool {
		switch {
		case it.Command:
			return false
		case strings.HasPrefix(it.Href, "/"):
			return !strings.HasPrefix(it.Href, "//") && active(t)
		}
		return it.ID != "" && r.value.Get(t) == it.ID
	}
}

// groupHasCurrent reports whether any item in g is the current page or the
// active Within holder.
func (r *rail) groupHasCurrent(ctx context.Context, at int, g NavGroup, t *rx.Track) bool {
	holder := r.holder(t)
	for i, it := range g.Items {
		if r.current(ctx, it)(t) {
			return true
		}
		if holder != (railPlace{}) {
			if it.ID != "" && holder.id == it.ID {
				return true
			}
			if at >= 0 && holder == (railPlace{at + 1, i + 1, it.ID}) {
				return true
			}
		}
	}
	return false
}

// group draws a group that does not change.
func (r *rail) group(ctx context.Context, at int, g NavGroup) h.Node {
	section, list := []h.Item{colTight.Sheet()}, []h.Item{railGroup.Sheet()}
	for i, it := range g.Items {
		here := railPlace{at + 1, i + 1, it.ID}
		list = append(list, h.Li(r.item(ctx, it, nil, func(p railPlace) bool { return p == here })))
	}
	if !g.Label.Zero() {
		hid := r.id + "-g" + strconv.Itoa(at)
		if g.Collapsible {
			lid := hid + "-list"
			open := signal(g.Open, true)
			hasCurrent := func(t *rx.Track) bool { return r.groupHasCurrent(ctx, at, g, t) }
			if hasCurrent(rx.Untracked()) && !open.Peek() {
				open.Set(true)
			}
			rx.WatchSync(ctx, func(t *rx.Track) {
				if hasCurrent(t) && !open.Peek() {
					open.Set(true)
				}
			})
			section = append(section, h.Button(railHeadBtn.Sheet(), h.Type("button"), h.ID(hid),
				h.Aria("controls", lid), h.BindAttr("aria-expanded", flag(open.Get)),
				h.HiddenIf(r.collapsed.Get),
				h.Click(func() { open.Set(!open.Peek()) }),
				h.Span(g.Label.Node(ctx)), chevron(open.Get)))
			list = append(list, h.ID(lid), h.Aria("labelledby", hid),
				h.HiddenIf(func(t *rx.Track) bool { return !r.collapsed.Get(t) && !open.Get(t) }))
		} else {
			section = append(section, h.P(railHead.Sheet(), h.ID(hid), css.When(r.collapsed.Get, ds.SrOnly), g.Label.Node(ctx)))
			list = append(list, h.Aria("labelledby", hid))
		}
	}
	return h.Div(append(section, h.Ul(list...))...)
}

// item draws one destination. With GroupsFn, live is the item as it is now, and
// everything but the kind of element and its address follows it in place. named
// reports whether a place is the item's.
func (r *rail) item(ctx context.Context, it NavItem, live rx.Read[NavItem], named func(railPlace) bool) h.Node {
	o := r.o
	now := func(t *rx.Track) NavItem {
		if live == nil {
			return it
		}
		return live.Get(t)
	}
	row := []h.Item{railItem.Sheet(), o.SizeAttr()}
	// A path in this app is a router link, which marks its own current page.
	if !strings.HasPrefix(it.Href, "/") || it.Command || it.Within != nil || live != nil {
		rc := router.From(ctx)
		row = append(row, h.BindAttr("aria-current", func(t *rx.Track) string {
			if rc != nil {
				rc.Path(t) // runs this again after the router's own mark, to have the last word
			}
			switch {
			case r.current(ctx, now(t))(t):
				return "page"
			case named(r.holder(t)):
				return "true"
			}
			return ""
		}))
	}
	if live != nil || it.Leading != nil {
		row = append(row, h.BindAttr("data-slim", func(t *rx.Track) string {
			if now(t).Leading == nil {
				return ""
			}
			return strconv.FormatBool(r.collapsed.Get(t))
		}))
	}
	label := h.Text(func(t *rx.Track) string { return now(t).Label.Getter(ctx)(t) })
	badge := func(ctx context.Context) h.Node {
		return h.Span(railBadge.Sheet(), h.BindAttr("data-collapsed", flag(r.collapsed.Get)), h.Text(func(t *rx.Track) string { return now(t).Badge.Getter(ctx)(t) }))
	}
	if live == nil {
		row = append(row, r.icon(ctx, it), h.Span(railLabel.Sheet(), css.When(r.collapsed.Get, ds.SrOnly), label))
		if !it.Badge.Zero() {
			row = append(row, badge(ctx))
		}
	} else {
		row = append(row, redrawn(live, r.icon), h.Span(railLabel.Sheet(), css.When(r.collapsed.Get, ds.SrOnly), label),
			h.If(func(t *rx.Track) bool { return !now(t).Badge.Zero() }, badge))
		if !it.Disabled {
			ref := &h.ElRef{}
			r.links[it.ID] = ref
			row = append(row, h.Ref(ref), h.Data("nav-item", it.ID))
		}
	}
	click := h.Click(func() {
		if o.IsDisabled(rx.Untracked()) {
			return
		}
		is := now(rx.Untracked())
		if !is.Command {
			r.value.Set(it.ID)
		}
		if is.OnClick != nil {
			is.OnClick()
		}
		if o.OnSelect != nil {
			o.OnSelect(it.ID)
		}
	})
	switch {
	case it.Disabled:
		return h.Span(append(row, h.Aria("disabled", "true"))...)
	case it.Href != "":
		return router.Link(it.Href, append(row, click)...)
	}
	return h.Button(append(row, h.Type("button"), click)...)
}

// icon draws what stands before an item's label: the caller's icon, a glyph, or
// the label itself for a narrow rail.
func (r *rail) icon(ctx context.Context, it NavItem) h.Node {
	switch {
	case it.Leading != nil:
		return h.Span(railLeading.Sheet(), h.Aria("hidden", "true"), it.Leading(ctx))
	case it.Icon != "":
		return glyph(it.Icon)
	}
	return h.Span(railFallback.Sheet(), h.Attr("data-label-mode", string(r.o.CollapsedLabelMode)), h.BindAttr("data-collapsed", flag(r.collapsed.Get)), h.Aria("hidden", "true"), it.Label.Node(ctx))
}
