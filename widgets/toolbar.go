package widgets

import (
	"context"
	"github.com/monstercameron/GoWebFrameWerks/css"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// ToolItem is a button, a toggle or a separator in a Toolbar.
type ToolItem struct {
	ID        string
	Label     kit.Text
	Icon      string
	Pressed   *rx.Signal[bool] // non-nil makes it a toggle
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
	OnAction func(id string)
}

var (
	toolStyle = ds.Lazy{Build: func() css.Sheet {
		return sized("display: inline-flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-2xs); width: fit-content; max-width: 100%; padding: var(--fw-space-2xs); background: var(--fw-surface); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md)",
			ds.Attr(`[aria-orientation="vertical"]`, "flex-direction: column; align-items: stretch"))
	}}
	toolSep = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("align-self: stretch; width: var(--fw-border-width); background: var(--fw-border)",
			ds.Attr(`[data-vertical="true"]`, "width: auto; height: var(--fw-border-width)"))
	}}
)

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
	items := []h.Item{toolStyle.Sheet(), bar.Toolbar(), h.ID(id), o.SizeAttr(), name.Attr(ctx, "aria-label")}
	items = append(items, o.Attrs...)
	n := 0
	for _, it := range o.Items {
		it := it
		if it.Separator {
			items = append(items, h.Span(toolSep.Sheet(), h.Role("separator"), h.Attr("data-vertical", vertical)))
			continue
		}
		i := n
		n++
		opts := kit.ButtonOpts{
			Common: kit.Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: func(t *rx.Track) bool { return off(i, t) }, Attrs: []h.Item{bar.Item(i)}},
			Label:  it.Label, Icon: it.Icon, IconOnly: o.IconOnly && it.Icon != "", Variant: variant,
			OnClick: func() {
				if it.Pressed != nil {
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
		if it.Pressed != nil {
			opts.Pressed = it.Pressed.Get
		}
		items = append(items, kit.Button(ctx, opts))
	}
	return o.Themed(h.Div(colTight.Sheet(), h.Div(items...), hint(ctx, o.Common, id)), true)
}
