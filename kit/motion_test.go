package kit

import (
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// Check the compiled rules. A declaration outside its media query can win
// over the global reduced-motion reset because components use a later layer.
func TestControlStateMotion(t *testing.T) {
	for _, tc := range []struct {
		name   string
		sheets []*ds.Lazy
	}{
		{"buttons", []*ds.Lazy{&cBtnPrimary, &cBtnSecondary, &cBtnGhost, &cBtnOutline, &cBtnDanger, &btnBadge}},
		{"choices", []*ds.Lazy{&cGroupBtn, &cChipBtn, &cCheckRow, &cCheckBox, &cMark, &cRadioIn, &cCardRadio}},
		{"switch", []*ds.Lazy{&cSwitch, &cSwTrack, &cSwKnob}},
		{"fields", []*ds.Lazy{&cInput, &cPin, &cClear, &cReveal, &cError}},
		{"pickers", []*ds.Lazy{&colorInput, &colorSwatch, &fileButton, &cRange}},
		{"options", []*ds.Lazy{&cChevron, &cMultiBox, &cOption, &cOptMark}},
		{"rating", []*ds.Lazy{&cStar, &cStarGlyph, &cStarClear}},
		{"chip", []*ds.Lazy{&cChip, &cChipMain, &cChipRemove}},
		{"disclosure", []*ds.Lazy{&discBox, &discSummary, &discBody}},
		{"link", []*ds.Lazy{&cLink}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var feedback bool
			for _, sheet := range tc.sheets {
				for _, entry := range sheet.Sheet().StyleEntries() {
					rule := entry.CSS
					if strings.Contains(rule, "animation:") {
						t.Errorf("got %s, want no animation on first paint", rule)
					}
					if strings.Contains(rule, ":hover{") && !strings.Contains(rule, "(hover: hover)") {
						t.Errorf("got %s, want hover only on hover-capable devices", rule)
					}
					if strings.Contains(rule, "transition:var(") {
						feedback = true
						if !strings.Contains(rule, "(prefers-reduced-motion: no-preference)") {
							t.Errorf("got %s, want transition gated by motion preference", rule)
						}
					}
				}
			}
			if !feedback {
				t.Error("got no state transition, want token-based feedback")
			}
		})
	}
}

func TestBusyAndPopupMotion(t *testing.T) {
	for name, sheet := range map[string]*ds.Lazy{
		"spinner": &btnRing, "first dot": &btnDot1, "second dot": &btnDot2, "third dot": &btnDot3, "popup": &cMenuPanel,
	} {
		t.Run(name, func(t *testing.T) {
			var animated, calm bool
			for _, entry := range sheet.Sheet().StyleEntries() {
				if strings.Contains(entry.CSS, "(prefers-reduced-motion: reduce)") {
					calm = strings.Contains(entry.CSS, "animation:none")
				} else if strings.Contains(entry.CSS, "animation:") {
					animated = true
				}
			}
			if !animated || !calm {
				t.Errorf("got animation %v, reduced-motion override %v, want both", animated, calm)
			}
		})
	}
}
