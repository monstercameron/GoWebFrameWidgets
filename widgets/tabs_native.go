//go:build !js || !wasm

package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
)

type tabSlider struct{}

func newTabSlider(_ context.Context) *tabSlider { return &tabSlider{} }

func scrollTabIntoStrip(_ *h.ElRef, _ int) {}

func (s *tabSlider) place(_, _ *h.ElRef, _ int, _ bool) {}

func (s *tabSlider) observe(_, _ *h.ElRef, _ func() int) {}
