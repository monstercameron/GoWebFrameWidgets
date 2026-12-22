package widgets

import (
	"context"
	"slices"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// RecordRowVariant controls density and whether rows are separated by rules.
type RecordRowVariant string

const (
	// RecordRowDefault uses a comfortable horizontal layout.
	RecordRowDefault RecordRowVariant = ""
	// RecordRowCompact reduces vertical padding for dense settings lists.
	RecordRowCompact RecordRowVariant = "compact"
	// RecordRowDivided adds a logical block-end rule.
	RecordRowDivided RecordRowVariant = "divided"
	// RecordRowStacked places the value and actions below the main text.
	RecordRowStacked RecordRowVariant = "stacked"
)

// RecordRowOpts configures an independent, non-clickable record row.
type RecordRowOpts struct {
	kit.Common
	Leading     func(context.Context) h.Node
	Title       kit.Text
	Description kit.Text
	Metadata    kit.Text
	// MetadataTone colours the metadata line and puts the tone's icon before it;
	// the line stays muted when it is unset. The icon is drawn only, so the text
	// itself must say what needs a look.
	MetadataTone Tone
	// MetadataToneFn follows state instead of MetadataTone, for a keyed list where
	// the tone changes while the row stays.
	MetadataToneFn rx.Getter[Tone]
	// Href makes the title a link to the record. A path in this app goes through
	// the router, as kit.Link does it. The row stays inert: the link's target
	// covers the height of the row's text and nothing else.
	Href string
	// OnOpen makes the title a button that looks like the link, for a record that
	// opens in place. With Href it runs before the link is followed.
	OnOpen func()
	// SelectKey is the record's key in Selected. With Selecting and Selected it
	// puts a checkbox in the leading slot, ahead of Leading, while Selecting is
	// true; the checkbox is named by the title.
	SelectKey    string
	Selected     *rx.Signal[[]string] // the same signal a SelectionBar takes
	Selecting    *rx.Signal[bool]     // the SelectionBar's Open
	Value        kit.Text
	Tone         Tone
	Trailing     func(context.Context) h.Node
	ActionsLabel kit.Text
	Actions      []Action
	Variant      RecordRowVariant
	EditLabel    kit.Text
	Edit         func(context.Context) h.Node
	Open         *rx.Signal[bool]
	OnToggle     func(bool)
	OnAction     func(string)
}

var recordRowStyle = ds.Lazy{Build: func() css.Sheet {
	return kit.SizedSheet(css.Decls("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-sm); min-width: 0; max-width: 100%; padding: var(--fw-space-sm) var(--fw-space-md); color: var(--fw-fg); border: var(--fw-line-clear); border-radius: var(--fw-radius-md); overflow-wrap: anywhere"),
		append(toneRules(),
			css.AttrSel(`[data-variant="compact"]`, css.Decls("padding-block: var(--fw-space-xs)")),
			css.AttrSel(`[data-variant="divided"]`, css.Decls("border-block-end: var(--fw-line-subtle); border-radius: 0")),
			css.AttrSel(`[data-variant="stacked"]`, css.Decls("align-items: flex-start")),
			// A RecordList draws the rules between its rows.
			css.AttrSel(`[data-listed="true"]`, css.Decls("border-block-end: var(--fw-line-clear); border-radius: 0")),
			css.AttrSel(`[data-open="true"]`, css.Decls("background: var(--fw-surface-alt)")))...)
}}

var recordRowMain = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex: 1 1 var(--fw-touch-target); flex-wrap: wrap; align-items: baseline; gap: var(--fw-space-2xs) var(--fw-space-sm); min-width: 0"))
}}

var recordRowText = ds.Lazy{Build: func() css.Sheet {
	// The text is the containing block of the title's target, so a link or a button
	// in the title reaches as far as the text and no further.
	return css.Style(css.Decls("position: relative; display: flex; flex: 1 1 var(--fw-touch-target); flex-direction: column; gap: var(--fw-space-2xs); min-width: 0; overflow-wrap: anywhere"),
		css.AttrSel(`[data-opens="true"]`, css.Media(ds.Coarse, css.Decls("min-height: var(--fw-touch-target); justify-content: center"))))
}}

