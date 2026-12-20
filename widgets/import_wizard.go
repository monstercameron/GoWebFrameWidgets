package widgets

import (
	"context"
	"slices"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// ImportColumn describes one source column and its available destination fields.
type ImportColumn struct {
	ID           string
	Title        kit.Text
	Destinations []ImportDestination
}

// ImportDestination is a field a source column can map to.
type ImportDestination struct {
	ID       string
	Label    kit.Text
	Required bool
}

// ImportRow is a staged record. Values and Errors are keyed by destination ID;
// callers own parsing and deduplication and may mark duplicates explicitly.
type ImportRow struct {
	ID        string
	Values    map[string]string
	Errors    map[string]kit.Text
	Duplicate bool
	Included  bool
}

// ImportWizardState holds mapping and staged rows across navigation. Its zero
// value is usable, and Back never discards corrections or duplicate decisions.
type ImportWizardState struct {
	Step      *rx.Signal[int]
	Page      *rx.Signal[int]
	Mappings  *rx.Signal[map[string]string]
	Rows      *rx.Signal[[]ImportRow]
	Canceled  *rx.Signal[bool]
	Committed *rx.Signal[bool]
}

func (s *ImportWizardState) init() {
	if s.Step == nil {
		s.Step = rx.New(0)
	}
	if s.Page == nil {
		s.Page = rx.New(0)
	}
	if s.Mappings == nil {
		s.Mappings = rx.NewEqual(map[string]string{}, nil)
	}
	if s.Rows == nil {
		s.Rows = rx.NewEqual([]ImportRow(nil), importRowsEqual)
	}
	if s.Canceled == nil {
		s.Canceled = rx.New(false)
	}
	if s.Committed == nil {
		s.Committed = rx.New(false)
	}
}

func importRowsEqual(a, b []ImportRow) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID || a[i].Duplicate != b[i].Duplicate || a[i].Included != b[i].Included || !importStringMapEqual(a[i].Values, b[i].Values) || !importTextMapEqual(a[i].Errors, b[i].Errors) {
			return false
		}
	}
	return true
}

func importStringMapEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func importTextMapEqual(a, b map[string]kit.Text) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if _, ok := b[k]; !ok || v.Zero() != b[k].Zero() {
			return false
		}
	}
	return true
}

// SetMapping records a source-to-destination mapping without changing other
// mappings. Duplicate destination assignments are allowed and reported by
// MappingErrors so applications can present and correct them.
func (s *ImportWizardState) SetMapping(sourceID, destinationID string) {
	s.init()
	m := cloneStringMap(s.Mappings.Peek())
	m[sourceID] = destinationID
	s.Mappings.Set(m)
}

func cloneStringMap(src map[string]string) map[string]string {
	out := make(map[string]string, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

// Correct changes one staged cell and clears that cell's error.
func (s *ImportWizardState) Correct(rowID, fieldID, value string) bool {
	s.init()
	rows := s.Rows.Peek()
	for i := range rows {
		if rows[i].ID != rowID {
			continue
		}
		rows = slices.Clone(rows)
		rows[i].Values = cloneStringMap(rows[i].Values)
		rows[i].Errors = cloneTextMap(rows[i].Errors)
		rows[i].Values[fieldID] = value
		delete(rows[i].Errors, fieldID)
		s.Rows.Set(rows)
		return true
	}
	return false
}

func cloneTextMap(src map[string]kit.Text) map[string]kit.Text {
	out := make(map[string]kit.Text, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

// ExcludeDuplicate excludes a duplicate row from the commit summary.
func (s *ImportWizardState) ExcludeDuplicate(rowID string) bool {
	s.init()
	rows := slices.Clone(s.Rows.Peek())
	for i := range rows {
		if rows[i].ID == rowID && rows[i].Duplicate {
			rows[i].Included = false
			s.Rows.Set(rows)
			return true
		}
	}
	return false
}

// MappingErrors reports missing required destinations and duplicate mappings.
func (s *ImportWizardState) MappingErrors(columns []ImportColumn) map[string]kit.Text {
	s.init()
	mappings := s.Mappings.Peek()
	used := make(map[string]int, len(columns))
	required := make(map[string]bool)
	for _, column := range columns {
		for _, destination := range column.Destinations {
			if destination.Required {
				required[destination.ID] = true
			}
		}
	}
	validMappings := make(map[string]string, len(columns))
	for _, column := range columns {
		destination := mappings[column.ID]
		if destination == "" {
			continue
		}
		for _, option := range column.Destinations {
			if option.ID == destination {
				validMappings[column.ID] = destination
				used[destination]++
				break
			}
		}
	}
	errors := make(map[string]kit.Text)
	for _, column := range columns {
		destination := mappings[column.ID]
		if destination == "" {
			continue
		}
		if _, valid := validMappings[column.ID]; !valid {
			errors[column.ID] = kit.Msg("wg.import.required")
		} else if used[destination] > 1 {
			errors[column.ID] = kit.Msg("wg.import.duplicate")
		}
	}
	if len(columns) > 0 {
		for destination := range required {
			if used[destination] == 0 && errors[columns[0].ID].Zero() {
				errors[columns[0].ID] = kit.Msg("wg.import.required")
			}
		}
	}
	return errors
}

// Back returns to mapping while preserving all user progress.
func (s *ImportWizardState) Back() { s.init(); s.Step.Set(0) }

// Cancel prevents commit until Retry and never invokes the commit callback.
func (s *ImportWizardState) Cancel() {
	s.init()
	if !s.Committed.Peek() {
		s.Canceled.Set(true)
	}
}

// Retry resumes a canceled draft. A successfully committed draft cannot run twice.
func (s *ImportWizardState) Retry() bool {
	s.init()
	if s.Committed.Peek() {
		return false
	}
	s.Canceled.Set(false)
	return true
}

// Accepted returns included, error-free staged rows in their original order.
func (s *ImportWizardState) Accepted() []ImportRow {
	s.init()
	out := make([]ImportRow, 0, len(s.Rows.Peek()))
	for _, row := range s.Rows.Peek() {
		if (!row.Duplicate || row.Included) && len(row.Errors) == 0 {
			out = append(out, row)
		}
	}
	return out
}

// ImportWizardOpts parameterises ImportWizard.
type ImportWizardOpts struct {
	kit.Common
	Label     kit.Text
	Columns   []ImportColumn
	State     *ImportWizardState
	PageSize  int
	OnCommit  func([]ImportRow)
	OnCancel  func()
	OnMapping func(sourceID, destinationID string)
}

var importWizardStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: grid; gap: var(--fw-space-md); min-width: 0"))
}}
var importMappingStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, var(--fw-size-col-card)), 1fr)); gap: var(--fw-space-sm); min-width: 0"))
}}
var importCellStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: block; padding: var(--fw-space-2xs); border: var(--fw-line-default); border-radius: var(--fw-radius-sm); overflow-wrap: anywhere"))
}}
var importTableScroll = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("max-width: 100%; min-width: 0; overflow-x: auto"))
}}

