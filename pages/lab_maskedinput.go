package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// maskedInputLab displays formatted input and logs canonical values.
func maskedInputLab() *lab {
	return newLab("maskedinput", "MaskedInput", []*param{
		textParam("label", "Label", "Reference number", false).in("content"),
		textParam("mask", "Mask", "9999-9999", true).in("content"),
		browser(onFocus, false), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
		callback("onInput", "OnInput"), callback("onComplete", "OnComplete"),
	}, func(ctx context.Context, l *lab) h.Node {
		o := kit.MaskedInputOpts{Common: l.common(), Label: l.text("label"), Mask: l.s("mask"), Value: rx.New("")}
		if l.b("onInput") {
			o.OnInput = l.logValue("OnInput")
		}
		if l.b("onComplete") {
			o.OnComplete = l.logValue("OnComplete")
		}
		return kit.MaskedInput(ctx, o)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Mask", strconv.Quote(l.sT(t, "mask")))
		g.add("Value", "value // *rx.Signal[string]")
		l.addCallback(t, g, "onInput", "OnInput", "func(raw string) { /* canonical value */ }")
		l.addCallback(t, g, "onComplete", "OnComplete", "func(raw string) { /* accepted code complete */ }")
		return g.render("kit.MaskedInput(ctx, kit.MaskedInputOpts")
	})
}