// recordRowOpen is the title of a row that opens in place: a button that looks
// like the link a Href makes.
var recordRowOpen = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: inline; min-width: 0; margin: 0; padding: 0; font: inherit; color: inherit; text-align: start; text-decoration: underline; text-decoration-color: var(--fw-steel); text-decoration-thickness: var(--fw-border-width); text-underline-offset: var(--fw-size-underline-offset); background: none; border: none; border-radius: var(--fw-radius-sm); cursor: pointer; overflow-wrap: anywhere"),
		motion(css.Transition("var(--fw-transition-color), text-decoration-color var(--fw-duration-fast) var(--fw-ease)")),
		pointerHover(css.Decls("color: var(--fw-blue); text-decoration-color: var(--fw-blue)")), ds.FocusRing,
		css.AttrSel(`:disabled`, css.Decls(disabledLook)))
}}

// recordRowMeta is the metadata line. Its tone is its own, not the row's.
var recordRowMeta = ds.Lazy{Build: func() css.Sheet {
	return css.Style(append([]css.Rule{css.Decls("display: flex; align-items: baseline; gap: var(--fw-space-2xs); color: color-mix(in srgb, var(--w-solid) 70%, var(--fw-fg)); font-weight: var(--fw-weight-semibold)")},
		append(toneRules(), css.AttrSel(`[data-tone="none"]`, css.Decls("color: var(--fw-muted); font-weight: inherit")))...)...)
}}

var recordRowValue = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); font-variant-numeric: tabular-nums; text-align: end; overflow-wrap: anywhere"),
		css.AttrSel(`[data-variant="stacked"]`, css.Decls("text-align: start")))
}}

var recordRowActions = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex: 0 1 auto; flex-wrap: wrap; align-items: center; gap: var(--fw-space-xs); min-width: 0; max-width: 100%"),
		css.AttrSel(`[data-variant="stacked"]`, css.Decls("flex-basis: 100%")))
}}

// RecordRow lays out readable content and independent controls without making
// the entire row an interactive target, so embedded forms and actions do not
// become nested buttons.
func RecordRow(ctx context.Context, o RecordRowOpts) h.Node {
	if ds.Dev {
		warn("RecordRow", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "recordrow")
	open := signal(o.Open, false)
	variant := string(o.Variant)
	if variant == "" {
		variant = "default"
	}
	items := box(ctx, o.Common, id, recordRowStyle.Sheet())
	items = append(items, o.Tone.attr(), h.Attr("data-variant", variant), h.BindAttr("data-open", func(t *rx.Track) string {
		if open.Get(t) {
			return "true"
		}
		return "false"
	}))
	if o.SelectKey != "" && o.Selecting != nil && o.Selected != nil {
		items = append(items, h.If(o.Selecting.Get, func(ctx context.Context) h.Node { return o.selectBox(ctx, id) }))
	}
	if o.Leading != nil {
		items = append(items, o.Leading(ctx))
	}
	textItems := []h.Item{recordRowText.Sheet()}
	if !o.Title.Zero() && (o.Href != "" || o.OnOpen != nil) {
		textItems = append(textItems, h.Data("opens", "true"))
	}
	if !o.Title.Zero() {
		textItems = append(textItems, h.Strong(o.title(ctx)))
	}
	if !o.Description.Zero() {
		textItems = append(textItems, h.Span(ds.Soft, o.Description.Node(ctx)))
	}
	if !o.Metadata.Zero() {
		textItems = append(textItems, o.metadata(ctx))
	}
	items = append(items, h.Div(textItems...))
	if !o.Value.Zero() {
		items = append(items, h.Span(recordRowValue.Sheet(), o.Value.Node(ctx)))
	}
	if o.Trailing != nil {
		items = append(items, o.Trailing(ctx))
	}
	if len(o.Actions) > 0 {
		label := o.ActionsLabel
		if label.Zero() {
			label = kit.Msg("wg.recordrow.actions")
		}
		group := []h.Item{recordRowActions.Sheet(), h.Role("group"), label.Attr(ctx, "aria-label")}
		group = append(group, actions(ctx, o.Actions, o.Common, nil, o.OnAction)...)
		items = append(items, h.Div(group...))
	}
	if o.Edit != nil {
		label := o.EditLabel
		if label.Zero() {
			label = kit.Msg("wg.recordrow.edit")
		}
		common := smaller(o.Common)
		common.ID = id + "-edit"
		common.Attrs = append(common.Attrs, h.BindAttr("aria-expanded", func(t *rx.Track) string {
			if open.Get(t) {
				return "true"
			}
			return "false"
		}), h.Aria("controls", id+"-editor"))
		items = append(items, kit.Button(ctx, kit.ButtonOpts{Common: common, Label: label, Variant: kit.Ghost,
			OnClick: func() {
				next := !open.Peek()
				open.Set(next)
				if o.OnToggle != nil {
					o.OnToggle(next)
				}
			},
		}))
		items = append(items, h.Div(h.ID(id+"-editor"), anim.If(open.Get, o.Transition(anim.Collapse()), func(ctx context.Context) h.Node { return h.Div(o.Edit(ctx)) })))
	}
	return o.Themed(h.Div(items...), false)
}

// title is the title's text, or the link or button the record opens through.
func (o RecordRowOpts) title(ctx context.Context) h.Node {
	target := h.Data("row-link", "true")
	switch {
	case o.Href != "":
		return kit.Link(ctx, kit.LinkOpts{Common: kit.Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, Attrs: []h.Item{target}}, Label: o.Title, Href: o.Href, Inherit: true, OnClick: o.OnOpen})
	case o.OnOpen != nil:
		return h.Button(recordRowOpen.Sheet(), target, h.Type("button"), h.Click(o.OnOpen),
			h.BindBoolAttr("disabled", func(t *rx.Track) bool { return o.IsDisabled(t) }), o.Title.Node(ctx))
	}
	return o.Title.Node(ctx)
}

