package widgets

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/device"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// FileDropOpts parameterises FileDrop.
type FileDropOpts struct {
	kit.Common
	Name          string   // form field name for multipart submissions
	Title         kit.Text // the heading of the zone
	Prompt        kit.Text // what to do; defaults to a singular or plural prompt matching Multiple
	Accept        string   // for example image/*,.pdf
	Multiple      bool
	Required      bool
	Compact       bool // use a shorter drop target for dense forms
	MaxFiles      int
	MaxFileBytes  int64
	MaxTotalBytes int64
	Reset         *rx.Signal[uint64] // increment to clear the native selection
	ValidateFile  func(device.File) kit.Text
	OnReject      func([]kit.FileRejection)
	Icon          string              // a glyph, drawn as text, such as "✓"; not an IconName
	OnChange      func(count int)     // files were dropped or chosen
	OnFiles       func([]device.File) // ordered selection, empty when cleared
}

var (
	dropStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("position: relative; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: var(--fw-space-2xs); box-sizing: border-box; min-width: 0; min-height: var(--fw-size-dropzone); padding: var(--fw-space-md); text-align: center; font-size: var(--c-text); color: var(--fw-fg); background: var(--fw-surface); border: var(--fw-line-dashed); border-radius: var(--fw-radius-md)"),
			css.AttrSel(`[data-compact="true"]`, css.Decls("min-height: calc(var(--fw-size-dropzone) / 2); padding: var(--fw-space-sm)")),
			motion(css.Transition("var(--fw-transition-fill)")),
			css.AttrSel(`[data-over="true"]`, css.Decls("background: var(--fw-accent-tint); border-color: var(--fw-blue); border-style: solid; --w-drop-lift: translateY(var(--fw-motion-lift))")),
			css.AttrSel(`[data-disabled="true"]`, css.Decls(disabledLook)),
			css.FocusWithin(css.Decls("outline: var(--fw-line-focus); outline-offset: calc(-1 * var(--fw-focus-width) - var(--fw-focus-offset))")),
			pointerHover(css.Decls("border-color: var(--fw-blue)")))
	}}
	dropIcon = ds.Lazy{Build: func() css.Sheet {
		// The input must keep receiving drag events while the icon moves.
		return css.Style(css.Decls("pointer-events: none"),
			motion(css.Transition("var(--fw-transition-transform)"), css.Transform("var(--w-drop-lift, none)")))
	}}
	// The real input covers the zone, so a drop lands on it and a press opens the
	// picker; it stays focusable and keyboard operable.
	dropInput = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: absolute; inset: 0; width: 100%; height: 100%; margin: 0; opacity: 0; cursor: pointer"), css.AttrSel(`[disabled]`, css.Decls("cursor: not-allowed")))
	}}
	dropTitle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); font-size: var(--fw-text-xl); line-height: var(--fw-leading-tight)"))
	}}
	dropSum = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-size: var(--fw-text-sm); color: var(--fw-muted); overflow-wrap: anywhere"))
	}}
	dropReject = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; color: var(--fw-signal); text-align: start; font-size: var(--fw-text-sm); white-space: pre-line; overflow-wrap: anywhere"))
	}}
)

// FileDrop is a zone that takes files dropped on it or chosen from the picker.
// The whole zone is the native file input, so the keyboard, assistive
// technology and touch work as they do for any file field.
// OnFiles receives file handles after OnChange. When a rejected replacement
// clears an earlier selection, both callbacks report empty before OnReject.
// Read file contents outside the event handler, for example in app.Go.
// Upload handlers must validate files again on the server.
func FileDrop(ctx context.Context, o FileDropOpts) h.Node {
	return fileDrop(ctx, o, nil)
}

