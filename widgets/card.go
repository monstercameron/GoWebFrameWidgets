package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/storage"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// ---- Card ----------------------------------------------------------------------

// CardOpts parameterises Card.
type CardOpts struct {
	kit.Common
	Eyebrow       kit.Text
	Title         kit.Text
	Text          kit.Text
	Icon          string                       // a glyph, drawn as text, such as "✓"; not an IconName
	HeadingLevel  int                          // heading level of the title, 3 when unset
	Media         func(context.Context) h.Node // a picture or figure above the text
	Body          func(context.Context) h.Node
	Actions       []Action
	HeaderActions []Action   // buttons at the far end of the title row, such as Add
	Href          string     // the whole card links here
	Tone          Tone       // a coloured edge
	Flat          bool       // no box, only the content
	Horizontal    bool       // the media beside the text instead of above
	Padding       *Padding   // overrides the framed or flat inset when set
	MediaSide     MediaSide  // logical start or end when Horizontal is set
	MediaWidth    MediaWidth // compact or card-column token width
	OnAction      func(id string)
}

// MediaSide is the logical position of media in a horizontal Card.
type MediaSide string

const (
	// MediaStart places media at the logical start of a horizontal Card.
	MediaStart MediaSide = ""
	// MediaEnd places media at the logical end of a horizontal Card.
	MediaEnd MediaSide = "end"
)

// MediaWidth is the token width used by media in a horizontal Card.
type MediaWidth string

const (
	// MediaWidthCard uses the card-column width token.
	MediaWidthCard MediaWidth = ""
	// MediaWidthCompact uses the compact cell-width token.
	MediaWidthCompact MediaWidth = "compact"
)

var (
	cardStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("position: relative; display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0; box-sizing: border-box; padding: var(--fw-space-md); font-size: var(--c-text); color: var(--fw-fg); background: var(--fw-surface); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md); overflow-wrap: break-word"),
			append(toneRules(),
				motion(css.Transition("var(--fw-transition-fill)")),
				css.AttrSel(`[data-flat="true"]`, css.Decls("padding: 0; background: transparent; border: none")),
				css.AttrSel(`[data-pad="none"]`, css.Decls("padding: 0")),
				css.AttrSel(`[data-pad="sm"]`, css.Decls("padding: var(--fw-space-sm)")),
				css.AttrSel(`[data-pad="md"]`, css.Decls("padding: var(--fw-space-md)")),
				css.AttrSel(`[data-pad="lg"]`, css.Decls("padding: var(--fw-space-lg)")),
				css.AttrSel(`[data-ruled="true"]`, css.Decls("border: none; border-radius: 0; background: transparent")),
				css.AttrSel(`[data-edge="true"]`, css.Decls("border-inline-start: var(--fw-border-width-accent) solid var(--w-tone)")),
				css.AttrSel(`[data-link="true"]`, css.Decls("cursor: pointer")),
				css.AttrSel(`[data-link="true"]`, pointerHover(css.Decls("border-color: var(--fw-border-strong)"))),
				css.AttrSel(`[data-horizontal="true"]`, css.Decls("flex-direction: row; align-items: flex-start; flex-wrap: wrap")),
				css.FocusWithin(css.Decls("border-color: var(--fw-focus)")))...)
	}}
	cardMedia = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("min-width: 0; overflow: hidden; border-radius: var(--fw-radius-sm)"),
			css.AttrSel(`[data-horizontal="true"]`, css.Decls("flex: 0 1 var(--fw-size-col-card)")),
			css.AttrSel(`[data-width="compact"]`, css.Decls("flex-basis: var(--fw-size-col-cell)")),
			css.AttrSel(`[data-side="end"]`, css.Decls("order: 2")))
	}}
	cardMain = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex: 1 1 auto; flex-direction: column; gap: var(--fw-space-xs); min-width: 0"),
			css.AttrSel(`[data-horizontal="true"]`, css.Decls("flex-basis: var(--fw-size-col-card)")),
			css.AttrSel(`[data-media-side="end"]`, css.Decls("order: 1")))
	}}
	cardKick = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-size: var(--fw-text-sm); color: var(--fw-muted)"))
	}}
	cardTitle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("min-width: 0; margin: 0; overflow-wrap: anywhere; font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); font-size: var(--fw-text-xl); line-height: var(--fw-leading-tight)"))
	}}
	cardLink = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("color: inherit; text-decoration: none; border-radius: var(--fw-radius-sm)"), ds.FocusRing,
			css.After(css.Decls("content: ''; position: absolute; inset: 0")))
	}}
	cardHead = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--fw-space-sm); min-width: 0"))
	}}
	cardFoot = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: relative; z-index: var(--fw-z-raised); display: flex; flex-wrap: wrap; gap: var(--fw-space-xs); flex: 1; align-items: flex-end; padding-top: var(--fw-space-xs)"))
	}}
	bannerText = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("min-width: 0; flex: 0 1 auto")) }}
)

