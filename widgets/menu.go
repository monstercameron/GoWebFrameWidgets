package widgets

import (
	"context"
	"slices"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// MenuEntry is one row of a menu: a command, a checkable command, a heading or
// a separator. A checkable command with Radio set is one choice of an
// exclusive group, such as the language: put the choices next to each other,
// give each a Checked that is true only while it is the one in force, and set
// Radio on every one of them. Screen readers then say "radio button" and not
// "checkbox", which is what WAI-ARIA asks of an exclusive choice.
type MenuEntry struct {
	ID        string // stable callback identifier, not a DOM ID
	Label     kit.Text
	Icon      string                       // a glyph, drawn as text, such as "✓"; not an IconName
	Leading   func(context.Context) h.Node // an icon drawn by the caller, such as an SVG, in place of Icon; hidden from assistive tech
	Shortcut  string                       // shown as a hint; bind the key yourself
	Disabled  rx.Getter[bool]
	Checked   rx.Getter[bool] // non-nil makes it a checkable item
	Radio     bool            // with Checked: one choice of an exclusive group
	Tone      Tone            // ToneDanger for destructive commands
	Separator bool            // a rule before the next command
	Heading   bool            // Label titles the commands after it
	OnSelect  func()
	Children  []MenuEntry // opens a nested menu; this entry is never selected, and choosing one of them closes every menu
	Attrs     []h.Item    // extra attributes of the row, such as lang and dir for a name in another language
}

func (e MenuEntry) command() bool { return !e.Separator && !e.Heading }

// MenuOpts parameterises Menu.
type MenuOpts struct {
	kit.Common
	Label        kit.Text
	Icon         string                       // a glyph, drawn as text; for a drawn icon use Leading with Icon
	Leading      func(context.Context) h.Node // an icon drawn by the caller, such as an SVG, in place of Icon
	IconOnly     bool
	Variant      kit.Variant
	NoCaret      bool
	Items        []MenuEntry
	TriggerID    string         // ID of the trigger button; Common.ID remains the wrapper ID
	SubmenuGap   MenuSubmenuGap // spacing between a parent row and its submenu
	Placement    a11y.Placement // a11y.BottomStart by default
	MatchWidth   bool           // at least as wide as the trigger
	NoLoop       bool           // arrow keys stop at the first and last item
	OnSelect     func(id string)
	OnOpenChange func(open bool)
}

// MenuSubmenuGap selects a design-token spacing for a nested menu.
type MenuSubmenuGap string

const (
	// MenuSubmenuGapSm uses the smallest submenu separation token.
	MenuSubmenuGapSm MenuSubmenuGap = "sm"
	// MenuSubmenuGapMd uses the default submenu separation token.
	MenuSubmenuGapMd MenuSubmenuGap = "md"
	// MenuSubmenuGapLg uses the larger submenu separation token.
	MenuSubmenuGapLg MenuSubmenuGap = "lg"
)

var (
	menuStyle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(floating.Sheet(), css.Decls("min-width: max(var(--fw-size-menu), var(--c-pop-w, 0)); max-width: calc(100vw - 2 * var(--fw-space-sm)); max-height: var(--fw-size-sheet); overflow-y: auto; overflow-x: auto; margin: 0; padding: var(--fw-space-2xs); list-style: none"))
	}}
	menuRow = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: flex; align-items: center; gap: var(--fw-space-sm); min-height: var(--c-icon); padding: var(--fw-space-2xs) var(--fw-space-sm); border-radius: var(--fw-radius-sm); cursor: pointer; white-space: nowrap"),
			motion(css.Transition("var(--fw-transition-fill)")),
			pointerHover(css.Decls("background: var(--fw-subtle-hover)")), ds.FocusRing, css.FocusVisible(css.Decls("outline-offset: calc(-1 * var(--fw-focus-width))")),
			css.AttrSel(`[data-tone="danger"]`, css.Decls("color: var(--fw-rose)")),
			css.AttrSel(`[aria-disabled="true"]`, css.Decls(disabledLook)), ds.Touch())
	}}
	menuLead = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-block; width: var(--fw-text-lg); flex: none; text-align: center"))
	}}
	menuHint = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-family: var(--fw-font-code); font-size: var(--fw-text-xs); color: var(--w-hint, var(--fw-muted))"))
	}}
	menuSep = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("height: var(--fw-border-width); margin: var(--fw-space-2xs) 0; background: var(--fw-border)"))
	}}
	menuHeading = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("padding: var(--fw-space-2xs) var(--fw-space-sm); font-size: var(--fw-text-xs); font-weight: var(--fw-weight-semibold); color: var(--fw-muted)"))
	}}
)

