package ds

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/web/device"
)

// Copy writes text to the clipboard and reports whether the browser allowed
// it. The browser write starts in the calling user gesture. A non-nil done
// runs asynchronously exactly once, reporting false on the server.
func Copy(text string, done func(ok bool)) {
	ctx := context.Background()
	device.ClipboardWriteTextAsync(ctx, text, func(err error) {
		// Even an unavailable clipboard can complete synchronously.
		if done != nil {
			app.Go(ctx, func(context.Context) { done(err == nil) })
		}
	})
}
