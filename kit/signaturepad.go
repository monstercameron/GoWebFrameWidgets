package kit

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
)

// SignaturePoint is one point in a signature stroke, in the pad's 1000 by 667
// logical coordinate space.
type SignaturePoint struct {
	X float64 // horizontal position in the logical surface
	Y float64 // vertical position in the logical surface
	// Pressure is the normalized pointer pressure in the range [0, 1].
	Pressure float64
}

// SignatureStroke is an ordered set of pointer samples from one stroke.
type SignatureStroke []SignaturePoint

// SignaturePadOpts parameterises SignaturePad.
type SignaturePadOpts struct {
	Common
	Label Text // visible and accessible drawing-surface name
	// NameLabel labels the keyboard-accessible typed-name field.
	NameLabel Text
	// Name stores the typed-name alternative and is included in SVG export.
	Name *rx.Signal[string]
	// Value stores ordered pointer strokes in the logical surface coordinates.
	Value *rx.Signal[[]SignatureStroke]
	// OnChange reports completed, undone or cleared strokes.
	OnChange func([]SignatureStroke)
	// OnNameChange reports typed-name edits and a clear action.
	OnNameChange func(string)
	// OnExport receives SVG on export activation. When nil, SVG is copied to the clipboard.
	OnExport func(string)
}

var signaturePadSheet = ds.Lazy{Build: func() css.Sheet {
	return SizedSheet(css.Decls("display: grid; width: 100%; min-width: 0; gap: var(--fw-space-sm); color: var(--fw-fg)"))
}}

var signaturePadCanvas = ds.Lazy{Build: func() css.Sheet {
	return SizedSheet(css.Decls("display: block; width: 100%; aspect-ratio: var(--fw-ratio-well); min-height: var(--fw-touch-target); overflow: hidden; border: var(--fw-line-default); border-radius: var(--fw-radius-sm); background: var(--fw-surface); color: var(--fw-fg); touch-action: none; cursor: crosshair"),
		css.Disabled(css.Decls("opacity: var(--fw-opacity-disabled); cursor: not-allowed")))
}}

