package pages

import (
	"go/parser"
	"go/token"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/rx"
)

func TestBoardAndSortableListLabsGenerateGo(t *testing.T) {
	for _, l := range []*lab{sortableListLab(), boardLab()} {
		t.Run(l.id, func(t *testing.T) {
			code := l.code(rx.Untracked(), l)
			if _, err := parser.ParseFile(token.NewFileSet(), "", "package example\nfunc _() {\n"+code+"\n}", 0); err != nil {
				t.Fatalf("generated code does not parse: %v\n%s", err, code)
			}
		})
	}
}
