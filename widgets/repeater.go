package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// RepeaterOpts parameterises a typed, keyed collection of editable rows.
type RepeaterOpts[K comparable, T any] struct {
	kit.Common
	Items       *rx.KeyedList[K, T]
	Key         func(T) K
	Render      func(context.Context, RepeaterRow[K, T]) h.Node
	New         func() T
	Validate    func(T) kit.Text
	Summary     kit.Text
	Error       kit.Text // aggregate message; Blocked controls whether Submit is allowed
	AddLabel    kit.Text
	RemoveLabel func(K) kit.Text
	SubmitLabel kit.Text
	Min         int
	Max         int
	ReadOnly    rx.Getter[bool]
	Blocked     rx.Getter[bool] // an application constraint, such as an unallocated balance
	OnSubmit    func()
	OnAdd       func(T)
	OnRemove    func(K, T)
	OnMove      func(K, int)
}

// RepeaterRow is the stable keyed context passed to a Repeater row builder.
type RepeaterRow[K comparable, T any] struct {
	Key      K
	Value    rx.Read[T]
	Index    rx.Read[int]
	Error    rx.Getter[kit.Text]
	ErrorID  string // set aria-describedby on the row's control when Error is non-empty
	ReadOnly rx.Getter[bool]
	Remove   func()
	MoveUp   func()
	MoveDown func()
}

var (
	repeaterRoot = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0"))
	}}
	repeaterRows = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0"))
	}}
	repeaterRow = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-xs); min-width: 0; padding: var(--fw-space-sm); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md); background: var(--fw-surface)"))
	}}
	repeaterActions = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-xs)"))
	}}
	repeaterError = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; color: var(--fw-fg); border-inline-start: var(--fw-border-width-strong) solid var(--fw-signal); padding-inline-start: var(--fw-space-xs); font-size: var(--fw-text-sm); font-weight: var(--fw-weight-semibold)"))
	}}
	repeaterSummary = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("margin: 0; color: var(--fw-muted)")) }}
)