// menuModel turns entries into the framework's items. before[i] holds the
// headings and separators drawn above command i. done, for a nested menu, runs
// first when one is chosen: it closes the menus above and gives the focus back,
// which the framework does only for the menu the entry is in.
func menuModel(ctx context.Context, entries []MenuEntry, report func(id string), done func()) (items []a11y.MenuItem, commands []MenuEntry, before [][]MenuEntry) {
	var pending []MenuEntry
	for _, e := range entries {
		e := e
		if !e.command() {
			pending = append(pending, e)
			continue
		}
		items = append(items, a11y.MenuItem{Label: e.Label.Resolve(ctx), DisabledFn: e.Disabled, CheckedFn: e.Checked, Radio: e.Radio, OnSelect: func() {
			if len(e.Children) != 0 {
				return
			}
			if done != nil {
				done()
			}
			if e.OnSelect != nil {
				e.OnSelect()
			}
			if report != nil {
				report(e.ID)
			}
		}})
		commands, before, pending = append(commands, e), append(before, pending), nil
	}
	return items, commands, before
}

// menuHasLead reports whether the rows of one panel keep a column for an icon
// or a check, so that their labels line up. Each nested panel is judged by its
// own commands.
func menuHasLead(commands []MenuEntry) bool {
	return slices.ContainsFunc(commands, func(e MenuEntry) bool { return e.Icon != "" || e.Leading != nil || e.Checked != nil })
}

// menuRows draws the items of an open menu. item gives the framework's
// attributes for command i.
func menuRows(ctx context.Context, commands []MenuEntry, before [][]MenuEntry, item func(int) h.Item) []h.Item {
	lead := menuHasLead(commands)
	var rows []h.Item
	for i, e := range commands {
		e := e
		for _, b := range before[i] {
			if b.Heading {
				rows = append(rows, h.Li(menuHeading.Sheet(), h.Role("presentation"), b.Label.Node(ctx)))
			} else {
				rows = append(rows, h.Li(menuSep.Sheet(), h.Role("separator")))
			}
		}
		row := []h.Item{menuRow.Sheet(), item(i), h.Attr("data-size", "md")}
		row = append(row, e.Attrs...)
		if e.Tone != ToneNeutral {
			row = append(row, e.Tone.attr())
		}
		switch {
		case e.Checked != nil && e.Leading != nil:
			mark := "\u2713"
			if e.Radio {
				mark = "\u25cf"
			}
			row = append(row, h.Span(menuLead.Sheet(), h.Aria("hidden", "true"), h.IfElse(e.Checked,
				func(context.Context) h.Node { return h.T(mark) },
				func(ctx context.Context) h.Node { return h.Span(railLeading.Sheet(), e.Leading(ctx)) })))
		case e.Checked != nil:
			mark := "\u2713" // a dot, not a tick, marks the one choice of a radio group
			if e.Radio {
				mark = "\u25cf"
			}
			row = append(row, h.Span(menuLead.Sheet(), h.Aria("hidden", "true"), h.Text(func(t *rx.Track) string {
				if e.Checked(t) {
					return mark
				}
				return e.Icon
			})))
		case e.Leading != nil:
			row = append(row, h.Span(menuLead.Sheet(), railLeading.Sheet(), h.Aria("hidden", "true"), e.Leading(ctx)))
		case lead:
			row = append(row, glyph(e.Icon, menuLead.Sheet()))
		}
		row = append(row, h.Span(grow.Sheet(), e.Label.Node(ctx)))
		if len(e.Children) != 0 {
			row = append(row, h.Span(menuHint.Sheet(), h.Aria("hidden", "true"), h.T("›")))
		}
		if e.Shortcut != "" {
			row = append(row, h.Span(menuHint.Sheet(), h.Aria("hidden", "true"), h.T(e.Shortcut)))
		}
		rows = append(rows, h.Li(row...))
	}
	return rows
}

// menuPanel is the popup of a button menu, mounted while open. done closes the
// menu and focuses its button, for the entries of the menus nested in it.
func menuPanel(menu *a11y.Menu, commands []MenuEntry, before [][]MenuEntry, anchor *h.ElRef, at a11y.Placement, match bool, mode rx.Getter[string], triggerID, gap string, report func(string), done func(), common kit.Common) h.Node {
	return menuPanelAt(menu, commands, before, anchor, at, match, mode, triggerID, "--fw-space-2xs", gap, nil, report, done, nil, common)
}

