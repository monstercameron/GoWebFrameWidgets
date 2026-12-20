package widgets

import (
	"testing"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestExpressionInsertionUsesUTF8ByteSelection(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		start, end   int
		ident        ExpressionIdentifier
		want         string
		caret        int
	}{
		{"middle", "α + β", len("α + "), len("α + "), ExpressionIdentifier{ID: "amount"}, "α + ${amount}β", len("α + ${amount}")},
		{"replace", "price + tax", 0, len("price"), ExpressionIdentifier{ID: "net"}, "${net} + tax", len("${net}")},
		{"clamp inside rune", "éx", 1, 1, ExpressionIdentifier{ID: "a"}, "${a}éx", len("${a}")},
		{"invalid identity", "draft", 3, 1, ExpressionIdentifier{}, "draft", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, caret := InsertExpressionIdentifier(tc.source, tc.start, tc.end, tc.ident)
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
			if caret != tc.caret {
				t.Errorf("got caret %d, want %d", caret, tc.caret)
			}
		})
	}
}

func TestExpressionIdentifierValidation(t *testing.T) {
	for _, tc := range []struct {
		id   string
		want bool
	}{{"amount", true}, {"customer.balance_2", true}, {"", false}, {"2amount", false}, {"customer..name", false}, {"name}", false}, {"name\n", false}} {
		if got := IsExpressionIdentifierID(tc.id); got != tc.want {
			t.Errorf("IsExpressionIdentifierID(%q): got %v, want %v", tc.id, got, tc.want)
		}
	}
}

func TestExpressionHistoryUndoRedoAndBranching(t *testing.T) {
	var history expressionHistory
	history.apply("draft", "draft + tax")
	history.apply("draft + tax", "draft + tax + fees")
	if got, ok := history.previous("draft + tax + fees"); !ok || got != "draft + tax" {
		t.Errorf("undo: got %q, %v, want prior draft", got, ok)
	}
	if got, ok := history.next("draft + tax"); !ok || got != "draft + tax + fees" {
		t.Errorf("redo: got %q, %v, want redone draft", got, ok)
	}
	history.apply("draft + tax + fees", "draft + tax + rebate")
	if _, ok := history.next("draft + tax + rebate"); ok {
		t.Error("got redo after a new edit, want redo history cleared")
	}
}

func TestStandaloneComponentCatalogsCoverLocales(t *testing.T) {
	for _, locale := range []string{"en", "es", "ar"} {
		for _, messages := range []map[string]string{ExpressionEditorCatalog(locale), TokenFieldCatalog(locale)} {
			for key, value := range messages {
				if value == "" {
					t.Errorf("%s has empty %s", locale, key)
				}
			}
		}
	}
}

func TestCurrentExpressionDiagnosticUsesHalfOpenByteRange(t *testing.T) {
	d := ExpressionDiagnostic{Start: len("🧮 "), End: len("🧮 $bad"), Message: kit.Lit("Invalid")}
	for _, tc := range []struct {
		offset int
		want   bool
	}{{0, false}, {len("🧮 "), true}, {len("🧮 $bad") - 1, true}, {len("🧮 $bad"), false}} {
		_, got := CurrentExpressionDiagnostic([]ExpressionDiagnostic{d}, tc.offset)
		if got != tc.want {
			t.Errorf("offset %d: got %v, want %v", tc.offset, got, tc.want)
		}
	}
}

func TestExpressionSelectionConvertsUTF16AndUTF8(t *testing.T) {
	for _, tc := range []struct {
		text         string
		utf16, bytes int
	}{{"éx", 1, 2}, {"🧮x", 2, 4}, {"a🧮x", 3, 5}} {
		if got := expressionUTF16ToByte(tc.text, tc.utf16); got != tc.bytes {
			t.Errorf("UTF16ToByte(%q, %d): got %d, want %d", tc.text, tc.utf16, got, tc.bytes)
		}
		if got := expressionByteToUTF16(tc.text, tc.bytes); got != tc.utf16 {
			t.Errorf("ByteToUTF16(%q, %d): got %d, want %d", tc.text, tc.bytes, got, tc.utf16)
		}
	}
}
