package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// TabVariant is how the tab strip looks.
type TabVariant string

// TabOverflow determines whether a horizontal tab list scrolls or wraps.
type TabOverflow string

// The tab strip overflow modes.
const (
	// TabOverflowScroll keeps the strip on one scrollable row.
	TabOverflowScroll TabOverflow = ""
	// TabOverflowWrap lets tabs flow onto additional rows.
	TabOverflowWrap TabOverflow = "wrap"
)

// TabPanelInset is the token-sized inset around a tab panel.
type TabPanelInset string

// The panel inset choices.
const (
	// TabPanelInsetNone leaves panel content flush with its panel.
	TabPanelInsetNone TabPanelInset = ""
	// TabPanelInsetSm applies the small spacing token around panel content.
	TabPanelInsetSm TabPanelInset = "sm"
	// TabPanelInsetMd applies the medium spacing token around panel content.
	TabPanelInsetMd TabPanelInset = "md"
	// TabPanelInsetLg applies the large spacing token around panel content.
	TabPanelInsetLg TabPanelInset = "lg"
)

// The tab variants.
const (
	TabLine  TabVariant = ""      // underline under the current tab
	TabPill  TabVariant = "pill"  // filled current tab
	TabBoxed TabVariant = "boxed" // folder tabs joined to their panel
)

// Tab is one tab and its panel.
type Tab struct {
	ID       string
	Label    kit.Text
	Icon     string                       // a glyph, drawn as text, such as "✓"; not an IconName
	Leading  func(context.Context) h.Node // an icon drawn by the caller, such as an SVG, in place of Icon; hidden from assistive tech
	Badge    kit.Text
	Disabled bool
	Body     func(context.Context) h.Node
	Attrs    []h.Item // extra attributes of the tab's button, such as a test id
}

// TabsOpts parameterises Tabs.
type TabsOpts struct {
	kit.Common
	Label       kit.Text // accessible name of the tab list
	Tabs        []Tab
	Value       *rx.Signal[string] // the current tab's ID; nil starts at the first
	Variant     TabVariant
	Overflow    TabOverflow   // scroll by default, or wrap tabs onto more rows
	PanelInset  TabPanelInset // none, sm, md or lg token spacing around panels
	Vertical    bool          // tabs beside the panel
	Manual      bool          // arrows move focus, Enter or Space opens
	Block       bool          // tabs share the whole width
	NoLoop      bool          // arrow keys stop at the first and last tab
	KeepMounted bool          // build every panel once and hide the others, keeping their state
	// Slide glides a single underline mark between tabs on a horizontal line
	// strip via translate and scale, resting under reduced motion. Its colour
	// comes from --w-tab-mark, defaulting to --fw-blue.
	Slide    bool
	OnChange func(id string)
}

