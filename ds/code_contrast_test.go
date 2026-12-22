package ds

import "testing"

// codeTextTokens are the colours of the code classes and the plain code text.
// Each must read at 4.5:1 on every surface a code line can sit on.
var codeTextTokens = []string{
	"--fw-code-fg", "--fw-code-keyword", "--fw-code-type", "--fw-code-function", "--fw-code-string",
	"--fw-code-number", "--fw-code-comment", "--fw-code-meta", "--fw-code-tag", "--fw-code-attribute",
	"--fw-code-inserted", "--fw-code-deleted", "--fw-code-heading",
}

// codeSurfaces are the backgrounds: the block, the marked line and the inserted
// and deleted lines.
var codeSurfaces = []string{"--fw-code-bg", "--fw-code-mark-bg", "--fw-code-inserted-bg", "--fw-code-deleted-bg"}

// TestCodeColoursReadOnEverySurface computes the contrast of every code colour
// against every surface a code line can sit on, in each colour mode. The
// highlight classes and the plain text must reach 4.5:1 (WCAG AA for text); the
// marked-line bar, a boundary, must reach 3:1 on the marked line.
func TestCodeColoursReadOnEverySurface(t *testing.T) {
	byName := map[string]Token{}
	for _, tok := range Themed() {
		byName[tok.Name] = tok
	}
	for _, mode := range []string{"light", "dark", "contrast"} {
		colour := func(name string) string {
			tok, ok := byName[name]
			if !ok {
				t.Fatalf("token %s is not defined", name)
			}
			switch mode {
			case "dark":
				return tok.Dark
			case "contrast":
				return tok.Contrast
			}
			return tok.Light
		}
		for _, text := range codeTextTokens {
			for _, surface := range codeSurfaces {
				if got := contrastRatio(t, colour(text), colour(surface)); got < 4.5 {
					t.Errorf("%s: %s on %s is %.2f:1, want at least 4.5:1", mode, text, surface, got)
				}
			}
		}
		for _, surface := range []string{"--fw-code-mark-bg", "--fw-code-bg"} {
			if got := contrastRatio(t, colour("--fw-code-mark"), colour(surface)); got < 3 {
				t.Errorf("%s: --fw-code-mark on %s is %.2f:1, want at least 3:1", mode, surface, got)
			}
		}
	}
}
