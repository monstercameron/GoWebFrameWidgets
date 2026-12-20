package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// codeScope re-points the colour tokens inside a code surface, so the controls
// in it keep their own styles and still read on the dark ground.
const codeScope = "--fw-fg: var(--fw-code-fg); --fw-fg-soft: var(--fw-code-fg); --fw-muted: var(--fw-code-fg); --fw-bg: var(--fw-code-bg); --fw-surface: var(--fw-code-bg); --fw-border-strong: var(--fw-code-fg); --fw-focus: var(--fw-code-fg); --fw-subtle-hover: var(--fw-onblock-hover); --w-outline: var(--fw-onblock-rule)"

// copier writes text to the clipboard and keeps what happened for a status line.
type copier struct {
	state *rx.Signal[string] // "", "ok" or "failed"
	after func(ok bool)
}

func newCopier(after func(ok bool)) *copier { return &copier{state: rx.New(""), after: after} }

// copy puts text on the clipboard and clears the status again after a while.
func (c *copier) copy(ctx context.Context, text string) {
	ds.Copy(text, func(ok bool) {
		if ok {
			c.state.Set("ok")
		} else {
			c.state.Set("failed")
		}
		if c.after != nil {
			c.after(ok)
		}
		rx.After(ctx, ds.Duration("--fw-delay-feedback"), func() { c.state.Set("") })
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
func (c *copier) status(ctx context.Context, note kit.Text) h.Node {
	if note.Zero() {
		note = kit.Msg("wg.copied.note")
	}
	// Remove the notice immediately on reset so a failed copy never shows
	// the success text while fading out.
	return anim.IfInOut(func(t *rx.Track) bool { return c.state.Get(t) != "" }, ds.FadeTrans, anim.Transition{}, func(context.Context) h.Node {
		success, failure := note.Getter(ctx), kit.Msg("wg.copyfail").Getter(ctx)
		return h.P(hintStyle.Sheet(), h.Role("status"), h.Text(func(t *rx.Track) string {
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
	Value       string // the text on the line, and what Copy puts on the clipboard
	Sigil       string // the shell glyph drawn before the text and left out of the copy; "$ " when unset
	NoSigil     bool
	Label       kit.Text // names the line for screen readers
	CopyLabel   kit.Text // the button; "Copy" when unset
	CopiedLabel kit.Text // the button after a copy; "Copied" when unset
	Note        kit.Text // the line shown after a copy; "Copied to the clipboard." when unset
	OnCopy      func(ok bool)
}

var (
	installStyle = ds.Lazy{Build: func() css.Sheet {
		return sized("display: flex; align-items: center; gap: var(--fw-space-sm); box-sizing: border-box; min-width: 0; max-width: var(--fw-size-install); padding: var(--fw-space-install); padding-inline-start: var(--fw-space-install-start); background: var(--fw-code-bg); color: var(--fw-code-fg); border-radius: var(--fw-radius-sm); font-size: var(--c-text); " + codeScope)
	}}
	installCode = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("flex: 1; min-width: 0; overflow-x: auto; white-space: nowrap; scrollbar-width: none; font-family: var(--fw-font-code); font-size: var(--fw-text-sm)", ds.FocusRing)
	}}
	installArt = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("color: var(--fw-code-fg); opacity: var(--fw-opacity-hint); user-select: none")
	}}
	installWrap = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex-direction: column; gap: var(--fw-space-xs); min-width: 0; max-width: 100%")
	}}
)

// CopyField is the install strip: a one-line command in the code colours with a
// Copy button, and a status line that says whether the copy worked.
func CopyField(ctx context.Context, o CopyFieldOpts) h.Node {
	if ds.Dev {
		var p []string
		if o.Value == "" {
			p = append(p, "Value is empty, so there is nothing to copy")
		}
		if o.Label.Zero() && o.AriaLabel.Zero() {
			p = append(p, "has no Label, so the line has no name")
		}
		warn("CopyField", o.Common, p)
	}
	id := o.ElementID(ctx, "copyfield")
	c := newCopier(o.OnCopy)
	sigil := o.Sigil
	if sigil == "" && !o.NoSigil {
		sigil = "$ "
	}
	name := o.Label
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
	}
	line := []h.Item{installCode.Sheet(), h.ID(id + "-line"), h.Role("region"), h.TabIndex(0), name.Attr(ctx, "aria-label")}
	if sigil != "" {
		line = append(line, h.Span(installArt.Sheet(), h.Aria("hidden", "true"), h.T(sigil)))
	}
	line = append(line, h.T(o.Value))
	button := kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id + "-button", Size: kit.SizeSm, Disabled: o.Disabled},
		Label: c.label(ctx, o.CopyLabel, o.CopiedLabel), Variant: kit.Outline, Flat: true, OnClick: func() { c.copy(ctx, o.Value) }})
	items := append(box(ctx, o.Common, id, installWrap.Sheet()), h.Div(installStyle.Sheet(), o.SizeAttr(), h.Code(line...), button), c.status(ctx, o.Note))
	return o.Themed(h.Div(items...), true)
}

