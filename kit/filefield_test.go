//go:build !js || !wasm

package kit

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWerks/web/device"
)

func TestFileFieldSelectionAndSharedReset(t *testing.T) {
	reset := rx.New(uint64(7))
	disabled := rx.New(false)
	var counts, delivered []int
	var rejected []FileRejection
	var sibling int
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(FileField(ctx, FileFieldOpts{
			Common: Common{ID: "docs", Disabled: disabled.Get, Description: Lit("Two bytes maximum")},
			Label:  Lit("Docs"), Multiple: true, Required: true, Reset: reset, MaxFileBytes: 2,
			OnChange: func(n int) { counts = append(counts, n) },
			OnFiles:  func(files []device.File) { delivered = append(delivered, len(files)) },
			OnReject: func(items []FileRejection) { rejected = items },
		}), FileField(ctx, FileFieldOpts{
			Common: Common{ID: "sibling"}, Label: Lit("Cover"), Reset: reset,
			OnChange: func(n int) { sibling = n },
		}))
	})
	input := func() *testkit.TestEl { return dom.QueryAll("#docs")[0] }
	ok := device.NewMemoryFile("one.csv", "text/csv", []byte("12"))
	large := device.NewMemoryFile("two.csv", "text/csv", []byte("123"))
	dom.QueryAll("#sibling")[0].SelectFiles(ok)
	input().SelectFiles(ok)
	input().SelectFiles(ok, large)
	if len(rejected) != 1 || rejected[0].Position != 1 || rejected[0].Code != FileTooLarge {
		t.Fatalf("got rejections %v, want oversize file at index 1", rejected)
	}
	if sibling != 1 || reset.Peek() != 7 {
		t.Fatalf("got sibling %d and reset %d, want 1 and 7", sibling, reset.Peek())
	}
	if got, _ := input().Attr("aria-describedby"); got != "docs-desc docs-err" {
		t.Errorf("got description IDs %q, want hint and error", got)
	}
	if got, _ := input().Attr("aria-invalid"); got != "true" || !strings.Contains(dom.Text(), "File 2: two.csv") {
		t.Errorf("got invalid %q and text %q, want error identifying file 2", got, dom.Text())
	}
	disabled.Set(true)
	input().SelectFiles(ok)
	disabled.Set(false)
	input().SelectFiles(ok)
	if got, _ := input().Attr("aria-invalid"); got != "false" || strings.Contains(dom.Text(), "two.csv") {
		t.Errorf("got invalid %q and text %q after correction, want error cleared", got, dom.Text())
	}
	input().SelectFiles()
	input().SelectFiles(ok)
	reset.Set(8)
	want := []int{1, 0, 1, 0, 1, 0}
	if !slices.Equal(counts, want) || !slices.Equal(delivered, want) || sibling != 0 {
		t.Errorf("got counts %v, files %v, sibling %d, want %v for both callbacks and empty sibling", counts, delivered, sibling, want)
	}
}
