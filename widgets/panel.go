package widgets

import (
	"context"
	"math"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// ---- Panel -------------------------------------------------------------------

// PanelVariant is how a panel is set off from the page.
type PanelVariant string

// The panel variants.
const (
	PanelOutlined PanelVariant = ""
	PanelRaised   PanelVariant = "raised"
	PanelFilled   PanelVariant = "filled"
	PanelPlain    PanelVariant = "plain"
)

// Padding is the room inside a panel.
type Padding string

// The paddings.
const (
	PaddingMd   Padding = ""
	PaddingNone Padding = "none"
	PaddingSm   Padding = "sm"
	PaddingLg   Padding = "lg"
)

// PanelOpts parameterises Panel.
type PanelOpts struct {
	kit.Common
	Title         kit.Text
	Subtitle      kit.Text
	Icon          string
	Badge         kit.Text
	HeadingLevel  int // 2 to 6; 3 when unset
	HeaderActions []Action
	Body          func(context.Context) h.Node
	Actions       []Action
	Variant       PanelVariant
	Padding       Padding
	Tone          Tone // a coloured top edge
	Collapsible   bool
	Open          *rx.Signal[bool] // nil starts open
	Scroll        bool             // cap the body's height and scroll it
	Busy          rx.Getter[bool]  // shows placeholders over the body
	OnToggle      func(open bool)
	OnAction      func(id string)
}

var (
	panelStyle = ds.Lazy{Build: func() css.Sheet {
		return sized("display: flex; flex-direction: column; min-width: 0; max-width: 100%; overflow-wrap: break-word; font-size: var(--c-text); color: var(--fw-fg); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md); background: var(--fw-surface); --w-pad: var(--fw-space-md)",
			append(toneRules(),
				ds.Attr(`[data-variant="raised"]`, "background: var(--fw-surface-elev); box-shadow: var(--fw-shadow-md)"),
				ds.Attr(`[data-variant="filled"]`, "background: var(--fw-surface-alt); border-color: transparent"),
				ds.Attr(`[data-variant="plain"]`, "background: transparent; border-color: transparent"),
				ds.Attr(`[data-pad="none"]`, "--w-pad: 0px"),
				ds.Attr(`[data-pad="sm"]`, "--w-pad: var(--fw-space-xs)"),
				ds.Attr(`[data-pad="lg"]`, "--w-pad: var(--fw-space-lg)"),
				ds.Attr(`[data-edge="true"]`, "border-top: var(--fw-border-width-accent) solid var(--w-tone)"))...)
	}}
	panelHead = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-sm); padding: var(--fw-space-sm) var(--w-pad)")
	}}
	panelTitle = ds.Lazy{Build: func() css.Sheet { return ds.SX("flex: 1; min-width: 0; margin: 0; font: inherit") }}
	panelName  = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: block; font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); font-size: var(--fw-text-xl); line-height: var(--fw-leading-tight)")
	}}
	panelToggle = ds.Lazy{Build: func() css.Sheet {
		return plainButton("display: flex; align-items: center; gap: var(--fw-space-xs); width: 100%; min-height: var(--c-icon); padding: 0; border-radius: var(--fw-radius-sm)")
	}}
	panelBody = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0; padding: var(--w-pad)",
			ds.Attr(`[data-scroll="true"]`, "max-height: var(--fw-size-table); overflow: auto"))
	}}
	panelFoot = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("padding: var(--fw-space-sm) var(--w-pad); border-top: var(--fw-line-subtle)", rowEnd.Sheet())
	}}
	ruled = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("border-bottom: var(--fw-line-subtle)", ds.Attr(`[data-open="false"]`, "border-bottom: none"))
	}}
)

