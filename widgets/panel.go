package widgets

import (
	"context"
	"math"
	"strconv"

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
	PaddingNone Padding = "none" // clears body padding; panel header and footer keep standard side padding
	PaddingSm   Padding = "sm"
	PaddingLg   Padding = "lg"
)

// PanelScrollLimit selects a token-backed maximum height for a scrolling body.
type PanelScrollLimit string

// The panel body scroll limits.
const (
	// PanelScrollTable uses the table height token.
	PanelScrollTable PanelScrollLimit = ""
	// PanelScrollPanel uses the panel height token.
	PanelScrollPanel PanelScrollLimit = "panel"
	// PanelScrollTall uses the tall panel height token.
	PanelScrollTall PanelScrollLimit = "tall"
)

// PanelOpts parameterises Panel.
type PanelOpts struct {
	kit.Common
	Title         kit.Text
	Subtitle      kit.Text
	Icon          string // a glyph, drawn as text, such as "✓"; not an IconName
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
	// ScrollLimit caps the body's height while Scroll is on; table is the default.
	ScrollLimit PanelScrollLimit
	// BodyGap sets spacing between body items; nil keeps the small gap.
	BodyGap  *Gap
	Busy     rx.Getter[bool] // shows placeholders over the body
	OnToggle func(open bool)
	OnAction func(id string)
}

var (
	panelStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: flex; flex-direction: column; min-width: 0; max-width: 100%; overflow-wrap: break-word; font-size: var(--c-text); color: var(--fw-fg); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md); background: var(--fw-surface); --w-pad: var(--fw-space-md); --w-pad-body: var(--fw-space-md)"),
			append(toneRules(),
				css.AttrSel(`[data-variant="raised"]`, css.Decls("background: var(--fw-surface-elev); box-shadow: var(--fw-shadow-md)")),
				css.AttrSel(`[data-variant="filled"]`, css.Decls("background: var(--fw-surface-alt); border-color: transparent")),
				css.AttrSel(`[data-variant="plain"]`, css.Decls("background: transparent; border-color: transparent")),
				css.AttrSel(`[data-pad="none"]`, css.Decls("--w-pad-body: 0")),
				css.AttrSel(`[data-pad="sm"]`, css.Decls("--w-pad: var(--fw-space-xs); --w-pad-body: var(--fw-space-xs)")),
				css.AttrSel(`[data-pad="lg"]`, css.Decls("--w-pad: var(--fw-space-lg); --w-pad-body: var(--fw-space-lg)")),
				css.AttrSel(`[data-edge="true"]`, css.Decls("border-top: var(--fw-border-width-accent) solid var(--w-tone)")))...)
	}}
	panelHead = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-sm); padding: var(--fw-space-sm) var(--w-pad)"))
	}}
	// The title keeps the width of its longest word, so the actions go below it
	// before a word has to break.
	panelTitle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: 1; max-width: 100%; margin: 0; font: inherit"))
	}}
	panelName = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: block; font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); font-size: var(--fw-text-xl); line-height: var(--fw-leading-tight)"))
	}}
	panelToggle = ds.Lazy{Build: func() css.Sheet {
		return plainButton(css.Decls("display: flex; align-items: center; gap: var(--fw-space-xs); width: 100%; min-height: var(--c-icon); padding: 0; border-radius: var(--fw-radius-sm)"))
	}}
	panelBody = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0; padding: var(--w-pad-body)"),
			css.AttrSel(`[data-gap="none"]`, css.Decls("gap: 0")),
			css.AttrSel(`[data-gap="xs"]`, css.Decls("gap: var(--fw-space-xs)")),
			css.AttrSel(`[data-gap="sm"]`, css.Decls("gap: var(--fw-space-sm)")),
			css.AttrSel(`[data-gap="md"]`, css.Decls("gap: var(--fw-space-md)")),
			css.AttrSel(`[data-gap="lg"]`, css.Decls("gap: var(--fw-space-lg)")),
			css.AttrSel(`[data-gap="xl"]`, css.Decls("gap: var(--fw-space-xl)")),
			css.AttrSel(`[data-gap="links"]`, css.Decls("gap: var(--fw-space-links)")),
			css.AttrSel(`[data-scroll="true"]`, css.Decls("max-height: var(--fw-size-table); overflow: auto")),
			css.AttrSel(`[data-scroll-limit="panel"]`, css.Decls("max-height: var(--fw-size-panel)")),
			css.AttrSel(`[data-scroll-limit="tall"]`, css.Decls("max-height: var(--fw-size-panel-tall)")))
	}}
	panelFoot = ds.Lazy{Build: func() css.Sheet {
		return css.Style(rowEnd.Sheet(), css.Decls("padding: var(--fw-space-sm) var(--w-pad); border-top: var(--fw-line-subtle)"))
	}}
	ruled = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("border-bottom: var(--fw-line-subtle)"), css.AttrSel(`[data-open="false"]`, css.Decls("border-bottom: none")))
	}}
)

