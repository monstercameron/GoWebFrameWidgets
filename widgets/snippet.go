package widgets

import (
	"context"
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

// CodeBlockOpts parameterises CodeBlock.
type CodeBlockOpts struct {
	kit.Common
	Code           string
	Language       string   // shown in the header, such as "go"; the code is not highlighted
	Label          kit.Text // names the block for screen readers; "Code" when unset
	NoCopy         bool     // leaves out the Copy button
	Wrap           bool     // long lines wrap instead of scrolling
	Tall           bool     // caps the height and scrolls
	LineNumbers    bool
	StartLine      int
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
	blockLang = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-family: var(--fw-font-code); font-size: var(--fw-text-xs); text-transform: lowercase"))
	}}
	blockPre = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; padding: var(--fw-pad-code); overflow: auto; font-family: var(--fw-font-code); font-size: var(--fw-text-sm); line-height: var(--fw-leading-normal); white-space: pre; tab-size: 4"),
			css.AttrSel(`[data-wrap="true"]`, css.Decls("white-space: pre-wrap; overflow-wrap: anywhere")),
			css.AttrSel(`[data-height="code"]`, css.Decls("max-height: var(--fw-size-code)")), css.AttrSel(`[data-height="tall"]`, css.Decls("max-height: var(--fw-size-panel-tall)")), ds.FocusRing)
	}}
	blockLine = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; align-items: baseline; min-width: 0"), css.AttrSel(`[data-highlight="true"]`, css.Decls("background: var(--fw-accent-tint); border-inline-start: var(--fw-border-width-strong) solid var(--fw-cyan-hi); font-weight: var(--fw-weight-medium)")))
	}}
	blockNumber = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: none; min-width: var(--fw-size-mark); padding-inline-end: var(--fw-space-sm); color: var(--fw-muted); text-align: end; user-select: none"), css.AttrSel(`[data-highlight="true"]`, css.Decls("color: var(--fw-cyan-hi)")))
	}}
	blockMarker = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: none; padding-inline-end: var(--fw-space-2xs); color: var(--fw-cyan-hi); font-weight: var(--fw-weight-bold)"))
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

func codeLines(code string, start int, numbered bool, ranges []LineRange) []h.Item {
	lines := strings.Split(code, "\n")
	items := make([]h.Item, 0, len(lines)*3)
	for i, line := range lines {
		marked := codeLineMarked(ranges, start+i)
		row := []h.Item{blockLine.Sheet(), h.Attr("data-line", "true"), h.Attr("data-highlight", strconv.FormatBool(marked))}
		if numbered {
			row = append(row, h.Span(blockNumber.Sheet(), h.Attr("data-highlight", strconv.FormatBool(marked)), h.Aria("hidden", "true"), h.T(strconv.Itoa(start+i))))
		}
		if marked {
			row = append(row, h.Span(blockMarker.Sheet(), h.Aria("hidden", "true"), h.T("▏")))
		}
		row = append(row, h.Span(blockText.Sheet(), h.T(line)))
		items = append(items, h.Span(row...))
		if i < len(lines)-1 {
			items = append(items, h.T("\n"))
		}
	}
	return items
}

// CodeBlock shows code in the site's code colours, with an optional language
// label and a Copy button. It scrolls inside its own box and is a focusable
// region, so the keyboard can read a long line.
func CodeBlock(ctx context.Context, o CodeBlockOpts) h.Node {
	if ds.Dev {
		var p []string
		if o.Code == "" {
			p = append(p, "Code is empty")
		}
		p = append(p, unknownValue("HeightLimit", o.HeightLimit, CodeHeightDefault, CodeHeightCode, CodeHeightTall)...)
		warn("CodeBlock", o.Common, p)
	}
	id := o.ElementID(ctx, "code")
	c := newCopier(o.OnCopy)
	name := o.Label
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
	}
	if name.Zero() {
		name = kit.Msg("wg.code")
	}
	items := box(ctx, kit.Common{ID: o.ID, Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, Description: o.Description, Motion: o.Motion, Attrs: o.Attrs}, id, blockStyle.Sheet())
	if o.Language != "" || !o.NoCopy {
		head := []h.Item{blockHead.Sheet()}
		if o.Language != "" {
			head = append(head, h.Span(blockLang.Sheet(), h.T(o.Language)))
		}
		if !o.NoCopy {
			head = append(head, kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id + "-copy", Size: kit.SizeSm, Disabled: o.Disabled},
				Label: c.label(ctx, kit.Text{}, kit.Text{}), Variant: kit.Ghost, OnClick: func() { c.copy(ctx, o.Code) }}))
		}
		items = append(items, h.Div(head...))
	}
	height := o.HeightLimit
	if height == CodeHeightDefault && o.Tall {
		height = CodeHeightCode
	}
	items = append(items, h.Pre(blockPre.Sheet(), h.ID(id+"-pre"), h.Role("region"), h.TabIndex(0), name.Attr(ctx, "aria-label"),
		h.Attr("data-wrap", strconv.FormatBool(o.Wrap)), h.Attr("data-height", string(height)), h.Code(codeLines(o.Code, max(1, o.StartLine), o.LineNumbers, o.HighlightLines)...)), c.status(ctx, o.Common, kit.Text{}, kit.Text{}))
	return o.Themed(h.Figure(items...), true)
}
