package ds

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/web/device"
)

// Copy writes text to the clipboard and reports whether the browser allowed
// it. done runs exactly once, after Copy returns. It fails on the server, which
// has no clipboard.
func Copy(text string, done func(ok bool)) {
	// The framework refuses to wait for the clipboard inside an event handler,
	// so the write runs as a task of its own (FRAMEWORK_ERRORS.md, FW-007).
	app.Go(context.Background(), func(ctx context.Context) {
		done(device.ClipboardWriteText(ctx, text) == nil)
	})
}
