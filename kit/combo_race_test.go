//go:build !js || !wasm

package kit

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

// On a server the options of a type-ahead field can arrive on the goroutine of
// an rx.Resource while the request's goroutine still builds the field.

// serve renders one control the way a server does and returns the HTML.
func serve(t *testing.T, build func(context.Context) h.Node) string {
	t.Helper()
	mux := router.New()
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node { return build(ctx) })
	return testkit.RenderSSR(t, app.New(mux), "/").HTML
}

// typeAheads are the controls that show the text of one value.
var typeAheads = []struct {
	name  string
	build func(context.Context, Common, *rx.Signal[string], func(*rx.Track) []Option) h.Node
}{
	{"Combobox", func(ctx context.Context, c Common, value *rx.Signal[string], options func(*rx.Track) []Option) h.Node {
		return Combobox(ctx, ComboboxOpts{Common: c, Label: Lit("City"), Value: value, OptionsFn: options})
	}},
	{"searchable Select", func(ctx context.Context, c Common, value *rx.Signal[string], options func(*rx.Track) []Option) h.Node {
		return Select(ctx, SelectOpts{Common: c, Label: Lit("City"), Value: value, OptionsFn: options, Searchable: true})
	}},
}

// The new list lands while the build is working out the text for the old one.
// The old text must not end up in the field.
func TestTypeAheadKeepsOptionsThatArriveDuringTheBuild(t *testing.T) {
	for _, tc := range typeAheads {
		t.Run(tc.name, func(t *testing.T) {
			var rows *rx.Signal[[]Option]
			calls := 0
			label := Fn(func(*rx.Track) string {
				// The first call makes the options, the second the text of the value.
				if calls++; calls == 2 {
					done := make(chan struct{})
					go func() {
						defer close(done)
						rows.Set([]Option{{Value: "ber", Label: Lit("Berlin (new)")}, {Value: "cai", Label: Lit("Cairo")}})
					}()
					<-done
				}
				return "Berlin (old)"
			})
			rows = rx.NewEqual([]Option{{Value: "ber", Label: label}}, nil)
			dom := testkit.Mount(t, func(ctx context.Context) h.Node {
				return tc.build(ctx, Common{}, rx.New("ber"), rows.Get)
			})
			in := dom.ByRole("combobox")
			if got, want := in.Value(), "Berlin (new)"; got != want {
				t.Errorf("got text %q, want %q", got, want)
			}
			in.Input("")
			options := dom.QueryAll(`[role="option"]`)
			if len(options) != 2 || options[0].Text() != "Berlin (new)" || options[1].Text() != "Cairo" {
				t.Errorf("got %d options, want the two new ones: %s", len(options), dom.HTML())
			}
		})
	}
}

// The text of a value outlives its option. One goroutine reads that text to
// build the field while another replaces the options, and neither has waited for
// the other since: the race detector sees the two accesses on every run.
func TestComboboxOptionsRefreshDuringTheBuild(t *testing.T) {
	html := serve(t, func(ctx context.Context) h.Node {
		var rows *rx.Signal[[]Option]
		gate := rx.New(false)
		flushing, locked, refreshed, both := make(chan struct{}), make(chan struct{}), make(chan struct{}), make(chan struct{})
		var calls, meeting atomic.Int32
		var armed atomic.Bool
		label := Fn(func(*rx.Track) string {
			if calls.Add(1) == 2 {
				// The build shows the value. Take its option away, then leave
				// another goroutine inside a flush.
				done := make(chan struct{})
				go func() { defer close(done); rows.Set(nil) }()
				<-done
				go func() { defer close(refreshed); gate.Set(true) }()
				<-flushing
			}
			if armed.Load() {
				// Both goroutines have used the kept text when they come here.
				switch meeting.Add(1) {
				case 1:
					<-both
				case 2:
					close(both)
				}
			}
			return "Berlin"
		})
		rows = rx.NewEqual([]Option{{Value: "ber", Label: label}}, nil)
		rx.WatchSync(ctx, func(t *rx.Track) {
			if gate.Get(t) {
				close(flushing)
				<-locked
				rows.Set([]Option{{Value: "cai", Label: Lit("Cairo")}})
			}
		})
		var lock sync.Once
		disabled := func(*rx.Track) bool {
			select {
			case <-flushing:
				lock.Do(func() { armed.Store(true); close(locked) })
			default:
			}
			return true
		}
		node := Combobox(ctx, ComboboxOpts{Common: Common{Disabled: disabled}, Label: Lit("City"), Value: rx.New("ber"), OptionsFn: rows.Get})
		<-refreshed
		return node
	})
	if want := `value="Berlin"`; !strings.Contains(html, want) {
		t.Errorf("got no %s in %s", want, html)
	}
}

// A resource publishes at any moment of the build. Whenever that is, the field
// ends with the label and the rows of the result.
func TestTypeAheadResourcePublishesDuringTheBuild(t *testing.T) {
	result := []Option{{Value: "ber", Label: Lit("Berlin")}, {Value: "cai", Label: Lit("Cairo")}}
	controls := append(typeAheads[:len(typeAheads):len(typeAheads)], struct {
		name  string
		build func(context.Context, Common, *rx.Signal[string], func(*rx.Track) []Option) h.Node
	}{"MultiSelect", func(ctx context.Context, c Common, value *rx.Signal[string], options func(*rx.Track) []Option) h.Node {
		return MultiSelect(ctx, MultiSelectOpts{Common: c, Label: Lit("City"), Values: NewList(value.Peek()), OptionsFn: options})
	}})
	for _, tc := range controls {
		t.Run(tc.name, func(t *testing.T) {
			// build starts the request with the first read of the options and
			// returns when the result has reached the control.
			build := func(ctx context.Context) h.Node {
				ask, ready, settled := make(chan struct{}), make(chan struct{}), make(chan struct{})
				res := rx.NewResource(ctx, func(context.Context) ([]Option, error) {
					<-ask
					return result, nil
				})
				var started, seen sync.Once
				node := tc.build(ctx, Common{}, rx.New("ber"), func(t *rx.Track) []Option {
					started.Do(func() { close(ask) })
					return res.Get(t)
				})
				rx.WatchSync(ctx, func(t *rx.Track) {
					if res.State(t) == rx.ResourceReady {
						seen.Do(func() { close(ready) })
					}
				})
				<-ready
				// The control may still be about to run for the result. Reactions run
				// in the order they were made, so this one comes after it.
				last := rx.New(false)
				rx.WatchSync(ctx, func(t *rx.Track) {
					if last.Get(t) {
						close(settled)
					}
				})
				last.Set(true)
				<-settled
				return node
			}
			for range 50 {
				if html := serve(t, build); !strings.Contains(html, "Berlin") {
					t.Fatalf("got no label of the value in %s", html)
				}
			}
			dom := testkit.Mount(t, build)
			dom.ByRole("combobox").Input("")
			if got := len(dom.QueryAll(`[role="option"]`)); got != len(result) {
				t.Errorf("got %d options, want %d", got, len(result))
			}
		})
	}
}
