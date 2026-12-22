//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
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

func TestCodeClassMapsShortAndFullNames(t *testing.T) {
	cases := []struct{ name, want CodeClass }{
		{"k", CodeKeyword}, {"keyword", CodeKeyword}, {"kt", CodeType}, {"nf", CodeFunction}, {"s", CodeString},
		{"s2", CodeString}, {"m", CodeNumber}, {"c", CodeComment}, {"c1", CodeComment}, {"cp", CodeMeta},
		{"nt", CodeTag}, {"na", CodeAttribute}, {"gi", CodeInserted}, {"gd", CodeDeleted}, {"gh", CodeHeading},
		{"K", ""}, {"", ""}, {"nope", ""}, {`"><script>`, ""},
	}
	for _, c := range cases {
		if got := codeClass(c.name); got != c.want {
			t.Errorf("codeClass(%q) = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestCodeBlockColoursKnownClassesAndRendersTheRestPlain(t *testing.T) {
	lines := [][]CodeToken{{{Class: "k", Text: "func"}, {Class: `"><b>x`, Text: "<i>"}, {Text: " main"}}}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return CodeBlock(ctx, CodeBlockOpts{Lines: lines, NoCopy: true})
	})
	if got := dom.QueryAll("span[data-token=keyword]"); len(got) != 1 || got[0].Text() != "func" {
		t.Errorf("got %d keyword tokens, want the one keyword token", len(got))
	}
	if got := dom.QueryAll("[data-token]"); len(got) != 1 {
		t.Errorf("got %d classed tokens, want one: an unknown class must not reach the markup", len(got))
	}
	if got := dom.QueryAll("b"); len(got) != 0 {
		t.Errorf("got %d b elements, want none: a class name must not inject markup", len(got))
	}
	if got := dom.Text(); !strings.Contains(got, "<i> main") {
		t.Errorf("got %q, want the token text as written", got)
	}
}

func TestCodeBlockCopiesTheSourceForLinesAndTokenize(t *testing.T) {
	lines := CodeBlockOpts{Lines: [][]CodeToken{{{Class: CodeKeyword, Text: "func"}, {Text: " main() {"}}, {}, {{Text: "}"}}}}
	if got, want := codeSource(lines), "func main() {\n\n}"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	tokenized := CodeBlockOpts{Code: "a\n\nb\n", Tokenize: func(string, string) [][]CodeToken { return nil }}
	if got, want := codeSource(tokenized), "a\n\nb\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCodeBlockEmptyLinesKeepTheirHeight(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return CodeBlock(ctx, CodeBlockOpts{Code: "a\n\nb", NoCopy: true})
	})
	rows := dom.QueryAll("span[data-line=true]")
	if len(rows) != 3 {
		t.Fatalf("got %d lines, want 3", len(rows))
	}
	if got := rows[1].Text(); got != "" {
		t.Errorf("got %q for the empty line, want no filler that a selection would copy", got)
	}
	var sheet strings.Builder
	for _, rule := range blockLine.Sheet().StyleEntries() {
		sheet.WriteString(rule.CSS)
	}
	if !strings.Contains(sheet.String(), "min-height") {
		t.Error("an empty line has no minimum height, so it collapses")
	}
}

func TestCodeBlockMarkedLinesAreAnnouncedAndOutOfRangeWarns(t *testing.T) {
	var warnings []string
	restore := ds.SetWarnSink(func(s string) { warnings = append(warnings, s) })
	defer restore()
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return CodeBlock(ctx, CodeBlockOpts{Code: "a\nb\nc", NoCopy: true, Marked: []int{2, 9, 0}})
	})
	if got := dom.QueryAll("span[data-line=true][data-highlight=true]"); len(got) != 1 {
		t.Errorf("got %d marked lines, want the one in range", len(got))
	}
	if got := dom.Text(); !strings.Contains(got, "Marked line") {
		t.Errorf("got %q, want a marked line to be announced in text, not only by colour", got)
	}
	if ds.Dev {
		joined := strings.Join(warnings, "\n")
		for _, want := range []string{"Marked line 9 is outside the lines shown, 1 to 3", "Marked line 0 is outside"} {
			if !strings.Contains(joined, want) {
				t.Errorf("got warnings %q, want %q", joined, want)
			}
		}
	}
}

func TestCodeBlockMarkedCountsFromStartLine(t *testing.T) {
	var warnings []string
	restore := ds.SetWarnSink(func(s string) { warnings = append(warnings, s) })
	defer restore()
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return CodeBlock(ctx, CodeBlockOpts{Code: "a\nb\nc", NoCopy: true, StartLine: 40, Marked: []int{41}})
	})
	if got := dom.QueryAll("span[data-line=true][data-highlight=true]"); len(got) != 1 || !strings.Contains(got[0].Text(), "b") {
		t.Errorf("got %d marked lines, want line 41 alone", len(got))
	}
	if joined := strings.Join(warnings, "\n"); strings.Contains(joined, "Marked line") {
		t.Errorf("got warnings %q, want none about a line that is shown", joined)
	}
}

func TestCodeBlockLinesWinOverTokenizeAndWarns(t *testing.T) {
	var warnings []string
	restore := ds.SetWarnSink(func(s string) { warnings = append(warnings, s) })
	defer restore()
	called := false
	tokenize := func(string, string) [][]CodeToken { called = true; return nil }
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return CodeBlock(ctx, CodeBlockOpts{Code: "x", Lines: [][]CodeToken{{{Text: "y"}}}, Tokenize: tokenize, NoCopy: true})
	})
	if called {
		t.Error("Tokenize ran although Lines is set, want Lines to win")
	}
	if got := dom.Text(); !strings.Contains(got, "y") || strings.Contains(got, "x") {
		t.Errorf("got %q, want the Lines text", got)
	}
	if ds.Dev && !strings.Contains(strings.Join(warnings, "\n"), "Lines and Tokenize are both set") {
		t.Errorf("got warnings %q, want one that says Lines and Tokenize are both set", warnings)
	}
}

func TestCodeBlockTokenizeHookSplitsPlainCode(t *testing.T) {
	var gotLang, gotSrc string
	tokenize := func(lang, src string) [][]CodeToken {
		gotLang, gotSrc = lang, src
		return [][]CodeToken{{{Class: "k", Text: "func"}, {Text: " x"}}}
	}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return CodeBlock(ctx, CodeBlockOpts{Code: "func x", Language: "go", Tokenize: tokenize, NoCopy: true})
	})
	if gotLang != "go" || gotSrc != "func x" {
		t.Errorf("got Tokenize(%q, %q), want Tokenize(\"go\", \"func x\")", gotLang, gotSrc)
	}
	if got := dom.QueryAll("span[data-token=keyword]"); len(got) != 1 {
		t.Errorf("got %d keyword tokens from Tokenize, want one", len(got))
	}
}

func TestCodeBlockTitleAndDirectionStayLTR(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return CodeBlock(ctx, CodeBlockOpts{Code: "x", Title: kit.Lit("main.go"), NoCopy: true})
	})
	if got := dom.Text(); !strings.Contains(got, "main.go") {
		t.Errorf("got %q, want the title in the header", got)
	}
	pre := dom.QueryAll("pre")
	if len(pre) != 1 {
		t.Fatalf("got %d code areas, want 1", len(pre))
	}
	if got, _ := pre[0].Attr("dir"); got != "ltr" {
		t.Errorf("got dir %q, want ltr so code in a right-to-left page keeps its direction", got)
	}
}
