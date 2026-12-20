package widgets

import (
	"context"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"slices"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// TagInputOpts parameterises TagInput.
type TagInputOpts struct {
	kit.Common
	Label           kit.Text
	Tags            *rx.Signal[[]string]
	Placeholder     kit.Text
	Max             int // 0 means no limit
	AllowDuplicates bool
	Suggestions     []string
	ReadOnly        rx.Getter[bool]
	Validate        func(tag string) kit.Text // non-zero text refuses the tag
	OnChange        func(tags []string)
}

var (
	tagBox = ds.Lazy{Build: func() css.Sheet {
		return sized("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-2xs); min-width: 0; min-height: var(--c-icon); padding: var(--fw-space-2xs); background: var(--fw-surface-elev); border: var(--fw-line-default); border-radius: var(--fw-radius-sm)",
			motion(css.Transition("var(--fw-transition-focus)")),
			ds.Attr(`[aria-invalid="true"]`, "border-color: var(--fw-red)"))
	}}
	tagChips = ds.Lazy{Build: func() css.Sheet { return ds.SX("display: contents") }}
	tagChip  = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: inline-flex; align-items: center; gap: var(--fw-space-2xs); max-width: 100%; min-width: 0; overflow-wrap: anywhere; padding: 0 var(--fw-space-2xs) 0 var(--fw-space-xs); background: var(--fw-surface-alt); border: var(--fw-line-subtle); border-radius: var(--fw-radius-sm)")
	}}
	tagField = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("flex: 1; min-width: var(--fw-size-chip-input); padding: 0 var(--fw-space-2xs); font: inherit; font-size: var(--c-text); color: var(--fw-fg); background: transparent; border: none", ds.FocusRing, ds.Touch())
	}}
	tagError = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("margin: 0; font-size: var(--fw-text-sm); font-weight: var(--fw-weight-semibold); color: var(--fw-red)")
	}}
	tagLabel = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("font-size: var(--fw-text-md); font-weight: var(--fw-weight-semibold); color: var(--fw-fg-soft)")
	}}
)

