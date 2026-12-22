package widgets

import (
	"context"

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
	Leading      func(context.Context) h.Node
	Title        kit.Text
	Description  kit.Text
	Metadata     kit.Text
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
	return css.Style(css.Decls("display: flex; flex: 1 1 var(--fw-touch-target); flex-direction: column; gap: var(--fw-space-2xs); min-width: 0; overflow-wrap: anywhere"))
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
		warn("RecordRow", o.Common, unknownValue("Variant", o.Variant, RecordRowDefault, RecordRowCompact, RecordRowDivided, RecordRowStacked))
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
	if o.Leading != nil {
		items = append(items, o.Leading(ctx))
	}
	textItems := []h.Item{recordRowText.Sheet()}
	if !o.Title.Zero() {
		textItems = append(textItems, h.Strong(o.Title.Node(ctx)))
	}
	if !o.Description.Zero() {
		textItems = append(textItems, h.Span(ds.Soft, o.Description.Node(ctx)))
	}
	if !o.Metadata.Zero() {
		textItems = append(textItems, h.Span(ds.Muted, o.Metadata.Node(ctx)))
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
