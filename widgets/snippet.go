package widgets

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// codeScope re-points the colour tokens inside a code surface, so the controls
// in it keep their own styles and still read on the dark ground.
const codeScope = "--fw-fg: var(--fw-code-fg); --fw-fg-soft: var(--fw-code-fg); --fw-muted: var(--fw-code-fg); --fw-bg: var(--fw-code-bg); --fw-surface: var(--fw-code-bg); --fw-border-strong: var(--fw-code-fg); --fw-focus: var(--fw-code-fg); --fw-subtle-hover: var(--fw-onblock-hover); --w-outline: var(--fw-onblock-rule)"

// copier writes text to the clipboard and keeps what happened for a status line.
type copier struct {
	state      *rx.Signal[string] // "", "ok" or "failed"
	after      func(ok bool)
	generation uint64
}

func newCopier(after func(ok bool)) *copier { return &copier{state: rx.New(""), after: after} }

// copy puts text on the clipboard and clears the status again after a while.
func (c *copier) copy(ctx context.Context, text string) {
	c.generation++
	generation := c.generation
	ds.Copy(text, func(ok bool) {
		if generation != c.generation {
			return
		}
		if ok {
			c.state.Set("ok")
		} else {
			c.state.Set("failed")
		}
		if c.after != nil {
			c.after(ok)
		}
		rx.After(ctx, ds.Duration("--fw-delay-feedback"), func() {
			if generation == c.generation {
				c.state.Set("")
			}
		})
	})
}

// label is the button's text: its own, or "Copied" for a moment after a copy.
func (c *copier) label(ctx context.Context, own, done kit.Text) kit.Text {
	if own.Zero() {
		own = kit.Msg("wg.copy")
	}
	if done.Zero() {
		done = kit.Msg("wg.copied")
	}
	rest, shown := own.Getter(ctx), done.Getter(ctx)
	return kit.Fn(func(t *rx.Track) string {
		if c.state.Get(t) == "ok" {
			return shown(t)
		}
		return rest(t)
	})
}

// status is the line that says whether the copy worked, in a polite live region.
func (c *copier) status(ctx context.Context, common kit.Common, note, failureNote kit.Text) h.Node {
	if note.Zero() {
		note = kit.Msg("wg.copied.note")
	}
	// Remove the notice immediately on reset so a failed copy never shows
	// the success text while fading out.
	return anim.IfInOut(func(t *rx.Track) bool { return c.state.Get(t) != "" }, common.Transition(ds.FadeTrans), anim.Transition{}, func(context.Context) h.Node {
		if failureNote.Zero() {
			failureNote = kit.Msg("wg.copyfail")
		}
		success, failure := note.Getter(ctx), failureNote.Getter(ctx)
		return h.P(hintStyle.Sheet(), feedback.Change(common, c.state.Get, "fade"), h.Role("status"), h.Text(func(t *rx.Track) string {
			if c.state.Get(t) == "failed" {
				return failure(t)
			}
			return success(t)
		}))
	})
}

// ---- CopyField -----------------------------------------------------------------

// CopyFieldOpts parameterises CopyField.
type CopyFieldOpts struct {
	kit.Common
	Value       string            // the text on the line, and what Copy puts on the clipboard
	ValueFn     rx.Getter[string] // live text, takes precedence over Value
	Sigil       string            // the shell glyph drawn before the text and left out of the copy; "$ " when unset
	NoSigil     bool
	Wrap        bool
	Width       CopyWidth
	Label       kit.Text // names the line for screen readers
	CopyLabel   kit.Text // the button; "Copy" when unset
	CopiedLabel kit.Text // the button after a copy; "Copied" when unset
	Note        kit.Text // the line shown after a copy; "Copied to the clipboard." when unset
	FailureNote kit.Text
	OnCopy      func(ok bool)
}

// CopyWidth selects the maximum width of a CopyField.
type CopyWidth string

// CopyField width presets.
const (
	CopyWidthInstall CopyWidth = ""
	CopyWidthFull    CopyWidth = "full"
)

