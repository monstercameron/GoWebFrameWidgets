package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/observers"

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

// CloseReason is how the person asked to close a dialog or drawer.
type CloseReason string

// The reasons BeforeClose is given.
const (
	CloseByEscape  CloseReason = "escape"  // the Escape key
	CloseByOutside CloseReason = "outside" // a press on the backdrop
	CloseByButton  CloseReason = "button"  // the close button beside the title
	CloseByAction  CloseReason = "action"  // an Actions button without Keep, after its OnClick
)

// SurfaceOpts is what a dialog and a drawer share. The surface that opens last is on
// top, wherever and whenever it was mounted.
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

	// BeforeClose is asked before the person closes the surface. Returning false
	// keeps it open with its contents as they are, so the application can ask first
	// and set Open to false later. Setting Open closes without asking.
	BeforeClose func(CloseReason) bool
	// InitialFocus is the control in Body that gets the focus on opening, given to
	// it with h.Ref. It wins over InitialFocusActionID.
	InitialFocus *h.ElRef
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
	Edge       Edge        // screen edge from which it enters
	NarrowEdge Edge        // the edge below the medium breakpoint; empty keeps Edge
	Height     SheetHeight // block size for top and bottom edges
}

var (
	scrim = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: fixed; inset: 0; z-index: var(--fw-z-overlay); background: var(--fw-scrim)"))
	}}
	// The layer centres a dialog and lets presses reach the backdrop under it. Its
	// one row is as high as the window, so that a dialog's height in per cent is a
	// limit and a long body scrolls.
	layer = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: fixed; inset: 0; z-index: var(--fw-z-overlay); display: grid; grid-template-rows: minmax(0, 1fr); place-items: center; padding: var(--fw-space-md); pointer-events: none"),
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
	// The way a drawer with a NarrowEdge moves, in custom properties, so that the
	// one transition follows the edge the drawer is on when it opens or closes.
	sheetSlide = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.AttrSel(`[data-slide="left"]`, css.Decls("--w-slide-x: var(--fw-motion-slide-md); --w-slide-y: 0rem")),
			css.AttrSel(`[data-slide="right"]`, css.Decls("--w-slide-x: calc(-1 * var(--fw-motion-slide-md)); --w-slide-y: 0rem")),
			css.AttrSel(`[data-slide="up"]`, css.Decls("--w-slide-x: 0rem; --w-slide-y: var(--fw-motion-slide-md)")),
			css.AttrSel(`[data-slide="down"]`, css.Decls("--w-slide-x: 0rem; --w-slide-y: calc(-1 * var(--fw-motion-slide-md))")))
	}}
	actionLayoutStyle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.AttrSel(`[data-layout="split"]`, css.Decls("justify-content: space-between")),
			css.AttrSel(`[data-layout="stacked"]`, css.Decls("flex-direction: column; align-items: stretch")),
			css.Media(ds.BelowMD, css.AttrSel(`[data-layout="split"]`, css.Decls("flex-direction: column; align-items: stretch"))))
	}}
	// The body clips what it scrolls. The padding is room for a focus ring at its
	// edge, and the margin takes it back, so the content stays where it was.
	surfaceBody = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("--w-ring: calc(var(--fw-focus-width) + var(--fw-focus-offset)); display: flex; flex-direction: column; gap: var(--fw-space-sm); flex: 1; min-height: 0; margin: calc(-1 * var(--w-ring)); padding: var(--w-ring); overflow-y: auto; overflow-x: hidden"),
			ds.FocusRing, css.FocusVisible(css.Decls("outline-offset: calc(-1 * var(--fw-focus-width))")))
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
		p = append(p, unknownValue("NarrowEdge", o.NarrowEdge, EdgeEnd, EdgeStart, EdgeBottom, EdgeTop)...)
		p = append(p, unknownValue("Height", o.Height, SheetHeightDefault, SheetHeightCompact, SheetHeightTall, SheetHeightFull)...)
		narrow := o.NarrowEdge
		if narrow == "" {
			narrow = o.Edge
		}
		if !o.Edge.block() && !narrow.block() && o.Height != SheetHeightDefault {
			p = append(p, "Height only applies to top and bottom drawers")
		}
		if o.Edge.block() && narrow.block() && o.Width != WidthMd {
			p = append(p, "Width only applies to start and end drawers")
		}
		warn("Drawer", o.Common, p)
	}
	trans := anim.Slide(o.Edge.enters(rtl(ctx)), anim.WithDistance(int(ds.Pixels("--fw-motion-slide-md"))), anim.WithDuration(ds.Duration("--fw-duration-slow")))
	edge := rx.Const(o.Edge)
	if o.NarrowEdge != "" && o.NarrowEdge != o.Edge {
		narrow := observers.MatchMedia(ctx, ds.BelowMD)
		edge = func(t *rx.Track) Edge {
			if narrow(t) {
				return o.NarrowEdge
			}
			return o.Edge
		}
		const from, to = "translate(var(--w-slide-x), var(--w-slide-y))", "translate(0)"
		trans.Enter = []anim.Keyframe{{"opacity": "0", "transform": from}, {"opacity": "1", "transform": to}}
		trans.Exit = []anim.Keyframe{{"opacity": "1", "transform": to}, {"opacity": "0", "transform": from}}
	}
	return o.render(ctx, "drw", o.InitialFocusActionID, func(ctx context.Context, attrs []h.Item, body func(context.Context) []h.Item, open rx.Getter[bool]) h.Node {
		// Bound, not fixed: turning a tablet moves the open drawer and keeps its contents.
		panel := append([]h.Item{sheetBox.Sheet(), sheetHeight.Sheet(), sheetSlide.Sheet(), h.Attr("data-width", string(o.Width)),
			h.BindAttr("data-side", func(t *rx.Track) string {
				if side := edge(t); side != EdgeEnd {
					return string(side)
				}
				return "end"
			}),
			h.BindAttr("data-height", func(t *rx.Track) string {
				if edge(t).block() {
					return string(o.Height)
				}
				return ""
			}),
			h.BindAttr("data-slide", func(t *rx.Track) string {
				return map[anim.SlideDirection]string{anim.SlideLeft: "left", anim.SlideRight: "right", anim.SlideUp: "up", anim.SlideDown: "down"}[edge(t).enters(rtl(ctx))]
			}),
		}, attrs...)
		return anim.If(open, o.Transition(trans), func(ctx context.Context) h.Node { return h.Div(append(panel, body(ctx)...)...) })
	})
}

