//go:build !js || !wasm

package charts

import (
	"slices"

	"github.com/monstercameron/GoWebFrameWerks/h"
)

// retained is false off the browser, where there is no page to update: a server
// renders a chart once, and testkit renders the marks again for every model.
const retained = false

// elem stands in for an SVG element, so that the tests can watch a stage work.
type elem struct{ *fakeElem }

type fakeElem struct {
	tag, content string
	attrs        map[string]string
	kids         []*fakeElem
	parent       *fakeElem
	writes       int // attributes written, text included
}

func elemOf(*h.ElRef) (elem, bool) { return elem{}, false }

func (e *fakeElem) set(name, value string) { e.writes++; e.attrs[name] = value }
func (e *fakeElem) unset(name string)      { e.writes++; delete(e.attrs, name) }
func (e *fakeElem) text(s string)          { e.writes++; e.content = s }

func (e *fakeElem) entering() bool { return false }

func (e *fakeElem) remove() {
	if p := e.parent; p != nil {
		p.kids = slices.DeleteFunc(p.kids, func(k *fakeElem) bool { return k == e })
		e.parent = nil
	}
}

func (e *fakeElem) children() []elem {
	out := make([]elem, len(e.kids))
	for i, k := range e.kids {
		out[i] = elem{k}
	}
	return out
}

func (e *fakeElem) create(tag string) elem {
	return elem{&fakeElem{tag: tag, attrs: map[string]string{}}}
}

func (e *fakeElem) insert(kid elem, before *elem) {
	kid.remove()
	at := len(e.kids)
	if before != nil {
		at = slices.Index(e.kids, before.fakeElem)
	}
	e.kids = slices.Insert(e.kids, at, kid.fakeElem)
	kid.parent = e
}
