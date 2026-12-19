package pages

import (
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
)

// el is a one-call element builder for text-only nodes.
func el(tag string, cls css.Sheet, text string) h.Node { return h.Elem(tag, cls, h.T(text)) }
