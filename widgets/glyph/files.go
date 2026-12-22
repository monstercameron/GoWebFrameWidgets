package glyph

import (
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
)

// File is a sheet with a folded corner and two lines of writing.
var File = &Symbol{name: "file", cat: CatFiles, special: "the corner folds down and the lines write themselves", shapes: fileShapes, rules: fileRules}

func fileShapes() []h.Item {
	return []h.Item{
		p("M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z", part("sheet")),
		p("M14 3v5h5", part("fold")),
		p("M9 13h6", part("l1"), accent()), p("M9 17h4", part("l2"), accent()),
	}
}

func fileRules() []css.GlobalRule {
	return []css.GlobalRule{
		drawable("file", `:is([data-p="l1"], [data-p="l2"])`),
		origins("file", `[data-p="fold"]`, 16.5, 5.5),
		kf("glyph-file-fold", "from", "transform: scale(0); opacity: 0"),
		play("file", `[data-p="fold"]`, "glyph-file-fold", durQuick, easeOut, "both"),
		play("file", `[data-p="l1"]`, "glyph-draw-part", durQuick, "linear", delayBeat, "both"),
		play("file", `[data-p="l2"]`, "glyph-draw-part", durQuick, "linear", delayLate, "both"),
	}
}

// Folder is a folder whose front opens and closes.
var Folder = &Symbol{name: "folder", cat: CatFiles, special: "the front of the folder opens and closes", shapes: folderShapes, rules: folderRules}

func folderShapes() []h.Item {
	return []h.Item{
		p("M3.5 18.5v-12A1.5 1.5 0 0 1 5 5h4l2 2.5h7.5A1.5 1.5 0 0 1 20 9v2", part("back")),
		p("M3.5 18.5l2.4-6.5A1.5 1.5 0 0 1 7.3 11h13a1 1 0 0 1 .95 1.3l-2 6.3a1.5 1.5 0 0 1-1.4 1H5a1.5 1.5 0 0 1-1.5-1.1z", part("front")),
	}
}

func folderRules() []css.GlobalRule {
	return []css.GlobalRule{
		origins("folder", `[data-p="front"]`, 4, 19.5),
		kf("glyph-folder", "40%, 60%", "transform: skewX("+neg(tiltSm)+") scaleY(var(--fw-scale-flat))"),
		play("folder", `[data-p="front"]`, "glyph-folder", durSteady, easeIn),
	}
}

// Chart is an axis with three bars that grow from the baseline in turn.
var Chart = &Symbol{name: "chart", cat: CatFiles, special: "the bars grow from the baseline in turn", shapes: chartShapes, rules: chartRules}

func chartShapes() []h.Item {
	return []h.Item{
		p("M4 4v16h16", part("axis")),
		p("M8.5 16v-4", part("b1")), p("M12.5 16V8", part("b2"), accent()), p("M16.5 16v-6", part("b3")),
	}
}

func chartRules() []css.GlobalRule {
	return []css.GlobalRule{
		origins("chart", `[data-p="b1"]`, 8.5, 16), origins("chart", `[data-p="b2"]`, 12.5, 16), origins("chart", `[data-p="b3"]`, 16.5, 16),
		kf("glyph-chart", "from", "transform: scaleY(0)"),
		play("chart", `[data-p="b1"]`, "glyph-chart", durBrisk, easeOut, "both"),
		play("chart", `[data-p="b2"]`, "glyph-chart", durBrisk, easeOut, delayStep, "both"),
		play("chart", `[data-p="b3"]`, "glyph-chart", durBrisk, easeOut, delayBeat, "both"),
	}
}

// Calendar is a page with binder rings; today's date pops.
var Calendar = &Symbol{name: "calendar", cat: CatFiles, special: "the rings hop and today's date pops", shapes: calendarShapes, rules: calendarRules}

func calendarShapes() []h.Item {
	return []h.Item{
		r(3.5, 5, 17, 15, 2, part("page")),
		p("M8 3v4M16 3v4", part("rings")),
		p("M3.5 10h17", part("rule")),
		r(13, 13, 3.5, 3.5, 0.8, part("day"), filled(), accent()),
	}
}

func calendarRules() []css.GlobalRule {
	return []css.GlobalRule{
		origins("calendar", `[data-p="day"]`, 14.75, 14.75),
		kf("glyph-calendar-rings", "40%", "transform: translateY("+neg(shift)+")"),
		play("calendar", `[data-p="rings"]`, "glyph-calendar-rings", durBrisk, easeOut),
		play("calendar", `[data-p="day"]`, "glyph-pop-part", durBrisk, spring, delayBeat, "both"),
	}
}

// Clock is a face whose minute hand sweeps an hour while the hour hand steps on.
var Clock = &Symbol{name: "clock", cat: CatFiles, special: "the minute hand sweeps an hour while the hour hand steps on", shapes: clockShapes, rules: clockRules}

func clockShapes() []h.Item {
	return []h.Item{
		c(12, 12, 9, part("face")),
		p("M12 12l3.5 2", part("hour")),
		p("M12 12V6.5", part("minute"), accent()),
	}
}

func clockRules() []css.GlobalRule {
	return []css.GlobalRule{
		kf("glyph-clock-min", "to", "transform: rotate(360deg)"),
		kf("glyph-clock-hour", "from", "transform: rotate("+neg(hand)+")"),
		play("clock", `[data-p="minute"]`, "glyph-clock-min", durSlow, easeIn),
		play("clock", `[data-p="hour"]`, "glyph-clock-hour", durSlow, easeIn),
	}
}
