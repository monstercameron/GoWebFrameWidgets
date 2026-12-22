package glyph

import (
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
)

// Code is a pair of angle brackets with a slash between them.
var Code = &Symbol{name: "code", cat: CatCode, special: "the brackets open out and the slash draws between them", shapes: codeShapes, rules: codeRules}

func codeShapes() []h.Item {
	return []h.Item{
		p("M8.5 7l-5 5 5 5", part("l")),
		p("M15.5 7l5 5-5 5", part("r")),
		p("M13.5 5l-3 14", part("slash"), accent()),
	}
}

func codeRules() []css.GlobalRule {
	return []css.GlobalRule{
		drawable("code", `[data-p="slash"]`),
		kf("glyph-code-l", "40%", "transform: translateX("+neg(shift)+")"),
		kf("glyph-code-r", "40%", "transform: translateX("+shift+")"),
		play("code", `[data-p="l"]`, "glyph-code-l", durBrisk, easeOut),
		play("code", `[data-p="r"]`, "glyph-code-r", durBrisk, easeOut),
		play("code", `[data-p="slash"]`, "glyph-draw-part", durBrisk, easeOut, delayBeat, "both"),
	}
}

// Terminal is a window with a prompt and a cursor that blinks.
var Terminal = &Symbol{name: "terminal", cat: CatCode, special: "the cursor blinks after the prompt", shapes: terminalShapes, rules: terminalRules}

func terminalShapes() []h.Item {
	return []h.Item{
		r(3, 4, 18, 16, 2, part("frame")),
		p("M7 9.5l3 2.5-3 2.5", part("prompt")),
		p("M12.5 15H17", part("cursor"), accent()),
	}
}

func terminalRules() []css.GlobalRule {
	return []css.GlobalRule{
		kf("glyph-terminal", "0%, 49%", "opacity: 1", "50%, 100%", "opacity: 0"),
		play("terminal", `[data-p="cursor"]`, "glyph-terminal", durSlow, "steps(1, end)"),
	}
}

// Branch is a commit history with a fork and a new head.
var Branch = &Symbol{name: "branch", cat: CatCode, special: "the fork draws out and the new head pops", shapes: branchShapes, rules: branchRules}

func branchShapes() []h.Item {
	return []h.Item{
		c(6, 5.5, 2, part("root")), c(6, 18.5, 2, part("tip")),
		p("M6 7.5v9", part("trunk")),
		p("M18 9.5v1a4 4 0 0 1-4 4h-4a4 4 0 0 0-4 2", part("fork")),
		c(18, 7.5, 2, part("head"), accent()),
	}
}

func branchRules() []css.GlobalRule {
	const name = "branch"
	return []css.GlobalRule{
		drawable(name, `[data-p="fork"]`),
		origins(name, `[data-p="head"]`, 18, 7.5),
		play(name, `[data-p="fork"]`, "glyph-draw-part", durBrisk, easeOut, "both"),
		play(name, `[data-p="head"]`, "glyph-pop-part", durQuick, spring, delayLate, "both"),
	}
}

// Commit is a line with a dot on it; the commit pops onto the line.
var Commit = &Symbol{name: "commit", cat: CatCode, special: "the line runs through and the commit pops onto it", shapes: commitShapes, rules: commitRules}

func commitShapes() []h.Item {
	return []h.Item{
		p("M3 12h5.5", part("in")), p("M15.5 12H21", part("out")),
		c(12, 12, 3.5, part("dot"), accent()),
	}
}

func commitRules() []css.GlobalRule {
	return []css.GlobalRule{
		drawable("commit", `:is([data-p="in"], [data-p="out"])`),
		play("commit", `[data-p="in"]`, "glyph-draw-part", durQuick, "linear", "both"),
		play("commit", `[data-p="dot"]`, "glyph-pop-part", durBrisk, spring, delayBeat, "both"),
		play("commit", `[data-p="out"]`, "glyph-draw-part", durQuick, "linear", delayLate, "both"),
	}
}

// Package is a box that hops and lands with a squash.
var Package = &Symbol{name: "package", cat: CatCode, special: "the box hops and lands with a squash", shapes: packageShapes, rules: packageRules}

