package widgets

import (
	"context"
	"strconv"
	"sync"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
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
	ID            string // showing an ID that is already up replaces it
	Title         kit.Text
	Text          kit.Text
	Tone          Tone
	Duration      time.Duration // 0 uses the toaster's; negative stays until dismissed. The time stands still under the pointer and the focus
	ActionLabel   kit.Text
	OnAction      func()
	KeepOnAction  bool               // stay after the action
	DismissPolicy ToastDismissPolicy // overrides the toaster's close-button setting
}

// ToastDismissPolicy controls whether one toast has a user close button.
type ToastDismissPolicy string

// The per-toast dismissal policies.
const (
	ToastDismissInherit ToastDismissPolicy = ""
	ToastDismissShow    ToastDismissPolicy = "show"
	ToastDismissHide    ToastDismissPolicy = "hide"
)

// ToastWidth selects a token-backed maximum width for a toast stack.
type ToastWidth string

// The toast stack widths.
const (
	ToastWidthDefault ToastWidth = ""
	ToastWidthMenu    ToastWidth = "menu"
	ToastWidthPanel   ToastWidth = "panel"
)

// ToastInset selects the token-backed space between the stack and viewport.
type ToastInset string

// The toast stack insets.
const (
	ToastInsetDefault ToastInset = ""
	ToastInsetXS      ToastInset = "xs"
	ToastInsetSM      ToastInset = "sm"
	ToastInsetMD      ToastInset = "md"
	ToastInsetLG      ToastInset = "lg"
)

// ToasterOpts parameterises a Toaster. ID, Size, Mode, AriaLabel and Attrs of
// Common apply to the region.
type ToasterOpts struct {
	kit.Common
	Position    ToastPosition
	Width       ToastWidth
	Gap         Gap
	Inset       ToastInset
	Max         int           // on screen at once; 3 when 0
	Duration    time.Duration // how long each stays; the toast delay token when 0
	NoDismiss   bool          // no close button
	NewestFirst bool          // the newest sits on top
	// Manager is a toast manager the application already shares, for example one
	// held by its store. The toaster then draws what is pushed to it, from any
	// code, as well as what Show raises; Max and Duration are the manager's own.
	// The time of a toast stands still under the pointer and the focus only when
	// Show raised it with a Duration, because a manager cannot stop its own timers.
	Manager *a11y.ToastManager
	// ItemAttrs are extra attributes of every toast, such as a test id.
	ItemAttrs []h.Item
	Portal    string
	OnDismiss func(id string) // the user closed one
}

// Toaster shows notifications. Make one with NewToaster, put its Node on the
// page once, and call Show from anywhere. While the pointer or the focus is on
// one of its toasts, the time of all of them stands still; afterwards each has
// its full time again.
type Toaster struct {
	o       ToasterOpts
	ctx     context.Context
	manager *a11y.ToastManager
	list    *rx.KeyedList[string, *toastEntry]
	changed *rx.Signal[uint64]
	clock   *toastClock
	prefix  string

	mu       sync.Mutex
	toasts   map[string]*toastEntry
	next     int
	revision uint64
	pending  int
}

type toastEntry struct {
	Toast
	item     a11y.ToastItem
	revision uint64
	leaving  *rx.Signal[bool]
}

