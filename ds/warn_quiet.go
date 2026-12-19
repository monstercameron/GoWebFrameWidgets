//go:build production

package ds

// emit is never reached: Warn returns early in production.
func emit(string) {}
