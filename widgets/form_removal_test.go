//go:build !js || !wasm

package widgets

import (
	"context"
	"testing"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// The effects of a task's signals can remove the form, whose cleanup cancels
// the task: it must not wait for a lock that the same goroutine holds. The
// field watches the form's busy state, so the removal is always part of the
// flush that the change of that state starts.
func TestFormRemovedByItsOwnTask(t *testing.T) {
	submit := func(dom *testkit.TestDOM) { dom.QueryAll("form")[0].Submit() }
	for _, tc := range []struct {
		name string
		// The form goes away when it becomes busy, or when it stops being so.
		whenBusy bool
		onSubmit func(started chan<- struct{}) func(context.Context, formTestValues) error
		run      func(dom *testkit.TestDOM, started <-chan struct{})
	}{
		{
			name: "as it starts", whenBusy: true,
			onSubmit: func(chan<- struct{}) func(context.Context, formTestValues) error {
				return func(context.Context, formTestValues) error { return nil }
			},
			run: func(dom *testkit.TestDOM, _ <-chan struct{}) { submit(dom) },
		},
		{
			name: "as it finishes",
			onSubmit: func(chan<- struct{}) func(context.Context, formTestValues) error {
				return func(context.Context, formTestValues) error { return nil }
			},
			run: func(dom *testkit.TestDOM, _ <-chan struct{}) { submit(dom) },
		},
		{
			name: "as Reset cancels it",
			onSubmit: func(started chan<- struct{}) func(context.Context, formTestValues) error {
				return func(ctx context.Context, _ formTestValues) error {
					close(started)
					<-ctx.Done()
					return ctx.Err()
				}
			},
			run: func(dom *testkit.TestDOM, started <-chan struct{}) {
				submit(dom)
				<-started
				dom.ByRole("button", "Reset").Click()
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			started, removed, alive := make(chan struct{}), make(chan struct{}), make(chan struct{})
			show, later := rx.New(true), rx.New(false)
			field := Field{Name: "name", Label: kit.Lit("Name"), Render: func(ctx context.Context, b FieldBinding) h.Node {
				wasBusy := false
				rx.WatchSync(ctx, func(track *rx.Track) {
					busy := b.Disabled(track)
					if busy != wasBusy && busy == tc.whenBusy {
						show.Set(false)
					}
					wasBusy = busy
				})
				return h.Span()
			}}
			dom := testkit.Mount(t, func(ctx context.Context) h.Node {
				model, fields := formTestModel(ctx, formTestValues{"name": "gauge"}, []Field{field})
				rx.WatchSync(ctx, func(track *rx.Track) {
					if later.Get(track) {
						close(alive)
					}
				})
				return h.If(show.Get, func(ctx context.Context) h.Node {
					// Cleanups run last in, first out: this one follows the form's.
					rx.OnCleanup(ctx, func() { close(removed) })
					return Form(ctx, FormOpts[formTestValues]{Common: kit.Common{ID: "order"}, Model: model, Fields: fields,
						ResetLabel: kit.Lit("Reset"), OnSubmit: tc.onSubmit(started)})
				})
			})
			go func() {
				tc.run(dom, started)
				<-removed
				later.Set(true)
			}()
			// Only a form that waits for itself gets here late.
			timeout := time.NewTimer(20 * time.Second)
			defer timeout.Stop()
			select {
			case <-alive:
			case <-timeout.C:
				t.Fatal("got no effect after the form was removed, want the page to go on: the form waits for its own lock")
			}
		})
	}
}
