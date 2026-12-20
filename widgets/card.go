package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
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
	Icon          string
	HeadingLevel  int                          // heading level of the title, 3 when unset
	Media         func(context.Context) h.Node // a picture or figure above the text
	Body          func(context.Context) h.Node
	Actions       []Action
	HeaderActions []Action // buttons at the far end of the title row, such as Add
	Href          string   // the whole card links here
	Tone          Tone     // a coloured edge
	Flat          bool     // no box, only the content
	Horizontal    bool     // the media beside the text instead of above
	OnAction      func(id string)
}

var (
	cardStyle = ds.Lazy{Build: func() css.Sheet {
		return sized("position: relative; display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0; box-sizing: border-box; padding: var(--fw-space-md); font-size: var(--c-text); color: var(--fw-fg); background: var(--fw-surface); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md); overflow-wrap: break-word",
			append(toneRules(),
				motion(css.Transition("var(--fw-transition-fill)")),
				ds.Attr(`[data-flat="true"]`, "padding: 0; background: transparent; border: none"),
				ds.Attr(`[data-ruled="true"]`, "border: none; border-radius: 0; background: transparent"),
				ds.Attr(`[data-edge="true"]`, "border-inline-start: var(--fw-border-width-accent) solid var(--w-tone)"),
				ds.Attr(`[data-link="true"]`, "cursor: pointer"),
				css.AttrSel(`[data-link="true"]`, pointerHover("border-color: var(--fw-border-strong)")),
				ds.Attr(`[data-horizontal="true"]`, "flex-direction: row; align-items: flex-start; flex-wrap: wrap"),
				css.FocusWithin(ds.Decl("border-color: var(--fw-focus)")...))...)
	}}
	cardMedia = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("min-width: 0; overflow: hidden; border-radius: var(--fw-radius-sm)", ds.Attr(`[data-horizontal="true"]`, "flex: 0 1 var(--fw-size-col-card)"))
	}}
	cardMain = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex: 1 1 auto; flex-direction: column; gap: var(--fw-space-xs); min-width: 0", ds.Attr(`[data-horizontal="true"]`, "flex-basis: var(--fw-size-col-card)"))
	}}
	cardKick  = ds.Lazy{Build: func() css.Sheet { return ds.SX("margin: 0; font-size: var(--fw-text-sm); color: var(--fw-muted)") }}
	cardTitle = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("margin: 0; font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); font-size: var(--fw-text-xl); line-height: var(--fw-leading-tight)")
	}}
	cardLink = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("color: inherit; text-decoration: none; border-radius: var(--fw-radius-sm)", ds.FocusRing,
			css.After(ds.Decl("content: ''; position: absolute; inset: 0")...))
	}}
	cardHead = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; align-items: center; justify-content: space-between; gap: var(--fw-space-sm); min-width: 0")
	}}
	cardFoot = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("position: relative; z-index: var(--fw-z-raised); display: flex; flex-wrap: wrap; gap: var(--fw-space-xs); flex: 1; align-items: flex-end; padding-top: var(--fw-space-xs)")
	}}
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
		if o.Href != "" && len(o.Actions) > 0 {
			p = append(p, "Actions sit above the link and still work, but a card with a link and buttons is hard to use; pick one")
		}
		warn("Card", o.Common, p)
	}
	id := o.ElementID(ctx, "card")
	items := box(ctx, o.Common, id, cardStyle.Sheet())
	items = append(items, h.Attr("data-flat", strconv.FormatBool(o.Flat)), h.Attr("data-horizontal", strconv.FormatBool(o.Horizontal)), h.Attr("data-link", strconv.FormatBool(o.Href != "")))
	if o.Tone != ToneNeutral {
		items = append(items, o.Tone.attr(), h.Attr("data-edge", "true"))
	}
	if !o.Title.Zero() && o.AriaLabel.Zero() {
		items = append(items, h.Role("group"), h.Aria("labelledby", id+"-title"))
	}
	if o.Media != nil {
		items = append(items, h.Div(cardMedia.Sheet(), h.Attr("data-horizontal", strconv.FormatBool(o.Horizontal)), o.Media(ctx)))
	}
	title := o.Title.Node(ctx)
	if o.Href != "" {
		title = h.A(cardLink.Sheet(), h.Href(o.Href), title)
	}
	main := []h.Item{cardMain.Sheet(), h.Attr("data-horizontal", strconv.FormatBool(o.Horizontal)), text(ctx, o.Eyebrow, "p", cardKick.Sheet())}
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

// ---- FeatureGrid ---------------------------------------------------------------

// FeatureGridOpts parameterises FeatureGrid.
type FeatureGridOpts struct {
	kit.Common
	Label        kit.Text // names the list for screen readers
	Items        []CardOpts
	Columns      int  // 2 to 4 columns; as many as fit when 0
	Ruled        bool // cells on hairline gaps inside one frame, like the stat strip
	HeadingLevel int  // heading level of the titles, 3 when unset
}

