//go:build !js || !wasm

package widgets

import (
	"context"
	"slices"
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
	if got := dom.QueryAll(`[data-message-id="reply"]`)[0].Text(); !strings.HasSuffix(got, "Final answer") {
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
	if got := (ConversationOpts{Layout: "window"}).problems(); len(got) != 1 || !strings.Contains(got[0], "Layout") {
		t.Errorf("got problems %q, want one about Layout", got)
	}
	if got := (ConversationOpts{OnSend: send, Layout: ConversationPage}).problems(); len(got) != 0 {
		t.Errorf("got problems %q, want none", got)
	}
}

// articleName is the text of the element that names the message's article.
func articleName(t *testing.T, dom *testkit.TestDOM, message string) string {
	t.Helper()
	id, _ := dom.QueryAll(`[data-message-id="` + message + `"]`)[0].Attr("aria-labelledby")
	named := dom.QueryAll(`[id="` + id + `"]`)
	if id == "" || len(named) != 1 {
		t.Fatalf("got %d elements with the ID %q that names message %s, want 1", len(named), id, message)
	}
	return named[0].Text()
}

func TestConversationNamesEachMessageByItsAuthor(t *testing.T) {
	messages := rx.NewEqual([]ConversationMessage{
		{ID: "q", Role: ConversationUser, Content: "Q"},
		{ID: "a", Role: ConversationAssistant, Content: "A"},
		{ID: "s", Role: ConversationSystem, Content: "S"},
		{ID: "m", Role: ConversationUser, Content: "M", Author: kit.Lit("Maya")},
	}, nil)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node { return Conversation(ctx, ConversationOpts{Messages: messages.Get}) })
	for id, want := range map[string]string{"q": "You", "a": "Assistant", "s": "System", "m": "Maya"} {
		if got := articleName(t, dom, id); got != want {
			t.Errorf("message %s: got the name %q, want %q", id, got, want)
		}
	}
	messages.Set([]ConversationMessage{{ID: "a", Role: ConversationAssistant, Author: kit.Lit("Ledger helper")}})
	if got := articleName(t, dom, "a"); got != "Ledger helper" {
		t.Errorf("got the name %q after an update, want Ledger helper", got)
	}
}

func TestConversationNoteFollowsTheMessage(t *testing.T) {
	message := ConversationMessage{ID: "a", Role: ConversationAssistant, Content: "A"}
	messages := rx.NewEqual([]ConversationMessage{message}, nil)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node { return Conversation(ctx, ConversationOpts{Messages: messages.Get}) })
	for _, want := range []string{"", "10:42", "Worked out on this device", ""} {
		message.Note = kit.Lit(want)
		messages.Set([]ConversationMessage{message})
		dom.Flush()
		if got := dom.QueryAll("article")[0].Text(); got != "AssistantA"+want {
			t.Errorf("got the message %q, want it to end in the note %q", got, want)
		}
	}
}

func TestConversationActionsReportAndUseTheLatestMessage(t *testing.T) {
	var reported, clicked []string
	message := func(content string, off bool) []ConversationMessage {
		return []ConversationMessage{{ID: "a", Role: ConversationAssistant, Content: content,
			Actions: []Action{{ID: "copy", Label: kit.Lit("Copy"), OnClick: func() { clicked = append(clicked, content) }}, {ID: "again", Label: kit.Lit("Ask again"), Disabled: rx.Const(off)}},
			Menu:    []MenuEntry{{ID: "report", Label: kit.Lit("Report"), OnSelect: func() { clicked = append(clicked, "menu "+content) }}}}}
	}
	messages := rx.NewEqual(message("half", true), nil)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Conversation(ctx, ConversationOpts{Messages: messages.Get, OnAction: func(messageID, actionID string) { reported = append(reported, messageID+":"+actionID) }})
	})
	copyID, _ := dom.ByRole("button", "Copy").Attr("id")
	messages.Set(message("the whole answer", false))
	dom.Flush()
	if got, _ := dom.ByRole("button", "Copy").Attr("id"); got != copyID {
		t.Errorf("got the button %q after an update, want %q kept so it keeps the focus", got, copyID)
	}
	dom.ByRole("button", "Copy").Click()
	dom.ByRole("button", "Ask again").Click()
	dom.ByRole("button", "More actions").Click()
	dom.Flush()
	dom.ByRole("menuitem", "Report").Click()
	if want := []string{"a:copy", "a:again", "a:report"}; !slices.Equal(reported, want) {
		t.Errorf("got OnAction %q, want %q", reported, want)
	}
	if want := []string{"the whole answer", "menu the whole answer"}; !slices.Equal(clicked, want) {
		t.Errorf("got callbacks for %q, want %q", clicked, want)
	}
}

func TestConversationKeyedActionsAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, a := range conversationKeyed([]Action{{}, {}, {ID: "a"}, {ID: "a"}, {ID: "a", Icon: "x"}}) {
		if seen[a.key] {
			t.Errorf("got the key %q twice, want every key once", a.key)
		}
		seen[a.key] = true
	}
}

func TestLatestEntriesReadNestedCallbacks(t *testing.T) {
	got := ""
	entries := func(word string) []MenuEntry {
		return []MenuEntry{{ID: "more", Children: []MenuEntry{{ID: "x", OnSelect: func() { got = word }}}}}
	}
	list := rx.NewEqual(entries("old"), nil)
	live := latestEntries(list.Get)
	list.Set(entries("new"))
	live[0].Children[0].OnSelect()
	if got != "new" {
		t.Errorf("got the callback of the %q entries, want new", got)
	}
	list.Set(nil)
	live[0].Children[0].OnSelect() // the entry is gone; nothing to call
}

func TestConversationLayouts(t *testing.T) {
	tests := []struct {
		layout         ConversationLayout
		want, tabindex string
		label          string
	}{
		{layout: ConversationPanel, want: "panel", tabindex: "0", label: "Thread"},
		{layout: ConversationPage, want: "page", tabindex: "-1"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			dom := testkit.Mount(t, func(ctx context.Context) h.Node {
				return Conversation(ctx, ConversationOpts{Common: kit.Common{ID: "draft"}, Label: kit.Lit("Thread"), Layout: tt.layout})
			})
			log := dom.ByRole("log")
			if got, _ := log.Attr("data-conversation"); got != tt.want {
				t.Errorf("got the layout %q, want %q", got, tt.want)
			}
			if got, _ := log.Attr("tabindex"); got != tt.tabindex {
				t.Errorf("got the transcript's tabindex %q, want %q", got, tt.tabindex)
			}
			label := ""
			if found := dom.QueryAll("label"); len(found) > 0 {
				label = found[0].Text()
			}
			if label != tt.label {
				t.Errorf("got the visible label %q, want %q", label, tt.label)
			}
			if got, _ := dom.QueryAll("textarea")[0].Attr("aria-label"); tt.label == "" && got != "Thread" {
				t.Errorf("got the field's name %q, want Thread", got)
			}
		})
	}
}
