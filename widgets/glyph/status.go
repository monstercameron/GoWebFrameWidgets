package glyph

import (
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
)

// Check is a tick that draws itself.
var Check = &Symbol{name: "check", cat: CatStatus, special: "the tick draws itself", shapes: checkShapes, rules: checkRules}

func checkShapes() []h.Item {
	return []h.Item{p("M5 12.5l4.5 4.5L19 7.5", part("tick"))}
}

func checkRules() []css.GlobalRule {
	return []css.GlobalRule{
		drawable("check", `[data-p="tick"]`),
		play("check", `[data-p="tick"]`, "glyph-draw-part", durBrisk, easeOut, "both"),
	}
}

// CheckCircle is a tick inside a ring.
var CheckCircle = &Symbol{name: "check-circle", cat: CatStatus, special: "the ring closes, then the tick draws", shapes: checkCircleShapes, rules: checkCircleRules}

func checkCircleShapes() []h.Item {
	return []h.Item{c(12, 12, 9, part("ring")), p("M8 12.5l2.75 2.75L16 9.75", part("tick"), accent())}
}

func checkCircleRules() []css.GlobalRule {
	const name = "check-circle"
	return []css.GlobalRule{
		drawable(name, `:is([data-p="ring"], [data-p="tick"])`),
		origins(name, `[data-p="ring"]`, 12, 12),
		rest(name, `[data-p="ring"]`, "rotate: "+neg(quarter)),
		play(name, `[data-p="ring"]`, "glyph-draw-part", durBrisk, easeIn, "both"),
		play(name, `[data-p="tick"]`, "glyph-draw-part", durQuick, easeOut, delayBeat, "both"),
	}
}

// Info is a ring with an i whose dot drops onto the stem.
var Info = &Symbol{name: "info", cat: CatStatus, special: "the dot drops onto the stem and bounces", shapes: infoShapes, rules: infoRules}

func infoShapes() []h.Item {
	return []h.Item{c(12, 12, 9, part("ring")), p("M12 11v5.5", part("stem")), c(12, 7.75, 1.1, part("dot"), filled(), accent())}
}

func infoRules() []css.GlobalRule {
	return []css.GlobalRule{
		kf("glyph-info", "from", "transform: translateY("+neg(throw)+"); opacity: 0", "50%", "transform: translateY("+nudge+"); opacity: 1", "70%", "transform: translateY("+neg(nudge)+")"),
		play("info", `[data-p="dot"]`, "glyph-info", durBrisk, easeOut, "both"),
	}
}

// Warning is a triangle that shivers while its mark blinks.
var Warning = &Symbol{name: "warning", cat: CatStatus, special: "the sign shivers and the mark blinks", shapes: warningShapes, rules: warningRules}

func warningShapes() []h.Item {
	return []h.Item{
		p("M10.27 4.5a2 2 0 0 1 3.46 0l7.5 13a2 2 0 0 1-1.73 3H4.5a2 2 0 0 1-1.73-3z", part("sign")),
		p("M12 9.5V14", part("bang")),
		c(12, 17, 1.1, part("dot"), filled(), accent()),
	}
}

func warningRules() []css.GlobalRule {
	const name = "warning"
	return []css.GlobalRule{
		origins(name, `[data-p="sign"]`, 12, 20),
		kf("glyph-warning", "15%, 45%", "transform: rotate("+neg(tiltXs)+")", "30%, 60%", "transform: rotate("+tiltXs+")", "75%", "transform: none"),
		kf("glyph-blink", "0%, 100%", "opacity: 1", "50%", "opacity: "+faint),
		play(name, `[data-p="sign"]`, "glyph-warning", durSteady, easeIn),
		play(name, `:is([data-p="bang"], [data-p="dot"])`, "glyph-blink", durSteady, "steps(2, jump-none)", delayBeat),
	}
}

// Error is a frame that jolts while its cross pops in.
var Error = &Symbol{name: "error", cat: CatStatus, special: "the frame jolts and the cross pops", shapes: errorShapes, rules: errorRules}

func errorShapes() []h.Item {
	return []h.Item{
		p("M8.3 3h7.4L21 8.3v7.4L15.7 21H8.3L3 15.7V8.3z", part("frame")),
		g("x", p("M9.5 9.5l5 5"), p("M14.5 9.5l-5 5")),
	}
}

func errorRules() []css.GlobalRule {
	const name = "error"
	return []css.GlobalRule{
		rest(name, `[data-p="x"] path`, "stroke: var(--glyph-accent, currentColor)"),
		kf("glyph-error-frame", "20%", "transform: translateX("+neg(shift)+")", "40%", "transform: translateX("+shift+")", "60%", "transform: translateX("+neg(nudge)+")"),
		kf("glyph-error-x", "from", "transform: scale("+shrink+")", "65%", "transform: scale(var(--fw-glyph-swell))"),
		play(name, `[data-p="frame"]`, "glyph-error-frame", durBrisk, easeIn),
		play(name, `[data-p="x"]`, "glyph-error-x", durBrisk, spring, delayBeat, "both"),
	}
}

// Spinner is a ring whose arc chases round the track.
var Spinner = &Symbol{name: "spinner", cat: CatStatus, special: "the arc chases round the track, stretching and shrinking", shapes: spinnerShapes, rules: spinnerRules}

func spinnerShapes() []h.Item {
	return []h.Item{c(12, 12, 8.5, part("track")), c(12, 12, 8.5, part("arc"), accent())}
}

func spinnerRules() []css.GlobalRule {
	const name = "spinner"
	return []css.GlobalRule{
		rest(name, `[data-p="track"]`, "opacity: "+faint),
		rest(name, `[data-p="arc"]`, "stroke-dasharray: "+arc+" 1"),
		kf("glyph-spinner-turn", "to", "transform: rotate(360deg)"),
		kf("glyph-spinner-len", "0%, 100%", "stroke-dasharray: "+arcShrt+" 1", "50%", "stroke-dasharray: "+arcLong+" 1"),
		playMany(name, `[data-p="arc"]`, span("glyph-spinner-turn", durSpin, "linear"), span("glyph-spinner-len", durLoop, easeIn)),
	}
}

// Live is a dot with waves that ripple out from it in turn.
var Live = &Symbol{name: "live", cat: CatStatus, special: "the waves ripple out from the dot in turn", shapes: liveShapes, rules: liveRules}

func liveShapes() []h.Item {
	return []h.Item{
		c(12, 12, 2.25, part("dot"), filled(), accent()),
		g("w1", p("M8.5 8.5a5 5 0 0 0 0 7"), p("M15.5 8.5a5 5 0 0 1 0 7")),
		g("w2", p("M5.6 5.6a9 9 0 0 0 0 12.8"), p("M18.4 5.6a9 9 0 0 1 0 12.8")),
	}
}

func liveRules() []css.GlobalRule {
	const name = "live"
	return []css.GlobalRule{
		kf("glyph-live-wave", "0%", "opacity: "+faint, "40%", "opacity: 1", "100%", "opacity: "+faint),
		kf("glyph-live-dot", "50%", "transform: scale("+swell+")"),
		play(name, `[data-p="dot"]`, "glyph-live-dot", durLoop, easeIn),
		play(name, `[data-p="w1"]`, "glyph-live-wave", durLoop, easeOut, delayStep),
		play(name, `[data-p="w2"]`, "glyph-live-wave", durLoop, easeOut, delayLate),
	}
}