// Panel is a titled box of content with its own commands.
func Panel(ctx context.Context, o PanelOpts) h.Node {
	if ds.Dev {
		p := unknownValue("Variant", o.Variant, PanelOutlined, PanelRaised, PanelFilled, PanelPlain)
		p = append(p, unknownValue("Padding", o.Padding, PaddingMd, PaddingNone, PaddingSm, PaddingLg)...)
		p = append(p, unknownValue("ScrollLimit", o.ScrollLimit, PanelScrollTable, PanelScrollPanel, PanelScrollTall)...)
		if o.BodyGap != nil {
			p = append(p, unknownValue("BodyGap", *o.BodyGap, GapMD, GapNone, GapXS, GapSM, GapLG, GapXL, GapLinks)...)
		}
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
				chevron(open.Get)}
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
		if o.BodyGap != nil {
			part = append(part, h.Attr("data-gap", string(*o.BodyGap)))
		}
		if o.Scroll {
			part = append(part, h.Attr("data-scroll", "true"), h.Attr("data-scroll-limit", string(o.ScrollLimit)), h.TabIndex(0))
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
		items = append(items, h.Div(h.ID(id+"-body"), reveal(shown, o.Common, func(ctx context.Context) h.Node {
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
	// Height chooses the block size; SplitHeightDefault keeps the split token.
	Height SplitHeight
	// StartPadding sets the first pane's inset; PaddingMd is the default.
	StartPadding Padding
	// EndPadding sets the second pane's inset; PaddingMd is the default.
	EndPadding Padding
	OnResize   func(percent float64)
}

// SplitHeight selects the height behavior of a SplitPane.
type SplitHeight string

// The SplitPane height modes.
const (
	// SplitHeightDefault preserves the split height token.
	SplitHeightDefault SplitHeight = ""
	// SplitHeightTall uses the tall panel height token.
	SplitHeightTall SplitHeight = "tall"
	// SplitHeightFill fills the available parent height.
	SplitHeightFill SplitHeight = "fill"
)

var (
	splitStyle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; grid-template-columns: minmax(0, var(--w-split)) auto minmax(0, 1fr); min-width: 0; height: var(--fw-size-split); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md)"),
			css.AttrSel(`[data-height="tall"]`, css.Decls("height: var(--fw-size-panel-tall)")),
			css.AttrSel(`[data-height="fill"]`, css.Decls("height: 100%")),
			css.AttrSel(`[data-start-pad="none"]`, css.Decls("--w-start-pad: 0px")),
			css.AttrSel(`[data-start-pad="sm"]`, css.Decls("--w-start-pad: var(--fw-space-xs)")),
			css.AttrSel(`[data-start-pad="lg"]`, css.Decls("--w-start-pad: var(--fw-space-lg)")),
			css.AttrSel(`[data-end-pad="none"]`, css.Decls("--w-end-pad: 0px")),
			css.AttrSel(`[data-end-pad="sm"]`, css.Decls("--w-end-pad: var(--fw-space-xs)")),
			css.AttrSel(`[data-end-pad="lg"]`, css.Decls("--w-end-pad: var(--fw-space-lg)")),
			css.AttrSel(`[data-vertical="true"]`, css.Decls("grid-template-columns: minmax(0, 1fr); grid-template-rows: minmax(0, var(--w-split)) auto minmax(0, 1fr)")))
	}}
	splitPane = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("min-width: 0; min-height: 0; overflow: auto; padding: var(--fw-space-md); overflow-wrap: break-word"),
			css.AttrSel(`[data-pane="start"]`, css.Decls("padding: var(--w-start-pad, var(--fw-space-md))")),
			css.AttrSel(`[data-pane="end"]`, css.Decls("padding: var(--w-end-pad, var(--fw-space-md))")))
	}}
	splitHandle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: grid; place-items: center; width: var(--fw-size-handle); background: var(--fw-surface-alt); border: none; cursor: col-resize; touch-action: none"),
			motion(css.Transition("var(--fw-transition-fill)")),
			pointerHover(css.Decls("background: var(--fw-border-strong)")), ds.FocusRing, css.FocusVisible(css.Decls("outline-offset: calc(-1 * var(--fw-focus-width))")),
			css.AttrSel(`[aria-orientation="horizontal"]`, css.Decls("width: auto; height: var(--fw-size-handle); cursor: row-resize")),
			css.Media(ds.Coarse, css.Decls("width: var(--fw-space-lg)")),
			css.Media(ds.Coarse, css.AttrSel(`[aria-orientation="horizontal"]`, css.Decls("width: auto; height: var(--fw-space-lg)"))))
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
		p := unknownValue("Height", o.Height, SplitHeightDefault, SplitHeightTall, SplitHeightFill)
		p = append(p, unknownValue("StartPadding", o.StartPadding, PaddingMd, PaddingNone, PaddingSm, PaddingLg)...)
		p = append(p, unknownValue("EndPadding", o.EndPadding, PaddingMd, PaddingNone, PaddingSm, PaddingLg)...)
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
	pointer := -1
	reversed := func() bool { return !o.Vertical && rtl(ctx) }
	drag := func(e h.Event) {
		if pointer < 0 || pointer != e.PointerID() {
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
		if reversed() {
			pct = 100 - pct
		}
		set(pct)
	}
	stop := func(e h.Event) {
		if pointer == e.PointerID() {
			pointer = -1
		}
	}
	less, more := "ArrowLeft", "ArrowRight"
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

	items := []h.Item{splitStyle.Sheet(), h.Ref(area), h.Attr("data-height", string(o.Height)), h.Attr("data-start-pad", string(o.StartPadding)), h.Attr("data-end-pad", string(o.EndPadding)), h.BindAttr("data-vertical", flag(func(*rx.Track) bool { return o.Vertical })),
		css.BindPercent("--w-split", func(t *rx.Track) float64 { return clamp(size.Get(t)) }),

		h.Div(splitPane.Sheet(), h.Attr("data-pane", "start"), h.ID(id+"-start"), h.TabIndex(0), content(ctx, o.Start)),
		h.Button(splitHandle.Sheet(), h.Ref(handle), h.OnPointerMove(drag), h.OnPointerUp(stop), h.OnPointerCancel(stop), h.OnLostPointerCapture(stop), h.Type("button"), h.ID(id+"-handle"), h.Role("separator"), name.Attr(ctx, "aria-label"),
			h.Aria("orientation", orientation), h.Aria("controls", id+"-start"),
			h.Aria("valuemin", strconv.Itoa(int(o.Min))), h.Aria("valuemax", strconv.Itoa(int(o.Max))), h.BindAttr("aria-valuenow", value),
			h.On("pointerdown", func(e h.Event) {
				if e.IsPrimaryButton() && pointer < 0 && !o.IsDisabled(rx.Untracked()) {
					// Stops the drag from selecting text, which also stops the
					// press from focusing the divider for the arrow keys.
					e.PreventDefault()
					handle.Focus()
					pointer = e.PointerID()
					handle.SetPointerCapture(pointer)
				}
			}),
			h.OnKeyDown(func(e h.Event) {
				var v float64
				step := o.Step
				if reversed() {
					step = -step
				}
				switch e.Key() {
				case less:
					v = size.Peek() - step
				case more:
					v = size.Peek() + step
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
		h.Div(splitPane.Sheet(), h.Attr("data-pane", "end"), h.TabIndex(0), content(ctx, o.End)),
	}
	outer := box(ctx, o.Common, id, root.Sheet())
	outer = append(outer, hint(ctx, o.Common, id), h.Div(items...))
	return o.Themed(h.Div(outer...), true)
}
