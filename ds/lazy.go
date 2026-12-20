package ds

import (
	"sync"

	"github.com/monstercameron/GoWebFrameWerks/css"
)

// Lazy is a style sheet built the first time it is used. Declare a
// component's sheets as package variables of this type:
//
//	var cCard = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("display: grid")) }}
//
// and use cCard.Sheet() where the sheet goes. A Lazy variable needs no code at
// start-up, so the linker drops every sheet whose component the application
// never renders, and an app pays only for the components it uses. A sheet
// built with css.Style in a plain package variable is compiled at start-up and
// always linked.
type Lazy struct {
	// Build makes the sheet. It runs once, on the first call to Sheet.
	Build func() css.Sheet

	once  sync.Once
	sheet css.Sheet
}

// Sheet returns the sheet, building it on the first call. It is safe to call
// from concurrent server renders.
func (l *Lazy) Sheet() css.Sheet {
	l.once.Do(func() { l.sheet = l.Build() })
	return l.sheet
}
