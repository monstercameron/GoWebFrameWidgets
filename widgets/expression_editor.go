package widgets

import (
	"context"
	"strings"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// ExpressionDiagnostic marks a UTF-8 byte range in an expression draft.
type ExpressionDiagnostic struct {
	Start, End int
	Message    kit.Text
}

// ExpressionIdentifier is one searchable variable offered by the editor.
type ExpressionIdentifier struct {
	ID, Name, Group string
	Description     kit.Text
}

// The browser reports UTF-16 selection offsets. Keep them alongside the exact
// draft they refer to, even for undoing a replacement of selected text.
type expressionSnapshot struct {
	source     string
	start, end int
}

type expressionHistory struct{ undo, redo []expressionSnapshot }

func (h *expressionHistory) apply(before expressionSnapshot) {
	h.undo = append(h.undo, before)
	if len(h.undo) > 100 {
		h.undo[0] = expressionSnapshot{}
		h.undo = h.undo[1:]
	}
	clear(h.redo)
	h.redo = h.redo[:0]
}

func (h *expressionHistory) restore(current expressionSnapshot, redo bool) (expressionSnapshot, bool) {
	from, to := &h.undo, &h.redo
	if redo {
		from, to = to, from
	}
	if len(*from) == 0 {
		return expressionSnapshot{}, false
	}
	last := len(*from) - 1
	next := (*from)[last]
	(*from)[last] = expressionSnapshot{}
	*from = (*from)[:last]
	*to = append(*to, current)
	return next, true
}

// ExpressionEditorOpts parameterises ExpressionEditor. Evaluation and validation
// remain owned by the application. Only the latest preview can be displayed.
type ExpressionEditorOpts struct {
	kit.Common
	Label, Placeholder, CompletionLabel, DiagnosticsLabel kit.Text
	Draft                                                 *rx.Signal[string]
	Identifiers                                           []ExpressionIdentifier
	// IdentifiersFn supplies variables that change and takes precedence over Identifiers.
	IdentifiersFn rx.Getter[[]ExpressionIdentifier]
	// Token is the text a chosen variable inserts, such as its bare ID. nil, or an
	// empty result, inserts "${id}", and only for an ID that IsExpressionIdentifierID
	// accepts; with Token every ID that is not empty is offered.
	Token func(ExpressionIdentifier) string
	// MaxSuggestions is the most matching variables shown at once. The best
	// matches stay, and a note says how many more there are. 0 shows all.
	MaxSuggestions int
	// SuggestEmpty is whether variables show before anything is typed. nil shows
	// them; false opens the list while a word is typed, or with Ctrl+Space.
	SuggestEmpty *bool
	Diagnostics  rx.Getter[[]ExpressionDiagnostic]
	Preview      func(context.Context, string) kit.Text // called after mount and after each settled draft
	Debounce     time.Duration                          // wait before preview, zero starts immediately
	OnDraft      func(string, uint64)
	OnInsert     func(ExpressionIdentifier)
	OnUndo       func()
}

func (o ExpressionEditorOpts) validID(id string) bool {
	return IsExpressionIdentifierID(id) || o.Token != nil && id != ""
}

func (o ExpressionEditorOpts) token(item ExpressionIdentifier) string {
	if o.Token != nil {
		if token := o.Token(item); token != "" {
			return token
		}
	}
	return "${" + item.ID + "}"
}

var expressionArea = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: block; width: 100%; min-width: 0; min-height: var(--fw-size-textarea); padding: var(--fw-pad-control-md); color: var(--fw-fg); background: var(--fw-surface-elev); border: var(--fw-line-default); border-radius: var(--fw-radius-sm); font: inherit; font-family: var(--fw-font-code); resize: vertical; overflow-wrap: anywhere"), ds.FocusRing, ds.Touch(), css.Disabled(css.Decls("opacity: var(--fw-opacity-disabled); cursor: not-allowed")))
}}

var expressionPanel = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0; color: var(--fw-fg)"))
}}

var expressionDiag = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: block; padding-inline-start: var(--fw-space-sm); border: 0; border-inline-start: var(--fw-border-width-strong) solid var(--fw-amber); color: var(--fw-fg); background: transparent; text-align: start; font: inherit"), ds.FocusRing, ds.Touch())
}}

var expressionDiagExcerptStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: block; font-family: var(--fw-font-code); font-size: var(--fw-text-sm); white-space: pre-wrap; overflow-wrap: anywhere"))
}}