// Card is a box of related content: an eyebrow, a title and text, a picture, a
// body of your own and buttons. With Href the whole card is one link.
func Card(ctx context.Context, o CardOpts) h.Node {
	if ds.Dev {
		var p []string
		if o.Title.Zero() && o.AriaLabel.Zero() && o.Body == nil && o.Media == nil {
			p = append(p, "has no Title, Body or Media, so it is empty")
		}
		if o.Href != "" && o.Title.Zero() {
			p = append(p, "Href needs a Title, which becomes the link's text")
		}
		if o.Href != "" && (len(o.Actions) > 0 || len(o.HeaderActions) > 0) {
			p = append(p, "Actions sit beside the link and still work, but a card with a link and buttons is hard to use; pick one")
		}
		p = append(p, unknownValue("MediaSide", o.MediaSide, MediaStart, MediaEnd)...)
		p = append(p, unknownValue("MediaWidth", o.MediaWidth, MediaWidthCard, MediaWidthCompact)...)
		if !o.Horizontal && (o.MediaSide != MediaStart || o.MediaWidth != MediaWidthCard) {
			p = append(p, "MediaSide and MediaWidth need Horizontal")
		}
		if o.Padding != nil {
			p = append(p, unknownValue("Padding", *o.Padding, PaddingMd, PaddingNone, PaddingSm, PaddingLg)...)
		}
		warn("Card", o.Common, p)
	}
	id := o.ElementID(ctx, "card")
	items := box(ctx, o.Common, id, cardStyle.Sheet())
	items = append(items, h.Attr("data-flat", strconv.FormatBool(o.Flat)), h.Attr("data-horizontal", strconv.FormatBool(o.Horizontal)), h.Attr("data-link", strconv.FormatBool(o.Href != "")))
	if o.Padding != nil {
		pad := string(*o.Padding)
		if pad == "" {
			pad = "md"
		}
		items = append(items, h.Attr("data-pad", pad))
	}
	if o.Tone != ToneNeutral {
		items = append(items, o.Tone.attr(), h.Attr("data-edge", "true"))
	}
	if !o.Title.Zero() && o.AriaLabel.Zero() {
		items = append(items, h.Role("group"), h.Aria("labelledby", id+"-title"))
	}
	if o.Media != nil {
		items = append(items, h.Div(cardMedia.Sheet(), h.Attr("data-horizontal", strconv.FormatBool(o.Horizontal)), h.Attr("data-width", mediaWidthAttr(o)), h.Attr("data-side", mediaSideAttr(o)), o.Media(ctx)))
	}
	title := o.Title.Node(ctx)
	if o.Href != "" {
		title = router.Link(o.Href, cardLink.Sheet(), title)
	}
	main := []h.Item{cardMain.Sheet(), h.Attr("data-horizontal", strconv.FormatBool(o.Horizontal)), h.Attr("data-media-side", mediaSideAttr(o)), text(ctx, o.Eyebrow, "p", cardKick.Sheet())}
	if !o.Title.Zero() {
		head := []h.Item{cardTitle.Sheet(), h.ID(id + "-title")}
		if o.Icon != "" {
			head = append(head, glyph(o.Icon), h.T(" "))
		}
		titled := heading(headLevel(o.HeadingLevel, 3), append(head, title)...)
		if len(o.HeaderActions) > 0 {
			titled = h.Div(append([]h.Item{cardHead.Sheet(), titled}, h.Div(append([]h.Item{rowWrap.Sheet()}, actions(ctx, o.HeaderActions, o.Common, nil, o.OnAction)...)...))...)
		}
		main = append(main, titled)
	}
	main = append(main, text(ctx, o.Text, "p", bodyStyle.Sheet()), content(ctx, o.Body), hint(ctx, o.Common, id))
	if len(o.Actions) > 0 {
		main = append(main, h.Div(append([]h.Item{cardFoot.Sheet()}, actions(ctx, o.Actions, o.Common, nil, o.OnAction)...)...))
	}
	return o.Themed(h.Div(append(items, h.Div(main...))...), true)
}

