package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// ConversationRole identifies who authored a conversation message.
type ConversationRole string

// The supported conversation roles.
const (
	// ConversationUser marks a message written by the visitor.
	ConversationUser ConversationRole = "user"
	// ConversationAssistant marks a message written by the assistant.
	ConversationAssistant ConversationRole = "assistant"
	// ConversationSystem marks host-provided context in the transcript.
	ConversationSystem ConversationRole = "system"
)

// ConversationStatus describes the delivery state of an assistant turn.
type ConversationStatus string

// The supported assistant turn states.
const (
	// ConversationComplete marks a finished assistant turn.
	ConversationComplete ConversationStatus = "complete"
	// ConversationStreaming marks a turn that is still receiving output.
	ConversationStreaming ConversationStatus = "streaming"
	// ConversationFailed marks a turn that can be retried.
	ConversationFailed ConversationStatus = "failed"
	// ConversationCancelled marks a turn stopped by the host or visitor.
	ConversationCancelled ConversationStatus = "cancelled"
)

// ConversationAttachment is a host-owned attachment reference shown with a message or draft.
type ConversationAttachment struct {
	ID   string
	Name kit.Text
	Size kit.Text
}

// ConversationMessage is one keyed transcript entry. Content is always escaped text;
// Render may provide host-sanitized rich content as a framework node.
type ConversationMessage struct {
	ID          string
	Role        ConversationRole
	Content     string
	Render      func(context.Context) h.Node
	Status      ConversationStatus
	Attachments []ConversationAttachment
	Error       kit.Text
	Author      kit.Text    // who wrote it: shown over the message, and the name of its article; "You", "Assistant" or "System" by Role when unset
	Note        kit.Text    // a quiet line under the message, such as the time or where it was worked out
	Actions     []Action    // quiet buttons under the message; the zero Variant is kit.Ghost here
	Menu        []MenuEntry // the rest of the commands, behind one button
}

// ConversationOpts configures a streaming transcript and composer.
type ConversationOpts struct {
	kit.Common
	Label       kit.Text
	Messages    rx.Getter[[]ConversationMessage]
	Draft       *rx.Signal[string]
	Attachments rx.Getter[[]ConversationAttachment]
	Following   *rx.Signal[bool] // nil follows new output until the reader moves away
	Busy        rx.Getter[bool]
	Error       kit.Text
	Placeholder kit.Text
	SendLabel   kit.Text
	CancelLabel kit.Text
	RetryLabel  kit.Text
	LatestLabel kit.Text
	// EnterSends decides what Enter does in the draft; Shift+Enter always makes a
	// new line, and Ctrl or Command with Enter always sends. Nil sends with a mouse
	// and makes a new line on a touch screen, whose keyboard has no Shift+Enter.
	EnterSends rx.Getter[bool]
	// OnSubmit takes the message and reports whether it was accepted. When it
	// returns false the draft stays. It is called in place of OnSend.
	OnSubmit           func(text string, attachments []ConversationAttachment) bool
	OnSend             func(text string, attachments []ConversationAttachment) // like OnSubmit, for a host that takes every message
	OnCancel           func()                                                  // the Stop button, shown while Busy, or without Busy while a message streams
	OnRetry            func(messageID string)
	OnRemoveAttachment func(id string)
	OnAction           func(messageID, actionID string) // a button or a menu entry of a message ran
}

var conversationStyles = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0; color: var(--fw-fg)"))
}}

var conversationTranscript = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0; max-height: var(--fw-size-panel); overflow: auto; overscroll-behavior: contain; overflow-anchor: auto; padding: var(--fw-space-xs)"),
		ds.FocusRing, css.FocusVisible(css.Decls("outline-offset: calc(-1 * var(--fw-focus-width))")))
}}

// Conversation renders keyed messages, a draft composer and turn controls. The host owns
// streaming, persistence, attachment bytes and rich-content sanitization.
func Conversation(ctx context.Context, o ConversationOpts) h.Node {
	if ds.Dev {
		warn("Conversation", o.Common, o.problems())
	}
	if o.Draft == nil {
		o.Draft = rx.New("")
	}
	following := o.Following
	if following == nil {
		following = rx.New(true)
	}
	transcriptRef := &h.ElRef{}

	lastCompleted := ""
	announcement := rx.New("")
	messages := func(t *rx.Track) []ConversationMessage {
		if o.Messages == nil {
			return nil
		}
		rows := o.Messages(t)
		out := make([]ConversationMessage, 0, len(rows))
		seen := make(map[string]bool, len(rows))
		var completed ConversationMessage
		for _, msg := range rows {
			if msg.ID == "" || seen[msg.ID] {
				continue
			}
			seen[msg.ID] = true
			if msg.Role == ConversationAssistant && msg.Status == ConversationComplete {
				completed = msg
			}
			out = append(out, msg)
		}
		if len(out) > 0 && following.Get(t) {
			rx.AfterCommit(ctx, func() {
				if following.Peek() {
					scrollTranscript(transcriptRef)
				}
			})
		}
		if completed.ID != lastCompleted {
			lastCompleted = completed.ID
			rx.AfterCommit(ctx, func() {
				if lastCompleted == completed.ID {
					announcement.Set(completed.Content)
				}
			})
		}
		return out
	}
	label := o.Label
	if label.Zero() {
		label = conversationText(ctx, kit.Text{}, "wg.conversation.label")
	}
	if !o.AriaLabel.Zero() {
		label = o.AriaLabel
	}
	latest := kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: o.Size, Attrs: []h.Item{conversationWhen.Sheet(), h.BindBoolAttr("hidden", following.Get), feedback.Enter(o.Common, func(t *rx.Track) bool { return !following.Get(t) }, "rise")}},
		Label: conversationText(ctx, o.LatestLabel, "wg.conversation.latest"), Variant: kit.Secondary,
		OnClick: func() { following.Set(true) }})
	transcript := h.Div(conversationTranscript.Sheet(), h.Ref(transcriptRef), h.Role("log"), h.TabIndex(0), label.Attr(ctx, "aria-label"),
		h.OnScroll(func(e h.Event) {
			following.Set(transcriptAtEnd(transcriptRef, e.ScrollTop()))
		}),
		h.Aria("live", "off"),
		h.ForSlice(messages, func(msg ConversationMessage) string { return msg.ID }, func(ConversationMessage, ConversationMessage) bool { return false }, func(rowCtx context.Context, item rx.Read[ConversationMessage], _ rx.Read[int]) h.Node {
			return conversationRow(rowCtx, o, item)
		}),
	)
	announcementNode := h.Div(ds.SrOnly, h.Role("status"), h.Aria("live", "polite"), h.Text(announcement.Get))
	return o.Themed(h.Div(append(o.MotionItems(), conversationStyles.Sheet(), transcript, latest, announcementNode,
		conversationForm(ctx, o, label, transcriptRef))...), true)
}

func conversationText(ctx context.Context, value kit.Text, key string) kit.Text {
	if !value.Zero() {
		return value
	}
	return kit.Fn(func(t *rx.Track) string { return ConversationCatalog(i18n.Locale(ctx)(t))[key] })
}