func menuPanelAt(menu *a11y.Menu, commands []MenuEntry, before [][]MenuEntry, anchor *h.ElRef, at a11y.Placement, match bool, mode rx.Getter[string], triggerID, offset, gap string, parent *h.ElRef, report func(string), done func(), size h.Item, common kit.Common) h.Node {
	tr := common.Transition(anim.Fade(anim.WithDuration(ds.Duration("--fw-duration-fast"))))
	// A retained WAAPI transform makes the scrolling menu a containing block
	// even when its computed transform is none (Werks #118). Play movement
	// with backwards fill and let Presence own a non-transforming exit.
	var entrance anim.Transition
	if len(tr.Enter) > 0 && (tr.Enter[0]["transform"] != "" || tr.Enter[0]["translate"] != "" || tr.Enter[0]["scale"] != "") {
		entrance = tr
		tr.Enter = nil
		tr.Exit = ds.FadeTrans.Exit
	}
	return anim.Presence(menu.OpenSignal().Get, tr, func(ctx context.Context, phase rx.Read[anim.Phase]) h.Node {
		if size == nil {
			size = h.Attr("data-size", "md")
		}
		forward, back := "ArrowRight", "ArrowLeft"
		if rtl(ctx) {
			forward, back = back, forward
		}
		attrs := []h.Item{menuStyle.Sheet(), menu.Menu(), size}
		if triggerID != "" {
			attrs = append(attrs, h.Aria("labelledby", triggerID))
		}
		if mode != nil {
			attrs = append(attrs, h.BindAttr("data-theme", mode))
		}
		attrs = append(attrs, placeOffsetWith(ctx, phase, anchor, at, match, offset, entrance, parent != nil)...)
		if parent != nil {
			// Handle Escape before the framework menu and keep navigation
			// from bubbling to ancestor menus.
			attrs = append(attrs, h.On("keydown", func(e h.Event) {
				if e.CtrlKey() || e.MetaKey() || e.AltKey() {
					return
				}
				if e.Key() == "Escape" || e.Key() == back {
					e.PreventDefault()
					e.StopPropagation()
					menu.Close()
					parent.Focus()
				}
			}, h.Capture()), h.OnKeyDown(func(e h.Event) { e.StopPropagation() }), h.OnClick(func(e h.Event) { e.StopPropagation() }))
		}
		rows := menuRows(ctx, commands, before, menu.Item)
		lead := menuHasLead(commands)
		nestedRefs := make([]*h.ElRef, len(commands))
		rowIndex := 0
		for i, e := range commands {
			rowIndex += len(before[i])
			if len(e.Children) == 0 {
				rowIndex++
				continue
			}
			child := submenuModel(ctx, e.Children, report, done)
			ref := &h.ElRef{}
			nestedRefs[i] = ref
			arrow := "›" // the browser mirrors it in right-to-left text
			shortcut := h.Fragment()
			if e.Shortcut != "" {
				shortcut = h.Span(menuHint.Sheet(), h.Aria("hidden", "true"), h.T(e.Shortcut))
			}
			icon := h.Fragment()
			if e.Leading != nil {
				icon = h.Span(menuLead.Sheet(), railLeading.Sheet(), h.Aria("hidden", "true"), e.Leading(ctx))
			} else if lead {
				icon = glyph(e.Icon, menuLead.Sheet())
			}
			// Keep the popup outside its trigger's event path. Selecting a
			// leaf can synchronously unmount the popup before bubbling ends.
			triggerItems := []h.Item{menuRow.Sheet(), h.ID(child.TriggerID()), h.Role("menuitem"), h.Ref(ref)}
			triggerItems = append(triggerItems, e.Attrs...)
			triggerItems = append(triggerItems, h.OnMount(func(_ context.Context, el *h.ElRef) {
				if menu.OpenSignal().Peek() && menu.ActiveIndexSignal().Peek() == i {
					el.Focus()
				}
			}), h.BindAttr("tabindex", func(t *rx.Track) string {
				if menu.ActiveIndex(t) == i {
					return "0"
				}
				return "-1"
			}), h.Aria("controls", child.ID()), h.Aria("haspopup", "menu"),
				h.BindAttr("aria-expanded", func(t *rx.Track) string {
					if child.OpenSignal().Get(t) {
						return "true"
					}
					return "false"
				}),
				h.BindAttr("aria-disabled", func(t *rx.Track) string {
					if e.Disabled != nil && e.Disabled(t) {
						return "true"
					}
					return "false"
				}),
				h.On("mouseenter", func(_ h.Event) { menu.ActiveIndexSignal().Set(i) }), h.On("click", func(_ h.Event) {
					if e.Disabled == nil || !e.Disabled(rx.Untracked()) {
						child.Show()
					}
				}), h.OnKeyDown(func(ev h.Event) {
					if ev.Key() == forward || ev.Key() == "Enter" || ev.Key() == " " {
						if e.Disabled == nil || !e.Disabled(rx.Untracked()) {
							ev.PreventDefault()
							ev.StopPropagation()
							child.Show()
						}
					}
					if ev.Key() == "Escape" && child.OpenSignal().Peek() {
						ev.PreventDefault()
						ev.StopPropagation()
						child.Close()
						ref.Focus()
					}
					if ev.Key() == back && child.OpenSignal().Peek() {
						ev.PreventDefault()
						ev.StopPropagation()
						child.Close()
						ref.Focus()
					}
				}),
				icon, h.Span(grow.Sheet(), e.Label.Node(ctx)), shortcut, h.Span(menuHint.Sheet(), h.Aria("hidden", "true"), h.T(arrow)))
			rows[rowIndex] = h.Li(h.Role("presentation"), h.Div(triggerItems...), submenuPanel(ctx, child, e.Children, ref, mode, gap, report, func() {
				child.Close()
				done()
			}, common))
			rowIndex++
		}
		attrs = append(attrs, h.OnKeyDown(func(e h.Event) {
			switch e.Key() {
			case "ArrowDown", "ArrowUp", "Home", "End":
				idx := menu.ActiveIndex(rx.Untracked())
				if idx >= 0 && idx < len(nestedRefs) && nestedRefs[idx] != nil {
					nestedRefs[idx].Focus()
				}
			}
		}))
		return h.Ul(append(attrs, rows...)...)
	})
}

