package widgets

import (
	"context"
	"slices"
	"strconv"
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
	Leading  func(context.Context) h.Node // an icon drawn by the caller, such as an SVG; hidden from assistive tech
	Group    kit.Text                     // shown beside the label, or as a heading when GroupHeadings is set
	Keywords string                       // extra words that find it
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
	// CommandsFn supplies commands dynamically and takes precedence over Commands
	// when non-nil. It is read when the palette opens and reactively while open.
	CommandsFn rx.Getter[[]Command]
	Match      func(command Command, resolvedText, query string) bool // nil uses case-insensitive substring matching
	// Rank orders matching commands from highest score to lowest; ties preserve
	// the original order of Commands. It runs for empty queries as well.
	Rank func(command Command, resolvedText, query string) int
	// GroupHeadings renders a non-focusable heading above each consecutive run
	// of commands sharing a non-empty Group instead of repeating it on each row.
	// When Rank interleaves groups, a heading appears above each run.
	GroupHeadings bool
	ListHeight    PopupHeight // token-backed height of the scrollable results
	Portal        string
	OnOpenChange  func(open bool)
	OnRun         func(id string)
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

type resolvedCommand struct {
	command    Command
	label      string
	group      string
	searchText string
	rev        uint64
}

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

// commandFilterAndRank filters commands with match (or default substring match)
// and stably sorts them from highest rank score to lowest when rank is non-nil.
func commandFilterAndRank(entries []resolvedCommand, rawQuery string, match func(Command, string, string) bool, rank func(Command, string, string) int) []resolvedCommand {
	query := strings.ToLower(strings.TrimSpace(rawQuery))
	var out []resolvedCommand
	for _, entry := range entries {
		ok := false
		if match != nil {
			ok = match(entry.command, entry.searchText, query)
		} else {
			ok = commandDefaultMatch(entry.searchText, query)
		}
		if ok {
			out = append(out, entry)
		}
	}
	if rank != nil && len(out) > 1 {
		scores := make(map[string]int, len(out))
		for _, entry := range out {
			scores[entry.command.ID] = rank(entry.command, entry.searchText, query)
		}
		slices.SortStableFunc(out, func(a, b resolvedCommand) int {
			sa, sb := scores[a.command.ID], scores[b.command.ID]
			if sa > sb {
				return -1
			}
			if sa < sb {
				return 1
			}
			return 0
		})
	}
	return out
}

func commandFirstEnabled(list []resolvedCommand) int {
	for i, e := range list {
		if !e.command.Disabled {
			return i
		}
	}
	return -1
}

func commandStepEnabled(list []resolvedCommand, current, step int) int {
	n := len(list)
	if n == 0 {
		return -1
	}
	if current < 0 || current >= n {
		if step >= 0 {
			return commandFirstEnabled(list)
		}
		for i := n - 1; i >= 0; i-- {
			if !list[i].command.Disabled {
				return i
			}
		}
		return -1
	}
	for off := 1; off <= n; off++ {
		i := (current + step*off + n) % n
		if !list[i].command.Disabled {
			return i
		}
	}
	return -1
}

// commandHasLead reports whether any command in list supplies a Leading icon.
func commandHasLead(list []resolvedCommand) bool {
	return slices.ContainsFunc(list, func(e resolvedCommand) bool { return e.command.Leading != nil })
}

// CommandPalette is a searchable list of everything the page can do, opened by a
// button or a keyboard shortcut.
func CommandPalette(ctx context.Context, o CommandOpts) h.Node {
	if ds.Dev {
		var p []string
		if o.CommandsFn != nil && len(o.Commands) > 0 {
			p = append(p, "Commands and CommandsFn are both set; CommandsFn wins")
		}
		if o.CommandsFn == nil {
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
		listID := id + "-list"
		query := rx.New("")
		var cmdRev uint64
		type commandSource struct {
			rev  uint64
			cmds []Command
		}
		source := rx.NewMemoEqual(ctx, nil, func(t *rx.Track) commandSource {
			cmdRev++
			if o.CommandsFn != nil {
				return commandSource{rev: cmdRev, cmds: o.CommandsFn(t)}
			}
			return commandSource{rev: cmdRev, cmds: o.Commands}
		})
		filtered := rx.NewMemoEqual(ctx, nil, func(t *rx.Track) []resolvedCommand {
			src := source.Get(t)
			entries := make([]resolvedCommand, len(src.cmds))
			for i, c := range src.cmds {
				g := ""
				if !c.Group.Zero() {
					g = c.Group.Resolve(ctx)
				}
				entries[i] = resolvedCommand{
					command:    c,
					label:      c.Label.Resolve(ctx),
					group:      g,
					searchText: commandSearchText(c, ctx),
					rev:        src.rev,
				}
			}
			return commandFilterAndRank(entries, query.Get(t), o.Match, o.Rank)
		})
		active := rx.New(commandFirstEnabled(filtered.Get(rx.Untracked())))
		refsByID := map[string]*h.ElRef{}
		findCmd := func(cmdID string) (Command, bool) {
			for _, e := range filtered.Get(rx.Untracked()) {
				if e.command.ID == cmdID {
					return e.command, true
				}
			}
			return Command{}, false
		}
		run := func(c Command) {
			dlg.Close()
			if c.OnRun != nil {
				c.OnRun()
			}
			if o.OnRun != nil {
				o.OnRun(c.ID)
			}
		}
		rx.WatchSync(ctx, func(t *rx.Track) {
			list := filtered.Get(t)
			idx := active.Peek()
			if idx < 0 || idx >= len(list) || list[idx].command.Disabled {
				active.Set(commandFirstEnabled(list))
			}
		})
		rx.WatchSync(ctx, func(t *rx.Track) {
			idx := active.Get(t)
			list := filtered.Get(t)
			if idx >= 0 && idx < len(list) {
				cmdID := list[idx].command.ID
				rx.AfterCommit(ctx, func() {
					if ref := refsByID[cmdID]; ref != nil {
						ref.ScrollIntoView(h.ScrollOpts{Block: "nearest", Inline: "nearest"})
					}
				})
			}
		})
		type indexedCommand struct {
			entry resolvedCommand
			index int
		}
		rows := func(t *rx.Track) []indexedCommand {
			list := filtered.Get(t)
			out := make([]indexedCommand, len(list))
			for i, e := range list {
				out[i] = indexedCommand{entry: e, index: i}
			}
			return out
		}
		hasLead := func(t *rx.Track) bool { return commandHasLead(filtered.Get(t)) }
		inputID := id + "-input"
		inputRef := &h.ElRef{}
		box := []h.Item{paletteBox.Sheet(), dlg.Dialog(), o.SizeAttr(), label.Attr(ctx, "aria-label"),
			h.H2(ds.SrOnly, dlg.Title(), label.Node(ctx)),
			h.P(ds.SrOnly, dlg.Desc(), placeholder.Node(ctx)),
			h.Label(ds.SrOnly, h.HtmlFor(inputID), placeholder.Node(ctx)),
			h.Input(paletteIn.Sheet(), h.ID(inputID), h.Type("text"), h.Ref(inputRef),
				h.Role("combobox"), h.Aria("expanded", "true"), h.Aria("autocomplete", "list"), h.Aria("controls", listID),
				h.BindAttr("aria-activedescendant", func(t *rx.Track) string {
					idx := active.Get(t)
					list := filtered.Get(t)
					if idx < 0 || idx >= len(list) {
						return ""
					}
					return listID + "-opt-" + strconv.Itoa(idx)
				}),
				h.BindValueFn(query.Get, nil),
				h.OnInput(func(e h.Event) {
					query.Set(e.Value())
					active.Set(commandFirstEnabled(filtered.Get(rx.Untracked())))
				}),
				h.OnKeyDown(func(e h.Event) {
					if e.IsComposing() {
						return
					}
					list := filtered.Get(rx.Untracked())
					switch e.Key() {
					case "ArrowDown":
						e.PreventDefault()
						if next := commandStepEnabled(list, active.Peek(), 1); next >= 0 {
							active.Set(next)
						}
					case "ArrowUp":
						e.PreventDefault()
						if next := commandStepEnabled(list, active.Peek(), -1); next >= 0 {
							active.Set(next)
						}
					case "Home":
						if len(list) > 0 {
							e.PreventDefault()
							if next := commandFirstEnabled(list); next >= 0 {
								active.Set(next)
							}
						}
					case "End":
						if len(list) > 0 {
							e.PreventDefault()
							if next := commandStepEnabled(list, 0, -1); next >= 0 {
								active.Set(next)
							}
						}
					case "Enter":
						idx := active.Peek()
						if idx >= 0 && idx < len(list) && !list[idx].command.Disabled {
							e.PreventDefault()
							run(list[idx].command)
						}
					}
				}),
				h.OnMount(func(context.Context, *h.ElRef) { inputRef.Focus() }),
				placeholder.Attr(ctx, "placeholder")),
			h.Ul(paletteUL.Sheet(), h.ID(listID), h.Role("listbox"), h.Attr("data-list-height", string(o.ListHeight)),
				h.ForSlice(rows, func(r indexedCommand) string { return r.entry.command.ID }, func(a, b indexedCommand) bool {
					return a.index == b.index && a.entry.rev == b.entry.rev && a.entry.label == b.entry.label && a.entry.group == b.entry.group && a.entry.command.Disabled == b.entry.command.Disabled && a.entry.command.Shortcut == b.entry.command.Shortcut
				}, func(ctx context.Context, row rx.Read[indexedCommand], pos rx.Read[int]) h.Node {
					cmdID := row.Peek().entry.command.ID
					ref := &h.ElRef{}
					refsByID[cmdID] = ref
					rx.OnCleanup(ctx, func() {
						if refsByID[cmdID] == ref {
							delete(refsByID, cmdID)
						}
					})
					type commandLead struct {
						rev uint64
						fn  func(context.Context) h.Node
					}
					lead := rx.NewMemoEqual(ctx, func(a, b commandLead) bool {
						return a.rev == b.rev && (a.fn == nil) == (b.fn == nil)
					}, func(t *rx.Track) commandLead {
						cur := row.Get(t).entry
						return commandLead{rev: cur.rev, fn: cur.command.Leading}
					})
					showHeading := func(t *rx.Track) bool {
						if !o.GroupHeadings {
							return false
						}
						cur := row.Get(t)
						if cur.entry.group == "" {
							return false
						}
						i := pos.Get(t)
						list := filtered.Get(t)
						if i <= 0 || i >= len(list) {
							return cur.entry.group != ""
						}
						return list[i-1].group != cur.entry.group
					}
					isActive := func(t *rx.Track) bool { return active.Get(t) == pos.Get(t) }
					optItems := []h.Item{paletteRow.Sheet(),
						h.BindAttr("id", func(t *rx.Track) string { return listID + "-opt-" + strconv.Itoa(pos.Get(t)) }),
						h.Role("option"), o.SizeAttr(),
						h.BindAttr("aria-selected", flag(isActive)),
						h.BindAttr("data-active", flag(isActive)),
						h.BindAttr("aria-disabled", func(t *rx.Track) string {
							if row.Get(t).entry.command.Disabled {
								return "true"
							}
							return ""
						}),
						h.On("mouseenter", func(h.Event) {
							if cur, ok := findCmd(cmdID); ok && !cur.Disabled {
								active.Set(pos.Peek())
							}
						}),
						h.Click(func() {
							if cur, ok := findCmd(cmdID); ok && !cur.Disabled {
								run(cur)
							}
						}),
						h.Ref(ref),
						h.If(hasLead, func(ctx context.Context) h.Node {
							return redrawn(lead, func(ctx context.Context, l commandLead) h.Node {
								if l.fn != nil {
									return h.Span(menuLead.Sheet(), railLeading.Sheet(), h.Aria("hidden", "true"), l.fn(ctx))
								}
								return h.Span(menuLead.Sheet(), h.Aria("hidden", "true"))
							})
						}),
						h.Span(grow.Sheet(), h.Text(func(t *rx.Track) string { return row.Get(t).entry.label })),
					}
					if !o.GroupHeadings {
						optItems = append(optItems, h.If(func(t *rx.Track) bool { return row.Get(t).entry.group != "" }, func(context.Context) h.Node {
							return h.Span(menuHint.Sheet(), h.Text(func(t *rx.Track) string { return row.Get(t).entry.group }))
						}))
					}
					optItems = append(optItems, h.If(func(t *rx.Track) bool { return row.Get(t).entry.command.Shortcut != "" }, func(context.Context) h.Node {
						return h.Span(menuHint.Sheet(), h.Aria("hidden", "true"), h.Text(func(t *rx.Track) string { return row.Get(t).entry.command.Shortcut }))
					}))
					return h.Fragment(
						h.If(showHeading, func(context.Context) h.Node {
							return h.Li(menuHeading.Sheet(), h.Role("presentation"), h.Text(func(t *rx.Track) string { return row.Get(t).entry.group }))
						}),
						h.Li(optItems...),
					)
				})),
			anim.IfInOut(func(t *rx.Track) bool { return len(filtered.Get(t)) == 0 }, o.Transition(ds.FadeTrans), anim.Transition{}, func(context.Context) h.Node {
				return h.P(subStyle.Sheet(), h.Role("status"), empty.Node(ctx))
			}),
		}
		return h.Div(box...)
	}

	// Commands and labels are resolved afresh each time the palette opens,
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
