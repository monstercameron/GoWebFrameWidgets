package glyph

import (
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
)

// Wallet is a folded billfold with a clasp dot.
var Wallet = &Symbol{name: "wallet", cat: CatFinance, special: "the clasp snaps in as the body settles", shapes: walletShapes, rules: walletRules}

func walletShapes() []h.Item {
	return []h.Item{
		p("M19 7V5a2 2 0 0 0-2-2H5a2 2 0 0 0 0 4h14a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5", part("body")),
		c(16.5, 13.5, 1.2, part("clasp"), filled(), accent()),
	}
}

func walletRules() []css.GlobalRule {
	return []css.GlobalRule{
		origins("wallet", `[data-p="clasp"]`, 16.5, 13.5),
		kf("glyph-wallet-body", "40%", "transform: translateY("+neg(nudge)+")"),
		play("wallet", `[data-p="body"]`, "glyph-wallet-body", durBrisk, easeOut),
		play("wallet", `[data-p="clasp"]`, "glyph-pop-part", durBrisk, spring, delayStep, "both"),
	}
}

// Pie is a chart disc with one slice pulled out.
var Pie = &Symbol{name: "pie", cat: CatFinance, special: "the slice pops out from the disc", shapes: pieShapes, rules: pieRules}

func pieShapes() []h.Item {
	return []h.Item{
		p("M21 12A9 9 0 1 1 12 3v9z", part("disc")),
		p("M15 3.6A9 9 0 0 1 20.4 9H15z", part("slice"), accent()),
	}
}

func pieRules() []css.GlobalRule {
	return []css.GlobalRule{
		kf("glyph-pie-slice", "45%", "transform: translate("+shift+", "+neg(shift)+")"),
		play("pie", `[data-p="slice"]`, "glyph-pie-slice", durSteady, easeOut),
	}
}

// Target is concentric rings around a centre dot.
var Target = &Symbol{name: "target", cat: CatFinance, special: "the rings tighten and the centre pops", shapes: targetShapes, rules: targetRules}

func targetShapes() []h.Item {
	return []h.Item{
		c(12, 12, 9, part("outer")),
		c(12, 12, 5.5, part("middle")),
		c(12, 12, 2, part("centre"), filled(), accent()),
	}
}

func targetRules() []css.GlobalRule {
	return []css.GlobalRule{
		kf("glyph-target-ring", "from", "transform: scale("+grow+"); opacity: "+dim),
		play("target", `[data-p="outer"]`, "glyph-target-ring", durBrisk, easeOut, "both"),
		play("target", `[data-p="middle"]`, "glyph-target-ring", durBrisk, easeOut, delayStep, "both"),
		play("target", `[data-p="centre"]`, "glyph-pop-part", durBrisk, spring, delayBeat, "both"),
	}
}

// Card is a payment card with a magnetic stripe.
var Card = &Symbol{name: "card", cat: CatFinance, special: "the card tilts slightly as the stripe draws", shapes: cardShapes, rules: cardRules}

func cardShapes() []h.Item {
	return []h.Item{
		r(3, 5.5, 18, 13, 2, part("frame")),
		p("M3 10h18", part("stripe"), accent()),
		p("M7 15h4", part("digits")),
	}
}

func cardRules() []css.GlobalRule {
	return []css.GlobalRule{
		drawable("card", `[data-p="stripe"]`),
		kf("glyph-card-tilt", "40%", "transform: rotate("+neg(tiltXs)+")", "75%", "transform: rotate("+tiltXs+")"),
		play("card", `[data-p="frame"]`, "glyph-card-tilt", durSteady, easeIn),
		play("card", `[data-p="stripe"]`, "glyph-draw-part", durBrisk, easeOut, "both"),
	}
}

// Flag is a goal pennant on a mast.
var Flag = &Symbol{name: "flag", cat: CatFinance, special: "the pennant ripples from the mast", shapes: flagShapes, rules: flagRules}

func flagShapes() []h.Item {
	return []h.Item{
		p("M5 21V4", part("mast")),
		p("M5 5h12l-2.5 4L17 13H5", part("pennant"), accent()),
	}
}

func flagRules() []css.GlobalRule {
	return []css.GlobalRule{
		origins("flag", `[data-p="pennant"]`, 5, 9),
		kf("glyph-flag-wave", "35%", "transform: skewY("+tiltSm+")", "70%", "transform: skewY("+neg(tiltXs)+")"),
		play("flag", `[data-p="pennant"]`, "glyph-flag-wave", durSteady, easeIn),
	}
}

