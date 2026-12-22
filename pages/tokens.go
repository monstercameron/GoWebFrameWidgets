package pages

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

type tokenGroup struct {
	Key   string // message key of the title; the note is Key + ".note"
	Items []ds.Token
}

// colorGroups sorts the themed tokens into the groups designers look for.
func colorGroups() []tokenGroup {
	groups := []tokenGroup{
		{Key: "tok.surfaces"}, {Key: "tok.ink"}, {Key: "tok.accents"}, {Key: "tok.tints"}, {Key: "tok.topbar"}, {Key: "tok.charts"},
	}
	for _, t := range ds.Themed() {
		n := strings.TrimPrefix(t.Name, "--fw-")
		switch {
		case strings.HasPrefix(n, "shadow"):
			continue
		case strings.HasPrefix(n, "chart-"):
			groups[5].Items = append(groups[5].Items, t)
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
	tokPage  = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("gap: var(--fw-space-section)"), ds.Page()) }}
	tokTitle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-family: var(--fw-font-display); font-size: var(--fw-text-display); font-weight: var(--fw-weight-semibold); line-height: var(--fw-leading-display)"))
	}}
	tokLead = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: var(--fw-space-xs) 0 0; max-width: var(--fw-size-measure); color: var(--fw-fg-soft); line-height: var(--fw-leading-normal)"))
	}}
	tokSection = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-md)"))
	}}
	tokSecHead = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: baseline; gap: var(--fw-space-2xs) var(--fw-space-md); padding-bottom: var(--fw-space-xs); border-bottom: var(--fw-border-width) solid var(--fw-fg)"))
	}}
	tokSecTitle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-family: var(--fw-font-display); font-size: var(--fw-text-2xl); font-weight: var(--fw-weight-semibold)"))
	}}
	tokGrid = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; grid-template-columns: repeat(auto-fill, minmax(min(var(--fw-size-col-card), 100%), 1fr)); gap: var(--fw-space-sm)"))
	}}
	tokCard = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; background: var(--fw-surface); border: var(--fw-border-width) solid var(--fw-border); border-radius: var(--fw-radius-md); overflow: hidden"))
	}}
	tokSwatch = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; grid-template-columns: repeat(3, 1fr); height: var(--fw-size-swatch); border-bottom: var(--fw-border-width) solid var(--fw-border)"))
	}}
	tokBody = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-2xs); padding: var(--fw-space-sm) var(--fw-space-sm) var(--fw-space-xs)"))
	}}
	tokName = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-family: var(--fw-font-code); font-size: var(--fw-text-sm); font-weight: var(--fw-weight-semibold); word-break: break-all"))
	}}
	tokValues = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; padding: 0 var(--fw-space-xs) var(--fw-space-sm)"))
	}}
	tokCopy = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: 1; min-width: 0; padding: var(--fw-space-2xs) var(--fw-space-xs); font-family: var(--fw-font-code); font-size: var(--fw-text-xs); text-align: start; background: transparent; color: var(--fw-fg-soft); border: var(--fw-border-width) solid transparent; border-radius: var(--fw-radius-sm); cursor: pointer; overflow-wrap: anywhere"),
			css.Hover(css.Decls("background: var(--fw-subtle-hover); border-color: var(--fw-border)")), ds.FocusRing, ds.Touch())
	}}
	tokMainCopy = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: block; width: 100%; padding: 0; background: none; border: none; text-align: start; font: inherit; color: inherit; cursor: pointer"), ds.FocusRing)
	}}
	tokSample = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-size: var(--fw-text-2xl); line-height: var(--fw-leading-tight)"))
	}}
	tokRow = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; grid-template-columns: minmax(var(--fw-size-col-name-min), var(--fw-size-col-name)) minmax(0, 1fr) auto; gap: var(--fw-space-xs) var(--fw-space-md); align-items: center; padding: var(--fw-space-sm) 0; border-bottom: var(--fw-border-width) solid var(--fw-border)"), css.Media(ds.BelowMD, css.Decls("grid-template-columns: minmax(0, 1fr)")))
	}}
	tokBar = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("height: var(--fw-space-md); background: var(--fw-fg); border-radius: var(--fw-radius-sm); min-width: var(--fw-space-2xs); max-width: 100%"))
	}}
	tokBox = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("width: var(--fw-size-sample); height: var(--fw-control-icon); background: var(--fw-surface-elev); border: var(--fw-border-width) solid var(--fw-border-strong)"))
	}}
	tokUse = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; gap: var(--fw-space-xs)"))
	}}
	copyToast = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: fixed; inset-inline-start: 50%; bottom: var(--fw-space-lg); transform: translateX(-50%); z-index: var(--fw-z-toast); padding: var(--fw-space-sm) var(--fw-space-md); background: var(--fw-fg); color: var(--fw-bg); border-radius: var(--fw-radius-md); font-size: var(--fw-text-md); font-family: var(--fw-font-code); box-shadow: var(--fw-shadow-float); max-width: calc(100vw - var(--fw-space-lg) * 2)"))
	}}
)

