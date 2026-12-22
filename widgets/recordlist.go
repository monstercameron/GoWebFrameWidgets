package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// RecordListOpts parameterises RecordList.
type RecordListOpts[T any] struct {
	kit.Common
	Label kit.Text       // accessible name; AriaLabel wins
	Items rx.Getter[[]T] // the records, in order
	Key   func(T) string // identifies a record; its row is drawn again only when the record changes
	Row   func(context.Context, T) RecordRowOpts
}

var recordListStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("list-style: none; margin: 0; padding: 0; min-width: 0; max-width: 100%"))
}}

// RecordList is a list of RecordRows with a rule between two rows and none
// before the first or after the last, so it can fill a Panel without padding.
// The rows keep their variant; a RecordRowDivided one draws no rule of its own
// here.
func RecordList[T any](ctx context.Context, o RecordListOpts[T]) h.Node {
	if ds.Dev {
		warn("RecordList", o.Common, o.problems())
	}
	if o.Items == nil || o.Key == nil || o.Row == nil {
		return h.Fragment()
	}
	id := o.ElementID(ctx, "recordlist")
	// Safari drops the list role of a list without markers.
	items := append(box(ctx, o.Common, id, recordListStyle.Sheet()), h.Role("list"), h.Data("record-list", "true"))
	if o.AriaLabel.Zero() && !o.Label.Zero() {
		items = append(items, o.Label.Attr(ctx, "aria-label"))
	}
	items = append(items, h.ForSlice(o.Items, o.Key, sameItem[T], func(_ context.Context, item rx.Read[T], _ rx.Read[int]) h.Node {
		return h.Li(redrawn(item, func(ctx context.Context, record T) h.Node {
			row := o.Row(ctx, record)
			row.Attrs = append(append([]h.Item(nil), row.Attrs...), h.Data("listed", "true"))
			return RecordRow(ctx, row)
		}))
	}))
	list := h.Ul(items...)
	if !o.Description.Zero() {
		list = h.Div(list, hint(ctx, o.Common, id))
	}
	return o.Themed(list, true)
}

// problems are the checks of RecordListOpts.
func (o RecordListOpts[T]) problems() []string {
	var p []string
	if o.Items == nil {
		p = append(p, "Items is nil, so nothing renders")
	}
	if o.Key == nil {
		p = append(p, "Key is nil; set it to identify each record")
	}
	if o.Row == nil {
		p = append(p, "Row is nil; set it to describe each row")
	}
	return p
}
