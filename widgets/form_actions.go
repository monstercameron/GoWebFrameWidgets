package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// formCovered is how much of the bottom edge a BottomBar covers. followForm sets
// --w-form-bar to nothing in a drawer or a pane, which the bar does not cover.
// The scroll padding in ds/globals.go counts the same length.
const formCovered = "var(--w-form-bar, var(--w-bottom-bar-space, var(--fw-inset-bar)))"

// formDock is the row of buttons with StickyActions. BottomBar already counts
// the safe area in its height, so only what is left of it is added. On a
// landscape phone it stays in its place, because nothing pins there.
var formDock = ds.Lazy{Build: func() css.Sheet {
	return css.Style(rowEnd.Sheet(), css.Decls("position: sticky; inset-block-end: calc("+formCovered+" - var(--w-ring, 0rem)); z-index: var(--fw-z-sticky); background: var(--fw-bg); border-block-start: var(--fw-line-subtle); padding-block: var(--fw-space-sm) calc(var(--fw-space-sm) + max(0rem, env(safe-area-inset-bottom) - "+formCovered+"))"),
		css.Media(ds.Short, css.Decls("position: static; border-block-start: none; padding-block: 0")))
}}

// extraActions draws Actions. They never submit the form, so an Action.Form is
// dropped, and like the fields they are off while the form is busy.
func (o FormOpts[T]) extraActions(ctx context.Context, busy rx.Getter[bool]) []h.Item {
	list := make([]Action, len(o.Actions))
	copy(list, o.Actions)
	for i := range list {
		list[i].Form = ""
	}
	c := inner(o.Common)
	if busy != nil {
		c.Disabled = func(t *rx.Track) bool { return o.IsDisabled(t) || busy(t) }
	}
	return actions(ctx, list, c, nil, nil)
}

// buttonless reports whether the form draws no button of its own.
func (o FormOpts[T]) buttonless() bool {
	return o.HideSubmit && len(o.Actions) == 0 && o.CancelLabel.Zero() && o.ResetLabel.Zero()
}

// stickForm makes the row of buttons sticky and keeps what takes the focus in the
// form clear of it. It returns the row and what the form element carries.
func stickForm(row []h.Item) (h.Node, []h.Item) {
	form, dock := &h.ElRef{}, &h.ElRef{}
	return h.Div(append(row, h.Data("form-actions", "true"), h.Ref(dock))...), []h.Item{
		h.Data("form-sticky", "true"), h.Ref(form),
		h.OnMount(func(ctx context.Context, _ *h.ElRef) {
			// The references inside are bound only once the whole tree is.
			rx.AfterCommit(ctx, func() { followForm(ctx, form, dock) })
		}),
	}
}