var expressionDiagMark = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("background: var(--fw-amber-tint); color: var(--fw-fg); text-decoration: underline; text-decoration-color: var(--fw-amber); text-decoration-thickness: var(--fw-border-width-strong); border-radius: var(--fw-radius-sm); white-space: pre-wrap"),
		css.Media("(forced-colors: active)", css.Decls("forced-color-adjust: none; background: Mark; color: MarkText")))
}}

// ExpressionEditor provides a multiline draft, identifier insertion, diagnostics
// and an application-supplied preview. A new edit or disposal cancels the
// previous preview context. The callback runs outside browser dispatch and
// should stop work when the context is cancelled.
//
// The variables are one listbox under the field. While a word is typed the
// arrow keys highlight a match and Enter inserts it at the caret in place of
// the word; with nothing highlighted Enter is a new line. Ctrl+Space highlights
// the first match, Escape gives the keys back to the text.
func ExpressionEditor(ctx context.Context, o ExpressionEditorOpts) h.Node {
	if ds.Dev {
		warn("ExpressionEditor", o.Common, o.problems())
	}
	if o.Draft == nil {
		o.Draft = rx.New("")
	}
	id := o.ElementID(ctx, "expression")
	var revision uint64
	var history expressionHistory
	var fieldRef h.ElRef
	snapshot := func() expressionSnapshot {
		source := o.Draft.Peek()
		start, end := expressionSelection(&fieldRef, expressionByteToUTF16(source, len(source)))
		return expressionSnapshot{source, start, end}
	}
	completer := newExpressionCompleter(ctx, o, id, &fieldRef, snapshot)
	lastDraft := o.Draft.Peek()
	localDraft := lastDraft
	rx.WatchSync(ctx, func(t *rx.Track) {
		source := o.Draft.Get(t)
		if source == lastDraft {
			return
		}
		if source != localDraft {
			// A replacement from the host must not expose the previous record via undo.
			history = expressionHistory{}
			localDraft = source
			completer.reset(expressionSnapshot{})
		}
		lastDraft = source
		revision++
		if o.OnDraft != nil {
			o.OnDraft(source, revision)
		}
	})
	restore := func(next expressionSnapshot) {
		localDraft = next.source
		o.Draft.Set(next.source)
		fieldRef.Focus()
		rx.AfterCommit(ctx, func() {
			if o.Draft.Peek() == next.source {
				fieldRef.SetSelection(h.TextSelection{Start: next.start, End: next.end})
			}
		})
		completer.reset(expressionSnapshot{})
	}
	completer.insert = func(item ExpressionIdentifier, query string) {
		current := snapshot()
		start, end := expressionUTF16ToByte(current.source, current.start), expressionUTF16ToByte(current.source, current.end)
		next, caret := expressionComplete(current.source, start, end, query, o.token(item), item.ID)
		if next != current.source {
			history.apply(current)
		}
		offset := expressionByteToUTF16(next, caret)
		done := expressionSnapshot{next, offset, offset}
		restore(done)
		// A bare name is a finished word: do not offer it again at once.
		completer.reset(done)
		if o.OnInsert != nil {
			o.OnInsert(item)
		}
	}
	var before expressionSnapshot
	fieldItems := []h.Item{expressionArea.Sheet(), h.ID(id + "-draft"), h.Attr("rows", "5"), h.BindValueFn(o.Draft.Get, nil), o.Placeholder.Attr(ctx, "placeholder")}
	if !o.AriaLabel.Zero() {
		fieldItems = append(fieldItems, o.AriaLabel.Attr(ctx, "aria-label"))
	} else if !o.Label.Zero() {
		fieldItems = append(fieldItems, o.Label.Attr(ctx, "aria-label"))
	}
	fieldItems = append(fieldItems,
		h.Ref(&fieldRef),
		h.BindAttr("aria-describedby", func(t *rx.Track) string {
			if !o.Description.Zero() {
				return id + "-description"
			}
			return ""
		}),
		h.DisabledIf(o.IsDisabled),
		h.OnBeforeInput(func(h.Event) { before = snapshot() }),
		h.OnInput(func(e h.Event) {
			if o.IsDisabled(rx.Untracked()) || e.Value() == o.Draft.Peek() {
				return
			}
			if before.source != o.Draft.Peek() {
				before = snapshot()
			}
			history.apply(before)
			before = expressionSnapshot{}
			localDraft = e.Value()
			o.Draft.Set(localDraft)
			completer.follow(true)
		}), h.OnKeyUp(func(h.Event) { completer.follow(false) }), h.OnClick(func(h.Event) { completer.follow(false) }),
		h.OnKeyDown(func(e h.Event) {
			if o.IsDisabled(rx.Untracked()) || e.IsComposing() {
				return
			}
			if completer.key(e) {
				e.PreventDefault()
				e.StopPropagation()
				return
			}
			if !e.CtrlKey() && !e.MetaKey() {
				return
			}
			z := strings.EqualFold(e.Key(), "z")
			if !z && !strings.EqualFold(e.Key(), "y") {
				return
			}
			e.PreventDefault()
			redo := !z || e.ShiftKey()
			if next, ok := history.restore(snapshot(), redo); ok {
				restore(next)
				if !redo && o.OnUndo != nil {
					o.OnUndo()
				}
			}
		}))
	suggests := len(o.Identifiers) != 0 || o.IdentifiersFn != nil
	if suggests {
		fieldItems = append(fieldItems, completer.fieldItems()...)
	}
	field := h.Textarea(fieldItems...)
	items := append(o.MotionItems(), expressionPanel.Sheet(), o.SizeAttr(), h.ID(id), o.Label.Attr(ctx, "data-label"))
	if !o.Label.Zero() {
		items = append(items, h.Label(h.HtmlFor(id+"-draft"), o.Label.Node(ctx)))
	}
	if suggests {
		completionLabel := o.CompletionLabel
		if completionLabel.Zero() {
			completionLabel = kit.Msg("wg.expression.variables")
		}
		field = completer.around(field, completionLabel)
	}
	items = append(items, field)
	if o.Diagnostics != nil {
		diagnosticsLabel := o.DiagnosticsLabel
		if diagnosticsLabel.Zero() {
			diagnosticsLabel = kit.Msg("wg.expression.checks")
		}
		// Several checks can flag the same range. Use list positions as keys and
		// consult the live row for both the message and selection on activation.
		type diagnosticRow struct {
			index      int
			diagnostic ExpressionDiagnostic
		}
		rows := func(t *rx.Track) []diagnosticRow {
			diags := o.Diagnostics(t)
			out := make([]diagnosticRow, len(diags))
			for i, d := range diags {
				out[i] = diagnosticRow{i, d}
			}
			return out
		}
		items = append(items, h.Div(feedback.Enter(o.Common, func(t *rx.Track) bool { return len(o.Diagnostics(t)) > 0 }, "fade"), h.Role("group"), diagnosticsLabel.Attr(ctx, "aria-label"), h.ForSlice(rows, func(d diagnosticRow) int { return d.index }, func(a, b diagnosticRow) bool { return false }, func(ctx context.Context, row rx.Read[diagnosticRow], _ rx.Read[int]) h.Node {
			hasExcerpt := func(t *rx.Track) bool {
				_, _, _, ok := expressionDiagExcerpt(o.Draft.Get(t), row.Get(t).diagnostic)
				return ok
			}
			excerpt := func(ctx context.Context) h.Node {
				return h.Code(expressionDiagExcerptStyle.Sheet(),
					h.Text(func(t *rx.Track) string {
						before, _, _, _ := expressionDiagExcerpt(o.Draft.Get(t), row.Get(t).diagnostic)
						return before
					}),
					h.Mark(expressionDiagMark.Sheet(), h.Text(func(t *rx.Track) string {
						_, mark, _, _ := expressionDiagExcerpt(o.Draft.Get(t), row.Get(t).diagnostic)
						return mark
					})),
					h.Text(func(t *rx.Track) string {
						_, _, after, _ := expressionDiagExcerpt(o.Draft.Get(t), row.Get(t).diagnostic)
						return after
					}),
					h.T(" "),
				)
			}
			return h.Button(expressionDiag.Sheet(), h.Type("button"), h.DisabledIf(o.IsDisabled), h.Click(func() {
				if o.IsDisabled(rx.Untracked()) {
					return
				}
				d := row.Peek().diagnostic
				source := o.Draft.Peek()
				start := expressionByteToUTF16(source, d.Start)
				end := max(start, expressionByteToUTF16(source, d.End))
				fieldRef.Focus()
				fieldRef.SetSelection(h.TextSelection{Start: start, End: end})
			}), h.If(hasExcerpt, excerpt), h.Span(h.Text(func(t *rx.Track) string { return row.Get(t).diagnostic.Message.Getter(ctx)(t) })))
		})))
	}
	if o.Preview != nil {
		items = append(items, expressionResult(ctx, o))
	}
	if !o.Description.Zero() {
		items = append(items, h.Div(h.ID(id+"-description"), o.Description.Node(ctx)))
	}
	return o.Themed(h.Div(items...), true)
}

