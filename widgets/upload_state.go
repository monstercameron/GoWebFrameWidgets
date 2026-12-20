package widgets

import (
	"slices"
	"strconv"
	"sync"

	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/device"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// UploadQueueState coordinates concurrent transfers. Its zero value is ready
// to use. Do not copy it after first use. The application owns the transfers.
type UploadQueueState struct {
	mu          sync.Mutex
	items       []UploadItem
	index       map[string]int
	active      int
	nextID      uint64
	revision    uint64
	changed     *rx.Signal[uint64]
	rowsChanged *rx.Signal[uint64]
	progress    map[string]*rx.Signal[uint64]
}

// Snapshot returns an independent copy of the current queue.
func (s *UploadQueueState) Snapshot() []UploadItem {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.items)
}

// Items returns a reactive snapshot. Later updates never mutate this slice.
func (s *UploadQueueState) Items(t *rx.Track) []UploadItem {
	return s.observe(t, &s.changed)
}

func (s *UploadQueueState) observe(t *rx.Track, signal **rx.Signal[uint64]) []UploadItem {
	s.mu.Lock()
	if *signal == nil {
		*signal = rx.New(s.revision)
	}
	changed := *signal
	s.mu.Unlock()
	changed.Get(t)
	return s.Snapshot()
}

// The keyed list tracks membership and lifecycle transitions. Only a running
// row needs to subscribe to its own progress, which can change many times
// between transitions.
func (s *UploadQueueState) rows(t *rx.Track) []UploadItem {
	return s.observe(t, &s.rowsChanged)
}

func (s *UploadQueueState) rowProgress(t *rx.Track, row UploadItem) int {
	if row.Status != UploadRunning {
		return row.Progress
	}
	s.mu.Lock()
	if s.runningLocked(row) == nil {
		s.mu.Unlock()
		return row.Progress
	}
	if s.progress == nil {
		s.progress = make(map[string]*rx.Signal[uint64])
	}
	changed := s.progress[row.ID]
	if changed == nil {
		changed = rx.New(s.revision)
		s.progress[row.ID] = changed
	}
	s.mu.Unlock()
	changed.Get(t)
	s.mu.Lock()
	defer s.mu.Unlock()
	if current := s.runningLocked(row); current != nil {
		return current.Progress
	}
	return row.Progress
}

// publishLocked releases the lock before notifying observers. Concurrent
// notifications may arrive out of order, so observers always read the latest
// snapshot under the lock and use the revision only for invalidation.
func (s *UploadQueueState) publishLocked(target *rx.Signal[uint64]) {
	s.revision++
	changed, revision := s.changed, s.revision
	s.mu.Unlock()
	if target != nil {
		target.Set(revision)
	}
	if changed != nil {
		changed.Set(revision)
	}
}

// Add validates once and appends a batch atomically. Count and byte limits
// apply to all retained files, including retryable and completed rows.
func (s *UploadQueueState) Add(files []device.File, maxFiles int, maxFileBytes, maxTotalBytes int64, validate func(device.File) kit.Text) []kit.FileRejection {
	if len(files) == 0 {
		return nil
	}
	if rejected := kit.ValidateFiles(files, maxFiles, maxFileBytes, maxTotalBytes, validate); len(rejected) > 0 {
		return rejected
	}
	s.mu.Lock()
	if maxFiles > 0 && len(s.items) > maxFiles-len(files) {
		s.mu.Unlock()
		return rejectUploads(files, kit.FileTooMany, "kit.file.too_many")
	}
	if maxTotalBytes > 0 {
		remaining := maxTotalBytes
		for _, file := range files {
			remaining -= file.Size
		}
		for _, item := range s.items {
			if item.File.Size > remaining {
				s.mu.Unlock()
				return rejectUploads(files, kit.FileBatchTooLarge, "kit.file.batch_large")
			}
			remaining -= item.File.Size
		}
	}
	if s.index == nil {
		s.index = make(map[string]int, len(files))
	}
	for _, file := range files {
		s.nextID++
		id := file.Name + "-" + strconv.FormatUint(s.nextID, 10)
		s.index[id] = len(s.items)
		s.items = append(s.items, UploadItem{ID: id, File: file, Status: UploadQueued})
	}
	s.publishLocked(s.rowsChanged)
	return nil
}

