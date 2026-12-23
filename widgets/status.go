package widgets

import (
	"context"
	"strconv"
	"strings"
	"unicode"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// ---- Spinner and skeleton ----------------------------------------------------

// SpinnerOpts parameterises Spinner.
type SpinnerOpts struct {
	kit.Common
	Label         kit.Text // what is loading; localized "Loading" when blank
	ShowLabel     bool     // otherwise only screen readers get it
	LabelPosition SpinnerLabelPosition
	Gap           *Gap
	Still         bool
}

// SpinnerLabelPosition selects where visible loading text appears.
type SpinnerLabelPosition string

// The spinner label positions.
const (
	SpinnerLabelInline SpinnerLabelPosition = ""
	SpinnerLabelBelow  SpinnerLabelPosition = "below"
)

var (
	spinnerRing = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-block; flex: none; width: var(--c-icon); height: var(--c-icon); border-radius: var(--fw-radius-full); border: var(--fw-border-width-accent) solid var(--fw-border); border-top-color: var(--fw-fg); animation: var(--fw-anim-spin)"),
			css.AttrSel(`[data-still="true"]`, css.Decls("animation: none")),
			ds.Calm())
	}}
	spinnerRow = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: inline-flex; align-items: center; gap: var(--fw-space-sm); width: fit-content; max-width: 100%; min-width: 0; font-size: var(--c-text); color: var(--fw-fg)"),
			css.AttrSel(`[data-label-position="below"]`, css.Decls("flex-direction: column; align-items: center; text-align: center")),
			css.AttrSel(`[data-gap="none"]`, css.Decls("gap: 0")), css.AttrSel(`[data-gap="xs"]`, css.Decls("gap: var(--fw-space-xs)")),
			css.AttrSel(`[data-gap="md"]`, css.Decls("gap: var(--fw-space-md)")), css.AttrSel(`[data-gap="lg"]`, css.Decls("gap: var(--fw-space-lg)")))
	}}
)

// A reactive label can become blank even when its kit.Text is nonzero.
// Read the fallback only while needed so locale changes track the active name.
func statusLabel(ctx context.Context, label, fallback kit.Text) kit.Text {
	if label.Zero() {
		return fallback
	}
	value, alternate := label.Getter(ctx), fallback.Getter(ctx)
	return kit.Fn(func(t *rx.Track) string {
		if s := value(t); strings.TrimSpace(s) != "" {
			return s
		}
		return alternate(t)
	})
}

// Spinner says something is loading.
func Spinner(ctx context.Context, o SpinnerOpts) h.Node {
	if ds.Dev {
		p := unknownValue("LabelPosition", o.LabelPosition, SpinnerLabelInline, SpinnerLabelBelow)
		if o.Gap != nil {
			p = append(p, unknownValue("Gap", *o.Gap, GapMD, GapNone, GapXS, GapSM, GapLG)...)
		}
		warn("Spinner", o.Common, p)
	}
	id := o.ElementID(ctx, "spin")
	label := statusLabel(ctx, o.Label, kit.Msg("wg.loading"))
	style := ds.SrOnly
	if o.ShowLabel {
		style = grow.Sheet()
	}
	items := box(ctx, o.Common, id, spinnerRow.Sheet())
	items = append(items, h.Role("status"), h.Attr("data-label-position", string(o.LabelPosition)))
	if o.Gap != nil {
		items = append(items, h.Attr("data-gap", string(*o.Gap)))
	}
	ring := []h.Item{spinnerRing.Sheet(), h.Aria("hidden", "true")}
	if o.Still || o.Motion.Preset == kit.MotionNone {
		ring = append(ring, h.Attr("data-still", "true"))
	}
	items = append(items, h.Span(ring...), h.Span(style, label.Node(ctx)), hint(ctx, o.Common, id))
	return o.Themed(h.Span(items...), false)
}

// SkeletonShape is what a skeleton stands in for.
type SkeletonShape string

// The skeleton shapes.
const (
	SkeletonText   SkeletonShape = ""
	SkeletonBlock  SkeletonShape = "block"
	SkeletonCircle SkeletonShape = "circle"
)

// SkeletonMeasure selects the final text line's token-backed width.
type SkeletonMeasure string

// The final line width presets. The default preserves the original half width.
const (
	SkeletonMeasureDefault SkeletonMeasure = ""
	SkeletonMeasureFull    SkeletonMeasure = "full"
	SkeletonMeasureHalf    SkeletonMeasure = "half"
	SkeletonMeasureShort   SkeletonMeasure = "short"
)