var (
	tabsRoot = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0; max-width: 100%; font-size: var(--c-text); color: var(--fw-fg)"),
			css.AttrSel(`[data-vertical="true"]`, css.Decls("flex-direction: row; align-items: flex-start; flex-wrap: wrap")))
	}}
	tabList = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; gap: var(--fw-space-2xs); min-width: 0; max-width: 100%; overflow-x: auto"),
			css.AttrSel(`[data-slide="true"]`, css.Decls("position: relative")),
			css.AttrSel(`[data-overflow="wrap"]`, css.Decls("flex-wrap: wrap; overflow: visible")),
			css.AttrSel(`[data-variant="line"]`, css.Decls("border-bottom: var(--fw-line-subtle)")),
			css.AttrSel(`[data-variant="boxed"]`, css.Decls("gap: 0; border-bottom: var(--fw-line-default)")),
			css.AttrSel(`[data-variant="pill"]`, css.Decls("padding: var(--fw-space-2xs); background: var(--fw-surface-alt); border-radius: var(--fw-radius-md)")),
			css.AttrSel(`[aria-orientation="vertical"]`, css.Decls("flex-direction: column; overflow-x: visible; flex: none; border-bottom: none")))
	}}
	tabButton = ds.Lazy{Build: func() css.Sheet {
		return plainButton(css.Decls("flex: none; display: inline-flex; align-items: center; justify-content: center; gap: var(--fw-space-xs); min-width: 0; min-height: var(--c-icon); padding: var(--fw-space-2xs) var(--fw-space-sm); white-space: nowrap; font-weight: var(--fw-weight-medium); border-bottom: var(--fw-border-width-accent) solid transparent; color: var(--fw-muted)"),
			css.AttrSel(`[data-overflow="wrap"]`, css.Decls("flex: 0 1 auto; white-space: normal; overflow-wrap: anywhere")),
			pointerHover(css.Decls("color: var(--fw-fg); background: var(--fw-subtle-hover)")),
			css.AttrSel(`[data-block="true"]`, css.Decls("flex: 1")),
			css.AttrSel(`[data-variant="line"]`, css.Decls("--w-on-line: var(--fw-fg)")),
			css.AttrSel(`[data-slide="true"]`, css.Decls("--w-on-line: transparent")),
			css.AttrSel(`[data-variant="pill"]`, css.Decls("border-radius: var(--fw-radius-sm); border-bottom: none; --w-on-fg: var(--fw-bg); --w-on-bg: var(--fw-fg)")),
			css.AttrSel(`[data-variant="boxed"]`, css.Decls("border: var(--fw-line-clear); border-radius: var(--fw-radius-md) var(--fw-radius-md) 0 0; --w-on-bg: var(--fw-surface); --w-on-edge: var(--fw-border-strong); --w-on-line: var(--fw-surface)")),
			css.AttrSel(`[aria-selected="true"]`, css.Decls("color: var(--w-on-fg, var(--fw-fg)); background: var(--w-on-bg, transparent); border-color: var(--w-on-edge, transparent); border-bottom-color: var(--w-on-line, transparent)")),
			css.Media("(forced-colors: active)",
				css.AttrSel(`[data-variant="line"]`,
					css.Decls("border-bottom-color: Canvas"),
					css.AttrSel(`[aria-selected="true"]`, css.Decls("border-bottom-color: Highlight"))),
				css.AttrSel(`[data-slide="true"]`,
					css.AttrSel(`[aria-selected="true"]`, css.Decls("border-bottom-color: Canvas"))),
				css.AttrSel(`[data-variant="pill"]`,
					css.AttrSel(`[aria-selected="true"]`, css.Decls("forced-color-adjust: none; background: Highlight; color: HighlightText"))),
				css.AttrSel(`[data-variant="boxed"]`,
					css.AttrSel(`[aria-selected="true"]`, css.Decls("border-color: Highlight; border-bottom-color: Canvas")))))
	}}
	tabMark = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: absolute; bottom: 0; left: 0; width: var(--fw-border-width); height: var(--fw-border-width-accent); background: var(--w-tab-mark, var(--fw-blue)); transform-origin: 0 50%; pointer-events: none"),
			css.Media("(forced-colors: active)", css.Decls("forced-color-adjust: none; background: Highlight")))
	}}
	tabBadge = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("min-width: var(--fw-size-badge); padding: 0 var(--fw-space-2xs); font-size: var(--fw-text-xs); text-align: center; border-radius: var(--fw-radius-full); background: var(--fw-surface-alt); color: var(--fw-fg)"))
	}}
	tabPanel = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: 1; min-width: 0; overflow-wrap: break-word"),
			css.AttrSel(`[data-inset="sm"]`, css.Decls("padding: var(--fw-space-sm)")),
			css.AttrSel(`[data-inset="md"]`, css.Decls("padding: var(--fw-space-md)")),
			css.AttrSel(`[data-inset="lg"]`, css.Decls("padding: var(--fw-space-lg)")),
			ds.FocusRing, css.AttrSel(`[data-active="false"]`, css.Decls("display: none")))
	}}
)

