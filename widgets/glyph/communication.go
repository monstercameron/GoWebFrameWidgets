package glyph

import (
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
)

// Mail is an envelope whose flap opens and closes.
var Mail = &Symbol{name: "mail", cat: CatCommunication, special: "the flap opens and closes", shapes: mailShapes, rules: mailRules}

func mailShapes() []h.Item {
	return []h.Item{r(3, 5, 18, 14, 2, part("env")), p("M3.5 7l8.5 6 8.5-6", part("flap"))}
}

func mailRules() []css.GlobalRule {
	return []css.GlobalRule{
		origins("mail", `[data-p="flap"]`, 12, 7),
		kf("glyph-mail", "35%, 60%", "transform: scaleY("+neg(flap)+")"),
		play("mail", `[data-p="flap"]`, "glyph-mail", durSteady, easeIn),
	}
}

// Chat is a speech bubble whose three dots bounce in turn.
var Chat = &Symbol{name: "chat", cat: CatCommunication, special: "the typing dots bounce in turn", shapes: chatShapes, rules: chatRules}

func chatShapes() []h.Item {
	return []h.Item{
		p("M4 5.5A1.5 1.5 0 0 1 5.5 4h13A1.5 1.5 0 0 1 20 5.5v10a1.5 1.5 0 0 1-1.5 1.5H9l-5 4z", part("bubble")),
		c(8.5, 10.5, 1, part("d1"), filled(), accent()),
		c(12, 10.5, 1, part("d2"), filled(), accent()),
		c(15.5, 10.5, 1, part("d3"), filled(), accent()),
	}
}

func chatRules() []css.GlobalRule {
	return []css.GlobalRule{
		kf("glyph-chat-dot", "0%, 60%, 100%", "transform: none", "30%", "transform: translateY("+neg(shift)+")"),
		play("chat", `[data-p="d1"]`, "glyph-chat-dot", durSteady, easeIn),
		play("chat", `[data-p="d2"]`, "glyph-chat-dot", durSteady, easeIn, delayStep),
		play("chat", `[data-p="d3"]`, "glyph-chat-dot", durSteady, easeIn, delayLate),
	}
}

// Send is a paper plane. It mirrors in right-to-left locales.
var Send = &Symbol{name: "send", cat: CatCommunication, mirror: true, special: "the plane flies off and a new one glides in", shapes: sendShapes, rules: sendRules}

func sendShapes() []h.Item {
	return []h.Item{g("plane", p("M21 3l-6.5 18-4-7.5-7.5-4z"), p("M21 3 10.5 13.5"))}
}

func sendRules() []css.GlobalRule {
	return []css.GlobalRule{
		kf("glyph-send", "40%", "transform: translate("+reach+", "+neg(reach)+"); opacity: 0", "41%", "transform: translate("+neg(reach)+", "+reach+"); opacity: 0", "to", "transform: none; opacity: 1"),
		play("send", `[data-p="plane"]`, "glyph-send", durSteady, easeIn),
	}
}

// Link is two chain links that pull apart and snap back.
var Link = &Symbol{name: "link", cat: CatCommunication, special: "the links pull apart and snap back together", shapes: linkShapes, rules: linkRules}

func linkShapes() []h.Item {
	return []h.Item{
		p("M10 13.5a4 4 0 0 0 6 .4l3-3a4 4 0 0 0-5.7-5.7l-1.6 1.6", part("a")),
		p("M14 10.5a4 4 0 0 0-6-.4l-3 3a4 4 0 0 0 5.7 5.7l1.6-1.6", part("b")),
	}
}

func linkRules() []css.GlobalRule {
	return []css.GlobalRule{
		kf("glyph-link-a", "40%", "transform: translate("+shift+", "+neg(shift)+")"),
		kf("glyph-link-b", "40%", "transform: translate("+neg(shift)+", "+shift+")"),
		play("link", `[data-p="a"]`, "glyph-link-a", durSteady, spring),
		play("link", `[data-p="b"]`, "glyph-link-b", durSteady, spring),
	}
}

// Bell is a bell whose clapper lags and whose unread dot pops.
var Bell = &Symbol{name: "bell", cat: CatCommunication, special: "the bell swings, the clapper lags and the dot pops", shapes: bellShapes, rules: bellRules}

func bellShapes() []h.Item {
	return []h.Item{
		p("M6 16v-5a6 6 0 0 1 12 0v5l1.5 2h-15z", part("bell")),
		p("M10 20.5a2 2 0 0 0 4 0", part("clapper")),
		c(18, 5, 2.25, part("dot"), filled(), accent()),
	}
}

func bellRules() []css.GlobalRule {
	return []css.GlobalRule{
		origins("bell", `:is([data-p="bell"], [data-p="clapper"])`, 12, 4),
		origins("bell", `[data-p="dot"]`, 18, 5),
		kf("glyph-bell", "15%", "transform: rotate("+tilt+")", "35%", "transform: rotate("+neg(tilt)+")", "55%", "transform: rotate("+tiltSm+")", "75%", "transform: rotate("+neg(tiltXs)+")"),
		kf("glyph-bell-dot", "from", "transform: scale(0)", "70%", "transform: scale("+swell+")"),
		play("bell", `[data-p="bell"]`, "glyph-bell", durSteady, easeOut),
		play("bell", `[data-p="clapper"]`, "glyph-bell", durSteady, easeOut, delayStep),
		play("bell", `[data-p="dot"]`, "glyph-bell-dot", durBrisk, spring, delayLate, "both"),
	}
}
