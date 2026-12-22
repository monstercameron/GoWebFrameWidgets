package widgets

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// ChangedField is one value a ProposedChange would replace. An empty Before or
// After reads "empty", so a value that is added or removed still has words.
type ChangedField struct {
	Name          kit.Text // what changes, such as "Category"; optional
	Before, After kit.Text // the value now, and the value after the change
}

// ProposedChange is one change a ChangeReview offers to make.
type ProposedChange struct {
	ID      string         // identifies the change in Excluded and OnApply; a second change with an ID is left out
	Title   kit.Text       // what it is about, which also names its checkbox
	Detail  kit.Text       // a line under the title, such as where the change comes from
	Fields  []ChangedField // what it replaces
	Problem kit.Text       // why it cannot be made any more; such a change is shown and cannot be chosen
}

// ChangeReviewOpts parameterises ChangeReview.
type ChangeReviewOpts struct {
	kit.Common
	Label   kit.Text // names the group; "Proposed changes" when unset
	Changes rx.Getter[[]ProposedChange]
	// Excluded holds the IDs of the changes answered with no; nil keeps it inside.
	// An ID that is not in Changes is ignored and kept, so a change that comes back
	// comes back excluded.
	Excluded *rx.Signal[[]string]
	Apply    func(count int) kit.Text // the words of the apply button; "Make 11 changes" when unset
	OnApply  func(ids []string)       // the apply button, with the IDs left, in the order of Changes
	OnReject func()                   // every change was turned down; nil hides the button
}

var (
	changeReviewStyle = ds.Lazy{Build: func() css.Sheet {
		// The words for a screen reader are positioned; this is their containing block.
		return css.Style(root.Sheet(), css.Decls("position: relative; gap: var(--fw-space-sm); border-radius: var(--fw-radius-sm)"), ds.FocusRing)
	}}
	changeReviewList = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("list-style: none; margin: 0; padding: 0; min-width: 0; border-block: var(--fw-line-subtle)"))
	}}
	changeReviewRow = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; min-width: 0; padding-block: var(--fw-space-2xs) var(--fw-space-sm); overflow-wrap: anywhere; --w-after: var(--fw-fg); --w-after-weight: var(--fw-weight-semibold)"),
			css.AttrSel(`[data-chosen="false"]`, css.Decls("--w-after: var(--fw-muted); --w-after-weight: var(--fw-weight-regular)")))
	}}
	changeReviewTitle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; align-items: center; gap: var(--fw-space-sm); min-width: 0; min-height: var(--c-icon); font-weight: var(--fw-weight-semibold)"))
	}}
	// The mark of a change that cannot be made stands where the others have their
	// checkbox, so the titles line up.
	changeReviewMark = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: none; width: var(--c-check); text-align: center; color: var(--fw-amber); font-weight: var(--fw-weight-bold)"))
	}}
	changeReviewBody = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-2xs); min-width: 0; padding-inline-start: calc(var(--c-check) + var(--fw-space-sm))"))
	}}
	changeReviewField = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: baseline; gap: 0 var(--fw-space-xs); min-width: 0; color: var(--fw-muted)"))
	}}
	changeReviewName = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("min-width: 0; padding-inline-end: var(--fw-space-2xs); color: var(--fw-fg-soft); font-weight: var(--fw-weight-medium)"))
	}}
	changeReviewAfter = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("min-width: 0; color: var(--w-after); font-weight: var(--w-after-weight)"))
	}}
	changeReviewProblem = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("color: color-mix(in srgb, var(--fw-amber) 70%, var(--fw-fg)); font-weight: var(--fw-weight-semibold)"))
	}}
	changeReviewCount = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: 1 1 auto; min-width: 0; color: var(--fw-muted); font-variant-numeric: tabular-nums"))
	}}
)

