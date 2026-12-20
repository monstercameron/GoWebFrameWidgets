//go:build !js || !wasm

package widgets

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestFormAsyncResetRejectsStaleResult(t *testing.T) {
	s := NewFormState(map[string]string{"name": "before"})
	id, _, started := s.startTask(context.Background())
	if !started || !s.busy.Peek() {
		t.Fatal("task did not enter busy state")
	}
	s.Reset()
	s.finishTask(id, kit.Lit("stale"), map[string]kit.Text{"name": kit.Lit("stale")})
	if s.busy.Peek() || !s.formError.Peek().Zero() || !s.Error(rx.Untracked(), "name").Zero() {
		t.Fatal("stale result changed reset form state")
	}
}

func TestFormAsyncSubmissionIsNonBlockingAndMapsErrors(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		state := NewFormState(map[string]string{"name": "gauge"})
		started := make(chan struct{})
		release := make(chan struct{})
		var calls atomic.Int32
		dom := mountForm(t, FormOpts{State: state, Fields: []Field{{Name: "name", Label: kit.Lit("Name"), Required: true}}, OnSubmitAsync: func(_ context.Context, values map[string]string) error {
			calls.Add(1)
			if values["name"] != "gauge" {
				t.Errorf("got snapshot %v, want name gauge", values)
			}
			close(started)
			<-release
			return errors.New("save failed")
		}})
		form := dom.QueryAll("form")[0]
		form.Submit()
		<-started
		if !state.busy.Peek() {
			t.Fatal("async submission did not set busy")
		}
		form.Submit()
		if got := calls.Load(); got != 1 {
			t.Fatalf("got %d submissions while busy, want 1", got)
		}
		close(release)
		synctest.Wait()
		if state.busy.Peek() || state.formError.Peek().Zero() {
			t.Fatal("rejected save did not clear busy and show a form error")
		}
	})
}

func TestFormAsyncRejectsDuplicateTasks(t *testing.T) {
	s := NewFormState(nil)
	_, _, first := s.startTask(context.Background())
	_, _, second := s.startTask(context.Background())
	if !first || second {
		t.Fatalf("got starts (%v, %v), want (true, false)", first, second)
	}
	s.cancelTask()
}

func TestFormCustomRendererSharesStateAndChangeLifecycle(t *testing.T) {
	state := NewFormState(map[string]string{"special": "start"})
	changes := 0
	var binding FieldBinding
	dom := mountForm(t, FormOpts{State: state, Live: true, Fields: []Field{{Name: "special", Label: kit.Lit("Special"), Render: func(_ context.Context, b FieldBinding) h.Node { binding = b; return h.Span() }}}, OnChange: func(string, string) { changes++ }})
	_ = dom
	if binding.ID != "order-special" || binding.Error == nil || binding.Ref == nil || binding.Value.Peek() != "start" {
		t.Fatalf("got incomplete custom binding %+v", binding)
	}
	binding.Set("edited")
	if got := state.Get("special"); got != "edited" || changes != 1 {
		t.Fatalf("got value %q and %d changes, want edited and one change", got, changes)
	}
	state.Reset()
	if got := state.Get("special"); got != "start" {
		t.Fatalf("got reset value %q, want start", got)
	}
}
