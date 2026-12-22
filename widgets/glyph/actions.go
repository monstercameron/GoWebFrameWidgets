package glyph

import (
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
)

// Plus is a cross of two strokes that turns a quarter as it grows in.
var Plus = &Symbol{name: "plus", cat: CatActions, special: "turns a quarter as it grows in", shapes: plusShapes, rules: plusRules}

func plusShapes() []h.Item {
	return []h.Item{g("plus", p("M12 5v14"), p("M5 12h14"))}
}

func plusRules() []css.GlobalRule {
	return []css.GlobalRule{
		kf("glyph-plus", "from", "transform: rotate("+neg(quarter)+") scale("+shrink+")", "65%", "transform: rotate("+tiltXs+") scale(var(--fw-scale-pop))"),
		play("plus", `[data-p="plus"]`, "glyph-plus", durBrisk, easeOut),
	}
}

// Copy is two overlapping sheets; the top one slides across.
var Copy = &Symbol{name: "copy", cat: CatActions, special: "the top sheet slides off the one beneath and settles", shapes: copyShapes, rules: copyRules}

func copyShapes() []h.Item {
	return []h.Item{
		p("M15 9V6a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v7a2 2 0 0 0 2 2h3", part("back")),
		r(9, 9, 11, 11, 2, part("front")),
	}
}

func copyRules() []css.GlobalRule {
	return []css.GlobalRule{
		kf("glyph-copy", "from", "transform: translate("+neg(reach)+", "+neg(reach)+")", "70%", "transform: translate("+nudge+", "+nudge+")"),
		play("copy", `[data-p="front"]`, "glyph-copy", durBrisk, easeOut),
	}
}

// Download is a tray with an arrow that drops into it.
var Download = &Symbol{name: "download", cat: CatActions, special: "the arrow drops into the tray", shapes: downloadShapes, rules: downloadRules}

func downloadShapes() []h.Item {
	return []h.Item{
		p("M4 15v3a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-3", part("tray")),
		g("arrow", p("M12 4v11"), p("M7 10l5 5 5-5")),
	}
}

func downloadRules() []css.GlobalRule {
	return []css.GlobalRule{
		kf("glyph-download", "from", "transform: translateY("+neg(reach)+"); opacity: 0", "60%", "transform: translateY("+shift+"); opacity: 1"),
		play("download", `[data-p="arrow"]`, "glyph-download", durSteady, easeOut),
	}
}

// Upload is a tray with an arrow that lifts out of it and returns.
var Upload = &Symbol{name: "upload", cat: CatActions, special: "the arrow lifts out of the tray and returns", shapes: uploadShapes, rules: uploadRules}

func uploadShapes() []h.Item {
	return []h.Item{
		p("M4 15v3a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-3", part("tray")),
		g("arrow", p("M12 15V4"), p("M7 9l5-5 5 5")),
	}
}

func uploadRules() []css.GlobalRule {
	return []css.GlobalRule{
		kf("glyph-upload", "45%", "transform: translateY("+neg(throw)+"); opacity: 0", "46%", "transform: translateY("+throw+"); opacity: 0", "to", "transform: none; opacity: 1"),
		play("upload", `[data-p="arrow"]`, "glyph-upload", durSteady, easeIn),
	}
}

// Share is one source node linked to two others.
var Share = &Symbol{name: "share", cat: CatActions, special: "the links draw out from the source to each node", shapes: shareShapes, rules: shareRules}

func shareShapes() []h.Item {
	return []h.Item{
		c(6, 12, 2.5, part("src"), accent()),
		c(18, 5, 2.5, part("n1")), c(18, 19, 2.5, part("n2")),
		p("M8.2 10.7l7.6-4.4", part("link")), p("M8.2 13.3l7.6 4.4", part("link")),
	}
}

func shareRules() []css.GlobalRule {
	return []css.GlobalRule{
		drawable("share", `[data-p="link"]`),
		kf("glyph-share-node", "from", "transform: scale(0)"),
		origins("share", `[data-p="n1"]`, 18, 5), origins("share", `[data-p="n2"]`, 18, 19),
		play("share", `[data-p="link"]`, "glyph-draw-part", durBrisk, easeOut, "both"),
		play("share", `:is([data-p="n1"], [data-p="n2"])`, "glyph-share-node", durQuick, spring, delayBeat, "both"),
	}
}

// Edit is a pencil with a line drawn under it.
var Edit = &Symbol{name: "edit", cat: CatActions, special: "the pencil scribbles and the line draws under it", shapes: editShapes, rules: editRules}

func editShapes() []h.Item {
	return []h.Item{
		g("pencil", p("M15.5 4.5a2.12 2.12 0 0 1 3 3L8 18l-4 1 1-4z"), p("M13.5 6.5l3 3")),
		p("M13 20h7", part("line"), accent()),
	}
}

func editRules() []css.GlobalRule {
	return []css.GlobalRule{
		drawable("edit", `[data-p="line"]`),
		origins("edit", `[data-p="pencil"]`, 5, 19),
		kf("glyph-edit", "25%", "transform: rotate("+neg(tiltSm)+")", "50%", "transform: rotate("+tiltXs+")", "75%", "transform: rotate("+neg(tiltXs)+")"),
		play("edit", `[data-p="pencil"]`, "glyph-edit", durSteady, easeIn),
		play("edit", `[data-p="line"]`, "glyph-draw-part", durBrisk, easeOut, delayBeat, "both"),
	}
}

// Trash is a bin with a lid on a hinge.
var Trash = &Symbol{name: "trash", cat: CatActions, special: "the lid lifts on its hinge and settles", shapes: trashShapes, rules: trashRules}

func trashShapes() []h.Item {
	return []h.Item{
		g("lid", p("M4 7h16"), p("M9 7V4.5h6V7")),
		p("M6 7l1 13h10l1-13", part("can")),
		p("M10 11v5.5M14 11v5.5", part("slots")),
	}
}

func trashRules() []css.GlobalRule {
	return []css.GlobalRule{
		origins("trash", `[data-p="lid"]`, 20, 7),
		kf("glyph-trash", "35%, 55%", "transform: translateY("+neg(shift)+") rotate("+tilt+")", "80%", "transform: rotate("+neg(tiltXs)+")"),
		play("trash", `[data-p="lid"]`, "glyph-trash", durSteady, easeIn),
	}
}

// Refresh is two arrows chasing round a ring.
var Refresh = &Symbol{name: "refresh", cat: CatActions, special: "a full turn that overshoots and settles", shapes: refreshShapes, rules: refreshRules}

func refreshShapes() []h.Item {
	return []h.Item{g("ring",
		p("M19.5 9A8 8 0 0 0 5 7.5"), p("M5 3.5v4h4"),
		p("M4.5 15A8 8 0 0 0 19 16.5"), p("M19 20.5v-4h-4"),
	)}
}

func refreshRules() []css.GlobalRule {
	return []css.GlobalRule{
		kf("glyph-refresh", "to", "transform: rotate(360deg)"),
		play("refresh", `[data-p="ring"]`, "glyph-refresh", durSteady, spring),
	}
}
