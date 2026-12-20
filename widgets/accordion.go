package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// Marker is the sign that a section opens.
type Marker string

// The markers.
const (
	MarkerPlus    Marker = ""
	MarkerChevron Marker = "chevron"
	MarkerNone    Marker = "none"
)

// Section is one part of an Accordion.
type Section struct {
	Title    kit.Text
	Badge    kit.Text
	Disabled bool
	Body     func(context.Context) h.Node
}

// AccordionOpts parameterises Accordion.
type AccordionOpts struct {
	kit.Common
	Sections     []Section
	Open         []int // sections open at first
	Multiple     bool  // several can be open at once
	KeepOne      bool  // the last open section cannot be closed
	Flush        bool  // no outer border
	Marker       Marker
	HeadingLevel int // 2 to 6; 3 when unset
	OnChange     func(open []int)
}

var (
	accRoot = ds.Lazy{Build: func() css.Sheet {
		return sized("display: flex; flex-direction: column; min-width: 0; max-width: 100%; overflow-wrap: break-word; font-size: var(--c-text); color: var(--fw-fg); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md)",
			ds.Attr(`[data-flush="true"]`, "border: none; border-radius: 0"))
	}}
	accItem = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("min-width: 0", ds.Attr(`[data-first="false"]`, "border-top: var(--fw-line-subtle)"))
	}}
	accHead   = ds.Lazy{Build: func() css.Sheet { return ds.SX("margin: 0; font: inherit") }}
	accButton = ds.Lazy{Build: func() css.Sheet {
		return plainButton("display: flex; align-items: center; gap: var(--fw-space-sm); width: 100%; min-height: var(--c-icon); padding: var(--c-pad); font-weight: var(--fw-weight-semibold)", pointerHover("background: var(--fw-subtle-hover)"))
	}}
	accMark = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("flex: none; width: var(--fw-text-lg); text-align: center; color: var(--fw-muted)",
			motion(css.Transition("var(--fw-transition-transform)")),
			ds.Attr(`[data-turn="true"]`, "transform: rotate(var(--fw-motion-turn))"),
			ds.Attr(`[data-up="true"]`, "transform: rotate(calc(4 * var(--fw-motion-turn)))"))
	}}
	accContent = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("padding: var(--c-pad); color: var(--fw-fg-soft); line-height: var(--fw-leading-normal)")
	}}
)

// chevron keeps the same glyph in place while its section opens or closes.
func chevron(open rx.Getter[bool]) h.Node {
	return glyph("\u25be", accMark.Sheet(), h.BindAttr("data-up", flag(open)))
}

// Accordion stacks sections that open and close under their headings.
func Accordion(ctx context.Context, o AccordionOpts) h.Node {
	if ds.Dev {
		warn("Accordion", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "acc")
	collapsible := !o.KeepOne
	acc := a11y.NewAccordion(ctx, len(o.Sections), a11y.AccordionOptions{
		Multiple: o.Multiple, Collapsible: &collapsible, InitialOpen: o.Open, IDPrefix: id, OnChange: o.OnChange,
		DisabledFn: func(i int, t *rx.Track) bool { return o.Sections[i].Disabled || o.IsDisabled(t) },
	})
	items := box(ctx, o.Common, id, accRoot.Sheet())
	if o.Flush {
		items = append(items, h.Attr("data-flush", "true"))
	}
	items = append(items, hint(ctx, o.Common, id))
	for i, s := range o.Sections {
		i, s := i, s
		open := rx.At(acc.IsExpanded, i)
		button := []h.Item{accButton.Sheet(), h.Type("button"), o.SizeAttr(), acc.Trigger(i)}
		if s.Disabled || o.Disabled != nil {
			button = append(button, h.DisabledIf(func(t *rx.Track) bool { return s.Disabled || o.IsDisabled(t) }))
		}
		button = append(button, h.Span(grow.Sheet(), s.Title.Node(ctx)), text(ctx, s.Badge, "span", tabBadge.Sheet()))
		switch o.Marker {
		case MarkerPlus:
			button = append(button, h.Span(accMark.Sheet(), h.Aria("hidden", "true"), h.BindAttr("data-turn", flag(open)), h.T("+")))
		case MarkerChevron:
			button = append(button, chevron(open))
		}
		first := "false"
		if i == 0 {
			first = "true"
		}
		items = append(items, h.Div(accItem.Sheet(), h.Attr("data-first", first),
			heading(o.HeadingLevel, accHead.Sheet(), h.Button(button...)),
			h.Div(h.ID(acc.PanelID(i)), h.Role("region"), h.Aria("labelledby", acc.TriggerID(i)),
				anim.If(open, anim.Collapse(anim.WithDistance(int(ds.Pixels("--fw-motion-collapse")))), func(ctx context.Context) h.Node {
					return h.Div(accContent.Sheet(), content(ctx, s.Body))
				}))))
	}
	return o.Themed(h.Div(items...), true)
}
