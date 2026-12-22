package glyph

import (
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
)

// Play is a triangle that becomes a pair of bars while Active.
var Play = &Symbol{name: "play", cat: CatMedia, stateful: true, special: "nudges forward; Active turns it into pause", shapes: playShapes, rules: playRules}

func playShapes() []h.Item {
	return []h.Item{
		p("M8 5.5v13l10.5-6.5z", part("tri")),
		g("bars", p("M8.5 5.5v13"), p("M15.5 5.5v13")),
	}
}

func playRules() []css.GlobalRule {
	const name = "play"
	const fade = "transform var(--fw-duration-moderate) var(--fw-ease-out), opacity var(--fw-duration-moderate) var(--fw-ease-out)"
	rules := []css.GlobalRule{
		rest(name, `[data-p="bars"]`, "opacity: 0; transform: scaleY("+shrink+")"),
		kf("glyph-play", "35%", "transform: translateX("+shift+")", "65%", "transform: translateX("+neg(nudge)+")"),
		play(name, `[data-p="tri"]`, "glyph-play", durBrisk, easeOut),
	}
	rules = append(rules, whenActive(name, `[data-p="tri"]`, "opacity: 0; transform: scale(var(--fw-scale-dot)) rotate("+quarter+")", fade)...)
	return append(rules, whenActive(name, `[data-p="bars"]`, "opacity: 1; transform: none", fade)...)
}

// Volume is a speaker whose sound waves pulse out in turn.
var Volume = &Symbol{name: "volume", cat: CatMedia, special: "the sound waves pulse out in turn", shapes: volumeShapes, rules: volumeRules}

func volumeShapes() []h.Item {
	return []h.Item{
		p("M4 9.5h3.5L12 5.5v13l-4.5-4H4z", part("spk")),
		p("M15.5 9a4 4 0 0 1 0 6", part("w1")),
		p("M18.5 6.5a7.5 7.5 0 0 1 0 11", part("w2"), accent()),
	}
}

func volumeRules() []css.GlobalRule {
	return []css.GlobalRule{
		kf("glyph-volume", "0%", "opacity: "+faint+"; transform: translateX("+neg(shift)+")", "50%", "opacity: 1; transform: none", "100%", "opacity: "+faint),
		play("volume", `[data-p="w1"]`, "glyph-volume", durSteady, easeOut),
		play("volume", `[data-p="w2"]`, "glyph-volume", durSteady, easeOut, delayStep),
	}
}

// Note is a beamed pair of notes that bobs and tilts as if sung.
var Note = &Symbol{name: "note", cat: CatMedia, special: "the note bobs and tilts as if sung", shapes: noteShapes, rules: noteRules}

func noteShapes() []h.Item {
	return []h.Item{g("note", p("M9 18V5.5l10-2v12"), c(6.5, 18, 2.5), c(16.5, 15.5, 2.5, part("head2"), accent()))}
}

func noteRules() []css.GlobalRule {
	return []css.GlobalRule{
		origins("note", `[data-p="note"]`, 12, 20),
		kf("glyph-note", "25%", "transform: translateY("+neg(shift)+") rotate("+neg(tiltSm)+")", "50%", "transform: none", "75%", "transform: translateY("+neg(nudge)+") rotate("+tiltXs+")"),
		play("note", `[data-p="note"]`, "glyph-note", durSlow, easeIn),
	}
}

// Image is a picture frame whose sun rises over the hills.
var Image = &Symbol{name: "image", cat: CatMedia, special: "the sun rises over the hills", shapes: imageShapes, rules: imageRules}

func imageShapes() []h.Item {
	return []h.Item{
		r(3, 4, 18, 16, 2, part("frame")),
		c(8.5, 9.5, 1.75, part("sun"), accent()),
		p("M3.5 18l5.5-5.5 4 4 3-3 4.5 4.5", part("hill")),
	}
}

func imageRules() []css.GlobalRule {
	return []css.GlobalRule{
		kf("glyph-image", "from", "transform: translateY("+throw+"); opacity: 0"),
		play("image", `[data-p="sun"]`, "glyph-image", durBrisk, easeOut, "both"),
	}
}
