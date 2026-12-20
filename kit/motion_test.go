package kit

import (
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/anim"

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

func TestMotionPresets(t *testing.T) {
	for _, tc := range []struct {
		preset    MotionPreset
		transform string
	}{
		{MotionFade, ""}, {MotionScale, "scale(0.95)"}, {MotionRise, "translateY(14px)"}, {MotionDrop, "translateY(-14px)"}, {MotionLeft, "translateX(14px)"}, {MotionRight, "translateX(-14px)"},
	} {
		t.Run(string(tc.preset), func(t *testing.T) {
			c := Common{Motion: Motion{Preset: tc.preset, Speed: MotionFast}}
			tr := c.Transition(ds.FadeTrans)
			if tr.Duration != ds.Duration("--fw-duration-fast") || tr.Easing != ds.Value("--fw-ease-out") || len(tr.Enter) != 2 || len(tr.Exit) != 2 {
				t.Fatalf("got %+v, want a fast two-frame transition", tr)
			}
			if tr.Enter[0]["transform"] != tc.transform || tr.Exit[1]["transform"] != tc.transform || tr.Enter[0]["opacity"] != "0" || tr.Exit[1]["opacity"] != "0" {
				t.Errorf("got %+v, want fade with %q", tr, tc.transform)
			}
			if len(c.MotionItems()) == 0 {
				t.Error("no mounted effect")
			}
		})
	}
}
func TestMotionDefaultsAndListOverrides(t *testing.T) {
	base := ds.ScaleTrans
	opts := anim.FLIPOpts{Enter: &base, Exit: &base, Duration: base.Duration, PopLayout: true}
	var c Common
	if c.MotionItems() != nil || c.ListMotion(opts) != opts {
		t.Error("defaults changed built-in motion")
	}
	c.Motion.Speed = MotionSlow
	adjusted := c.ListMotion(opts)
	slow := ds.Duration("--fw-duration-slow")
	if adjusted.Duration != slow || adjusted.Enter.Duration != slow || adjusted.Exit.Duration != slow || !adjusted.PopLayout || base.Duration != ds.ScaleTrans.Duration {
		t.Errorf("got %+v, want independent slow timing", adjusted)
	}
	c.Motion.Preset = MotionNone
	if c.MotionItems() != nil || len(c.Transition(base).Enter) != 0 || len(c.Transition(base).Exit) != 0 {
		t.Error("off still animates")
	}
}
