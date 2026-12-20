//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestCopyFieldLiveValueAndNoSigil(t *testing.T) {
	value := rx.New("echo first")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return CopyField(ctx, CopyFieldOpts{Value: "ignored", ValueFn: value.Get, Sigil: "$ ", NoSigil: true, Label: kit.Lit("Command"), Wrap: true})
	})
	if got := dom.Text(); strings.Contains(got, "$ ") || !strings.Contains(got, "echo first") {
		t.Fatalf("got %q, want live command without a sigil", got)
	}
	value.Set("echo latest")
	dom.Flush()
	if got := dom.Text(); !strings.Contains(got, "echo latest") {
		t.Errorf("got %q, want latest live value", got)
	}
}