// SkeletonBlockHeight selects a block placeholder's token-backed height.
type SkeletonBlockHeight string

// The block placeholder heights.
const (
	SkeletonBlockHeightDefault SkeletonBlockHeight = ""
	SkeletonBlockHeightShort   SkeletonBlockHeight = "short"
	SkeletonBlockHeightTall    SkeletonBlockHeight = "tall"
)

// SkeletonDiameter selects a circle placeholder's token-backed diameter.
type SkeletonDiameter string

// The circle placeholder diameters.
const (
	SkeletonDiameterDefault SkeletonDiameter = ""
	SkeletonDiameterSmall   SkeletonDiameter = "small"
	SkeletonDiameterLarge   SkeletonDiameter = "large"
)

// SkeletonOpts parameterises Skeleton.
type SkeletonOpts struct {
	kit.Common
	Shape       SkeletonShape
	Lines       int  // text lines; 3 when 0
	Still       bool // no pulse
	Label       kit.Text
	LastLine    SkeletonMeasure
	BlockHeight SkeletonBlockHeight
	Diameter    SkeletonDiameter
}

var (
	bone = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: block; background: var(--fw-border); border-radius: var(--fw-radius-sm); animation: var(--fw-anim-pulse)"),
			css.AttrSel(`[data-still="true"]`, css.Decls("animation: none")),
			css.AttrSel(`[data-shape="text"]`, css.Decls("height: var(--fw-size-skeleton-line); width: var(--w-bone, 100%)")),
			css.AttrSel(`[data-last="true"]`, css.Decls("--w-bone: 50%")),
			css.AttrSel(`[data-last-measure="full"]`, css.Decls("--w-bone: 100%")),
			css.AttrSel(`[data-last-measure="short"]`, css.Decls("--w-bone: var(--fw-size-log-short)")),
			css.AttrSel(`[data-shape="block"]`, css.Decls("height: var(--fw-size-skeleton); width: 100%")),
			css.AttrSel(`[data-block-height="short"]`, css.Decls("height: var(--fw-size-log-short)")),
			css.AttrSel(`[data-block-height="tall"]`, css.Decls("height: var(--fw-size-log)")),
			css.AttrSel(`[data-shape="circle"]`, css.Decls("height: var(--c-icon); width: var(--c-icon); border-radius: var(--fw-radius-full)")),
			css.AttrSel(`[data-diameter="small"]`, css.Decls("height: var(--fw-size-mark); width: var(--fw-size-mark)")),
			css.AttrSel(`[data-diameter="large"]`, css.Decls("height: var(--fw-size-symbol); width: var(--fw-size-symbol)")),
			ds.Calm())
	}}
	bones = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-xs); min-width: 0; font-size: var(--c-text)"))
	}}
)

// Skeleton holds the place of content that is on its way, so the page does not
// jump when it arrives.
func Skeleton(ctx context.Context, o SkeletonOpts) h.Node {
	if ds.Dev {
		p := unknownValue("Shape", o.Shape, SkeletonText, SkeletonBlock, SkeletonCircle)
		p = append(p, unknownValue("LastLine", o.LastLine, SkeletonMeasureDefault, SkeletonMeasureFull, SkeletonMeasureHalf, SkeletonMeasureShort)...)
		p = append(p, unknownValue("BlockHeight", o.BlockHeight, SkeletonBlockHeightDefault, SkeletonBlockHeightShort, SkeletonBlockHeightTall)...)
		p = append(p, unknownValue("Diameter", o.Diameter, SkeletonDiameterDefault, SkeletonDiameterSmall, SkeletonDiameterLarge)...)
		warn("Skeleton", o.Common, p)
	}
	id := o.ElementID(ctx, "skel")
	shape, n := string(o.Shape), 1
	if o.Shape == SkeletonText {
		shape, n = "text", o.Lines
		if n <= 0 {
			n = 3
		}
	}
	label := statusLabel(ctx, o.Label, kit.Msg("wg.loading"))
	items := box(ctx, o.Common, id, bones.Sheet())
	items = append(items, h.Aria("busy", "true"), h.Span(ds.SrOnly, label.Node(ctx)))
	for i := range n {
		row := []h.Item{bone.Sheet(), h.Aria("hidden", "true"), h.Attr("data-shape", shape)}
		if i == n-1 && n > 1 {
			row = append(row, h.Attr("data-last", "true"))
			measure := o.LastLine
			if measure == SkeletonMeasureDefault {
				measure = SkeletonMeasureHalf
			}
			if measure != SkeletonMeasureHalf {
				row = append(row, h.Attr("data-last-measure", string(measure)))
			}
		}
		if o.Shape == SkeletonBlock {
			row = append(row, h.Attr("data-block-height", string(o.BlockHeight)))
		}
		if o.Shape == SkeletonCircle {
			row = append(row, h.Attr("data-diameter", string(o.Diameter)))
		}
		if o.Still || o.Motion.Preset == kit.MotionNone {
			row = append(row, h.Attr("data-still", "true"))
		}
		items = append(items, h.Span(row...))
	}
	return o.Themed(h.Div(items...), true)
}