// Panel is a titled box of content with its own commands.
func Panel(ctx context.Context, o PanelOpts) h.Node {
	if ds.Dev {
		p := unknownValue("Variant", o.Variant, PanelOutlined, PanelRaised, PanelFilled, PanelPlain)
		p = append(p, unknownValue("Padding", o.Padding, PaddingMd, PaddingNone, PaddingSm, PaddingLg)...)
		if o.Title.Zero() && (o.Collapsible || len(o.HeaderActions) > 0) {
			p = append(p, "Collapsible and HeaderActions need a Title")
		}
		warn("Panel", o.Common, p)
	}
	id := o.ElementID(ctx, "panel")
	open := signal(o.Open, true)
	shown := func(t *rx.Track) bool { return !o.Collapsible || open.Get(t) }

	items := box(ctx, o.Common, id, panelStyle.Sheet())
	if !o.Title.Zero() {
		items = append(items, h.Aria("labelledby", id+"-title"))
	}
	if o.Variant != PanelOutlined {
		items = append(items, h.Attr("data-variant", string(o.Variant)))
	}
	if o.Padding != PaddingMd {
		items = append(items, h.Attr("data-pad", string(o.Padding)))
	}
	if o.Tone != ToneNeutral {
		items = append(items, o.Tone.attr(), h.Attr("data-edge", "true"))
	}
	if !o.Title.Zero() {
		name := []h.Item{h.Span(grow.Sheet(), h.Span(panelName.Sheet(), h.ID(id+"-title"), o.Title.Node(ctx)), text(ctx, o.Subtitle, "span", subStyle.Sheet()))}
		if o.Icon != "" {
			name = append([]h.Item{glyph(o.Icon)}, name...)
		}
		name = append(name, text(ctx, o.Badge, "span", tabBadge.Sheet()))
		title := []h.Item{panelTitle.Sheet()}
		if o.Collapsible {
			button := []h.Item{panelToggle.Sheet(), h.Type("button"), o.SizeAttr(), h.Aria("controls", id+"-body"), h.BindAttr("aria-expanded", flag(open.Get)),
				h.Click(func() {
					next := !open.Peek()
					open.Set(next)
					if o.OnToggle != nil {
						o.OnToggle(next)
					}
				}),
				h.Span(accMark.Sheet(), h.Aria("hidden", "true"), h.Text(func(t *rx.Track) string {
					if open.Get(t) {
						return "\u25b4"
					}
					return "\u25be"
				}))}
			if o.Disabled != nil {
				button = append(button, h.DisabledIf(o.Disabled))
			}
			title = append(title, h.Button(append(button, name...)...))
		} else {
			title = append(title, h.Span(rowWrap.Sheet(), h.Span(append([]h.Item{rowWrap.Sheet(), grow.Sheet()}, name...)...)))
		}
		head := []h.Item{panelHead.Sheet(), ruled.Sheet(), h.BindAttr("data-open", flag(shown)), heading(o.HeadingLevel, title...)}
		if len(o.HeaderActions) > 0 {
			small := o.Common
			small.Size, small.SizeFn = kit.SizeSm, nil
			head = append(head, h.Div(append([]h.Item{rowWrap.Sheet()}, actions(ctx, o.HeaderActions, small, nil, o.OnAction)...)...))
		}
		items = append(items, h.Div(head...))
	}

	body := func(ctx context.Context) h.Node {
		part := []h.Item{panelBody.Sheet()}
		if o.Scroll {
			part = append(part, h.Attr("data-scroll", "true"), h.TabIndex(0))
		}
		part = append(part, hint(ctx, o.Common, id))
		if o.Busy == nil {
			part = append(part, content(ctx, o.Body))
		} else {
			part = append(part, h.BindAttr("aria-busy", flag(o.Busy)),
				h.If(o.Busy, func(ctx context.Context) h.Node { return Skeleton(ctx, SkeletonOpts{Common: inner(o.Common)}) }),
				h.If(func(t *rx.Track) bool { return !o.Busy(t) }, func(ctx context.Context) h.Node { return content(ctx, o.Body) }))
		}
		rows := []h.Item{h.Div(part...)}
		if len(o.Actions) > 0 {
			rows = append(rows, h.Div(append([]h.Item{panelFoot.Sheet()}, actions(ctx, o.Actions, o.Common, nil, o.OnAction)...)...))
		}
		return h.Fragment(rows...)
	}
	if o.Collapsible {
		items = append(items, h.Div(h.ID(id+"-body"), anim.If(shown, anim.Collapse(anim.WithDistance(int(ds.Pixels("--fw-motion-collapse")))), func(ctx context.Context) h.Node {
			return h.Div(body(ctx))
		})))
	} else {
		items = append(items, body(ctx))
	}
	return o.Themed(h.Section(items...), true)
}

// ---- Split pane --------------------------------------------------------------

// SplitOpts parameterises SplitPane.
type SplitOpts struct {
	kit.Common
	Label    kit.Text // names the divider; "Resize panes" when unset
	Start    func(context.Context) h.Node
	End      func(context.Context) h.Node
	Size     *rx.Signal[float64] // share of the first pane, in percent; nil starts at half
	Min, Max float64             // bounds of Size; 10 and 90 when unset
	Step     float64             // arrow key step; 5 when 0
	Vertical bool                // one pane above the other
	OnResize func(percent float64)
}

