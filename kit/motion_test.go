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

func TestBusyMotion(t *testing.T) {
	for name, sheet := range map[string]*ds.Lazy{
		"spinner": &btnRing, "first dot": &btnDot1, "second dot": &btnDot2, "third dot": &btnDot3,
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
		preset                      MotionPreset
		transform, translate, scale string
	}{
		{MotionFade, "", "", ""},
		{MotionScale, "scale(0.88)", "", "0.88"},
		{MotionRise, "translateY(14px)", "0px 14px", ""},
		{MotionDrop, "translateY(-14px)", "0px -14px", ""},
		{MotionLeft, "translateX(14px)", "14px 0px", ""},
		{MotionRight, "translateX(-14px)", "-14px 0px", ""},
	} {
		t.Run(string(tc.preset), func(t *testing.T) {
			c := Common{Motion: Motion{Preset: tc.preset, Speed: MotionFast}}
			tr := c.Transition(ds.FadeTrans)
			if tr.Duration != ds.Duration("--fw-duration-fast") || tr.Easing != ds.Value("--fw-ease") || len(tr.Enter) != 2 || len(tr.Exit) != 2 {
				t.Fatalf("got %+v, want a fast two-frame transition", tr)
			}
			for _, frame := range []anim.Keyframe{tr.Enter[0], tr.Exit[1]} {
				// Werks 1.14 composes translate and scale with the element's transform.
				matches := frame["transform"] == tc.transform && frame["translate"] == "" && frame["scale"] == ""
				if tc.preset != MotionFade && frame["transform"] == "" {
					matches = frame["translate"] == tc.translate && frame["scale"] == tc.scale
				}
				if !matches || frame["opacity"] != "0" {
					t.Errorf("got %v, want faded %s frame", frame, tc.preset)
				}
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