// ---- Empty state -------------------------------------------------------------

// EmptyOpts parameterises EmptyState.
type EmptyOpts struct {
	kit.Common
	Icon         string                       // a glyph, drawn as text; for a drawn icon use Leading with Icon
	Leading      func(context.Context) h.Node // a picture drawn by the caller, such as an SVG, in place of Icon
	Title        kit.Text
	Text         kit.Text
	Actions      []Action
	Bordered     bool
	Compact      bool
	HeadingLevel int
	Alignment    EmptyAlignment
	Layout       EmptyLayout
	Gap          Gap
	OnAction     func(id string)
}

// EmptyAlignment positions the text and actions in an EmptyState.
type EmptyAlignment string

// EmptyState alignment presets.
const (
	// EmptyCenter keeps the current centered presentation.
	EmptyCenter EmptyAlignment = ""
	// EmptyStart aligns the text and actions to the logical start.
	EmptyStart EmptyAlignment = "start"
)

// EmptyLayout arranges the illustration and content in an EmptyState.
type EmptyLayout string

// EmptyState layout presets.
const (
	// EmptyStacked keeps the illustration above the content.
	EmptyStacked EmptyLayout = ""
	// EmptySideBySide puts the illustration beside the content at the split breakpoint.
	EmptySideBySide EmptyLayout = "side-by-side"
)

var (
	emptyStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: flex; flex-direction: column; align-items: center; justify-content: center; gap: var(--fw-space-sm); min-width: 0; padding: var(--fw-space-xl) var(--fw-space-md); text-align: center; overflow-wrap: break-word; font-size: var(--c-text); color: var(--fw-fg)"),
			css.AttrSel(`[data-compact="true"]`, css.Decls("padding: var(--fw-space-md); gap: var(--fw-space-xs)")),
			css.AttrSel(`[data-bordered="true"]`, css.Decls("border: var(--fw-line-dashed); border-radius: var(--fw-radius-md)")),
			css.AttrSel(`[data-align="start"]`, css.Decls("--w-empty-justify: flex-start; align-items: flex-start; text-align: start")),
			css.AttrSel(`[data-gap="xs"]`, css.Decls("gap: var(--fw-space-xs)")),
			css.AttrSel(`[data-gap="sm"]`, css.Decls("gap: var(--fw-space-sm)")),
			css.AttrSel(`[data-gap="md"]`, css.Decls("gap: var(--fw-space-md)")),
			css.AttrSel(`[data-gap="lg"]`, css.Decls("gap: var(--fw-space-lg)")),
			css.AttrSel(`[data-gap="xl"]`, css.Decls("gap: var(--fw-space-xl)")),
			css.AttrSel(`[data-gap="none"]`, css.Decls("gap: 0")),
			css.Media(atLeast("--fw-bp-split"), css.AttrSel(`[data-layout="side-by-side"]`, css.Decls("--w-empty-justify: flex-start; flex-direction: row; align-items: center; text-align: start"))))
	}}
	emptyContent = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; align-items: inherit; gap: var(--fw-space-sm); min-width: 0; max-width: 100%; flex: 1"))
	}}
	// The lines of buttons that wrap stand under the text as the text stands.
	emptyActions = ds.Lazy{Build: func() css.Sheet {
		return css.Style(rowWrap.Sheet(), css.Decls("justify-content: var(--w-empty-justify, center)"))
	}}
	emptyIcon = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-size: var(--fw-size-symbol); line-height: var(--fw-leading-none); color: var(--fw-muted)"))
	}}
)