// ImportWizard stages and reviews application-parsed rows before invoking a
// single guarded commit callback. It performs no parsing, deduplication or I/O.
func ImportWizard(ctx context.Context, o ImportWizardOpts) h.Node {
	if o.State == nil {
		o.State = &ImportWizardState{}
	}
	o.State.init()
	if o.PageSize < 1 {
		o.PageSize = 20
	}
	id := o.ElementID(ctx, "import-wizard")
	steps := []Step{
		{Title: kit.Msg("wg.import.mapping"), Valid: func() bool {
			return len(o.State.MappingErrors(o.Columns)) == 0
		}, Body: func(ctx context.Context) h.Node { return importMappingPanel(ctx, o) }},
		{Title: kit.Msg("wg.import.review"), Body: func(ctx context.Context) h.Node {
			return h.Key(func(t *rx.Track) uint64 { return uint64(o.State.Page.Get(t)) }, func(context.Context, uint64) h.Node { return importReviewPanel(ctx, o) })
		}},
	}
	items := []h.Item{importWizardStyle.Sheet(), h.ID(id), o.SizeAttr(), o.Label.Attr(ctx, "aria-label")}
	items = append(items, o.Attrs...)
	items = append(items,
		Stepper(ctx, StepperOpts{Common: kit.Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: func(t *rx.Track) bool {
			return o.IsDisabled(t) || o.State.Canceled.Get(t) || o.State.Committed.Get(t)
		}}, Label: o.Label, Steps: steps, Value: o.State.Step,
			OnChange: func(step int) {
				if step == 0 {
					return
				}
				if len(o.State.MappingErrors(o.Columns)) == 0 {
					o.State.Step.Set(1)
				} else {
					o.State.Back()
				}
			},
			OnFinish: func() {
				if o.State.Canceled.Peek() || o.State.Committed.Peek() || len(o.State.MappingErrors(o.Columns)) != 0 || len(o.State.Accepted()) == 0 {
					return
				}
				o.State.Committed.Set(true)
				if o.OnCommit != nil {
					o.OnCommit(o.State.Accepted())
				}
			}}),
		kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: func(t *rx.Track) bool { return o.IsDisabled(t) || o.State.Canceled.Get(t) || o.State.Committed.Get(t) }}, Label: kit.Msg("wg.import.cancel"), OnClick: func() {
			if o.State.Canceled.Peek() || o.State.Committed.Peek() {
				return
			}
			o.State.Cancel()
			if o.OnCancel != nil {
				o.OnCancel()
			}
		}}),
		h.If(o.State.Canceled.Get, func(context.Context) h.Node {
			return kit.Button(ctx, kit.ButtonOpts{Common: inner(o.Common), Label: kit.Msg("wg.import.retry"), OnClick: func() { o.State.Retry() }})
		}))
	return o.Themed(h.Div(items...), true)
}