var (
	installStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: flex; align-items: center; gap: var(--fw-space-sm); box-sizing: border-box; min-width: 0; width: 100%; max-width: var(--w-copy-width, var(--fw-size-install)); padding: var(--fw-space-install); padding-inline-start: var(--fw-space-install-start); background: var(--fw-code-bg); color: var(--fw-code-fg); border-radius: var(--fw-radius-sm); font-size: var(--c-text); "+codeScope), css.AttrSel(`[data-width="full"]`, css.Decls("--w-copy-width: 100%")))
	}}
	installCode = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: 1; min-width: 0; overflow-x: auto; white-space: nowrap; scrollbar-width: none; font-family: var(--fw-font-code); font-size: var(--fw-text-sm)"), css.AttrSel(`[data-wrap="true"]`, css.Decls("white-space: pre-wrap; overflow-wrap: anywhere")), ds.FocusRing)
	}}
	installArt = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("color: var(--fw-code-fg); opacity: var(--fw-opacity-hint); user-select: none"))
	}}
	installWrap = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-xs); min-width: 0; max-width: 100%"))
	}}
)

// CopyField is the install strip: a one-line command in the code colours with a
// Copy button, and a status line that says whether the copy worked.
func CopyField(ctx context.Context, o CopyFieldOpts) h.Node {
	value := rx.Getter[string](rx.Const(o.Value))
	if o.ValueFn != nil {
		value = o.ValueFn
	}
	if ds.Dev {
		var p []string
		if o.Value == "" && o.ValueFn == nil {
			p = append(p, "Value is empty, so there is nothing to copy")
		}
		p = append(p, unknownValue("Width", o.Width, CopyWidthInstall, CopyWidthFull)...)
		if o.Label.Zero() && o.AriaLabel.Zero() {
			p = append(p, "has no Label, so the line has no name")
		}
		warn("CopyField", o.Common, p)
	}
	id := o.ElementID(ctx, "copyfield")
	c := newCopier(o.OnCopy)
	sigil := o.Sigil
	if o.NoSigil {
		sigil = ""
	} else if sigil == "" {
		sigil = "$ "
	}
	name := o.Label
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
	}
	line := []h.Item{installCode.Sheet(), h.ID(id + "-line"), h.Role("region"), h.TabIndex(0), h.Attr("data-wrap", strconv.FormatBool(o.Wrap)), h.Attr("data-width", string(o.Width)), name.Attr(ctx, "aria-label")}
	if sigil != "" {
		line = append(line, h.Span(installArt.Sheet(), h.Aria("hidden", "true"), h.T(sigil)))
	}
	line = append(line, h.Text(value))
	button := kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id + "-button", Size: kit.SizeSm, Disabled: o.Disabled},
		Label: c.label(ctx, o.CopyLabel, o.CopiedLabel), Variant: kit.Outline, Flat: true, OnClick: func() { c.copy(ctx, value(rx.Untracked())) }})
	items := append(box(ctx, o.Common, id, installWrap.Sheet()), h.Div(installStyle.Sheet(), o.SizeAttr(), h.Attr("data-width", string(o.Width)), h.Code(line...), button), c.status(ctx, o.Common, o.Note, o.FailureNote))
	return o.Themed(h.Div(items...), true)
}

// ---- CodeBlock -----------------------------------------------------------------

// CodeClass names what a token is. The block colours each class with its own
// --fw-code-* token. Chroma and Pygments short names ("k", "nf", "kt") are
// accepted too; codeClass maps them.
type CodeClass string

// CodeBlock token classes.
const (
	CodeKeyword   CodeClass = "keyword"
	CodeType      CodeClass = "type"
	CodeFunction  CodeClass = "function"
	CodeString    CodeClass = "string"
	CodeNumber    CodeClass = "number"
	CodeComment   CodeClass = "comment"
	CodeMeta      CodeClass = "meta"
	CodeTag       CodeClass = "tag"
	CodeAttribute CodeClass = "attribute"
	CodeInserted  CodeClass = "inserted"
	CodeDeleted   CodeClass = "deleted"
	CodeHeading   CodeClass = "heading"
)

// codeClasses lists the classes in the order the sheet styles them.
var codeClasses = []CodeClass{CodeKeyword, CodeType, CodeFunction, CodeString, CodeNumber, CodeComment,
	CodeMeta, CodeTag, CodeAttribute, CodeInserted, CodeDeleted, CodeHeading}

