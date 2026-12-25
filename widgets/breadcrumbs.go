package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// CrumbCollapse chooses how hidden middle crumbs are revealed.
type CrumbCollapse string

// The collapsed crumb treatments.
const (
	// CrumbCollapseInline expands hidden crumbs in the trail.
	CrumbCollapseInline CrumbCollapse = ""
	// CrumbCollapseMenu puts hidden ancestors in a keyboard menu.
	CrumbCollapseMenu CrumbCollapse = "menu"
)

// CrumbGap sets token spacing between crumbs and their separators.
type CrumbGap string

// The breadcrumb gap presets.
const (
	// CrumbGapDefault keeps the original compact separator spacing.
	CrumbGapDefault CrumbGap = ""
	// CrumbGapSm uses the small spacing token.
	CrumbGapSm CrumbGap = "sm"
	// CrumbGapMd uses the medium spacing token.
	CrumbGapMd CrumbGap = "md"
	// CrumbGapLg uses the large spacing token.
	CrumbGapLg CrumbGap = "lg"
)

// Crumb is one step of a trail. The last one is the current page.
type Crumb struct {
	Label   kit.Text
	Href    string
	OnClick func() // handles the press instead of following Href
}

// BreadcrumbsOpts parameterises Breadcrumbs.
type BreadcrumbsOpts struct {
	kit.Common
	Label      kit.Text // names the landmark; "Breadcrumb" when unset
	Items      []Crumb
	Separator  string        // "/" when unset
	MaxItems   int           // hide the middle of a longer trail behind a button; 0 shows all
	Collapse   CrumbCollapse // inline expansion by default, or a menu of hidden ancestors
	Gap        CrumbGap      // token spacing around separators
	OnNavigate func(index int)
}

var (
	crumbList = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: center; gap: var(--w-crumb-gap, var(--fw-space-2xs)); margin: 0; padding: 0; list-style: none"),
			css.AttrSel(`[data-gap="sm"]`, css.Decls("--w-crumb-gap: var(--fw-space-sm)")),
			css.AttrSel(`[data-gap="md"]`, css.Decls("--w-crumb-gap: var(--fw-space-md)")),
			css.AttrSel(`[data-gap="lg"]`, css.Decls("--w-crumb-gap: var(--fw-space-lg)")))
	}}
	crumbItem = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-flex; align-items: center; gap: var(--w-crumb-gap, var(--fw-space-2xs)); min-width: 0; overflow-wrap: break-word"))
	}}
	crumbLink = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("color: var(--fw-blue); border-radius: var(--fw-radius-sm)"),
			motion(css.Transition("var(--fw-transition-color)")), pointerHover(css.Decls("color: var(--fw-fg)")), ds.FocusRing, ds.Touch())
	}}
	crumbHere = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("font-weight: var(--fw-weight-semibold)")) }}
	crumbSep  = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("color: var(--fw-muted)")) }}
	crumbMore = ds.Lazy{Build: func() css.Sheet {
		return plainButton(css.Decls("padding: 0 var(--fw-space-xs); border-radius: var(--fw-radius-sm); color: var(--fw-blue)"), pointerHover(css.Decls("background: var(--fw-subtle-hover)")))
	}}
)

// trail is the indexes to show of n crumbs, -1 standing for the hidden middle.
// A limit below 2 shows them all.
func trail(n, limit int) []int {
	if limit < 2 || n <= limit {
		all := make([]int, n)
		for i := range all {
			all[i] = i
		}
		return all
	}
	out := []int{0, -1}
	for i := n - limit + 1; i < n; i++ {
		out = append(out, i)
	}
	return out
}

func crumbHidden(n, limit int) []int {
	if limit < 2 || n <= limit {
		return nil
	}
	hidden := make([]int, 0, n-limit+1)
	for i := 1; i <= n-limit; i++ {
		hidden = append(hidden, i)
	}
	return hidden
}

func crumbMenuPanel(ctx context.Context, menu *a11y.Menu, indexes []int, crumbs []Crumb, anchor *h.ElRef, mode rx.Getter[string], disabled rx.Getter[bool], triggerID string, common kit.Common) h.Node {
	return anim.Presence(menu.OpenSignal().Get, common.Transition(anim.Fade(anim.WithDuration(ds.Duration("--fw-duration-fast")))), func(ctx context.Context, phase rx.Read[anim.Phase]) h.Node {
		attrs := []h.Item{menuStyle.Sheet(), menu.Menu(), h.Attr("data-size", "md"), h.Aria("labelledby", triggerID)}
		if mode != nil {
			attrs = append(attrs, h.BindAttr("data-theme", mode))
		}
		attrs = append(attrs, place(ctx, phase, anchor, a11y.BottomStart, false)...)
		rows := make([]h.Item, 0, len(indexes))
		for i, index := range indexes {
			crumb := crumbs[index]
			if crumb.Href != "" && crumb.OnClick == nil {
				rowItems := []h.Item{menuRow.Sheet(), menu.Item(i), h.Attr("data-size", "md"), h.On("click", func(e h.Event) {
					if disabled != nil && disabled(rx.Untracked()) {
						e.PreventDefault()
						e.StopPropagation()
					}
				}), crumb.Label.Node(ctx)}
				rows = append(rows, h.Li(h.Role("none"), router.Link(crumb.Href, rowItems...)))
				continue
			}
			rows = append(rows, h.Li(menuRow.Sheet(), menu.Item(i), h.Attr("data-size", "md"), crumb.Label.Node(ctx)))
		}
		return h.Ul(append(attrs, rows...)...)
	})
}