var (
	toastNarrow = "(max-width: " + ds.Value("--fw-size-toast-narrow") + ")"
	toastRegion = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("container-type: inline-size; position: fixed; z-index: var(--fw-z-toast); display: flex; flex-direction: column; gap: var(--fw-space-sm); width: var(--fw-size-toast); max-width: calc(100% - var(--fw-space-md) * 2); font-family: var(--fw-font-body); font-size: var(--c-text); pointer-events: none"),
			css.AttrSel(`[data-toast-width="menu"]`, css.Decls("width: var(--fw-size-menu)")),
			css.AttrSel(`[data-toast-width="panel"]`, css.Decls("width: var(--fw-size-panel)")),
			css.AttrSel(`[data-toast-gap="none"]`, css.Decls("gap: 0")),
			css.AttrSel(`[data-toast-gap="xs"]`, css.Decls("gap: var(--fw-space-xs)")),
			css.AttrSel(`[data-toast-gap="md"]`, css.Decls("gap: var(--fw-space-md)")),
			css.AttrSel(`[data-toast-gap="lg"]`, css.Decls("gap: var(--fw-space-lg)")),
			css.AttrSel(`[data-toast-inset="xs"]`, css.Decls("--w-toast-inset: var(--fw-space-xs)")),
			css.AttrSel(`[data-toast-inset="sm"]`, css.Decls("--w-toast-inset: var(--fw-space-sm)")),
			css.AttrSel(`[data-toast-inset="md"]`, css.Decls("--w-toast-inset: var(--fw-space-md)")),
			css.AttrSel(`[data-toast-inset="lg"]`, css.Decls("--w-toast-inset: var(--fw-space-lg)")),
			css.AttrSel(`[data-pos$="end"]`, css.Decls("inset-inline-end: max(var(--w-toast-inset, var(--fw-space-md)), env(safe-area-inset-right))")),
			css.AttrSel(`[data-pos$="start"]`, css.Decls("inset-inline-start: max(var(--w-toast-inset, var(--fw-space-md)), env(safe-area-inset-left))")),
			css.AttrSel(`[data-pos="top"]`, css.Decls("left: 50%; transform: translateX(-50%)")),
			css.AttrSel(`[data-pos="bottom"]`, css.Decls("left: 50%; transform: translateX(-50%)")),
			css.AttrSel(`[data-pos^="top"]`, css.Decls("top: calc(max(var(--w-toast-inset, var(--fw-space-md)), env(safe-area-inset-top)) + var(--fw-inset-toast))")),
			css.AttrSel(`[data-pos^="bottom"]`, css.Decls("bottom: calc(max(var(--w-toast-inset, var(--fw-space-md)), env(safe-area-inset-bottom)) + var(--fw-inset-toast) + var(--w-bottom-bar-space, var(--fw-inset-bar)))")))
	}}
	// In a stack that is narrow for its letters, the words take the full first
	// row and the mark, action and close button share the row beneath them, so no
	// tall empty row sits above the words and no word breaks.
	toastCard = ds.Lazy{Build: func() css.Sheet {
		return css.Style(append([]css.Rule{css.Container(toastNarrow, css.Decls("flex-wrap: wrap; align-items: center; gap: var(--fw-space-2xs); padding: var(--fw-space-xs) var(--fw-space-2xs)")), css.Decls("pointer-events: auto; display: flex; align-items: flex-start; gap: var(--fw-space-sm); min-width: 0; overflow-wrap: break-word; padding: var(--fw-space-sm) var(--fw-space-md); background: var(--fw-bg); color: var(--fw-fg); border: var(--fw-line-default); border-inline-start: var(--fw-border-width-accent) solid var(--w-tone); border-radius: var(--fw-radius-md); box-shadow: var(--fw-shadow-float)")}, toneRules()...)...)
	}}
	// The words wrap beside the action while they keep a readable width; the action
	// drops below only when that width is not there.
	toastBody = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex: 1; flex-flow: row wrap; align-items: center; justify-content: space-between; gap: var(--fw-space-2xs) var(--fw-space-sm); min-width: 0"),
			css.Container(toastNarrow, css.Decls("display: contents")))
	}}
	toastWords = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex: 1 1 var(--fw-size-words); flex-direction: column; gap: var(--fw-space-2xs); max-width: 100%"),
			css.Container(toastNarrow, css.Decls("order: 0; flex-basis: 100%")))
	}}
	toastAction = ds.Lazy{Build: func() css.Sheet {
		return css.Style(rowWrap.Sheet(), css.Container(toastNarrow, css.Decls("order: 2")))
	}}
	toastDismiss = ds.Lazy{Build: func() css.Sheet {
		return css.Style(atEnd.Sheet(), css.Container(toastNarrow, css.Decls("order: 3; margin-inline-start: auto")))
	}}
	toneMark = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-grid; place-items: center; flex: none; width: var(--fw-text-xl); height: var(--fw-text-xl); border-radius: var(--fw-radius-full); border: var(--fw-border-width-strong) solid var(--w-tone); font-size: var(--fw-text-sm); font-weight: var(--fw-weight-bold); line-height: var(--fw-leading-none)"),
			css.Container(toastNarrow, css.Decls("order: 1")))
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
		p := unknownValue("Position", o.Position, ToastBottomEnd, ToastBottomStart, ToastBottom, ToastTopEnd, ToastTopStart, ToastTop)
		p = append(p, unknownValue("Width", o.Width, ToastWidthDefault, ToastWidthMenu, ToastWidthPanel)...)
		p = append(p, unknownValue("Gap", o.Gap, GapMD, GapNone, GapXS, GapSM, GapLG)...)
		p = append(p, unknownValue("Inset", o.Inset, ToastInsetDefault, ToastInsetXS, ToastInsetSM, ToastInsetMD, ToastInsetLG)...)
		warn("Toaster", o.Common, p)
	}
	t := &Toaster{o: o, ctx: ctx, toasts: map[string]*toastEntry{}, prefix: o.ElementID(ctx, "toaster"), changed: rx.New(uint64(0)),
		manager: o.Manager,
		list:    rx.NewKeyedList(nil, func(it *toastEntry) string { return it.ID })}
	if t.manager == nil {
		t.manager = a11y.NewToastManager(ctx, a11y.WithMaxToasts(o.Max), a11y.WithDefaultDuration(o.Duration))
	}
	t.clock = newToastClock(ctx, t.manager.Dismiss)
	rx.OnCleanup(ctx, func() {
		t.clock.close()
		t.mu.Lock()
		old := t.toasts
		t.toasts = nil
		t.mu.Unlock()
		for _, e := range old {
			e.leaving.Set(true)
		}
		rx.Reconcile(ctx, t.list, nil)
	})
	// The manager owns ordering, expiry and eviction. A replacement may
	// change only a callback, which is invisible to the manager's equality.
	rx.WatchSync(ctx, func(track *rx.Track) {
		t.changed.Get(track)
		items := t.manager.Items(track)
		t.mu.Lock()
		if t.pending != 0 || t.toasts == nil {
			t.mu.Unlock()
			return
		}
		rows := make([]*toastEntry, 0, len(items))
		active := make(map[string]*toastEntry, len(items))
		for i := range items {
			if o.NewestFirst {
				i = len(items) - 1 - i
			}
			item := items[i]
			row := t.toasts[item.ID]
			// A shared manager can add or replace a toast outside Show.
			if row == nil || row.item != item {
				t.revision++
				row = &toastEntry{Toast: fromItem(item), item: item, revision: t.revision, leaving: rx.New(false)}
			}
			rows = append(rows, row)
			active[row.ID] = row
		}
		var leaving []*toastEntry
		for id, old := range t.toasts {
			if active[id] != old {
				leaving = append(leaving, old)
			}
		}
		keepIDs := make(map[string]struct{}, len(active))
		for id := range active {
			keepIDs[id] = struct{}{}
		}
		t.toasts = active
		t.mu.Unlock()
		// Release each departing card's DOM id before reconciliation so a new
		// toast with the same ID can mount while the old card slides out.
		for _, old := range leaving {
			old.leaving.Set(true)
		}
		t.clock.keep(func(id string) bool {
			_, ok := keepIDs[id]
			return ok
		})
		rx.Reconcile(ctx, t.list, rows)
	})
	return t
}

