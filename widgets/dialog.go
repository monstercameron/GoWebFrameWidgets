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

// ActionLayout is the arrangement of a surface's action buttons.
type ActionLayout string

const (
	// ActionLayoutEnd aligns action buttons to the end.
	ActionLayoutEnd ActionLayout = ""
	// ActionLayoutSplit separates the first and remaining actions.
	ActionLayoutSplit ActionLayout = "split"
	// ActionLayoutStacked puts each action on its own row.
	ActionLayoutStacked ActionLayout = "stacked"
)

// SheetHeight is the block size of a top or bottom drawer.
type SheetHeight string

const (
	// SheetHeightDefault uses the existing default sheet size.
	SheetHeightDefault SheetHeight = ""
	// SheetHeightCompact uses a compact viewport-relative sheet size.
	SheetHeightCompact SheetHeight = "compact"
	// SheetHeightTall uses a tall viewport-relative sheet size.
	SheetHeightTall SheetHeight = "tall"
	// SheetHeightFull fills the visible viewport.
	SheetHeightFull SheetHeight = "full"
)

// SurfaceOpts is what a dialog and a drawer share.
type SurfaceOpts struct {
	kit.Common
	Open                 *rx.Signal[bool] // nil keeps the state inside the widget
	TriggerLabel         kit.Text         // renders a button that opens it
	TriggerVariant       kit.Variant
	Title                kit.Text
	Text                 kit.Text                     // summary under the title, read out on opening
	Body                 func(context.Context) h.Node // built each time it opens
	Actions              []Action
	Width                Width
	InitialFocusActionID string       // ID of the enabled action to focus when opened
	ActionLayout         ActionLayout // arrangement of the action buttons
	Dismissible          bool         // close button beside the title
	CloseOnOutside       bool         // a press on the backdrop closes it
	KeepOnEscape         bool         // Escape does not close it
	Portal               string       // where it renders; DefaultPortal when empty
	OnOpenChange         func(open bool)
	OnAction             func(id string)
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
	Edge   Edge        // screen edge from which it enters
	Height SheetHeight // block size for top and bottom edges
}

