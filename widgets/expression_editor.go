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
	Diagnostics                                           rx.Getter[[]ExpressionDiagnostic]
	Preview                                               func(context.Context, string) kit.Text // called after mount and after each settled draft
	Debounce                                              time.Duration                          // wait before preview, zero starts immediately
	OnDraft                                               func(string, uint64)
	OnInsert                                              func(ExpressionIdentifier)
	OnUndo                                                func()
}

var expressionArea = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: block; width: 100%; min-width: 0; min-height: var(--fw-size-textarea); padding: var(--fw-pad-control-md); color: var(--fw-fg); background: var(--fw-surface-elev); border: var(--fw-line-default); border-radius: var(--fw-radius-sm); font: inherit; font-family: var(--fw-font-code); resize: vertical; overflow-wrap: anywhere"), ds.FocusRing, ds.Touch(), css.Disabled(css.Decls("opacity: var(--fw-opacity-disabled); cursor: not-allowed")))
}}

var expressionPanel = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0; color: var(--fw-fg)"))
}}

var expressionChoices = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-wrap: wrap; gap: var(--fw-space-xs); min-width: 0"))
}}

var expressionGroup = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("flex-basis: 100%; min-width: 0; color: var(--fw-fg-soft); font-size: var(--fw-text-sm); font-weight: var(--fw-weight-semibold)"))
}}

var expressionChoice = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("max-width: 100%; padding: var(--fw-space-xs) var(--fw-space-sm); color: var(--fw-fg); background: var(--fw-surface-alt); border: var(--fw-line-default); border-radius: var(--fw-radius-sm); font: inherit; overflow-wrap: anywhere"), ds.FocusRing, ds.Touch(), css.Hover(css.Decls("background: var(--fw-surface-hover)")), css.Disabled())
}}

var expressionDiag = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: block; padding-inline-start: var(--fw-space-sm); border: 0; border-inline-start: var(--fw-border-width-strong) solid var(--fw-amber); color: var(--fw-fg); background: transparent; text-align: start; font: inherit"), ds.FocusRing, ds.Touch())
}}

// ExpressionEditor provides a multiline draft, identifier insertion, diagnostics
// and an application-supplied preview. A new edit or disposal cancels the
// previous preview context. The callback runs outside browser dispatch and
// should stop work when the context is cancelled.
func ExpressionEditor(ctx context.Context, o ExpressionEditorOpts) h.Node {
	if o.Draft == nil {
		o.Draft = rx.New("")
	}
	id := o.ElementID(ctx, "expression")
	query := rx.New("")
	var revision uint64
	var history expressionHistory
	var fieldRef h.ElRef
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
			query.Set("")
		}
		lastDraft = source
		revision++
		if o.OnDraft != nil {
			o.OnDraft(source, revision)
		}
	})
	snapshot := func() expressionSnapshot {
		source := o.Draft.Peek()
		start, end := expressionSelection(&fieldRef, expressionByteToUTF16(source, len(source)))
		return expressionSnapshot{source, start, end}
	}
	updateQuery := func() {
		cur := snapshot()
		query.Set(expressionQuery(cur.source[:expressionUTF16ToByte(cur.source, cur.start)]))
	}
	restore := func(next expressionSnapshot) {
		localDraft = next.source
		o.Draft.Set(next.source)
		fieldRef.Focus()
		rx.AfterCommit(ctx, func() {
			if o.Draft.Peek() == next.source {
				fieldRef.SetSelection(h.TextSelection{Start: next.start, End: next.end})
			}
		})
		query.Set("")
	}
	// A keyboard user can jump directly to the first matching identifier.
	choices := make([]h.ElRef, len(o.Identifiers))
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
			updateQuery()
		}), h.OnKeyUp(func(h.Event) { updateQuery() }), h.OnClick(func(h.Event) { updateQuery() }),
		h.OnKeyDown(func(e h.Event) {
			if o.IsDisabled(rx.Untracked()) || e.IsComposing() || !(e.CtrlKey() || e.MetaKey()) {
				return
			}
			if e.Key() == " " {
				for i, item := range o.Identifiers {
					if IsExpressionIdentifierID(item.ID) && expressionMatches(item, query.Peek()) {
						e.PreventDefault()
						choices[i].Focus()
						break
					}
				}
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
	field := h.Textarea(fieldItems...)
	items := append(o.MotionItems(), expressionPanel.Sheet(), o.SizeAttr(), h.ID(id), o.Label.Attr(ctx, "data-label"))
	if !o.Label.Zero() {
		items = append(items, h.Label(h.HtmlFor(id+"-draft"), o.Label.Node(ctx)))
	}
	items = append(items, field)
	if len(o.Identifiers) != 0 {
		completionLabel := o.CompletionLabel
		if completionLabel.Zero() {
			completionLabel = kit.Msg("wg.expression.variables")
		}
		buttons := []h.Item{expressionChoices.Sheet(), h.Role("group"), completionLabel.Attr(ctx, "aria-label")}
		seenGroups := make(map[string]bool)
		for i, ident := range o.Identifiers {
			if !IsExpressionIdentifierID(ident.ID) {
				continue
			}
			if ident.Group != "" && !seenGroups[ident.Group] {
				seenGroups[ident.Group] = true
				buttons = append(buttons, h.Span(expressionGroup.Sheet(), h.T(ident.Group)))
			}
			item := ident
			buttons = append(buttons, h.Button(expressionChoice.Sheet(), h.Ref(&choices[i]), h.Type("button"), h.BindBoolAttr("hidden", func(t *rx.Track) bool { return !expressionMatches(item, query.Get(t)) }), item.Description.Attr(ctx, "title"), h.DisabledIf(o.IsDisabled), h.T(item.Name), h.On("click", func(h.Event) {
				if o.IsDisabled(rx.Untracked()) || !IsExpressionIdentifierID(item.ID) {
					return
				}
				current := snapshot()
				start, end := expressionUTF16ToByte(current.source, current.start), expressionUTF16ToByte(current.source, current.end)
				// Complete a partially typed variable instead of appending a second token.
				if start == end {
					prefix := current.source[:start]
					part := expressionQuery(prefix)
					if strings.HasSuffix(prefix, "${"+part) {
						start -= len(part) + 2
						if strings.HasPrefix(current.source[end:], "}") {
							end++
						}
					} else if strings.HasSuffix(prefix, "$"+part) {
						start -= len(part) + 1
					}
				}
				next, caret := InsertExpressionIdentifier(current.source, start, end, item)
				if next != current.source {
					history.apply(current)
				}
				offset := expressionByteToUTF16(next, caret)
				restore(expressionSnapshot{next, offset, offset})
				if o.OnInsert != nil {
					o.OnInsert(item)
				}
			})))
		}
		items = append(items, h.Div(buttons...))
	}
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
			}), h.Text(func(t *rx.Track) string { return row.Get(t).diagnostic.Message.Getter(ctx)(t) }))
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

func expressionQuery(s string) string {
	i := strings.LastIndexAny(s, " \t\n()+-*/,")
	return strings.TrimPrefix(strings.TrimPrefix(s[i+1:], "$"), "{")
}

func expressionMatches(item ExpressionIdentifier, query string) bool {
	query = strings.ToLower(strings.TrimSpace(query))
	return query == "" || strings.Contains(strings.ToLower(item.ID), query) || strings.Contains(strings.ToLower(item.Name), query) || strings.Contains(strings.ToLower(item.Group), query)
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