// TokensPage lists every design token with click-to-copy.
func TokensPage(ctx context.Context, rc *router.Context) h.Node {
	copied := rx.New("")
	var cancel func()
	copy := func(text string) {
		ds.Copy(text, func(ok bool) {
			key := "tok.copied"
			if !ok {
				key = "tok.copy.blocked"
			}
			copied.Set(i18n.T(ctx, key, i18n.Str("text", text)))
			if cancel != nil {
				cancel()
			}
			cancel = rx.After(ctx, ds.Duration("--fw-delay-feedback"), func() { copied.Set("") })
		})
	}
	// Button labels that are CSS property names stay in English.
	useBtn := func(label kit.Text, text string) h.Node {
		return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: kit.SizeSm, AriaLabel: kit.Msg("tok.copy.what", i18n.Str("text", text))}, Label: label, Variant: kit.Secondary, OnClick: func() { copy(text) }})
	}
	copyBtn := func(cls h.Item, text string, content ...h.Item) h.Node {
		what := kit.Msg("tok.copy.what", i18n.Str("text", text))
		return h.Button(append([]h.Item{cls, h.Type("button"), what.Attr(ctx, "title"), what.Attr(ctx, "aria-label"), h.Click(func() { copy(text) })}, content...)...)
	}
	msg := func(key string, args ...i18n.Arg) h.Node { return kit.Msg(key, args...).Node(ctx) }

	section := func(key string, body ...h.Item) h.Node {
		return h.Section(append([]h.Item{tokSection.Sheet(), h.Div(tokSecHead.Sheet(), h.H2(tokSecTitle.Sheet(), msg(key)), h.P(ds.Muted, msg(key+".note")))}, body...)...)
	}

	var colorSecs []h.Item
	for _, g := range colorGroups() {
		cards := []h.Item{tokGrid.Sheet()}
		for _, t := range g.Items {
			bg := css.Style(css.Decls("background: " + t.Var()))
			cards = append(cards, h.Div(tokCard.Sheet(),
				h.Div(tokSwatch.Sheet(), h.Div(bg, h.Attr("data-theme", "light")), h.Div(bg, h.Attr("data-theme", "dark")), h.Div(bg, h.Attr("data-theme", "contrast"))),
				h.Div(tokBody.Sheet(), copyBtn(tokMainCopy.Sheet(), t.Var(), el("span", tokName.Sheet(), t.Name))),
				h.Div(tokValues.Sheet(),
					copyBtn(tokCopy.Sheet(), t.Light, msg("tok.value.light", i18n.Str("value", t.Light))),
					copyBtn(tokCopy.Sheet(), t.Dark, msg("tok.value.dark", i18n.Str("value", t.Dark))),
					copyBtn(tokCopy.Sheet(), t.Contrast, msg("tok.value.contrast", i18n.Str("value", t.Contrast))))))
		}
		colorSecs = append(colorSecs, section(g.Key, h.Div(cards...)))
	}

	fonts := []h.Item{}
	for _, t := range ds.WithPrefix(ds.Fixed(), "--fw-font") {
		sample := css.Style(css.Decls("font-family: " + t.Var()))
		fonts = append(fonts, h.Div(tokRow.Sheet(),
			el("span", tokName.Sheet(), t.Name),
			h.P(tokSample.Sheet(), sample, msg("tok.sample")),
			useBtn(kit.Msg("tok.copy.var"), t.Var())))
	}

	space := []h.Item{}
	for _, t := range ds.WithPrefix(ds.Fixed(), "--fw-space") {
		bar := css.Style(css.Decls("width: " + t.Var()))
		space = append(space, h.Div(tokRow.Sheet(),
			h.Div(ds.ColTight, el("span", tokName.Sheet(), t.Name), el("span", ds.Muted, t.Light)),
			h.Div(tokBar.Sheet(), bar),
			h.Div(tokUse.Sheet(),
				useBtn(kit.Lit("padding"), "padding: "+t.Var()+";"),
				useBtn(kit.Lit("margin"), "margin: "+t.Var()+";"),
				useBtn(kit.Lit("gap"), "gap: "+t.Var()+";"),
				useBtn(kit.Lit("var"), t.Var()))))
	}

	radii := []h.Item{}
	for _, t := range ds.WithPrefix(ds.Fixed(), "--fw-radius") {
		box := css.Style(css.Decls("border-radius: " + t.Var()))
		radii = append(radii, h.Div(tokRow.Sheet(),
			h.Div(ds.ColTight, el("span", tokName.Sheet(), t.Name), el("span", ds.Muted, t.Light)),
			h.Div(tokBox.Sheet(), box),
			h.Div(tokUse.Sheet(), useBtn(kit.Lit("radius"), "border-radius: "+t.Var()+";"), useBtn(kit.Lit("var"), t.Var()))))
	}

	shadows := []h.Item{}
	shadowSet := append(append([]ds.Token{}, ds.WithPrefix(ds.Themed(), "--fw-shadow")...), ds.WithPrefix(ds.Fixed(), "--fw-shadow")...)
	for _, t := range shadowSet {
		box := css.Style(css.Decls("box-shadow: " + t.Var()))
		shadows = append(shadows, h.Div(tokRow.Sheet(),
			h.Div(ds.ColTight, el("span", tokName.Sheet(), t.Name), h.Span(ds.Muted, msg("tok.shadow."+strings.TrimPrefix(t.Name, "--fw-shadow-")))),
			h.Div(tokBox.Sheet(), box),
			h.Div(tokUse.Sheet(), useBtn(kit.Lit("box-shadow"), "box-shadow: "+t.Var()+";"), useBtn(kit.Lit("var"), t.Var()))))
	}

	// valueRows lists tokens that are plain values: name, value and a copy button.
	valueRows := func(prefixes []string, preview func(t ds.Token) h.Node) h.Node {
		var rows []h.Item
		for _, p := range prefixes {
			for _, t := range ds.WithPrefix(ds.Fixed(), p) {
				cells := []h.Item{tokRow.Sheet(), h.Div(ds.ColTight, el("span", tokName.Sheet(), t.Name), el("span", ds.Muted, t.Light))}
				if preview != nil {
					cells = append(cells, preview(t))
				} else {
					cells = append(cells, h.Span())
				}
				cells = append(cells, h.Div(tokUse.Sheet(), useBtn(kit.Lit("var"), t.Var()), useBtn(kit.Msg("tok.copy.value"), t.Light)))
				rows = append(rows, h.Div(cells...))
			}
		}
		return h.Div(rows...)
	}
	textPrev := func(t ds.Token) h.Node {
		return h.P(tokSample.Sheet(), css.Style(css.Decls("font-size: "+t.Var())), msg("tok.sample.short"))
	}
	weightPrev := func(t ds.Token) h.Node {
		return h.P(tokSample.Sheet(), css.Style(css.Decls("font-weight: "+t.Var())), msg("tok.sample.weight"))
	}
	barPrev := func(t ds.Token) h.Node { return h.Div(tokBar.Sheet(), css.Style(css.Decls("width: "+t.Var()))) }
	borderPrev := func(t ds.Token) h.Node {
		return h.Div(tokBox.Sheet(), css.Style(css.Decls("border: "+t.Var()+" solid var(--fw-fg); background: var(--fw-surface-elev)")))
	}
	linePrev := func(t ds.Token) h.Node {
		return h.Div(tokBlank.Sheet(), css.Style(css.Decls("border: "+t.Var())))
	}
	padPrev := func(t ds.Token) h.Node {
		return h.Div(css.Style(css.Decls("display: inline-block; padding: "+t.Var()+"; background: var(--fw-accent-tint)")),
			h.Div(css.Style(css.Decls("width: var(--fw-space-md); height: var(--fw-space-md); background: var(--fw-fg)"))))
	}
	play := rx.New(false)
	replay := rx.New(0)
	// Two sections have a Play button for the same switch; each needs its own id.
	playBtn := func(id string) h.Node {
		return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id, Size: kit.SizeSm}, Variant: kit.Secondary, Label: kit.Msg("tok.play"),
			OnClick: func() { play.Update(func(v bool) bool { return !v }) }})
	}
	replayBtn := kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "tok-replay", Size: kit.SizeSm}, Variant: kit.Secondary, Label: kit.Msg("tok.replay"),
		OnClick: func() { replay.Update(func(v int) int { return v + 1 }) }})
	onAttr := h.BindAttr("data-on", func(t *rx.Track) string { return strconv.FormatBool(play.Get(t)) })
	durationPrev := func(t ds.Token) h.Node {
		return h.Div(dotTrack.Sheet(), h.Div(dotStyle.Sheet(), css.Style(css.Decls("transition: inset-inline-start "+t.Var()+" var(--fw-ease)")), onAttr))
	}
	easePrev := func(t ds.Token) h.Node {
		return h.Div(dotTrack.Sheet(), h.Div(dotStyle.Sheet(), css.Style(css.Decls("transition: inset-inline-start var(--fw-duration-long) "+t.Var())), onAttr))
	}
	animPrev := func(t ds.Token) h.Node {
		return h.ForSlice(func(tr *rx.Track) []int { return []int{replay.Get(tr)} }, func(n int) int { return n }, func(a, b int) bool { return a == b },
			func(context.Context, rx.Read[int], rx.Read[int]) h.Node {
				return h.Div(animBox.Sheet(), css.Style(css.Decls("animation: "+t.Var())))
			})
	}
	otherSecs := []h.Item{
		section("tok.type", valueRows([]string{"--fw-text-"}, textPrev)),
		section("tok.weight", valueRows([]string{"--fw-weight-"}, weightPrev), valueRows([]string{"--fw-leading-", "--fw-tracking-"}, nil)),
		section("tok.sizing", valueRows([]string{"--fw-control-", "--fw-check-", "--fw-switch-"}, barPrev)),
		section("tok.state", valueRows([]string{"--fw-border-width"}, borderPrev), valueRows([]string{"--fw-focus-", "--fw-opacity-", "--fw-filter-", "--fw-onblock-"}, nil)),
		section("tok.lines", valueRows([]string{"--fw-line-"}, linePrev)),
		section("tok.pad", valueRows([]string{"--fw-pad-"}, padPrev)),
		section("tok.durations", playBtn("tok-play-durations"), valueRows([]string{"--fw-duration-"}, durationPrev)),
		section("tok.easing", playBtn("tok-play-easing"), valueRows([]string{"--fw-ease"}, easePrev)),
		section("tok.transitions", valueRows([]string{"--fw-transition-"}, nil)),
		section("tok.animations", replayBtn, valueRows([]string{"--fw-anim-"}, animPrev)),
		section("tok.motion", valueRows([]string{"--fw-motion-", "--fw-scale-", "--fw-delay-"}, nil)),
		section("tok.glyph", valueRows([]string{"--fw-glyph-", "--fw-icon-"}, nil)),
		section("tok.layers", valueRows([]string{"--fw-z-"}, nil)),
		section("tok.charts.fixed", valueRows([]string{"--fw-chart-"}, nil)),
		section("tok.layout", valueRows([]string{"--fw-size-", "--fw-page-", "--fw-touch-", "--fw-gutter"}, barPrev), valueRows([]string{"--fw-bp-", "--fw-inset-", "--fw-ratio-", "--fw-cols-"}, nil)),
	}
	body := append([]h.Item{}, colorSecs...)
	body = append(body,
		section("tok.fonts", h.Div(fonts...)),
		section("tok.spacing", h.Div(space...)),
		section("tok.radius", h.Div(radii...)),
		section("tok.shadow", h.Div(shadows...)))
	body = append(body, otherSecs...)

	return h.Div(
		h.Main(append([]h.Item{tokPage.Sheet(),
			Header(ctx, kit.Msg("tok.title"), kit.Msg("tok.lead")),
		}, body...)...),
		h.Div(h.Role("status"), h.Aria("live", "polite"),
			h.If(func(t *rx.Track) bool { return copied.Get(t) != "" }, func(context.Context) h.Node {
				return h.Div(copyToast.Sheet(), h.Text(copied.Get))
			})),
	)
}

var tokBlank = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("width: var(--fw-size-sample); height: var(--fw-control-icon); background: var(--fw-surface-elev)"))
}}

var (
	dotTrack = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: relative; width: var(--fw-size-track); height: var(--fw-space-md); border-bottom: var(--fw-line-subtle)"))
	}}
	dotStyle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: absolute; top: 0; inset-inline-start: 0; width: var(--fw-space-md); height: var(--fw-space-md); border-radius: var(--fw-radius-full); background: var(--fw-signal)"), css.AttrSel(`[data-on="true"]`, css.Decls("inset-inline-start: calc(100% - var(--fw-space-md))")))
	}}
	animBox = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("width: var(--fw-space-lg); height: var(--fw-space-lg); background: var(--fw-fg); border-top: var(--fw-line-heavy); border-top-color: var(--fw-signal); border-radius: var(--fw-radius-sm)"))
	}}
)
