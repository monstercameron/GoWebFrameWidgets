package pages

import (
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// demoKeywords are the words demoTokenize colours as keywords.
var demoKeywords = map[string]bool{"func": true, "package": true, "import": true, "return": true, "var": true,
	"const": true, "type": true, "struct": true, "if": true, "else": true, "for": true, "range": true, "go": true, "defer": true}

// demoTokenize is a deliberately tiny tokenizer for the CodeBlock lab. It knows
// Go keywords, whole-word numbers and // comments, and leaves the rest plain. It
// shows the shape of a Tokenize hook; a real one is a lexer such as chroma.
func demoTokenize(_, src string) [][]widgets.CodeToken {
	lines := strings.Split(src, "\n")
	out := make([][]widgets.CodeToken, len(lines))
	for i, line := range lines {
		if at := strings.Index(line, "//"); at >= 0 {
			out[i] = append(demoWords(line[:at]), widgets.CodeToken{Class: widgets.CodeComment, Text: line[at:]})
			continue
		}
		out[i] = demoWords(line)
	}
	return out
}

// demoWords splits a line at its spaces, keeping every space as plain text.
func demoWords(text string) []widgets.CodeToken {
	var toks []widgets.CodeToken
	for _, part := range strings.SplitAfter(text, " ") {
		word := strings.TrimSuffix(part, " ")
		if word != "" {
			toks = append(toks, widgets.CodeToken{Class: demoClass(word), Text: word})
		}
		if space := part[len(word):]; space != "" {
			toks = append(toks, widgets.CodeToken{Text: space})
		}
	}
	return toks
}

// demoClass names the class of a word, or "" for plain text.
func demoClass(word string) widgets.CodeClass {
	bare := strings.Trim(word, "(){}[],.:")
	switch {
	case demoKeywords[bare]:
		return widgets.CodeKeyword
	case bare != "" && strings.Trim(bare, "0123456789") == "":
		return widgets.CodeNumber
	}
	return ""
}

// tokenLiteral writes lines of tokens as the Go literal a Lines option takes, so
// the lab's generated code shows the tokens it renders.
func tokenLiteral(lines [][]widgets.CodeToken) string {
	var b strings.Builder
	b.WriteString("[][]widgets.CodeToken{\n")
	for _, line := range lines {
		b.WriteString("\t{")
		for j, t := range line {
			if j > 0 {
				b.WriteString(", ")
			}
			b.WriteString("{")
			if t.Class != "" {
				b.WriteString("Class: " + strconv.Quote(string(t.Class)) + ", ")
			}
			b.WriteString("Text: " + strconv.Quote(t.Text) + "}")
		}
		b.WriteString("},\n")
	}
	b.WriteString("}")
	return b.String()
}