func rejectUploads(files []device.File, code kit.FileRejectionReason, key string) []kit.FileRejection {
	out := make([]kit.FileRejection, len(files))
	for i, file := range files {
		out[i] = kit.FileRejection{Position: i, File: file, Code: code, Reason: kit.Msg(key)}
	}
	return out
}

// Start fills available slots up to limit. Pass the item delivered to start
// back to SetProgress and Finish so a late result cannot update a retry.
func (s *UploadQueueState) Start(limit int, start func(UploadItem)) {
	if limit < 1 || start == nil {
		return
	}
	s.mu.Lock()
	var started []UploadItem
	for i := range s.items {
		if s.active >= limit {
			break
		}
		item := &s.items[i]
		if item.Status != UploadQueued {
			continue
		}
		item.Status = UploadRunning
		item.Attempt++
		s.active++
		started = append(started, *item)
	}
	if len(started) == 0 {
		s.mu.Unlock()
		return
	}
	s.publishLocked(s.rowsChanged)
	for _, item := range started {
		// An observer or an earlier callback can cancel another reserved slot.
		s.mu.Lock()
		current := s.runningLocked(item) != nil
		s.mu.Unlock()
		if current {
			start(item)
		}
	}
}

func (s *UploadQueueState) runningLocked(attempt UploadItem) *UploadItem {
	i, ok := s.index[attempt.ID]
	if !ok {
		return nil
	}
	item := &s.items[i]
	if item.Status != UploadRunning || item.Attempt != attempt.Attempt {
		return nil
	}
	return item
}

// SetProgress clamps the percentage for a running attempt between 0 and 100.
func (s *UploadQueueState) SetProgress(attempt UploadItem, progress int) bool {
	s.mu.Lock()
	item := s.runningLocked(attempt)
	if item == nil {
		s.mu.Unlock()
		return false
	}
	progress = max(0, min(100, progress))
	if item.Progress == progress {
		s.mu.Unlock()
		return true
	}
	item.Progress = progress
	s.publishLocked(s.progress[item.ID])
	return true
}

// Finish releases the attempt's slot. A zero error means success.
func (s *UploadQueueState) Finish(attempt UploadItem, err kit.Text) bool {
	s.mu.Lock()
	item := s.runningLocked(attempt)
	if item == nil {
		s.mu.Unlock()
		return false
	}
	s.active--
	delete(s.progress, item.ID)
	item.Error = err
	item.Status = UploadFailed
	if err.Zero() {
		item.Status, item.Progress = UploadSucceeded, 100
	}
	s.publishLocked(s.rowsChanged)
	return true
}

// Cancel stops a queued or running row. The owner stops its transfer in onCancel.
func (s *UploadQueueState) Cancel(id string, onCancel func(string)) bool {
	s.mu.Lock()
	i, ok := s.index[id]
	if !ok || (s.items[i].Status != UploadQueued && s.items[i].Status != UploadRunning) {
		s.mu.Unlock()
		return false
	}
	if s.items[i].Status == UploadRunning {
		s.active--
	}
	delete(s.progress, id)
	s.items[i].Status = UploadCanceled
	s.publishLocked(s.rowsChanged)
	if onCancel != nil {
		onCancel(id)
	}
	return true
}

// Retry clears the previous result and queues the same row for a new attempt.
func (s *UploadQueueState) Retry(id string) bool {
	s.mu.Lock()
	i, ok := s.index[id]
	if !ok || (s.items[i].Status != UploadFailed && s.items[i].Status != UploadCanceled) {
		s.mu.Unlock()
		return false
	}
	item := &s.items[i]
	item.Status, item.Progress, item.Error = UploadQueued, 0, kit.Text{}
	s.publishLocked(s.rowsChanged)
	return true
}

// Remove releases a completed, failed or canceled file and its queue capacity.
func (s *UploadQueueState) Remove(id string) bool {
	s.mu.Lock()
	i, ok := s.index[id]
	if !ok || s.items[i].Status == UploadRunning || s.items[i].Status == UploadQueued {
		s.mu.Unlock()
		return false
	}
	delete(s.index, id)
	s.items = slices.Delete(s.items, i, i+1)
	for j := i; j < len(s.items); j++ {
		s.index[s.items[j].ID] = j
	}
	s.publishLocked(s.rowsChanged)
	return true
}