func mediaSideAttr(o CardOpts) string {
	if o.Horizontal && o.MediaSide == MediaEnd {
		return string(MediaEnd)
	}
	return ""
}

func mediaWidthAttr(o CardOpts) string {
	if o.Horizontal && o.MediaWidth == MediaWidthCompact {
		return string(MediaWidthCompact)
	}
	return ""
}

// ---- FeatureGrid ---------------------------------------------------------------

// FeatureGridOpts parameterises FeatureGrid.
type FeatureGridOpts struct {
	kit.Common
	Label        kit.Text // names the list for screen readers
	Items        []CardOpts
	Columns      int               // 2 to 4 columns; as many as fit when 0
	Responsive   ResponsiveColumns // breakpoint counts; zero falls back to Columns
	Gap          Gap               // space between cards, except when Ruled
	Ruled        bool              // cells on hairline gaps inside one frame, like the stat strip
	HeadingLevel int               // heading level of the titles, 3 when unset
}

// ResponsiveColumns selects a grid column count at each breakpoint. Zero leaves
// that breakpoint to the component's existing Columns behavior.
type ResponsiveColumns struct {
	Base int // the narrow layout
	MD   int // from the medium breakpoint
	LG   int // from the large breakpoint
}

var (
	gridStyle = ds.Lazy{Build: func() css.Sheet {
		rules := []css.Rule{
			css.AttrSel(`[data-columns="2"]`, css.Decls("grid-template-columns: var(--fw-cols-two)")),
			css.AttrSel(`[data-columns="3"]`, css.Decls("grid-template-columns: var(--fw-cols-three)")),
			css.AttrSel(`[data-columns="4"]`, css.Decls("grid-template-columns: var(--fw-cols-stats)")),
			css.AttrSel(`[data-gap="none"]`, css.Decls("gap: 0")), css.AttrSel(`[data-gap="xs"]`, css.Decls("gap: var(--fw-space-xs)")),
			css.AttrSel(`[data-gap="sm"]`, css.Decls("gap: var(--fw-space-sm)")), css.AttrSel(`[data-gap="lg"]`, css.Decls("gap: var(--fw-space-lg)")),
			css.AttrSel(`[data-gap="xl"]`, css.Decls("gap: var(--fw-space-xl)")), css.AttrSel(`[data-gap="links"]`, css.Decls("gap: var(--fw-space-links)")),
			css.AttrSel(`[data-ruled="true"]`, css.Decls("gap: var(--fw-border-width); background: var(--fw-border); border: var(--fw-line-rule)")),
			css.Media(ds.BelowMD, css.AttrSel(`[data-columns]`, css.Decls("grid-template-columns: var(--fw-cols-one)"))),
		}
		rules = append(rules, featureGridResponsiveRules()...)
		return kit.SizedSheet(css.Decls("display: grid; grid-template-columns: var(--fw-cols-cards); gap: var(--fw-space-md); min-width: 0; margin: 0; padding: 0; list-style: none; font-size: var(--c-text); color: var(--fw-fg)"), rules...)
	}}
	featureGridCell = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; min-width: 0"), css.AttrSel(`[data-ruled="true"]`, css.Decls("background: var(--fw-bg)")))
	}}
)

func featureGridResponsiveRules() []css.Rule {
	cols := []string{"", "var(--fw-cols-one)", "var(--fw-cols-two)", "var(--fw-cols-three)", "var(--fw-cols-stats)"}
	base, md, lg := make([]css.Rule, 0, 4), make([]css.Rule, 0, 4), make([]css.Rule, 0, 4)
	for n := 1; n <= 4; n++ {
		base = append(base, css.AttrSel(`[data-cols-base="`+strconv.Itoa(n)+`"]`, css.Decls("grid-template-columns: "+cols[n])))
		md = append(md, css.AttrSel(`[data-cols-md="`+strconv.Itoa(n)+`"]`, css.Decls("grid-template-columns: "+cols[n])))
		lg = append(lg, css.AttrSel(`[data-cols-lg="`+strconv.Itoa(n)+`"]`, css.Decls("grid-template-columns: "+cols[n])))
	}
	base = append(base, css.Media(ds.AtMD, md...))
	return append(base, css.Media(ds.AtLG, lg...))
}

