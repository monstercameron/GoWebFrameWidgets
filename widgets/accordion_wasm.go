//go:build js && wasm

package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/rx"
)

// nextTask runs fn after the current task, and after the commit of a mount or an
// update that is still under way then, unless the owner of ctx is gone.
func nextTask(ctx context.Context, fn func()) {
	rx.After(ctx, 0, func() { rx.AfterCommit(ctx, fn) })
}
