package widgets

import (
	"strconv"
	"sync"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/web/device"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestUploadQueueRetryDiscardsOldAttempt(t *testing.T) {
	var s UploadQueueState
	file := device.NewMemoryFile("same.csv", "text/csv", []byte("abc"))
	s.Add([]device.File{file}, 1, 0, 3, nil)
	var old, current UploadItem
	s.Start(1, func(item UploadItem) { old = item })
	s.Cancel(old.ID, nil)
	if got := s.Add([]device.File{file}, 0, 0, 3, nil); len(got) != 1 || got[0].Code != kit.FileBatchTooLarge {
		t.Fatalf("got %v, want canceled row to keep its byte reservation", got)
	}
	s.Retry(old.ID)
	s.Start(1, func(item UploadItem) { current = item })
	if current.ID != old.ID || current.Attempt <= old.Attempt {
		t.Fatalf("got %v after %v, want stable ID and new attempt", current, old)
	}
	if s.SetProgress(old, 99) || s.Finish(old, kit.Text{}) || s.Remove(current.ID) {
		t.Fatal("a stale result or removal changed a running attempt")
	}
	if !s.SetProgress(current, 35) || s.Snapshot()[0].Progress != 35 || !s.Finish(current, kit.Lit("Offline")) {
		t.Fatal("current attempt lost a progress or failure update")
	}
	if !s.Remove(current.ID) || len(s.Add([]device.File{file}, 1, 0, 3, nil)) != 0 || s.Snapshot()[0].ID == old.ID {
		t.Fatal("removal must free capacity and never recycle the ID")
	}
}

func TestUploadQueueConcurrentStartsAndResults(t *testing.T) {
	var s UploadQueueState
	const limit = 8
	const n = 32
	var workers sync.WaitGroup
	for i := range n {
		workers.Go(func() {
			file := device.NewMemoryFile(strconv.Itoa(i), "text/plain", []byte("x"))
			if got := s.Add([]device.File{file}, n, 0, n, nil); len(got) > 0 {
				t.Errorf("got rejections %v, want none", got)
			}
		})
	}
	workers.Wait()
	started := make(chan UploadItem, n)
	for range n {
		workers.Go(func() { s.Start(limit, func(item UploadItem) { started <- item }) })
	}
	workers.Wait()
	close(started)
	if len(started) != limit {
		t.Fatalf("got %d starts, want %d", len(started), limit)
	}
	for item := range started {
		workers.Go(func() {
			if !s.SetProgress(item, 42) || !s.Finish(item, kit.Text{}) {
				t.Errorf("lost update for %s", item.ID)
			}
		})
	}
	workers.Wait()
	ids := map[string]bool{}
	done := 0
	for _, item := range s.Snapshot() {
		ids[item.ID] = true
		if item.Status == UploadSucceeded && item.Progress == 100 {
			done++
		}
	}
	if len(ids) != n || done != limit {
		t.Errorf("got %d IDs and %d successes, want %d and %d", len(ids), done, n, limit)
	}
}

func TestUploadQueueStartCanCancelReservedRow(t *testing.T) {
	var s UploadQueueState
	s.Add([]device.File{{Name: "one"}, {Name: "two"}}, 0, 0, 0, nil)
	calls := 0
	s.Start(2, func(item UploadItem) {
		calls++
		s.Cancel(s.Snapshot()[1].ID, nil)
		s.Finish(item, kit.Text{})
	})
	if calls != 1 {
		t.Fatalf("got %d callbacks, want one after canceling second reserved row", calls)
	}
}

func BenchmarkUploadQueueProgress(b *testing.B) {
	for _, n := range []int{100, 10000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			var s UploadQueueState
			s.Add(make([]device.File, n), 0, 0, 0, nil)
			var last UploadItem
			s.Start(n, func(item UploadItem) { last = item })
			b.ReportAllocs()
			progress := 0
			for b.Loop() {
				progress = (progress + 1) % 101
				s.SetProgress(last, progress)
			}
		})
	}
}
