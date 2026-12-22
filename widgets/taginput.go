package widgets

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"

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
	ChipGap         TagChipGap
	Validate        func(tag string) kit.Text // non-zero text refuses the tag
	OnChange        func(tags []string)
	OnRemove        func(index int, tag string)
}

// TagChipGap selects the token spacing between wrapped tags.
type TagChipGap uint8

const (
	// TagChipGapDefault preserves the current extra small spacing.
	TagChipGapDefault TagChipGap = iota
	// TagChipGapSmall uses small spacing.
	TagChipGapSmall
	// TagChipGapMedium uses medium spacing.
	TagChipGapMedium
	// TagChipGapLarge uses large spacing.
	TagChipGapLarge
)

type tagOccurrence struct {
	index int
	tag   string
}

var (
	tagBox = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-2xs); min-width: 0; min-height: var(--c-icon); padding: var(--fw-space-2xs); background: var(--fw-surface-elev); border: var(--fw-line-default); border-radius: var(--fw-radius-sm)"),
			css.AttrSel(`[data-gap="1"]`, css.Decls("gap: var(--fw-space-sm)")), css.AttrSel(`[data-gap="2"]`, css.Decls("gap: var(--fw-space-md)")), css.AttrSel(`[data-gap="3"]`, css.Decls("gap: var(--fw-space-lg)")),
			motion(css.Transition("var(--fw-transition-focus)")),
			css.AttrSel(`[aria-invalid="true"]`, css.Decls("border-color: var(--fw-signal)")))
	}}
	tagChips = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("display: contents")) }}
	tagChip  = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-flex; align-items: center; gap: var(--fw-space-2xs); max-width: 100%; min-width: 0; overflow-wrap: anywhere; padding: 0 var(--fw-space-2xs) 0 var(--fw-space-xs); background: var(--fw-surface-alt); border: var(--fw-line-subtle); border-radius: var(--fw-radius-sm)"))
	}}
	tagField = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: 1; min-width: var(--fw-size-chip-input); padding: 0 var(--fw-space-2xs); font: inherit; font-size: var(--c-text); color: var(--fw-fg); background: transparent; border: none"), ds.FocusRing, ds.Touch())
	}}
	tagError = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-size: var(--fw-text-sm); font-weight: var(--fw-weight-semibold); color: var(--fw-signal)"))
	}}
	tagLabel = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-size: var(--fw-text-md); font-weight: var(--fw-weight-semibold); color: var(--fw-fg-soft)"))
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
	chips := a11y.NewChipList(ctx, a11y.ChipListOptions{Initial: tags.Peek(), Max: o.Max, AllowDuplicates: o.AllowDuplicates, OnChange: func(next []string) {
		tags.Set(next)
		if o.OnChange != nil {
			o.OnChange(next)
		}
	}})
	list := rx.NewKeyedList(tagOccurrences(chips.ChipsSignal().Peek()), func(item tagOccurrence) int { return item.index })
	// Code can change the tags by setting Tags.
	rx.WatchSync(ctx, func(t *rx.Track) {
		next := tags.Get(t)
		if !o.AllowDuplicates {
			next = unique(next)
			if !slices.Equal(tags.Peek(), next) {
				tags.Set(next)
			}
		}
		if !slices.Equal(chips.ChipsSignal().Peek(), next) {
			chips.ChipsSignal().Set(slices.Clone(next))
		}
		rx.Reconcile(ctx, list, tagOccurrences(next))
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
	removeAt := func(index int) {
		before := chips.ChipsSignal().Peek()
		if index < 0 || index >= len(before) {
			return
		}
		tag := before[index]
		if chips.Remove(index) && o.OnRemove != nil {
			o.OnRemove(index, tag)
		}
	}

	invalid := func(t *rx.Track) bool { return refused.Get(t) != "" }
	field := []h.Item{tagField.Sheet(), h.ID(id + "-field"), h.Type("text"), h.BindValue(draft), h.Attr("enterkeyhint", "enter"), h.BindBoolAttr("readonly", o.ReadOnly), h.BindAttr("aria-readonly", flag(o.ReadOnly)),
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
					removeAt(len(now) - 1)
				}
			}
		})}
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
	rows := motionRows(o.Common, list, flip, func(ctx context.Context, row rx.Read[tagOccurrence], _ rx.Read[int]) h.Node {
		item := row.Peek()
		tag := item.tag
		return h.Span(tagChip.Sheet(), h.Span(tag0.Sheet(), h.T(tag)), h.If(func(t *rx.Track) bool { return !locked(t) }, func(ctx context.Context) h.Node {
			return h.Button(badgeRemove.Sheet(), h.Type("button"), o.SizeAttr(), kit.Msg("wg.remove", i18n.Str("item", tag)).Attr(ctx, "aria-label"),
				h.Click(func() { removeAt(item.index) }), h.T("\u00d7"))
		}))
	})

	items := []h.Item{root.Sheet(), o.SizeAttr()}
	items = append(items, o.MotionItems()...)
	items = append(items, o.Attrs...)
	if !o.Label.Zero() {
		items = append(items, h.Label(tagLabel.Sheet(), h.HtmlFor(id+"-field"), o.Label.Node(ctx)))
	}
	boxAttrs := []h.Item{tagBox.Sheet(), h.ID(id), o.SizeAttr(), h.BindAttr("aria-invalid", flag(invalid))}
	if o.ChipGap != TagChipGapDefault {
		boxAttrs = append(boxAttrs, h.Attr("data-gap", strconv.Itoa(int(o.ChipGap))))
	}
	items = append(items, h.Div(append(boxAttrs, h.Span(tagChips.Sheet(), rows), h.Input(field...))...))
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

var tag0 = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("min-width: 0")) }}

func tagOccurrences(tags []string) []tagOccurrence {
	out := make([]tagOccurrence, len(tags))
	for i, tag := range tags {
		out[i] = tagOccurrence{index: i, tag: tag}
	}
	return out
}

// unique removes repeated values while preserving their first occurrence.
func unique(tags []string) []string {
	out := make([]string, 0, len(tags))
	for _, tag := range tags {
		if !slices.Contains(out, tag) {
			out = append(out, tag)
		}
	}
	return out
}