var (
	scrim = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: fixed; inset: 0; z-index: var(--fw-z-overlay); background: var(--fw-scrim)"))
	}}
	// The layer centres a dialog and lets presses reach the backdrop under it.
	layer = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: fixed; inset: 0; z-index: var(--fw-z-overlay); display: grid; place-items: center; padding: var(--fw-space-md); pointer-events: none"),
			css.AttrSel(`[data-top="true"]`, css.Decls("align-items: start; padding-top: var(--fw-size-dialog-top)")))
	}}
	surface = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("pointer-events: auto; box-sizing: border-box; display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0; padding: var(--fw-pad-inset-lg); background: var(--fw-bg); color: var(--fw-fg); border: var(--fw-border-width) solid var(--fw-fg); box-shadow: var(--fw-shadow-float); font-family: var(--fw-font-body); font-size: var(--c-text); overflow-wrap: break-word"))
	}}
	modalBox = ds.Lazy{Build: func() css.Sheet {
		return css.Style(surface.Sheet(), css.Decls("width: 100%; max-width: var(--fw-size-dialog); max-height: 100%; border-radius: var(--fw-radius-lg)"),
			css.AttrSel(`[data-width="sm"]`, css.Decls("max-width: var(--fw-size-dialog-sm)")),
			css.AttrSel(`[data-width="lg"]`, css.Decls("max-width: var(--fw-size-dialog-lg)")),
			css.AttrSel(`[data-width="full"]`, css.Decls("max-width: 100%; height: 100%")))
	}}
	sheetBox = ds.Lazy{Build: func() css.Sheet {
		return css.Style(surface.Sheet(), css.Decls("position: fixed; z-index: var(--fw-z-overlay); overflow: hidden"),
			css.AttrSel(`[data-side="start"]`, css.Decls("inset-block: 0; inset-inline-start: 0; width: var(--w-drawer, var(--fw-size-drawer))")),
			css.AttrSel(`[data-side="end"]`, css.Decls("inset-block: 0; inset-inline-end: 0; width: var(--w-drawer, var(--fw-size-drawer))")),
			css.AttrSel(`[data-side="top"]`, css.Decls("inset-inline: 0; top: 0; max-height: var(--fw-size-sheet)")),
			css.AttrSel(`[data-side="bottom"]`, css.Decls("inset-inline: 0; bottom: 0; max-height: var(--fw-size-sheet)")),
			css.AttrSel(`[data-width="sm"]`, css.Decls("--w-drawer: var(--fw-size-drawer-sm)")),
			css.AttrSel(`[data-width="md"]`, css.Decls("--w-drawer: var(--fw-size-drawer)")),
			css.AttrSel(`[data-width="lg"]`, css.Decls("--w-drawer: var(--fw-size-drawer-lg)")),
			css.AttrSel(`[data-width="full"]`, css.Decls("--w-drawer: 100%")))
	}}
	sheetHeight = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.AttrSel(`[data-side="top"]`, css.Decls("max-height: var(--fw-size-sheet)")),
			css.AttrSel(`[data-side="bottom"]`, css.Decls("max-height: var(--fw-size-sheet)")),
			css.AttrSel(`[data-height="compact"]`, css.Decls("height: var(--fw-size-sheet-compact); max-height: var(--fw-size-sheet-full)")),
			css.AttrSel(`[data-height="tall"]`, css.Decls("height: var(--fw-size-sheet-tall); max-height: var(--fw-size-sheet-full)")),
			css.AttrSel(`[data-height="full"]`, css.Decls("height: var(--fw-size-sheet-full); max-height: var(--fw-size-sheet-full)")))
	}}
	actionLayoutStyle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.AttrSel(`[data-layout="split"]`, css.Decls("justify-content: space-between")),
			css.AttrSel(`[data-layout="stacked"]`, css.Decls("flex-direction: column; align-items: stretch")),
			css.Media(ds.BelowMD, css.AttrSel(`[data-layout="split"]`, css.Decls("flex-direction: column; align-items: stretch"))))
	}}
	surfaceBody = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm); flex: 1; min-height: 0; overflow-y: auto; overflow-x: hidden"))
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
	node, _ := o.render(ctx, "dlg", o.InitialFocusActionID, func(ctx context.Context, attrs []h.Item, body func(context.Context) []h.Item, open rx.Getter[bool]) h.Node {
		panel := append([]h.Item{modalBox.Sheet(), h.Attr("data-width", string(o.Width))}, attrs...)
		panel = append(panel, h.Role(role))
		top := h.Attr("data-top", "false")
		if o.Top {
			top = h.Attr("data-top", "true")
		}
		return h.Div(layer.Sheet(), top, anim.If(open, o.Transition(trans), func(ctx context.Context) h.Node { return h.Div(append(panel, body(ctx)...)...) }))
	})
	return node
}

// Drawer is a modal panel that slides in from an edge.
func Drawer(ctx context.Context, o DrawerOpts) h.Node {
	node, _ := drawer(ctx, o)
	return node
}