var (
	gridStyle = ds.Lazy{Build: func() css.Sheet {
		return sized("display: grid; grid-template-columns: var(--fw-cols-cards); gap: var(--fw-space-md); min-width: 0; margin: 0; padding: 0; list-style: none; font-size: var(--c-text); color: var(--fw-fg)",
			ds.Attr(`[data-columns="2"]`, "grid-template-columns: var(--fw-cols-two)"),
			ds.Attr(`[data-columns="3"]`, "grid-template-columns: var(--fw-cols-three)"),
			ds.Attr(`[data-columns="4"]`, "grid-template-columns: var(--fw-cols-stats)"),
			ds.Attr(`[data-ruled="true"]`, "gap: var(--fw-border-width); background: var(--fw-border); border: var(--fw-line-rule)"),
			css.Media(ds.BelowMD, css.AttrSel(`[data-columns]`, ds.Decl("grid-template-columns: var(--fw-cols-one)")...)))
	}}
	featureGridCell = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: grid; min-width: 0", ds.Attr(`[data-ruled="true"]`, "background: var(--fw-bg)"))
	}}
)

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
		warn("FeatureGrid", o.Common, p)
	}
	id := o.ElementID(ctx, "grid")
	items := box(ctx, o.Common, id, gridStyle.Sheet())
	items = append(items, h.Attr("data-ruled", strconv.FormatBool(o.Ruled)))
	if o.Columns > 1 {
		items = append(items, h.Attr("data-columns", strconv.Itoa(min(o.Columns, 4))))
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
	Tone  Tone
	Title kit.Text
	Text  kit.Text
	Icon  string // replaces the tone's glyph
	Body  func(context.Context) h.Node
}

var (
	calloutStyle = ds.Lazy{Build: func() css.Sheet {
		return sized("display: flex; gap: var(--fw-space-sm); min-width: 0; padding: var(--fw-space-sm) var(--fw-space-md); font-size: var(--c-text); color: var(--fw-fg); background: var(--fw-surface); border: var(--fw-line-subtle); border-inline-start: var(--fw-border-width-accent) solid var(--w-tone); border-radius: var(--fw-radius-sm); overflow-wrap: break-word", toneRules()...)
	}}
	calloutBody = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex-direction: column; gap: var(--fw-space-2xs); min-width: 0; flex: 1")
	}}
	calloutMark = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("flex: none; font-weight: var(--fw-weight-bold); color: var(--w-solid)")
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
		warn("Callout", o.Common, p)
	}
	id := o.ElementID(ctx, "callout")
	icon := o.Icon
	if icon == "" {
		icon = o.Tone.glyph()
	}
	items := append(box(ctx, o.Common, id, calloutStyle.Sheet()), o.Tone.attr(), h.Role("note"), glyph(icon, calloutMark.Sheet()),
		h.Div(calloutBody.Sheet(), text(ctx, o.Title, "strong", ds.Strong), text(ctx, o.Text, "span", bodyStyle.Sheet()), content(ctx, o.Body), hint(ctx, o.Common, id)))
	return o.Themed(h.Div(items...), true)
}

// ---- Banner --------------------------------------------------------------------

// BannerOpts parameterises Banner.
type BannerOpts struct {
	kit.Common
	Tone        Tone
	Text        kit.Text
	LinkLabel   kit.Text // a link after the text
	LinkHref    string
	Dismissible bool
	Open        *rx.Signal[bool] // nil starts open
	Remember    string           // a storage key; once dismissed it stays dismissed
	Sticky      bool             // stays at the top while the page scrolls
	OnDismiss   func()
}