// EmptyState explains why there is nothing to show and offers the way forward.
func EmptyState(ctx context.Context, o EmptyOpts) h.Node {
	if ds.Dev {
		var p []string
		p = append(p, unknownValue("Alignment", o.Alignment, EmptyCenter, EmptyStart)...)
		p = append(p, unknownValue("Layout", o.Layout, EmptyStacked, EmptySideBySide)...)
		p = append(p, unknownValue("Gap", o.Gap, GapNone, GapXS, GapSM, GapMD, GapLG, GapXL)...)
		if o.Title.Zero() {
			p = append(p, "Title is empty, so it says nothing about what is missing")
		}
		warn("EmptyState", o.Common, p)
	}
	id := o.ElementID(ctx, "empty")
	items := box(ctx, o.Common, id, emptyStyle.Sheet())
	items = append(items, h.Attr("data-align", string(o.Alignment)), h.Attr("data-layout", string(o.Layout)))
	if o.Gap != GapMD {
		items = append(items, h.Attr("data-gap", string(o.Gap)))
	}
	if o.Compact {
		items = append(items, h.Attr("data-compact", "true"))
	}
	if o.Bordered {
		items = append(items, h.Attr("data-bordered", "true"))
	}
	contentItems := make([]h.Item, 0, 5)
	if !o.Title.Zero() {
		contentItems = append(contentItems, heading(o.HeadingLevel, titleStyle.Sheet(), o.Title.Node(ctx)))
	}
	contentItems = append(contentItems, text(ctx, o.Text, "p", subStyle.Sheet()), hint(ctx, o.Common, id))
	if len(o.Actions) > 0 {
		contentItems = append(contentItems, h.Div(append([]h.Item{emptyActions.Sheet()}, actions(ctx, o.Actions, o.Common, nil, o.OnAction)...)...))
	}
	if o.Leading != nil {
		items = append(items, h.Span(emptyIcon.Sheet(), h.Aria("hidden", "true"), o.Leading(ctx)))
	} else if o.Icon != "" {
		items = append(items, glyph(o.Icon, emptyIcon.Sheet()))
	}
	items = append(items, h.Div(append([]h.Item{emptyContent.Sheet()}, contentItems...)...))
	return o.Themed(h.Div(items...), true)
}

// ---- Badge -------------------------------------------------------------------

// BadgeVariant is how strongly a badge is drawn.
type BadgeVariant string

// The badge variants.
const (
	BadgeSoft    BadgeVariant = ""
	BadgeSolid   BadgeVariant = "solid"
	BadgeOutline BadgeVariant = "outline"
)

// BadgeOpts parameterises Badge.
type BadgeOpts struct {
	kit.Common
	Label       kit.Text
	RemoveLabel kit.Text
	Count       rx.Getter[int] // a number instead of, or after, the label
	Max         int            // larger counts read "99+"; 99 when 0
	HideZero    bool           // nothing while the count is 0
	Tone        Tone
	Variant     BadgeVariant
	Dot         bool // a dot before the label
	Square      bool
	Anchor      func(context.Context) h.Node // wraps a control and positions the badge over it
	Placement   BadgePlacement
	OnRemove    func() // adds a remove button
}

// BadgePlacement is a logical corner of a Badge anchor.
type BadgePlacement string

// Badge corner presets. Start and end follow the reading direction.
const (
	// BadgeTopEnd positions the badge at the logical top end.
	BadgeTopEnd BadgePlacement = ""
	// BadgeTopStart positions the badge at the logical top start.
	BadgeTopStart BadgePlacement = "top-start"
	// BadgeBottomEnd positions the badge at the logical bottom end.
	BadgeBottomEnd BadgePlacement = "bottom-end"
	// BadgeBottomStart positions the badge at the logical bottom start.
	BadgeBottomStart BadgePlacement = "bottom-start"
)

