package pages

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// conversationPane stands in for the page in the lab's preview: it scrolls, and
// the composer sticks to its bottom edge.
var conversationPane = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("position: relative; height: var(--fw-size-panel); overflow-y: auto; min-width: 0; padding: 0 var(--fw-space-sm); background: var(--fw-bg); border: var(--fw-line-subtle)"))
}}

var conversationRef = []refRow{
	{"Layout", "widgets.ConversationLayout", "ConversationPanel", "What scrolls. ConversationPanel scrolls the messages in a box. ConversationPage lets the page scroll: the conversation fills the window, or the pane it is in, and the composer sticks to the bottom edge, above the safe area, a BottomBar and the on-screen keyboard.", "layout"},
	{"Label", "kit.Text", "Conversation", "Accessible name for the composer and transcript.", "label"},
	{"Messages", "rx.Getter[[]widgets.ConversationMessage]", "nil", "Reactive keyed transcript. IDs must be unique and non-empty; Content is escaped plain text and Render accepts host-sanitized h.Node content. Author names a message (You, Assistant or System by Role when unset), Note is a quiet line under it, Actions are quiet buttons and Menu holds the rest.", "content"},
	{"Draft", "*rx.Signal[string]", "kept inside", "Reactive draft shared with the host.", ""},
	{"Attachments", "rx.Getter[[]widgets.ConversationAttachment]", "nil", "Reactive attachment metadata. The host owns file bytes and upload behavior.", ""},
	{"Following", "*rx.Signal[bool]", "follows latest", "Whether streamed output should move the transcript to its latest message.", "following"},
	{"Busy", "rx.Getter[bool]", "nil", "Host-reported request state. While it is true, Send waits and Stop is shown.", "busy"},
	{"Error", "kit.Text", "none", "Composer error shown in an alert region.", "error"},
	{"Placeholder", "kit.Text", "Write a message", "Composer placeholder.", ""},
	{"SendLabel", "kit.Text", "Send message", "Accessible send action label.", ""},
	{"SendLeading", "func(context.Context) h.Node", "nil", "Icon before SendLabel, hidden from assistive tech.", ""},
	{"CancelLabel", "kit.Text", "Stop response", "Accessible cancel action label.", ""},
	{"CancelLeading", "func(context.Context) h.Node", "nil", "Icon before CancelLabel, hidden from assistive tech.", ""},
	{"RetryLabel", "kit.Text", "Retry response", "Accessible failed-turn retry label.", ""},
	{"LatestLabel", "kit.Text", "Go to latest message", "Action that resumes following streamed output.", ""},
	{"EnterSends", "rx.Getter[bool]", "true with a mouse, false on touch", "What Enter does in the draft. Shift+Enter always makes a new line; Ctrl or Command with Enter always sends.", "enterSends"},
	{"OnSubmit", "func(string, []widgets.ConversationAttachment) bool", "nil", "Receives the draft and attachments. Return false to refuse them: the draft stays. Called in place of OnSend. A blank draft is never sent.", "onSubmit"},
	{"OnSend", "func(string, []widgets.ConversationAttachment)", "nil", "Like OnSubmit, for a host that takes every message: the draft is emptied after it.", "onSend"},
	{"OnCancel", "func()", "nil", "Stops the active host request. Stop is shown while Busy, or without Busy while a message streams.", "onCancel"},
	{"OnRetry", "func(string)", "nil", "Retries a failed message by ID.", "onRetry"},
	{"OnRemoveAttachment", "func(string)", "nil", "Requests removal of an attachment by ID.", ""},
	{"OnAction", "func(messageID, actionID string)", "nil", "A button or a menu entry of a message ran.", "onAction"},
}

