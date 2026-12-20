package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/device"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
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
	File     device.File
	Status   UploadStatus
	Progress int
	Error    kit.Text
}

// UploadQueueState owns queue transitions while the application owns the
// actual transfer. Its zero value is ready to use.
type UploadQueueState struct {
	Items  *rx.Signal[[]UploadItem]
	active int
}

// Snapshot returns a copy of the current queue.
func (s *UploadQueueState) Snapshot() []UploadItem {
	if s.Items == nil {
		return nil
	}
	return append([]UploadItem(nil), s.Items.Peek()...)
}

func (s *UploadQueueState) init() {
	if s.Items == nil {
		s.Items = rx.NewEqual([]UploadItem(nil), uploadItemsEqual)
	}
}

func uploadItemsEqual(a, b []UploadItem) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID || a[i].File.Name != b[i].File.Name || a[i].File.Type != b[i].File.Type || a[i].File.Size != b[i].File.Size || a[i].Status != b[i].Status || a[i].Progress != b[i].Progress || a[i].Error.Zero() != b[i].Error.Zero() {
			return false
		}
	}
	return true
}

func uploadItemEqual(a, b UploadItem) bool {
	return a.ID == b.ID && a.File.Name == b.File.Name && a.File.Type == b.File.Type && a.File.Size == b.File.Size && a.Status == b.Status && a.Progress == b.Progress && a.Error.Zero() == b.Error.Zero()
}

// Add validates a batch atomically and appends accepted files with stable IDs.
// Rejected files never enter the queue and are returned without file reads.
func (s *UploadQueueState) Add(files []device.File, maxFiles int, maxFileBytes, maxTotalBytes int64, validate func(device.File) kit.Text) []kit.FileRejection {
	s.init()
	current := s.Snapshot()
	if maxFiles > 0 && len(current)+len(files) > maxFiles {
		rejected := make([]kit.FileRejection, 0, len(files))
		for i, file := range files {
			rejected = append(rejected, kit.FileRejection{Position: i, File: file, Code: kit.FileTooMany, Reason: kit.Msg("kit.file.too_many")})
		}
		return rejected
	}
	if maxTotalBytes > 0 {
		total := int64(0)
		for _, item := range current {
			if item.Status != UploadCanceled {
				total += item.File.Size
			}
		}
		for _, file := range files {
			total += file.Size
		}
		if total > maxTotalBytes {
			rejected := make([]kit.FileRejection, 0, len(files))
			for i, file := range files {
				rejected = append(rejected, kit.FileRejection{Position: i, File: file, Code: kit.FileBatchTooLarge, Reason: kit.Msg("kit.file.batch_large")})
			}
			return rejected
		}
	}
	if rejected := kit.ValidateFiles(files, maxFiles, maxFileBytes, maxTotalBytes, validate); len(rejected) != 0 {
		return rejected
	}
	items := current
	for _, file := range files {
		items = append(items, UploadItem{ID: uploadID(file, len(items)), File: file, Status: UploadQueued})
	}
	s.Items.Set(items)
	return nil
}

func uploadID(file device.File, n int) string { return file.Name + "-" + strconv.Itoa(n+1) }

// Start fills available execution slots and calls start once per item moved to
// UploadRunning. Transfer work and its cancellation context remain application-owned.
func (s *UploadQueueState) Start(limit int, start func(UploadItem)) {
	s.init()
	if limit < 1 || start == nil {
		return
	}
	items := s.Snapshot()
	started := make([]UploadItem, 0)
	for i := range items {
		if s.active >= limit {
			break
		}
		if items[i].Status != UploadQueued {
			continue
		}
		items[i].Status = UploadRunning
		s.active++
		started = append(started, items[i])
	}
	s.Items.Set(items)
	for _, item := range started {
		start(item)
	}
}

// SetProgress updates progress for a running item, clamped to 0–100.
func (s *UploadQueueState) SetProgress(id string, progress int) bool {
	s.init()
	items := s.Snapshot()
	for i := range items {
		if items[i].ID != id || items[i].Status != UploadRunning {
			continue
		}
		items[i].Progress = max(0, min(progress, 100))
		s.Items.Set(items)
		return true
	}
	return false
}

// Finish completes one running item and releases its execution slot.
func (s *UploadQueueState) Finish(id string, err kit.Text) bool {
	s.init()
	items := s.Snapshot()
	for i := range items {
		if items[i].ID != id || items[i].Status != UploadRunning {
			continue
		}
		s.active--
		items[i].Error = err
		if err.Zero() {
			items[i].Status, items[i].Progress = UploadSucceeded, 100
		} else {
			items[i].Status = UploadFailed
		}
		s.Items.Set(items)
		return true
	}
	return false
}

