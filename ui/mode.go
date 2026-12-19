package ui

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/observers"
	"github.com/monstercameron/GoWebFrameWerks/web/storage"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// modeKey is the local storage key of the colour mode the visitor chose. An
// empty value follows the system setting.
const modeKey = "gwfw.mode"

// colourMode is the page's colour mode: the visitor's stored choice, or the
// system setting until they choose.
type colourMode struct {
	chosen *storage.StoredSignal[string]
	dark   rx.Getter[bool]
}

func newColourMode(ctx context.Context) *colourMode {
	return &colourMode{
		chosen: storage.LocalSignal(ctx, modeKey, ""),
		dark:   observers.MatchMedia(ctx, "(prefers-color-scheme: dark)"),
	}
}

// Current is the mode in effect. The server cannot read the stored choice or
// the system setting, so it renders the light mode; hydration then applies the
// real one.
func (m *colourMode) Current(t *rx.Track) string {
	if v := m.chosen.Get(t); isMode(v) {
		return v
	}
	if m.dark(t) {
		return "dark"
	}
	return "light"
}

// Next switches to the next mode: light, dark, contrast, around.
func (m *colourMode) Next() {
	cur := m.Current(rx.Untracked())
	for i, mode := range ds.Modes {
		if mode.ID == cur {
			m.chosen.Set(ds.Modes[(i+1)%len(ds.Modes)].ID)
			return
		}
	}
	m.chosen.Set(ds.Modes[0].ID)
}

func isMode(v string) bool {
	for _, m := range ds.Modes {
		if m.ID == v {
			return true
		}
	}
	return false
}
