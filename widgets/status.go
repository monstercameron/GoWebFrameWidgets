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
	Label     kit.Text // what is loading; "Loading" when unset
	ShowLabel bool     // otherwise only screen readers get it
}

var (
	spinnerRing = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: inline-block; flex: none; width: var(--c-icon); height: var(--c-icon); border-radius: var(--fw-radius-full); border: var(--fw-border-width-accent) solid var(--fw-border); border-top-color: var(--fw-fg); animation: var(--fw-anim-spin)",
			css.Media("(prefers-reduced-motion: reduce)", ds.Decl("animation-duration: var(--fw-duration-spin-calm)")...))
	}}
	spinnerRow = ds.Lazy{Build: func() css.Sheet {
		return sized("display: inline-flex; align-items: center; gap: var(--fw-space-sm); width: fit-content; max-width: 100%; font-size: var(--c-text); color: var(--fw-fg)")
	}}
)

// Spinner says something is loading.
func Spinner(ctx context.Context, o SpinnerOpts) h.Node {
	if ds.Dev {
		warn("Spinner", o.Common, nil)
	}
	id := o.ElementID(ctx, "spin")
	label := o.Label
	if label.Zero() {
		label = kit.Msg("wg.loading")
	}
	style := ds.SrOnly
	if o.ShowLabel {
		style = grow.Sheet()
	}
	items := box(ctx, o.Common, id, spinnerRow.Sheet())
	items = append(items, h.Role("status"), h.Span(spinnerRing.Sheet(), h.Aria("hidden", "true")), h.Span(style, label.Node(ctx)), hint(ctx, o.Common, id))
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

// SkeletonOpts parameterises Skeleton.
type SkeletonOpts struct {
	kit.Common
	Shape SkeletonShape
	Lines int  // text lines; 3 when 0
	Still bool // no pulse
	Label kit.Text
}

var (
	bone = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: block; background: var(--fw-border); border-radius: var(--fw-radius-sm); animation: var(--fw-anim-pulse)",
			ds.Attr(`[data-still="true"]`, "animation: none"),
			ds.Attr(`[data-shape="text"]`, "height: var(--fw-size-skeleton-line); width: var(--w-bone, 100%)"),
			ds.Attr(`[data-last="true"]`, "--w-bone: 50%"),
			ds.Attr(`[data-shape="block"]`, "height: var(--fw-size-skeleton); width: 100%"),
			ds.Attr(`[data-shape="circle"]`, "height: var(--c-icon); width: var(--c-icon); border-radius: var(--fw-radius-full)"),
			ds.Calm())
	}}
	bones = ds.Lazy{Build: func() css.Sheet {
		return sized("display: flex; flex-direction: column; gap: var(--fw-space-xs); min-width: 0; font-size: var(--c-text)")
	}}
)

// Skeleton holds the place of content that is on its way, so the page does not
// jump when it arrives.
func Skeleton(ctx context.Context, o SkeletonOpts) h.Node {
	if ds.Dev {
		warn("Skeleton", o.Common, unknownValue("Shape", o.Shape, SkeletonText, SkeletonBlock, SkeletonCircle))
	}
	id := o.ElementID(ctx, "skel")
	shape, n := string(o.Shape), 1
	if o.Shape == SkeletonText {
		shape, n = "text", o.Lines
		if n <= 0 {
			n = 3
		}
	}
	label := o.Label
	if label.Zero() {
		label = kit.Msg("wg.loading")
	}
	items := box(ctx, o.Common, id, bones.Sheet())
	items = append(items, h.Aria("busy", "true"), h.Span(ds.SrOnly, label.Node(ctx)))
	for i := range n {
		row := []h.Item{bone.Sheet(), h.Aria("hidden", "true"), h.Attr("data-shape", shape)}
		if i == n-1 && n > 1 {
			row = append(row, h.Attr("data-last", "true"))
		}
		if o.Still {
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
	Icon         string
	Leading      func(context.Context) h.Node // a picture drawn by the caller, such as an SVG, in place of Icon
	Title        kit.Text
	Text         kit.Text
	Actions      []Action
	Bordered     bool
	Compact      bool
	HeadingLevel int
	OnAction     func(id string)
}

var (
	emptyStyle = ds.Lazy{Build: func() css.Sheet {
		return sized("display: flex; flex-direction: column; align-items: center; justify-content: center; gap: var(--fw-space-sm); min-width: 0; padding: var(--fw-space-xl) var(--fw-space-md); text-align: center; overflow-wrap: break-word; font-size: var(--c-text); color: var(--fw-fg)",
			ds.Attr(`[data-compact="true"]`, "padding: var(--fw-space-md); gap: var(--fw-space-xs)"),
			ds.Attr(`[data-bordered="true"]`, "border: var(--fw-line-dashed); border-radius: var(--fw-radius-md)"))
	}}
	emptyIcon = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("font-size: var(--fw-size-symbol); line-height: var(--fw-leading-none); color: var(--fw-muted)")
	}}
)