// block reports whether the edge is the top or the bottom one.
func (e Edge) block() bool { return e == EdgeTop || e == EdgeBottom }

// enters is the way a panel moves as it comes in: away from its edge.
func (e Edge) enters(rtl bool) anim.SlideDirection {
	switch {
	case e == EdgeTop:
		return anim.SlideDown
	case e == EdgeBottom:
		return anim.SlideUp
	case (e == EdgeStart) != rtl:
		return anim.SlideRight
	}
	return anim.SlideLeft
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
	focusRef := surfaceFocusRef(initialFocusSet, initialFocus)
	if o.InitialFocus != nil {
		focusRef = o.InitialFocus
	}
	// The framework closes first and reports afterwards. With BeforeClose the
	// question comes first, so its own Escape and backdrop handling is off.
	asks := o.BeforeClose != nil
	frameworkEscape := escape && !asks
	dlg := a11y.NewDialog(ctx, a11y.DialogOptions{CloseOnBackdrop: o.CloseOnOutside && !asks, CloseOnEscape: &frameworkEscape, InitialFocus: focusRef, OnOpenChange: func(v bool) {
		open.Set(v)
		if o.OnOpenChange != nil {
			o.OnOpenChange(v)
		}
		if !v && triggerRef.IsConnected() {
			triggerRef.Focus()
		}
	}})
	// An action of a dialog on top may close both at once. The focus trap of this one
	// then gives the focus back while the page is still inert, and it is lost (FW-054).
	var opener focusHolder
	wasOpen := false
	rx.WatchSync(ctx, func(t *rx.Track) {
		isOpen := dlg.IsOpen(t)
		if isOpen && !wasOpen {
			opener = focusNow()
		} else if wasOpen && !isOpen {
			from := opener
			rx.AfterCommit(ctx, from.takeBack)
		}
		wasOpen = isOpen
	})
	follow(ctx, open, dlg)

	order := newSurfaceOrder(ctx, dlg.IsOpen)

	closeFor := func(reason CloseReason) func() {
		if !asks {
			return dlg.Close
		}
		return func() {
			if dlg.OpenSignal().Peek() && o.BeforeClose(reason) {
				dlg.Close()
			}
		}
	}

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
		backdrop := dlg.Backdrop()
		if asks {
			if o.CloseOnOutside {
				backdrop = h.OnClick(func(h.Event) { closeFor(CloseByOutside)() })
			}
			if escape {
				attrs = append(attrs, askOnEscape(dlg, closeFor(CloseByEscape))...)
			}
		}
		// The contents are built when the surface opens, not when it is created, so
		// the Body sees what is true then and nothing is mounted twice.
		body := func(ctx context.Context) []h.Item {
			order.part(ctx)
			ctx, shown := within(ctx)
			titleRef, bodyRef := &h.ElRef{}, &h.ElRef{}
			head := []h.Item{rowSplit.Sheet(), h.H2(titleStyle.Sheet(), grow.Sheet(), h.Ref(titleRef), dlg.Title(), o.Title.Node(ctx))}
			if o.Dismissible {
				head = append(head, kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: kit.SizeSm}, Variant: kit.Ghost, IconOnly: true, Icon: "\u00d7", Label: kit.Msg("wg.close"), OnClick: closeFor(CloseByButton)}))
			}
			bodyAttrs := []h.Item{surfaceBody.Sheet(), h.Ref(bodyRef), watchScrollableBody(ctx, bodyRef, titleRef, o.Title.Resolve(ctx)),
				h.P(bodyStyle.Sheet(), dlg.Desc(), o.Text.Node(ctx)),
				hint(ctx, o.Common, id),
				content(ctx, o.Body)}
			parts := []h.Item{shown, h.Div(head...), h.Div(bodyAttrs...)}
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
				parts = append(parts, h.Div(append([]h.Item{rowEnd.Sheet(), actionLayoutStyle.Sheet(), h.Attr("data-layout", string(o.ActionLayout))}, actions(ctx, list, o.Common, closeFor(CloseByAction), o.OnAction)...)...))
			}
			return parts
		}
		return h.Div(mode, order.holder(), reachable(dlg.IsOpen),
			anim.If(dlg.IsOpen, backdropMotion(o.Common), func(ctx context.Context) h.Node {
				order.part(ctx)
				return h.Div(scrim.Sheet(), pressable(), backdrop)
			}),
			frame(ctx, attrs, body, dlg.IsOpen))
	})
	return h.Fragment(trigger, overlay), dlg.ID()
}