// TagInput collects short words: type and press Enter or a comma; Backspace on
// an empty field takes the last one back.
func TagInput(ctx context.Context, o TagInputOpts) h.Node {
	if ds.Dev {
		var p []string
		if o.Label.Zero() && o.AriaLabel.Zero() {
			p = append(p, "has no accessible name; set Label or AriaLabel")
		}
		if o.Tags == nil {
			p = append(p, "Tags is nil, so the widget is not connected to your state; pass rx.NewEqual([]string{}, slices.Equal[[]string])")
		}
		warn("TagInput", o.Common, p)
	}
	id := o.ElementID(ctx, "tags")
	tags := sliceSignal(o.Tags)
	draft := rx.New("")
	refused := rx.New("")
	var reason kit.Text
	list := rx.NewKeyedList(unique(tags.Peek()), func(s string) string { return s })
	chips := a11y.NewChipList(ctx, a11y.ChipListOptions{Initial: tags.Peek(), Max: o.Max, AllowDuplicates: o.AllowDuplicates, OnChange: func(next []string) {
		tags.Set(next)
		if o.OnChange != nil {
			o.OnChange(next)
		}
	}})
	// Code can change the tags by setting Tags.
	rx.WatchSync(ctx, func(t *rx.Track) {
		next := tags.Get(t)
		if !slices.Equal(chips.ChipsSignal().Peek(), next) {
			chips.ChipsSignal().Set(slices.Clone(next))
		}
		rx.Reconcile(ctx, list, unique(next))
	})
	locked := func(t *rx.Track) bool { return o.IsDisabled(t) || o.ReadOnly != nil && o.ReadOnly(t) }
	add := func() {
		tag := strings.TrimSpace(strings.TrimSuffix(draft.Peek(), ","))
		if tag == "" || locked(rx.Untracked()) {
			return
		}
		if o.Validate != nil {
			if why := o.Validate(tag); !why.Zero() {
				reason = why
				refused.Set(tag)
				return
			}
		}
		if chips.Add(tag) {
			draft.Set("")
			refused.Set("")
		}
	}

	invalid := func(t *rx.Track) bool { return refused.Get(t) != "" }
	field := []h.Item{tagField.Sheet(), h.ID(id + "-field"), h.Type("text"), h.BindValue(draft), h.Attr("enterkeyhint", "enter"),
		h.BindAttr("aria-invalid", flag(invalid)), h.DisabledIf(o.IsDisabled),
		h.OnInput(func(e h.Event) {
			refused.Set("")
			if strings.HasSuffix(e.Value(), ",") {
				draft.Set(e.Value())
				add()
			}
		}),
		h.OnKeyDown(func(e h.Event) {
			switch {
			case e.Key() == "Enter" && !e.IsComposing():
				e.PreventDefault()
				add()
			case e.Key() == "Backspace" && draft.Peek() == "" && !locked(rx.Untracked()):
				if now := chips.ChipsSignal().Peek(); len(now) > 0 {
					chips.Remove(len(now) - 1)
				}
			}
		})}
	if o.ReadOnly != nil {
		field = append(field, h.BindAttr("data-readonly", flag(o.ReadOnly)))
	}
	if !o.Placeholder.Zero() {
		field = append(field, o.Placeholder.Attr(ctx, "placeholder"))
	}
	if !o.AriaLabel.Zero() || o.Label.Zero() {
		field = append(field, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	if !o.Description.Zero() {
		field = append(field, h.Aria("describedby", id+"-desc"))
	}
	if len(o.Suggestions) > 0 {
		field = append(field, h.Attr("list", id+"-list"))
	}

	trans := anim.Scale(anim.WithDuration(ds.Duration("--fw-duration-moderate")))
	flip := anim.FLIPOpts{Duration: ds.Duration("--fw-duration-slow"), Easing: ds.Value("--fw-ease"), Enter: &trans, Exit: &trans, PopLayout: true}
	rows := anim.ForFLIP(list, flip, func(ctx context.Context, row rx.Read[string], _ rx.Read[int]) h.Node {
		tag := row.Peek()
		return h.Span(tagChip.Sheet(), h.Span(tag0.Sheet(), h.T(tag)), h.If(func(t *rx.Track) bool { return !locked(t) }, func(ctx context.Context) h.Node {
			return h.Button(badgeRemove.Sheet(), h.Type("button"), o.SizeAttr(), kit.Msg("wg.remove", i18n.Str("item", tag)).Attr(ctx, "aria-label"),
				h.Click(func() { chips.RemoveValue(tag) }), h.T("\u00d7"))
		}))
	})

	items := []h.Item{root.Sheet(), o.SizeAttr()}
	items = append(items, o.Attrs...)
	if !o.Label.Zero() {
		items = append(items, h.Label(tagLabel.Sheet(), h.HtmlFor(id+"-field"), o.Label.Node(ctx)))
	}
	items = append(items, h.Div(tagBox.Sheet(), h.ID(id), o.SizeAttr(), h.BindAttr("aria-invalid", flag(invalid)), h.Span(tagChips.Sheet(), rows), h.Input(field...)))
	if len(o.Suggestions) > 0 {
		options := []h.Item{h.ID(id + "-list")}
		for _, s := range o.Suggestions {
			options = append(options, h.Option(h.Value(s)))
		}
		items = append(items, h.Datalist(options...))
	}
	items = append(items, hint(ctx, o.Common, id), h.Div(h.Aria("live", "polite"), h.If(invalid, func(ctx context.Context) h.Node {
		return h.P(tagError.Sheet(), reason.Node(ctx))
	})))
	return o.Themed(h.Div(items...), true)
}

var tag0 = ds.Lazy{Build: func() css.Sheet { return ds.SX("min-width: 0") }}

// unique drops repeats, which a keyed list cannot hold.
func unique(list []string) []string {
	out := make([]string, 0, len(list))
	for _, s := range list {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}