// EmptyState explains why there is nothing to show and offers the way forward.
func EmptyState(ctx context.Context, o EmptyOpts) h.Node {
	if ds.Dev {
		var p []string
		if o.Title.Zero() {
			p = append(p, "Title is empty, so it says nothing about what is missing")
		}
		warn("EmptyState", o.Common, p)
	}
	id := o.ElementID(ctx, "empty")
	items := box(ctx, o.Common, id, emptyStyle.Sheet())
	if o.Compact {
		items = append(items, h.Attr("data-compact", "true"))
	}
	if o.Bordered {
		items = append(items, h.Attr("data-bordered", "true"))
	}
	if o.Leading != nil {
		items = append(items, h.Span(emptyIcon.Sheet(), h.Aria("hidden", "true"), o.Leading(ctx)))
	} else if o.Icon != "" {
		items = append(items, glyph(o.Icon, emptyIcon.Sheet()))
	}
	if !o.Title.Zero() {
		items = append(items, heading(o.HeadingLevel, titleStyle.Sheet(), o.Title.Node(ctx)))
	}
	items = append(items, text(ctx, o.Text, "p", subStyle.Sheet()), hint(ctx, o.Common, id))
	if len(o.Actions) > 0 {
		items = append(items, h.Div(append([]h.Item{rowWrap.Sheet()}, actions(ctx, o.Actions, o.Common, nil, o.OnAction)...)...))
	}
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
	Label    kit.Text
	Count    rx.Getter[int] // a number instead of, or after, the label
	Max      int            // larger counts read "99+"; 99 when 0
	HideZero bool           // nothing while the count is 0
	Tone     Tone
	Variant  BadgeVariant
	Dot      bool // a dot before the label
	Square   bool
	OnRemove func() // adds a remove button
}

var (
	badgeStyle = ds.Lazy{Build: func() css.Sheet {
		return sized("display: inline-flex; align-items: center; justify-content: center; gap: var(--fw-space-2xs); width: fit-content; max-width: 100%; min-width: var(--fw-size-badge); padding: 0 var(--fw-space-xs); font-size: var(--c-text); font-weight: var(--fw-weight-semibold); line-height: var(--fw-leading-normal); overflow-wrap: break-word; color: var(--fw-fg); border: var(--fw-line-clear); border-radius: var(--fw-radius-full)",
			append(toneRules(),
				ds.Attr(`[data-variant="soft"]`, "background: var(--w-tint)"),
				ds.Attr(`[data-variant="solid"]`, "background: var(--w-solid, var(--fw-fg)); color: var(--fw-bg)"),
				ds.Attr(`[data-variant="outline"]`, "border-color: var(--w-tone)"),
				ds.Attr(`[data-square="true"]`, "border-radius: var(--fw-radius-sm)"),
				ds.Attr(`[data-hidden="true"]`, "display: none"))...)
	}}
	badgeDot = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("flex: none; width: var(--fw-size-dot); height: var(--fw-size-dot); border-radius: var(--fw-radius-full); background: var(--w-tone)")
	}}
	badgeRemove = ds.Lazy{Build: func() css.Sheet {
		return plainButton("display: inline-grid; place-items: center; flex: none; padding: 0; border-radius: var(--fw-radius-full); line-height: var(--fw-leading-none)", ds.Hover("background: var(--fw-subtle-hover)"), ds.TouchChip())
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
		button := []h.Item{badgeRemove.Sheet(), h.Type("button"), o.SizeAttr(), kit.Msg("wg.remove", i18n.Str("item", o.Label.Resolve(ctx))).Attr(ctx, "aria-label"), h.Click(o.OnRemove), h.T("\u00d7")}
		if o.Disabled != nil {
			button = append(button, h.DisabledIf(o.Disabled))
		}
		items = append(items, h.Button(button...))
	}
	return o.Themed(h.Span(items...), false)
}

// ---- Avatar ------------------------------------------------------------------

// AvatarOpts parameterises Avatar.
type AvatarOpts struct {
	kit.Common
	Name        string // the person: gives the initials and the accessible name
	Src         string // picture; initials show without one
	Square      bool
	Status      Tone     // a dot in the corner
	StatusLabel kit.Text // what the dot means
}

var (
	avatarStyle = ds.Lazy{Build: func() css.Sheet {
		return sized("position: relative; display: inline-grid; place-items: center; flex: none; width: var(--c-icon); height: var(--c-icon); font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); font-size: var(--c-text); background: var(--fw-surface-alt); color: var(--fw-fg); border: var(--fw-line-subtle); border-radius: var(--fw-radius-full)",
			ds.Attr(`[data-square="true"]`, "border-radius: var(--fw-radius-md)"))
	}}
	avatarImage = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; border-radius: inherit")
	}}
	avatarStatus = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("position: absolute; inset-inline-end: 0; bottom: 0; width: var(--fw-size-handle); height: var(--fw-size-handle); border-radius: var(--fw-radius-full); background: var(--w-tone); border: var(--fw-border-width) solid var(--fw-bg)", toneRules()...)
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
	items = append(items, o.Attrs...)
	items = append(items, glyph(initials(o.Name)))
	if o.Src != "" {
		items = append(items, h.Img(avatarImage.Sheet(), h.Src(o.Src), h.Alt("")))
	}
	if o.Status != ToneNeutral {
		items = append(items, h.Span(avatarStatus.Sheet(), o.Status.attr(), h.Aria("hidden", "true")))
	}
	return o.Themed(h.Span(items...), false)
}