// reachable goes on the element that holds a modal surface. A dialog makes its
// siblings inert as it opens, and one that is closed then would stay so and open
// dead to the keyboard and the pointer. The attribute is the framework's mark for
// an element it leaves alone (FW-053); it goes away while the surface is open, so
// the next one does cover it.
func reachable(open rx.Getter[bool]) h.Item {
	return h.BindBoolAttr("data-fw-a11y-live", func(t *rx.Track) bool { return !open(t) })
}

// pressable keeps the backdrop out of what the dialog beside it makes inert, or a
// press on it would reach nothing (FW-053).
func pressable() h.Item {
	return h.Items(spared(), h.Aria("hidden", "true"))
}

// spared marks an element that an open dialog does not make inert: its own backdrop, and
// the toasts, which are drawn above it and whose buttons have to work (FW-053).
func spared() h.Item { return h.Data("fw-a11y-live", "off") }

// askOnEscape runs ask when Escape reaches an open surface, from inside it or, after
// a press on the backdrop took the focus away, from the document. A control or a
// popup that used the key first keeps it, and so does a dialog on top, which makes
// this one inert.
func askOnEscape(dlg *a11y.Dialog, ask func()) []h.Item {
	panel := &h.ElRef{}
	key := func(e h.Event) {
		if e.Key() != "Escape" || e.DefaultPrevented() || e.IsComposing() || !dlg.OpenSignal().Peek() || panel.Closest("[inert]").IsConnected() {
			return
		}
		e.PreventDefault()
		e.StopPropagation()
		ask()
	}
	return []h.Item{h.Ref(panel), h.OnKeyDown(key), h.OnDocument("keydown", key)}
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
