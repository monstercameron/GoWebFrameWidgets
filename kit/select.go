package kit

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// ---- Select (native or searchable) ----------------------------------------

// SelectOpts parameterises Select.
type SelectOpts struct {
	Common
	Label       Text
	Value       *rx.Signal[string]
	Options     []Option
	Placeholder Text
	Required    bool
	Searchable  bool // true renders an a11y.Combobox with type-ahead filtering
	Invalid     rx.Getter[bool]
	Error       Text
	OnChange    func(string)
}

// Select renders a native select, or a searchable combobox when Searchable.
func Select(ctx context.Context, o SelectOpts) h.Node {
	if ds.Dev {
		warn("Select", o.Common, o.Label, o.problems())
	}
	if o.Value == nil {
		o.Value = rx.New("")
	}
	id := o.ElementID(ctx, "sel")
	label := []h.Item{cLabel, h.HtmlFor(id), o.Label.Node(ctx)}
	if o.Required {
		label = append(label, h.Span(cReq, h.Aria("hidden", "true"), h.T(" *")), h.Span(ds.SrOnly, Msg("kit.required").Node(ctx)))
	}
	common := []h.Item{h.ID(id), o.SizeAttr()}
	if !o.AriaLabel.Zero() {
		common = append(common, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	if o.Required {
		common = append(common, h.Aria("required", "true"))
	}
	if o.Invalid != nil {
		common = append(common, h.BindAttr("aria-invalid", boolStr(o.Invalid)))
	}
	common = append(common, describedBy(id, o.Common, o.Invalid != nil && !o.Error.Zero()))
	common = append(common, o.disabledItems()...)
	common = append(common, o.Attrs...)

	var control h.Node
	if o.Searchable {
		// The combobox copies its option labels, so a locale change rebuilds it.
		locale := i18n.Locale(ctx)
		control = h.ForSlice(func(t *rx.Track) []string { return []string{locale(t)} },
			func(code string) string { return code },
			func(a, b string) bool { return a == b },
			func(ctx context.Context, _ rx.Read[string], _ rx.Read[int]) h.Node { return o.combobox(ctx, common) })
	} else {
		sel := append([]h.Item{cInput, cSelect, h.BindSelect(o.Value)}, common...)
		if o.OnChange != nil {
			sel = append(sel, h.OnChange(func(e h.Event) { o.OnChange(e.Value()) }))
		}
		if !o.Placeholder.Zero() {
			sel = append(sel, h.Option(h.Value(""), h.Disabled(true), o.Placeholder.Node(ctx)))
		}
		var group []h.Item
		var heading Text
		open := false
		flush := func() {
			if open {
				sel = append(sel, h.OptGroup(append([]h.Item{heading.Attr(ctx, "label")}, group...)...))
				group, open = nil, false
			}
		}
		for _, op := range o.Options {
			opt := []h.Item{h.Value(op.Value), op.Label.Node(ctx)}
			if op.Disabled {
				opt = append(opt, h.Disabled(true))
			}
			node := h.Option(opt...)
			if op.Group.Zero() {
				flush()
				sel = append(sel, node)
				continue
			}
			if !open || !op.Group.same(heading) {
				flush()
				heading, open = op.Group, true
			}
			group = append(group, node)
		}
		flush()
		control = h.Select(sel...)
	}
	return o.Themed(h.Div(cField, h.Label(label...), control, descNode(ctx, id, o.Common), errorRegion(ctx, id, o.Invalid, o.Error)), true)
}

// combobox is the searchable form of Select in the current locale.
func (o SelectOpts) combobox(ctx context.Context, common []h.Item) h.Node {
	opts := make([]a11y.ComboboxOption, len(o.Options))
	shown, selected := "", o.Value.Peek()
	for i, op := range o.Options {
		opts[i] = a11y.ComboboxOption{Value: op.Value, Label: op.Label.Resolve(ctx), Disabled: op.Disabled}
		if op.Value == selected {
			shown = opts[i].Label
		}
	}
	cb := a11y.NewCombobox(ctx, a11y.ComboboxOptions{Options: opts, InitialValue: selected, InitialQuery: shown, OnSelect: func(opt a11y.ComboboxOption) {
		o.Value.Set(opt.Value)
		if o.OnChange != nil {
			o.OnChange(opt.Value)
		}
	}})
	// The popup is placed against the field, outside whatever box they are in.
	var field, popup h.ElRef
	width := rx.New(0.0)
	place := a11y.PositionOverlay(ctx, &field, &popup, a11y.PositionOptions{Placement: a11y.BottomStart, Offset: ds.Pixels("--fw-space-2xs"), Padding: ds.Pixels("--fw-space-sm"), Flip: true, Shift: true})
	// Typing changes the popup's height, and the arrow keys can leave the
	// highlighted option outside its scroll box.
	follow := func(run func()) { rx.After(ctx, 0, run) }
	rx.WatchSync(ctx, func(t *rx.Track) {
		cb.Filtered(t)
		follow(place.Update)
	})
	rx.WatchSync(ctx, func(t *rx.Track) {
		if i := cb.ActiveIndex(t); i >= 0 {
			follow(func() { popup.Find("#" + cb.OptionID(i)).ScrollIntoView(h.ScrollOpts{Block: "nearest"}) })
		}
	})
	// Leaving the field closes the popup and puts the chosen label back.
	leave := func(h.Event) {
		cb.Close()
		cb.ActiveIndexSignal().Set(-1)
		now := o.Value.Peek()
		label := ""
		for _, opt := range opts {
			if opt.Value == now {
				label = opt.Label
			}
		}
		cb.QuerySignal().Set(label)
	}

	in := append([]h.Item{cInput, h.Type("text"), cb.Input(), h.Ref(&field), h.OnBlur(leave)}, common...)
	if !o.Placeholder.Zero() {
		in = append(in, o.Placeholder.Attr(ctx, "placeholder"))
	}
	return h.Div(cWrapRel, h.Input(in...), cb.Panel(func(idx int, opt a11y.ComboboxOption) h.Node {
		item := []h.Item{cOption, cb.Option(idx), h.T(opt.Label)}
		if opt.Disabled {
			item = append(item, h.Aria("disabled", "true"))
		}
		return h.Li(item...)
	}, cMenuPanel, h.Ref(&popup), place.Style(), css.BindPx("--c-pop-w", width.Get),
		// A press in the list must not move focus, or the field would close it
		// before the click lands.
		h.On("mousedown", func(h.Event) {}, h.Prevent()),
		h.OnMount(func(context.Context, *h.ElRef) {
			width.Set(field.BoundingRect().Width)
			place.Update()
		})))
}