// codeClassNames maps every name a token may carry to its class: the full class
// names, and the chroma and Pygments short names for them. A name not listed
// here renders as plain text.
var codeClassNames = map[CodeClass]CodeClass{
	"keyword": CodeKeyword, "k": CodeKeyword, "kc": CodeKeyword, "kd": CodeKeyword, "kn": CodeKeyword,
	"kp": CodeKeyword, "kr": CodeKeyword, "ow": CodeKeyword,
	"type": CodeType, "kt": CodeType, "nc": CodeType,
	"function": CodeFunction, "nf": CodeFunction, "fm": CodeFunction,
	"string": CodeString, "s": CodeString, "s1": CodeString, "s2": CodeString, "sa": CodeString, "sb": CodeString,
	"sc": CodeString, "dl": CodeString, "sd": CodeString, "se": CodeString, "sh": CodeString, "si": CodeString,
	"so": CodeString, "sr": CodeString, "ss": CodeString, "sx": CodeString,
	"number": CodeNumber, "m": CodeNumber, "mb": CodeNumber, "mf": CodeNumber, "mh": CodeNumber,
	"mi": CodeNumber, "mo": CodeNumber, "il": CodeNumber,
	"comment": CodeComment, "c": CodeComment, "c1": CodeComment, "cm": CodeComment, "cs": CodeComment, "ch": CodeComment,
	"meta": CodeMeta, "cp": CodeMeta, "cpf": CodeMeta, "nd": CodeMeta,
	"tag": CodeTag, "nt": CodeTag,
	"attribute": CodeAttribute, "na": CodeAttribute,
	"inserted": CodeInserted, "gi": CodeInserted,
	"deleted": CodeDeleted, "gd": CodeDeleted,
	"heading": CodeHeading, "gh": CodeHeading, "gu": CodeHeading,
}

// codeClass returns the class a token's name stands for, or "" when the block
// does not colour it.
func codeClass(name CodeClass) CodeClass { return codeClassNames[name] }

// CodeToken is a run of source text in one class. A token with no class, or a
// class the block does not know, is plain text.
type CodeToken struct {
	Class CodeClass
	Text  string
}

// CodeBlockOpts parameterises CodeBlock.
type CodeBlockOpts struct {
	kit.Common
	Code     string                               // the source, one line per newline; ignored when Lines is set
	Language string                               // shown in the header, such as "go"; the code is coloured only by Lines or Tokenize
	Title    kit.Text                             // names the file or block in the header
	Label    kit.Text                             // names the block for screen readers; "Code" when unset
	Lines    [][]CodeToken                        // pre-tokenised source, one slice per line; takes precedence over Code and Tokenize
	Tokenize func(lang, src string) [][]CodeToken // splits Code into coloured lines when Lines is nil, such as a chroma lexer on the server
	NoCopy   bool                                 // leaves out the Copy button; Copy copies the source exactly
	Wrap     bool                                 // long lines wrap instead of scrolling
	Tall     bool                                 // caps the height and scrolls
	// LineNumbers shows decorative line numbers. They are hidden from assistive
	// technology and left out of copied text and selections.
	LineNumbers    bool
	StartLine      int
	Marked         []int // lines to highlight, by displayed number (from 1, or StartLine); a marked line has an edge bar and is announced as marked
	HighlightLines []LineRange
	HeightLimit    CodeHeight
	OnCopy         func(ok bool)
}

// LineRange marks an inclusive, one-based range in CodeBlock's displayed line numbers.
type LineRange struct{ Start, End int }

// CodeHeight selects the token-backed maximum height of a code viewport.
type CodeHeight string

// CodeBlock height presets.
const (
	CodeHeightDefault CodeHeight = ""
	CodeHeightCode    CodeHeight = "code"
	CodeHeightTall    CodeHeight = "tall"
)