// ChangeReview lists proposed changes, each as what it is about and the values
// before and after, with a checkbox per change and one button that makes all that
// are left. Every change starts chosen, so leaving one out takes one press. A
// change with a Problem is shown without a checkbox and is never applied. The
// apply button counts what is left and is disabled when nothing is. Use
// ReviewQueue when competing versions of a record have to be compared.
//
// The widget changes nothing itself: take the applied changes out of Changes, and
// set Disabled while they are being made so they cannot be sent twice.
func ChangeReview(ctx context.Context, o ChangeReviewOpts) h.Node {
	if ds.Dev {
		warn("ChangeReview", o.Common, o.problems())
	}
	if o.Changes == nil {
		o.Changes = rx.Const([]ProposedChange(nil))
	}
	o.Changes = uniqueChanges(o.Changes)
	o.Excluded = sliceSignal(o.Excluded)
	id := o.ElementID(ctx, "changereview")
	name := o.Label
	if name.Zero() {
		name = kit.Msg("wg.changereview.label")
	}

	ref := &h.ElRef{}
	items := box(ctx, o.Common, id, changeReviewStyle.Sheet())
	items = append(items, h.Ref(ref), h.Role("group"), h.TabIndex(-1))
	if o.AriaLabel.Zero() {
		items = append(items, name.Attr(ctx, "aria-label"))
	}
	empty := func(t *rx.Track) bool { return len(o.Changes(t)) == 0 }
	items = append(items,
		h.If(func(t *rx.Track) bool { return !empty(t) }, func(ctx context.Context) h.Node {
			// Safari drops the list role of a list without markers. The data attribute
			// is the one a RecordList has, for the rules ds.Globals draws between rows.
			return h.Ul(changeReviewList.Sheet(), h.Role("list"), h.Data("record-list", "true"), h.ForSlice(o.Changes, func(c ProposedChange) string { return c.ID }, redraw[ProposedChange],
				func(ctx context.Context, change rx.Read[ProposedChange], _ rx.Read[int]) h.Node {
					return o.row(ctx, change)
				}))
		}),
		h.If(empty, func(ctx context.Context) h.Node {
			return h.P(hintStyle.Sheet(), kit.Msg("wg.changereview.none").Node(ctx))
		}))

	// A button that is disabled loses the focus to the page. The group takes it, so
	// the person who pressed the button is still where the changes are.
	button := func(disabled rx.Getter[bool]) kit.Common {
		focused := false
		rx.WatchSync(ctx, func(t *rx.Track) {
			if disabled(t) && focused {
				focused = false
				ref.Focus()
			}
		})
		common := inner(o.Common)
		common.Disabled = disabled
		common.Attrs = []h.Item{h.OnFocus(func(h.Event) { focused = true }), h.OnBlur(func(h.Event) { focused = false })}
		return common
	}
	foot := []h.Item{rowWrap.Sheet(), h.Span(changeReviewCount.Sheet(), h.Role("status"), h.Aria("live", "polite"), h.Aria("atomic", "true"), h.Text(func(t *rx.Track) string {
		able, left := o.left(t)
		return kit.Msg("wg.changereview.chosen", i18n.Str("count", strconv.Itoa(len(left))), i18n.Str("total", strconv.Itoa(able))).Getter(ctx)(t)
	}))}
	if o.OnReject != nil {
		common := button(func(t *rx.Track) bool { return o.IsDisabled(t) || empty(t) })
		foot = append(foot, kit.Button(ctx, kit.ButtonOpts{Common: common, Label: kit.Msg("wg.changereview.reject"), Variant: kit.Secondary, OnClick: o.OnReject}))
	}
	common := button(func(t *rx.Track) bool {
		_, left := o.left(t)
		return o.IsDisabled(t) || len(left) == 0
	})
	foot = append(foot, kit.Button(ctx, kit.ButtonOpts{Common: common, Label: o.applyLabel(ctx), OnClick: func() {
		if _, left := o.left(rx.Untracked()); len(left) > 0 && o.OnApply != nil {
			o.OnApply(left)
		}
	}}))
	items = append(items, h.Div(foot...), hint(ctx, o.Common, id))
	return o.Themed(h.Div(items...), true)
}

// uniqueChanges leaves out a change whose ID an earlier one has. An answer belongs
// to an ID, a list cannot hold one twice, and the count and OnApply must match what
// is shown. Changes often come from outside, also after the first render, so the
// mistake is reported whenever it arrives.
func uniqueChanges(changes rx.Getter[[]ProposedChange]) rx.Getter[[]ProposedChange] {
	return func(t *rx.Track) []ProposedChange {
		all := changes(t)
		seen := make(map[string]bool, len(all))
		out := make([]ProposedChange, 0, len(all))
		for _, c := range all {
			if seen[c.ID] {
				if ds.Dev {
					ds.Warn("widgets.ChangeReview: change ID " + strconv.Quote(c.ID) + " is used more than once, so only the first change with it is shown.")
				}
				continue
			}
			seen[c.ID] = true
			out = append(out, c)
		}
		return out
	}
}

// redraw compares two items as different, so a row's bindings read the new one.
// A kit.Text can hold a function, which nothing can compare. The row itself stays,
// and with it the focus.
func redraw[T any](T, T) bool { return false }

// left is how many changes can be made, and the IDs of those not excluded.
func (o ChangeReviewOpts) left(t *rx.Track) (able int, ids []string) {
	excluded := o.Excluded.Get(t)
	for _, c := range o.Changes(t) {
		if !c.Problem.Zero() {
			continue
		}
		able++
		if !slices.Contains(excluded, c.ID) {
			ids = append(ids, c.ID)
		}
	}
	return able, ids
}

// applyLabel is the apply button's text, which follows the count and the locale.
func (o ChangeReviewOpts) applyLabel(ctx context.Context) kit.Text {
	const key = "wg.changereview.apply"
	count := func(t *rx.Track) int { _, left := o.left(t); return len(left) }
	words := i18n.BindPlural(ctx, key, func(t *rx.Track) float64 { return float64(count(t)) })
	return kit.Fn(func(t *rx.Track) string {
		n := count(t)
		if o.Apply != nil {
			return o.Apply(n).Getter(ctx)(t)
		}
		if s := words(t); s != key {
			return s
		}
		// No catalogue: the same English fallback Msg has.
		forms := Plurals("en")[key]
		form := forms.Other
		if n == 1 {
			form = forms.One
		}
		return strings.ReplaceAll(form, "{count}", strconv.Itoa(n))
	})
}

