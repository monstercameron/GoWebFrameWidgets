package widgets

import (
	"context"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// Command is one entry of a CommandPalette.
type Command struct {
	ID       string
	Label    kit.Text
	Group    kit.Text // shown beside the label
	Keywords string   // extra words that find it
	Shortcut string
	Disabled bool
	OnRun    func()
}

// PopupHeight selects a token-backed maximum height for command results.
type PopupHeight string

// Popup height presets. PopupHeightDefault preserves the standard popup size.
const (
	PopupHeightDefault PopupHeight = ""
	PopupHeightCompact PopupHeight = "compact"
	PopupHeightTall    PopupHeight = "tall"
)

// CommandOpts parameterises CommandPalette.
type CommandOpts struct {
	kit.Common
	Open         *rx.Signal[bool]
	TriggerLabel kit.Text // renders a button that opens it
	Hotkey       string   // for example "Control+k"; empty binds none
	Placeholder  kit.Text
	Empty        kit.Text // shown when nothing matches
	Commands     []Command
	Match        func(command Command, resolvedText, query string) bool // nil uses case-insensitive substring matching
	ListHeight   PopupHeight                                            // token-backed height of the scrollable results
	Portal       string
	OnOpenChange func(open bool)
	OnRun        func(id string)
}

var (
	paletteBox = ds.Lazy{Build: func() css.Sheet {
		return css.Style(surface.Sheet(), css.Decls("width: 100%; max-width: var(--fw-size-command); max-height: 100%; border-radius: var(--fw-radius-lg); gap: var(--fw-space-xs); padding: var(--fw-space-sm)"))
	}}
	paletteIn = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("width: 100%; box-sizing: border-box; min-height: var(--c-icon); padding: var(--c-pad); font: inherit; font-size: var(--fw-text-lg); color: var(--fw-fg); background: var(--fw-surface-elev); border: var(--fw-line-default); border-radius: var(--fw-radius-sm)"),
			motion(css.Transition("var(--fw-transition-focus)")), css.Focus(css.BorderColor("var(--fw-focus)")), ds.FocusRing)
	}}
	paletteUL = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; padding: 0; list-style: none; max-height: var(--fw-size-popup); overflow-y: auto"),
			css.AttrSel(`[data-list-height="compact"]`, css.Decls("max-height: var(--fw-size-table-compact)")),
			css.AttrSel(`[data-list-height="tall"]`, css.Decls("max-height: var(--fw-size-table-tall)")))
	}}
	paletteRow = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: flex; align-items: center; gap: var(--fw-space-sm); min-height: var(--c-icon); padding: var(--fw-space-2xs) var(--fw-space-sm); border-radius: var(--fw-radius-sm); cursor: pointer"),
			pointerHover(css.Decls("background: var(--fw-subtle-hover)")),
			css.AttrSel(`[data-active="true"]`, css.Decls("background: var(--fw-fg); color: var(--fw-bg); --w-hint: var(--fw-bg)")),
			css.AttrSel(`[aria-disabled="true"]`, css.Decls(disabledLook)))
	}}
)

func commandSearchText(command Command, ctx context.Context) string {
	text := command.Label.Resolve(ctx)
	if !command.Group.Zero() {
		text += " " + command.Group.Resolve(ctx)
	}
	if command.Keywords != "" {
		text += " " + command.Keywords
	}
	return strings.TrimSpace(text)
}

func commandDefaultMatch(resolvedText, query string) bool {
	return strings.Contains(strings.ToLower(resolvedText), strings.ToLower(strings.TrimSpace(query)))
}

