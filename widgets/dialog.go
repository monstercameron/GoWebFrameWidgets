package widgets

import (
	"context"
	"github.com/monstercameron/GoWebFrameWerks/css"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// Width is how wide a dialog or drawer is.
type Width string

// The widths.
const (
	WidthSm   Width = "sm"
	WidthMd   Width = ""
	WidthLg   Width = "lg"
	WidthFull Width = "full"
)

// Edge is the edge a drawer comes from. Start and end follow the reading
// direction.
type Edge string

// The edges.
const (
	EdgeEnd    Edge = ""
	EdgeStart  Edge = "start"
	EdgeBottom Edge = "bottom"
	EdgeTop    Edge = "top"
)

// SurfaceOpts is what a dialog and a drawer share.
type SurfaceOpts struct {
	kit.Common
	Open           *rx.Signal[bool] // nil keeps the state inside the widget
	TriggerLabel   kit.Text         // renders a button that opens it
	TriggerVariant kit.Variant
	Title          kit.Text
	Text           kit.Text                     // summary under the title, read out on opening
	Body           func(context.Context) h.Node // built each time it opens
	Actions        []Action
	Width          Width
	Dismissible    bool   // close button beside the title
	CloseOnOutside bool   // a press on the backdrop closes it
	KeepOnEscape   bool   // Escape does not close it
	Portal         string // where it renders; DefaultPortal when empty
	OnOpenChange   func(open bool)
	OnAction       func(id string)
}

// DialogOpts parameterises Dialog.
type DialogOpts struct {
	SurfaceOpts
	Top   bool // near the top of the window instead of centred
	Alert bool // an alertdialog: the backdrop never closes it
}

// DrawerOpts parameterises Drawer.
type DrawerOpts struct {
	SurfaceOpts
	Edge Edge
}

var (
	scrim = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("position: fixed; inset: 0; z-index: var(--fw-z-overlay); background: var(--fw-scrim)")
	}}
	// The layer centres a dialog and lets presses reach the backdrop under it.
	layer = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("position: fixed; inset: 0; z-index: var(--fw-z-overlay); display: grid; place-items: center; padding: var(--fw-space-md); pointer-events: none",
			ds.Attr(`[data-top="true"]`, "align-items: start; padding-top: var(--fw-size-dialog-top)"))
	}}
	surface = ds.Lazy{Build: func() css.Sheet {
		return sized("pointer-events: auto; box-sizing: border-box; display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0; padding: var(--fw-pad-inset-lg); background: var(--fw-bg); color: var(--fw-fg); border: var(--fw-border-width) solid var(--fw-fg); box-shadow: var(--fw-shadow-float); font-family: var(--fw-font-body); font-size: var(--c-text); overflow-wrap: break-word")
	}}
	modalBox = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("width: 100%; max-width: var(--fw-size-dialog); max-height: 100%; border-radius: var(--fw-radius-lg)", surface.Sheet(),
			ds.Attr(`[data-width="sm"]`, "max-width: var(--fw-size-dialog-sm)"),
			ds.Attr(`[data-width="lg"]`, "max-width: var(--fw-size-dialog-lg)"),
			ds.Attr(`[data-width="full"]`, "max-width: 100%; height: 100%"))
	}}
	sheetBox = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("position: fixed; z-index: var(--fw-z-overlay); overflow: hidden", surface.Sheet(),
			ds.Attr(`[data-side="start"]`, "inset-block: 0; inset-inline-start: 0; width: var(--w-drawer, var(--fw-size-drawer))"),
			ds.Attr(`[data-side="end"]`, "inset-block: 0; inset-inline-end: 0; width: var(--w-drawer, var(--fw-size-drawer))"),
			ds.Attr(`[data-side="top"]`, "inset-inline: 0; top: 0; max-height: var(--fw-size-sheet)"),
			ds.Attr(`[data-side="bottom"]`, "inset-inline: 0; bottom: 0; max-height: var(--fw-size-sheet)"),
			ds.Attr(`[data-width="sm"]`, "--w-drawer: var(--fw-size-drawer-sm)"),
			ds.Attr(`[data-width="md"]`, "--w-drawer: var(--fw-size-drawer)"),
			ds.Attr(`[data-width="lg"]`, "--w-drawer: var(--fw-size-drawer-lg)"),
			ds.Attr(`[data-width="full"]`, "--w-drawer: 100%"))
	}}
	surfaceBody = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex-direction: column; gap: var(--fw-space-sm); flex: 1; min-height: 0; overflow-y: auto; overflow-x: hidden")
	}}
)

// Dialog is a modal window: focus stays inside it, the page behind is inert, and
// focus returns to what opened it.
func Dialog(ctx context.Context, o DialogOpts) h.Node {
	if ds.Dev {
		warn("Dialog", o.Common, o.SurfaceOpts.problems())
	}
	role := "dialog"
	if o.Alert {
		role, o.CloseOnOutside = "alertdialog", false
	}
	trans := anim.Scale(anim.WithDuration(ds.Duration("--fw-duration-moderate")))
	return o.render(ctx, "dlg", func(ctx context.Context, attrs []h.Item, body func(context.Context) []h.Item, open rx.Getter[bool]) h.Node {
		panel := append([]h.Item{modalBox.Sheet(), h.Attr("data-width", string(o.Width))}, attrs...)
		panel = append(panel, h.Role(role))
		top := h.Attr("data-top", "false")
		if o.Top {
			top = h.Attr("data-top", "true")
		}
		return h.Div(layer.Sheet(), top, anim.If(open, trans, func(ctx context.Context) h.Node { return h.Div(append(panel, body(ctx)...)...) }))
	})
}