// row is one change. Its bindings read the change, so a new version of it in
// Changes updates the text and leaves the checkbox, and the focus on it, in place.
func (o ChangeReviewOpts) row(ctx context.Context, change rx.Read[ProposedChange]) h.Node {
	key := change.Peek().ID
	bodyID := a11y.UseID(ctx, "change")
	title := kit.Fn(func(t *rx.Track) string {
		if s := change.Get(t).Title.Getter(ctx)(t); s != "" {
			return s
		}
		return key
	})
	blocked := func(t *rx.Track) bool { return !change.Get(t).Problem.Zero() }
	chosen := func(t *rx.Track) bool { return !slices.Contains(o.Excluded.Get(t), key) }
	line := func(style h.Item, get func(ProposedChange) kit.Text) h.Node {
		return h.If(func(t *rx.Track) bool { return !get(change.Get(t)).Zero() }, func(ctx context.Context) h.Node {
			return h.Div(style, h.Text(func(t *rx.Track) string { return get(change.Get(t)).Getter(ctx)(t) }))
		})
	}
	return h.Li(changeReviewRow.Sheet(), h.BindAttr("data-chosen", flag(func(t *rx.Track) bool { return chosen(t) && !blocked(t) })),
		h.Div(changeReviewTitle.Sheet(),
			h.If(func(t *rx.Track) bool { return !blocked(t) }, func(ctx context.Context) h.Node {
				return o.checkbox(ctx, key, title, chosen, bodyID)
			}),
			h.If(blocked, func(ctx context.Context) h.Node {
				return h.Fragment(glyph(ToneWarning.glyph(), changeReviewMark.Sheet()), h.Span(grow.Sheet(), title.Node(ctx)))
			})),
		h.Div(changeReviewBody.Sheet(), h.ID(bodyID),
			line(hintStyle.Sheet(), func(c ProposedChange) kit.Text { return c.Detail }),
			h.ForSlice(func(t *rx.Track) []indexedField {
				var out []indexedField
				for i, f := range change.Get(t).Fields {
					out = append(out, indexedField{i, f})
				}
				return out
			}, func(f indexedField) int { return f.index }, redraw[indexedField], func(ctx context.Context, f rx.Read[indexedField], _ rx.Read[int]) h.Node {
				return changedField(ctx, f)
			}),
			line(changeReviewProblem.Sheet(), func(c ProposedChange) kit.Text { return c.Problem })))
}

// checkbox says yes or no to one change. The title names it, and the values before
// and after describe it.
func (o ChangeReviewOpts) checkbox(ctx context.Context, key string, title kit.Text, chosen rx.Getter[bool], bodyID string) h.Node {
	checked := rx.New(chosen(rx.Untracked()))
	rx.WatchSync(ctx, func(t *rx.Track) { checked.Set(chosen(t)) })
	common := inner(o.Common)
	common.Attrs = []h.Item{h.Aria("describedby", bodyID)}
	return kit.Checkbox(ctx, kit.CheckboxOpts{Common: common, Label: title, Checked: checked, OnChange: func(yes bool) {
		now := slices.DeleteFunc(slices.Clone(o.Excluded.Peek()), func(id string) bool { return id == key })
		if !yes {
			now = append(now, key)
		}
		o.Excluded.Set(now)
	}})
}

// indexedField is a field and its place in the change, which identifies it.
type indexedField struct {
	index int
	ChangedField
}

// changedField is one line: the name, the value before, an arrow, the value after.
// The arrow is drawn only; a screen reader gets the words "Before" and "After".
func changedField(ctx context.Context, f rx.Read[indexedField]) h.Node {
	locale := i18n.Locale(ctx)
	value := func(word string, get func(indexedField) kit.Text, items ...h.Item) h.Node {
		return h.Span(append(items, h.Span(ds.SrOnly, kit.Msg(word).Node(ctx)), h.T(" "), h.Text(func(t *rx.Track) string {
			if s := get(f.Get(t)).Getter(ctx)(t); s != "" {
				return s
			}
			return kit.Msg("wg.changereview.empty").Getter(ctx)(t)
		}))...)
	}
	return h.Div(changeReviewField.Sheet(),
		h.If(func(t *rx.Track) bool { return !f.Get(t).Name.Zero() }, func(ctx context.Context) h.Node {
			return h.Span(changeReviewName.Sheet(), h.Text(func(t *rx.Track) string { return f.Get(t).Name.Getter(ctx)(t) }))
		}), h.T(" "),
		value("wg.changereview.before", func(f indexedField) kit.Text { return f.Before }), h.T(" "),
		h.Span(h.Aria("hidden", "true"), h.Text(func(t *rx.Track) string {
			if i18n.Dir(locale(t)) == "rtl" {
				return "\u2190"
			}
			return "\u2192"
		})), h.T(" "),
		value("wg.changereview.after", func(f indexedField) kit.Text { return f.After }, changeReviewAfter.Sheet()))
}
