package widgets

import (
	"context"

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
	ID        string
	Label     kit.Text
	Icon      string
	Shortcut  string // shown as a hint; bind the key yourself
	Disabled  rx.Getter[bool]
	Checked   rx.Getter[bool] // non-nil makes it a checkable item
	Radio     bool            // with Checked: one choice of an exclusive group
	Tone      Tone            // ToneDanger for destructive commands
	Separator bool            // a rule before the next command
	Heading   bool            // Label titles the commands after it
	OnSelect  func()
}

func (e MenuEntry) command() bool { return !e.Separator && !e.Heading }

// MenuOpts parameterises Menu.
type MenuOpts struct {
	kit.Common
	Label        kit.Text
	Icon         string
	Leading      func(context.Context) h.Node // an icon drawn by the caller, such as an SVG, in place of Icon
	IconOnly     bool
	Variant      kit.Variant
	NoCaret      bool
	Items        []MenuEntry
	Placement    a11y.Placement // a11y.BottomStart by default
	MatchWidth   bool           // at least as wide as the trigger
	NoLoop       bool           // arrow keys stop at the first and last item
	OnSelect     func(id string)
	OnOpenChange func(open bool)
}

var (
	menuStyle = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("min-width: max(var(--fw-size-menu), var(--c-pop-w, 0)); max-height: var(--fw-size-sheet); overflow-y: auto; margin: 0; padding: var(--fw-space-2xs); list-style: none", floating.Sheet())
	}}
	menuRow = ds.Lazy{Build: func() css.Sheet {
		return sized("display: flex; align-items: center; gap: var(--fw-space-sm); min-height: var(--c-icon); padding: var(--fw-space-2xs) var(--fw-space-sm); border-radius: var(--fw-radius-sm); cursor: pointer; white-space: nowrap",
			motion(css.Transition("var(--fw-transition-fill)")),
			pointerHover("background: var(--fw-subtle-hover)"), ds.FocusRing, css.FocusVisible(ds.Decl("outline-offset: calc(-1 * var(--fw-focus-width))")...),
			ds.Attr(`[data-tone="danger"]`, "color: var(--fw-rose)"),
			ds.Attr(`[aria-disabled="true"]`, disabledLook), ds.Touch())
	}}
	menuLead = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: inline-block; width: var(--fw-text-lg); flex: none; text-align: center")
	}}
	menuHint = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("font-family: var(--fw-font-code); font-size: var(--fw-text-xs); color: var(--w-hint, var(--fw-muted))")
	}}
	menuSep = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("height: var(--fw-border-width); margin: var(--fw-space-2xs) 0; background: var(--fw-border)")
	}}
	menuHeading = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("padding: var(--fw-space-2xs) var(--fw-space-sm); font-size: var(--fw-text-xs); font-weight: var(--fw-weight-semibold); color: var(--fw-muted)")
	}}
)