// CommandPalette is a searchable list of everything the page can do, opened by a
// button or a keyboard shortcut.
func CommandPalette(ctx context.Context, o CommandOpts) h.Node {
	if ds.Dev {
		var p []string
		seen := map[string]bool{}
		for _, c := range o.Commands {
			if c.ID == "" || seen[c.ID] {
				p = append(p, "every Command needs its own ID")
				break
			}
			seen[c.ID] = true
		}
		if len(o.Commands) == 0 {
			p = append(p, "Commands is empty")
		}
		p = append(p, unknownValue("ListHeight", o.ListHeight, PopupHeightDefault, PopupHeightCompact, PopupHeightTall)...)
		if o.TriggerLabel.Zero() && o.Hotkey == "" && o.Open == nil {
			p = append(p, "nothing can open it; set TriggerLabel, Hotkey or Open")
		}
		warn("CommandPalette", o.Common, p)
	}
	id := o.ElementID(ctx, "cmd")
	open := signal(o.Open, false)
	portal := o.Portal
	if portal == "" {
		portal = DefaultPortal
	}
	dlg := a11y.NewDialog(ctx, a11y.DialogOptions{CloseOnBackdrop: true, OnOpenChange: func(v bool) {
		open.Set(v)
		if o.OnOpenChange != nil {
			o.OnOpenChange(v)
		}
	}})
	follow(ctx, open, dlg)
	order := newSurfaceOrder(ctx, dlg.IsOpen)
	disabled := func() bool { return o.IsDisabled(rx.Untracked()) }

	trigger := []h.Item{fit.Sheet(), o.SizeAttr(), when(!o.TriggerLabel.Zero(), func() h.Node {
		return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id, Motion: o.Motion, Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, Attrs: append([]h.Item{dlg.Trigger()}, o.Attrs...)},
			Label: o.TriggerLabel, Variant: kit.Secondary, Shortcut: o.Hotkey})
	})}
	if o.Hotkey != "" {
		trigger = append(trigger, h.Shortcut(o.Hotkey, func(h.Event) {
			if !disabled() {
				dlg.Toggle()
			}
		}))
	}

	label := o.AriaLabel
	if label.Zero() {
		label = kit.Msg("wg.commands")
	}
	placeholder := o.Placeholder
	if placeholder.Zero() {
		placeholder = kit.Msg("wg.search")
	}
	empty := o.Empty
	if empty.Zero() {
		empty = kit.Msg("wg.noresults")
	}

	palette := func(ctx context.Context) h.Node {
		order.part(ctx)
		byID := map[string]Command{}
		keywords := map[string]string{}
		opts := make([]a11y.ComboboxOption, len(o.Commands))
		for i, c := range o.Commands {
			opts[i] = a11y.ComboboxOption{Value: c.ID, Label: c.Label.Resolve(ctx), Disabled: c.Disabled}
			byID[c.ID] = c
			keywords[c.ID] = commandSearchText(c, ctx)
		}
		optionRefs := make([]h.ElRef, len(o.Commands))
		cb := a11y.NewCombobox(ctx, a11y.ComboboxOptions{Options: opts,
			Filter: func(opt a11y.ComboboxOption, q string) bool {
				c := byID[opt.Value]
				query := strings.ToLower(strings.TrimSpace(q))
				if o.Match != nil {
					return o.Match(c, keywords[opt.Value], query)
				}
				return commandDefaultMatch(keywords[opt.Value], query)
			},
			OnSelect: func(opt a11y.ComboboxOption) {
				c := byID[opt.Value]
				dlg.Close()
				if c.OnRun != nil {
					c.OnRun()
				}
				if o.OnRun != nil {
					o.OnRun(c.ID)
				}
			}})
		cb.Show()
		rx.WatchSync(ctx, func(t *rx.Track) {
			index := cb.ActiveIndex(t)
			if index >= 0 && index < len(optionRefs) {
				rx.AfterCommit(ctx, func() {
					optionRefs[index].ScrollIntoView(h.ScrollOpts{Block: "nearest", Inline: "nearest"})
				})
			}
		})
		// The list is always showing, so closing it closes the palette.
		rx.WatchSync(ctx, func(t *rx.Track) {
			if !cb.OpenSignal().Get(t) {
				rx.After(ctx, 0, dlg.Close)
			}
		})
		box := []h.Item{paletteBox.Sheet(), dlg.Dialog(), o.SizeAttr(), label.Attr(ctx, "aria-label"),
			h.H2(ds.SrOnly, dlg.Title(), label.Node(ctx)),
			h.P(ds.SrOnly, dlg.Desc(), placeholder.Node(ctx)),
			h.Input(paletteIn.Sheet(), h.Type("text"), cb.Input(), placeholder.Attr(ctx, "placeholder"), placeholder.Attr(ctx, "aria-label")),
			cb.Panel(func(i int, opt a11y.ComboboxOption) h.Node {
				c := byID[opt.Value]
				row := []h.Item{paletteRow.Sheet(), cb.Option(i), h.Ref(&optionRefs[i]), o.SizeAttr(),
					h.BindAttr("data-active", flag(func(t *rx.Track) bool { return cb.ActiveIndex(t) == i }))}
				if opt.Disabled {
					row = append(row, h.Aria("disabled", "true"))
				}
				row = append(row, h.Span(grow.Sheet(), h.T(opt.Label)))
				if !c.Group.Zero() {
					row = append(row, h.Span(menuHint.Sheet(), c.Group.Node(ctx)))
				}
				if c.Shortcut != "" {
					row = append(row, h.Span(menuHint.Sheet(), h.Aria("hidden", "true"), h.T(c.Shortcut)))
				}
				return h.Li(row...)
			}, paletteUL.Sheet(), h.Attr("data-list-height", string(o.ListHeight))),
			anim.IfInOut(func(t *rx.Track) bool { return len(cb.Filtered(t)) == 0 }, o.Transition(ds.FadeTrans), anim.Transition{}, func(context.Context) h.Node {
				return h.P(subStyle.Sheet(), h.Role("status"), empty.Node(ctx))
			}),
		}
		return h.Div(box...)
	}

	// The combobox copies its labels, so it is built afresh each time it opens,
	// in the language of the moment.
	overlay := h.Portal(portal, func(context.Context) h.Node {
		var mode h.Item = h.Fragment()
		if o.Mode != nil {
			mode = h.BindAttr("data-theme", o.Mode)
		}
		return h.Div(mode, order.holder(), reachable(dlg.IsOpen),
			anim.If(dlg.IsOpen, backdropMotion(o.Common), func(ctx context.Context) h.Node {
				order.part(ctx)
				return h.Div(scrim.Sheet(), pressable(), dlg.Backdrop())
			}),
			h.Div(layer.Sheet(), h.Attr("data-top", "true"),
				anim.If(dlg.IsOpen, o.Transition(ds.FadeTrans), palette)))
	})
	return h.Fragment(h.Span(trigger...), overlay)
}
