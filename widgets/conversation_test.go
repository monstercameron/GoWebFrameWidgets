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

func TestConversationEscapesPlainTextAndAnnouncesCompletedTurn(t *testing.T) {
	messages := rx.NewEqual([]ConversationMessage{{ID: "reply", Role: ConversationAssistant, Content: `<script>alert(1)</script>`, Status: ConversationStreaming}}, nil)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Conversation(ctx, ConversationOpts{Label: kit.Lit("Thread"), Messages: messages.Get})
	})
	if len(dom.QueryAll("script")) != 0 {
		t.Fatal("plain message content created a script element")
	}
	if got, _ := dom.QueryAll(`[role="log"]`)[0].Attr("aria-live"); got != "off" {
		t.Errorf("got aria-live %q, want off while a turn streams", got)
	}
	if got := dom.QueryAll(`[data-message-id="reply"]`)[0].Text(); !strings.Contains(got, `<script>alert(1)</script>`) {
		t.Errorf("got message text %q, want escaped source text", got)
	}
	messages.Set([]ConversationMessage{{ID: "reply", Role: ConversationAssistant, Content: "Final answer", Status: ConversationComplete}})
	if got := dom.QueryAll(`[data-message-id="reply"]`)[0].Text(); got != "Final answer" {
		t.Errorf("got transcript text %q after a same-ID update, want updated content", got)
	}
	if got, _ := dom.QueryAll(`[role="log"]`)[0].Attr("aria-live"); got != "off" {
		t.Errorf("got transcript aria-live %q, want off so streamed tokens are not announced", got)
	}
	if got := dom.QueryAll(`[role="status"]`)[0].Text(); got != "Final answer" {
		t.Errorf("got completed announcement %q, want final answer", got)
	}
}

func TestConversationMessageIDDoesNotBecomeSelectorSource(t *testing.T) {
	const id = `x"] , [data-role="user`
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Conversation(ctx, ConversationOpts{Messages: rx.NewEqual([]ConversationMessage{{ID: id, Role: ConversationAssistant, Content: "Working", Status: ConversationStreaming}}, nil).Get})
	})
	if got := len(dom.QueryAll(`[data-message-id]`)); got != 1 {
		t.Fatalf("got %d transcript messages, want 1", got)
	}
}

func TestConversationCompletedTurnAnnouncementDoesNotRepeatTokenUpdates(t *testing.T) {
	messages := rx.NewEqual([]ConversationMessage{{ID: "earlier", Role: ConversationAssistant, Content: "Earlier", Status: ConversationComplete}, {ID: "turn-1", Role: ConversationAssistant, Content: "Done", Status: ConversationComplete}}, nil)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Conversation(ctx, ConversationOpts{Messages: messages.Get})
	})
	messages.Set([]ConversationMessage{{ID: "earlier", Role: ConversationAssistant, Content: "Earlier", Status: ConversationComplete}, {ID: "turn-1", Role: ConversationAssistant, Content: "Done with a later refresh", Status: ConversationComplete}})
	if got := dom.QueryAll(`[role="status"]`)[0].Text(); got != "Done" {
		t.Errorf("got announcement %q after same-turn refresh, want one announcement", got)
	}
}

func TestConversationSendPassesAttachmentsAndClearsDraft(t *testing.T) {
	draft := rx.New("Review this file")
	attachments := rx.NewEqual([]ConversationAttachment{{ID: "a1", Name: kit.Lit("report.pdf")}}, nil)
	var gotText string
	var gotAttachments []ConversationAttachment
	conversationSend(ConversationOpts{Draft: draft, Attachments: attachments.Get, OnSend: func(text string, files []ConversationAttachment) {
		gotText, gotAttachments = text, files
	}})
	if gotText != "Review this file" || len(gotAttachments) != 1 || gotAttachments[0].ID != "a1" {
		t.Fatalf("got send text %q and attachments %+v, want draft and selected file", gotText, gotAttachments)
	}
	if got := draft.Peek(); got != "" {
		t.Errorf("got draft %q, want empty after send", got)
	}
}

func TestConversationBusyKeepsDraftAndDoesNotSend(t *testing.T) {
	draft := rx.New("Still working")
	sent := false
	conversationSend(ConversationOpts{Draft: draft, Busy: func(*rx.Track) bool { return true }, OnSend: func(string, []ConversationAttachment) { sent = true }})
	if sent || draft.Peek() != "Still working" {
		t.Errorf("got sent=%v and draft %q, want no send and preserved draft", sent, draft.Peek())
	}
}

func TestConversationFailedMessageOffersRetry(t *testing.T) {
	var retried string
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Conversation(ctx, ConversationOpts{
			Label:    kit.Lit("Thread"),
			Messages: rx.NewEqual([]ConversationMessage{{ID: "turn-7", Role: ConversationAssistant, Status: ConversationFailed, Error: kit.Lit("Connection lost")}}, nil).Get,
			OnRetry:  func(id string) { retried = id },
		})
	})
	if len(dom.QueryAll(`[role="alert"]`)) != 1 {
		t.Fatal("failed turn did not render an alert")
	}
	buttons := dom.QueryAll("button")
	for _, button := range buttons {
		if strings.Contains(button.Text(), "Retry") {
			button.Click()
			break
		}
	}
	if retried != "turn-7" {
		t.Errorf("got retried ID %q, want turn-7", retried)
	}
}

func TestConversationEnterSendsAndCancelIsHostOwned(t *testing.T) {
	draft := rx.New("Check this")
	var sent string
	cancelled := false
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Conversation(ctx, ConversationOpts{Label: kit.Lit("Thread"), Draft: draft,
			OnSend:   func(text string, _ []ConversationAttachment) { sent = text },
			OnCancel: func() { cancelled = true },
		})
	})
	dom.QueryAll("textarea")[0].KeyDown("Enter")
	if sent != "Check this" || draft.Peek() != "" {
		t.Errorf("got sent %q and draft %q, want sent draft and cleared composer", sent, draft.Peek())
	}
	for _, button := range dom.QueryAll("button") {
		if strings.Contains(button.Text(), "Stop response") {
			button.Click()
			break
		}
	}
	if !cancelled {
		t.Error("cancel action did not reach the host callback")
	}
}

func TestConversationEnterHonoursIMEAndShift(t *testing.T) {
	tests := []struct {
		name      string
		key       string
		shift     bool
		composing bool
		want      bool
	}{
		{name: "enter sends", key: "Enter", want: true},
		{name: "shift enter keeps a newline", key: "Enter", shift: true},
		{name: "IME enter commits composition", key: "Enter", composing: true},
		{name: "other key does not send", key: "a"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := conversationShouldSend(tt.key, tt.shift, tt.composing); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
