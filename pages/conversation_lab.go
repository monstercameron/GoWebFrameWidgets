package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

var conversationRef = []refRow{
	{"Label", "kit.Text", "Conversation", "Accessible name for the composer and transcript.", "label"},
	{"Messages", "rx.Getter[[]widgets.ConversationMessage]", "nil", "Reactive keyed transcript. IDs must be unique and non-empty; Content is escaped plain text and Render accepts host-sanitized h.Node content.", "content"},
	{"Draft", "*rx.Signal[string]", "kept inside", "Reactive draft shared with the host.", ""},
	{"Attachments", "rx.Getter[[]widgets.ConversationAttachment]", "nil", "Reactive attachment metadata. The host owns file bytes and upload behavior.", ""},
	{"Following", "*rx.Signal[bool]", "follows latest", "Whether streamed output should move the transcript to its latest message.", "following"},
	{"Busy", "rx.Getter[bool]", "nil", "Host-reported request state.", ""},
	{"Error", "kit.Text", "none", "Composer error shown in an alert region.", "error"},
	{"Placeholder", "kit.Text", "Write a message", "Composer placeholder.", ""},
	{"SendLabel", "kit.Text", "Send message", "Accessible send action label.", ""},
	{"CancelLabel", "kit.Text", "Stop response", "Accessible cancel action label.", ""},
	{"RetryLabel", "kit.Text", "Retry response", "Accessible failed-turn retry label.", ""},
	{"LatestLabel", "kit.Text", "Go to latest message", "Action that resumes following streamed output.", ""},
	{"OnSend", "func(string, []widgets.ConversationAttachment)", "nil", "Receives draft text and current attachment metadata after send or Enter.", "onSend"},
	{"OnCancel", "func()", "nil", "Stops the active host request.", "onCancel"},
	{"OnRetry", "func(string)", "nil", "Retries a failed message by ID.", "onRetry"},
	{"OnRemoveAttachment", "func(string)", "nil", "Requests removal of an attachment by ID.", ""},
}

func conversationLab() *lab {
	params := []*param{
		textParam("label", "Label", "Conversation", true).in("content"),
		textParam("content", "Streaming content", "The reader can keep their place while this answer streams.", true).in("content"),
		flagParam("streaming", "Streaming", true, true).in("states"),
		flagParam("following", "Following", true, false).in("states"),
		textParam("error", "Error", "", false).in("states"),
		callback("onSend", "OnSend").in("events"),
		callback("onCancel", "OnCancel").in("events"),
		callback("onRetry", "OnRetry").in("events"),
	}
	return widgetLab("data", "conversation", "Conversation", params,
		func(ctx context.Context, l *lab) h.Node {
			status := widgets.ConversationComplete
			if l.b("streaming") {
				status = widgets.ConversationStreaming
			}
			msgs := rx.NewEqual([]widgets.ConversationMessage{{ID: "assistant-1", Role: widgets.ConversationAssistant, Content: l.s("content"), Status: status}}, nil)
			following := rx.New(l.b("following"))
			o := widgets.ConversationOpts{Common: demo(l), Label: kit.Lit(l.s("label")), Messages: msgs.Get, Following: following, Error: kit.Lit(l.s("error"))}
			if l.b("onSend") {
				o.OnSend = func(text string, _ []widgets.ConversationAttachment) { l.logf("OnSend: " + text) }
			}
			if l.b("onCancel") {
				o.OnCancel = func() { l.logf("OnCancel") }
			}
			if l.b("onRetry") {
				o.OnRetry = func(id string) { l.logf("OnRetry: " + id) }
			}
			return wide(widgets.Conversation(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			status := "widgets.ConversationComplete"
			if g.has("streaming") {
				status = "widgets.ConversationStreaming"
			}
			g.add("Messages", "rx.NewEqual([]widgets.ConversationMessage{{ID: \"assistant-1\", Role: widgets.ConversationAssistant, Content: "+strconv.Quote(g.val("content"))+", Status: "+status+"}}, nil).Get")
			g.add("Label", "kit.Lit("+strconv.Quote(g.val("label"))+")")
			g.add("Following", "rx.New("+strconv.FormatBool(g.has("following"))+")")
			g.str("error", "Error")
			g.on("OnSend", "func(text string, attachments []widgets.ConversationAttachment) { /* submit to the host */ }")
			g.on("OnCancel", "func() { /* cancel the host request */ }")
			g.on("OnRetry", "func(id string) { /* retry this message */ }")
			return g.call("Conversation", "ConversationOpts")
		})
}

func conversationRows() []refRow { return append([]refRow(nil), conversationRef...) }