// metadata is the metadata line: muted, or in the tone's colour behind its icon.
func (o RecordRowOpts) metadata(ctx context.Context) h.Node {
	if o.MetadataTone == ToneNeutral && o.MetadataToneFn == nil {
		return h.Span(ds.Muted, o.Metadata.Node(ctx))
	}
	tone := func(t *rx.Track) Tone {
		if o.MetadataToneFn != nil {
			return o.MetadataToneFn(t)
		}
		return o.MetadataTone
	}
	return h.Span(recordRowMeta.Sheet(), h.BindAttr("data-tone", func(t *rx.Track) string {
		if tone(t) == ToneNeutral {
			return "none"
		}
		return string(tone(t))
	}),
		h.If(func(t *rx.Track) bool { return tone(t) != ToneNeutral }, func(context.Context) h.Node {
			return h.Span(h.Aria("hidden", "true"), h.Text(func(t *rx.Track) string { return tone(t).glyph() }))
		}),
		h.Span(o.Metadata.Node(ctx)))
}

// selectBox is the checkbox of a row while a SelectionBar is open. The record's
// title names it.
func (o RecordRowOpts) selectBox(ctx context.Context, id string) h.Node {
	chosen := func(t *rx.Track) bool { return slices.Contains(o.Selected.Get(t), o.SelectKey) }
	checked := rx.New(chosen(rx.Untracked()))
	rx.WatchSync(ctx, func(t *rx.Track) { checked.Set(chosen(t)) })
	name := o.Title
	if name.Zero() {
		name = kit.Msg("wg.selectionbar.row")
	}
	common := smaller(o.Common)
	common.ID = id + "-select"
	common.AriaLabel = name
	return kit.Checkbox(ctx, kit.CheckboxOpts{Common: common, Checked: checked, OnChange: func(on bool) {
		now := slices.DeleteFunc(slices.Clone(o.Selected.Peek()), func(key string) bool { return key == o.SelectKey })
		if on {
			now = append(now, o.SelectKey)
		}
		o.Selected.Set(now)
	}})
}

// problems are the checks of RecordRowOpts.
func (o RecordRowOpts) problems() []string {
	p := unknownValue("Variant", o.Variant, RecordRowDefault, RecordRowCompact, RecordRowDivided, RecordRowStacked)
	p = append(p, unknownValue("MetadataTone", o.MetadataTone, ToneNeutral, ToneInfo, ToneSuccess, ToneWarning, ToneDanger)...)
	if (o.Href != "" || o.OnOpen != nil) && o.Title.Zero() {
		p = append(p, "Href and OnOpen make the Title a link or a button, and there is no Title")
	}
	if o.SelectKey != "" && (o.Selecting == nil || o.Selected == nil) {
		p = append(p, "SelectKey shows a checkbox only with Selecting and Selected")
	}
	return p
}