var (
	badgeStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: inline-flex; align-items: center; justify-content: center; gap: var(--fw-space-2xs); width: fit-content; max-width: 100%; min-width: var(--fw-size-badge); padding: 0 var(--fw-space-xs); font-size: var(--c-text); font-weight: var(--fw-weight-semibold); line-height: var(--fw-leading-normal); overflow-wrap: break-word; color: var(--fw-fg); border: var(--fw-line-clear); border-radius: var(--fw-radius-full)"),
			append(toneRules(),
				css.AttrSel(`[data-variant="soft"]`, css.Decls("background: var(--w-tint)")),
				css.AttrSel(`[data-variant="solid"]`, css.Decls("background: var(--w-solid, var(--fw-fg)); color: var(--fw-bg)")),
				css.AttrSel(`[data-variant="outline"]`, css.Decls("border-color: var(--w-tone)")),
				css.AttrSel(`[data-square="true"]`, css.Decls("border-radius: var(--fw-radius-sm)")),
				css.AttrSel(`[data-hidden="true"]`, css.Decls("display: none")))...)
	}}
	badgeDot = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: none; width: var(--fw-size-dot); height: var(--fw-size-dot); border-radius: var(--fw-radius-full); background: var(--w-tone)"))
	}}
	badgeRemove = ds.Lazy{Build: func() css.Sheet {
		return plainButton(css.Decls("display: inline-grid; place-items: center; flex: none; padding: 0; border-radius: var(--fw-radius-full); line-height: var(--fw-leading-none); pointer-events: auto"), pointerHover(css.Decls("background: var(--fw-subtle-hover)")), ds.TouchChip())
	}}
	badgeAnchor = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: relative; display: inline-flex; max-width: 100%; min-width: 0; vertical-align: middle"))
	}}
	badgeFloating = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: absolute; inset-block-start: calc(0px - var(--fw-space-2xs)); inset-inline-end: calc(0px - var(--fw-space-2xs)); z-index: var(--fw-z-raised); pointer-events: none"),
			css.AttrSel(`[data-badge-placement="top-start"]`, css.Decls("inset-inline-start: calc(0px - var(--fw-space-2xs)); inset-inline-end: auto")),
			css.AttrSel(`[data-badge-placement="bottom-end"]`, css.Decls("inset-block-end: calc(0px - var(--fw-space-2xs)); inset-block-start: auto")),
			css.AttrSel(`[data-badge-placement="bottom-start"]`, css.Decls("inset-block-end: calc(0px - var(--fw-space-2xs)); inset-block-start: auto; inset-inline-start: calc(0px - var(--fw-space-2xs)); inset-inline-end: auto")))
	}}
)

func count(n, limit int) string {
	if limit <= 0 {
		limit = 99
	}
	if n > limit {
		return strconv.Itoa(limit) + "+"
	}
	return strconv.Itoa(n)
}

// Badge labels or counts something.
func Badge(ctx context.Context, o BadgeOpts) h.Node {
	if ds.Dev {
		p := unknownValue("Variant", o.Variant, BadgeSoft, BadgeSolid, BadgeOutline)
		p = append(p, unknownValue("Placement", o.Placement, BadgeTopEnd, BadgeTopStart, BadgeBottomEnd, BadgeBottomStart)...)
		if o.Label.Zero() && o.Count == nil {
			p = append(p, "has neither Label nor Count")
		}
		warn("Badge", o.Common, p)
	}
	id := o.ElementID(ctx, "badge")
	variant := string(o.Variant)
	if variant == "" {
		variant = "soft"
	}
	items := box(ctx, o.Common, id, badgeStyle.Sheet())
	items = append(items, o.Tone.attr(), h.Attr("data-variant", variant))
	if o.Square {
		items = append(items, h.Attr("data-square", "true"))
	}
	if o.HideZero && o.Count != nil {
		items = append(items, h.BindAttr("data-hidden", flag(func(t *rx.Track) bool { return o.Count(t) == 0 })))
	}
	if o.Dot {
		items = append(items, h.Span(badgeDot.Sheet(), h.Aria("hidden", "true")))
	}
	items = append(items, text(ctx, o.Label, "span"))
	if o.Count != nil {
		items = append(items, h.Span(ds.TNum, h.Text(func(t *rx.Track) string { return count(o.Count(t), o.Max) })))
	}
	if o.OnRemove != nil {
		removeLabel := o.RemoveLabel
		if removeLabel.Zero() {
			item := o.Label.Resolve(ctx)
			if item == "" && o.Count != nil {
				removeLabel = kit.Fn(localizedCount(ctx, "wg.badge.remove-count", o.Count))
			}
			if removeLabel.Zero() {
				if item == "" {
					item = "item"
				}
				removeLabel = kit.Msg("wg.remove", i18n.Str("item", item))
			}
		}
		button := []h.Item{badgeRemove.Sheet(), h.Type("button"), o.SizeAttr(), removeLabel.Attr(ctx, "aria-label"), h.Click(o.OnRemove), h.T("\u00d7")}
		if o.Disabled != nil {
			button = append(button, h.DisabledIf(o.Disabled))
		}
		items = append(items, h.Button(button...))
	}
	badge := h.Span(append(items, h.Data("badge", "true"))...)
	if o.Anchor != nil {
		return o.Themed(h.Span(badgeAnchor.Sheet(), h.Attr("data-placement", string(o.Placement)), o.Anchor(ctx), h.Span(badgeFloating.Sheet(), h.Attr("data-badge-placement", string(o.Placement)), badge)), false)
	}
	return o.Themed(badge, false)
}

