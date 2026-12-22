package widgets

import (
	"context"
	"slices"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// SelectionAction is a button of a SelectionBar, or a menu of commands when
// Children is set. A menu's own ID is not reported: each entry reports its ID.
type SelectionAction struct {
	Action
	Children []MenuEntry
}

// SelectionBarOpts parameterises SelectionBar.
type SelectionBarOpts struct {
	kit.Common
	Label    kit.Text             // names the group; "Selection actions" when unset
	Selected *rx.Signal[[]string] // the keys chosen; the signal a DataTable or a RecordRow takes
	Open     *rx.Signal[bool]     // selecting is on, also with nothing selected yet
	All      rx.Getter[[]string]  // every key that can be chosen, for "Select all"; nil hides the button
	Count    func(n int) kit.Text // the count's words; "3 selected" when unset
	// Commands are the buttons and menus, enabled while something is selected. The
	// field is not called Actions, which AGENTS.md reserves for a []Action.
	Commands []SelectionAction
	// Fixed puts the bar at the bottom edge of the screen below the medium
	// breakpoint, above the safe area and above a BottomBar, and leaves room for it
	// at the end of the page. From the medium width up it sits where it is placed.
	Fixed    bool
	OnAction func(id string, keys []string) // an action or a menu entry ran, with the keys chosen
}

var (
	selectionBarStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-xs) var(--fw-space-sm); box-sizing: border-box; min-width: 0; max-width: 100%; padding: var(--fw-space-xs) var(--fw-space-md); font-size: var(--c-text); color: var(--fw-fg); background: var(--fw-surface); border: var(--fw-line-clear); border-radius: var(--fw-radius-md)"),
			css.AttrSel(`[data-open="false"]`, css.Decls("display: none")),
			css.AttrSel(`[data-fixed="true"]`, css.Media(ds.BelowMD, css.Decls("position: fixed; inset-inline: 0; inset-block-end: var(--w-bottom-bar-space, var(--fw-inset-bar)); z-index: var(--fw-z-sticky); padding-inline: max(var(--fw-space-md), env(safe-area-inset-left)) max(var(--fw-space-md), env(safe-area-inset-right)); padding-block-end: calc(var(--fw-space-xs) + var(--w-selection-safe, env(safe-area-inset-bottom))); border-radius: 0; border-inline: none; border-block-end: none"))))
	}}
	selectionBarCount = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: 1 1 auto; min-width: 0; font-weight: var(--fw-weight-semibold); font-variant-numeric: tabular-nums; overflow-wrap: anywhere"))
	}}
	selectionBarButtons = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-xs); min-width: 0"))
	}}
)

