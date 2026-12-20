package widgets

import (
	"context"
	"strings"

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
}

// ConversationOpts configures a streaming transcript and composer.
type ConversationOpts struct {
	kit.Common
	Label              kit.Text
	Messages           rx.Getter[[]ConversationMessage]
	Draft              *rx.Signal[string]
	Attachments        rx.Getter[[]ConversationAttachment]
	Following          *rx.Signal[bool] // nil follows new output until the reader moves away
	Busy               rx.Getter[bool]
	Error              kit.Text
	Placeholder        kit.Text
	SendLabel          kit.Text
	CancelLabel        kit.Text
	RetryLabel         kit.Text
	LatestLabel        kit.Text
	OnSend             func(text string, attachments []ConversationAttachment)
	OnCancel           func()
	OnRetry            func(messageID string)
	OnRemoveAttachment func(id string)
}

var conversationStyles = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0; color: var(--fw-fg)"))
}}

var conversationTranscript = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0; max-height: var(--fw-size-panel); overflow: auto; overscroll-behavior: contain; overflow-anchor: auto; padding: var(--fw-space-xs)"))
}}

var conversationMessage = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-direction: column; align-self: flex-start; gap: var(--fw-space-xs); min-width: 0; max-width: 100%; padding: var(--fw-pad-control-md); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md); overflow-wrap: anywhere"),
		css.AttrSel(`[data-role="user"]`, css.Decls("align-self: flex-end; background: var(--fw-accent-tint)")),
		css.AttrSel(`[data-role="system"]`, css.Decls("background: var(--fw-surface-alt)")))
}}

var conversationCopy = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("white-space: pre-wrap; overflow-wrap: anywhere; min-width: 0"))
}}

var conversationComposer = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-xs); min-width: 0"))
}}

