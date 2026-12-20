package widgets

import (
	"context"
	"github.com/monstercameron/GoWebFrameWerks/css"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// TabVariant is how the tab strip looks.
type TabVariant string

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
	Icon     string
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
	Vertical    bool // tabs beside the panel
	Manual      bool // arrows move focus, Enter or Space opens
	Block       bool // tabs share the whole width
	NoLoop      bool // arrow keys stop at the first and last tab
	KeepMounted bool // build every panel once and hide the others, keeping their state
	OnChange    func(id string)
}

var (
	tabsRoot = ds.Lazy{Build: func() css.Sheet {
		return sized("display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0; max-width: 100%; font-size: var(--c-text); color: var(--fw-fg)",
			ds.Attr(`[data-vertical="true"]`, "flex-direction: row; align-items: flex-start; flex-wrap: wrap"))
	}}
	tabList = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; gap: var(--fw-space-2xs); min-width: 0; max-width: 100%; overflow-x: auto",
			ds.Attr(`[data-variant="line"]`, "border-bottom: var(--fw-line-subtle)"),
			ds.Attr(`[data-variant="boxed"]`, "gap: 0; border-bottom: var(--fw-line-default)"),
			ds.Attr(`[data-variant="pill"]`, "padding: var(--fw-space-2xs); background: var(--fw-surface-alt); border-radius: var(--fw-radius-md)"),
			ds.Attr(`[aria-orientation="vertical"]`, "flex-direction: column; overflow-x: visible; flex: none; border-bottom: none"))
	}}
	tabButton = ds.Lazy{Build: func() css.Sheet {
		return plainButton("flex: none; display: inline-flex; align-items: center; justify-content: center; gap: var(--fw-space-xs); min-height: var(--c-icon); padding: var(--fw-space-2xs) var(--fw-space-sm); white-space: nowrap; font-weight: var(--fw-weight-medium); border-bottom: var(--fw-border-width-accent) solid transparent; color: var(--fw-muted)",
			ds.Hover("color: var(--fw-fg); background: var(--fw-subtle-hover)"),
			ds.Attr(`[data-block="true"]`, "flex: 1"),
			ds.Attr(`[data-variant="line"]`, "--w-on-line: var(--fw-fg)"),
			ds.Attr(`[data-variant="pill"]`, "border-radius: var(--fw-radius-sm); border-bottom: none; --w-on-fg: var(--fw-bg); --w-on-bg: var(--fw-fg)"),
			ds.Attr(`[data-variant="boxed"]`, "border: var(--fw-line-clear); border-radius: var(--fw-radius-md) var(--fw-radius-md) 0 0; --w-on-bg: var(--fw-surface); --w-on-edge: var(--fw-border-strong); --w-on-line: var(--fw-surface)"),
			ds.Attr(`[aria-selected="true"]`, "color: var(--w-on-fg, var(--fw-fg)); background: var(--w-on-bg, transparent); border-color: var(--w-on-edge, transparent); border-bottom-color: var(--w-on-line, transparent)"))
	}}
	tabBadge = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("min-width: var(--fw-size-badge); padding: 0 var(--fw-space-2xs); font-size: var(--fw-text-xs); text-align: center; border-radius: var(--fw-radius-full); background: var(--fw-surface-alt); color: var(--fw-fg)")
	}}
	tabPanel = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("flex: 1; min-width: 0; overflow-wrap: break-word", ds.FocusRing, ds.Attr(`[data-active="false"]`, "display: none"))
	}}
)

// Tabs shows one panel at a time, chosen from a row or column of tabs.
func Tabs(ctx context.Context, o TabsOpts) h.Node {
	o.ID = o.ElementID(ctx, "tabs")
	o.Value = signal(o.Value, "")
	return perLocale(ctx, func(ctx context.Context) h.Node { return tabs(ctx, o) })
}

func tabs(ctx context.Context, o TabsOpts) h.Node {
	if ds.Dev {
		warn("Tabs", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "tabs")
	variant := string(o.Variant)
	if variant == "" {
		variant = "line"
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

	list := []h.Item{tabList.Sheet(), tabs.List(), h.Attr("data-variant", variant)}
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
		button := []h.Item{tabButton.Sheet(), h.Type("button"), o.SizeAttr(), tabs.Tab(i), h.Attr("data-variant", variant)}
		if o.Block {
			button = append(button, h.Attr("data-block", "true"))
		}
		if o.Disabled != nil {
			button = append(button, h.DisabledIf(o.Disabled))
		}
		if tab.Icon != "" {
			button = append(button, glyph(tab.Icon))
		}
		button = append(button, tab.Attrs...)
		button = append(button, h.Span(tab.Label.Node(ctx)), text(ctx, tab.Badge, "span", tabBadge.Sheet()))
		list = append(list, h.Button(button...))

		active := func(t *rx.Track) bool { return tabs.ActiveIndex(t) == i }
		panel := []h.Item{tabPanel.Sheet(), tabs.Panel(i), h.TabIndex(0), h.BindAttr("data-active", flag(active))}
		if o.KeepMounted {
			panel = append(panel, content(ctx, tab.Body))
		} else {
			panel = append(panel, anim.If(active, trans, func(ctx context.Context) h.Node { return content(ctx, tab.Body) }))
		}
		panels = append(panels, h.Div(panel...))
	}
	outer := box(ctx, o.Common, id, tabsRoot.Sheet())
	if o.Vertical {
		outer = append(outer, h.Attr("data-vertical", "true"))
	}
	outer = append(outer, h.Div(list...), hint(ctx, o.Common, id))
	return o.Themed(h.Div(append(outer, panels...)...), true)
}