var (
	splitStyle = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: grid; grid-template-columns: minmax(0, var(--w-split)) auto minmax(0, 1fr); min-width: 0; height: var(--fw-size-split); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md)",
			ds.Attr(`[data-vertical="true"]`, "grid-template-columns: minmax(0, 1fr); grid-template-rows: minmax(0, var(--w-split)) auto minmax(0, 1fr)"))
	}}
	splitPane = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("min-width: 0; min-height: 0; overflow: auto; padding: var(--fw-space-md); overflow-wrap: break-word")
	}}
	splitHandle = ds.Lazy{Build: func() css.Sheet {
		return sized("display: grid; place-items: center; width: var(--fw-size-handle); background: var(--fw-surface-alt); border: none; cursor: col-resize; touch-action: none; transition: var(--fw-transition-fill)",
			ds.Hover("background: var(--fw-border-strong)"), ds.FocusRing, css.FocusVisible(ds.Decl("outline-offset: calc(-1 * var(--fw-focus-width))")...),
			ds.Attr(`[aria-orientation="horizontal"]`, "width: auto; height: var(--fw-size-handle); cursor: row-resize"),
			css.Media(ds.Coarse, ds.Decl("width: var(--fw-space-lg)")...),
			css.Media(ds.Coarse, css.AttrSel(`[aria-orientation="horizontal"]`, ds.Decl("width: auto; height: var(--fw-space-lg)")...)))
	}}
)

// SplitPane divides a space in two, with a divider the pointer or the arrow keys
// move.
func SplitPane(ctx context.Context, o SplitOpts) h.Node {
	if o.Min <= 0 {
		o.Min = 10
	}
	if o.Max <= 0 {
		o.Max = 90
	}
	if o.Step <= 0 {
		o.Step = 5
	}
	if ds.Dev {
		var p []string
		if o.Min >= o.Max {
			p = append(p, "Min is not below Max")
		}
		if o.Start == nil || o.End == nil {
			p = append(p, "set both Start and End")
		}
		warn("SplitPane", o.Common, p)
	}
	id := o.ElementID(ctx, "split")
	size := signal(o.Size, 50)
	clamp := func(v float64) float64 { return min(max(v, o.Min), o.Max) }
	set := func(v float64) {
		if v = clamp(math.Round(v)); v == size.Peek() || o.IsDisabled(rx.Untracked()) {
			return
		}
		size.Set(v)
		if o.OnResize != nil {
			o.OnResize(v)
		}
	}
	area, handle := &h.ElRef{}, &h.ElRef{}
	dragging := false
	reversed := !o.Vertical && rtl(ctx)
	drag := func(e h.Event) {
		if !dragging {
			return
		}
		r := area.BoundingRect()
		at, length := e.ClientX()-r.Left, r.Width
		if o.Vertical {
			at, length = e.ClientY()-r.Top, r.Height
		}
		if length <= 0 {
			return
		}
		pct := at / length * 100
		if reversed {
			pct = 100 - pct
		}
		set(pct)
	}
	stop := func(h.Event) { dragging = false }
	less, more := "ArrowLeft", "ArrowRight"
	if reversed {
		less, more = more, less
	}
	orientation := "vertical" // the divider of side-by-side panes stands upright
	if o.Vertical {
		less, more, orientation = "ArrowUp", "ArrowDown", "horizontal"
	}
	name := o.Label
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
	}
	if name.Zero() {
		name = kit.Msg("wg.resize")
	}
	value := func(t *rx.Track) string { return strconv.Itoa(int(clamp(size.Get(t)) + 0.5)) }

	items := []h.Item{splitStyle.Sheet(), h.Ref(area), h.BindAttr("data-vertical", flag(func(*rx.Track) bool { return o.Vertical })),
		css.BindPercent("--w-split", func(t *rx.Track) float64 { return clamp(size.Get(t)) }),
		h.OnWindow("pointermove", drag), h.OnWindow("pointerup", stop), h.OnWindow("pointercancel", stop),
		h.Div(splitPane.Sheet(), h.ID(id+"-start"), h.TabIndex(0), content(ctx, o.Start)),
		h.Button(splitHandle.Sheet(), h.Ref(handle), h.Type("button"), h.ID(id+"-handle"), h.Role("separator"), name.Attr(ctx, "aria-label"),
			h.Aria("orientation", orientation), h.Aria("controls", id+"-start"),
			h.Aria("valuemin", strconv.Itoa(int(o.Min))), h.Aria("valuemax", strconv.Itoa(int(o.Max))), h.BindAttr("aria-valuenow", value),
			h.On("pointerdown", func(e h.Event) {
				if e.IsPrimaryButton() {
					// Stops the drag from selecting text, which also stops the
					// press from focusing the divider for the arrow keys.
					e.PreventDefault()
					handle.Focus()
					dragging = true
				}
			}),
			h.OnKeyDown(func(e h.Event) {
				var v float64
				switch e.Key() {
				case less:
					v = size.Peek() - o.Step
				case more:
					v = size.Peek() + o.Step
				case "Home":
					v = o.Min
				case "End":
					v = o.Max
				default:
					return
				}
				e.PreventDefault()
				set(v)
			})),
		h.Div(splitPane.Sheet(), h.TabIndex(0), content(ctx, o.End)),
	}
	outer := box(ctx, o.Common, id, root.Sheet())
	outer = append(outer, hint(ctx, o.Common, id), h.Div(items...))
	return o.Themed(h.Div(outer...), true)
}
