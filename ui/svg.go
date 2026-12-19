package ui

import (
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
)

// sv builds an SVG element from a compact attribute list ("k=v k=v"); commas
// stand in for spaces inside values.
func sv(tag, attrs string, kids ...h.Item) h.Node {
	f := strings.Fields(attrs)
	items := make([]h.Item, 0, len(f)+len(kids))
	for _, kv := range f {
		if i := strings.IndexByte(kv, '='); i > 0 {
			items = append(items, h.Attr(kv[:i], strings.ReplaceAll(kv[i+1:], ",", " ")))
		}
	}
	return h.Elem(tag, append(items, kids...)...)
}
