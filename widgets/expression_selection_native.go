//go:build !js || !wasm

package widgets

import "github.com/monstercameron/GoWebFrameWerks/h"

func expressionSelection(_ *h.ElRef, fallback int) (int, int) { return fallback, fallback }
func setExpressionSelection(_ *h.ElRef, _ int)                {}