// Breadcrumbs shows where the current page sits.
func Breadcrumbs(ctx context.Context, o BreadcrumbsOpts) h.Node {
	if ds.Dev {
		warn("Breadcrumbs", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "crumbs")
	sep := o.Separator
	if sep == "" {
		sep = "/"
	}
	name := o.Label
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
	}
	if name.Zero() {
		name = kit.Msg("wg.breadcrumb")
	}
	all := rx.New(false)
	var crumbMenu *a11y.Menu
	var hidden []int
	if o.Collapse == CrumbCollapseMenu {
		hidden = crumbHidden(len(o.Items), o.MaxItems)
		entries := make([]MenuEntry, 0, len(hidden))
		for _, index := range hidden {
			index := index
			entries = append(entries, MenuEntry{ID: "crumb-" + strconv.Itoa(index), Label: o.Items[index].Label, Disabled: o.Disabled, OnSelect: func() {
				if o.Items[index].OnClick != nil {
					o.Items[index].OnClick()
				}
			}})
		}
		items, _, _ := menuModel(ctx, entries, func(id string) {
			if o.OnNavigate == nil {
				return
			}
			for _, index := range hidden {
				if id == "crumb-"+strconv.Itoa(index) {
					o.OnNavigate(index)
					return
				}
			}
		}, nil)
		crumbMenu = a11y.NewMenu(ctx, a11y.MenuOptions{Items: items})
		if o.Disabled != nil {
			rx.WatchSync(ctx, func(t *rx.Track) {
				if o.Disabled(t) {
					crumbMenu.Close()
				}
			})
		}
	}
	list := h.ForSlice(func(t *rx.Track) []int {
		if all.Get(t) && o.Collapse != CrumbCollapseMenu {
			return trail(len(o.Items), 0)
		}
		return trail(len(o.Items), o.MaxItems)
	}, func(i int) int { return i }, func(a, b int) bool { return a == b },
		func(ctx context.Context, row rx.Read[int], _ rx.Read[int]) h.Node {
			i := row.Peek()
			item := []h.Item{crumbItem.Sheet()}
			if i != 0 {
				item = append(item, glyph(sep, crumbSep.Sheet()))
			}
			if i < 0 {
				if crumbMenu != nil && len(hidden) > 0 {
					anchor := &h.ElRef{}
					triggerID := crumbMenu.TriggerID()
					button := []h.Item{crumbMore.Sheet(), h.ID(triggerID), h.Type("button"), o.SizeAttr(), crumbMenu.Trigger(), kit.Msg("wg.more").Attr(ctx, "aria-label"), h.T("\u2026")}
					if o.Disabled != nil {
						button = append(button, h.DisabledIf(o.Disabled))
					}
					return h.Li(append(item, h.Span(h.Ref(anchor), h.Button(button...), crumbMenuPanel(ctx, crumbMenu, hidden, o.Items, anchor, o.Mode, o.Disabled, triggerID, o.Common)))...)
				}
				return h.Li(append(item, h.Button(crumbMore.Sheet(), h.Type("button"), o.SizeAttr(), kit.Msg("wg.more").Attr(ctx, "aria-label"),
					h.DisabledIf(o.Disabled), h.Click(func() {
						if !o.IsDisabled(rx.Untracked()) {
							all.Set(true)
						}
					}), h.T("\u2026")))...)
			}
			c := o.Items[i]
			if i == len(o.Items)-1 {
				return h.Li(append(item, h.Span(crumbHere.Sheet(), h.Aria("current", "page"), c.Label.Node(ctx)))...)
			}
			href := c.Href
			linkItems := []h.Item{crumbLink.Sheet(), o.SizeAttr(), h.BindAttr("aria-disabled", func(t *rx.Track) string {
				if o.IsDisabled(t) {
					return "true"
				}
				return ""
			}), h.On("click", func(e h.Event) {
				if o.IsDisabled(rx.Untracked()) {
					e.PreventDefault()
					return
				}
				if c.OnClick != nil {
					e.PreventDefault()
					c.OnClick()
				}
				if o.OnNavigate != nil {
					o.OnNavigate(i)
				}
			}), c.Label.Node(ctx)}
			if href != "" && c.OnClick == nil {
				return h.Li(append(item, router.Link(href, linkItems...))...)
			}
			if href == "" {
				href = "#"
			}
			return h.Li(append(item, h.A(append([]h.Item{h.Href(href)}, linkItems...)...))...)
		})
	nav := append([]h.Item{root.Sheet(), h.ID(id), o.SizeAttr(), name.Attr(ctx, "aria-label")}, o.MotionItems()...)
	nav = append(nav, o.Attrs...)
	nav = append(nav, h.Ol(crumbList.Sheet(), feedback.Enter(o.Common, all.Get, "fade"), h.Attr("data-gap", string(o.Gap)), list), hint(ctx, o.Common, id))
	return o.Themed(h.Nav(nav...), true)
}
