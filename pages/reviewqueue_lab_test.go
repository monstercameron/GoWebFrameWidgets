package pages

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/rx"
)

func TestReviewQueueLabCodeParsesWithEveryCallback(t *testing.T) {
	l := reviewQueueLab()
	for _, p := range l.params {
		if p.kind == pFlag {
			p.on.Set(true)
		}
	}
	code := l.code(rx.Untracked(), l)
	if _, err := parser.ParseFile(token.NewFileSet(), "", "package example\nfunc _() {\n"+code+"\n}", 0); err != nil {
		t.Fatalf("generated ReviewQueue code does not parse: %v\n%s", err, code)
	}
	for _, want := range []string{"ReviewQueue(ctx, widgets.ReviewQueueOpts", "ReviewVersion", "FormatValue", "vendor-b", "attempts > 1", "OnKeep", "OnMerge", "OnReject", "OnSave", "OnUndo", "RequireConfirm", "AnnounceChanges"} {
		if !strings.Contains(code, want) {
			t.Errorf("generated ReviewQueue code %q does not contain %q", code, want)
		}
	}
}

func TestReviewQueueLabDocumentsEveryOption(t *testing.T) {
	rows := reviewQueueRef()
	if got, want := len(rows), 20; got != want {
		t.Fatalf("ReviewQueue reference rows %d, want %d", got, want)
	}
	seen := make(map[string]bool, len(rows))
	for _, row := range rows {
		if row.Name == "" || row.Type == "" || row.Default == "" || row.Doc == "" {
			t.Errorf("incomplete ReviewQueue reference row: %#v", row)
		}
		if seen[row.Name] {
			t.Errorf("duplicate ReviewQueue reference row %q", row.Name)
		}
		seen[row.Name] = true
	}
}
