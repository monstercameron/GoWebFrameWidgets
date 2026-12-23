package assets_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// Every colour, size, time and ratio the interface uses is a design token. The
// token tables (ds/tables.go) are the only place a value is written down: CSS
// reads it with var(), Go with ds.Value, ds.Duration, ds.Pixels and ds.Number.

var (
	cssVar     = regexp.MustCompile(`var\([^()]*\)`)
	colour     = regexp.MustCompile(`#(?:[0-9a-fA-F]{8}|[0-9a-fA-F]{6}|[0-9a-fA-F]{3})\b|\b(?:rgba?|hsla?|cubic-bezier)\(`)
	dimension  = regexp.MustCompile(`(?:^|[^\w.#-])(-?(?:\d*\.)?\d+(?:px|rem|em|ms|s|vh|vw|dvh|svh|ch|deg))\b`)
	transform  = regexp.MustCompile(`(?:scale|translate[XY]?|rotate)\(([^()]*)`)
	number     = regexp.MustCompile(`-?(?:\d*\.)?\d+`)
	bareValue  = regexp.MustCompile(`(line-height|opacity|z-index|font-weight|letter-spacing)\s*:\s*(-?(?:\d*\.)?\d+)\s*(?:;|$)`)
	multiplier = regexp.MustCompile(`\*\s*(-?(?:\d*\.)?\d+)`)
	keyword    = regexp.MustCompile(`(?:color|background|border[a-z-]*|outline[a-z-]*|fill|stroke|box-shadow)\s*[:=][^;]*?(?:^|[\s(,:=])(white|black|red|green|blue|gr[ae]y|orange|yellow|purple|pink)(?:$|[\s;,)])|(?:font-weight|font-size)\s*:\s*(bold|bolder|lighter|small|medium|large|x+-(?:small|large))\b|font-family\s*:\s*([a-z"'][^;]*)`)
	tokenName  = regexp.MustCompile(`--fw-[a-z0-9]+(?:-[a-z0-9]+)*-?`)
)

// plain are the values that are not design choices: nothing, all of it, half of
// it, a full turn.
var plain = map[string]bool{"0px": true, "0rem": true, "0ms": true, "0s": true, "0deg": true, "360deg": true, "100vh": true, "100vw": true}

// exempt lists, with its reason, each literal that stays outside the tables.
var exempt = map[string]string{
	"charts/heat.go|rotate(45)":          "Static SVG hatch angle for missing data.",
	"pages/candlestick_lab.go|3 * time":  "Market timestamp offset used to illustrate irregular spacing.",
	"pages/timezoneselect_lab.go|* 60":   "Zone offsets are expressed in seconds.",
	"pages/wlab_data.go|*100":            "Convert a sample fraction to percent.",
	"charts/gauge.go|rotate(-90 )":       "SVG circle paths begin at three o'clock. The meter starts at twelve.",
	"pages/duration_lab.go|1.25s":        "elapsed duration entered as sample field data",
	"pages/duration_lab.go|48 * time":    "elapsed time used as field data, independent of motion preferences",
	"pages/duration_lab.go|250 * time":   "elapsed time used as field data, independent of motion preferences",
	"pages/duration_lab.go|27 * time":    "elapsed time used as field data, independent of motion preferences",
	"pages/duration_lab.go|90 * time":    "elapsed time used as field data, independent of motion preferences",
	"pages/duration_lab.go|1250 * time":  "elapsed time used as field data, independent of motion preferences",
	"tests/browser/room/main.go|200px":   "a pane that does not grow with the letters in it",
	"tests/browser/room/main.go|#1f4fbf": "a colour that a person picked, sample field data",
	"tests/browser/room/main.go|#00aa00": "a colour that a person picked, sample field data",
	"ds/modes.go|1px":                    "the screen-reader-only technique, not a size anybody sees",
	"ds/modes.go|-1px":                   "the screen-reader-only technique",
	"ds/warn_browser.go|1500 * time":     "how long a development check waits, not part of the interface",
}

func literals(s string) []string {
	s = cssVar.ReplaceAllString(cssVar.ReplaceAllString(s, "T"), "T")
	out := colour.FindAllString(s, -1)
	for _, m := range dimension.FindAllStringSubmatch(s, -1) {
		if !plain[m[1]] {
			out = append(out, m[1])
		}
	}
	for _, m := range transform.FindAllStringSubmatch(s, -1) {
		scale := strings.HasPrefix(m[0], "scale")
		for _, n := range number.FindAllString(m[1], -1) {
			v, _ := strconv.ParseFloat(n, 64)
			switch {
			case scale && (v == 1 || v == 0):
			case !scale && (v == 0 || v == 50 || v == -50 || v == 360):
			default:
				out = append(out, m[0]+")")
			}
		}
	}
	for _, m := range keyword.FindAllStringSubmatch(s, -1) {
		if word := m[1] + m[2] + m[3]; word != "T" { // T is where a var() stood
			out = append(out, word)
		}
	}
	for _, m := range bareValue.FindAllStringSubmatch(s, -1) {
		if m[2] != "0" && !(m[1] == "opacity" && m[2] == "1") {
			out = append(out, m[1]+": "+m[2])
		}
	}
	for _, m := range multiplier.FindAllStringSubmatch(s, -1) {
		if m[1] != "2" && m[1] != "-1" { // both sides, or the other direction
			out = append(out, m[0])
		}
	}
	return out
}

