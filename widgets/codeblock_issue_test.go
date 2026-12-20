//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func TestCodeBlockLineAnnotationsPreserveSourceText(t *testing.T) {
	code := "<tag>\tvalue\n\nlast\n"
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return CodeBlock(ctx, CodeBlockOpts{Code: code, Language: "go", NoCopy: true, LineNumbers: true, StartLine: 7,
			HighlightLines: []LineRange{{Start: 8, End: 10}, {Start: 9, End: 40}, {Start: -2, End: 8}}})
	})
	if got := dom.QueryAll("span[data-line=true][data-highlight=true]"); len(got) != 4 {
		t.Errorf("got %d highlighted lines, want four clipped unique lines", len(got))
	}
	if got := dom.Text(); !strings.Contains(got, "<tag>\tvalue") || !strings.Contains(got, "last") {
		t.Errorf("got %q, want source text and line contents", got)
	}
	if got := codeLineMarked([]LineRange{{Start: 2, End: 4}, {Start: 3, End: 3}}, 3); !got {
		t.Error("got unmarked overlapping line, want one marked line")
	}
}