// SelectionBar is the bar for the chosen rows of any list: it says how many are
// chosen, offers "Select all", and holds the actions and menus that act on them.
// Below the medium width a Fixed bar sits at the bottom edge, so it stays in view
// while the person selects further down the page. The count is a polite live
// region, and the actions are disabled while nothing is chosen. Escape closes the
// bar, unless a menu, popup or dialog used the key first, and gives the focus back
// to where selecting began. A key that leaves All also leaves the selection.
func SelectionBar(ctx context.Context, o SelectionBarOpts) h.Node {
	if ds.Dev {
		warn("SelectionBar", o.Common, o.problems())
	}
	if o.Open == nil || o.Selected == nil {
		return h.Fragment()
	}
	id := o.ElementID(ctx, "selectionbar")
	selected, open := o.Selected, o.Open
	name := o.Label
	if name.Zero() {
		name = kit.Msg("wg.selectionbar.label")
	}
	if every := o.All; every != nil {
		rx.WatchSync(ctx, func(t *rx.Track) {
			all := every(t)
			now := selected.Peek()
			if kept := slices.DeleteFunc(slices.Clone(now), func(key string) bool { return !slices.Contains(all, key) }); len(kept) != len(now) {
				selected.Set(kept)
			}
		})
	}
	var origin focusHolder
	rx.WatchSync(ctx, func(t *rx.Track) {
		if open.Get(t) {
			origin = focusNow()
		}
	})
	chosen := func(t *rx.Track) int { return len(selected.Get(t)) }
	idle := func(t *rx.Track) bool { return o.IsDisabled(t) || chosen(t) == 0 }
	report := func(action string) {
		if o.OnAction != nil {
			o.OnAction(action, slices.Clone(selected.Peek()))
		}
	}
	close := func() {
		open.Set(false)
		origin.restore()
	}

	allChosen := func(t *rx.Track) bool {
		all, now := o.All(t), selected.Get(t)
		return len(all) > 0 && !slices.ContainsFunc(all, func(key string) bool { return !slices.Contains(now, key) })
	}
	words := func(key string) rx.Getter[string] { return kit.Msg(key).Getter(ctx) }
	count := func(t *rx.Track) string {
		n := chosen(t)
		if o.Count != nil {
			return o.Count(n).Getter(ctx)(t)
		}
		key := "wg.selectionbar.count.other"
		switch n {
		case 0:
			key = "wg.selectionbar.count.none"
		case 1:
			key = "wg.selectionbar.count.one"
		}
		return kit.Msg(key, i18n.Str("n", strconv.Itoa(n))).Getter(ctx)(t)
	}

	ref := &h.ElRef{}
	items := box(ctx, o.Common, id, selectionBarStyle.Sheet())
	items = append(items, h.Ref(ref), h.Role("group"), h.Data("selection-bar", "true"), h.Data("fixed", strconv.FormatBool(o.Fixed)), h.BindAttr("data-open", flag(open.Get)))
	if o.AriaLabel.Zero() {
		items = append(items, name.Attr(ctx, "aria-label"))
	}
	// A menu or popup that is open takes Escape, and so does a dialog, which makes
	// the bar inert. A menu closes on the key before it reaches the document, so the
	// capture phase sees it still open; a popup that used the key has prevented it.
	claimed := false
	items = append(items,
		h.OnDocument("keydown", func(e h.Event) {
			claimed = e.Key() == "Escape" && ref.Closest("body").Find(`[aria-haspopup][aria-expanded="true"]`).IsConnected()
		}, h.Capture()),
		h.OnDocument("keydown", func(e h.Event) {
			if e.Key() != "Escape" || claimed || e.DefaultPrevented() || e.IsComposing() || !open.Peek() || ref.Closest("[inert]").IsConnected() {
				return
			}
			e.PreventDefault()
			close()
		}))
	if o.Fixed {
		items = append(items, h.OnMount(func(ctx context.Context, el *h.ElRef) { publishSelectionBarSpace(ctx, el) }))
	}

	items = append(items, h.Span(selectionBarCount.Sheet(), h.Role("status"), h.Aria("live", "polite"), h.Aria("atomic", "true"), h.Text(count)))
	if o.All != nil {
		common := smaller(o.Common)
		common.Disabled = func(t *rx.Track) bool { return o.IsDisabled(t) || len(o.All(t)) == 0 }
		clear, every := words("wg.selectionbar.clear"), words("wg.selectionbar.all")
		items = append(items, kit.Button(ctx, kit.ButtonOpts{Common: common, Variant: kit.Ghost,
			Label: kit.Fn(func(t *rx.Track) string {
				if allChosen(t) {
					return clear(t)
				}
				return every(t)
			}),
			OnClick: func() {
				if allChosen(rx.Untracked()) {
					selected.Set([]string{})
					return
				}
				selected.Set(slices.Clone(o.All(rx.Untracked())))
			}}))
	}
	buttons := []h.Item{selectionBarButtons.Sheet()}
	for _, a := range o.Commands {
		a := a
		disabled := a.Disabled
		a.Disabled = func(t *rx.Track) bool { return idle(t) || disabled != nil && disabled(t) }
		if len(a.Children) == 0 {
			buttons = append(buttons, actions(ctx, []Action{a.Action}, kit.Common{Size: o.Size, SizeFn: o.SizeFn}, nil, report)...)
			continue
		}
		common := kit.Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: a.Disabled, Attrs: a.Attrs}
		buttons = append(buttons, h.Item(Menu(ctx, MenuOpts{Common: common, Label: a.Label, Icon: a.Icon, Leading: a.Leading, Variant: a.Variant,
			Items: a.Children, Placement: a11y.TopEnd, OnSelect: report})))
	}
	if len(buttons) > 1 {
		items = append(items, h.Div(buttons...))
	}
	items = append(items, kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Label: kit.Msg("wg.selectionbar.close"), Variant: kit.Ghost, IconOnly: true, Icon: "\u00d7", OnClick: close}))
	return o.Themed(h.Div(items...), true)
}

// problems are the checks of SelectionBarOpts.
func (o SelectionBarOpts) problems() []string {
	var p []string
	if o.Open == nil {
		p = append(p, "Open is nil, so the bar never shows")
	}
	if o.Selected == nil {
		p = append(p, "Selected is nil, so there is nothing to count")
	}
	if len(o.Commands) == 0 {
		p = append(p, "Commands is empty, so the bar only counts")
	}
	for _, a := range o.Commands {
		name := strconv.Quote(a.ID)
		if a.Label.Zero() {
			p = append(p, "action "+name+" has no Label")
		}
		if len(a.Children) == 0 && a.ID == "" {
			p = append(p, "an action has no ID, so OnAction cannot tell it from the others")
		}
		if len(a.Children) > 0 && a.Href != "" {
			p = append(p, "action "+name+" has Children and Href; a menu is not a link")
		}
	}
	return p
}
