// Package dstest makes design-system warnings fail tests. Import it from
// _test.go files only: it links the testing package.
package dstest

import (
	"testing"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// FailOnWarnings reports every design-system warning as a test error until t
// ends. The warnings start from an empty record, so a mistake that an earlier
// test already reported is reported again here. The previous sink returns in
// t.Cleanup.
func FailOnWarnings(t testing.TB) {
	t.Helper()
	restore := ds.SetWarnSink(func(message string) { t.Error(message) })
	t.Cleanup(restore)
}