// Tabs shows one panel at a time, chosen from a row or column of tabs.
func Tabs(ctx context.Context, o TabsOpts) h.Node {
	if ds.Dev {
		warn("Tabs", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "tabs")
	variant := string(o.Variant)
	if variant == "" {
		variant = "line"
	}
	overflow := string(o.Overflow)
	if overflow == "" {
		overflow = string(TabOverflowScroll)
	}
	start := ""
	if o.Value != nil {
		start = o.Value.Peek()
	}
	items := make([]a11y.TabItem, len(o.Tabs))
	initial := -1
	for i, t := range o.Tabs {
		items[i] = a11y.TabItem{ID: id + "-" + t.ID, Label: t.Label.Resolve(ctx), Disabled: t.Disabled}
		if !t.Disabled && initial < 0 && (start == "" || t.ID == start) {
			initial = i
		}
	}
	initial = max(initial, 0)
	if start == "" && len(o.Tabs) > 0 {
		start = o.Tabs[initial].ID
	}
	value := signal(o.Value, start)
	if value.Peek() == "" {
		value.Set(start)
	}
	orientation := a11y.OrientationHorizontal
	if o.Vertical {
		orientation = a11y.OrientationVertical
	}
	loop := !o.NoLoop
	tabs := a11y.NewTabs(ctx, a11y.TabsOptions{Items: items, InitialIndex: initial, Orientation: orientation, ManualActivation: o.Manual, Loop: &loop, OnChange: func(i int) {
		value.Set(o.Tabs[i].ID)
		if o.OnChange != nil {
			o.OnChange(o.Tabs[i].ID)
		}
	}})
	// Code can change the tab by setting Value.
	rx.WatchSync(ctx, func(t *rx.Track) {
		want := value.Get(t)
		for i, tab := range o.Tabs {
			if tab.ID == want && !tab.Disabled && tabs.ActiveIndexSignal().Peek() != i {
				tabs.ActiveIndexSignal().Set(i)
				tabs.FocusedIndexSignal().Set(i)
			}
		}
	})

	slide := o.Slide && variant == "line" && !o.Vertical && overflow == string(TabOverflowScroll)
	scrollStrip := !o.Vertical && overflow == string(TabOverflowScroll)
	var listRef, markRef h.ElRef
	var slider *tabSlider
	if slide {
		slider = newTabSlider(ctx)
	}
	list := []h.Item{tabList.Sheet(), h.Ref(&listRef), tabs.List(), h.Attr("data-variant", variant), h.Attr("data-overflow", overflow)}
	if slide {
		list = append(list, h.Attr("data-slide", "true"))
	}
	if scrollStrip || slide {
		list = append(list, h.OnMount(func(context.Context, *h.ElRef) {
			idx := tabs.ActiveIndexSignal().Peek()
			if scrollStrip {
				scrollTabIntoStrip(&listRef, idx)
			}
			if slide {
				slider.place(&listRef, &markRef, idx, false)
			}
		}))
		mounted := false
		rx.WatchSync(ctx, func(t *rx.Track) {
			idx := tabs.ActiveIndex(t)
			animate := mounted && o.Motion.Preset != kit.MotionNone
			mounted = true
			rx.AfterCommit(ctx, func() {
				if scrollStrip {
					scrollTabIntoStrip(&listRef, idx)
				}
				if slide {
					slider.place(&listRef, &markRef, idx, animate)
				}
			})
		})
	}
	name := o.Label
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
	}
	if !name.Zero() {
		list = append(list, name.Attr(ctx, "aria-label"))
	}
	var panels []h.Item
	trans := anim.Fade(anim.WithDuration(ds.Duration("--fw-duration-base")))
	for i, tab := range o.Tabs {
		i, tab := i, tab
		button := []h.Item{tabButton.Sheet(), h.Type("button"), o.SizeAttr(), tabs.Tab(i), h.Attr("data-variant", variant), h.Attr("data-overflow", overflow)}
		if slide {
			button = append(button, h.Attr("data-slide", "true"))
		}
		if o.Block {
			button = append(button, h.Attr("data-block", "true"))
		}
		if tab.Disabled {
			button = append(button, h.Disabled(true))
		} else if o.Disabled != nil {
			button = append(button, h.DisabledIf(o.Disabled))
		}
		if tab.Leading != nil {
			button = append(button, h.Span(railLeading.Sheet(), h.Aria("hidden", "true"), tab.Leading(ctx)))
		} else if tab.Icon != "" {
			button = append(button, glyph(tab.Icon))
		}
		button = append(button, tab.Attrs...)
		button = append(button, h.Span(tab.Label.Node(ctx)), text(ctx, tab.Badge, "span", tabBadge.Sheet()))
		list = append(list, h.Button(button...))

		active := func(t *rx.Track) bool { return tabs.ActiveIndex(t) == i }
		panel := []h.Item{tabPanel.Sheet(), tabs.Panel(i), h.TabIndex(0), h.Attr("data-inset", string(o.PanelInset)), h.BindAttr("data-active", flag(active))}
		if o.KeepMounted {
			panel = append(panel, feedback.Enter(o.Common, func(t *rx.Track) bool { return active(t) }, "fade"), content(ctx, tab.Body))
		} else {
			panel = append(panel, anim.If(active, o.Transition(trans), func(ctx context.Context) h.Node { return content(ctx, tab.Body) }))
		}
		panels = append(panels, h.Div(panel...))
	}
	if slide {
		list = append(list, h.Span(tabMark.Sheet(), h.Ref(&markRef), h.Aria("hidden", "true"), h.Data("tab-mark", "true"),
			h.OnMount(func(context.Context, *h.ElRef) {
				slider.place(&listRef, &markRef, tabs.ActiveIndexSignal().Peek(), false)
				slider.observe(&listRef, &markRef, func() int { return tabs.ActiveIndexSignal().Peek() })
			})))
	}
	outer := box(ctx, o.Common, id, tabsRoot.Sheet())
	if o.Vertical {
		outer = append(outer, h.Attr("data-vertical", "true"))
	}
	outer = append(outer, h.Div(list...), hint(ctx, o.Common, id))
	return o.Themed(h.Div(append(outer, panels...)...), true)
}