// goValue reports a number written straight into Go where a token belongs.
func goValue(n ast.Node) string {
	num := func(e ast.Expr) string {
		if u, ok := e.(*ast.UnaryExpr); ok {
			e = u.X
		}
		if l, ok := e.(*ast.BasicLit); ok && (l.Kind == token.INT || l.Kind == token.FLOAT) && l.Value != "0" && l.Value != "1" {
			return l.Value
		}
		return ""
	}
	sel := func(e ast.Expr) (string, string) {
		if s, ok := e.(*ast.SelectorExpr); ok {
			if x, ok := s.X.(*ast.Ident); ok {
				return x.Name, s.Sel.Name
			}
		}
		return "", ""
	}
	switch n := n.(type) {
	case *ast.BinaryExpr:
		for _, side := range [][2]ast.Expr{{n.X, n.Y}, {n.Y, n.X}} {
			if pkg, _ := sel(side[1]); pkg == "time" && n.Op == token.MUL && num(side[0]) != "" {
				return num(side[0]) + " * time"
			}
		}
	case *ast.KeyValueExpr:
		if k, ok := n.Key.(*ast.Ident); ok && num(n.Value) != "" {
			switch k.Name {
			case "Offset", "Padding", "Distance", "Duration", "Delay":
				return k.Name + ": " + num(n.Value)
			}
		}
	case *ast.CallExpr:
		pkg, name := sel(n.Fun)
		if pkg == "css" || (pkg == "anim" && strings.HasPrefix(name, "With")) {
			for _, a := range n.Args {
				if v := num(a); v != "" {
					return pkg + "." + name + "(" + v + ")"
				}
			}
		}
	}
	return ""
}

// sources calls visit with every non-test Go file of the interface.
func sources(t *testing.T, visit func(path string, file *ast.File, set *token.FileSet)) {
	t.Helper()
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		path = filepath.ToSlash(path)
		if d.IsDir() {
			// cmd holds the server's timeouts, which are not design.
			if path != "." && (strings.HasPrefix(d.Name(), ".") || path == "cmd" || path == "dist") {
				return filepath.SkipDir
			}
			return nil
		}
		name := d.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") ||
			strings.HasPrefix(name, "messages") || strings.HasPrefix(path, "ds/tables") {
			return nil
		}
		set := token.NewFileSet()
		file, err := parser.ParseFile(set, path, nil, 0)
		if err != nil {
			return err
		}
		visit(path, file, set)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// The guard is only worth having if it sees what people actually write.
func TestTheTokenGuardSeesLiterals(t *testing.T) {
	for _, css := range []string{
		"#fff", "color: white", "border: var(--fw-border-width) solid black", "padding: 4px", "margin: 0 1.5rem",
		"rgba(0, 0, 0, 0.5)", "opacity: 0.5", "line-height: 1", "z-index: 5", "font-weight: bold", "font-family: serif",
		"transform: scale(1.2)", "translateY(-2)", "width: calc(var(--fw-space-md) * 3)", "(min-width: 48rem)", "150ms",
	} {
		if len(literals(css)) == 0 {
			t.Errorf("%q was not reported", css)
		}
	}
	for _, css := range []string{
		"margin: 0; width: 100%; opacity: 1", "color: var(--fw-red); background: transparent", "font-family: var(--fw-font-body)",
		"transform: translateX(-50%)", "border-radius: 50%; height: 100vh", "width: calc(var(--fw-space-md) * 2)",
		"grid-template-columns: repeat(3, 1fr)", "flex: 1; min-width: 0", "#app",
	} {
		if got := literals(css); len(got) != 0 {
			t.Errorf("%q was reported as %q", css, got)
		}
	}
}

func TestOnlyDesignTokens(t *testing.T) {
	sources(t, func(path string, file *ast.File, set *token.FileSet) {
		report := func(at token.Pos, what string) {
			if _, ok := exempt[path+"|"+what]; !ok {
				t.Errorf("%s:%d: %q is written into the code; add it to ds/tables.go and read the token", path, set.Position(at).Line, what)
			}
		}
		ast.Inspect(file, func(n ast.Node) bool {
			if l, ok := n.(*ast.BasicLit); ok && l.Kind == token.STRING {
				if s, err := strconv.Unquote(l.Value); err == nil {
					for _, what := range literals(s) {
						report(l.Pos(), what)
					}
				}
			}
			if what := goValue(n); what != "" {
				report(n.Pos(), what)
			}
			return true
		})
	})
}

// group reports whether name is the start of token names, as in --fw-space.
func group(known map[string]bool, name string) bool {
	for k := range known {
		if strings.HasPrefix(k, name+"-") {
			return true
		}
	}
	return false
}

// A misspelt token is silently ignored by the browser, so every name the code
// mentions has to be in the tables. A trailing dash is a group of names.
func TestEveryTokenNamedExists(t *testing.T) {
	known := map[string]bool{}
	for _, tk := range append(ds.Themed(), ds.Fixed()...) {
		known[tk.Name] = true
	}
	// Set on an element at run time, not part of the design.
	for _, name := range []string{"--fw-ov-x", "--fw-ov-y", "--fw-build"} {
		known[name] = true
	}
	sources(t, func(path string, file *ast.File, set *token.FileSet) {
		ast.Inspect(file, func(n ast.Node) bool {
			l, ok := n.(*ast.BasicLit)
			if !ok || l.Kind != token.STRING {
				return true
			}
			for _, name := range tokenName.FindAllString(l.Value, -1) {
				if !strings.HasSuffix(name, "-") && !known[name] && !group(known, name) {
					t.Errorf("%s:%d: there is no token %s", path, set.Position(l.Pos()).Line, name)
				}
			}
			return true
		})
	})
}