var bannerStyle = ds.Lazy{Build: func() css.Sheet {
	return sized("display: flex; align-items: center; justify-content: center; gap: var(--fw-space-sm); min-width: 0; padding: var(--fw-space-xs) var(--fw-gutter-site); font-size: var(--c-text); color: var(--fw-fg); background: var(--w-tint); border-bottom: var(--fw-border-width) solid var(--w-tone); text-align: center; overflow-wrap: break-word",
		append(toneRules(), ds.Attr(`[data-sticky="true"]`, "position: sticky; top: 0; z-index: var(--fw-z-sticky)"))...)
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
		warn("Banner", o.Common, p)
	}
	id := o.ElementID(ctx, "banner")
	open := signal(o.Open, true)
	if o.Remember != "" {
		kept := storage.LocalSignal(ctx, o.Remember, false)
		if kept.Peek() {
			open.Set(false)
		}
	}
	dismiss := func() {
		open.Set(false)
		if o.Remember != "" {
			storage.LocalSignal(ctx, o.Remember, false).Set(true)
		}
		if o.OnDismiss != nil {
			o.OnDismiss()
		}
	}
	body := anim.If(open.Get, anim.Fade(anim.WithDuration(ds.Duration("--fw-duration-base"))), func(ctx context.Context) h.Node {
		items := append(box(ctx, o.Common, id, bannerStyle.Sheet()), o.Tone.attr(), h.Role("region"), h.Attr("data-sticky", strconv.FormatBool(o.Sticky)))
		if o.AriaLabel.Zero() {
			items = append(items, kit.Msg("wg.announcement").Attr(ctx, "aria-label"))
		}
		items = append(items, o.Text.Node(ctx))
		if o.LinkHref != "" {
			items = append(items, kit.Link(ctx, kit.LinkOpts{Common: kit.Common{Size: o.Size}, Label: o.LinkLabel, Href: o.LinkHref}))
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
	Label   kit.Text // names the group for screen readers
	Items   []StatItem
	Columns int  // 2 to 4; 4 when unset. Phones always use 2
	Strip   bool // three equal cells and a wider last one, two columns under the strip width
}

var (
	statsStyle = ds.Lazy{Build: func() css.Sheet {
		return sized("display: grid; grid-template-columns: var(--fw-cols-stats); gap: var(--fw-border-width); margin: 0; padding: 0; min-width: 0; background: var(--fw-border); border: var(--fw-line-rule); font-size: var(--c-text); color: var(--fw-fg)",
			ds.Attr(`[data-columns="2"]`, "grid-template-columns: var(--fw-cols-two)"),
			ds.Attr(`[data-columns="3"]`, "grid-template-columns: var(--fw-cols-three)"),
			ds.Attr(`[data-strip="true"]`, "grid-template-columns: var(--fw-cols-strip)"),
			css.Media(below("--fw-bp-strip"), css.AttrSel(`[data-strip="true"]`, ds.Decl("grid-template-columns: var(--fw-cols-stats-narrow)")...)),
			// Phones always get two columns, whether Columns is 2, 3 or left at 4. A strip
			// already drops to two columns below --fw-bp-strip, which is wider than a phone.
			css.Media(ds.BelowMD, append(ds.Decl("grid-template-columns: var(--fw-cols-stats-narrow)"),
				css.AttrSel(`[data-columns]`, ds.Decl("grid-template-columns: var(--fw-cols-stats-narrow)")...))...))
	}}
	statsCell = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex-direction: column-reverse; justify-content: flex-end; gap: var(--fw-space-2xs); min-width: 0; margin: 0; padding: var(--fw-space-sm) var(--fw-space-md); background: var(--fw-bg)",
			ds.Attr(`[data-strip="true"]`, "padding: var(--fw-pad-strip); gap: var(--fw-space-strip)"))
	}}
	statsPair = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex-direction: column-reverse; gap: inherit; margin: 0")
	}}
	statsValue = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("margin: 0; font-family: var(--fw-font-display); font-size: var(--fw-text-figure); font-weight: var(--fw-weight-semibold); line-height: var(--fw-leading-snug); font-variant-numeric: tabular-nums; letter-spacing: var(--fw-tracking-numeric); overflow-wrap: anywhere")
	}}
	statsNote = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: block; font-family: var(--fw-font-body); font-size: var(--fw-text-sm); font-weight: var(--fw-weight-regular); letter-spacing: normal; color: var(--fw-muted)")
	}}
	statsLabel = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("font-size: var(--fw-text-sm); color: var(--fw-muted)", ds.Attr(`[data-strip="true"]`, "font-size: var(--fw-text-md); color: var(--fw-fg-soft)"))
	}}
	statsHead = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; align-items: center; justify-content: space-between; gap: var(--fw-space-xs); font-family: var(--fw-font-code); font-size: var(--fw-text-xs); color: var(--fw-muted)")
	}}
	statsLamp = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: inline-block; flex: none; width: var(--fw-size-lamp); height: var(--fw-size-lamp); border-radius: 50%; background: var(--fw-red); opacity: var(--fw-opacity-lamp); animation: var(--w-flash, none) var(--fw-duration-lamp) var(--fw-ease-out)",
			ds.Attr(`[data-flash="a"]`, "--w-flash: fw-lamp-a"),
			ds.Attr(`[data-flash="b"]`, "--w-flash: fw-lamp-b"),
			ds.Attr(`[data-lit="true"]`, "opacity: 1"),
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
		warn("StatGrid", o.Common, p)
	}
	id := o.ElementID(ctx, "stats")
	items := box(ctx, o.Common, id, statsStyle.Sheet())
	if o.Columns >= 2 && o.Columns <= 3 {
		items = append(items, h.Attr("data-columns", strconv.Itoa(o.Columns)))
	}
	items = append(items, h.Role("group"), h.Attr("data-strip", strconv.FormatBool(o.Strip)))
	if !o.Label.Zero() && o.AriaLabel.Zero() {
		items = append(items, o.Label.Attr(ctx, "aria-label"))
	}
	for _, it := range o.Items {
		value := []h.Item{statsValue.Sheet(), it.Value.Node(ctx)}
		if !it.Unit.Zero() {
			value = append(value, h.T(" "), h.Span(statUnit.Sheet(), it.Unit.Node(ctx)))
		}
		if !it.Note.Zero() {
			value = append(value, h.Span(statsNote.Sheet(), it.Note.Node(ctx)))
		}
		strip := h.Attr("data-strip", strconv.FormatBool(o.Strip))
		cell := append([]h.Item{statsCell.Sheet(), strip}, it.Attrs...)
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