func submenuModel(ctx context.Context, entries []MenuEntry, report func(string), done func()) *a11y.Menu {
	items, _, _ := menuModel(ctx, entries, report, done)
	return a11y.NewMenu(ctx, a11y.MenuOptions{Items: items})
}

func submenuPanel(ctx context.Context, menu *a11y.Menu, entries []MenuEntry, anchor *h.ElRef, mode rx.Getter[string], gap string, report func(string), done func(), common kit.Common) h.Node {
	_, commands, before := menuModel(ctx, entries, report, nil)
	return menuPanelAt(menu, commands, before, anchor, submenuPlacement(), false, mode, "", gap, gap, anchor, report, done, nil, common)
}

func submenuGap(g MenuSubmenuGap) string {
	switch g {
	case MenuSubmenuGapSm:
		return "--fw-space-2xs"
	case MenuSubmenuGapLg:
		return "--fw-space-sm"
	default:
		return "--fw-space-xs"
	}
}

func submenuPlacement() a11y.Placement {
	return a11y.RightStart
}

// Menu is a button that opens a list of commands, with full keyboard support:
// arrows, Home, End, type-ahead and Escape.
func Menu(ctx context.Context, o MenuOpts) h.Node {
	o.ID = o.ElementID(ctx, "menu")
	return perLocale(ctx, func(ctx context.Context) h.Node { return menu(ctx, o, o.Motion) })
}

