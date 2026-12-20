//go:build !js || !wasm

package consumer

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Both records contain the same field. Its adapter must still be tied to the
// record it edits, even if the input kind and underlying Go value type agree.
func TestFormBindingRejectsAnotherRecord(t *testing.T) {
	const src = `package example
import (
    "github.com/monstercameron/GoWebFrameWerks/validate"
    "github.com/monstercameron/GoWebFrameWidgets/widgets"
)
type Invoice struct{ Price int }
type Quote struct{ Price int }
func field(a *validate.StringFieldAdapter[Invoice, int]) widgets.FormField[Quote] {
    return widgets.FormField[Quote]{Binding: widgets.BindTypedField(a)}
}
`
	path := filepath.Join(t.TempDir(), "mismatch.go")
	if err := os.WriteFile(path, []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "go", "build", path)
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "TypedBinding[Invoice]") || !strings.Contains(string(out), "TypedBinding[Quote]") {
		t.Fatalf("got %v and %s, want a typed binding mismatch", err, out)
	}
}
