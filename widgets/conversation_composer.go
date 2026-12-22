package widgets

import (
	"context"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/observers"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

var conversationComposer = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-xs); min-width: 0"))
}}

// conversationWhen lets a button leave the layout with the hidden attribute,
// which its own display would outrank.
var conversationWhen = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.AttrSel(`[hidden]`, css.Decls("display: none")))
}}

// conversationForm is the draft with its attachments, error, Send and Stop.
// transcript takes the focus of a Stop button that leaves on a touch screen.
func conversationForm(ctx context.Context, o ConversationOpts, label kit.Text, transcript *h.ElRef) h.Node {
	coarse := observers.MatchMedia(ctx, ds.Coarse)
	enterSends := o.EnterSends
	if enterSends == nil {
		enterSends = func(t *rx.Track) bool { return !coarse(t) }
	}
	field, stop := &h.ElRef{}, &h.ElRef{}
	attrs := append([]h.Item(nil), o.Attrs...)
	attrs = append(attrs, h.Ref(field), h.BindAttr("enterkeyhint", func(t *rx.Track) string {
		if enterSends(t) {
			return "send"
		}
		return "enter"
	}), h.OnKeyDown(func(e h.Event) {
		if !conversationShouldSend(e.Key(), e.ShiftKey(), e.CtrlKey() || e.MetaKey(), e.IsComposing(), enterSends(rx.Untracked())) {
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
	// Send keeps its place when Stop arrives, so a second press on it never stops
	// the answer the first one asked for.
	buttons := []h.Item{ds.RowWrap, kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: o.Size, Disabled: o.Disabled, Attrs: []h.Item{feedback.Change(o.Common, o.Busy, "scale")}}, Busy: o.Busy, Label: conversationText(ctx, o.SendLabel, "wg.conversation.send"), OnClick: func() { conversationSend(o) }})}
	if o.OnCancel != nil {
		running := conversationRunning(o)
		buttons = append(buttons, kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: o.Size, Disabled: o.Disabled, Attrs: []h.Item{conversationWhen.Sheet(), h.Ref(stop), h.BindBoolAttr("hidden", func(t *rx.Track) bool { return !running(t) })}},
			Label: conversationText(ctx, o.CancelLabel, "wg.conversation.cancel"), Variant: kit.Secondary, OnClick: o.OnCancel}))
		rx.WatchSync(ctx, func(t *rx.Track) {
			if !running(t) {
				rx.AfterCommit(ctx, func() { passFocus(stop, conversationResting(field, transcript, coarse)) })
			}
		})
	}
	composer = append(composer, h.Div(buttons...))
	return h.Form(h.OnSubmit(func(e h.Event) { e.PreventDefault() }), h.Div(composer...))
}

// conversationResting is where the focus goes when the button that has it
// leaves: the text field, or on a touch screen the transcript, because focusing
// the field there would open the keyboard over the answer.
func conversationResting(field, transcript *h.ElRef, coarse rx.Getter[bool]) *h.ElRef {
	if coarse(rx.Untracked()) {
		return transcript
	}
	return field
}

// conversationRunning reports whether there is something to stop: Busy when the
// host gives it, and otherwise a message that is still streaming.
func conversationRunning(o ConversationOpts) rx.Getter[bool] {
	if o.Busy != nil {
		return o.Busy
	}
	return func(t *rx.Track) bool {
		if o.Messages == nil {
			return false
		}
		for _, msg := range o.Messages(t) {
			if msg.Status == ConversationStreaming {
				return true
			}
		}
		return false
	}
}

// conversationSend hands the draft to the host and empties it, unless the host
// refuses it. A draft of only white space is not a message.
func conversationSend(o ConversationOpts) {
	value := o.Draft.Peek()
	if strings.TrimSpace(value) == "" || o.IsDisabled(rx.Untracked()) || o.Busy != nil && o.Busy(rx.Untracked()) {
		return
	}
	switch {
	case o.OnSubmit != nil:
		if !o.OnSubmit(value, conversationAttachments(o.Attachments)) {
			return
		}
	case o.OnSend != nil:
		o.OnSend(value, conversationAttachments(o.Attachments))
	default:
		return
	}
	o.Draft.Set("")
}

// conversationShouldSend reports whether a key press sends the draft. Ctrl or
// Command with Enter always does, so a keyboard can send where Enter alone
// starts a new line; Enter that ends an IME composition never does.
func conversationShouldSend(key string, shift, command, composing, enterSends bool) bool {
	return key == "Enter" && !composing && (command || enterSends && !shift)
}

func conversationAttachments(getter rx.Getter[[]ConversationAttachment]) []ConversationAttachment {
	if getter == nil {
		return nil
	}
	return getter(rx.Untracked())
}