func menu(ctx context.Context, o MenuOpts, triggerMotion kit.Motion) h.Node {
	if ds.Dev {
		p := entryProblems(o.Items)
		if o.Label.Zero() && o.AriaLabel.Zero() {
			p = append(p, "the button has no name; set Label or AriaLabel")
		}
		warn("Menu", o.Common, p)
	}
	id := o.ElementID(ctx, "menu")
	items, commands, before := menuModel(ctx, o.Items, o.OnSelect, nil)
	loop := !o.NoLoop
	menu := a11y.NewMenu(ctx, a11y.MenuOptions{TriggerID: o.TriggerID, Items: items, Loop: &loop, OnOpenChange: o.OnOpenChange})
	checkGlyph(o.Icon)
	anchor := &h.ElRef{}
	opts := kit.ButtonOpts{
		Common: kit.Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, AriaLabel: o.AriaLabel, Motion: triggerMotion, Attrs: append([]h.Item{menu.Trigger(), h.Data("menu", id)}, o.Attrs...)},
		Label:  o.Label, Icon: o.Icon, Leading: o.Leading, IconOnly: o.IconOnly, Variant: o.Variant,
	}
	if o.Icon == "" && o.Leading == nil && !o.NoCaret && !o.IconOnly {
		opts.Icon, opts.IconPos = "\u25be", kit.IconEnd
	}
	return o.Themed(h.Span(fit.Sheet(), h.ID(id), h.Ref(anchor), o.SizeAttr(),
		kit.Button(ctx, opts),
		menuPanel(menu, commands, before, anchor, o.Placement, o.MatchWidth, o.Mode, o.TriggerID, submenuGap(o.SubmenuGap), o.OnSelect, func() {
			menu.Close()
			if button := anchor.Find("button"); button != nil {
				button.Focus()
			}
		}, o.Common)), false)
}

// ContextMenuOpts parameterises ContextMenu.
type ContextMenuOpts struct {
	kit.Common
	Target       func(context.Context) h.Node // the area that has the menu
	Label        kit.Text                     // names the area, for keyboard users
	Items        []MenuEntry
	TriggerID    string
	TargetStyle  ContextTargetStyle
	Placement    a11y.Placement // a11y.BottomStart by default
	Offset       string         // spacing token; defaults to --fw-space-2xs
	OnSelect     func(id string)
	OnOpenChange func(open bool)
}

// ContextTargetStyle selects a token-based target surface treatment.
type ContextTargetStyle uint8

const (
	// ContextTargetPlain keeps the target's own presentation.
	ContextTargetPlain ContextTargetStyle = iota
	// ContextTargetOutlined adds a surface, border and token spacing.
	ContextTargetOutlined
	// ContextTargetInset uses the alternate surface and a subtle border.
	ContextTargetInset
)

var (
	contextArea = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: block; min-width: 0; border-radius: var(--fw-radius-md); -webkit-touch-callout: default"), ds.FocusRing)
	}}
	contextOutlined = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("padding: var(--fw-space-md); background: var(--fw-surface); border: var(--fw-line-default); border-radius: var(--fw-radius-md)"))
	}}
	contextInset = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("padding: var(--fw-space-md); background: var(--fw-surface-alt); border: var(--fw-line-subtle); border-radius: var(--fw-radius-sm)"))
	}}
	contextPin = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: fixed; left: var(--c-x); top: var(--c-y); width: 0; height: 0; pointer-events: none"))
	}}
)

// ContextMenu opens a list of commands where an area is right clicked, long
// pressed on touch, or with the menu key or Shift+F10 while it has focus.
func ContextMenu(ctx context.Context, o ContextMenuOpts) h.Node {
	o.ID = o.ElementID(ctx, "ctx")
	return perLocale(ctx, func(ctx context.Context) h.Node { return contextMenu(ctx, o) })
}

