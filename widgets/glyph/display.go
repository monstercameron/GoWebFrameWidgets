package glyph

import (
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
)

// Sun is a disc with eight rays.
var Sun = &Symbol{name: "sun", cat: CatDisplay, special: "the rays turn an eighth while the core glows", shapes: sunShapes, rules: sunRules}

func sunShapes() []h.Item {
	return []h.Item{
		c(12, 12, 4, part("core")),
		g("rays",
			p("M12 2.5v2"), p("M12 19.5v2"), p("M2.5 12h2"), p("M19.5 12h2"),
			p("M5.3 5.3l1.4 1.4"), p("M17.3 17.3l1.4 1.4"), p("M5.3 18.7l1.4-1.4"), p("M17.3 6.7l1.4-1.4"),
		),
	}
}

func sunRules() []css.GlobalRule {
	return []css.GlobalRule{
		kf("glyph-sun-rays", "from", "transform: rotate("+neg(turn)+") scale(var(--fw-scale-from)); opacity: var(--fw-opacity-dot)"),
		kf("glyph-sun-core", "50%", "transform: scale("+grow+")"),
		play("sun", `[data-p="rays"]`, "glyph-sun-rays", durSteady, easeOut),
		play("sun", `[data-p="core"]`, "glyph-sun-core", durSteady, easeIn),
	}
}

// Moon is a crescent with a star beside it.
var Moon = &Symbol{name: "moon", cat: CatDisplay, special: "the moon rocks and a star twinkles beside it", shapes: moonShapes, rules: moonRules}

func moonShapes() []h.Item {
	return []h.Item{
		p("M20 14.5A8 8 0 1 1 9.5 4a7 7 0 0 0 10.5 10.5z", part("moon")),
		p("M18 3v3M16.5 4.5h3", part("star"), accent()),
	}
}

func moonRules() []css.GlobalRule {
	return []css.GlobalRule{
		origins("moon", `[data-p="star"]`, 18, 4.5),
		kf("glyph-moon", "30%", "transform: rotate("+neg(tiltSm)+")", "65%", "transform: rotate("+tiltXs+")"),
		play("moon", `[data-p="moon"]`, "glyph-moon", durSteady, easeIn),
		play("moon", `[data-p="star"]`, "glyph-twinkle", durSteady, easeIn, delayBeat),
	}
}

// Contrast is a ring whose filled half turns over.
var Contrast = &Symbol{name: "contrast", cat: CatDisplay, special: "the filled half turns over", shapes: contrastShapes, rules: contrastRules}

func contrastShapes() []h.Item {
	return []h.Item{c(12, 12, 9, part("ring")), p("M12 3a9 9 0 0 1 0 18z", part("half"), filled())}
}

func contrastRules() []css.GlobalRule {
	return []css.GlobalRule{
		kf("glyph-contrast", "to", "transform: rotate(360deg)"),
		play("contrast", `[data-p="half"]`, "glyph-contrast", durSteady, easeIn),
	}
}

// Eye is an eye that blinks; while Active a slash strikes it through.
var Eye = &Symbol{name: "eye", cat: CatDisplay, stateful: true, special: "blinks; Active strikes it through", shapes: eyeShapes, rules: eyeRules}

func eyeShapes() []h.Item {
	return []h.Item{
		g("eye",
			p("M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12z"),
			c(12, 12, 3),
		),
		p("M4 4l16 16", part("slash"), accent()),
	}
}

func eyeRules() []css.GlobalRule {
	const name = "eye"
	rules := []css.GlobalRule{
		rest(name, `[data-p="slash"]`, "stroke-dasharray: 1; stroke-dashoffset: 1"),
		kf("glyph-eye-blink", "0%, 70%, 100%", "transform: none", "80%", "transform: scaleY("+lid+")"),
		play(name, `[data-p="eye"]`, "glyph-eye-blink", durSlow, easeIn),
	}
	rules = append(rules, whenActive(name, `[data-p="slash"]`, "stroke-dashoffset: 0", "stroke-dashoffset var(--fw-duration-moderate) var(--fw-ease-out)")...)
	return append(rules, whenActive(name, `[data-p="eye"]`, "opacity: "+dim, "opacity var(--fw-duration-moderate) var(--fw-ease-out)")...)
}
