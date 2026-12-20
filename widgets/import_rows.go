package widgets

import (
	"context"
	"maps"

	"github.com/monstercameron/GoWebFrameWerks/rx"
)

// SetRows replaces the draft with a copy of the application-parsed rows.
// It returns false for a locked draft, leaving it untouched. Empty or duplicate
// IDs clear an editable draft and block submission until a valid replacement.
func (s *ImportWizardState) SetRows(rows []ImportRow) bool {
	s.init()
	if s.locked() {
		return false
	}
	seen := make(map[string]struct{}, len(rows))
	for _, row := range rows {
		if _, ok := seen[row.ID]; ok || row.ID == "" {
			s.badIDs.Set(true)
			s.rows.Clear()
			return false
		}
		seen[row.ID] = struct{}{}
	}
	owned := make([]ImportRow, len(rows))
	for i, row := range rows {
		owned[i] = cloneImportRow(row)
	}
	s.rows.SetAll(owned)
	s.badIDs.Set(false)
	return true
}

// Row reads an independent copy of one staged row. It tracks changes to the
// requested row and the list order, including removal and later insertion.
func (s *ImportWizardState) Row(t *rx.Track, id string) (ImportRow, bool) {
	s.init()
	s.rows.OrderVersion(t)
	row, ok := s.rows.Get(t, id)
	return cloneImportRow(row), ok
}

// Rows returns an independent snapshot of the entire draft in source order.
// Use Row for a single live value or Accepted for a commit snapshot.
func (s *ImportWizardState) Rows(t *rx.Track) []ImportRow {
	s.init()
	rows := s.rows.All(t)
	for i, row := range rows {
		rows[i] = cloneImportRow(row)
	}
	return rows
}

func cloneImportRow(row ImportRow) ImportRow {
	row.Values = maps.Clone(row.Values)
	row.Errors = maps.Clone(row.Errors)
	return row
}

// Accepted returns an independent snapshot of included, error-free rows in
// source order. Ambiguous or empty row IDs block the entire batch.
func (s *ImportWizardState) Accepted() []ImportRow {
	s.init()
	if s.badIDs.Peek() {
		return nil
	}
	rows := s.rows.PeekAll()
	n := 0
	for _, row := range rows {
		if (!row.Duplicate || row.Included) && len(row.Errors) == 0 {
			rows[n] = cloneImportRow(row)
			n++
		}
	}
	clear(rows[n:])
	return rows[:n:n]
}

type importSummary struct {
	accepted, invalid, excluded int
	badIDs                      bool
}

// Reuse the table's block subscriptions so an edit only revisits its own
// block. A value-only edit with unchanged counts stops at the block memo.
func (s *ImportWizardState) summary(ctx context.Context) rx.Getter[importSummary] {
	blocks := tableBlocks(ctx, s.rows.RowsSnapshot, func(a, b importSummary) bool { return a == b }, func(t *rx.Track, rows []rx.KeyedRow[string, ImportRow]) importSummary {
		var counts importSummary
		for _, r := range rows {
			row := r.Item.Get(t)
			switch {
			case row.Duplicate && !row.Included:
				counts.excluded++
			case len(row.Errors) > 0:
				counts.invalid++
			default:
				counts.accepted++
			}
		}
		return counts
	})
	return rx.NewMemo(ctx, func(t *rx.Track) importSummary {
		total := importSummary{badIDs: s.badIDs.Get(t)}
		for _, block := range blocks(t) {
			counts := block.Get(t)
			total.accepted += counts.accepted
			total.invalid += counts.invalid
			total.excluded += counts.excluded
		}
		return total
	}).Get
}
