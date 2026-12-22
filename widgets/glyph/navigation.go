package glyph

import (
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
)

// Menu is three bars that fold into a cross while Active.
var Menu = &Symbol{name: "menu", cat: CatNavigation, stateful: true, special: "the bars fold into a cross and back; Active keeps the cross", shapes: menuShapes, rules: menuRules}

func menuShapes() []h.Item {
	return []h.Item{p("M4 6h16", part("top")), p("M4 12h16", part("mid")), p("M4 18h16", part("bot"))}
}

func menuRules() []css.GlobalRule {
	const name = "menu"
	ease := "transform var(--fw-duration-moderate) var(--fw-ease-out), opacity var(--fw-duration-moderate) var(--fw-ease-out)"
	rules := []css.GlobalRule{
		origins(name, `[data-p="top"]`, 12, 6), origins(name, `[data-p="bot"]`, 12, 18),
		kf("glyph-menu-top", "45%, 55%", "transform: translateY("+reach+") rotate("+turn+")"),
		kf("glyph-menu-mid", "45%, 55%", "transform: scaleX(0); opacity: 0"),
		kf("glyph-menu-bot", "45%, 55%", "transform: translateY("+neg(reach)+") rotate("+neg(turn)+")"),
		play(name, `[data-p="top"]`, "glyph-menu-top", durSteady, easeIn),
		play(name, `[data-p="mid"]`, "glyph-menu-mid", durSteady, easeIn),
		play(name, `[data-p="bot"]`, "glyph-menu-bot", durSteady, easeIn),
	}
	rules = append(rules, whenActive(name, `[data-p="top"]`, "transform: translateY("+reach+") rotate("+turn+")", ease)...)
	rules = append(rules, whenActive(name, `[data-p="mid"]`, "transform: scaleX(0); opacity: 0", ease)...)
	return append(rules, whenActive(name, `[data-p="bot"]`, "transform: translateY("+neg(reach)+") rotate("+neg(turn)+")", ease)...)
}

// Close is a cross that turns a quarter and settles as it appears.
var Close = &Symbol{name: "close", cat: CatNavigation, special: "the cross turns a quarter and settles", shapes: closeShapes, rules: closeRules}

func closeShapes() []h.Item {
	return []h.Item{g("x", p("M6 6l12 12"), p("M18 6 6 18"))}
}

func closeRules() []css.GlobalRule {
	return []css.GlobalRule{
		kf("glyph-close", "from", "transform: rotate("+neg(quarter)+") scale(var(--fw-scale-dot))", "70%", "transform: rotate("+tiltSm+") scale(var(--fw-scale-tall))"),
		play("close", `[data-p="x"]`, "glyph-close", durBrisk, easeOut),
	}
}

// Chevron points down and nudges twice; while Active it turns over.
var Chevron = &Symbol{name: "chevron", cat: CatNavigation, stateful: true, special: "nudges downward twice; Active turns it over", shapes: chevronShapes, rules: chevronRules}

func chevronShapes() []h.Item {
	return []h.Item{p("M6 9l6 6 6-6", part("v"))}
}

func chevronRules() []css.GlobalRule {
	const name = "chevron"
	rules := whenActive(name, `[data-p="v"]`, "transform: rotate("+half+")", "transform var(--fw-duration-moderate) var(--fw-ease-out)")
	return append(rules,
		kf("glyph-chevron", "20%, 60%", "translate: 0 "+shift, "40%, 80%", "translate: 0 0"),
		play(name, `[data-p="v"]`, "glyph-chevron", durSteady, easeIn),
	)
}

// ArrowRight points right and mirrors in right-to-left locales.
var ArrowRight = &Symbol{name: "arrow-right", cat: CatNavigation, mirror: true, special: "darts forward and springs back", shapes: arrowRightShapes, rules: arrowRightRules}

func arrowRightShapes() []h.Item {
	return []h.Item{g("arrow", p("M5 12h14", part("shaft")), p("M13 6l6 6-6 6", part("head")))}
}

func arrowRightRules() []css.GlobalRule {
	return []css.GlobalRule{
		kf("glyph-arrow-right", "40%", "transform: translateX("+throw+")", "70%", "transform: translateX("+neg(nudge)+")"),
		play("arrow-right", `[data-p="arrow"]`, "glyph-arrow-right", durBrisk, easeOut),
	}
}

// External is a box with an arrow leaving its corner. It mirrors in right-to-left locales.
var External = &Symbol{name: "external", cat: CatNavigation, mirror: true, special: "the arrow lifts out of the box and drops back in", shapes: externalShapes, rules: externalRules}

func externalShapes() []h.Item {
	return []h.Item{
		p("M18 13.5V18a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h4.5", part("box")),
		g("arrow", p("M14 4h6v6"), p("M20 4 10.5 13.5")),
	}
}

func externalRules() []css.GlobalRule {
	return []css.GlobalRule{
		kf("glyph-external", "45%", "transform: translate("+shift+", "+neg(shift)+")", "75%", "transform: translate("+neg(nudge)+", "+nudge+")"),
		play("external", `[data-p="arrow"]`, "glyph-external", durBrisk, easeOut),
	}
}

// Home is a house whose roof settles onto the walls and whose door draws in.
var Home = &Symbol{name: "home", cat: CatNavigation, special: "the roof settles onto the walls and the door draws in", shapes: homeShapes, rules: homeRules}

func homeShapes() []h.Item {
	return []h.Item{
		p("M3 11 12 4l9 7", part("roof")),
		p("M5.5 9.5V20h13V9.5", part("walls")),
		p("M10 20v-5h4v5", part("door"), accent()),
	}
}

func homeRules() []css.GlobalRule {
	const name = "home"
	return []css.GlobalRule{
		drawable(name, `[data-p="door"]`),
		kf("glyph-home-roof", "from", "transform: translateY("+neg(throw)+"); opacity: 0", "60%", "transform: translateY("+nudge+"); opacity: 1"),
		play(name, `[data-p="roof"]`, "glyph-home-roof", durBrisk, easeOut, "both"),
		play(name, `[data-p="door"]`, "glyph-draw-part", durBrisk, easeOut, delayBeat, "both"),
	}
}

// Search is a lens that circles as if scanning.
var Search = &Symbol{name: "search", cat: CatNavigation, special: "the lens circles as if scanning", shapes: searchShapes, rules: searchRules}

func searchShapes() []h.Item {
	return []h.Item{g("lens", c(11, 11, 6.5), p("M20 20l-4.4-4.4"))}
}

func searchRules() []css.GlobalRule {
	return []css.GlobalRule{
		kf("glyph-search", "25%", "transform: translate("+neg(shift)+", "+neg(nudge)+")", "50%", "transform: translate("+nudge+", "+neg(shift)+")", "75%", "transform: translate("+shift+", "+nudge+")"),
		play("search", `[data-p="lens"]`, "glyph-search", durSlow, easeIn),
	}
}
