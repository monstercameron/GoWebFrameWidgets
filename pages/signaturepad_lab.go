package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// signaturePadLab demonstrates the signature drawing and typed-name alternatives.
func signaturePadLab() *lab {
	return newLab("signaturepad", "SignaturePad", []*param{
		textParam("label", "Label", "Approve the inspection", false).in("content"),
		textParam("nameLabel", "NameLabel", "Typed name", false).in("content"),
		textParam("name", "Name", "Morgan Lee", true).in("content"),
		callback("onChange", "OnChange"), callback("onNameChange", "OnNameChange"), callback("onExport", "OnExport"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		value := rx.NewEqual([]kit.SignatureStroke{{{X: 100, Y: 190}, {X: 170, Y: 90}, {X: 250, Y: 210}}}, nil)
		name := rx.New(l.s("name"))
		o := kit.SignaturePadOpts{Common: l.common(), Label: l.text("label"), NameLabel: l.text("nameLabel"), Name: name, Value: value}
		if l.b("onChange") {
			o.OnChange = func(v []kit.SignatureStroke) { l.logf("OnChange(" + strconv.Itoa(len(v)) + " strokes)") }
		}
		if l.b("onNameChange") {
			o.OnNameChange = l.logValue("OnNameChange")
		}
		if l.b("onExport") {
			o.OnExport = func(svg string) { l.logf("OnExport(" + strconv.Itoa(len(svg)) + " bytes)") }
		}
		return h.Div(ds.ColStack, kit.SignaturePad(ctx, o), readout(ctx, func(t *rx.Track) string { return strconv.Itoa(len(value.Get(t))) + " strokes" }))
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("NameLabel", quote(l.sT(t, "nameLabel")))
		g.add("Name", "name // *rx.Signal[string]")
		g.add("Value", "strokes // *rx.Signal[[]kit.SignatureStroke]")
		l.addCallback(t, g, "onChange", "OnChange", "func(strokes []kit.SignatureStroke) { /* persist signature */ }")
		l.addCallback(t, g, "onNameChange", "OnNameChange", "func(name string) { /* keep the accessible alternative */ }")
		l.addCallback(t, g, "onExport", "OnExport", "func(svg string) { /* save the SVG */ }")
		return g.render("kit.SignaturePad(ctx, kit.SignaturePadOpts")
	})
}

// signaturePadReferenceRows documents every SignaturePad option.
func signaturePadReferenceRows() map[string][]refRow {
	return map[string][]refRow{"signaturepad": {
		{"Label", "kit.Text", "kit.Msg(\"kit.signature.label\")", "Visible and accessible name of the drawing surface.", "label"},
		{"NameLabel", "kit.Text", "kit.Msg(\"kit.signature.name\")", "Accessible label for the typed-name alternative.", "nameLabel"},
		{"Name", "*rx.Signal[string]", "empty", "Typed-name alternative, included in SVG export.", "name"},
		{"Value", "*rx.Signal[[]kit.SignatureStroke]", "empty", "Ordered normalized strokes, scaled to a 1000 by 667 logical surface.", ""},
		{"OnChange", "func([]kit.SignatureStroke)", "nil", "Called when a stroke completes, is undone or is cleared.", "onChange"},
		{"OnNameChange", "func(string)", "nil", "Called for each typed-name edit and when clear resets it.", "onNameChange"},
		{"OnExport", "func(string)", "nil", "Receives SVG on export; the default action copies it to the clipboard.", "onExport"},
	}}
}