// FeatureGrid lays cards out in columns that fit the width, or in one framed
// ruled grid. It is a list, so a screen reader says how many there are.
func FeatureGrid(ctx context.Context, o FeatureGridOpts) h.Node {
	if ds.Dev {
		var p []string
		if len(o.Items) == 0 {
			p = append(p, "Items is empty")
		}
		if o.Columns < 0 || o.Columns == 1 || o.Columns > 4 {
			p = append(p, "Columns is 2 to 4, or 0 to fit the width")
		}
		for _, n := range []int{o.Responsive.Base, o.Responsive.MD, o.Responsive.LG} {
			if n < 0 || n > 4 {
				p = append(p, "Responsive column counts are 1 to 4, or 0 to use Columns")
				break
			}
		}
		p = append(p, unknownValue("Gap", o.Gap, GapMD, GapNone, GapXS, GapSM, GapLG, GapXL, GapLinks)...)
		warn("FeatureGrid", o.Common, p)
	}
	id := o.ElementID(ctx, "grid")
	items := box(ctx, o.Common, id, gridStyle.Sheet())
	items = append(items, h.Attr("data-ruled", strconv.FormatBool(o.Ruled)), h.Attr("data-responsive", strconv.FormatBool(o.Responsive != (ResponsiveColumns{}))))
	if o.Columns > 1 && o.Responsive == (ResponsiveColumns{}) {
		items = append(items, h.Attr("data-columns", strconv.Itoa(min(o.Columns, 4))))
	}
	items = append(items, h.Attr("data-gap", string(o.Gap)))
	if o.Responsive != (ResponsiveColumns{}) {
		counts := []struct {
			key   string
			count int
		}{{"base", o.Responsive.Base}, {"md", o.Responsive.MD}, {"lg", o.Responsive.LG}}
		if o.Columns > 1 {
			for i := range counts {
				if counts[i].count == 0 {
					counts[i].count = o.Columns
				}
			}
			if o.Responsive.Base == 0 {
				counts[0].count = 1
			}
		}
		for _, item := range counts {
			if item.count > 0 {
				items = append(items, h.Attr("data-cols-"+item.key, strconv.Itoa(min(item.count, 4))))
			}
		}
	}
	if !o.Label.Zero() && o.AriaLabel.Zero() {
		items = append(items, o.Label.Attr(ctx, "aria-label"))
	}
	for i, c := range o.Items {
		if c.HeadingLevel == 0 {
			c.HeadingLevel = o.HeadingLevel
		}
		if c.ID == "" {
			c.ID = id + "-" + strconv.Itoa(i)
		}
		c.Size, c.SizeFn = o.Size, o.SizeFn
		c.Attrs = append([]h.Item{h.Attr("data-ruled", strconv.FormatBool(o.Ruled))}, c.Attrs...)
		items = append(items, h.Li(featureGridCell.Sheet(), h.Attr("data-ruled", strconv.FormatBool(o.Ruled)), Card(ctx, c)))
	}
	return o.Themed(h.Ul(items...), true)
}

// ---- Callout -------------------------------------------------------------------

// CalloutOpts parameterises Callout.
type CalloutOpts struct {
	kit.Common
	Tone     Tone
	Title    kit.Text
	Text     kit.Text
	Icon     string         // replaces the tone's glyph with another, drawn as text, such as "✓"; not an IconName
	HideIcon bool           // omits the tone glyph and its space
	Variant  CalloutVariant // the accented surface, a tone tint or a quiet note
	Padding  *Padding       // overrides the variant's inset when set
	Body     func(context.Context) h.Node
	Actions  []Action        // buttons below the body
	OnAction func(id string) // reports the activated action ID
}

// CalloutVariant changes the visual emphasis of a Callout.
type CalloutVariant string

const (
	// CalloutAccent keeps the accented surface used by the original Callout.
	CalloutAccent CalloutVariant = ""
	// CalloutTint fills the Callout with its tone tint.
	CalloutTint CalloutVariant = "tint"
	// CalloutQuiet presents a note without a frame or accent edge.
	CalloutQuiet CalloutVariant = "quiet"
)