// ---- Avatar ------------------------------------------------------------------

// AvatarOpts parameterises Avatar.
type AvatarOpts struct {
	kit.Common
	Name         string   // the person: gives the initials and the accessible name
	Src          string   // picture; initials show without one
	Fallback     kit.Text // initials or a short glyph; initials from Name when unset
	Square       bool
	Background   Tone     // paired tone foreground and surface, independent of Status
	Status       Tone     // a dot in the corner
	StatusLabel  kit.Text // what the dot means
	OnImageError func(src string)
}

var (
	avatarStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("position: relative; display: inline-grid; place-items: center; flex: none; width: var(--c-icon); height: var(--c-icon); font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); font-size: var(--c-text); background: var(--fw-surface-alt); color: var(--fw-fg); border: var(--fw-line-subtle); border-radius: var(--fw-radius-full)"),
			append(toneRules(), css.AttrSel(`[data-background-tone]`, css.Decls("background: var(--w-tint); color: var(--w-tone)")), css.AttrSel(`[data-square="true"]`, css.Decls("border-radius: var(--fw-radius-md)")))...)
	}}
	avatarImage = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; border-radius: inherit"))
	}}
	avatarStatus = ds.Lazy{Build: func() css.Sheet {
		return css.Style(append([]css.Rule{css.Decls("position: absolute; inset-inline-end: 0; bottom: 0; width: var(--fw-size-handle); height: var(--fw-size-handle); border-radius: var(--fw-radius-full); background: var(--w-tone); border: var(--fw-border-width) solid var(--fw-bg)")}, toneRules()...)...)
	}}
)

// initials is the first letter of the first and last words of a name.
func initials(name string) string {
	words := strings.Fields(name)
	if len(words) == 0 {
		return "?"
	}
	first := func(w string) string { return string(unicode.ToUpper([]rune(w)[0])) }
	if len(words) == 1 {
		return first(words[0])
	}
	return first(words[0]) + first(words[len(words)-1])
}

// Avatar stands for a person.
func Avatar(ctx context.Context, o AvatarOpts) h.Node {
	if ds.Dev {
		var p []string
		p = append(p, unknownValue("Background", o.Background, ToneNeutral, ToneInfo, ToneSuccess, ToneWarning, ToneDanger)...)
		if o.Name == "" && o.AriaLabel.Zero() {
			p = append(p, "has no accessible name; set Name or AriaLabel")
		}
		if o.Status != ToneNeutral && o.StatusLabel.Zero() {
			p = append(p, "Status shows only as a colour; set StatusLabel")
		}
		warn("Avatar", o.Common, p)
	}
	id := o.ElementID(ctx, "avatar")
	name := o.AriaLabel
	if name.Zero() {
		name = kit.Lit(o.Name)
	}
	status, named := o.StatusLabel.Getter(ctx), name.Getter(ctx)
	items := []h.Item{avatarStyle.Sheet(), h.ID(id), o.SizeAttr(), h.Role("img"), h.BindAttr("aria-label", func(t *rx.Track) string {
		if s := status(t); s != "" {
			return named(t) + ", " + s
		}
		return named(t)
	})}
	if o.Square {
		items = append(items, h.Attr("data-square", "true"))
	}
	if o.Background != ToneNeutral {
		items = append(items, h.Attr("data-background-tone", string(o.Background)), o.Background.attr())
	}
	items = append(items, o.MotionItems()...)
	items = append(items, o.Attrs...)
	fallback := o.Fallback
	if fallback.Zero() {
		fallback = kit.Lit(initials(o.Name))
	}
	items = append(items, fallback.Node(ctx))
	if o.Src != "" {
		shown := rx.New(true)
		image := h.If(shown.Get, func(context.Context) h.Node {
			attrs := []h.Item{avatarImage.Sheet(), h.Src(o.Src), h.Alt(""), h.On("error", func(h.Event) {
				if shown.Peek() {
					shown.Set(false)
					if o.OnImageError != nil {
						o.OnImageError(o.Src)
					}
				}
			})}
			return h.Img(attrs...)
		})
		items = append(items, image)
	}
	if o.Status != ToneNeutral {
		items = append(items, h.Span(avatarStatus.Sheet(), o.Status.attr(), h.Aria("hidden", "true")))
	}
	return o.Themed(h.Span(items...), false)
}