// IsExpressionIdentifierID reports whether id is a safe dotted identifier made
// of ASCII letters, digits and underscores, with no leading digit.
func IsExpressionIdentifierID(id string) bool {
	if id == "" {
		return false
	}
	segmentStart := true
	for i := 0; i < len(id); i++ {
		c := id[i]
		if c == '.' {
			if segmentStart || i+1 == len(id) {
				return false
			}
			segmentStart = true
			continue
		}
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' {
			segmentStart = false
			continue
		}
		if !segmentStart && c >= '0' && c <= '9' {
			continue
		}
		return false
	}
	return true
}

// InsertExpressionIdentifier inserts a stable identifier at a UTF-8 byte range.
// The returned caret is after the inserted source token.
func InsertExpressionIdentifier(s string, start, end int, item ExpressionIdentifier) (string, int) {
	start = expressionClampBoundary(s, start)
	end = expressionClampBoundary(s, end)
	if end < start {
		end = start
	}
	if !IsExpressionIdentifierID(item.ID) {
		return s, start
	}
	token := "${" + item.ID + "}"
	return s[:start] + token + s[end:], start + len(token)
}

// CurrentExpressionDiagnostic returns the diagnostic containing a byte offset.
func CurrentExpressionDiagnostic(items []ExpressionDiagnostic, offset int) (ExpressionDiagnostic, bool) {
	for _, item := range items {
		if item.Start <= offset && offset < item.End {
			return item, true
		}
	}
	return ExpressionDiagnostic{}, false
}

