//go:build !production

package ds

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/fwlog"
)

var logger = fwlog.NewLogger(context.Background(), fwlog.DefaultOptions())

func emit(message string) { logger.Warn(message) }