var (
	blockStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("margin: 0; display: flex; flex-direction: column; min-width: 0; max-width: 100%; background: var(--fw-code-bg); color: var(--fw-code-fg); border-radius: var(--fw-radius-md); font-size: var(--c-text); " + codeScope))
	}}
	blockHead = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; align-items: center; justify-content: space-between; gap: var(--fw-space-sm); padding: var(--fw-space-2xs) var(--fw-space-2xs) var(--fw-space-2xs) var(--fw-pad-code); border-bottom: var(--fw-line-subtle)"))
	}}
	blockTitle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: 1; min-width: 0; overflow-wrap: anywhere; font-size: var(--fw-text-sm); font-weight: var(--fw-weight-medium)"))
	}}
	blockLang = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-family: var(--fw-font-code); font-size: var(--fw-text-xs); text-transform: lowercase"))
	}}
	blockPre = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: relative; margin: 0; padding: var(--fw-pad-code); overflow: auto; font-family: var(--fw-font-code); font-size: var(--fw-text-sm); line-height: var(--fw-leading-normal); white-space: pre; tab-size: 4"),
			css.AttrSel(`[data-wrap="true"]`, css.Decls("white-space: pre-wrap; overflow-wrap: anywhere")),
			css.AttrSel(`[data-height="code"]`, css.Decls("max-height: var(--fw-size-code)")), css.AttrSel(`[data-height="tall"]`, css.Decls("max-height: var(--fw-size-panel-tall)")), ds.FocusRing)
	}}
	// blockLine is one line, as tall when it is empty. Every line reserves the edge bar, so marking a line
	// does not move its text; the change backgrounds come before the mark, so a
	// marked inserted line shows the mark.
	blockLine = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; align-items: baseline; min-width: 0; min-height: calc(var(--fw-text-sm) * var(--fw-leading-normal)); border-inline-start: var(--fw-border-width-strong) solid transparent"),
			css.AttrSel(`[data-change="inserted"]`, css.Decls("background: var(--fw-code-inserted-bg)")),
			css.AttrSel(`[data-change="deleted"]`, css.Decls("background: var(--fw-code-deleted-bg)")),
			css.AttrSel(`[data-highlight="true"]`, css.Decls("background: var(--fw-code-mark-bg); border-inline-start-color: var(--fw-code-mark); font-weight: var(--fw-weight-medium)")))
	}}
	blockNumber = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: none; min-width: var(--fw-size-mark); padding-inline-end: var(--fw-space-sm); color: var(--fw-muted); text-align: end; user-select: none"))
	}}
	// blockToken colours a token by its class; the sheet is on each token, so the
	// class rules match the token's own data-token attribute.
	blockToken = ds.Lazy{Build: func() css.Sheet {
		rules := make([]css.Rule, 0, len(codeClasses)+1)
		for _, c := range codeClasses {
			rules = append(rules, css.AttrSel(`[data-token="`+string(c)+`"]`, css.Decls("color: var(--fw-code-"+string(c)+")")))
		}
		return css.Style(append(rules, css.AttrSel(`[data-token="heading"]`, css.Decls("font-weight: var(--fw-weight-bold)")))...)
	}}
	blockText = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("min-width: 0; white-space: inherit; overflow-wrap: inherit"))
	}}
)

func codeLineMarked(ranges []LineRange, line int) bool {
	for _, r := range ranges {
		if r.Start < 1 {
			r.Start = 1
		}
		if r.End >= r.Start && line >= r.Start && line <= r.End {
			return true
		}
	}
	return false
}

// codeLines resolves the lines CodeBlock shows: Lines when set, else what the
// Tokenize hook returns for Code, else Code split into plain lines.
func codeLines(o CodeBlockOpts) [][]CodeToken {
	if o.Lines != nil {
		return o.Lines
	}
	if o.Tokenize != nil {
		if lines := o.Tokenize(o.Language, o.Code); lines != nil {
			return lines
		}
	}
	plain := strings.Split(o.Code, "\n")
	lines := make([][]CodeToken, len(plain))
	for i, text := range plain {
		lines[i] = []CodeToken{{Text: text}}
	}
	return lines
}

// codeSource is the text Copy puts on the clipboard: Code, or the text of Lines
// joined with newlines when Lines is set.
func codeSource(o CodeBlockOpts) string {
	if o.Lines == nil {
		return o.Code
	}
	var b strings.Builder
	for i, line := range o.Lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		for _, t := range line {
			b.WriteString(t.Text)
		}
	}
	return b.String()
}

// codeLineChange reports the change a line makes when every piece of its text is
// inserted, or every piece deleted, as a diff lexer writes a changed line. Such a
// line takes the change background; any other line returns "".
func codeLineChange(line []CodeToken) CodeClass {
	var change CodeClass
	for _, t := range line {
		if t.Text == "" {
			continue
		}
		c := codeClass(t.Class)
		if (c != CodeInserted && c != CodeDeleted) || (change != "" && c != change) {
			return ""
		}
		change = c
	}
	return change
}

// codeTokens renders a line's text: a token of a known class as a coloured span,
// anything else as plain text.
func codeTokens(line []CodeToken) []h.Item {
	items := make([]h.Item, 0, len(line))
	for _, t := range line {
		if t.Text == "" {
			continue
		}
		if c := codeClass(t.Class); c != "" {
			items = append(items, h.Span(blockToken.Sheet(), h.Attr("data-token", string(c)), h.T(t.Text)))
		} else {
			items = append(items, h.T(t.Text))
		}
	}
	return items
}

