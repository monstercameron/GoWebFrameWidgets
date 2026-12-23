//go:build !js || !wasm

package widgets

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestExpressionPreviewLifetime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		open := rx.New(true)
		draft := rx.New("initial")
		const delay = 100 * time.Millisecond
		started := make(chan string, 8)
		cancelled := make(chan string, 8)
		release := make(chan struct{})
		dom := testkit.Mount(t, func(ctx context.Context) h.Node {
			return h.If(open.Get, func(ctx context.Context) h.Node {
				return ExpressionEditor(ctx, ExpressionEditorOpts{
					Draft: draft, Label: kit.Lit("Formula"), Debounce: delay,
					Preview: func(ctx context.Context, s string) kit.Text {
						started <- s
						if s == "slow" || s == "unmount" {
							<-ctx.Done()
							cancelled <- s
							if s == "slow" {
								<-release
							}
						}
						return kit.Lit(s)
					},
				})
			})
		})
		field := dom.QueryAll("textarea")[0]
		field.Input("first")
		field.Input("slow")
		synctest.Wait()
		if len(started) != 0 {
			t.Fatal("preview ran before the debounce interval")
		}
		<-time.After(delay + time.Millisecond)
		synctest.Wait()
		if len(started) != 1 || <-started != "slow" {
			t.Fatal("preview did not coalesce the first edits")
		}
		field.Input("latest")
		synctest.Wait()
		if len(cancelled) != 1 || <-cancelled != "slow" {
			t.Fatal("superseded preview was not cancelled immediately")
		}
		<-time.After(delay + time.Millisecond)
		synctest.Wait()
		close(release)
		synctest.Wait()
		dom.Flush()
		if got := dom.QueryAll("output")[0].Text(); got != "latest" {
			t.Fatalf("got %q after late result, want latest", got)
		}
		draft.Set("unmount")
		<-time.After(delay + time.Millisecond)
		synctest.Wait()
		open.Set(false)
		dom.Flush()
		synctest.Wait()
		if len(cancelled) != 1 || <-cancelled != "unmount" {
			t.Fatal("unmount did not cancel preview")
		}
	})
}

func TestExpressionDiagnosticRefresh(t *testing.T) {
	message := rx.New("Warning")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return ExpressionEditor(ctx, ExpressionEditorOpts{Draft: rx.New("a"), Label: kit.Lit("Draft"), DiagnosticsLabel: kit.Lit("Issues"), Diagnostics: func(t *rx.Track) []ExpressionDiagnostic {
			return []ExpressionDiagnostic{{End: 1, Message: kit.Lit(message.Get(t))}, {End: 1, Message: kit.Lit("Details")}}
		}})
	})
	message.Set("Error")
	list := dom.QueryAll("button")
	if len(list) != 2 || list[0].Text() != "a Error" || list[1].Text() != "a Details" {
		t.Fatalf("got %q, want both highlighted excerpts and current messages at the same range", dom.Text())
	}
	if marks := dom.QueryAll("button mark"); len(marks) != 2 || marks[0].Text() != "a" || marks[1].Text() != "a" {
		t.Fatalf("got marks %v, want highlighted excerpt %q on both diagnostics", marks, "a")
	}
}