var (
	calloutStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: flex; gap: var(--fw-space-sm); min-width: 0; padding: var(--fw-space-sm) var(--fw-space-md); font-size: var(--c-text); color: var(--fw-fg); background: var(--fw-surface); border: var(--fw-line-subtle); border-inline-start: var(--fw-border-width-accent) solid var(--w-tone); border-radius: var(--fw-radius-sm); overflow-wrap: break-word"),
			append(toneRules(), css.AttrSel(`[data-variant="tint"]`, css.Decls("background: var(--w-tint)")), css.AttrSel(`[data-variant="quiet"]`, css.Decls("padding-inline: 0; background: transparent; border-color: transparent; border-inline-start: none")),
				css.AttrSel(`[data-pad="none"]`, css.Decls("padding: 0")), css.AttrSel(`[data-pad="sm"]`, css.Decls("padding: var(--fw-space-sm)")),
				css.AttrSel(`[data-pad="md"]`, css.Decls("padding: var(--fw-space-md)")), css.AttrSel(`[data-pad="lg"]`, css.Decls("padding: var(--fw-space-lg)")))...)
	}}
	calloutBody = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-2xs); min-width: 0; flex: 1"))
	}}
	calloutMark = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: none; font-weight: var(--fw-weight-bold); color: var(--w-solid)"))
	}}
)

// Callout is a note set into the page: a tone, a title and some words, with a
// heavy edge in the tone's colour. It does not interrupt; use Alert for state
// that changes and Banner for the top of a page.
func Callout(ctx context.Context, o CalloutOpts) h.Node {
	if ds.Dev {
		var p []string
		if o.Title.Zero() && o.Text.Zero() && o.Body == nil {
			p = append(p, "has no Title, Text or Body")
		}
		p = append(p, unknownValue("Variant", o.Variant, CalloutAccent, CalloutTint, CalloutQuiet)...)
		if o.Padding != nil {
			p = append(p, unknownValue("Padding", *o.Padding, PaddingMd, PaddingNone, PaddingSm, PaddingLg)...)
		}
		warn("Callout", o.Common, p)
	}
	id := o.ElementID(ctx, "callout")
	icon := o.Icon
	if icon == "" && !o.HideIcon {
		icon = o.Tone.glyph()
	}
	items := append(box(ctx, o.Common, id, calloutStyle.Sheet()), o.Tone.attr(), h.Role("note"), h.Attr("data-variant", string(o.Variant)))
	if o.Padding != nil {
		pad := string(*o.Padding)
		if pad == "" {
			pad = "md"
		}
		items = append(items, h.Attr("data-pad", pad))
	}
	if icon != "" {
		items = append(items, glyph(icon, calloutMark.Sheet()))
	}
	body := []h.Item{calloutBody.Sheet(), text(ctx, o.Title, "strong", ds.Strong), text(ctx, o.Text, "span", bodyStyle.Sheet()), content(ctx, o.Body), hint(ctx, o.Common, id)}
	if len(o.Actions) > 0 {
		body = append(body, h.Div(append([]h.Item{rowWrap.Sheet()}, actions(ctx, o.Actions, o.Common, nil, o.OnAction)...)...))
	}
	items = append(items, h.Div(body...))
	return o.Themed(h.Div(items...), true)
}

// ---- Banner --------------------------------------------------------------------

// BannerOpts parameterises Banner.
type BannerOpts struct {
	kit.Common
	Tone         Tone
	Text         kit.Text
	LinkLabel    kit.Text // a link after the text
	LinkHref     string
	Dismissible  bool
	Open         *rx.Signal[bool] // nil starts open
	Remember     string           // a storage key; once dismissed it stays dismissed
	Sticky       bool             // stays at the top while the page scrolls
	StickyOffset StickyOffset     // top, below the bar or below a wrapped bar
	Align        *Align           // logical start, center or end; nil keeps centered content
	WrapActions  bool             // allows message and actions to flow onto additional rows
	OnDismiss    func()
}

// StickyOffset is the navigation clearance used by a sticky Banner.
type StickyOffset string

const (
	// StickyTop sticks at the top edge of the viewport.
	StickyTop StickyOffset = ""
	// StickyBelowBar leaves room for the standard navigation bar.
	StickyBelowBar StickyOffset = "bar"
	// StickyBelowWrapped leaves room for the wrapped navigation bar.
	StickyBelowWrapped StickyOffset = "wrapped"
)