// codeRows renders the lines, numbered from start.
func codeRows(ctx context.Context, lines [][]CodeToken, start int, numbered bool, marked func(int) bool) []h.Item {
	items := make([]h.Item, 0, len(lines))
	for i, line := range lines {
		n := start + i
		on := marked(n)
		row := []h.Item{blockLine.Sheet(), h.Attr("data-line", "true"), h.Attr("data-highlight", strconv.FormatBool(on))}
		if change := codeLineChange(line); change != "" {
			row = append(row, h.Attr("data-change", string(change)))
		}
		if numbered {
			row = append(row, h.Span(blockNumber.Sheet(), h.Attr("data-highlight", strconv.FormatBool(on)), h.Aria("hidden", "true"), h.T(strconv.Itoa(n))))
		}
		if on {
			row = append(row, h.Span(ds.SrOnly, kit.Msg("wg.code.marked").Node(ctx)))
		}
		text := append([]h.Item{blockText.Sheet()}, codeTokens(line)...)
		if i < len(lines)-1 {
			// The newline ends the line's own text. Between two lines it would
			// take a line of its own and double the spacing.
			text = append(text, h.T("\n"))
		}
		items = append(items, h.Span(append(row, h.Span(text...))...))
	}
	return items
}

// CodeBlock shows code with optional token colours, a language and title in its
// header and a Copy button. It scrolls inside its own box and is a focusable
// region, so the keyboard can read a long line.
func CodeBlock(ctx context.Context, o CodeBlockOpts) h.Node {
	lines := codeLines(o)
	if ds.Dev {
		var p []string
		if o.Lines == nil && o.Code == "" {
			p = append(p, "Code is empty")
		}
		if o.Lines != nil && o.Tokenize != nil {
			p = append(p, "Lines and Tokenize are both set, so Tokenize is ignored; set only the one you use")
		}
		for _, m := range o.Marked {
			if first := max(1, o.StartLine); m < first || m >= first+len(lines) {
				p = append(p, "Marked line "+strconv.Itoa(m)+" is outside the lines shown, "+strconv.Itoa(first)+" to "+strconv.Itoa(first+len(lines)-1)+"; Marked counts from StartLine")
			}
		}
		p = append(p, unknownValue("HeightLimit", o.HeightLimit, CodeHeightDefault, CodeHeightCode, CodeHeightTall)...)
		warn("CodeBlock", o.Common, p)
	}
	id := o.ElementID(ctx, "code")
	source := codeSource(o)
	c := newCopier(o.OnCopy)
	name := o.Label
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
	}
	if name.Zero() {
		name = kit.Msg("wg.code")
	}
	items := box(ctx, kit.Common{ID: o.ID, Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, Description: o.Description, Motion: o.Motion, Attrs: o.Attrs}, id, blockStyle.Sheet())
	if !o.Title.Zero() || o.Language != "" || !o.NoCopy {
		head := []h.Item{blockHead.Sheet()}
		if !o.Title.Zero() {
			head = append(head, h.Span(blockTitle.Sheet(), o.Title.Node(ctx)))
		}
		if o.Language != "" {
			head = append(head, h.Span(blockLang.Sheet(), h.T(o.Language)))
		}
		if !o.NoCopy {
			head = append(head, kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id + "-copy", Size: kit.SizeSm, Disabled: o.Disabled},
				Label: c.label(ctx, kit.Text{}, kit.Text{}), Variant: kit.Ghost, OnClick: func() { c.copy(ctx, source) }}))
		}
		items = append(items, h.Div(head...))
	}
	height := o.HeightLimit
	if height == CodeHeightDefault && o.Tall {
		height = CodeHeightCode
	}
	marks := func(n int) bool { return slices.Contains(o.Marked, n) || codeLineMarked(o.HighlightLines, n) }
	rows := codeRows(ctx, lines, max(1, o.StartLine), o.LineNumbers, marks)
	items = append(items, h.Pre(blockPre.Sheet(), h.Attr("dir", "ltr"), h.ID(id+"-pre"), h.Role("region"), h.TabIndex(0), name.Attr(ctx, "aria-label"),
		h.Attr("data-wrap", strconv.FormatBool(o.Wrap)), h.Attr("data-height", string(height)), h.Code(rows...)), c.status(ctx, o.Common, kit.Text{}, kit.Text{}))
	return o.Themed(h.Figure(items...), true)
}