func importMappingPanel(ctx context.Context, o ImportWizardOpts) h.Node {
	items := []h.Item{importMappingStyle.Sheet()}
	for _, column := range o.Columns {
		column := column
		options := make([]kit.Option, 0, len(column.Destinations))
		for _, destination := range column.Destinations {
			options = append(options, kit.Option{Value: destination.ID, Label: destination.Label})
		}
		value := rx.New(o.State.Mappings.Peek()[column.ID])
		items = append(items, h.Div(kit.Select(ctx, kit.SelectOpts{Common: inner(o.Common), Label: column.Title, Value: value, Options: options, Placeholder: kit.Msg("wg.import.choose-destination"),
			OnChange: func(destination string) {
				o.State.SetMapping(column.ID, destination)
				if o.OnMapping != nil {
					o.OnMapping(column.ID, destination)
				}
			}}), h.If(func(t *rx.Track) bool {
			o.State.Mappings.Get(t)
			return !o.State.MappingErrors(o.Columns)[column.ID].Zero()
		}, func(context.Context) h.Node {
			return h.P(h.Role("alert"), o.State.MappingErrors(o.Columns)[column.ID].Node(ctx))
		})))
	}
	return h.Div(items...)
}

func importReviewPanel(ctx context.Context, o ImportWizardOpts) h.Node {
	allRows := o.State.Rows.Peek()
	acceptedLabel := kit.Msg("wg.import.accepted").Getter(ctx)
	reviewLabel := kit.Msg("wg.import.needs-review").Getter(ctx)
	totalPages := max(1, (len(allRows)+o.PageSize-1)/o.PageSize)
	page := min(max(o.State.Page.Peek(), 0), totalPages-1)
	start, end := page*o.PageSize, min((page+1)*o.PageSize, len(allRows))
	rows := allRows[start:end]
	if page != o.State.Page.Peek() {
		o.State.Page.Set(page)
	}
	body := []h.Item{}
	for _, row := range rows {
		cells := []h.Item{h.Th(h.Attr("scope", "row"), h.T(row.ID))}
		for _, col := range o.Columns {
			fieldID := o.State.Mappings.Peek()[col.ID]
			if fieldID == "" {
				fieldID = col.ID
			}
			value := rx.New(row.Values[fieldID])
			errText := row.Errors[fieldID]
			cells = append(cells, h.Td(importCellStyle.Sheet(), kit.TextField(ctx, kit.TextFieldOpts{Common: inner(o.Common), Label: col.Title,
				Value: value, Invalid: func(t *rx.Track) bool {
					for _, current := range o.State.Rows.Get(t) {
						if current.ID == row.ID {
							return !current.Errors[fieldID].Zero()
						}
					}
					return false
				}, Error: errText,
				OnInput: func(next string) { value.Set(next); o.State.Correct(row.ID, fieldID, next) }})))
		}
		if row.Duplicate {
			id := row.ID
			cells = append(cells, h.Td(kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: func(t *rx.Track) bool {
				for _, current := range o.State.Rows.Get(t) {
					if current.ID == id {
						return o.IsDisabled(t) || !current.Included
					}
				}
				return true
			}}, Label: kit.Msg("wg.import.exclude"), OnClick: func() { o.State.ExcludeDuplicate(id) }})))
		}
		body = append(body, h.Tr(cells...))
	}
	return h.Div(h.P(h.Role("status"), h.Text(func(t *rx.Track) string {
		current := o.State.Rows.Get(t)
		accepted, rejected := 0, 0
		for _, row := range current {
			if (!row.Duplicate || row.Included) && len(row.Errors) == 0 {
				accepted++
			} else {
				rejected++
			}
		}
		return acceptedLabel(t) + ": " + strconv.Itoa(accepted) + " · " + reviewLabel(t) + ": " + strconv.Itoa(rejected)
	})), h.Div(importTableScroll.Sheet(), h.Table(h.Caption(kit.Msg("wg.import.review").Node(ctx)),
		h.Thead(h.Tr(append([]h.Item{h.Th(h.Attr("scope", "col"), kit.Msg("wg.import.row").Node(ctx))}, importHeaders(ctx, o.Columns)...)...)), h.Tbody(body...)),
		h.Div(kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: func(t *rx.Track) bool { return o.IsDisabled(t) || o.State.Page.Get(t) <= 0 }}, Label: kit.Msg("wg.import.previous-batch"), OnClick: func() { o.State.Page.Update(func(n int) int { return max(0, n-1) }) }}),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: func(t *rx.Track) bool { return o.IsDisabled(t) || o.State.Page.Get(t) >= totalPages-1 }}, Label: kit.Msg("wg.import.next-batch"), OnClick: func() { o.State.Page.Update(func(n int) int { return min(totalPages-1, n+1) }) }}))))
}

func importHeaders(ctx context.Context, columns []ImportColumn) []h.Item {
	items := make([]h.Item, 0, len(columns))
	for _, column := range columns {
		items = append(items, h.Th(h.Attr("scope", "col"), column.Title.Node(ctx)))
	}
	return items
}