var bannerStyle = ds.Lazy{Build: func() css.Sheet {
	return kit.SizedSheet(css.Decls("display: flex; align-items: center; justify-content: center; gap: var(--fw-space-sm); min-width: 0; padding: var(--fw-space-xs) var(--fw-gutter-site); font-size: var(--c-text); color: var(--fw-fg); background: var(--w-tint); border-bottom: var(--fw-border-width) solid var(--w-tone); text-align: center; overflow-wrap: break-word"),
		append(toneRules(),
			css.AttrSel(`[data-sticky="true"]`, css.Decls("position: sticky; top: 0; z-index: var(--fw-z-sticky)")),
			css.AttrSel(`[data-offset="bar"]`, css.Decls("top: var(--fw-size-bar)")),
			css.AttrSel(`[data-offset="wrapped"]`, css.Decls("top: var(--fw-size-bar-wrapped)")),
			css.AttrSel(`[data-wrap-actions="true"]`, css.Decls("flex-wrap: wrap")),
			css.AttrSel(`[data-align="start"]`, css.Decls("justify-content: flex-start; text-align: start")),
			css.AttrSel(`[data-align="center"]`, css.Decls("justify-content: center; text-align: center")),
			css.AttrSel(`[data-align="end"]`, css.Decls("justify-content: flex-end; text-align: end")),
			css.Media(ds.Short, css.AttrSel(`[data-sticky="true"]`, css.Decls("position: static"))))...)
}}

// Banner is a full-width announcement at the top of a page, with an optional
// link, and a dismiss button that can be remembered across visits.
func Banner(ctx context.Context, o BannerOpts) h.Node {
	if ds.Dev {
		var p []string
		if o.Text.Zero() {
			p = append(p, "Text is empty")
		}
		if o.LinkHref != "" && o.LinkLabel.Zero() || o.LinkHref == "" && !o.LinkLabel.Zero() {
			p = append(p, "LinkLabel and LinkHref go together")
		}
		if o.Remember != "" && !o.Dismissible {
			p = append(p, "Remember needs Dismissible")
		}
		p = append(p, unknownValue("StickyOffset", o.StickyOffset, StickyTop, StickyBelowBar, StickyBelowWrapped)...)
		if o.Align != nil {
			p = append(p, unknownValue("Align", *o.Align, AlignStart, AlignCenter, AlignEnd)...)
		}
		warn("Banner", o.Common, p)
	}
	id := o.ElementID(ctx, "banner")
	open := signal(o.Open, true)
	var kept *storage.StoredSignal[bool]
	if o.Remember != "" {
		kept = storage.LocalSignal(ctx, o.Remember, false)
		if kept.Peek() {
			open.Set(false)
		}
	}
	dismiss := func() {
		open.Set(false)
		if kept != nil {
			kept.Set(true)
		}
		if o.OnDismiss != nil {
			o.OnDismiss()
		}
	}
	body := anim.If(open.Get, noticeMotion(o.Common), func(ctx context.Context) h.Node {
		items := append(box(ctx, o.Common, id, bannerStyle.Sheet()), o.Tone.attr(), h.Role("region"), h.Attr("data-sticky", strconv.FormatBool(o.Sticky)), h.Attr("data-offset", string(o.StickyOffset)), h.Attr("data-wrap-actions", strconv.FormatBool(o.WrapActions)))
		if o.Align != nil {
			align := string(*o.Align)
			if align == "" {
				align = "start"
			}
			items = append(items, h.Attr("data-align", align))
		}
		if o.AriaLabel.Zero() {
			items = append(items, kit.Msg("wg.announcement").Attr(ctx, "aria-label"))
		}
		items = append(items, h.Span(bannerText.Sheet(), o.Text.Node(ctx)))
		if o.LinkHref != "" {
			items = append(items, kit.Link(ctx, kit.LinkOpts{Common: kit.Common{Size: o.Size}, Label: o.LinkLabel, Href: o.LinkHref, Standalone: true}))
		}
		if o.Dismissible {
			items = append(items, kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Label: kit.Msg("wg.dismiss"), Variant: kit.Ghost, IconOnly: true, Icon: "×", OnClick: dismiss}))
		}
		return h.Div(items...)
	})
	return o.Themed(h.Div(body), true)
}

// ---- StatGrid ------------------------------------------------------------------

// StatItem is one cell of a StatGrid.
type StatItem struct {
	Label kit.Text
	Value kit.Text
	Unit  kit.Text
	Note  kit.Text        // a caption under the value that says what it counts
	Attrs []h.Item        // extra attributes of the cell, such as a test id
	Kind  kit.Text        // a line in the code face above the figure, such as the type of the thing measured
	Lamp  bool            // a lamp beside Kind that flashes each time Value changes
	Lit   rx.Getter[bool] // with Lamp: the lamp stays lit while this is true, instead of flashing
}