// menuModel turns entries into the framework's items. before[i] holds the
// headings and separators drawn above command i.
func menuModel(ctx context.Context, entries []MenuEntry, report func(id string)) (items []a11y.MenuItem, commands []MenuEntry, before [][]MenuEntry) {
	var pending []MenuEntry
	for _, e := range entries {
		e := e
		if !e.command() {
			pending = append(pending, e)
			continue
		}
		items = append(items, a11y.MenuItem{Label: e.Label.Resolve(ctx), DisabledFn: e.Disabled, CheckedFn: e.Checked, OnSelect: func() {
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

// menuRows draws the items of an open menu. item gives the framework's
// attributes for command i.
func menuRows(ctx context.Context, commands []MenuEntry, before [][]MenuEntry, item func(int) h.Item) []h.Item {
	lead := false
	for _, e := range commands {
		lead = lead || e.Icon != "" || e.Checked != nil
	}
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
		if e.Radio && e.Checked != nil {
			// The framework's menu only knows the checkbox role (FW-024); this role comes
			// after its attributes, so it is the one that stays.
			row = append(row, h.Role("menuitemradio"))
		}
		if e.Tone != ToneNeutral {
			row = append(row, e.Tone.attr())
		}
		switch {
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
		case lead:
			row = append(row, glyph(e.Icon, menuLead.Sheet()))
		}
		row = append(row, h.Span(grow.Sheet(), e.Label.Node(ctx)))
		if e.Shortcut != "" {
			row = append(row, h.Span(menuHint.Sheet(), h.Aria("hidden", "true"), h.T(e.Shortcut)))
		}
		rows = append(rows, h.Li(row...))
	}
	return rows
}

// menuPanel is the popup of a button menu, mounted while open.
func menuPanel(menu *a11y.Menu, commands []MenuEntry, before [][]MenuEntry, anchor *h.ElRef, at a11y.Placement, match bool, mode rx.Getter[string]) h.Node {
	return anim.If(menu.OpenSignal().Get, anim.Fade(anim.WithDuration(ds.Duration("--fw-duration-fast"))), func(ctx context.Context) h.Node {
		attrs := []h.Item{menuStyle.Sheet(), menu.Menu(), h.Attr("data-size", "md")}
		if mode != nil {
			attrs = append(attrs, h.BindAttr("data-theme", mode))
		}
		attrs = append(attrs, place(ctx, anchor, at, match)...)
		return h.Ul(append(attrs, menuRows(ctx, commands, before, menu.Item)...)...)
	})
}

// Menu is a button that opens a list of commands, with full keyboard support:
// arrows, Home, End, type-ahead and Escape.
func Menu(ctx context.Context, o MenuOpts) h.Node {
	o.ID = o.ElementID(ctx, "menu")
	return perLocale(ctx, func(ctx context.Context) h.Node { return menu(ctx, o) })
}

func menu(ctx context.Context, o MenuOpts) h.Node {
	if ds.Dev {
		p := entryProblems(o.Items)
		if o.Label.Zero() && o.AriaLabel.Zero() {
			p = append(p, "the button has no name; set Label or AriaLabel")
		}
		warn("Menu", o.Common, p)
	}
	id := o.ElementID(ctx, "menu")
	items, commands, before := menuModel(ctx, o.Items, o.OnSelect)
	loop := !o.NoLoop
	menu := a11y.NewMenu(ctx, a11y.MenuOptions{Items: items, Loop: &loop, OnOpenChange: o.OnOpenChange})
	anchor := &h.ElRef{}
	opts := kit.ButtonOpts{
		Common: kit.Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, AriaLabel: o.AriaLabel, Attrs: append([]h.Item{menu.Trigger(), h.Data("menu", id)}, o.Attrs...)},
		Label:  o.Label, Icon: o.Icon, Leading: o.Leading, IconOnly: o.IconOnly, Variant: o.Variant,
	}
	if o.Icon == "" && o.Leading == nil && !o.NoCaret && !o.IconOnly {
		opts.Icon, opts.IconPos = "\u25be", kit.IconEnd
	}
	return o.Themed(h.Span(fit.Sheet(), h.ID(id), h.Ref(anchor), o.SizeAttr(),
		kit.Button(ctx, opts),
		menuPanel(menu, commands, before, anchor, o.Placement, o.MatchWidth, o.Mode)), false)
}

// ContextMenuOpts parameterises ContextMenu.
type ContextMenuOpts struct {
	kit.Common
	Target       func(context.Context) h.Node // the area that has the menu
	Label        kit.Text                     // names the area, for keyboard users
	Items        []MenuEntry
	OnSelect     func(id string)
	OnOpenChange func(open bool)
}

var (
	contextArea = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: block; min-width: 0; border-radius: var(--fw-radius-md); -webkit-touch-callout: default", ds.FocusRing)
	}}
	contextPin = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("position: fixed; left: var(--c-x); top: var(--c-y); width: 0; height: 0; pointer-events: none")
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
	items, commands, before := menuModel(ctx, o.Items, o.OnSelect)
	cm := a11y.NewContextMenu(ctx, a11y.ContextMenuOptions{Items: items, OnOpenChange: o.OnOpenChange})
	name := o.Label
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
	}
	area := func(ctx context.Context, trigger h.Item) h.Node {
		attrs := []h.Item{contextArea.Sheet(), h.Role("group"), trigger}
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
	open := func(t *rx.Track) bool { return cm.IsOpen(t) }
	popup := anim.If(open, anim.Fade(anim.WithDuration(ds.Duration("--fw-duration-fast"))), func(ctx context.Context) h.Node {
		pin := &h.ElRef{}
		attrs := []h.Item{menuStyle.Sheet(), cm.List(), o.SizeAttr()}
		if o.Mode != nil {
			attrs = append(attrs, h.BindAttr("data-theme", o.Mode))
		}
		attrs = append(attrs, place(ctx, pin, a11y.BottomStart, false)...)
		return h.Fragment(
			h.Span(contextPin.Sheet(), h.Aria("hidden", "true"), h.Ref(pin),
				css.BindPx("--c-x", func(t *rx.Track) float64 { return cm.Position(t).X }),
				css.BindPx("--c-y", func(t *rx.Track) float64 { return cm.Position(t).Y })),
			h.Ul(append(attrs, menuRows(ctx, commands, before, cm.Item)...)...))
	})
	return o.Themed(h.Div(root.Sheet(), h.ID(id), o.SizeAttr(), target, hint(ctx, o.Common, id), popup), true)
}

// BarMenu is one menu of a Menubar.
type BarMenu struct {
	ID    string
	Label kit.Text
	Items []MenuEntry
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
		return sized("display: flex; flex-wrap: wrap; gap: var(--fw-space-2xs); padding: var(--fw-space-2xs); background: var(--fw-surface); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md)")
	}}
	barItem = ds.Lazy{Build: func() css.Sheet {
		return plainButton("min-height: var(--c-icon); padding: var(--fw-space-2xs) var(--fw-space-sm); border-radius: var(--fw-radius-sm)",
			pointerHover("background: var(--fw-subtle-hover)"), ds.Attr(`[aria-expanded="true"]`, "background: var(--fw-fg); color: var(--fw-bg)"))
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
		})
		menus[i] = a11y.NewMenu(ctx, a11y.MenuOptions{Items: items, OnOpenChange: func(open bool) {
			if o.OnOpenChange != nil {
				o.OnOpenChange(m.ID, open)
			}
		}})
	}
	bar := a11y.NewMenubar(ctx, a11y.MenubarOptions{Menus: menus, Label: o.Label.Resolve(ctx)})
	items := []h.Item{barStyle.Sheet(), bar.Bar(), h.ID(id), o.SizeAttr()}
	name := o.Label
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
	}
	items = append(items, name.Attr(ctx, "aria-label"))
	items = append(items, o.Attrs...)
	for i, m := range o.Menus {
		anchor := &h.ElRef{}
		button := []h.Item{barItem.Sheet(), h.Type("button"), o.SizeAttr(), bar.TriggerWrap(i), menus[i].Trigger(), m.Label.Node(ctx)}
		if o.Disabled != nil {
			button = append(button, h.DisabledIf(o.Disabled))
		}
		items = append(items, h.Span(fit.Sheet(), h.Ref(anchor), h.Role("none"), h.Button(button...),
			menuPanel(menus[i], commands[i], before[i], anchor, a11y.BottomStart, false, o.Mode)))
	}
	return o.Themed(h.Div(root.Sheet(), o.SizeAttr(), h.Div(items...), hint(ctx, o.Common, id)), true)
}
