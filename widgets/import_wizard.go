package widgets

import (
	"context"
	"maps"
	"slices"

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
// callers own parsing and deduplication. IDs must be unique and nonempty.
// Included applies only to duplicates. Other rows are included by default.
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
		s.Rows = rx.NewEqual([]ImportRow(nil), nil)
	}
	if s.Canceled == nil {
		s.Canceled = rx.New(false)
	}
	if s.Committed == nil {
		s.Committed = rx.New(false)
	}
}

func importRowEqual(a, b ImportRow) bool {
	// Text may carry a new reactive getter, even for an unchanged field ID.
	return a.ID == b.ID && a.Duplicate == b.Duplicate && a.Included == b.Included && len(a.Errors) == 0 && len(b.Errors) == 0 && maps.Equal(a.Values, b.Values)
}

// SetMapping records a source-to-destination mapping without changing other
// mappings. Duplicate destination assignments are allowed and reported by
// MappingErrors so applications can present and correct them.
func (s *ImportWizardState) SetMapping(sourceID, destinationID string) {
	s.init()
	if s.locked() {
		return
	}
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

// Correct applies an application-validated value and clears that cell's error.
// It returns false for a locked draft or an unknown row.
func (s *ImportWizardState) Correct(rowID, fieldID, value string) bool {
	return s.edit(rowID, fieldID, value, kit.Text{})
}

func (s *ImportWizardState) locked() bool { return s.Canceled.Peek() || s.Committed.Peek() }

func (s *ImportWizardState) edit(rowID, fieldID, value string, problem kit.Text) bool {
	s.init()
	if s.locked() {
		return false
	}
	rows := s.Rows.Peek()
	for i := range rows {
		if rows[i].ID != rowID {
			continue
		}
		rows = slices.Clone(rows)
		rows[i].Values = cloneStringMap(rows[i].Values)
		rows[i].Errors = cloneTextMap(rows[i].Errors)
		rows[i].Values[fieldID] = value
		if problem.Zero() {
			delete(rows[i].Errors, fieldID)
		} else {
			rows[i].Errors[fieldID] = problem
		}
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
	return s.includeDuplicate(rowID, false)
}

func (s *ImportWizardState) includeDuplicate(rowID string, include bool) bool {
	s.init()
	if s.locked() {
		return false
	}
	rows := s.Rows.Peek()
	for i := range rows {
		if rows[i].ID == rowID && rows[i].Duplicate {
			rows = slices.Clone(rows)
			rows[i].Included = include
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
	// Prefer an unassigned source that can actually supply the missing
	// destination. Keep duplicate and invalid assignment errors intact.
	missing := make(map[string]string)
	for _, column := range columns {
		for _, option := range column.Destinations {
			if option.Required && used[option.ID] == 0 {
				missing[option.ID] = column.ID
			}
		}
	}
	for _, column := range columns {
		if mappings[column.ID] != "" {
			continue
		}
		for _, option := range column.Destinations {
			if _, ok := missing[option.ID]; ok {
				errors[column.ID] = kit.Msg("wg.import.required")
				delete(missing, option.ID)
				break
			}
		}
	}
	for _, id := range missing {
		if errors[id].Zero() {
			errors[id] = kit.Msg("wg.import.required")
		}
	}
	return errors
}

// Back returns to mapping while preserving all user progress.
func (s *ImportWizardState) Back() {
	s.init()
	if !s.locked() {
		s.Step.Set(0)
	}
}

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

type importSummary struct {
	accepted, invalid, excluded int
	badIDs                      bool
}

// Retain only the validated IDs, so editing one cell does not rebuild a
// uniqueness map or keep a previous batch of values and errors alive.
func validImportIDs(rows []ImportRow, ids *[]string) bool {
	if ids != nil && slices.EqualFunc(*ids, rows, func(id string, row ImportRow) bool { return id == row.ID }) {
		return true
	}
	seen := make(map[string]struct{}, len(rows))
	for _, row := range rows {
		if _, exists := seen[row.ID]; exists || row.ID == "" {
			return false
		}
		seen[row.ID] = struct{}{}
	}
	if ids == nil {
		return true
	}
	*ids = make([]string, len(rows))
	for i := range rows {
		(*ids)[i] = rows[i].ID
	}
	return true
}

func summarizeImport(rows []ImportRow, ids *[]string) importSummary {
	summary := importSummary{badIDs: !validImportIDs(rows, ids)}
	for _, row := range rows {
		switch {
		case row.Duplicate && !row.Included:
			summary.excluded++
		case len(row.Errors) > 0:
			summary.invalid++
		default:
			summary.accepted++
		}
	}
	return summary
}

// Accepted returns an independent snapshot of included, error-free rows in
// source order. Ambiguous or empty row IDs block the entire batch.
func (s *ImportWizardState) Accepted() []ImportRow {
	s.init()
	rows := s.Rows.Peek()
	summary := summarizeImport(rows, nil)
	if summary.badIDs {
		return nil
	}
	out := make([]ImportRow, 0, summary.accepted)
	for _, row := range rows {
		if (!row.Duplicate || row.Included) && len(row.Errors) == 0 {
			row.Values = maps.Clone(row.Values)
			row.Errors = maps.Clone(row.Errors)
			out = append(out, row)
		}
	}
	return out
}

// ImportWizardOpts parameterises ImportWizard.
type ImportWizardOpts struct {
	kit.Common
	Label    kit.Text
	Columns  []ImportColumn
	State    *ImportWizardState
	PageSize int
	// ValidateCell checks user edits. Return zero to accept the value.
	// Without a validator each edit clears the existing error for that cell.
	ValidateCell func(rowID, fieldID, value string) kit.Text
	OnCommit     func([]ImportRow)
	OnCancel     func()
	OnMapping    func(sourceID, destinationID string)
}

var importWizardStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: grid; gap: var(--fw-space-md); min-width: 0"))
}}
var importMappingStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, var(--fw-size-col-card)), 1fr)); gap: var(--fw-space-sm); min-width: 0"))
}}
var importCellStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("padding: var(--fw-space-2xs); border: var(--fw-line-default); border-radius: var(--fw-radius-sm); overflow-wrap: anywhere; min-width: var(--fw-size-col-card)"))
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
	base := o.Common
	o.Disabled = func(t *rx.Track) bool {
		return base.IsDisabled(t) || o.State.Canceled.Get(t) || o.State.Committed.Get(t)
	}
	var ids []string
	summary := rx.NewMemo(ctx, func(t *rx.Track) importSummary { return summarizeImport(o.State.Rows.Get(t), &ids) })
	problems := rx.NewMemoEqual(ctx, nil, func(t *rx.Track) map[string]kit.Text {
		o.State.Mappings.Get(t)
		return o.State.MappingErrors(o.Columns)
	})
	blocked := func(t *rx.Track) bool {
		if len(problems.Get(t)) > 0 {
			return true
		}
		if o.State.Step.Get(t) == 0 {
			return false
		}
		current := summary.Get(t)
		return o.OnCommit == nil || current.badIDs || current.accepted == 0
	}
	steps := []Step{
		{Title: kit.Msg("wg.import.mapping"), Valid: func() bool {
			return len(o.State.MappingErrors(o.Columns)) == 0
		}, Body: func(ctx context.Context) h.Node { return importMappingPanel(ctx, o, problems.Get) }},
		{Title: kit.Msg("wg.import.review"), Body: func(ctx context.Context) h.Node {
			return importReviewPanel(ctx, o, summary.Get)
		}},
	}
	items := []h.Item{importWizardStyle.Sheet(), h.ID(id), h.Role("group"), o.SizeAttr(), o.Label.Attr(ctx, "aria-label")}
	items = append(items, o.Attrs...)
	items = append(items,
		Stepper(ctx, StepperOpts{Common: inner(o.Common), AdvanceDisabled: blocked, Label: o.Label, Steps: steps, Value: o.State.Step,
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
				if o.IsDisabled(rx.Untracked()) || blocked(rx.Untracked()) {
					return
				}
				snapshot := o.State.Accepted()
				if len(snapshot) == 0 {
					return
				}
				o.State.Committed.Set(true)
				o.OnCommit(snapshot)
			}}),
		kit.Button(ctx, kit.ButtonOpts{Common: inner(o.Common), Label: kit.Msg("wg.import.cancel"), OnClick: func() {
			if o.State.locked() {
				return
			}
			o.State.Cancel()
			if o.OnCancel != nil {
				o.OnCancel()
			}
		}}),
		h.If(o.State.Canceled.Get, func(ctx context.Context) h.Node {
			return kit.Button(ctx, kit.ButtonOpts{Common: inner(base), Label: kit.Msg("wg.import.retry"), OnClick: func() { o.State.Retry() }})
		}))
	return o.Themed(h.Div(items...), true)
}