// ---- CodeBlock -----------------------------------------------------------------

// CodeBlockOpts parameterises CodeBlock.
type CodeBlockOpts struct {
	kit.Common
	Code     string
	Language string   // shown in the header, such as "go"; the code is not highlighted
	Label    kit.Text // names the block for screen readers; "Code" when unset
	NoCopy   bool     // leaves out the Copy button
	Wrap     bool     // long lines wrap instead of scrolling
	Tall     bool     // caps the height and scrolls
	OnCopy   func(ok bool)
}

var (
	blockStyle = ds.Lazy{Build: func() css.Sheet {
		return sized("margin: 0; display: flex; flex-direction: column; min-width: 0; max-width: 100%; background: var(--fw-code-bg); color: var(--fw-code-fg); border-radius: var(--fw-radius-md); font-size: var(--c-text); " + codeScope)
	}}
	blockHead = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; align-items: center; justify-content: space-between; gap: var(--fw-space-sm); padding: var(--fw-space-2xs) var(--fw-space-2xs) var(--fw-space-2xs) var(--fw-pad-code); border-bottom: var(--fw-line-subtle)")
	}}
	blockLang = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("font-family: var(--fw-font-code); font-size: var(--fw-text-xs); text-transform: lowercase")
	}}
	blockPre = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("margin: 0; padding: var(--fw-pad-code); overflow: auto; font-family: var(--fw-font-code); font-size: var(--fw-text-sm); line-height: var(--fw-leading-normal); white-space: pre; tab-size: 4",
			ds.Attr(`[data-wrap="true"]`, "white-space: pre-wrap; overflow-wrap: anywhere"),
			ds.Attr(`[data-tall="true"]`, "max-height: var(--fw-size-code)"), ds.FocusRing)
	}}
)

// CodeBlock shows code in the site's code colours, with an optional language
// label and a Copy button. It scrolls inside its own box and is a focusable
// region, so the keyboard can read a long line.
func CodeBlock(ctx context.Context, o CodeBlockOpts) h.Node {
	if ds.Dev {
		var p []string
		if o.Code == "" {
			p = append(p, "Code is empty")
		}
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
	items := box(ctx, kit.Common{ID: o.ID, Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, Description: o.Description, Attrs: o.Attrs}, id, blockStyle.Sheet())
	if o.Language != "" || !o.NoCopy {
		head := []h.Item{blockHead.Sheet()}
		head = append(head, h.Span(blockLang.Sheet(), h.T(o.Language)))
		if !o.NoCopy {
			head = append(head, kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id + "-copy", Size: kit.SizeSm, Disabled: o.Disabled},
				Label: c.label(ctx, kit.Text{}, kit.Text{}), Variant: kit.Ghost, OnClick: func() { c.copy(ctx, o.Code) }}))
		}
		items = append(items, h.Div(head...))
	}
	items = append(items, h.Pre(blockPre.Sheet(), h.ID(id+"-pre"), h.Role("region"), h.TabIndex(0), name.Attr(ctx, "aria-label"),
		h.Attr("data-wrap", strconv.FormatBool(o.Wrap)), h.Attr("data-tall", strconv.FormatBool(o.Tall)), h.Code(h.T(o.Code))), c.status(ctx, kit.Text{}))
	return o.Themed(h.Figure(items...), true)
}