// Cancel marks a queued or running item canceled. onCancel lets the owner stop
// its transfer context; canceled items cannot be completed by a late callback.
func (s *UploadQueueState) Cancel(id string, onCancel func(string)) bool {
	s.init()
	items := s.Snapshot()
	for i := range items {
		if items[i].ID != id || (items[i].Status != UploadQueued && items[i].Status != UploadRunning) {
			continue
		}
		if items[i].Status == UploadRunning {
			s.active--
		}
		items[i].Status = UploadCanceled
		s.Items.Set(items)
		if onCancel != nil {
			onCancel(id)
		}
		return true
	}
	return false
}

// Retry keeps the item's ID, clears its previous result and queues it again.
func (s *UploadQueueState) Retry(id string) bool {
	s.init()
	items := s.Snapshot()
	for i := range items {
		if items[i].ID != id || (items[i].Status != UploadFailed && items[i].Status != UploadCanceled) {
			continue
		}
		items[i].Status, items[i].Progress, items[i].Error = UploadQueued, 0, kit.Text{}
		s.Items.Set(items)
		return true
	}
	return false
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
	return css.Style(css.Decls("display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: var(--fw-space-sm); align-items: center; min-width: 0; padding: var(--fw-space-sm); border: var(--fw-line-default); border-radius: var(--fw-radius-sm)"))
}}

// UploadQueue displays a controlled queue and starts only as many items as
// MaxConcurrent permits. It never performs network work; OnStart is the
// application boundary for starting a transfer.
func UploadQueue(ctx context.Context, o UploadQueueOpts) h.Node {
	if o.State == nil {
		o.State = &UploadQueueState{}
	}
	o.State.init()
	if o.MaxConcurrent < 1 {
		o.MaxConcurrent = 1
	}
	id := o.ElementID(ctx, "upload-queue")
	items := []h.Item{uploadQueueStyle.Sheet(), h.ID(id), o.SizeAttr(), h.Role("group"), o.Label.Attr(ctx, "aria-label")}
	items = append(items, o.Attrs...)
	items = append(items, kit.FileField(ctx, kit.FileFieldOpts{Common: inner(o.Common), Label: kit.Msg("wg.upload.choose"), Multiple: true, MaxFiles: o.MaxFiles,
		MaxFileBytes: o.MaxFileBytes, MaxTotalBytes: o.MaxTotalBytes, ValidateFile: o.ValidateFile,
		OnReject: o.OnReject, OnFiles: func(files []device.File) {
			if rejected := o.State.Add(files, o.MaxFiles, o.MaxFileBytes, o.MaxTotalBytes, o.ValidateFile); len(rejected) > 0 {
				if o.OnReject != nil {
					o.OnReject(rejected)
				}
				return
			}
			if o.OnFiles != nil {
				o.OnFiles(files)
			}
		}}))
	items = append(items, h.Div(uploadQueueStyle.Sheet(), h.Role("list"), h.ForSlice(func(t *rx.Track) []UploadItem { return o.State.Items.Get(t) }, func(item UploadItem) string { return item.ID }, uploadItemEqual, func(ctx context.Context, item rx.Read[UploadItem], _ rx.Read[int]) h.Node {
		return h.Div(uploadQueueRow.Sheet(), h.Role("listitem"), h.Span(h.Role("status"), h.Text(func(t *rx.Track) string {
			current := item.Get(t)
			return current.File.Name + " · " + uploadStatusText(ctx, current.Status).Getter(ctx)(t)
		})),
			kit.Progress(ctx, kit.ProgressOpts{Label: kit.Fn(func(t *rx.Track) string { return item.Get(t).File.Name }), Value: func(t *rx.Track) float64 { return float64(item.Get(t).Progress) }, Max: 100}),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: func(t *rx.Track) bool {
				status := item.Get(t).Status
				return o.IsDisabled(t) || (status != UploadQueued && status != UploadRunning)
			}}, Label: kit.Msg("wg.upload.cancel"), OnClick: func() { o.State.Cancel(item.Peek().ID, o.OnCancel) }}),
			h.If(func(t *rx.Track) bool {
				status := item.Get(t).Status
				return status == UploadFailed || status == UploadCanceled
			}, func(context.Context) h.Node {
				return kit.Button(ctx, kit.ButtonOpts{Common: inner(o.Common), Label: kit.Msg("wg.upload.retry"), OnClick: func() { o.State.Retry(item.Peek().ID) }})
			}))
	})))
	items = append(items, kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: func(*rx.Track) bool { return o.OnStart == nil }}, Label: kit.Msg("wg.upload.start"), OnClick: func() { o.State.Start(o.MaxConcurrent, o.OnStart) }}))
	return o.Themed(h.Div(items...), true)
}

func uploadStatusText(ctx context.Context, status UploadStatus) kit.Text {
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