func conversationLab() *lab {
	layouts := map[string]string{"page": "widgets.ConversationPage"}
	params := []*param{
		choose("layout", "Layout", "", "", "page"),
		textParam("label", "Label", "Conversation", true).in("content"),
		textParam("content", "Streaming content", "The reader can keep their place while this answer streams.", true).in("content"),
		textParam("author", "Author", "", true).in("content"),
		textParam("note", "Note", "Worked out on this device", true).in("content"),
		flagParam("actions", "Actions", true, true).in("content"),
		flagParam("menu", "Menu", true, true).in("content"),
		flagParam("streaming", "Streaming", true, true).in("states"),
		flagParam("following", "Following", true, false).in("states"),
		flagParam("busy", "Busy", false, true).in("states"),
		textParam("error", "Error", "", false).in("states"),
		choiceParam("enterSends", "EnterSends", "", true, "", "true", "false").in("behaviour"),
		callback("onSend", "OnSend").in("events"),
		flagParam("onSubmit", "OnSubmit", false, true).in("events"),
		callback("onCancel", "OnCancel").in("events"),
		callback("onRetry", "OnRetry").in("events"),
		callback("onAction", "OnAction").in("events"),
	}
	return widgetLab("data", "conversation", "Conversation", params,
		func(ctx context.Context, l *lab) h.Node {
			status := widgets.ConversationComplete
			if l.b("streaming") {
				status = widgets.ConversationStreaming
			}
			answer := widgets.ConversationMessage{ID: "assistant-1", Role: widgets.ConversationAssistant, Content: l.s("content"), Status: status, Author: kit.Lit(l.s("author")), Note: kit.Lit(l.s("note"))}
			if l.b("actions") {
				answer.Actions = []widgets.Action{{ID: "copy", Label: kit.Lit("Copy")}, {ID: "again", Label: kit.Lit("Ask again")}}
			}
			if l.b("menu") {
				answer.Menu = []widgets.MenuEntry{{ID: "report", Label: kit.Lit("Report a problem")}, {ID: "delete", Label: kit.Lit("Delete"), Tone: widgets.ToneDanger}}
			}
			msgs := rx.NewEqual([]widgets.ConversationMessage{{ID: "user-1", Role: widgets.ConversationUser, Content: "What happens while you write?"}, answer}, nil)
			following := rx.New(l.b("following"))
			o := widgets.ConversationOpts{Common: demo(l), Layout: widgets.ConversationLayout(l.s("layout")), Label: kit.Lit(l.s("label")), Messages: msgs.Get, Following: following, Error: kit.Lit(l.s("error"))}
			if l.b("busy") {
				o.Busy = rx.Const(true)
			}
			if v := l.s("enterSends"); v != "" {
				o.EnterSends = rx.Const(v == "true")
			}
			if l.b("onSubmit") {
				o.OnSubmit = func(text string, _ []widgets.ConversationAttachment) bool {
					ok := !strings.HasSuffix(strings.TrimSpace(text), "?")
					l.logf("OnSubmit: " + text + " (accepted: " + strconv.FormatBool(ok) + ")")
					return ok
				}
			}
			if l.b("onSend") {
				o.OnSend = func(text string, _ []widgets.ConversationAttachment) { l.logf("OnSend: " + text) }
			}
			if l.b("onCancel") {
				o.OnCancel = func() { l.logf("OnCancel") }
			}
			if l.b("onRetry") {
				o.OnRetry = func(id string) { l.logf("OnRetry: " + id) }
			}
			if l.b("onAction") {
				o.OnAction = func(message, action string) { l.logf("OnAction: " + message + ", " + action) }
			}
			if o.Layout == widgets.ConversationPage {
				return wide(conversationPane.Sheet(), widgets.Conversation(ctx, o))
			}
			return wide(widgets.Conversation(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.from("layout", "Layout", layouts)
			status := "widgets.ConversationComplete"
			if g.has("streaming") {
				status = "widgets.ConversationStreaming"
			}
			answer := "ID: \"assistant-1\", Role: widgets.ConversationAssistant, Content: " + strconv.Quote(g.val("content")) + ", Status: " + status
			if v := g.val("author"); v != "" {
				answer += ", Author: kit.Lit(" + strconv.Quote(v) + ")"
			}
			if v := g.val("note"); v != "" {
				answer += ", Note: kit.Lit(" + strconv.Quote(v) + ")"
			}
			if g.has("actions") {
				answer += `,
		Actions: []widgets.Action{{ID: "copy", Label: kit.Lit("Copy")}, {ID: "again", Label: kit.Lit("Ask again")}}`
			}
			if g.has("menu") {
				answer += `,
		Menu: []widgets.MenuEntry{{ID: "report", Label: kit.Lit("Report a problem")}, {ID: "delete", Label: kit.Lit("Delete"), Tone: widgets.ToneDanger}}`
			}
			g.add("Messages", `rx.NewEqual([]widgets.ConversationMessage{{ID: "user-1", Role: widgets.ConversationUser, Content: "What happens while you write?"}, {`+answer+"}}, nil).Get")
			g.add("Label", "kit.Lit("+strconv.Quote(g.val("label"))+")")
			g.add("Following", "rx.New("+strconv.FormatBool(g.has("following"))+")")
			g.str("error", "Error")
			if g.has("busy") {
				g.add("Busy", "rx.Const(true)")
			}
			if v := g.val("enterSends"); v != "" {
				g.add("EnterSends", "rx.Const("+v+")")
			}
			if g.has("onSubmit") {
				g.add("OnSubmit", "func(text string, attachments []widgets.ConversationAttachment) bool { return !strings.HasSuffix(strings.TrimSpace(text), \"?\") } // false refuses a question and keeps the draft")
			}
			g.on("OnSend", "func(text string, attachments []widgets.ConversationAttachment) { /* submit to the host */ }")
			g.on("OnCancel", "func() { /* cancel the host request */ }")
			g.on("OnRetry", "func(id string) { /* retry this message */ }")
			g.on("OnAction", "func(messageID, actionID string) { /* copy, ask again, report or delete */ }")
			return g.call("Conversation", "ConversationOpts")
		})
}

func conversationRows() []refRow { return append([]refRow(nil), conversationRef...) }
