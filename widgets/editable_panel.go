package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// EditablePanelOpts parameterises a summary that can become an inline editor.
type EditablePanelOpts struct {
	kit.Common
	Title               kit.Text
	Summary             func(context.Context) h.Node
	Editor              func(context.Context) h.Node
	Editing             *rx.Signal[bool]
	Dirty               rx.Getter[bool]
	Pending             rx.Getter[bool]
	Compact             rx.Getter[bool] // puts the editor in a drawer when true
	Error               kit.Text
	EditLabel           kit.Text
	EditLeading         func(context.Context) h.Node // icon before EditLabel, hidden from assistive tech
	SaveLabel           kit.Text
	SaveLeading         func(context.Context) h.Node // icon before SaveLabel, hidden from assistive tech
	CancelLabel         kit.Text
	CancelLeading       func(context.Context) h.Node // icon before CancelLabel, hidden from assistive tech
	ConfirmDiscard      bool
	ConfirmDiscardLabel kit.Text
	KeepEditingLabel    kit.Text
	OnSave              func() bool // true closes the editor; false keeps the draft open
	OnCancel            func()
	OnDiscard           func()
}

var (
	editableRoot = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0; padding: var(--fw-space-md); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md); background: var(--fw-surface)"))
	}}
	editableTitle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("min-width: 0; margin: 0; font-family: var(--fw-font-display); font-size: var(--fw-text-xl); font-weight: var(--fw-weight-semibold); line-height: var(--fw-leading-tight)"))
	}}
	editableBody = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0"))
	}}
	editableError = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; color: var(--fw-signal); font-size: var(--fw-text-sm); font-weight: var(--fw-weight-semibold)"))
	}}
)