// Conversation renders keyed messages, a draft composer and turn controls. The host owns
// streaming, persistence, attachment bytes and rich-content sanitization.
func Conversation(ctx context.Context, o ConversationOpts) h.Node {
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
	attrs := append([]h.Item(nil), o.Attrs...)
	attrs = append(attrs, h.OnKeyDown(func(e h.Event) {
		if !conversationShouldSend(e.Key(), e.ShiftKey(), e.IsComposing()) {
			return
		}
		e.PreventDefault()
		conversationSend(o)
	}))
	composer := []h.Item{conversationComposer.Sheet()}
	composer = append(composer, kit.TextField(ctx, kit.TextFieldOpts{
		Common: kit.Common{ID: o.ID, Size: o.Size, Disabled: o.Disabled, Mode: o.Mode, Description: o.Description, Attrs: attrs},
		Label:  label, Value: o.Draft, Multiline: true, Rows: 3,
		Placeholder: conversationText(ctx, o.Placeholder, "wg.conversation.placeholder"),
	}))
	composer = append(composer, h.ForSlice(func(t *rx.Track) []ConversationAttachment {
		if o.Attachments == nil {
			return nil
		}
		return o.Attachments(t)
	}, func(a ConversationAttachment) string { return a.ID }, nil, func(rowCtx context.Context, item rx.Read[ConversationAttachment], _ rx.Read[int]) h.Node {
		a := item.Get(rx.Untracked())
		return conversationAttachment(rowCtx, a, o.OnRemoveAttachment)
	}))
	if !o.Error.Zero() {
		composer = append(composer, h.P(ds.Status, h.Role("alert"), o.Error.Node(ctx)))
	}
	buttons := []h.Item{}
	if o.OnCancel != nil {
		buttons = append(buttons, kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: o.Size, Disabled: o.Disabled}, Label: conversationText(ctx, o.CancelLabel, "wg.conversation.cancel"), Variant: kit.Secondary, OnClick: o.OnCancel}))
	}
	buttons = append(buttons, kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: o.Size, Disabled: o.Disabled, Attrs: []h.Item{feedback.Change(o.Common, o.Busy, "scale")}}, Busy: o.Busy, Label: conversationText(ctx, o.SendLabel, "wg.conversation.send"), OnClick: func() { conversationSend(o) }}))
	composer = append(composer, h.Div(append([]h.Item{ds.RowWrap}, buttons...)...))

	latest := kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: o.Size, Attrs: []h.Item{h.BindBoolAttr("hidden", following.Get), feedback.Enter(o.Common, func(t *rx.Track) bool { return !following.Get(t) }, "rise")}},
		Label: conversationText(ctx, o.LatestLabel, "wg.conversation.latest"), Variant: kit.Secondary,
		OnClick: func() { following.Set(true) }})
	transcript := h.Div(conversationTranscript.Sheet(), h.Ref(transcriptRef), h.Role("log"), h.Aria("label", label.Resolve(ctx)),
		h.OnScroll(func(e h.Event) {
			following.Set(transcriptAtEnd(transcriptRef, e.ScrollTop()))
		}),
		h.Aria("live", "off"),
		h.ForSlice(messages, func(msg ConversationMessage) string { return msg.ID }, func(ConversationMessage, ConversationMessage) bool { return false }, func(rowCtx context.Context, item rx.Read[ConversationMessage], _ rx.Read[int]) h.Node {
			msg := item.Get(rx.Untracked())
			items := []h.Item{conversationMessage.Sheet(), h.BindAttr("data-role", func(t *rx.Track) string { return string(item.Get(t).Role) }), h.Attr("data-message-id", msg.ID)}
			if msg.Render != nil {
				items = append(items, msg.Render(rowCtx))
			} else {
				items = append(items, h.Div(conversationCopy.Sheet(), h.Text(func(t *rx.Track) string { return item.Get(t).Content })))
			}
			items = append(items, h.If(func(t *rx.Track) bool { return item.Get(t).Status == ConversationFailed }, func(ctx context.Context) h.Node {
				failed := item.Get(rx.Untracked())
				alertItems := []h.Item{ds.Status, h.Role("alert"), h.Text(func(t *rx.Track) string { return item.Get(t).Error.Getter(ctx)(t) })}
				if o.OnRetry != nil {
					alertItems = append(alertItems, kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: o.Size}, Label: conversationText(ctx, o.RetryLabel, "wg.conversation.retry"), Variant: kit.Ghost, OnClick: func() { o.OnRetry(failed.ID) }}))
				}
				return h.P(alertItems...)
			}))
			items = append(items, h.If(func(t *rx.Track) bool { return item.Get(t).Status == ConversationStreaming }, func(ctx context.Context) h.Node {
				return h.Span(ds.Muted, conversationText(ctx, kit.Text{}, "wg.conversation.streaming").Node(ctx))
			}))
			items = append(items, h.If(func(t *rx.Track) bool { return item.Get(t).Status == ConversationCancelled }, func(ctx context.Context) h.Node {
				return h.Span(ds.Muted, conversationText(ctx, kit.Text{}, "wg.conversation.cancelled").Node(ctx))
			}))
			items = append(items, h.ForSlice(func(t *rx.Track) []ConversationAttachment { return item.Get(t).Attachments },
				func(a ConversationAttachment) string { return a.ID }, nil,
				func(ctx context.Context, a rx.Read[ConversationAttachment], _ rx.Read[int]) h.Node {
					return conversationAttachment(ctx, a.Get(rx.Untracked()), nil)
				}))
			return h.Article(items...)
		}),
	)
	announcementNode := h.Div(ds.SrOnly, h.Role("status"), h.Aria("live", "polite"), h.Text(announcement.Get))
	return o.Themed(h.Div(append(o.MotionItems(), conversationStyles.Sheet(), transcript, latest, announcementNode,
		h.Form(h.OnSubmit(func(e h.Event) { e.PreventDefault() }), h.Div(composer...)))...), true)
}

func conversationSend(o ConversationOpts) {
	value := o.Draft.Peek()
	if value == "" || o.OnSend == nil || o.Busy != nil && o.Busy(rx.Untracked()) {
		return
	}
	o.OnSend(value, conversationAttachments(o.Attachments))
	o.Draft.Set("")
}

func conversationShouldSend(key string, shift, composing bool) bool {
	return key == "Enter" && !shift && !composing
}

func conversationAttachments(getter rx.Getter[[]ConversationAttachment]) []ConversationAttachment {
	if getter == nil {
		return nil
	}
	return getter(rx.Untracked())
}

func conversationAttachment(ctx context.Context, attachment ConversationAttachment, remove func(string)) h.Node {
	items := []h.Item{h.Span(attachment.Name.Node(ctx))}
	if !attachment.Size.Zero() {
		items = append(items, attachment.Size.Node(ctx))
	}
	if remove != nil {
		items = append(items, kit.Button(ctx, kit.ButtonOpts{Label: kit.Fn(func(t *rx.Track) string {
			return strings.ReplaceAll(ConversationCatalog(i18n.Locale(ctx)(t))["wg.conversation.remove"], "{item}", attachment.Name.Resolve(ctx))
		}), Variant: kit.Ghost, OnClick: func() { remove(attachment.ID) }}))
	}
	return h.Div(append([]h.Item{ds.RowWrap}, items...)...)
}

func conversationText(ctx context.Context, value kit.Text, key string) kit.Text {
	if !value.Zero() {
		return value
	}
	return kit.Fn(func(t *rx.Track) string { return ConversationCatalog(i18n.Locale(ctx)(t))[key] })
}