// An upload queue consumes a selection immediately and validates against
// already queued files. A standalone field retains its multipart selection.
func fileDrop(ctx context.Context, o FileDropOpts, enqueue func([]device.File) []kit.FileRejection) h.Node {
	if ds.Dev {
		var p []string
		if o.Title.Zero() && o.AriaLabel.Zero() {
			p = append(p, "has no Title or AriaLabel, so the input has no name")
		}
		warn("FileDrop", o.Common, p)
	}
	id := o.ElementID(ctx, "drop")
	over := rx.New(false)
	count := rx.New(0)
	selectedNames := rx.New("")
	// Keep only metadata needed to translate pending errors.
	type fileError struct {
		position int
		name     string
		reason   kit.Text
	}
	rejectedFiles := rx.NewEqual([]fileError(nil), nil)
	invalid := func(t *rx.Track) bool { return len(rejectedFiles.Get(t)) > 0 }
	generation := rx.New(uint64(0))
	notify := func(files []device.File) {
		if o.OnChange != nil {
			o.OnChange(len(files))
		}
		if o.OnFiles != nil {
			o.OnFiles(files)
		}
	}
	refocus := false
	replace := func(errors []fileError, focus bool) {
		refocus = focus
		rx.Batch(ctx, func() {
			count.Set(0)
			selectedNames.Set("")
			rejectedFiles.Set(errors)
			generation.Set(generation.Peek() + 1)
		})
	}
	if o.Reset != nil {
		lastReset := o.Reset.Peek()
		rx.WatchSync(ctx, func(t *rx.Track) {
			if current := o.Reset.Get(t); current != lastReset {
				lastReset = current
				replace(nil, false)
				notify(nil)
			}
		})
	}
	validate := enqueue
	if validate == nil {
		validate = func(files []device.File) []kit.FileRejection {
			return kit.ValidateFiles(files, o.MaxFiles, o.MaxFileBytes, o.MaxTotalBytes, o.ValidateFile)
		}
	}
	prompt := o.Prompt
	if prompt.Zero() {
		if o.Multiple {
			prompt = kit.Msg("wg.drop.prompt")
		} else {
			prompt = kit.Msg("wg.drop.prompt-one")
		}
	}
	name := o.Title
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
	}
	in := []h.Item{dropInput.Sheet(), h.ID(id + "-input"), h.Type("file"), name.Attr(ctx, "aria-label"), h.BindAttr("aria-invalid", flag(invalid)), h.BindAttr("aria-describedby", func(t *rx.Track) string {
		ids := id + "-prompt " + id + "-sum"
		if !o.Description.Zero() {
			ids += " " + id + "-desc"
		}
		if invalid(t) {
			ids += " " + id + "-errors"
		}
		return ids
	}),
		device.BindFiles(func(files []device.File) {
			over.Set(false)
			if o.IsDisabled(rx.Untracked()) {
				return
			}
			if rejected := validate(files); len(rejected) > 0 {
				errors := make([]fileError, 0, len(rejected))
				for _, r := range rejected {
					errors = append(errors, fileError{r.Position + 1, r.File.Name, r.Reason})
				}
				hadSelection := count.Peek() > 0
				replace(errors, true)
				if hadSelection {
					notify(nil)
				}
				if o.OnReject != nil {
					o.OnReject(rejected)
				}
				return
			}
			if enqueue != nil {
				replace(nil, true)
				if len(files) > 0 {
					notify(files)
				}
				return
			}
			rejectedFiles.Set(nil)
			names := make([]string, len(files))
			for i, file := range files {
				names[i] = file.Name
			}
			selectedNames.Set(strings.Join(names, " · "))
			count.Set(len(files))
			notify(files)
		}),
		h.OnDragEnter(func(h.Event) { over.Set(!o.IsDisabled(rx.Untracked())) }),
		h.OnDragLeave(func(h.Event) { over.Set(false) }),
		h.OnDrop(func(e h.Event) {
			over.Set(false)
			if o.IsDisabled(rx.Untracked()) {
				e.PreventDefault()
			}
		}),
	}
	if o.Name != "" {
		in = append(in, h.Name(o.Name))
	}
	if o.Accept != "" {
		in = append(in, h.Attr("accept", o.Accept))
	}
	if o.Multiple {
		in = append(in, h.Multiple(true))
	}
	if o.Required {
		in = append(in, h.Required(true))
	}
	if o.Disabled != nil {
		in = append(in, h.DisabledIf(o.Disabled))
		rx.WatchSync(ctx, func(t *rx.Track) {
			if o.Disabled(t) {
				over.Set(false)
			}
		})
	}
	locale := i18n.Locale(ctx)
	summary := func(t *rx.Track) string {
		locale(t)
		switch n := count.Get(t); {
		case over.Get(t):
			return kit.Msg("wg.drop.release").Resolve(ctx)
		case n == 0:
			return kit.Msg("wg.drop.none").Resolve(ctx)
		case n == 1:
			return selectedNames.Get(t)
		default:
			if names := selectedNames.Get(t); names != "" {
				return names
			}
			return kit.Msg("wg.drop.many", i18n.Str("n", strconv.Itoa(n))).Resolve(ctx)
		}
	}
	items := box(ctx, o.Common, id, dropStyle.Sheet())
	if o.Compact {
		items = append(items, h.Attr("data-compact", "true"))
	}
	items = append(items, feedback.Enter(o.Common, over.Get, "scale"), h.BindAttr("data-over", flag(over.Get)))
	if o.Icon != "" {
		items = append(items, glyph(o.Icon, dropIcon.Sheet()))
	}
	input := h.Key(generation.Get, func(context.Context, uint64) h.Node {
		if refocus {
			refocus = false
			return h.Input(append(in, h.OnMount(func(_ context.Context, el *h.ElRef) { el.Focus() }))...)
		}
		return h.Input(in...)
	})
	items = append(items, text(ctx, o.Title, "p", dropTitle.Sheet()), h.P(bodyStyle.Sheet(), h.ID(id+"-prompt"), prompt.Node(ctx)),
		h.P(dropSum.Sheet(), h.ID(id+"-sum"), h.Role("status"), h.Text(summary)), input)
	items = append(items, h.P(dropReject.Sheet(), h.ID(id+"-errors"), h.Role("alert"), h.HiddenIf(func(t *rx.Track) bool { return !invalid(t) }), h.Text(func(t *rx.Track) string {
		locale(t)
		var lines []string
		for _, item := range rejectedFiles.Get(t) {
			position := kit.Msg("wg.drop.position", i18n.Str("n", strconv.Itoa(item.position))).Resolve(ctx)
			lines = append(lines, position+": "+item.name+" \u2014 "+item.reason.Getter(ctx)(t))
		}
		return strings.Join(lines, "\n")
	})))
	clear := h.If(func(t *rx.Track) bool { return count.Get(t) > 0 }, func(ctx context.Context) h.Node {
		return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Disabled: o.Disabled}, Label: kit.Msg("kit.clear"), OnClick: func() { replace(nil, true); notify(nil) }})
	})
	return o.Themed(h.Div(colTight.Sheet(), h.Div(items...), clear, hint(ctx, o.Common, id)), true)
}