// expressionDiagExcerpt splits source into before, marked, and after segments
// for a diagnostic with a valid non-empty UTF-8 range.
func expressionDiagExcerpt(source string, d ExpressionDiagnostic) (before, mark, after string, ok bool) {
	if d.Start < 0 || d.End <= d.Start || d.Start >= len(source) {
		return "", "", "", false
	}
	start := expressionClampBoundary(source, d.Start)
	end := expressionClampBoundary(source, d.End)
	if end <= start {
		return "", "", "", false
	}
	return source[:start], source[start:end], source[end:], true
}

func expressionClampBoundary(s string, offset int) int {
	if offset < 0 {
		return 0
	}
	if offset > len(s) {
		return len(s)
	}
	for offset > 0 && offset < len(s) && s[offset]&0xc0 == 0x80 {
		offset--
	}
	return offset
}

func expressionUTF16ToByte(s string, offset int) int {
	if offset <= 0 {
		return 0
	}
	units, bytes := 0, 0
	for _, r := range s {
		n := 1
		if r > 0xffff {
			n = 2
		}
		if units+n > offset {
			break
		}
		units += n
		bytes += len(string(r))
	}
	return bytes
}

func expressionByteToUTF16(s string, offset int) int {
	offset = expressionClampBoundary(s, offset)
	units := 0
	for _, r := range s[:offset] {
		units++
		if r > 0xffff {
			units++
		}
	}
	return units
}

func expressionSelection(ref *h.ElRef, fallback int) (int, int) {
	if sel, ok := ref.Selection(); ok {
		return sel.Start, sel.End
	}
	return fallback, fallback
}

// A seeded resource avoids running application work during SSR. On mount the
// first source change starts the preview. Each subsequent change cancels both
// the debounce timer and the in-flight callback through the resource context.
func expressionResult(ctx context.Context, o ExpressionEditorOpts) h.Node {
	mounted := rx.New(false)
	type request struct {
		active bool
		source string
	}
	resource := rx.NewResourceSource(ctx, func(t *rx.Track) request {
		if !mounted.Get(t) {
			return request{}
		}
		return request{true, o.Draft.Get(t)}
	}, func(ctx context.Context, r request) (kit.Text, error) {
		if o.Debounce > 0 {
			timer := time.NewTimer(o.Debounce)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				return kit.Text{}, ctx.Err()
			case <-timer.C:
			}
		}
		if err := ctx.Err(); err != nil {
			return kit.Text{}, err
		}
		return o.Preview(ctx, r.source), nil
	}, rx.WithInitial(kit.Text{}))
	return h.Output(h.Aria("live", "polite"), h.OnMount(func(context.Context, *h.ElRef) { mounted.Set(true) }),
		h.BindAttr("aria-busy", flag(resource.IsLoading)), h.Text(func(t *rx.Track) string {
			result, ready := resource.Data(t)
			if !ready {
				return ""
			}
			return result.Getter(ctx)(t)
		}))
}