// StatGridOpts parameterises StatGrid.
type StatGridOpts struct {
	kit.Common
	Label         kit.Text // names the group for screen readers
	Items         []StatItem
	Columns       int         // 2 to 4; 4 when unset. Phones always use 2
	Strip         bool        // three equal cells and a wider last one, two columns under the strip width
	NarrowColumns bool        // uses one column on phones instead of two
	FigureSize    FigureSize  // token size for each value
	CellPadding   CellPadding // token spacing inside each cell
}

// FigureSize is the display scale used by StatGrid values.
type FigureSize string

const (
	// FigureSizeDefault uses the standard figure token.
	FigureSizeDefault FigureSize = ""
	// FigureSizeCompact uses the smaller display text token.
	FigureSizeCompact FigureSize = "compact"
	// FigureSizeLarge uses the larger display text token.
	FigureSizeLarge FigureSize = "large"
)

// CellPadding is the spacing preset used by StatGrid cells.
type CellPadding string

const (
	// CellPaddingDefault keeps the existing stat cell inset.
	CellPaddingDefault CellPadding = ""
	// CellPaddingCompact uses the compact spacing token.
	CellPaddingCompact CellPadding = "compact"
	// CellPaddingRoomy uses the larger spacing token.
	CellPaddingRoomy CellPadding = "roomy"
)

var (
	statsStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: grid; grid-template-columns: var(--fw-cols-stats); gap: var(--fw-border-width); margin: 0; padding: 0; min-width: 0; background: var(--fw-border); border: var(--fw-line-rule); font-size: var(--c-text); color: var(--fw-fg)"),
			css.AttrSel(`[data-columns="2"]`, css.Decls("grid-template-columns: var(--fw-cols-two)")),
			css.AttrSel(`[data-columns="3"]`, css.Decls("grid-template-columns: var(--fw-cols-three)")),
			css.AttrSel(`[data-strip="true"]`, css.Decls("grid-template-columns: var(--fw-cols-strip)")),
			css.Media(below("--fw-bp-strip"), css.AttrSel(`[data-strip="true"]`, css.Decls("grid-template-columns: var(--fw-cols-stats-narrow)"))),
			// Phones always get two columns, whether Columns is 2, 3 or left at 4. A strip
			// already drops to two columns below --fw-bp-strip, which is wider than a phone.
			css.Media(ds.BelowMD, append([]css.Rule{css.Decls("grid-template-columns: var(--fw-cols-stats-narrow)")},
				css.AttrSel(`[data-columns]`, css.Decls("grid-template-columns: var(--fw-cols-stats-narrow)")),
				css.AttrSel(`[data-narrow="true"]`, css.Decls("grid-template-columns: var(--fw-cols-one)")))...))
	}}
	statsCell = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column-reverse; justify-content: flex-end; gap: var(--fw-space-2xs); min-width: 0; margin: 0; padding: var(--fw-space-sm) var(--fw-space-md); background: var(--fw-bg)"),
			css.AttrSel(`[data-strip="true"]`, css.Decls("padding: var(--fw-pad-strip); gap: var(--fw-space-strip)")),
			css.AttrSel(`[data-cell-padding="compact"]`, css.Decls("padding: var(--fw-space-xs)")),
			css.AttrSel(`[data-cell-padding="roomy"]`, css.Decls("padding: var(--fw-space-lg)")))
	}}
	statsPair = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column-reverse; gap: inherit; margin: 0"))
	}}
	statsValue = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-family: var(--fw-font-display); font-size: var(--fw-text-figure); font-weight: var(--fw-weight-semibold); line-height: var(--fw-leading-snug); font-variant-numeric: tabular-nums; letter-spacing: var(--fw-tracking-numeric); overflow-wrap: anywhere"),
			css.AttrSel(`[data-figure-size="compact"]`, css.Decls("font-size: var(--fw-text-xl)")),
			css.AttrSel(`[data-figure-size="large"]`, css.Decls("font-size: var(--fw-text-2xl)")))
	}}
	statsNote = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: block; font-family: var(--fw-font-body); font-size: var(--fw-text-sm); font-weight: var(--fw-weight-regular); letter-spacing: normal; color: var(--fw-muted)"))
	}}
	statsLabel = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-size: var(--fw-text-sm); color: var(--fw-muted)"), css.AttrSel(`[data-strip="true"]`, css.Decls("font-size: var(--fw-text-md); color: var(--fw-fg-soft)")))
	}}
	statsHead = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; align-items: center; justify-content: space-between; gap: var(--fw-space-xs); font-family: var(--fw-font-code); font-size: var(--fw-text-xs); color: var(--fw-muted)"))
	}}
	statsLamp = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-block; flex: none; width: var(--fw-size-lamp); height: var(--fw-size-lamp); border-radius: 50%; background: var(--fw-signal); opacity: var(--fw-opacity-lamp); animation: var(--w-flash, none) var(--fw-duration-lamp) var(--fw-ease-out)"),
			css.AttrSel(`[data-flash="a"]`, css.Decls("--w-flash: fw-lamp-a")),
			css.AttrSel(`[data-flash="b"]`, css.Decls("--w-flash: fw-lamp-b")),
			css.AttrSel(`[data-lit="true"]`, css.Decls("opacity: 1")),
			motion(css.Transition("var(--fw-transition-opacity)")),
			ds.Calm())
	}}
)

