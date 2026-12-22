//go:build !js || !wasm

package widgets

import "context"

// nextTask does nothing off the browser: there is no page to scroll, and a timer
// would outlive the request.
func nextTask(context.Context, func()) {}