// Drawer is a modal panel that slides in from an edge.
func Drawer(ctx context.Context, o DrawerOpts) h.Node {
	if ds.Dev {
		warn("Drawer", o.Common, append(o.SurfaceOpts.problems(), unknownValue("Edge", o.Edge, EdgeEnd, EdgeStart, EdgeBottom, EdgeTop)...))
	}
	side := o.Edge
	if side == EdgeEnd {
		side = "end"
	}
	// The panel enters moving away from its edge.
	dir := map[Edge]anim.SlideDirection{"end": anim.SlideLeft, EdgeStart: anim.SlideRight, EdgeTop: anim.SlideDown, EdgeBottom: anim.SlideUp}[side]
	if rtl(ctx) && (side == "end" || side == EdgeStart) {
		dir = map[Edge]anim.SlideDirection{"end": anim.SlideRight, EdgeStart: anim.SlideLeft}[side]
	}
	trans := anim.Slide(dir, anim.WithDistance(int(ds.Pixels("--fw-motion-slide-md"))), anim.WithDuration(ds.Duration("--fw-duration-slow")))
	return o.render(ctx, "drw", func(ctx context.Context, attrs []h.Item, body func(context.Context) []h.Item, open rx.Getter[bool]) h.Node {
		panel := append([]h.Item{sheetBox.Sheet(), h.Attr("data-side", string(side)), h.Attr("data-width", string(o.Width))}, attrs...)
		return anim.If(open, trans, func(ctx context.Context) h.Node { return h.Aside(append(panel, body(ctx)...)...) })
	})
}

// render is the shared behaviour: the trigger, the state, the backdrop and the
// contents. frame places the surface.
func (o SurfaceOpts) render(ctx context.Context, prefix string, frame func(ctx context.Context, attrs []h.Item, body func(context.Context) []h.Item, open rx.Getter[bool]) h.Node) h.Node {
	id := o.ElementID(ctx, prefix)
	open := signal(o.Open, false)
	portal := o.Portal
	if portal == "" {
		portal = DefaultPortal
	}
	escape := !o.KeepOnEscape
	dlg := a11y.NewDialog(ctx, a11y.DialogOptions{CloseOnBackdrop: o.CloseOnOutside, CloseOnEscape: &escape, OnOpenChange: func(v bool) {
		open.Set(v)
		if o.OnOpenChange != nil {
			o.OnOpenChange(v)
		}
	}})
	rx.WatchSync(ctx, func(t *rx.Track) {
		if open.Get(t) {
			dlg.Show()
		} else {
			dlg.Close()
		}
	})

	trigger := when(!o.TriggerLabel.Zero(), func() h.Node {
		return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id, Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, Attrs: append([]h.Item{dlg.Trigger()}, o.Attrs...)},
			Label: o.TriggerLabel, Variant: o.TriggerVariant})
	})

	overlay := h.Portal(portal, func(ctx context.Context) h.Node {
		var mode h.Item = h.Fragment()
		if o.Mode != nil {
			mode = h.BindAttr("data-theme", o.Mode)
		}
		attrs := []h.Item{dlg.Dialog(), o.SizeAttr()}
		if !o.AriaLabel.Zero() {
			attrs = append(attrs, o.AriaLabel.Attr(ctx, "aria-label"))
		}
		// The contents are built when the surface opens, not when it is created, so
		// the Body sees what is true then and nothing is mounted twice.
		body := func(ctx context.Context) []h.Item {
			head := []h.Item{rowSplit.Sheet(), h.H2(titleStyle.Sheet(), grow.Sheet(), dlg.Title(), o.Title.Node(ctx))}
			if o.Dismissible {
				head = append(head, kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: kit.SizeSm}, Variant: kit.Ghost, IconOnly: true, Icon: "\u00d7", Label: kit.Msg("wg.close"), OnClick: dlg.Close}))
			}
			parts := []h.Item{h.Div(head...), h.Div(surfaceBody.Sheet(),
				h.P(bodyStyle.Sheet(), dlg.Desc(), o.Text.Node(ctx)),
				hint(ctx, o.Common, id),
				content(ctx, o.Body))}
			if len(o.Actions) > 0 {
				parts = append(parts, h.Div(append([]h.Item{rowEnd.Sheet()}, actions(ctx, o.Actions, o.Common, dlg.Close, o.OnAction)...)...))
			}
			return parts
		}
		return h.Div(mode,
			anim.If(dlg.IsOpen, ds.FadeTrans, func(context.Context) h.Node { return h.Div(scrim.Sheet(), dlg.Backdrop()) }),
			frame(ctx, attrs, body, dlg.IsOpen))
	})
	return h.Fragment(trigger, overlay)
}
