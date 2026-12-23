//go:build !js || !wasm

package pages

import (
	"context"
	"go/parser"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func TestConversationLabGeneratedCodeParses(t *testing.T) {
	l := conversationLab()
	code := l.code(rx.Untracked(), l)
	if _, err := parser.ParseExpr(code); err != nil {
		t.Fatalf("generated Conversation code does not parse: %v\n%s", err, code)
	}
}

func TestConversationLabRendersPreview(t *testing.T) {
	l := conversationLab()
	dom := testkit.Mount(t, func(ctx context.Context) h.Node { return l.preview(ctx, l) })
	if len(dom.QueryAll(`[role="log"]`)) != 1 || len(dom.QueryAll("textarea")) != 1 {
		t.Fatal("Conversation lab did not render its transcript and composer")
	}
	if got := dom.QueryAll(`[data-message-id="assistant-1"]`)[0].Text(); got == "" {
		t.Fatal("Conversation lab rendered an empty sample message")
	}
}

func TestConversationReferenceCoversOptions(t *testing.T) {
	want := []string{"Layout", "Label", "Messages", "Draft", "Attachments", "Following", "Busy", "Error", "Placeholder", "SendLabel", "SendLeading", "CancelLabel", "CancelLeading", "RetryLabel", "LatestLabel", "EnterSends", "OnSubmit", "OnSend", "OnCancel", "OnRetry", "OnRemoveAttachment", "OnAction"}
	rows := conversationRows()
	if len(rows) != len(want) {
		t.Fatalf("got %d option rows, want %d", len(rows), len(want))
	}
	for i, name := range want {
		if got := rows[i].Name; got != name {
			t.Errorf("option row %d got %q, want %q", i, got, name)
		}
	}
}
