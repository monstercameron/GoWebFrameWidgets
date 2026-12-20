package kit

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/device"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
)

// FileFieldOpts parameterises FileField.
type FileFieldOpts struct {
	Common
	Name          string // form field name for multipart submissions
	Label         Text
	Prompt        Text   // button text; defaults to a translated "Choose file"
	Accept        string // for example image/*,.pdf
	Multiple      bool
	Capture       string // user or environment, to open the camera on phones
	Required      bool
	MaxFiles      int                // maximum accepted files; zero is unlimited
	MaxFileBytes  int64              // maximum bytes per file; zero is unlimited
	MaxTotalBytes int64              // maximum bytes in the batch; zero is unlimited
	Reset         *rx.Signal[uint64] // increment to clear and remount the native input
	ValidateFile  func(device.File) Text
	OnReject      func([]FileRejection)
	OnChange      func(count int)     // number of files chosen
	OnFiles       func([]device.File) // ordered selection, empty when cleared
}

// FileField renders the browser's file input as a button with a translated
// summary of the selection. The real input stays focusable and keyboard
// operable. Rejection clears the whole selection and calls OnChange(0) and
// OnFiles(nil) before OnReject. The caller's Reset signal is read-only to
// the control. OnFiles receives file handles after OnChange. Read file contents
// outside the event handler, for example in app.Go. Client-side limits are a
// convenience; upload handlers must validate the files again on the server.
func FileField(ctx context.Context, o FileFieldOpts) h.Node {
	if ds.Dev {
		warn("FileField", o.Common, o.Label, o.problems())
	}
	id := o.ElementID(ctx, "ff")
	count := rx.New(0)
	// A rejection must empty the multipart input without changing the
	// caller's reset signal or clearing other fields that share it.
	generation := rx.New(uint64(0))
	type problem struct {
		position Text
		name     string
		reason   Text
	}
	problems := rx.NewEqual([]problem(nil), nil)
	invalid := func(t *rx.Track) bool { return len(problems.Get(t)) > 0 }
	message := Fn(func(t *rx.Track) string {
		items := problems.Get(t)
		lines := make([]string, 0, len(items))
		for _, item := range items {
			lines = append(lines, item.position.Getter(ctx)(t)+": "+item.name+" \u2014 "+item.reason.Getter(ctx)(t))
		}
		return strings.Join(lines, "\n")
	})
	notify := func(files []device.File) {
		if o.OnChange != nil {
			o.OnChange(len(files))
		}
		if o.OnFiles != nil {
			o.OnFiles(files)
		}
	}
	refocus := false
	clear := func(rejected []FileRejection, focus bool) {
		var items []problem
		for _, r := range rejected {
			position := Msg("kit.file.position", i18n.Str("n", strconv.Itoa(r.Position+1)))
			items = append(items, problem{position, r.File.Name, r.Reason})
		}
		refocus = focus
		rx.Batch(ctx, func() {
			count.Set(0)
			problems.Set(items)
			generation.Set(generation.Peek() + 1)
		})
		notify(nil)
	}
	if o.Reset != nil {
		lastReset := o.Reset.Peek()
		rx.WatchSync(ctx, func(t *rx.Track) {
			if current := o.Reset.Get(t); current != lastReset {
				lastReset = current
				clear(nil, false)
			}
		})
	}
	prompt := o.Prompt
	if prompt.Zero() {
		prompt = Msg("kit.choosefile")
	}
	in := []h.Item{ds.SrOnly, h.ID(id), h.Type("file"), o.SizeAttr(),
		device.BindFiles(func(files []device.File) {
			if o.IsDisabled(rx.Untracked()) {
				return
			}
			if rejected := ValidateFiles(files, o.MaxFiles, o.MaxFileBytes, o.MaxTotalBytes, o.ValidateFile); len(rejected) > 0 {
				clear(rejected, true)
				if o.OnReject != nil {
					o.OnReject(rejected)
				}
				return
			}
			problems.Set(nil)
			count.Set(len(files))
			notify(files)
		})}
	if o.Name != "" {
		in = append(in, h.Name(o.Name))
	}
	if o.Accept != "" {
		in = append(in, h.Attr("accept", o.Accept))
	}
	if o.Multiple {
		in = append(in, h.Multiple(true))
	}
	if o.Capture != "" {
		in = append(in, h.Attr("capture", o.Capture))
	}
	if o.Required {
		in = append(in, h.Required(true))
	}
	if !o.AriaLabel.Zero() {
		in = append(in, o.AriaLabel.Attr(ctx, "aria-label"))
	} else if !o.Label.Zero() {
		in = append(in, h.Aria("labelledby", id+"-label "+id+"-prompt"))
	}
	in = append(in, describedBy(id, o.Common, true), h.BindAttr("aria-invalid", boolStr(invalid)))
	in = append(in, o.disabledItems()...)
	in = append(in, o.Attrs...)

	summary := fileSummary(ctx, count)
	input := h.Key(generation.Get, func(context.Context, uint64) h.Node {
		if refocus {
			refocus = false
			return h.Input(append(in, h.OnMount(func(_ context.Context, el *h.ElRef) { el.Focus() }))...)
		}
		return h.Input(in...)
	})
	picker := h.Label(fileButton.Sheet(), h.HtmlFor(id), o.SizeAttr(), h.BindAttr("data-disabled", boolStr(func(t *rx.Track) bool { return orFalse(o.Disabled, t) })),
		input, h.Span(h.ID(id+"-prompt"), cText.Sheet(), prompt.Node(ctx)))
	clearButton := h.If(func(t *rx.Track) bool { return count.Get(t) > 0 }, func(context.Context) h.Node {
		return Button(ctx, ButtonOpts{Common: Common{Disabled: o.Disabled}, Label: Msg("kit.clear"), OnClick: func() { clear(nil, true) }})
	})
	return o.Themed(h.Div(append([]h.Item{cField.Sheet(), h.Span(h.ID(id+"-label"), cLabel.Sheet(), o.Label.Node(ctx), requiredMark(ctx, o.Required)),
		h.Div(ds.RowWrap, picker, h.Span(ds.Muted, cText.Sheet(), h.Aria("live", "polite"), h.Text(summary), feedback.Change(o.Common, count.Get, "scale")), clearButton), descNode(ctx, id, o.Common), errorRegion(ctx, id, invalid, message, o.Common)}, o.MotionItems()...)...), true)
}

// fileSummary is the translated "no file chosen" or "n files chosen" text.
func fileSummary(ctx context.Context, count *rx.Signal[int]) rx.Getter[string] {
	none := Msg("kit.nofile").Getter(ctx)
	some := i18n.BindPlural(ctx, "kit.files", func(t *rx.Track) float64 { return float64(count.Get(t)) })
	return func(t *rx.Track) string {
		if count.Get(t) == 0 {
			return none(t)
		}
		if s := some(t); s != "kit.files" {
			return s
		}
		// No catalogue: the same English fallback Msg has.
		forms := Plurals("en")["kit.files"]
		form := forms.Other
		if count.Get(t) == 1 {
			form = forms.One
		}
		return strings.ReplaceAll(form, "{count}", strconv.Itoa(count.Get(t)))
	}
}

func requiredMark(ctx context.Context, required bool) h.Node {
	if !required {
		return h.Fragment()
	}
	return h.Fragment(h.Span(cReq.Sheet(), h.Aria("hidden", "true"), h.T(" *")), h.Span(ds.SrOnly, Msg("kit.required").Node(ctx)))
}
