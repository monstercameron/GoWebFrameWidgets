package pages

import (
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/rx"
)

func TestSignatureAndTimeZoneLabsGenerateNativeAttrs(t *testing.T) {
	for _, l := range []*lab{signaturePadLab(), timeZoneSelectLab()} {
		t.Run(l.id, func(t *testing.T) {
			code := checkCode(t, l, "defaults")
			for _, want := range []string{"Attrs: []h.Item{", "h.OnFocusIn(", "h.OnFocusOut("} {
				if !strings.Contains(code, want) {
					t.Errorf("generated code lacks %q:\n%s", want, code)
				}
			}
			l.byKey["attrKey"].on.Set(true)
			code = checkCode(t, l, "keyboard attributes")
			for _, want := range []string{"h.OnKeyDown(", "h.OnKeyUp("} {
				if !strings.Contains(code, want) {
					t.Errorf("generated code lacks %q:\n%s", want, code)
				}
			}
			for _, p := range l.params {
				if p.kind == pFlag && (p.group == "events" || p.group == "rawevents") {
					p.on.Set(true)
				}
			}
			code = checkCode(t, l, "all event handlers")
			for _, p := range l.params {
				if p.group != "events" {
					continue
				}
				if !strings.Contains(code, p.label+":") {
					t.Errorf("generated code lacks callback %s:\n%s", p.label, code)
				}
			}
			if !strings.Contains(l.code(rx.Untracked(), l), "Attrs: []h.Item{") {
				t.Error("all event switches removed Common.Attrs")
			}
		})
	}
}