// Coins is a pair of overlapping coins.
var Coins = &Symbol{name: "coins", cat: CatFinance, special: "the front coin hops lightly above the back one", shapes: coinsShapes, rules: coinsRules}

func coinsShapes() []h.Item {
	return []h.Item{
		c(9.5, 10.5, 6, part("back")),
		p("M15.8 8.2a6 6 0 1 1-6.6 10.3", part("front"), accent()),
	}
}

func coinsRules() []css.GlobalRule {
	return []css.GlobalRule{
		kf("glyph-coins-hop", "40%", "transform: translateY("+neg(shift)+")"),
		play("coins", `[data-p="front"]`, "glyph-coins-hop", durBrisk, easeOut),
	}
}

// Sprout is a seedling with two leaves.
var Sprout = &Symbol{name: "sprout", cat: CatFinance, special: "the stem rises and the leaves open out", shapes: sproutShapes, rules: sproutRules}

func sproutShapes() []h.Item {
	return []h.Item{
		p("M12 20v-8", part("stem")),
		p("M12 13C12 8 15.5 5 20 5c0 4.5-3 8-8 8z", part("right"), accent()),
		p("M12 15C12 11 9 8.5 4.5 8.5c0 4 3 6.5 7.5 6.5z", part("left")),
	}
}

func sproutRules() []css.GlobalRule {
	return []css.GlobalRule{
		origins("sprout", `[data-p="stem"]`, 12, 20),
		origins("sprout", `[data-p="right"]`, 12, 13),
		origins("sprout", `[data-p="left"]`, 12, 15),
		kf("glyph-sprout-stem", "from", "transform: scaleY(0)"),
		kf("glyph-sprout-leaf", "from", "transform: scale(0)"),
		play("sprout", `[data-p="stem"]`, "glyph-sprout-stem", durBrisk, easeOut, "both"),
		play("sprout", `[data-p="left"]`, "glyph-sprout-leaf", durBrisk, spring, delayStep, "both"),
		play("sprout", `[data-p="right"]`, "glyph-sprout-leaf", durBrisk, spring, delayBeat, "both"),
	}
}

// Heart is a rounded heart.
var Heart = &Symbol{name: "heart", cat: CatFinance, special: "the heart beats once", shapes: heartShapes, rules: heartRules}

func heartShapes() []h.Item {
	return []h.Item{
		p("M12 20 s-7.5-4.8-7.5-10A4.5 4.5 0 0 1 12 6.8 4.5 4.5 0 0 1 19.5 10c0 5.2-7.5 10-7.5 10z", part("body"), accent()),
	}
}

func heartRules() []css.GlobalRule {
	return []css.GlobalRule{
		kf("glyph-heart-beat", "25%", "transform: scale("+grow+")", "45%", "transform: scale(1)", "65%", "transform: scale("+grow+")"),
		play("heart", `[data-p="body"]`, "glyph-heart-beat", durSteady, easeOut),
	}
}

// Tag is a label tag with a tie hole.
var Tag = &Symbol{name: "tag", cat: CatFinance, special: "the tag swings slightly from its hole", shapes: tagShapes, rules: tagRules}

func tagShapes() []h.Item {
	return []h.Item{
		g("tag",
			p("M3.5 12.5V5.5a2 2 0 0 1 2-2h7l8 8-8.5 8.5z"),
			c(8, 8, 1.3, filled(), accent()),
		),
	}
}

func tagRules() []css.GlobalRule {
	return []css.GlobalRule{
		origins("tag", `[data-p="tag"]`, 8, 8),
		kf("glyph-tag-swing", "30%", "transform: rotate("+tiltSm+")", "65%", "transform: rotate("+neg(tiltXs)+")"),
		play("tag", `[data-p="tag"]`, "glyph-tag-swing", durSteady, easeIn),
	}
}

// People is a pair of silhouettes representing a household or shared account.
var People = &Symbol{name: "people", cat: CatFinance, special: "the second person steps in beside the first", shapes: peopleShapes, rules: peopleRules}

func peopleShapes() []h.Item {
	return []h.Item{
		g("lead",
			c(9, 8.5, 3),
			p("M3.5 19.5a5.5 5.5 0 0 1 11 0"),
		),
		g("peer",
			c(16.5, 9.5, 2.3, accent()),
			p("M14.8 19.5h5.7a4.2 4.2 0 0 0-5.4-4", accent()),
		),
	}
}

func peopleRules() []css.GlobalRule {
	return []css.GlobalRule{
		kf("glyph-people-peer", "from", "transform: translateX("+neg(shift)+"); opacity: 0"),
		play("people", `[data-p="peer"]`, "glyph-people-peer", durBrisk, easeOut, delayStep, "both"),
	}
}