// Show raises a toast and returns its ID.
func (t *Toaster) Show(toast Toast) string {
	if ds.Dev && toast.Title.Zero() && toast.Text.Zero() {
		ds.Warn("widgets.Toaster: a toast has neither Title nor Text, so it shows nothing.")
	}
	if ds.Dev {
		warn("Toast", kit.Common{}, unknownValue("DismissPolicy", toast.DismissPolicy, ToastDismissInherit, ToastDismissShow, ToastDismissHide))
	}
	level := map[Tone]a11y.ToastLevel{ToneSuccess: a11y.ToastSuccess, ToneWarning: a11y.ToastWarning, ToneDanger: a11y.ToastError}[toast.Tone]
	title, message := "", ""
	if !toast.Title.Zero() {
		title = toast.Title.Resolve(t.ctx)
	}
	if !toast.Text.Zero() {
		message = toast.Text.Resolve(t.ctx)
	}
	t.mu.Lock()
	if t.toasts == nil {
		t.mu.Unlock()
		return toast.ID
	}
	for toast.ID == "" {
		t.next++
		toast.ID = t.prefix + "-" + strconv.Itoa(t.next)
		if t.toasts[toast.ID] != nil {
			toast.ID = ""
		}
	}
	t.revision++
	item := a11y.ToastItem{ID: toast.ID, Title: title, Message: message, Level: level, Duration: toast.Duration}
	// The manager cannot stop a timer, so the toaster keeps the time itself. Only
	// a shared manager knows how long its toasts stay by default.
	stays := toast.Duration
	if stays == 0 && t.o.Manager == nil {
		stays = t.o.Duration
	}
	if stays != 0 {
		item.Duration = -1
	}
	entry := &toastEntry{Toast: toast, item: item, revision: t.revision, leaving: rx.New(false)}
	replaced := t.toasts[toast.ID]
	t.toasts[toast.ID] = entry
	t.pending++
	t.mu.Unlock()
	if replaced != nil {
		replaced.leaving.Set(true)
	}

	t.manager.Push(item)
	t.mu.Lock()
	t.pending--
	t.mu.Unlock()
	t.clock.start(toast.ID, stays)
	t.changed.Set(entry.revision)
	return toast.ID
}

