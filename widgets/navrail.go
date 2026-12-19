package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// NavItem is one destination in a NavRail.
type NavItem struct {
	ID       string
	Label    kit.Text
	Icon     string
	Route    string // a page of this app; current while the router is exactly there
	Href     string // a plain address
	Badge    kit.Text
	Disabled bool
	OnClick  func()
}

// NavGroup is a titled run of destinations.
type NavGroup struct {
	Label kit.Text
	Items []NavItem
}

// NavRailOpts parameterises NavRail.
type NavRailOpts struct {
	kit.Common
	Label       kit.Text // names the landmark; "Side navigation" when unset
	Groups      []NavGroup
	Value       *rx.Signal[string] // the current item's ID
	Collapsible bool               // adds a button that narrows the rail to its icons
	Collapsed   *rx.Signal[bool]   // narrow while true; nil keeps it inside
	Header      func(context.Context) h.Node
	Footer      func(context.Context) h.Node
	OnSelect    func(id string)
}

var (
	railStyle = ds.Lazy{Build: func() css.Sheet {
		return sized("display: flex; flex-direction: column; gap: var(--fw-space-md); box-sizing: border-box; flex: none; width: var(--fw-size-nav-rail); min-width: 0; padding: var(--fw-space-md) var(--fw-space-sm); font-size: var(--c-text); color: var(--fw-fg); border-inline-end: var(--fw-line-subtle); position: sticky; top: var(--fw-size-bar); align-self: flex-start; max-height: calc(var(--fw-size-viewport) - var(--fw-size-bar)); overflow-y: auto",
			ds.Attr(`[data-collapsed="true"]`, "width: var(--fw-size-nav-rail-slim); padding-inline: var(--fw-space-2xs); align-items: center"),
			css.Media(belowSplit, ds.Decl("position: static; width: 100%; max-height: none; border-inline-end: none; border-bottom: var(--fw-line-subtle)")...),
			css.Media(ds.Short, ds.Decl("position: static; max-height: none")...))
	}}
	railGroup = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex-direction: column; gap: var(--fw-space-2xs); min-width: 0; margin: 0; padding: 0; list-style: none")
	}}
	railHead = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("margin: 0; padding: 0 var(--fw-space-xs); font-size: var(--fw-text-xs); font-weight: var(--fw-weight-semibold); color: var(--fw-muted)")
	}}
	railItem = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; align-items: center; gap: var(--fw-space-sm); min-width: 0; box-sizing: border-box; padding: var(--fw-space-xs) var(--fw-space-sm); font: inherit; font-size: var(--fw-text-base); color: var(--fw-fg-soft); text-align: start; text-decoration: none; background: none; border: none; border-inline-start: var(--fw-border-width-accent) solid transparent; border-radius: 0; cursor: pointer; width: 100%; overflow-wrap: break-word; transition: var(--fw-transition-fill)",
			ds.Hover("background: var(--fw-subtle-hover); color: var(--fw-fg)"),
			ds.Attr(`[aria-current="page"]`, "color: var(--fw-fg); font-weight: var(--fw-weight-semibold); border-inline-start-color: var(--fw-red); background: var(--fw-surface)"),
			ds.Attr(`[aria-disabled="true"]`, disabledLook), ds.FocusRing, ds.Touch())
	}}
	railLabel = ds.Lazy{Build: func() css.Sheet { return ds.SX("flex: 1; min-width: 0") }}
	railBadge = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("flex: none; min-width: var(--fw-size-badge); padding: 0 var(--fw-space-2xs); font-size: var(--fw-text-xs); text-align: center; border-radius: var(--fw-radius-full); background: var(--fw-surface-alt); color: var(--fw-fg)")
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
	items := append(box(ctx, kit.Common{ID: o.ID, Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, Description: o.Description, Attrs: o.Attrs}, id, railStyle.Sheet()),
		name.Attr(ctx, "aria-label"), h.BindAttr("data-collapsed", flag(collapsed.Get)))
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
			}), OnClick: func() { collapsed.Set(!collapsed.Peek()) }}))
	}
	for gi, g := range o.Groups {
		list := []h.Item{railGroup.Sheet()}
		for _, it := range g.Items {
			it := it
			current := func(t *rx.Track) string {
				if value.Get(t) == it.ID && it.ID != "" {
					return "page"
				}
				return ""
			}
			row := []h.Item{railItem.Sheet(), o.SizeAttr()}
			if it.Route == "" {
				// A routed link marks its own current page.
				row = append(row, h.BindAttr("aria-current", current))
			}
			if it.Icon != "" {
				row = append(row, glyph(it.Icon))
			}
			row = append(row, h.Span(railLabel.Sheet(), css.When(collapsed.Get, ds.SrOnly), it.Label.Node(ctx)), text(ctx, it.Badge, "span", railBadge.Sheet()))
			click := h.Click(func() {
				if it.Disabled || o.IsDisabled(rx.Untracked()) {
					return
				}
				value.Set(it.ID)
				if it.OnClick != nil {
					it.OnClick()
				}
				if o.OnSelect != nil {
					o.OnSelect(it.ID)
				}
			})
			var node h.Node
			switch {
			case it.Disabled:
				node = h.Span(append(row, h.Aria("disabled", "true"))...)
			case it.Route != "":
				node = router.Link(it.Route, append(row, click)...)
			case it.Href != "":
				node = h.A(append(row, h.Href(it.Href), click)...)
			default:
				node = h.Button(append(row, h.Type("button"), click)...)
			}
			list = append(list, h.Li(node))
		}
		section := []h.Item{colTight.Sheet()}
		if !g.Label.Zero() {
			hid := id + "-g" + strconv.Itoa(gi)
			section = append(section, h.P(railHead.Sheet(), h.ID(hid), css.When(collapsed.Get, ds.SrOnly), g.Label.Node(ctx)))
			list = append(list, h.Aria("labelledby", hid))
		}
		section = append(section, h.Ul(list...))
		items = append(items, h.Div(section...))
	}
	if o.Footer != nil {
		items = append(items, o.Footer(ctx))
	}
	return o.Themed(h.Nav(items...), true)
}
