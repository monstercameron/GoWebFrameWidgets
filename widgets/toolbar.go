package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// ToolItem is a button, a toggle or a separator in a Toolbar.
type ToolItem struct {
	ID        string
	Label     kit.Text
	Icon      string             // a glyph, drawn as text, such as "✓"; not an IconName
	Pressed   *rx.Signal[bool]   // non-nil makes it a toggle
	Choice    *rx.Signal[string] // shared by items that select one ID exclusively; takes precedence over Pressed
	Disabled  rx.Getter[bool]
	Separator bool
	OnClick   func()
}

// ToolbarOpts parameterises Toolbar.
type ToolbarOpts struct {
	kit.Common
	Label    kit.Text
	Items    []ToolItem
	Vertical bool
	IconOnly bool        // show icons; the labels name the buttons
	Variant  kit.Variant // Secondary, Ghost or Danger; Ghost when unset
	NoLoop   bool
	GroupGap Gap // extra token spacing around separators, in either orientation
	OnAction func(id string)
}

var (
	toolStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: inline-flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-2xs); width: fit-content; max-width: 100%; padding: var(--fw-space-2xs); background: var(--fw-surface); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md)"),
			css.AttrSel(`[aria-orientation="vertical"]`, css.Decls("flex-direction: column; align-items: stretch")))
	}}
	toolSep = ds.Lazy{Build: func() css.Sheet {
		return css.Style(append([]css.Rule{css.Decls("align-self: stretch; width: var(--fw-border-width); background: var(--fw-border)")}, append([]css.Rule{css.AttrSel(`[data-vertical="true"]`, css.Decls("width: auto; height: var(--fw-border-width)"))},
			toolGroupGapRules()...)...)...)
	}}
)

func toolGroupGapRules() []css.Rule {
	// Transparent separator padding expands the group gap without moving the
	// toolbar's outer edges or changing the ordinary tool spacing.
	return []css.Rule{
		css.AttrSel(`[data-group-gap="xs"]`, css.Decls("padding-inline: var(--fw-space-xs)")),
		css.AttrSel(`[data-group-gap="sm"]`, css.Decls("padding-inline: var(--fw-space-sm)")),
		css.AttrSel(`[data-group-gap="lg"]`, css.Decls("padding-inline: var(--fw-space-lg)")),
		css.AttrSel(`[data-group-gap="xl"]`, css.Decls("padding-inline: var(--fw-space-xl)")),
		css.AttrSel(`[data-group-gap-vertical="xs"]`, css.Decls("padding-block: var(--fw-space-xs); padding-inline: 0")),
		css.AttrSel(`[data-group-gap-vertical="sm"]`, css.Decls("padding-block: var(--fw-space-sm); padding-inline: 0")),
		css.AttrSel(`[data-group-gap-vertical="lg"]`, css.Decls("padding-block: var(--fw-space-lg); padding-inline: 0")),
		css.AttrSel(`[data-group-gap-vertical="xl"]`, css.Decls("padding-block: var(--fw-space-xl); padding-inline: 0")),
	}
}

// Toolbar groups commands into one tab stop; the arrow keys move between them.
func Toolbar(ctx context.Context, o ToolbarOpts) h.Node {
	if ds.Dev {
		warn("Toolbar", o.Common, o.problems())
	}
	var buttons []ToolItem
	for _, it := range o.Items {
		if !it.Separator {
			buttons = append(buttons, it)
		}
	}
	id := o.ElementID(ctx, "tools")
	variant := o.Variant
	if variant == kit.Primary {
		variant = kit.Ghost
	}
	orientation, vertical := a11y.OrientationHorizontal, "false"
	if o.Vertical {
		orientation, vertical = a11y.OrientationVertical, "true"
	}
	loop := !o.NoLoop
	off := func(i int, t *rx.Track) bool {
		return o.IsDisabled(t) || buttons[i].Disabled != nil && buttons[i].Disabled(t)
	}
	name := o.Label
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
	}
	bar := a11y.NewToolbar(ctx, a11y.ToolbarOptions{Count: len(buttons), Label: name.Resolve(ctx), Orientation: orientation, Loop: &loop, DisabledFn: off})
	// Toolbar() supplies an unconditional ID (Werks #113). Item retains
	// the framework keyboard and focus bindings.
	items := append(o.MotionItems(), toolStyle.Sheet(), h.Role("toolbar"), h.Aria("orientation", orientation.String()), h.ID(id), o.SizeAttr(), name.Attr(ctx, "aria-label"))
	items = append(items, o.Attrs...)
	n := 0
	for _, it := range o.Items {
		it := it
		if it.Separator {
			verticalGap := ""
			if o.Vertical {
				verticalGap = string(o.GroupGap)
			}
			items = append(items, h.Span(toolSep.Sheet(), h.Role("separator"), h.Attr("data-vertical", vertical), h.Attr("data-group-gap", string(o.GroupGap)), h.Attr("data-group-gap-vertical", verticalGap)))
			continue
		}
		i := n
		n++
		checkGlyph(it.Icon)
		opts := kit.ButtonOpts{
			Common: kit.Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: func(t *rx.Track) bool { return off(i, t) }, Attrs: []h.Item{bar.Item(i)}},
			Label:  it.Label, Icon: it.Icon, IconOnly: o.IconOnly && it.Icon != "", Variant: variant,
			OnClick: func() {
				if it.Choice != nil {
					it.Choice.Set(it.ID)
				} else if it.Pressed != nil {
					it.Pressed.Set(!it.Pressed.Peek())
				}
				if it.OnClick != nil {
					it.OnClick()
				}
				if o.OnAction != nil {
					o.OnAction(it.ID)
				}
			},
		}
		if it.Choice != nil {
			choice := it.Choice
			id := it.ID
			opts.Pressed = func(t *rx.Track) bool { return choice.Get(t) == id }
		} else if it.Pressed != nil {
			opts.Pressed = it.Pressed.Get
		}
		if it.Choice != nil {
			opts.Attrs = append(opts.Attrs, feedback.Enter(o.Common, opts.Pressed, "scale"))
		} else if it.Pressed != nil {
			opts.Attrs = append(opts.Attrs, feedback.Change(o.Common, opts.Pressed, "scale"))
		}
		items = append(items, kit.Button(ctx, opts))
	}
	return o.Themed(h.Div(colTight.Sheet(), h.Div(items...), hint(ctx, o.Common, id)), true)
}