// EditablePanel switches between a summary and one editor while keeping edit
// state under the caller's control when Editing is supplied.
func EditablePanel(ctx context.Context, o EditablePanelOpts) h.Node {
	if ds.Dev {
		var p []string
		if o.Title.Zero() {
			p = append(p, "Title is empty; provide the panel heading")
		}
		if o.Summary == nil {
			p = append(p, "Summary is nil; provide a read view")
		}
		if o.Editor == nil {
			p = append(p, "Editor is nil; provide an edit view")
		}
		if o.OnSave == nil {
			p = append(p, "OnSave is nil; saving cannot finish")
		}
		warn("EditablePanel", o.Common, p)
	}
	id := o.ElementID(ctx, "editable")
	editing := o.Editing
	if editing == nil {
		editing = rx.New(false)
	}
	confirm := rx.New(false)
	editor := &h.ElRef{}
	restoreFocus := false
	editText, saveText, cancelText := o.EditLabel, o.SaveLabel, o.CancelLabel
	if editText.Zero() {
		editText = kit.Msg("wg.editable.edit")
	}
	if saveText.Zero() {
		saveText = kit.Msg("wg.editable.save")
	}
	if cancelText.Zero() {
		cancelText = kit.Msg("wg.editable.cancel")
	}
	isDirty := func(t *rx.Track) bool { return o.Dirty != nil && o.Dirty(t) }
	isPending := func(t *rx.Track) bool { return o.Pending != nil && o.Pending(t) }
	finishCancel := func() {
		confirm.Set(false)
		if o.OnCancel != nil {
			o.OnCancel()
		}
		restoreFocus = true
		editing.Set(false)
	}
	cancel := func() {
		if o.ConfirmDiscard && isDirty(rx.Untracked()) {
			confirm.Set(true)
			return
		}
		finishCancel()
	}
	save := func() {
		if isPending(rx.Untracked()) || o.OnSave == nil {
			return
		}
		if o.OnSave() {
			confirm.Set(false)
			restoreFocus = true
			editing.Set(false)
		}
	}
	openEditor := func() { confirm.Set(false); editing.Set(true) }
	editorBody := func(ctx context.Context) h.Node {
		items := []h.Item{editableBody.Sheet(), h.ID(id + "-editor"), h.Ref(editor), h.TabIndex(-1), h.OnMount(func(context.Context, *h.ElRef) { editor.Focus() })}
		if !o.Error.Zero() {
			items = append(items, h.P(editableError.Sheet(), h.Attr("role", "alert"), o.Error.Node(ctx)))
		}
		items = append(items, content(ctx, o.Editor))
		items = append(items, h.If(func(t *rx.Track) bool { return confirm.Get(t) }, func(ctx context.Context) h.Node {
			label := o.ConfirmDiscardLabel
			if label.Zero() {
				label = kit.Msg("wg.editable.confirm")
			}
			keep := o.KeepEditingLabel
			if keep.Zero() {
				keep = kit.Msg("wg.editable.keep")
			}
			return h.Div(editableBody.Sheet(), h.P(editableError.Sheet(), h.ID(id+"-confirm-discard"), h.Attr("role", "alert"), label.Node(ctx)),
				kit.Button(ctx, kit.ButtonOpts{Common: editableButtonCommon(o.Common, nil, h.ID(id+"-keep")), Label: keep, Variant: kit.Secondary, OnClick: func() { confirm.Set(false); editor.Focus() }}),
				kit.Button(ctx, kit.ButtonOpts{Common: editableButtonCommon(o.Common, nil, h.ID(id+"-discard")), Label: kit.Msg("wg.editable.discard"), Variant: kit.Danger, OnClick: func() {
					if o.OnDiscard != nil {
						o.OnDiscard()
					}
					finishCancel()
				}}))
		}))
		items = append(items,
			kit.Button(ctx, kit.ButtonOpts{Common: editableButtonCommon(o.Common, isPending, h.ID(id+"-cancel")), Label: cancelText, Leading: o.CancelLeading, Variant: kit.Secondary, OnClick: cancel}),
			kit.Button(ctx, kit.ButtonOpts{Common: editableButtonCommon(o.Common, isPending, h.ID(id+"-save")), Label: saveText, Leading: o.SaveLeading, Busy: isPending, OnClick: save}),
		)
		return h.Div(items...)
	}
	items := []h.Item{editableRoot.Sheet(), feedback.Enter(o.Common, confirm.Get, "fade"), h.ID(id), o.SizeAttr(), h.If(func(t *rx.Track) bool { return !editing.Get(t) || o.Compact == nil || !o.Compact(t) }, func(ctx context.Context) h.Node {
		return h.H2(editableTitle.Sheet(), h.ID(id+"-title"), o.Title.Node(ctx))
	})}
	items = append(items, o.MotionItems()...)
	items = append(items, o.Attrs...)
	items = append(items, h.If(func(t *rx.Track) bool { return !editing.Get(t) }, func(ctx context.Context) h.Node {
		// The trigger must be mounted and visible before browsers can focus it.
		focus := h.OnMount(func(_ context.Context, el *h.ElRef) {
			if restoreFocus {
				restoreFocus = false
				el.Focus()
			}
		})
		trigger := kit.Button(ctx, kit.ButtonOpts{Common: editableButtonCommon(o.Common, nil, h.ID(id+"-trigger"), focus), Label: editText, Leading: o.EditLeading, Variant: kit.Secondary, OnClick: openEditor})
		return h.Fragment(h.Div(editableBody.Sheet(), content(ctx, o.Summary)), trigger)
	}))
	items = append(items, anim.If(func(t *rx.Track) bool { return editing.Get(t) && (o.Compact == nil || !o.Compact(t)) }, o.Transition(ds.FadeTrans), editorBody))
	items = append(items, h.If(func(t *rx.Track) bool { return o.Compact != nil && o.Compact(t) }, func(ctx context.Context) h.Node {
		return Drawer(ctx, DrawerOpts{SurfaceOpts: SurfaceOpts{Common: inner(o.Common), Open: editing, Title: o.Title, Body: editorBody, OnOpenChange: func(open bool) {
			if open {
				return
			}
			if o.ConfirmDiscard && isDirty(rx.Untracked()) {
				editing.Set(true)
				confirm.Set(true)
				return
			}
			cancel()
		}}})
	}))
	return o.Themed(h.Section(items...), true)
}

func editableButtonCommon(common kit.Common, disabled rx.Getter[bool], attrs ...h.Item) kit.Common {
	button := inner(common)
	button.Disabled = disabled
	button.Attrs = attrs
	return button
}
