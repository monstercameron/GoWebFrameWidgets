package widgets

import (
	"context"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"strconv"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// ToastPosition is the corner or edge toasts stack in. Start and end follow the
// reading direction.
type ToastPosition string

// The positions.
const (
	ToastBottomEnd   ToastPosition = ""
	ToastBottomStart ToastPosition = "bottom-start"
	ToastBottom      ToastPosition = "bottom"
	ToastTopEnd      ToastPosition = "top-end"
	ToastTopStart    ToastPosition = "top-start"
	ToastTop         ToastPosition = "top"
)

// Toast is one notification.
type Toast struct {
	ID           string // showing an ID that is already up replaces it
	Title        kit.Text
	Message      kit.Text
	Tone         Tone
	Duration     time.Duration // 0 uses the toaster's; negative stays until dismissed
	ActionLabel  kit.Text
	OnAction     func()
	KeepOnAction bool // stay after the action
}

// ToasterOpts parameterises a Toaster. ID, Size, Mode, AriaLabel and Attrs of
// Common apply to the region.
type ToasterOpts struct {
	kit.Common
	Position    ToastPosition
	Max         int           // on screen at once; 3 when 0
	Duration    time.Duration // how long each stays; the toast delay token when 0
	NoDismiss   bool          // no close button
	NewestFirst bool          // the newest sits on top
	Portal      string
	OnDismiss   func(id string) // the user closed one
}

// Toaster shows notifications. Make one with NewToaster, put its Node on the
// page once, and call Show from anywhere.
type Toaster struct {
	o       ToasterOpts
	ctx     context.Context
	manager *a11y.ToastManager
	list    *rx.KeyedList[string, a11y.ToastItem]
	toasts  map[string]Toast
	next    int
	prefix  string
}

var (
	toastRegion = ds.Lazy{Build: func() css.Sheet {
		return sized("position: fixed; z-index: var(--fw-z-toast); display: flex; flex-direction: column; gap: var(--fw-space-sm); width: var(--fw-size-toast); max-width: calc(100% - var(--fw-space-md) * 2); font-family: var(--fw-font-body); font-size: var(--c-text); pointer-events: none",
			ds.Attr(`[data-pos$="end"]`, "inset-inline-end: max(var(--fw-space-md), env(safe-area-inset-right))"),
			ds.Attr(`[data-pos$="start"]`, "inset-inline-start: max(var(--fw-space-md), env(safe-area-inset-left))"),
			ds.Attr(`[data-pos="top"]`, "left: 50%; transform: translateX(-50%)"),
			ds.Attr(`[data-pos="bottom"]`, "left: 50%; transform: translateX(-50%)"),
			ds.Attr(`[data-pos^="top"]`, "top: max(var(--fw-space-md), env(safe-area-inset-top))"),
			ds.Attr(`[data-pos^="bottom"]`, "bottom: max(var(--fw-space-md), env(safe-area-inset-bottom))"))
	}}
	toastCard = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("pointer-events: auto; display: flex; align-items: flex-start; gap: var(--fw-space-sm); min-width: 0; overflow-wrap: break-word; padding: var(--fw-space-sm) var(--fw-space-md); background: var(--fw-bg); color: var(--fw-fg); border: var(--fw-line-default); border-inline-start: var(--fw-border-width-accent) solid var(--w-tone); border-radius: var(--fw-radius-md); box-shadow: var(--fw-shadow-float)", toneRules()...)
	}}
	toneMark = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: inline-grid; place-items: center; flex: none; width: var(--fw-text-xl); height: var(--fw-text-xl); border-radius: var(--fw-radius-full); border: var(--fw-border-width-strong) solid var(--w-tone); font-size: var(--fw-text-sm); font-weight: var(--fw-weight-bold); line-height: var(--fw-leading-none)")
	}}
)

// NewToaster makes a toaster owned by ctx.
func NewToaster(ctx context.Context, o ToasterOpts) *Toaster {
	if o.Max <= 0 {
		o.Max = 3
	}
	if o.Duration == 0 {
		o.Duration = ds.Duration("--fw-delay-toast")
	}
	if o.Portal == "" {
		o.Portal = DefaultPortal
	}
	if ds.Dev {
		warn("Toaster", o.Common, unknownValue("Position", o.Position, ToastBottomEnd, ToastBottomStart, ToastBottom, ToastTopEnd, ToastTopStart, ToastTop))
	}
	t := &Toaster{o: o, ctx: ctx, toasts: map[string]Toast{}, prefix: o.ElementID(ctx, "toaster"),
		manager: a11y.NewToastManager(ctx, a11y.WithMaxToasts(o.Max), a11y.WithDefaultDuration(o.Duration)),
		list:    rx.NewKeyedList([]a11y.ToastItem{}, func(it a11y.ToastItem) string { return it.ID })}
	// The keyed list is what anim.ForFLIP animates.
	rx.WatchSync(ctx, func(track *rx.Track) {
		items := t.manager.Items(track)
		if o.NewestFirst {
			for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
				items[i], items[j] = items[j], items[i]
			}
		}
		rx.Reconcile(ctx, t.list, items)
	})
	return t
}