// Dismiss takes one toast down.
func (t *Toaster) Dismiss(id string) { t.manager.Dismiss(id) }

// Clear takes them all down.
func (t *Toaster) Clear() { t.manager.Clear() }

// Count is how many are up.
func (t *Toaster) Count(track *rx.Track) int { return len(t.manager.Items(track)) }

// Has reports whether a toast with id is currently up.
func (t *Toaster) Has(id string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.toasts != nil && t.toasts[id] != nil
}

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
		items := []h.Item{toastRegion.Sheet(), h.ID(t.prefix), h.Role("region"), h.Aria("live", "polite"), spared(), h.Attr("data-pos", pos), h.Attr("data-toast-width", string(o.Width)), h.Attr("data-toast-gap", string(o.Gap)), h.Attr("data-toast-inset", string(o.Inset)), o.SizeAttr(), name.Attr(ctx, "aria-label")}
		if o.Mode != nil {
			items = append(items, h.BindAttr("data-theme", o.Mode))
		}
		items = append(items, o.MotionItems()...)
		items = append(items, o.Attrs...)
		items = append(items, motionRows(o.Common, t.list, flip, func(ctx context.Context, row rx.Read[*toastEntry], _ rx.Read[int]) h.Node {
			// Keep the animation key stable but rebuild the card on replacement.
			return h.Div(h.ForSlice(func(track *rx.Track) []*toastEntry { return []*toastEntry{row.Get(track)} },
				func(e *toastEntry) uint64 { return e.revision },
				func(a, b *toastEntry) bool { return a == b },
				func(ctx context.Context, r rx.Read[*toastEntry], _ rx.Read[int]) h.Node { return t.card(ctx, r.Peek()) }))
		}))
		return h.Div(items...)
	})
}

func (t *Toaster) card(ctx context.Context, toast *toastEntry) h.Node {
	item := toast.item
	// Clear the static ID before passing to ToastManager so the reactive id
	// binding owns it and drops it as soon as the card starts leaving.
	meta := item
	meta.ID = ""
	card := []h.Item{toastCard.Sheet(), h.BindAttr("id", func(track *rx.Track) string {
		if toast.leaving.Get(track) {
			return ""
		}
		return item.ID
	}), t.manager.Toast(meta), toast.Tone.attr(), t.clock.watch(ctx, item.ID),
		glyph(toast.Tone.glyph(), toneMark.Sheet()),
		h.Div(toastBody.Sheet(), h.Div(toastWords.Sheet(), text(ctx, toast.Title, "strong", ds.Strong), text(ctx, toast.Text, "span", ds.Soft)),
			when(!toast.ActionLabel.Zero(), func() h.Node {
				return h.Span(toastAction.Sheet(), kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: kit.SizeSm}, Label: toast.ActionLabel, Variant: kit.Secondary, OnClick: func() {
					if !t.current(toast) {
						return
					}
					if toast.OnAction != nil {
						toast.OnAction()
					}
					if !toast.KeepOnAction && t.current(toast) {
						t.Dismiss(item.ID)
					}
				}}))
			}))}
	card = append(card, t.o.ItemAttrs...)
	dismiss := !t.o.NoDismiss
	if toast.DismissPolicy == ToastDismissShow {
		dismiss = true
	} else if toast.DismissPolicy == ToastDismissHide {
		dismiss = false
	}
	if dismiss {
		card = append(card, h.Span(toastDismiss.Sheet(), kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: kit.SizeSm}, Label: kit.Msg("wg.dismiss"), Variant: kit.Ghost, IconOnly: true, Icon: "\u00d7", OnClick: func() {
			if !t.current(toast) {
				return
			}
			t.Dismiss(item.ID)
			if t.o.OnDismiss != nil {
				t.o.OnDismiss(item.ID)
			}
		}})))
	}
	return h.Div(card...)
}

func (t *Toaster) current(entry *toastEntry) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.toasts[entry.ID] == entry
}

// fromItem is the toast for an item that was pushed straight to a shared
// manager, which carries its words and level but no Toast.
func fromItem(it a11y.ToastItem) Toast {
	tone := map[a11y.ToastLevel]Tone{a11y.ToastSuccess: ToneSuccess, a11y.ToastWarning: ToneWarning, a11y.ToastError: ToneDanger}[it.Level]
	return Toast{ID: it.ID, Title: kit.Lit(it.Title), Text: kit.Lit(it.Message), Tone: tone}
}