func contextMenu(ctx context.Context, o ContextMenuOpts) h.Node {
	if ds.Dev {
		p := entryProblems(o.Items)
		if o.Target == nil {
			p = append(p, "Target is nil, so there is nothing to right click")
		}
		if o.Label.Zero() && o.AriaLabel.Zero() {
			p = append(p, "the area has no name; set Label or AriaLabel")
		}
		warn("ContextMenu", o.Common, p)
	}
	id := o.ElementID(ctx, "ctx")
	items, commands, before := menuModel(ctx, o.Items, o.OnSelect, nil)
	cm := a11y.NewContextMenu(ctx, a11y.ContextMenuOptions{Items: items, OnOpenChange: o.OnOpenChange})
	name := o.Label
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
	}
	areaRef := &h.ElRef{}
	area := func(ctx context.Context, trigger h.Item) h.Node {
		attrs := []h.Item{contextArea.Sheet(), h.Role("group"), h.Ref(areaRef), trigger}
		if o.TriggerID != "" {
			attrs = append(attrs, h.ID(o.TriggerID))
		}
		if o.TargetStyle == ContextTargetOutlined {
			attrs = append(attrs, contextOutlined.Sheet())
		}
		if o.TargetStyle == ContextTargetInset {
			attrs = append(attrs, contextInset.Sheet())
		}
		if !name.Zero() {
			attrs = append(attrs, name.Attr(ctx, "aria-label"))
		}
		attrs = append(attrs, o.Attrs...)
		return h.Div(append(attrs, content(ctx, o.Target))...)
	}
	target := h.IfElse(o.Disabled, func(ctx context.Context) h.Node {
		return area(ctx, h.Aria("disabled", "true"))
	}, func(ctx context.Context) h.Node {
		return area(ctx, h.Group(h.TabIndex(0), cm.Trigger()))
	})
	if o.Disabled != nil {
		rx.WatchSync(ctx, func(t *rx.Track) {
			if o.Disabled(t) {
				cm.Menu().Close()
			}
		})
	}
	// Keep the anchor mounted between openings. Creating it inside the panel's
	// presence transition can measure a detached node at the viewport origin.
	pin := &h.ElRef{}
	anchor := h.Span(contextPin.Sheet(), h.Aria("hidden", "true"), h.Ref(pin),
		css.BindPx("--c-x", func(t *rx.Track) float64 { return cm.Position(t).X }),
		css.BindPx("--c-y", func(t *rx.Track) float64 { return cm.Position(t).Y }))
	popup := menuPanelAt(cm.Menu(), commands, before, pin, o.Placement, false, o.Mode, o.TriggerID, o.Offset, submenuGap(MenuSubmenuGapMd), nil, o.OnSelect, func() {
		cm.Menu().Close()
		areaRef.Focus()
	}, o.SizeAttr(), o.Common)
	rootItems := append([]h.Item{root.Sheet(), h.ID(id), o.SizeAttr()}, o.MotionItems()...)
	return o.Themed(h.Div(append(rootItems, target, hint(ctx, o.Common, id), anchor, popup)...), true)
}

// BarMenu is one menu of a Menubar.
type BarMenu struct {
	ID         string
	Label      kit.Text
	Items      []MenuEntry
	Disabled   rx.Getter[bool]
	Placement  a11y.Placement
	MatchWidth bool
	TriggerID  string
}

// MenubarOpts parameterises Menubar.
type MenubarOpts struct {
	kit.Common
	Label        kit.Text // accessible name of the bar
	Menus        []BarMenu
	OnSelect     func(menu, item string)
	OnOpenChange func(menu string, open bool)
}

var (
	barStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: flex; flex-wrap: wrap; gap: var(--fw-space-2xs); padding: var(--fw-space-2xs); background: var(--fw-surface); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md)"))
	}}
	barItem = ds.Lazy{Build: func() css.Sheet {
		return plainButton(css.Decls("min-height: var(--c-icon); padding: var(--fw-space-2xs) var(--fw-space-sm); border-radius: var(--fw-radius-sm)"),
			pointerHover(css.Decls("background: var(--fw-subtle-hover)")), css.AttrSel(`[aria-expanded="true"]`, css.Decls("background: var(--fw-fg); color: var(--fw-bg)")))
	}}
)

// Menubar is a row of menus, as in a desktop application: left and right move
// along the bar, down opens a menu.
func Menubar(ctx context.Context, o MenubarOpts) h.Node {
	o.ID = o.ElementID(ctx, "bar")
	return perLocale(ctx, func(ctx context.Context) h.Node { return menubar(ctx, o) })
}

