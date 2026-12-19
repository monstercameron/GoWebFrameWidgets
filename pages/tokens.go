package pages

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"gowebframewidgets/ds"
	"gowebframewidgets/kit"
)

type tokenGroup struct {
	Title, Note string
	Items       []ds.Token
}

// colorGroups sorts the themed tokens into the groups designers look for.
func colorGroups() []tokenGroup {
	groups := []tokenGroup{
		{Title: "Surfaces", Note: "Backgrounds, panels and rules."},
		{Title: "Ink", Note: "Text colours, strongest to quietest."},
		{Title: "Accents", Note: "Signal red, blued steel and status hues."},
		{Title: "Tints", Note: "Translucent fills for badges and hover states."},
		{Title: "Top bar", Note: "The fixed instrument strip across the top; it keeps its own ink in every mode."},
	}
	for _, t := range ds.Themed() {
		n := strings.TrimPrefix(t.Name, "--fw-")
		switch {
		case strings.HasPrefix(n, "shadow"):
			continue
		case strings.HasPrefix(n, "bar-"):
			groups[4].Items = append(groups[4].Items, t)
		case strings.HasSuffix(n, "tint") || n == "subtle-hover":
			groups[3].Items = append(groups[3].Items, t)
		case n == "fg" || n == "fg-soft" || n == "muted":
			groups[1].Items = append(groups[1].Items, t)
		case strings.HasPrefix(n, "bg") || strings.HasPrefix(n, "surface") || strings.HasPrefix(n, "code") || strings.HasPrefix(n, "border") || n == "steel" || n == "dial-face":
			groups[0].Items = append(groups[0].Items, t)
		default:
			groups[2].Items = append(groups[2].Items, t)
		}
	}
	return groups
}

var (
	tokPage     = ds.SX("gap: calc(var(--fw-space-lg) * 1.6)", ds.Page())
	tokTitle    = ds.SX("margin: 0; font-family: var(--fw-font-display); font-size: clamp(2rem, 5vw, 3.25rem); font-weight: var(--fw-weight-semibold); line-height: 1.05")
	tokLead     = ds.SX("margin: var(--fw-space-xs) 0 0; max-width: 62ch; color: var(--fw-fg-soft); line-height: var(--fw-leading-normal)")
	tokSection  = ds.SX("display: flex; flex-direction: column; gap: var(--fw-space-md)")
	tokSecHead  = ds.SX("display: flex; flex-wrap: wrap; align-items: baseline; gap: var(--fw-space-2xs) var(--fw-space-md); padding-bottom: var(--fw-space-xs); border-bottom: var(--fw-border-width) solid var(--fw-fg)")
	tokSecTitle = ds.SX("margin: 0; font-family: var(--fw-font-display); font-size: var(--fw-text-2xl); font-weight: var(--fw-weight-semibold)")
	tokGrid     = ds.SX("display: grid; grid-template-columns: repeat(auto-fill, minmax(min(230px, 100%), 1fr)); gap: var(--fw-space-sm)")
	tokCard     = ds.SX("display: flex; flex-direction: column; background: var(--fw-surface); border: var(--fw-border-width) solid var(--fw-border); border-radius: var(--fw-radius-md); overflow: hidden")
	tokSwatch   = ds.SX("display: grid; grid-template-columns: repeat(3, 1fr); height: calc(var(--fw-control-icon) * 1.75); border-bottom: var(--fw-border-width) solid var(--fw-border)")
	tokBody     = ds.SX("display: flex; flex-direction: column; gap: var(--fw-space-2xs); padding: var(--fw-space-sm) var(--fw-space-sm) var(--fw-space-xs)")
	tokName     = ds.SX("font-family: var(--fw-font-code); font-size: var(--fw-text-sm); font-weight: var(--fw-weight-semibold); word-break: break-all")
	tokValues   = ds.SX("display: flex; flex-direction: column; padding: 0 var(--fw-space-xs) var(--fw-space-sm)")
	tokCopy     = ds.SX("flex: 1; min-width: 0; padding: var(--fw-space-2xs) var(--fw-space-xs); font-family: var(--fw-font-code); font-size: var(--fw-text-xs); text-align: start; background: transparent; color: var(--fw-fg-soft); border: var(--fw-border-width) solid transparent; border-radius: var(--fw-radius-sm); cursor: pointer; overflow: hidden; text-overflow: ellipsis; white-space: nowrap",
		ds.Hover("background: var(--fw-subtle-hover); border-color: var(--fw-border)"), ds.FocusRing)
	tokMainCopy = ds.SX("display: block; width: 100%; padding: 0; background: none; border: none; text-align: start; font: inherit; color: inherit; cursor: pointer", ds.FocusRing)
	tokSample   = ds.SX("margin: 0; font-size: var(--fw-text-2xl); line-height: var(--fw-leading-tight)")
	tokRow      = ds.SX("display: grid; grid-template-columns: minmax(7rem, 10rem) minmax(0, 1fr) auto; gap: var(--fw-space-xs) var(--fw-space-md); align-items: center; padding: var(--fw-space-sm) 0; border-bottom: var(--fw-border-width) solid var(--fw-border)", css.Media(ds.BelowMD, ds.Decl("grid-template-columns: minmax(0, 1fr)")...))
	tokBar      = ds.SX("height: var(--fw-space-md); background: var(--fw-fg); border-radius: var(--fw-radius-sm); min-width: var(--fw-space-2xs); max-width: 100%")
	tokBox      = ds.SX("width: calc(var(--fw-control-icon) * 2.25); height: var(--fw-control-icon); background: var(--fw-surface-elev); border: var(--fw-border-width) solid var(--fw-border-strong)")
	tokUse      = ds.SX("display: flex; flex-wrap: wrap; gap: var(--fw-space-xs)")
	copyToast   = ds.SX("position: fixed; inset-inline-start: 50%; bottom: var(--fw-space-lg); transform: translateX(-50%); z-index: var(--fw-z-toast); padding: var(--fw-space-sm) var(--fw-space-md); background: var(--fw-fg); color: var(--fw-bg); border-radius: var(--fw-radius-md); font-size: var(--fw-text-md); font-family: var(--fw-font-code); box-shadow: var(--fw-shadow-float); max-width: calc(100vw - var(--fw-space-lg) * 2)")
)