// lamp is the lamp of a stat cell. It flashes when the value changes, by
// alternating between two identical keyframes so nothing is remounted, or stays
// lit while lit reports true.
func lamp(ctx context.Context, value kit.Text, lit rx.Getter[bool]) h.Node {
	if lit != nil {
		return h.Span(statsLamp.Sheet(), h.Aria("hidden", "true"), h.BindAttr("data-lit", func(t *rx.Track) string { return strconv.FormatBool(lit(t)) }))
	}
	get := value.Getter(ctx)
	prev, flash, first := "", "", true
	name := rx.NewMemo(ctx, func(t *rx.Track) string {
		v := get(t)
		if !first && v != prev {
			if flash == "a" {
				flash = "b"
			} else {
				flash = "a"
			}
		}
		first, prev = false, v
		return flash
	})
	return h.Span(statsLamp.Sheet(), h.Aria("hidden", "true"), h.BindAttr("data-flash", name.Get))
}

// StatGrid is the stat strip: figures in cells on hairline gaps inside one
// framed grid. The value reads under its label for assistive technology and
// stands above it on screen.
func StatGrid(ctx context.Context, o StatGridOpts) h.Node {
	if ds.Dev {
		var p []string
		if len(o.Items) == 0 {
			p = append(p, "Items is empty")
		}
		if o.Columns != 0 && (o.Columns < 2 || o.Columns > 4) {
			p = append(p, "Columns is 2 to 4")
		}
		p = append(p, unknownValue("FigureSize", o.FigureSize, FigureSizeDefault, FigureSizeCompact, FigureSizeLarge)...)
		p = append(p, unknownValue("CellPadding", o.CellPadding, CellPaddingDefault, CellPaddingCompact, CellPaddingRoomy)...)
		warn("StatGrid", o.Common, p)
	}
	id := o.ElementID(ctx, "stats")
	items := box(ctx, o.Common, id, statsStyle.Sheet())
	if o.Columns >= 2 && o.Columns <= 3 {
		items = append(items, h.Attr("data-columns", strconv.Itoa(o.Columns)))
	}
	items = append(items, h.Role("group"), h.Attr("data-strip", strconv.FormatBool(o.Strip)), h.Attr("data-narrow", strconv.FormatBool(o.NarrowColumns)))
	if !o.Label.Zero() && o.AriaLabel.Zero() {
		items = append(items, o.Label.Attr(ctx, "aria-label"))
	}
	for _, it := range o.Items {
		value := []h.Item{statsValue.Sheet(), h.Attr("data-figure-size", string(o.FigureSize)), it.Value.Node(ctx)}
		if !it.Unit.Zero() {
			value = append(value, h.T(" "), h.Span(statUnit.Sheet(), it.Unit.Node(ctx)))
		}
		if !it.Note.Zero() {
			value = append(value, h.Span(statsNote.Sheet(), it.Note.Node(ctx)))
		}
		strip := h.Attr("data-strip", strconv.FormatBool(o.Strip))
		cell := append([]h.Item{statsCell.Sheet(), strip, h.Attr("data-cell-padding", string(o.CellPadding))}, it.Attrs...)
		cell = append(cell, h.Dl(statsPair.Sheet(), h.Dt(statsLabel.Sheet(), strip, it.Label.Node(ctx)), h.Dd(value...)))
		if !it.Kind.Zero() || it.Lamp {
			head := []h.Item{statsHead.Sheet(), h.Span(it.Kind.Node(ctx))}
			if it.Lamp {
				head = append(head, lamp(ctx, it.Value, it.Lit))
			}
			cell = append(cell, h.Div(head...))
		}
		items = append(items, h.Div(cell...))
	}
	return o.Themed(h.Div(items...), true)
}
