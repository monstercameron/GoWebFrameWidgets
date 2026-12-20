package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/device"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// UploadStatus is the lifecycle state of one accepted queue item.
type UploadStatus string

// The states an UploadQueue item can have.
const (
	UploadQueued    UploadStatus = "queued"
	UploadRunning   UploadStatus = "running"
	UploadSucceeded UploadStatus = "succeeded"
	UploadFailed    UploadStatus = "failed"
	UploadCanceled  UploadStatus = "canceled"
)

// UploadItem is a selected file and its application-owned upload state.
// Progress is constrained to 0–100 by UploadQueueState.SetProgress.
type UploadItem struct {
	ID       string
	Attempt  uint64 // increments on each start, including retries
	File     device.File
	Status   UploadStatus
	Progress int
	Error    kit.Text
}

func uploadItemEqual(a, b UploadItem) bool {
	return a.ID == b.ID && a.Attempt == b.Attempt && a.Status == b.Status && a.Progress == b.Progress
}

// UploadQueueOpts parameterises UploadQueue.
type UploadQueueOpts struct {
	kit.Common
	Label         kit.Text
	State         *UploadQueueState
	MaxConcurrent int
	MaxFiles      int
	MaxFileBytes  int64
	MaxTotalBytes int64
	ValidateFile  func(device.File) kit.Text
	OnFiles       func([]device.File)
	OnStart       func(UploadItem)
	OnCancel      func(string)
	OnReject      func([]kit.FileRejection)
}

var uploadQueueStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: grid; gap: var(--fw-space-sm); min-width: 0"))
}}

var uploadQueueRow = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: grid; grid-template-columns: minmax(0, 1fr); overflow-wrap: anywhere; gap: var(--fw-space-sm); align-items: center; min-width: 0; padding: var(--fw-space-sm); border: var(--fw-line-default); border-radius: var(--fw-radius-sm)"))
}}

// UploadQueue displays a controlled queue and starts only as many items as
// MaxConcurrent permits. It never performs network work; OnStart is the
// application boundary for starting a transfer.
func UploadQueue(ctx context.Context, o UploadQueueOpts) h.Node {
	if o.State == nil {
		o.State = &UploadQueueState{}
	}
	if o.MaxConcurrent < 1 {
		o.MaxConcurrent = 1
	}
	id := o.ElementID(ctx, "upload-queue")
	group := &h.ElRef{}
	items := append(o.MotionItems(), uploadQueueStyle.Sheet(), h.ID(id), h.Ref(group), h.TabIndex(-1), o.SizeAttr(), h.Role("group"), o.Label.Attr(ctx, "aria-label"))
	items = append(items, o.Attrs...)
	picker := inner(o.Common)
	picker.ID = id + "-picker"
	items = append(items, fileDrop(ctx, FileDropOpts{
		Common: picker, Title: kit.Msg("wg.upload.choose"), Multiple: true, Compact: true,
		OnReject: o.OnReject, OnFiles: o.OnFiles,
	}, func(files []device.File) []kit.FileRejection {
		return o.State.Add(files, o.MaxFiles, o.MaxFileBytes, o.MaxTotalBytes, o.ValidateFile)
	}))
	rows := rx.NewMemoEqual(ctx, nil, o.State.rows)
	items = append(items, h.Div(uploadQueueStyle.Sheet(), h.Role("list"), h.ForSlice(rows.Get, func(item UploadItem) string { return item.ID }, uploadItemEqual, func(ctx context.Context, item rx.Read[UploadItem], _ rx.Read[int]) h.Node {
		return uploadRow(ctx, o, item, group)
	})))
	start := inner(o.Common)
	start.Disabled = func(t *rx.Track) bool {
		if o.IsDisabled(t) || o.OnStart == nil {
			return true
		}
		queued, active := false, 0
		for _, item := range rows.Get(t) {
			switch item.Status {
			case UploadQueued:
				queued = true
			case UploadRunning:
				active++
			}
		}
		return !queued || active >= o.MaxConcurrent
	}
	items = append(items, kit.Button(ctx, kit.ButtonOpts{Common: start, Label: kit.Msg("wg.upload.start"), OnClick: func() { o.State.Start(o.MaxConcurrent, o.OnStart) }}))
	return o.Themed(h.Div(items...), true)
}

func uploadRow(ctx context.Context, o UploadQueueOpts, item rx.Read[UploadItem], group *h.ElRef) h.Node {
	row := item.Peek()
	// File names and IDs are stable over the lifetime of a keyed row.
	retryable := func(status UploadStatus) bool { return status == UploadFailed || status == UploadCanceled }
	// Keep one button mounted when its action changes so keyboard focus
	// survives cancel and retry.
	cancel := kit.Msg("wg.upload.cancel").Getter(ctx)
	retry := kit.Msg("wg.upload.retry").Getter(ctx)
	label := kit.Fn(func(t *rx.Track) string {
		if retryable(item.Get(t).Status) {
			return retry(t)
		}
		return cancel(t)
	})
	action := inner(o.Common)
	action.AriaLabel = kit.Fn(func(t *rx.Track) string { return label.Getter(ctx)(t) + " " + row.File.Name })
	remove := inner(o.Common)
	remove.AriaLabel = kit.Msg("kit.remove", i18n.Str("label", row.File.Name))
	return h.Div(uploadQueueRow.Sheet(), h.Role("listitem"),
		h.Span(h.Role("status"), feedback.Change(o.Common, func(t *rx.Track) UploadStatus { return item.Get(t).Status }, "fade"), h.Text(func(t *rx.Track) string {
			current := item.Get(t)
			text := row.File.Name + " \u00b7 " + uploadStatusText(current.Status).Getter(ctx)(t)
			if !current.Error.Zero() {
				text += " \u2014 " + current.Error.Getter(ctx)(t)
			}
			return text
		})),
		kit.Progress(ctx, kit.ProgressOpts{Label: kit.Lit(row.File.Name), Value: func(t *rx.Track) float64 { return float64(o.State.rowProgress(t, item.Get(t))) }, Max: 100}),
		h.Div(ds.RowWrap,
			h.If(func(t *rx.Track) bool { return item.Get(t).Status != UploadSucceeded }, func(ctx context.Context) h.Node {
				return kit.Button(ctx, kit.ButtonOpts{Common: action, Label: label, OnClick: func() {
					if retryable(item.Peek().Status) {
						o.State.Retry(row.ID)
						return
					}
					o.State.Cancel(row.ID, o.OnCancel)
				}})
			}),
			h.If(func(t *rx.Track) bool {
				status := item.Get(t).Status
				return status == UploadSucceeded || retryable(status)
			}, func(ctx context.Context) h.Node {
				return kit.Button(ctx, kit.ButtonOpts{Common: remove, Label: remove.AriaLabel, Icon: "\u00d7", IconOnly: true, OnClick: func() {
					if o.State.Remove(row.ID) {
						group.Focus()
					}
				}})
			}),
		))
}

func uploadStatusText(status UploadStatus) kit.Text {
	key := "wg.upload.status.queued"
	switch status {
	case UploadRunning:
		key = "wg.upload.status.running"
	case UploadSucceeded:
		key = "wg.upload.status.succeeded"
	case UploadFailed:
		key = "wg.upload.status.failed"
	case UploadCanceled:
		key = "wg.upload.status.canceled"
	}
	return kit.Msg(key)
}