// TokensPage lists every design token with click-to-copy.
func TokensPage(ctx context.Context, rc *router.Context) h.Node {
	copied := rx.New("")
	var cancel func()
	copy := func(text string) {
		ds.Copy(text, func(ok bool) {
			if ok {
				copied.Set("Copied " + text)
			} else {
				copied.Set("Copy blocked by the browser: " + text)
			}
			if cancel != nil {
				cancel()
			}
			cancel = rx.After(ctx, 1800*time.Millisecond, func() { copied.Set("") })
		})
	}
	useBtn := func(label, text string) h.Node {
		return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: kit.SizeSm, AriaLabel: kit.Lit("Copy " + text)}, Label: kit.Lit(label), Variant: kit.Secondary, OnClick: func() { copy(text) }})
	}
	copyBtn := func(cls h.Item, label, text string, extra ...h.Item) h.Node {
		return h.Button(append([]h.Item{cls, h.Type("button"), h.Attr("title", "Copy "+text), h.Aria("label", "Copy "+text), h.Click(func() { copy(text) }), h.T(label)}, extra...)...)
	}

	section := func(title, note string, body ...h.Item) h.Node {
		return h.Section(append([]h.Item{tokSection, h.Div(tokSecHead, el("h2", tokSecTitle, title), el("p", ds.Muted, note))}, body...)...)
	}

	var colorSecs []h.Item
	for _, g := range colorGroups() {
		cards := []h.Item{tokGrid}
		for _, t := range g.Items {
			bg := ds.SX("background: " + t.Var())
			cards = append(cards, h.Div(tokCard,
				h.Div(tokSwatch, h.Div(bg, h.Attr("data-theme", "light")), h.Div(bg, h.Attr("data-theme", "dark")), h.Div(bg, h.Attr("data-theme", "contrast"))),
				h.Div(tokBody, copyBtn(tokMainCopy, "", t.Var(), el("span", tokName, t.Name))),
				h.Div(tokValues,
					copyBtn(tokCopy, "light "+t.Light, t.Light),
					copyBtn(tokCopy, "dark "+t.Dark, t.Dark),
					copyBtn(tokCopy, "contrast "+t.Contrast, t.Contrast))))
		}
		colorSecs = append(colorSecs, section(g.Title, g.Note, h.Div(cards...)))
	}

	fonts := []h.Item{}
	for _, t := range ds.WithPrefix(ds.Fixed(), "--fw-font") {
		sample := ds.SX("font-family: " + t.Var())
		fonts = append(fonts, h.Div(tokRow,
			el("span", tokName, t.Name),
			h.P(tokSample, sample, h.T("Sphinx of black quartz, judge my vow 0123456789")),
			useBtn("copy var", t.Var())))
	}

	space := []h.Item{}
	for _, t := range ds.WithPrefix(ds.Fixed(), "--fw-space") {
		bar := ds.SX("width: " + t.Var())
		space = append(space, h.Div(tokRow,
			h.Div(ds.ColTight, el("span", tokName, t.Name), el("span", ds.Muted, t.Light)),
			h.Div(tokBar, bar),
			h.Div(tokUse,
				useBtn("padding", "padding: "+t.Var()+";"),
				useBtn("margin", "margin: "+t.Var()+";"),
				useBtn("gap", "gap: "+t.Var()+";"),
				useBtn("var", t.Var()))))
	}

	radii := []h.Item{}
	for _, t := range ds.WithPrefix(ds.Fixed(), "--fw-radius") {
		box := ds.SX("border-radius: " + t.Var())
		radii = append(radii, h.Div(tokRow,
			h.Div(ds.ColTight, el("span", tokName, t.Name), el("span", ds.Muted, t.Light)),
			h.Div(tokBox, box),
			h.Div(tokUse, useBtn("radius", "border-radius: "+t.Var()+";"), useBtn("var", t.Var()))))
	}

	shadows := []h.Item{}
	shadowNotes := map[string]string{
		"--fw-shadow-sm": "resting buttons and controls", "--fw-shadow-md": "raised or hovered", "--fw-shadow-inset": "pressed",
		"--fw-shadow-float": "floating layers: dialogs, menus, toasts", "--fw-shadow-glow": "soft accent halo",
	}
	shadowSet := append(append([]ds.Token{}, ds.WithPrefix(ds.Themed(), "--fw-shadow")...), ds.WithPrefix(ds.Fixed(), "--fw-shadow")...)
	for _, t := range shadowSet {
		box := ds.SX("box-shadow: " + t.Var())
		shadows = append(shadows, h.Div(tokRow,
			h.Div(ds.ColTight, el("span", tokName, t.Name), el("span", ds.Muted, shadowNotes[t.Name])),
			h.Div(tokBox, box),
			h.Div(tokUse, useBtn("box-shadow", "box-shadow: "+t.Var()+";"), useBtn("var", t.Var()))))
	}

	// valueRows lists tokens that are plain values: name, value and a copy button.
	valueRows := func(prefixes []string, preview func(t ds.Token) h.Node) h.Node {
		var rows []h.Item
		for _, p := range prefixes {
			for _, t := range ds.WithPrefix(ds.Fixed(), p) {
				cells := []h.Item{tokRow, h.Div(ds.ColTight, el("span", tokName, t.Name), el("span", ds.Muted, t.Light))}
				if preview != nil {
					cells = append(cells, preview(t))
				} else {
					cells = append(cells, h.Span())
				}
				cells = append(cells, h.Div(tokUse, useBtn("var", t.Var()), useBtn("value", t.Light)))
				rows = append(rows, h.Div(cells...))
			}
		}
		return h.Div(rows...)
	}
	textPrev := func(t ds.Token) h.Node {
		return h.P(tokSample, ds.SX("font-size: "+t.Var()), h.T("Sphinx of black quartz"))
	}
	weightPrev := func(t ds.Token) h.Node {
		return h.P(tokSample, ds.SX("font-weight: "+t.Var()), h.T("Gauge and dial"))
	}
	barPrev := func(t ds.Token) h.Node { return h.Div(tokBar, ds.SX("width: "+t.Var())) }
	borderPrev := func(t ds.Token) h.Node {
		return h.Div(tokBox, ds.SX("border: "+t.Var()+" solid var(--fw-fg); background: var(--fw-surface-elev)"))
	}
	linePrev := func(t ds.Token) h.Node {
		return h.Div(tokBlank, ds.SX("border: "+t.Var()))
	}
	padPrev := func(t ds.Token) h.Node {
		return h.Div(ds.SX("display: inline-block; padding: "+t.Var()+"; background: var(--fw-accent-tint)"),
			h.Div(ds.SX("width: var(--fw-space-md); height: var(--fw-space-md); background: var(--fw-fg)")))
	}
	play := rx.New(false)
	replay := rx.New(0)
	playBtn := kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "tok-play", Size: kit.SizeSm}, Variant: kit.Secondary, Label: kit.Lit("Play"),
		OnClick: func() { play.Update(func(v bool) bool { return !v }) }})
	replayBtn := kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "tok-replay", Size: kit.SizeSm}, Variant: kit.Secondary, Label: kit.Lit("Replay"),
		OnClick: func() { replay.Update(func(v int) int { return v + 1 }) }})
	onAttr := h.BindAttr("data-on", func(t *rx.Track) string { return strconv.FormatBool(play.Get(t)) })
	durationPrev := func(t ds.Token) h.Node {
		return h.Div(dotTrack, h.Div(dotStyle, ds.SX("transition: inset-inline-start "+t.Var()+" var(--fw-ease)"), onAttr))
	}
	easePrev := func(t ds.Token) h.Node {
		return h.Div(dotTrack, h.Div(dotStyle, ds.SX("transition: inset-inline-start var(--fw-duration-long) "+t.Var()), onAttr))
	}
	animPrev := func(t ds.Token) h.Node {
		return h.ForSlice(func(tr *rx.Track) []int { return []int{replay.Get(tr)} }, func(n int) int { return n }, func(a, b int) bool { return a == b },
			func(context.Context, rx.Read[int], rx.Read[int]) h.Node {
				return h.Div(animBox, ds.SX("animation: "+t.Var()))
			})
	}
	otherSecs := []h.Item{
		section("Type scale", "Font sizes from caption to display. Pair with the weights and line heights below.", valueRows([]string{"--fw-text-"}, textPrev)),
		section("Weight and leading", "Four weights and two line heights.", valueRows([]string{"--fw-weight-"}, weightPrev), valueRows([]string{"--fw-leading-"}, nil)),
		section("Control sizing", "Padding, icon button, checkbox and switch dimensions at small, medium and large.", valueRows([]string{"--fw-control-", "--fw-check-", "--fw-switch-"}, barPrev)),
		section("Borders, focus and state", "Rule widths, the focus ring, the disabled opacity and hover filters.", valueRows([]string{"--fw-border-width"}, borderPrev), valueRows([]string{"--fw-focus-", "--fw-opacity-", "--fw-filter-"}, nil)),
		section("Border styles", "Complete borders, ready to drop into a border declaration: width, style and colour in one token.", valueRows([]string{"--fw-line-"}, linePrev)),
		section("Padding", "Control padding for small, medium and large, and inset padding for panels.", valueRows([]string{"--fw-pad-"}, padPrev)),
		section("Durations", "How long a change takes, from instant to the spinner loop. Play moves a dot using each duration.", playBtn, valueRows([]string{"--fw-duration-"}, durationPrev)),
		section("Easing", "The curves. Out settles softly, spring overshoots slightly, in-out is symmetric. Play moves a dot along each curve.", playBtn, valueRows([]string{"--fw-ease"}, easePrev)),
		section("Transitions", "Ready-made transition lists: the control uses transition-control, inputs use transition-focus, the switch uses transition-slide.", valueRows([]string{"--fw-transition-"}, nil)),
		section("Animations", "Entrance and loop animations as one-token shorthands. Replay runs them again. Reduced motion turns the entrances off.", replayBtn, valueRows([]string{"--fw-anim-"}, animPrev)),
		section("Motion distances and scales", "How far things move and how much they grow or shrink, plus the stagger delays.", valueRows([]string{"--fw-motion-", "--fw-scale-", "--fw-delay-"}, nil)), section("Layers", "Stacking order for the sticky bar, overlays and toasts.", valueRows([]string{"--fw-z-"}, nil)),
	}
	body := append([]h.Item{}, colorSecs...)
	body = append(body,
		section("Typography", "Font stacks. The display face sets headings; the body face sets everything else.", h.Div(fonts...)),
		section("Spacing", "One scale for padding, margin and gap. Copy a ready-made declaration.", h.Div(space...)),
		section("Radius", "Corners stay tight; the whole set sits between 3 and 4 pixels, plus a full pill.", h.Div(radii...)),
		section("Shadow", "Four elevations plus an accent glow. Small rests, medium raises, inset presses and float lifts overlays. The contrast mode swaps them for hard outlines.", h.Div(shadows...)))
	body = append(body, otherSecs...)

	return h.Div(
		h.Main(append([]h.Item{tokPage,
			h.Div(el("h1", tokTitle, "Design tokens"),
				el("p", tokLead, "Every colour, font, space, radius, shadow and motion value the widgets are built from. Click a token to copy its CSS variable; click a light, dark or contrast value to copy the raw colour.")),
		}, body...)...),
		h.Div(h.Role("status"), h.Aria("live", "polite"),
			h.If(func(t *rx.Track) bool { return copied.Get(t) != "" }, func(context.Context) h.Node {
				return h.Div(copyToast, h.Text(copied.Get))
			})),
	)
}

var tokBlank = ds.SX("width: calc(var(--fw-control-icon) * 2.25); height: var(--fw-control-icon); background: var(--fw-surface-elev)")

var (
	dotTrack = ds.SX("position: relative; width: calc(var(--fw-control-icon) * 4); height: var(--fw-space-md); border-bottom: var(--fw-line-subtle)")
	dotStyle = ds.SX("position: absolute; top: 0; inset-inline-start: 0; width: var(--fw-space-md); height: var(--fw-space-md); border-radius: var(--fw-radius-full); background: var(--fw-red)", ds.Attr(`[data-on="true"]`, "inset-inline-start: calc(100% - var(--fw-space-md))"))
	animBox  = ds.SX("width: var(--fw-space-lg); height: var(--fw-space-lg); background: var(--fw-fg); border-top: var(--fw-line-heavy); border-top-color: var(--fw-red); border-radius: var(--fw-radius-sm)")
)