// Show raises a toast and returns its ID.
func (t *Toaster) Show(toast Toast) string {
	if toast.ID == "" {
		t.next++
		toast.ID = t.prefix + "-" + strconv.Itoa(t.next)
	}
	if ds.Dev && toast.Title.Zero() && toast.Message.Zero() {
		ds.Warn("widgets.Toaster: a toast has neither Title nor Message, so it shows nothing.")
	}
	level := map[Tone]a11y.ToastLevel{ToneSuccess: a11y.ToastSuccess, ToneWarning: a11y.ToastWarning, ToneDanger: a11y.ToastError}[toast.Tone]
	t.toasts[toast.ID] = toast
	title, message := "", ""
	if !toast.Title.Zero() {
		title = toast.Title.Resolve(t.ctx)
	}
	if !toast.Message.Zero() {
		message = toast.Message.Resolve(t.ctx)
	}
	t.manager.Push(a11y.ToastItem{ID: toast.ID, Title: title, Message: message, Level: level, Duration: toast.Duration})
	return toast.ID
}

// Dismiss takes one toast down.
func (t *Toaster) Dismiss(id string) { t.manager.Dismiss(id) }

// Clear takes them all down.
func (t *Toaster) Clear() { t.manager.Clear() }

// Count is how many are up.
func (t *Toaster) Count(track *rx.Track) int { return len(t.manager.Items(track)) }

// Node is the region the toasts appear in. Render it once.
func (t *Toaster) Node(ctx context.Context) h.Node {
	o := t.o
	rise := anim.SlideUp
	pos := string(o.Position)
	if pos == "" {
		pos = "bottom-end"
	}
	if pos[0] == 't' {
		rise = anim.SlideDown
	}
	trans := anim.Slide(rise, anim.WithDistance(int(ds.Pixels("--fw-motion-slide-sm"))), anim.WithDuration(ds.Duration("--fw-duration-moderate")))
	flip := anim.FLIPOpts{Duration: ds.Duration("--fw-duration-slow"), Easing: ds.Value("--fw-ease"), Enter: &trans, Exit: &trans, PopLayout: true}
	return h.Portal(o.Portal, func(ctx context.Context) h.Node {
		name := o.AriaLabel
		if name.Zero() {
			name = kit.Msg("wg.notifications")
		}
		items := []h.Item{toastRegion.Sheet(), t.manager.Region(), h.Attr("data-pos", pos), o.SizeAttr(), name.Attr(ctx, "aria-label")}
		if o.Mode != nil {
			items = append(items, h.BindAttr("data-theme", o.Mode))
		}
		items = append(items, o.Attrs...)
		items = append(items, anim.ForFLIP(t.list, flip, func(ctx context.Context, row rx.Read[a11y.ToastItem], _ rx.Read[int]) h.Node {
			item := row.Peek()
			toast := t.toasts[item.ID]
			card := []h.Item{toastCard.Sheet(), t.manager.Toast(item), toast.Tone.attr(),
				glyph(toast.Tone.glyph(), toneMark.Sheet()),
				h.Div(colTight.Sheet(), grow.Sheet(), text(ctx, toast.Title, "strong", ds.Strong), text(ctx, toast.Message, "span", ds.Soft),
					when(!toast.ActionLabel.Zero(), func() h.Node {
						return h.Span(rowWrap.Sheet(), kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: kit.SizeSm}, Label: toast.ActionLabel, Variant: kit.Secondary, OnClick: func() {
							if toast.OnAction != nil {
								toast.OnAction()
							}
							if !toast.KeepOnAction {
								t.Dismiss(item.ID)
							}
						}}))
					}))}
			if !o.NoDismiss {
				card = append(card, kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: kit.SizeSm}, Label: kit.Msg("wg.dismiss"), Variant: kit.Ghost, IconOnly: true, Icon: "\u00d7", OnClick: func() {
					t.Dismiss(item.ID)
					if o.OnDismiss != nil {
						o.OnDismiss(item.ID)
					}
				}}))
			}
			return h.Div(card...)
		}))
		return h.Div(items...)
	})
}