// SignaturePad renders a pointer signature surface and a keyboard-accessible
// typed-name alternative. Its SVG value stays portable across SSR and Wasm.
func SignaturePad(ctx context.Context, o SignaturePadOpts) h.Node {
	if o.Value == nil {
		o.Value = rx.NewEqual([]SignatureStroke(nil), nil)
	}
	if o.Name == nil {
		o.Name = rx.New("")
	}
	id := o.ElementID(ctx, "signature")
	canvasID := id + "-drawing"
	if o.Label.Zero() {
		o.Label = Msg("kit.signature.label")
	}
	if o.NameLabel.Zero() {
		o.NameLabel = Msg("kit.signature.name")
	}
	var ref *h.ElRef
	activePointer := -1
	active := false
	changed := func() { emit(o.OnChange, cloneSignatureStrokes(o.Value.Peek())) }
	point := func(e h.Event) SignaturePoint {
		if ref == nil {
			return SignaturePoint{}
		}
		return signaturePointAt(e.ClientX(), e.ClientY(), ref.BoundingRect(), e.Pressure())
	}
	start := func(e h.Event) {
		if o.IsDisabled(rx.Untracked()) || !e.IsPrimaryButton() || active {
			return
		}
		active, activePointer = true, e.PointerID()
		ref.SetPointerCapture(activePointer)
		strokes := cloneSignatureStrokes(o.Value.Peek())
		strokes = append(strokes, SignatureStroke{point(e)})
		o.Value.Set(strokes)
		e.PreventDefault()
	}
	move := func(e h.Event) {
		if !active || e.PointerID() != activePointer {
			return
		}
		strokes := cloneSignatureStrokes(o.Value.Peek())
		if len(strokes) == 0 {
			return
		}
		last := len(strokes) - 1
		strokes[last] = append(strokes[last], point(e))
		o.Value.Set(strokes)
	}
	finish := func(e h.Event) {
		if !active || e.PointerID() != activePointer {
			return
		}
		active, activePointer = false, -1
		if e.Type() == "pointercancel" {
			o.Value.Set(signatureCancel(o.Value.Peek()))
			changed()
			return
		}
		changed()
	}
	path := func(t *rx.Track) string { return signaturePath(o.Value.Get(t)) }
	ariaLabel := o.Label.Getter(ctx)
	if !o.AriaLabel.Zero() {
		ariaLabel = o.AriaLabel.Getter(ctx)
	}
	canvasItems := []h.Item{signaturePadCanvas.Sheet(), h.ID(canvasID), o.SizeAttr(), h.Attr("viewBox", "0 0 1000 667"), h.Attr("preserveAspectRatio", "none"), h.Attr("role", "img"), h.BindAttr("aria-label", ariaLabel), describedBy(id, o.Common, false, id+"-hint"), h.OnMount(func(_ context.Context, el *h.ElRef) { ref = el }), h.OnPointerDown(start), h.OnPointerMove(move), h.OnPointerUp(finish), h.OnLostPointerCapture(finish), h.OnPointerCancel(finish)}
	if o.Disabled != nil {
		canvasItems = append(canvasItems, h.BindAttr("aria-disabled", boolStr(o.Disabled)))
	}
	canvas := h.Svg(append(canvasItems,
		h.Path(h.BindAttr("d", path), h.Attr("fill", "none"), h.Attr("stroke", "currentColor"), h.Attr("stroke-width", "3"), h.Attr("stroke-linecap", "round"), h.Attr("stroke-linejoin", "round")))...)
	edits := rx.New(0)
	undo := Button(ctx, ButtonOpts{Common: Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: func(t *rx.Track) bool { return o.IsDisabled(t) || len(o.Value.Get(t)) == 0 }}, Label: Msg("kit.signature.undo"), Variant: Secondary, OnClick: func() {
		strokes := cloneSignatureStrokes(o.Value.Peek())
		if len(strokes) == 0 {
			return
		}
		o.Value.Set(strokes[:len(strokes)-1])
		edits.Set(edits.Peek() + 1)
		changed()
	}})
	clear := Button(ctx, ButtonOpts{Common: Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: func(t *rx.Track) bool { return o.IsDisabled(t) || len(o.Value.Get(t)) == 0 && o.Name.Get(t) == "" }}, Label: Msg("kit.signature.clear"), Variant: Ghost, OnClick: func() {
		o.Value.Set([]SignatureStroke(nil))
		o.Name.Set("")
		edits.Set(edits.Peek() + 1)
		changed()
		emit(o.OnNameChange, "")
	}})
	export := Button(ctx, ButtonOpts{Common: Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled}, Label: Msg("kit.signature.export"), Variant: Secondary, OnClick: func() {
		svg := signatureSVG(o.Value.Peek(), o.Name.Peek())
		if o.OnExport != nil {
			o.OnExport(svg)
			return
		}
		ds.Copy(svg, nil)
	}})
	name := TextField(ctx, TextFieldOpts{Common: Common{ID: id + "-name", Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled}, Label: o.NameLabel, Value: o.Name, OnInput: o.OnNameChange})
	root := []h.Item{signaturePadSheet.Sheet(), h.ID(id)}
	root = append(root, o.Attrs...)
	root = append(root, fieldLabel(ctx, canvasID, o.Label, false), canvas, h.P(ds.Muted, feedback.Change(o.Common, edits.Get, "fade"), h.ID(id+"-hint"), Msg("kit.signature.hint").Node(ctx)), descNode(ctx, id, o.Common), h.Div(fieldRow.Sheet(), undo, clear, export), name)
	root = append(root, o.MotionItems()...)
	return o.Themed(h.Div(root...), true)
}

func cloneSignatureStrokes(in []SignatureStroke) []SignatureStroke {
	out := make([]SignatureStroke, len(in))
	for i := range in {
		out[i] = append(SignatureStroke(nil), in[i]...)
	}
	return out
}

func signaturePointAt(clientX, clientY float64, rect h.Rect, pressure float64) SignaturePoint {
	if rect.Width <= 0 || rect.Height <= 0 {
		return SignaturePoint{}
	}
	return SignaturePoint{
		X:        clampSignature((clientX-rect.Left)/rect.Width*1000, 0, 1000),
		Y:        clampSignature((clientY-rect.Top)/rect.Height*667, 0, 667),
		Pressure: clampSignature(pressure, 0, 1),
	}
}

func signatureCancel(strokes []SignatureStroke) []SignatureStroke {
	out := cloneSignatureStrokes(strokes)
	if len(out) == 0 {
		return out
	}
	return out[:len(out)-1]
}

func clampSignature(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func signaturePath(strokes []SignatureStroke) string {
	var b strings.Builder
	for _, stroke := range strokes {
		if len(stroke) == 0 {
			continue
		}
		b.WriteByte('M')
		b.WriteString(strconv.FormatFloat(stroke[0].X, 'f', 2, 64))
		b.WriteByte(' ')
		b.WriteString(strconv.FormatFloat(stroke[0].Y, 'f', 2, 64))
		for _, p := range stroke[1:] {
			b.WriteByte('L')
			b.WriteString(strconv.FormatFloat(p.X, 'f', 2, 64))
			b.WriteByte(' ')
			b.WriteString(strconv.FormatFloat(p.Y, 'f', 2, 64))
		}
	}
	return b.String()
}

func signatureSVG(strokes []SignatureStroke, name string) string {
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1000 667"><path d="` + signaturePath(strokes) + `" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"/><text x="12" y="640">` + strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;").Replace(name) + `</text></svg>`
}