// drawer returns the framework-owned dialog ID for an external trigger.
func drawer(ctx context.Context, o DrawerOpts) (h.Node, string) {
	if ds.Dev {
		p := append(o.SurfaceOpts.problems(), unknownValue("Edge", o.Edge, EdgeEnd, EdgeStart, EdgeBottom, EdgeTop)...)
		p = append(p, unknownValue("Height", o.Height, SheetHeightDefault, SheetHeightCompact, SheetHeightTall, SheetHeightFull)...)
		if (o.Edge == EdgeEnd || o.Edge == EdgeStart) && o.Height != SheetHeightDefault {
			p = append(p, "Height only applies to top and bottom drawers")
		}
		if (o.Edge == EdgeTop || o.Edge == EdgeBottom) && o.Width != WidthMd {
			p = append(p, "Width only applies to start and end drawers")
		}
		warn("Drawer", o.Common, p)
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
	return o.render(ctx, "drw", o.InitialFocusActionID, func(ctx context.Context, attrs []h.Item, body func(context.Context) []h.Item, open rx.Getter[bool]) h.Node {
		height := o.Height
		if side != EdgeTop && side != EdgeBottom {
			height = SheetHeightDefault
		}
		panel := append([]h.Item{sheetBox.Sheet(), sheetHeight.Sheet(), h.Attr("data-side", string(side)), h.Attr("data-width", string(o.Width)), h.Attr("data-height", string(height))}, attrs...)
		return anim.If(open, o.Transition(trans), func(ctx context.Context) h.Node { return h.Aside(append(panel, body(ctx)...)...) })
	})
}

// render is the shared behaviour: the trigger, the state, the backdrop and the
// contents. frame places the surface.
func (o SurfaceOpts) render(ctx context.Context, prefix, initialFocusActionID string, frame func(ctx context.Context, attrs []h.Item, body func(context.Context) []h.Item, open rx.Getter[bool]) h.Node) (h.Node, string) {
	id := o.ElementID(ctx, prefix)
	open := signal(o.Open, false)
	portal := o.Portal
	if portal == "" {
		portal = DefaultPortal
	}
	escape := !o.KeepOnEscape
	triggerRef := &h.ElRef{}
	initialFocus := &h.ElRef{}
	initialFocusSet := false
	for _, action := range o.Actions {
		if action.ID == initialFocusActionID && initialFocusActionID != "" {
			initialFocusSet = true
			break
		}
	}
	dlg := a11y.NewDialog(ctx, a11y.DialogOptions{CloseOnBackdrop: o.CloseOnOutside, CloseOnEscape: &escape, InitialFocus: surfaceFocusRef(initialFocusSet, initialFocus), OnOpenChange: func(v bool) {
		open.Set(v)
		if o.OnOpenChange != nil {
			o.OnOpenChange(v)
		}
		if !v && triggerRef.IsConnected() {
			triggerRef.Focus()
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
		return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id, Motion: o.Motion, Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, Attrs: append([]h.Item{dlg.Trigger(), h.Ref(triggerRef)}, o.Attrs...)},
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
				list := append([]Action(nil), o.Actions...)
				if initialFocusSet {
					for i := range list {
						if list[i].ID == initialFocusActionID {
							disabled := o.IsDisabled(rx.Untracked())
							if list[i].Disabled != nil {
								disabled = disabled || list[i].Disabled(rx.Untracked())
							}
							if !disabled {
								list[i].Attrs = append(append([]h.Item(nil), list[i].Attrs...), h.ID(id+"-action-"+list[i].ID), h.Ref(initialFocus))
							}
							break
						}
					}
				}
				parts = append(parts, h.Div(append([]h.Item{rowEnd.Sheet(), actionLayoutStyle.Sheet(), h.Attr("data-layout", string(o.ActionLayout))}, actions(ctx, list, o.Common, dlg.Close, o.OnAction)...)...))
			}
			return parts
		}
		return h.Div(mode,
			anim.If(dlg.IsOpen, backdropMotion(o.Common), func(context.Context) h.Node { return h.Div(scrim.Sheet(), dlg.Backdrop()) }),
			frame(ctx, attrs, body, dlg.IsOpen))
	})
	return h.Fragment(trigger, overlay), dlg.ID()
}

func surfaceFocusRef(ok bool, ref *h.ElRef) *h.ElRef {
	if !ok {
		return nil
	}
	return ref
}

// The backdrop fades in place even when the panel moves.
func backdropMotion(c kit.Common) anim.Transition {
	if c.Motion.Preset != kit.MotionNone {
		c.Motion.Preset = kit.MotionDefault
	}
	return c.Transition(ds.FadeTrans)
}
