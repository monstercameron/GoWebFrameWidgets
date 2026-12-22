//go:build !js || !wasm

package widgets

// focusHolder is the element that has the focus. Off the browser there is none.
type focusHolder struct{}

func focusNow() focusHolder { return focusHolder{} }

func (focusHolder) takeBack() {}
