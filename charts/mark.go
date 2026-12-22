package charts

import (
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
)

// A chart draws its model as a tree of marks: plain descriptions of SVG
// elements. The first model is rendered with the framework, on the server or in
// the browser. Every later one is compared with what is on screen (stage.go), so
// a mark stays the same element while its data changes and can move to its new
// shape. Marks are matched by tag and markKey among their siblings; marks without
// a key are matched in order with the ones that have the same style.

// mark is one SVG element of a model.
type mark struct {
	tag   string
	key   string
	sheet css.Sheet
	attrs []attr
	text  string
	kids  []*mark
	moves bool // this mark and those inside it move to new data; others jump
	draws bool // the entrance reveals it in the reading direction, as a line over time
}

// attr is one attribute. num and shape are set where the value can be moved.
type attr struct {
	name  string
	value string
	num   bool // value is n
	n     float64
	shape shape
}

// attrList is several attributes.
type attrList []attr

// part is something a mark is built from: a style, an attribute, a text, a key,
// a mode or another mark.
type part interface{ add(*mark) }

func (m *mark) add(to *mark)    { to.kids = append(to.kids, m) }
func (a attr) add(to *mark)     { to.attrs = append(to.attrs, a) }
func (l attrList) add(to *mark) { to.attrs = append(to.attrs, l...) }

type (
	markSheet struct{ css.Sheet }
	markText  string
	markKey   string
	markMode  uint8
)

const (
	moving  markMode = iota // see mark.moves
	drawing                 // see mark.draws
)

func (s markSheet) add(to *mark) { to.sheet = s.Sheet }
func (s markText) add(to *mark)  { to.text = string(s) }
func (k markKey) add(to *mark)   { to.key = string(k) }
func (k markMode) add(to *mark) {
	switch k {
	case moving:
		to.moves = true
	case drawing:
		to.draws = true
	}
}

// st styles a mark.
func st(s css.Sheet) part { return markSheet{s} }

func at(k, v string) attr          { return attr{name: k, value: v} }
func atf(k string, v float64) attr { return attr{name: k, value: num(v), num: true, n: finiteOr(v)} }
func atShape(s shape) attr         { return attr{name: "d", value: s.path(), shape: s} }
func atPlace(p pt) attr {
	return attr{name: "transform", value: placeShape{p}.path(), shape: placeShape{p}}
}
func el(tag string, p ...part) *mark { return newMark(tag, p) }
func mGroup(p ...part) *mark         { return newMark("g", p) }
func mLine(p ...part) *mark          { return newMark("line", p) }
func mRect(p ...part) *mark          { return newMark("rect", p) }
func mPath(p ...part) *mark          { return newMark("path", p) }
func mCircle(p ...part) *mark        { return newMark("circle", p) }

// indexKey is the identity of the part of a mark that is number i of its kind.
func indexKey(kind string, i int) markKey { return markKey(kind + strconv.Itoa(i)) }

// datumKey is the identity of the datum at index i: its own key where it has
// one, else its place.
func datumKey(key string, i int) markKey {
	if key != "" {
		return markKey("k" + key)
	}
	return indexKey("i", i)
}

func newMark(tag string, parts []part) *mark {
	m := &mark{tag: tag}
	m.put(parts...)
	return m
}

// put adds parts to the mark.
func (m *mark) put(parts ...part) {
	for _, p := range parts {
		p.add(m)
	}
}

// txt is an SVG text element.
func txt(style part, x, y float64, anchor, s string, more ...part) *mark {
	m := el("text", style, atf("x", x), atf("y", y), at("text-anchor", anchor), at("dominant-baseline", "central"), markText(s))
	m.put(more...)
	return m
}

// seriesAttr is the data-s number of a palette slot (0 to 7).
func seriesAttr(slot int) attr { return at("data-s", slotName(slot)) }

// slotName is the data-s value of a palette slot (0 to 7).
func slotName(slot int) string { return strconv.Itoa(slot%8 + 1) }

// class is the mark's class name.
func (m *mark) class() string {
	if m.sheet == nil {
		return ""
	}
	return m.sheet.ClassName()
}

// node renders the mark with the framework. enter is the data-enter value of the
// marks that draw themselves in, or empty for none.
func (m *mark) node(enter string) h.Node {
	items := make([]h.Item, 0, len(m.attrs)+len(m.kids)+3)
	if m.sheet != nil {
		items = append(items, m.sheet)
	}
	for _, a := range m.attrs {
		items = append(items, a.item())
	}
	if m.draws && enter != "" {
		items = append(items, h.Attr("data-enter", enter))
	}
	for _, k := range m.kids {
		items = append(items, k.node(enter))
	}
	if m.text != "" {
		items = append(items, h.T(m.text))
	}
	switch m.tag {
	case "g":
		return h.G(items...)
	case "path":
		return h.Path(items...)
	case "rect":
		return h.SVGRect(items...)
	case "line":
		return h.Line(items...)
	case "circle":
		return h.Circle(items...)
	}
	return h.Elem(m.tag, items...)
}

// item is the attribute for an element that the framework renders.
func (a attr) item() h.Item { return h.Attr(a.name, a.value) }

// items are the attributes for an element that the framework renders.
func (l attrList) items() []h.Item {
	out := make([]h.Item, len(l))
	for i, a := range l {
		out[i] = a.item()
	}
	return out
}

func finiteOr(v float64) float64 {
	if finite(v) {
		return v
	}
	return 0
}
