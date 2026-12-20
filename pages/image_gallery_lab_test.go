package pages

import (
	"go/parser"
	"go/token"
	"reflect"
	"slices"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func TestImageGalleryLabCodeAndReferenceRows(t *testing.T) {
	l := imageGalleryLab()
	for _, p := range l.params {
		if p.kind == pFlag {
			p.on.Set(true)
		}
	}
	code := l.code(rx.Untracked(), l)
	if _, err := parser.ParseFile(token.NewFileSet(), "", "package p\nfunc _() {\n"+code+"\n}", 0); err != nil {
		t.Fatalf("generated code does not parse: %v\n%s", err, code)
	}
	rows := ImageGalleryRef()
	for _, field := range []string{"Label", "Images", "Columns", "Gap", "Fit", "Selected", "Open", "OnOpen", "OnChange", "OnClose"} {
		if !slices.ContainsFunc(rows, func(row refRow) bool { return row.Name == field }) {
			t.Errorf("reference rows omit %s", field)
		}
	}
	if got := fields(reflect.TypeOf(widgets.ImageGalleryOpts{})); !slices.Equal(got, []string{"Label", "Images", "Columns", "Gap", "Fit", "Selected", "Open", "OnOpen", "OnChange", "OnClose"}) {
		t.Errorf("ImageGallery option fields = %v", got)
	}
}
