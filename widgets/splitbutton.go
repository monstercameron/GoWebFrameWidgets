package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// SplitButtonOpts parameterises SplitButton.
type SplitButtonOpts struct {
	kit.Common
	Label        kit.Text
	MenuLabel    kit.Text
	Items        []MenuEntry
	Variant      kit.Variant
	Busy         rx.Getter[bool]
	BusyLabel    kit.Text
	OnClick      func()
	OnSelect     func(string)
	OnOpenChange func(bool)
}

var splitButtonStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: inline-flex; flex-wrap: wrap; align-items: stretch; gap: var(--fw-space-2xs); min-width: 0; max-width: 100%"))
}}

// SplitButton pairs a primary action with a separately named menu trigger.
// Disabled and Busy apply to both controls so an in-flight action cannot start
// a second action from the alternatives menu.
func SplitButton(ctx context.Context, o SplitButtonOpts) h.Node {
	if ds.Dev {
		p := entryProblems(o.Items)
		if o.Label.Zero() {
			p = append(p, "the primary action has no name; set Label")
		}
		if o.MenuLabel.Zero() {
			p = append(p, "the menu trigger has no name; set MenuLabel")
		}
		warn("SplitButton", o.Common, p)
	}
	id := o.ElementID(ctx, "splitbutton")
	blocked := func(t *rx.Track) bool {
		return o.IsDisabled(t) || o.Busy != nil && o.Busy(t)
	}
	action := kit.Button(ctx, kit.ButtonOpts{
		Common:    kit.Common{ID: id + "-action", Size: o.Size, SizeFn: o.SizeFn, Mode: o.Mode, Disabled: blocked, Description: o.Description, AriaLabel: o.AriaLabel, Attrs: []h.Item{feedback.Change(o.Common, o.Busy, "fade")}},
		Label:     o.Label,
		Variant:   o.Variant,
		Busy:      o.Busy,
		BusyLabel: o.BusyLabel,
		OnClick:   o.OnClick,
	})
	menuOpts := MenuOpts{
		Common:       kit.Common{ID: id + "-menu-wrap", Size: o.Size, SizeFn: o.SizeFn, Mode: o.Mode, Disabled: blocked, AriaLabel: o.MenuLabel, Motion: o.Motion},
		Label:        o.MenuLabel,
		Variant:      kit.Secondary,
		Items:        o.Items,
		TriggerID:    id + "-menu",
		OnSelect:     o.OnSelect,
		OnOpenChange: o.OnOpenChange,
	}
	// The group owns entrance and replay. Only the popup inherits the preset.
	alternatives := perLocale(ctx, func(ctx context.Context) h.Node {
		return menu(ctx, menuOpts, kit.Motion{})
	})
	items := append(o.MotionItems(), splitButtonStyle.Sheet(), h.ID(id), o.SizeAttr())
	items = append(items, o.Attrs...)
	items = append(items, action, alternatives)
	return o.Themed(h.Div(items...), true)
}
