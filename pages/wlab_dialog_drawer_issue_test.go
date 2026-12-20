package pages

import (
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/rx"
)

func TestDialogLabGeneratesAlertFocusAndFormAction(t *testing.T) {
	l := dialogLab()
	l.byKey["alert"].on.Set(true)
	l.byKey["form"].on.Set(true)
	got := l.code(rx.Untracked(), l)
	for _, want := range []string{"Alert: true", `InitialFocusActionID: "cancel"`, `Form: "demo-form"`, "h.OnSubmit("} {
		if !strings.Contains(got, want) {
			t.Errorf("generated Dialog code lacks %q:\n%s", want, got)
		}
	}
}

func TestDrawerLabChoosesHeightOrWidthByEdge(t *testing.T) {
	l := drawerLab()
	l.byKey["edge"].str.Set("start")
	l.byKey["width"].str.Set("full")
	l.byKey["height"].str.Set("full")
	inline := l.code(rx.Untracked(), l)
	if !strings.Contains(inline, "Width: widgets.WidthFull") || strings.Contains(inline, "Height:") {
		t.Errorf("inline Drawer code = %s, want WidthFull and no Height", inline)
	}

	l.byKey["edge"].str.Set("bottom")
	block := l.code(rx.Untracked(), l)
	if !strings.Contains(block, "Height: widgets.SheetHeightFull") || strings.Contains(block, "Width:") {
		t.Errorf("block Drawer code = %s, want SheetHeightFull and no Width", block)
	}
}