func menubar(ctx context.Context, o MenubarOpts) h.Node {
	if ds.Dev {
		var p []string
		if len(o.Menus) == 0 {
			p = append(p, "Menus is empty")
		}
		for _, m := range o.Menus {
			p = append(p, entryProblems(m.Items)...)
		}
		if o.Label.Zero() && o.AriaLabel.Zero() {
			p = append(p, "has no accessible name; set Label or AriaLabel")
		}
		warn("Menubar", o.Common, p)
	}
	id := o.ElementID(ctx, "bar")
	menus := make([]*a11y.Menu, len(o.Menus))
	commands := make([][]MenuEntry, len(o.Menus))
	before := make([][][]MenuEntry, len(o.Menus))
	for i, m := range o.Menus {
		m := m
		var items []a11y.MenuItem
		items, commands[i], before[i] = menuModel(ctx, m.Items, func(item string) {
			if o.OnSelect != nil {
				o.OnSelect(m.ID, item)
			}
		}, nil)
		menus[i] = a11y.NewMenu(ctx, a11y.MenuOptions{TriggerID: m.TriggerID, Items: items, OnOpenChange: func(open bool) {
			if o.OnOpenChange != nil {
				o.OnOpenChange(m.ID, open)
			}
		}})
		if m.Disabled != nil || o.Disabled != nil {
			menu := menus[i]
			rx.WatchSync(ctx, func(t *rx.Track) {
				locked := o.Disabled != nil && o.Disabled(t) || m.Disabled != nil && m.Disabled(t)
				if locked {
					menu.Close()
				}
			})
		}
	}
	bar := a11y.NewMenubar(ctx, a11y.MenubarOptions{Menus: menus, Label: o.Label.Resolve(ctx)})
	// The framework bar emits its own ID and cannot skip live disabled
	// triggers (Werks #113 and #114). Retain its menu and focus controllers.
	refs := make([]h.ElRef, len(menus))
	enabled := func(t *rx.Track, i int) bool {
		if i < 0 || i >= len(o.Menus) || o.IsDisabled(t) {
			return false
		}
		off := o.Menus[i].Disabled
		return off == nil || !off(t)
	}
	find := func(t *rx.Track, start, step int) int {
		for offset := 0; offset < len(menus); offset++ {
			i := (start + step*offset + len(menus)) % len(menus)
			if enabled(t, i) {
				return i
			}
		}
		return -1
	}
	rx.WatchSync(ctx, func(t *rx.Track) {
		current := bar.ActiveIndex(t)
		if !enabled(t, current) {
			bar.ActiveIndexSignal().Set(find(t, current+1, 1))
		}
	})
	keys := h.OnKeyDown(func(e h.Event) {
		if e.DefaultPrevented() || e.CtrlKey() || e.MetaKey() || e.AltKey() || e.IsComposing() {
			return
		}
		t := rx.Untracked()
		current := bar.ActiveIndex(t)
		if !enabled(t, current) {
			return
		}
		open := bar.IsAnyOpen(t)
		var next int
		switch e.Key() {
		case "ArrowRight", "ArrowLeft":
			step := 1
			if (e.Key() == "ArrowLeft") != rtl(ctx) {
				step = -1
			}
			next = find(t, current+step, step)
		case "Home", "End":
			if open {
				return
			}
			if e.Key() == "Home" {
				next = find(t, 0, 1)
			} else {
				next = find(t, len(menus)-1, -1)
			}
		default:
			if bar.HandleKeyDown(e.Key()) {
				e.PreventDefault()
			}
			return
		}
		e.PreventDefault()
		if next < 0 || next == current {
			return
		}
		if open {
			bar.OpenMenu(next)
			return
		}
		bar.ActiveIndexSignal().Set(next)
		refs[next].Focus()
	})
	items := append([]h.Item{barStyle.Sheet(), h.Role("menubar"), keys, h.ID(id), o.SizeAttr()}, o.MotionItems()...)
	name := o.Label
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
	}
	items = append(items, name.Attr(ctx, "aria-label"))
	items = append(items, o.Attrs...)
	for i, m := range o.Menus {
		anchor := &h.ElRef{}
		button := []h.Item{barItem.Sheet(), h.Type("button"), o.SizeAttr(), bar.TriggerWrap(i), menus[i].Trigger(), h.Ref(&refs[i]), m.Label.Node(ctx)}
		if m.Disabled != nil || o.Disabled != nil {
			locked := func(t *rx.Track) bool {
				return o.Disabled != nil && o.Disabled(t) || m.Disabled != nil && m.Disabled(t)
			}
			button = append(button, h.DisabledIf(locked), h.BindAttr("aria-disabled", func(t *rx.Track) string {
				if locked(t) {
					return "true"
				}
				return "false"
			}), h.BindAttr("tabindex", func(t *rx.Track) string {
				if locked(t) {
					return "-1"
				}
				if bar.ActiveIndex(t) == i {
					return "0"
				}
				return "-1"
			}))
		}
		items = append(items, h.Span(fit.Sheet(), h.Ref(anchor), h.Role("none"), h.Button(button...),
			menuPanel(menus[i], commands[i], before[i], anchor, m.Placement, m.MatchWidth, o.Mode, m.TriggerID, string(MenuSubmenuGapSm), func(item string) {
				if o.OnSelect != nil {
					o.OnSelect(m.ID, item)
				}
			}, func() {
				menus[i].Close()
				refs[i].Focus()
			}, o.Common)))
	}
	return o.Themed(h.Div(root.Sheet(), o.SizeAttr(), h.Div(items...), hint(ctx, o.Common, id)), true)
}
