package ds

import (
	"slices"
	"sync"
)

// warnLimit stops a mistake inside a loop from flooding the console.
const warnLimit = 100

// warnLog is the record of one sink: where its warnings go, which messages it
// has taken, and those messages in order. Each sink starts with an empty one.
type warnLog struct {
	sink     func(string)
	seen     map[string]bool
	messages []string
}

var warned = struct {
	sync.Mutex // the server renders pages concurrently
	current    *warnLog
}{current: &warnLog{sink: emit, seen: map[string]bool{}}}

// Warn reports a likely programming mistake, once per distinct message, through
// the framework's fwlog logger: the browser console, or standard error while the
// server renders. Say what is wrong and how to fix it. Production builds
// (-tags production) report nothing and do not link the logger.
func Warn(message string) {
	if !Dev {
		return
	}
	warned.Lock()
	log := warned.current
	if log.seen[message] || len(log.seen) >= warnLimit {
		warned.Unlock()
		return
	}
	log.seen[message] = true
	text := "gowebframewidgets: " + message
	log.messages = append(log.messages, text)
	sink := log.sink
	warned.Unlock()
	if sink != nil {
		sink(text)
	}
}

// SetWarnSink sends the warnings that follow to sink instead of the logger,
// until the returned restore function runs; restore once, in LIFO order. The
// sink starts with an empty record, so a message the previous sink saw is
// reported again. A nil sink discards. Production builds ignore the call.
func SetWarnSink(sink func(string)) (restore func()) {
	if !Dev {
		return func() {}
	}
	warned.Lock()
	previous := warned.current
	warned.current = &warnLog{sink: sink, seen: map[string]bool{}}
	warned.Unlock()
	return func() {
		warned.Lock()
		warned.current = previous
		warned.Unlock()
	}
}

// Warnings returns the messages the current sink has taken, in order and once
// each, up to the limit. Production builds return nil.
func Warnings() []string {
	if !Dev {
		return nil
	}
	warned.Lock()
	defer warned.Unlock()
	return slices.Clone(warned.current.messages)
}
