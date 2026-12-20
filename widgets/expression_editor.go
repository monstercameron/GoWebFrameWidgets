package widgets

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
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

// ExpressionPreview is a versioned result from an application-owned evaluator.
type ExpressionPreview struct {
	Revision uint64
	Result   kit.Text
	Pending  bool
}

type expressionHistory struct{ undo, redo []string }

func (h *expressionHistory) apply(before, after string) {
	if before == after {
		return
	}
	h.undo = append(h.undo, before)
	if len(h.undo) > 100 {
		h.undo = h.undo[1:]
	}
	h.redo = h.redo[:0]
}

func (h *expressionHistory) previous(current string) (string, bool) {
	if len(h.undo) == 0 {
		return "", false
	}
	next := h.undo[len(h.undo)-1]
	h.undo = h.undo[:len(h.undo)-1]
	h.redo = append(h.redo, current)
	return next, true
}

func (h *expressionHistory) next(current string) (string, bool) {
	if len(h.redo) == 0 {
		return "", false
	}
	next := h.redo[len(h.redo)-1]
	h.redo = h.redo[:len(h.redo)-1]
	h.undo = append(h.undo, current)
	return next, true
}

// ExpressionEditorOpts parameterises ExpressionEditor. Evaluation and validation
// remain owned by the application; results carrying an older revision are ignored.
type ExpressionEditorOpts struct {
	kit.Common
	Label, Placeholder, CompletionLabel, DiagnosticsLabel kit.Text
	Draft                                                 *rx.Signal[string]
	Identifiers                                           []ExpressionIdentifier
	Diagnostics                                           rx.Getter[[]ExpressionDiagnostic]
	Preview                                               rx.Getter[ExpressionPreview]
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
// and an application supplied preview. Preview scheduling and cancellation belong
// to the caller; set only the latest ExpressionPreview revision.
func ExpressionEditor(ctx context.Context, o ExpressionEditorOpts) h.Node {
	if o.Draft == nil {
		o.Draft = rx.New("")
	}
	id := o.ElementID(ctx, "expression")
	query := rx.New("")
	revision := rx.New(uint64(0))
	lastDraft := o.Draft.Peek()
	rx.WatchSync(ctx, func(t *rx.Track) {
		source := o.Draft.Get(t)
		if source == lastDraft {
			return
		}
		lastDraft = source
		revision.Update(func(n uint64) uint64 { return n + 1 })
		if o.OnDraft != nil {
			o.OnDraft(source, revision.Peek())
		}
	})
	var history expressionHistory
	updateDraft := func(source string, record bool) {
		current := o.Draft.Peek()
		if record && source != current {
			history.apply(current, source)
		}
		o.Draft.Set(source)
	}
	var fieldRef h.ElRef
	updateQuery := func() {
		source := o.Draft.Peek()
		start, _ := expressionSelection(&fieldRef, expressionByteToUTF16(source, len(source)))
		query.Set(expressionQuery(source[:expressionUTF16ToByte(source, start)]))
	}
	fieldItems := []h.Item{expressionArea.Sheet(), h.ID(id + "-draft"), h.Attr("rows", "5"), h.BindValue(o.Draft), o.Placeholder.Attr(ctx, "placeholder")}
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
		h.DisabledIf(o.IsDisabled), h.OnInput(func(e h.Event) {
			updateDraft(e.Value(), true)
			updateQuery()
		}), h.On("keyup", func(h.Event) { updateQuery() }), h.On("click", func(h.Event) { updateQuery() }), h.OnKeyDown(func(e h.Event) {
			if (e.CtrlKey() || e.MetaKey()) && !e.IsComposing() && !e.ShiftKey() && strings.EqualFold(e.Key(), "z") && len(history.undo) > 0 {
				e.PreventDefault()
				if previous, ok := history.previous(o.Draft.Peek()); ok {
					updateDraft(previous, false)
					fieldRef.Focus()
					setExpressionSelection(&fieldRef, expressionByteToUTF16(previous, len(previous)))
					if o.OnUndo != nil {
						o.OnUndo()
					}
				}
			} else if (e.CtrlKey() || e.MetaKey()) && !e.IsComposing() && (e.Key() == "y" || e.ShiftKey() && strings.EqualFold(e.Key(), "z")) && len(history.redo) > 0 {
				e.PreventDefault()
				if next, ok := history.next(o.Draft.Peek()); ok {
					updateDraft(next, false)
					fieldRef.Focus()
					setExpressionSelection(&fieldRef, expressionByteToUTF16(next, len(next)))
				}
			}
		}))
	field := h.Textarea(fieldItems...)
	items := []h.Item{expressionPanel.Sheet(), o.SizeAttr(), h.ID(id), o.Label.Attr(ctx, "data-label")}
	if !o.Label.Zero() {
		items = append(items, h.Label(h.HtmlFor(id+"-draft"), o.Label.Node(ctx)))
	}
	items = append(items, field)
	if len(o.Identifiers) != 0 {
		completionLabel := o.CompletionLabel
		if completionLabel.Zero() {
			completionLabel = kit.Msg("wg.expression.variables")
		}
		buttons := []h.Item{expressionChoices.Sheet(), h.Aria("label", completionLabel.Resolve(ctx))}
		seenGroups := make(map[string]bool)
		for _, ident := range o.Identifiers {
			if ident.Group != "" && !seenGroups[ident.Group] {
				seenGroups[ident.Group] = true
				buttons = append(buttons, h.Span(expressionGroup.Sheet(), h.T(ident.Group)))
			}
			item := ident
			buttons = append(buttons, h.Button(expressionChoice.Sheet(), h.Type("button"), h.BindBoolAttr("hidden", func(t *rx.Track) bool { return !expressionMatches(item, query.Get(t)) }), item.Description.Attr(ctx, "title"), h.DisabledIf(o.IsDisabled), h.T(item.Name), h.On("click", func(h.Event) {
				fallback := expressionByteToUTF16(o.Draft.Peek(), len(o.Draft.Peek()))
				start16, end16 := expressionSelection(&fieldRef, fallback)
				start, end := expressionUTF16ToByte(o.Draft.Peek(), start16), expressionUTF16ToByte(o.Draft.Peek(), end16)
				next, caret := InsertExpressionIdentifier(o.Draft.Peek(), start, end, item)
				updateDraft(next, true)
				fieldRef.Focus()
				rx.AfterCommit(ctx, func() {
					if o.Draft.Peek() == next {
						setExpressionSelection(&fieldRef, expressionByteToUTF16(next, caret))
					}
				})
				query.Set("")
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
		diagnostics := rx.NewKeyedListEqual(o.Diagnostics(rx.Untracked()), func(item ExpressionDiagnostic) string { return strconv.Itoa(item.Start) + ":" + strconv.Itoa(item.End) }, nil)
		rx.WatchSync(ctx, func(t *rx.Track) { rx.ReconcileEqual(ctx, diagnostics, o.Diagnostics(t), nil) })
		items = append(items, h.Div(h.Aria("label", diagnosticsLabel.Resolve(ctx)), h.For(diagnostics, func(_ context.Context, row rx.Read[ExpressionDiagnostic], _ rx.Read[int]) h.Node {
			d := row.Peek()
			return h.Button(expressionDiag.Sheet(), h.Type("button"), h.On("click", func(h.Event) {
				setExpressionSelection(&fieldRef, expressionByteToUTF16(o.Draft.Peek(), d.Start))
				fieldRef.Focus()
			}), d.Message.Node(ctx))
		})))
	}
	if o.Preview != nil {
		items = append(items, h.Output(h.Aria("live", "polite"), h.Text(func(t *rx.Track) string {
			p := o.Preview(t)
			if p.Pending || p.Revision < revision.Get(t) {
				return ""
			}
			return p.Result.Getter(ctx)(t)
		})))
	}
	if !o.Description.Zero() {
		items = append(items, h.Div(h.ID(id+"-description"), o.Description.Node(ctx)))
	}
	return o.Themed(h.Div(items...), true)
}

func expressionQuery(s string) string {
	i := strings.LastIndexAny(s, " \t\n()+-*/,")
	return strings.TrimLeft(s[i+1:], "$")
}

func expressionMatches(item ExpressionIdentifier, query string) bool {
	query = strings.ToLower(strings.TrimSpace(query))
	return query == "" || strings.Contains(strings.ToLower(item.Name), query) || strings.Contains(strings.ToLower(item.Group), query)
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

func setExpressionSelection(ref *h.ElRef, offset int) {
	ref.SetSelection(h.TextSelection{Start: offset, End: offset})
}