// Repeater renders stable keyed rows with validation, bounded add/remove and
// move actions. Row values and validation remain owned by the caller.
func Repeater[K comparable, T any](ctx context.Context, o RepeaterOpts[K, T]) h.Node {
	if ds.Dev {
		var p []string
		if o.Items == nil {
			p = append(p, "Items is nil; pass a keyed collection")
		}
		if o.Render == nil {
			p = append(p, "Render is nil; provide a row builder")
		}
		if o.Key == nil {
			p = append(p, "Key is nil; provide the stable row key")
		}
		if o.Min < 0 || o.Max > 0 && o.Min > o.Max {
			p = append(p, "Min must be non-negative and no greater than Max")
		}
		warn("Repeater", o.Common, p)
	}
	list := o.Items
	if list == nil {
		list = rx.NewKeyedListEqual[K, T](nil, func(v T) K { var zero K; return zero }, nil)
	}
	id := o.ElementID(ctx, "repeater")
	readOnly := func(t *rx.Track) bool { return o.IsDisabled(t) || o.ReadOnly != nil && o.ReadOnly(t) }
	canAdd := func(t *rx.Track) bool {
		return !readOnly(t) && o.New != nil && (o.Max <= 0 || list.Len(t) < o.Max)
	}
	canSubmit := func(t *rx.Track) bool {
		if readOnly(t) || o.OnSubmit == nil || o.Blocked != nil && o.Blocked(t) || list.Len(t) < o.Min {
			return false
		}
		if o.Validate != nil {
			for _, row := range list.All(t) {
				if !o.Validate(row).Zero() {
					return false
				}
			}
		}
		return true
	}
	add := func() {
		if !canAdd(rx.Untracked()) {
			return
		}
		row := o.New()
		list.Append(row)
		if o.OnAdd != nil {
			o.OnAdd(row)
		}
	}
	flip := anim.FLIPOpts{Duration: ds.Duration("--fw-duration-moderate"), Easing: ds.Value("--fw-ease"), PopLayout: true}
	rows := motionRows(o.Common, list, flip, func(rowCtx context.Context, value rx.Read[T], index rx.Read[int]) h.Node {
		errorID := id + "-error-" + strconv.Itoa(index.Peek())
		var key K
		if o.Key != nil {
			key = o.Key(value.Peek())
		} else {
			keys := list.Keys(rx.Untracked())
			at := index.Peek()
			if at >= 0 && at < len(keys) {
				key = keys[at]
			}
		}
		rowError := func(t *rx.Track) kit.Text {
			current := value.Get(t)
			if o.Validate == nil {
				return kit.Text{}
			}
			return o.Validate(current)
		}
		remove := func() {
			if readOnly(rx.Untracked()) || list.PeekLen() <= o.Min {
				return
			}
			old, ok := list.RemoveKey(key)
			if ok && o.OnRemove != nil {
				o.OnRemove(key, old)
			}
		}
		move := func(delta int) {
			if readOnly(rx.Untracked()) {
				return
			}
			at := list.IndexOf(rx.Untracked(), key)
			to := at + delta
			if at < 0 || to < 0 || to >= list.PeekLen() || !list.MoveKey(key, to) {
				return
			}
			if o.OnMove != nil {
				o.OnMove(key, to)
			}
		}
		row := RepeaterRow[K, T]{Key: key, Value: value, Index: index, Error: rowError, ErrorID: errorID, ReadOnly: readOnly, Remove: remove, MoveUp: func() { move(-1) }, MoveDown: func() { move(1) }}
		content := h.Div(repeaterRow.Sheet(), h.Attr("data-row", ""), h.Role("group"), h.BindAttr("aria-label", func(t *rx.Track) string {
			return kit.Msg("wg.repeat.row", i18n.Int("n", index.Get(t)+1)).Getter(rowCtx)(t)
		}), h.If(func(t *rx.Track) bool { return !rowError(t).Zero() }, func(ctx context.Context) h.Node {
			return h.P(repeaterError.Sheet(), h.ID(errorID), h.Attr("role", "alert"), rowError(rx.Untracked()).Node(ctx))
		}), o.Render(rowCtx, row), h.Div(repeaterActions.Sheet(),
			kit.Button(rowCtx, kit.ButtonOpts{Common: repeaterButtonCommon(o.Common, func(t *rx.Track) bool { return readOnly(t) || index.Get(t) == 0 }), Label: kit.Msg("wg.repeat.up"), Variant: kit.Ghost, OnClick: func() { move(-1) }}),
			kit.Button(rowCtx, kit.ButtonOpts{Common: repeaterButtonCommon(o.Common, func(t *rx.Track) bool { return readOnly(t) || index.Get(t) >= list.Len(t)-1 }), Label: kit.Msg("wg.repeat.down"), Variant: kit.Ghost, OnClick: func() { move(1) }}),
			kit.Button(rowCtx, kit.ButtonOpts{Common: repeaterButtonCommon(o.Common, func(t *rx.Track) bool { return readOnly(t) || list.Len(t) <= o.Min }), Label: removeLabel(o, key), Variant: kit.Ghost, OnClick: remove}),
		))
		return content
	})
	items := []h.Item{repeaterRoot.Sheet(), h.ID(id), h.Attr("role", "group"), o.SizeAttr()}
	items = append(items, o.MotionItems()...)
	items = append(items, o.Attrs...)
	items = append(items, h.Div(repeaterRows.Sheet(), rows))
	if !o.Summary.Zero() {
		items = append(items, h.P(repeaterSummary.Sheet(), o.Summary.Node(ctx)))
	}
	if !o.Error.Zero() {
		items = append(items, h.P(repeaterError.Sheet(), h.Attr("role", "alert"), o.Error.Node(ctx)))
	}
	if o.AddLabel.Zero() {
		o.AddLabel = kit.Msg("wg.repeat.add")
	}
	items = append(items, h.If(canAdd, func(ctx context.Context) h.Node {
		return kit.Button(ctx, kit.ButtonOpts{Common: inner(o.Common), Label: o.AddLabel, Variant: kit.Secondary, OnClick: add})
	}))
	if o.OnSubmit != nil {
		if o.SubmitLabel.Zero() {
			o.SubmitLabel = kit.Msg("wg.submit")
		}
		items = append(items, kit.Button(ctx, kit.ButtonOpts{Common: repeaterButtonCommon(o.Common, func(t *rx.Track) bool { return !canSubmit(t) }), Label: o.SubmitLabel, OnClick: o.OnSubmit}))
	}
	return o.Themed(h.Div(items...), true)
}

func repeaterButtonCommon(common kit.Common, disabled rx.Getter[bool]) kit.Common {
	button := inner(common)
	button.Disabled = disabled
	return button
}

func removeLabel[K comparable, T any](o RepeaterOpts[K, T], key K) kit.Text {
	if o.RemoveLabel != nil {
		return o.RemoveLabel(key)
	}
	return kit.Msg("wg.repeat.remove")
}

// ForFLIP interprets zero duration as a request for the standard timing.
// A static list should skip both the measurement pass and delayed removal.
func motionRows[K comparable, T any](c kit.Common, list *rx.KeyedList[K, T], opts anim.FLIPOpts, render func(context.Context, rx.Read[T], rx.Read[int]) h.Node) h.Node {
	if c.Motion.Preset == kit.MotionNone {
		return h.For(list, render)
	}
	return anim.ForFLIP(list, c.ListMotion(opts), render)
}
