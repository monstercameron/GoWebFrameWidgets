//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWerks/web/observers"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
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
	draft, busy := rx.New("Check this"), rx.New(false)
	var sent string
	cancelled := false
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Conversation(ctx, ConversationOpts{Label: kit.Lit("Thread"), Draft: draft, Busy: busy.Get,
			OnSend:   func(text string, _ []ConversationAttachment) { sent = text },
			OnCancel: func() { cancelled = true },
		})
	})
	dom.QueryAll("textarea")[0].KeyDown("Enter")
	if sent != "Check this" || draft.Peek() != "" {
		t.Errorf("got sent %q and draft %q, want sent draft and cleared composer", sent, draft.Peek())
	}
	busy.Set(true)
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

func TestConversationShouldSend(t *testing.T) {
	tests := []struct {
		name                      string
		key                       string
		shift, command, composing bool
		enterSends                bool
		want                      bool
	}{
		{name: "enter sends", key: "Enter", enterSends: true, want: true},
		{name: "shift enter keeps a newline", key: "Enter", shift: true, enterSends: true},
		{name: "IME enter commits composition", key: "Enter", composing: true, enterSends: true},
		{name: "other key does not send", key: "a", enterSends: true},
		{name: "enter makes a newline when it does not send", key: "Enter"},
		{name: "command enter sends all the same", key: "Enter", command: true, want: true},
		{name: "command enter that commits a composition does not", key: "Enter", command: true, composing: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := conversationShouldSend(tt.key, tt.shift, tt.command, tt.composing, tt.enterSends); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConversationEnterFollowsThePointer(t *testing.T) {
	tests := []struct {
		name       string
		coarse     bool
		enterSends rx.Getter[bool]
		wantHint   string
		wantSent   bool
	}{
		{name: "a mouse sends", wantHint: "send", wantSent: true},
		{name: "a finger makes a new line", coarse: true, wantHint: "enter"},
		{name: "a finger sends when told to", coarse: true, enterSends: rx.Const(true), wantHint: "send", wantSent: true},
		{name: "a mouse makes a new line when told to", enterSends: rx.Const(false), wantHint: "enter"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mocks := observers.NewMocks()
			mocks.SetMediaQuery(ds.Coarse, tt.coarse)
			sent := false
			dom := testkit.Mount(t, func(ctx context.Context) h.Node {
				return Conversation(observers.WithMocks(ctx, mocks), ConversationOpts{Draft: rx.New("Hello"), EnterSends: tt.enterSends,
					OnSend: func(string, []ConversationAttachment) { sent = true }})
			})
			field := dom.QueryAll("textarea")[0]
			if got, _ := field.Attr("enterkeyhint"); got != tt.wantHint {
				t.Errorf("got enterkeyhint %q, want %q", got, tt.wantHint)
			}
			field.KeyDown("Enter")
			if sent != tt.wantSent {
				t.Errorf("got sent=%v after Enter, want %v", sent, tt.wantSent)
			}
		})
	}
}

func TestConversationStopIsThereOnlyWhileSomethingRuns(t *testing.T) {
	busy := rx.New(false)
	messages := rx.NewEqual([]ConversationMessage{{ID: "a", Role: ConversationAssistant, Status: ConversationComplete}}, nil)
	streaming := func(on bool) {
		status := ConversationComplete
		if on {
			status = ConversationStreaming
		}
		messages.Set([]ConversationMessage{{ID: "a", Role: ConversationAssistant, Status: status}})
	}
	tests := []struct {
		name string
		opts ConversationOpts
		set  func(bool)
	}{
		{name: "Busy", opts: ConversationOpts{Busy: busy.Get, OnCancel: func() {}}, set: busy.Set},
		{name: "a streaming message without Busy", opts: ConversationOpts{Messages: messages.Get, OnCancel: func() {}}, set: streaming},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dom := testkit.Mount(t, func(ctx context.Context) h.Node { return Conversation(ctx, tt.opts) })
			hidden := func() bool {
				for _, b := range dom.QueryAll("button") {
					if strings.Contains(b.Text(), "Stop response") {
						_, is := b.Attr("hidden")
						return is
					}
				}
				t.Fatal("there is no Stop button")
				return false
			}
			for _, on := range []bool{false, true, false} {
				tt.set(on)
				dom.Flush()
				if got := hidden(); got == on {
					t.Errorf("got Stop hidden=%v while running=%v, want %v", got, on, !on)
				}
			}
		})
	}
}

func TestConversationSubmitDecidesWhatHappensToTheDraft(t *testing.T) {
	tests := []struct {
		name, draft, want string
		accept            bool
		wantCalls         int
	}{
		{name: "accepted", draft: "Hello", accept: true, wantCalls: 1},
		{name: "refused", draft: "Hello", want: "Hello", wantCalls: 1},
		{name: "blank", draft: " \n\t ", want: " \n\t ", accept: true},
		{name: "empty", accept: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			draft, calls, sends := rx.New(tt.draft), 0, 0
			conversationSend(ConversationOpts{Draft: draft,
				OnSubmit: func(string, []ConversationAttachment) bool { calls++; return tt.accept },
				OnSend:   func(string, []ConversationAttachment) { sends++ }})
			if calls != tt.wantCalls || sends != 0 {
				t.Errorf("got %d OnSubmit and %d OnSend calls, want %d and 0", calls, sends, tt.wantCalls)
			}
			if got := draft.Peek(); got != tt.want {
				t.Errorf("got draft %q, want %q", got, tt.want)
			}
		})
	}
}

func TestConversationProblems(t *testing.T) {
	send, submit := func(string, []ConversationAttachment) {}, func(string, []ConversationAttachment) bool { return true }
	if got := (ConversationOpts{OnSend: send, OnSubmit: submit}).problems(); len(got) != 1 || !strings.Contains(got[0], "OnSubmit") {
		t.Errorf("got problems %q, want one about OnSubmit and OnSend", got)
	}
	if got := (ConversationOpts{OnSend: send}).problems(); len(got) != 0 {
		t.Errorf("got problems %q, want none", got)
	}
}