func importMappingPanel(ctx context.Context, o ImportWizardOpts, problems rx.Getter[map[string]kit.Text]) h.Node {
	items := []h.Item{importMappingStyle.Sheet()}
	for _, column := range o.Columns {
		column := column
		options := make([]kit.Option, 0, len(column.Destinations))
		for _, destination := range column.Destinations {
			options = append(options, kit.Option{Value: destination.ID, Label: destination.Label})
		}
		value := rx.New(o.State.Mappings.Peek()[column.ID])
		rx.WatchSync(ctx, func(t *rx.Track) { value.Set(o.State.Mappings.Get(t)[column.ID]) })
		items = append(items, kit.Select(ctx, kit.SelectOpts{Common: inner(o.Common), Label: column.Title, Value: value, Options: options, Clearable: true, Placeholder: kit.Msg("wg.import.choose-destination"),
			Invalid: func(t *rx.Track) bool { return !problems(t)[column.ID].Zero() },
			Error:   kit.Fn(func(t *rx.Track) string { return problems(t)[column.ID].Getter(ctx)(t) }),
			OnChange: func(destination string) {
				o.State.SetMapping(column.ID, destination)
				if o.OnMapping != nil {
					o.OnMapping(column.ID, destination)
				}
			}}))
	}
	return h.Div(items...)
}