func packageShapes() []h.Item {
	return []h.Item{g("box",
		p("M12 3l8 4.5v9L12 21l-8-4.5v-9z"),
		p("M4 7.5l8 4.5 8-4.5M12 12v9"),
		p("M8 5.25l8 4.5", part("tape"), accent()),
	)}
}

func packageRules() []css.GlobalRule {
	return []css.GlobalRule{
		origins("package", `[data-p="box"]`, 12, 21),
		kf("glyph-package", "30%", "transform: translateY("+neg(shift)+") scale(var(--fw-scale-narrow), var(--fw-scale-tall))", "60%", "transform: translateY(0) scale(var(--fw-scale-wide), var(--fw-scale-squash-y))", "80%", "transform: scale(var(--fw-scale-press), var(--fw-scale-tall))"),
		play("package", `[data-p="box"]`, "glyph-package", durSteady, easeOut),
	}
}

// Bug is a beetle whose legs scuttle and whose body sways.
var Bug = &Symbol{name: "bug", cat: CatCode, special: "the legs scuttle and the body sways", shapes: bugShapes, rules: bugRules}

func bugShapes() []h.Item {
	return []h.Item{
		p("M9.5 6.5a2.5 2.5 0 0 1 5 0", part("head")),
		p("M8 10a4 4 0 0 1 8 0v4a4 4 0 0 1-8 0z", part("body")),
		p("M12 10v8", part("seam"), accent()),
		g("legs-l", p("M8 12H4.5"), p("M8.3 9 5.5 7"), p("M8.3 15.5 5.5 18")),
		g("legs-r", p("M16 12h3.5"), p("M15.7 9l2.8-2"), p("M15.7 15.5l2.8 2.5")),
	}
}

func bugRules() []css.GlobalRule {
	return []css.GlobalRule{
		origins("bug", `[data-p="legs-l"]`, 8, 12), origins("bug", `[data-p="legs-r"]`, 16, 12),
		kf("glyph-bug-legs", "0%, 50%, 100%", "transform: none", "25%, 75%", "transform: scaleX("+leg+") rotate("+tiltSm+")"),
		kf("glyph-bug-body", "25%", "transform: rotate("+neg(tiltXs)+")", "75%", "transform: rotate("+tiltXs+")"),
		play("bug", `[data-p="legs-l"]`, "glyph-bug-legs", durBrisk, "linear"),
		play("bug", `[data-p="legs-r"]`, "glyph-bug-legs", durBrisk, "linear", delayStep),
		play("bug", `:is([data-p="body"], [data-p="head"], [data-p="seam"])`, "glyph-bug-body", durBrisk, easeIn),
	}
}

// Sparkle is a four-point star with two sparks.
var Sparkle = &Symbol{name: "sparkle", cat: CatCode, special: "the star flares and the sparks twinkle in turn", shapes: sparkleShapes, rules: sparkleRules}

func sparkleShapes() []h.Item {
	return []h.Item{
		p("M11 4c.6 4.6 2.4 6.4 7 7-4.6.6-6.4 2.4-7 7-.6-4.6-2.4-6.4-7-7 4.6-.6 6.4-2.4 7-7z", part("star")),
		p("M19 3v4M17 5h4", part("s1"), accent()),
		p("M18.5 17.5v3M17 19h3", part("s2"), accent()),
	}
}

func sparkleRules() []css.GlobalRule {
	return []css.GlobalRule{
		origins("sparkle", `[data-p="star"]`, 11, 11),
		origins("sparkle", `[data-p="s1"]`, 19, 5), origins("sparkle", `[data-p="s2"]`, 18.5, 19),
		kf("glyph-sparkle", "40%", "transform: scale("+grow+") rotate("+tiltSm+")"),
		play("sparkle", `[data-p="star"]`, "glyph-sparkle", durSteady, easeIn),
		play("sparkle", `[data-p="s1"]`, "glyph-twinkle", durSteady, easeIn, delayBeat),
		play("sparkle", `[data-p="s2"]`, "glyph-twinkle", durSteady, easeIn, delayLate),
	}
}
