package ds

import "sync"

// warnLimit stops a mistake inside a loop from flooding the console.
const warnLimit = 100

var warned = struct {
	sync.Mutex // the server renders pages concurrently
	seen       map[string]bool
}{seen: map[string]bool{}}

// sink is where warnings go. Tests replace it.
var sink = emit

// Warn reports a likely programming mistake, once per distinct message, through
// the framework's fwlog logger: the browser console, or standard error while the
// server renders. Say what is wrong and how to fix it. Production builds
// (-tags production) report nothing and do not link the logger.
func Warn(message string) {
	if !Dev || !firstWarning(message) {
		return
	}
	sink("gowebframewidgets: " + message)
}

func firstWarning(message string) bool {
	warned.Lock()
	defer warned.Unlock()
	if warned.seen[message] || len(warned.seen) >= warnLimit {
		return false
	}
	warned.seen[message] = true
	return true
}
