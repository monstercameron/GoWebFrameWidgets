package kit

import (
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
)

// emit calls a control callback when it is set.
func emit[T any](fn func(T), v T) {
	if fn != nil {
		fn(v)
	}
}

// valueEvents wires the browser's input and change events to a control's
// callbacks. Either may be nil.
func valueEvents(onInput, onChange func(string)) []h.Item {
	var items []h.Item
	if onInput != nil {
		items = append(items, h.OnInput(func(e h.Event) { onInput(e.Value()) }))
	}
	if onChange != nil {
		items = append(items, h.OnChange(func(e h.Event) { onChange(e.Value()) }))
	}
	return items
}

// floatFunc adapts a numeric callback to the string value the browser reports.
func floatFunc(fn func(float64)) func(string) {
	if fn == nil {
		return nil
	}
	return func(s string) {
		if v, err := strconv.ParseFloat(s, 64); err == nil {
			fn(v)
		}
	}
}
