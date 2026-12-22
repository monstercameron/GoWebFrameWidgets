package widgets

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

var (
	conversationMessage = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; align-self: flex-start; gap: var(--fw-space-xs); min-width: 0; max-width: 100%; padding: var(--fw-pad-control-md); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md); overflow-wrap: anywhere"),
			css.AttrSel(`[data-role="user"]`, css.Decls("align-self: flex-end; background: var(--fw-accent-tint)")),
			css.AttrSel(`[data-role="system"]`, css.Decls("background: var(--fw-surface-alt)")))
	}}
	conversationAuthor = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-size: var(--fw-text-sm); font-weight: var(--fw-weight-semibold); color: var(--fw-fg-soft)"))
	}}
	conversationCopy = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("white-space: pre-wrap; overflow-wrap: anywhere; min-width: 0"))
	}}
	conversationNote = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-size: var(--fw-text-sm); color: var(--fw-fg-soft)"))
	}}
	conversationActions = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-2xs); min-width: 0"))
	}}
)

// conversationRow is one message: an article named by its author, with its
// text, state, attachments, note and actions. Everything but Render follows
// the message as the host updates it.
func conversationRow(ctx context.Context, o ConversationOpts, item rx.Read[ConversationMessage]) h.Node {
	msg := item.Get(rx.Untracked())
	authorID := kit.Common{}.ElementID(ctx, "conversation-author")
	items := []h.Item{conversationMessage.Sheet(), h.BindAttr("data-role", func(t *rx.Track) string { return string(item.Get(t).Role) }), h.Attr("data-message-id", msg.ID),
		h.Aria("labelledby", authorID), h.Span(conversationAuthor.Sheet(), h.ID(authorID), h.Text(func(t *rx.Track) string { return conversationAuthorName(ctx, t, item.Get(t)) }))}
	if msg.Render != nil {
		items = append(items, msg.Render(ctx))
	} else {
		items = append(items, h.Div(conversationCopy.Sheet(), h.Text(func(t *rx.Track) string { return item.Get(t).Content })))
	}
	items = append(items, h.If(func(t *rx.Track) bool { return item.Get(t).Status == ConversationFailed }, func(ctx context.Context) h.Node {
		alertItems := []h.Item{ds.Status, h.Role("alert"), h.Text(func(t *rx.Track) string { return item.Get(t).Error.Getter(ctx)(t) })}
		if o.OnRetry != nil {
			alertItems = append(alertItems, kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: o.Size}, Label: conversationText(ctx, o.RetryLabel, "wg.conversation.retry"), Variant: kit.Ghost, OnClick: func() { o.OnRetry(msg.ID) }}))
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
	items = append(items, h.If(func(t *rx.Track) bool { return !item.Get(t).Note.Zero() }, func(ctx context.Context) h.Node {
		return h.P(conversationNote.Sheet(), h.Text(func(t *rx.Track) string { return item.Get(t).Note.Getter(ctx)(t) }))
	}))
	items = append(items, h.If(func(t *rx.Track) bool { m := item.Get(t); return len(m.Actions)+len(m.Menu) > 0 }, func(ctx context.Context) h.Node {
		return conversationCommands(ctx, o, item)
	}))
	return h.Article(items...)
}

// conversationAuthorName is who wrote the message: Author, or the role's name.
func conversationAuthorName(ctx context.Context, t *rx.Track, msg ConversationMessage) string {
	key := "wg.conversation.assistant"
	switch msg.Role {
	case ConversationUser:
		key = "wg.conversation.user"
	case ConversationSystem:
		key = "wg.conversation.system"
	}
	return conversationText(ctx, msg.Author, key).Getter(ctx)(t)
}

// conversationAction is one button of a message with the key that keeps its
// element, and so its focus, while the message streams.
type conversationAction struct {
	key string
	Action
}

// conversationCommands is the row of quiet buttons under a message and the menu
// with the rest. The host makes a new message for every piece of a streamed
// answer, so what a button does and says is read from the latest one.
func conversationCommands(ctx context.Context, o ConversationOpts, item rx.Read[ConversationMessage]) h.Node {
	report := func(id string) {
		if o.OnAction != nil {
			o.OnAction(item.Get(rx.Untracked()).ID, id)
		}
	}
	common := kit.Common{Size: kit.SizeSm, Disabled: o.Disabled}
	buttons := h.ForSlice(func(t *rx.Track) []conversationAction { return conversationKeyed(item.Get(t).Actions) },
		func(a conversationAction) string { return a.key }, func(conversationAction, conversationAction) bool { return false },
		func(ctx context.Context, a rx.Read[conversationAction], _ rx.Read[int]) h.Node {
			now := a.Get(rx.Untracked()).Action
			if now.Variant == kit.Primary { // the zero value; a message's actions stay quiet
				now.Variant = kit.Ghost
			}
			now.Label = kit.Fn(func(t *rx.Track) string { return a.Get(t).Label.Getter(ctx)(t) })
			now.Disabled = func(t *rx.Track) bool { off := a.Get(t).Disabled; return off != nil && off(t) }
			if now.Busy != nil {
				now.Busy = func(t *rx.Track) bool { busy := a.Get(t).Busy; return busy != nil && busy(t) }
			}
			now.OnClick = func() {
				if click := a.Get(rx.Untracked()).OnClick; click != nil {
					click()
				}
			}
			return h.Fragment(actions(ctx, []Action{now}, common, nil, report)...)
		})
	menu := func(t *rx.Track) []MenuEntry { return item.Get(t).Menu }
	more := h.ForSlice(func(t *rx.Track) []string {
		if entries := menu(t); len(entries) > 0 {
			return []string{menuShape(ctx, t, entries)}
		}
		return nil
	}, func(shape string) string { return shape }, nil, func(ctx context.Context, _ rx.Read[string], _ rx.Read[int]) h.Node {
		return Menu(ctx, MenuOpts{Common: common, Label: conversationText(ctx, kit.Text{}, "wg.conversation.more"), Icon: "\u22ef", IconOnly: true, NoCaret: true,
			Variant: kit.Ghost, Items: latestEntries(menu), Placement: a11y.BottomEnd, OnSelect: report})
	})
	return h.Div(conversationActions.Sheet(), buttons, more)
}

// conversationKeyed gives each action a key of its ID and of the options that a
// button cannot change in place, and tells repeated ones apart.
func conversationKeyed(list []Action) []conversationAction {
	out := make([]conversationAction, 0, len(list))
	seen := make(map[string]int, len(list))
	for _, a := range list {
		key := strings.Join([]string{a.ID, a.Icon, a.Href, a.Form, strconv.Itoa(int(a.Variant)), strconv.FormatBool(a.Busy != nil)}, "\x00")
		seen[key]++
		out = append(out, conversationAction{key: key + "\x00" + strconv.Itoa(seen[key]), Action: a})
	}
	return out
}

// menuShape is what a Menu copies when it is built: a change of it needs a new
// one, and every other change of the entries is read by latestEntries.
func menuShape(ctx context.Context, t *rx.Track, entries []MenuEntry) string {
	var b strings.Builder
	for _, e := range entries {
		for _, part := range []string{e.ID, e.Label.Getter(ctx)(t), e.Icon, e.Shortcut, string(e.Tone)} {
			b.WriteString(strconv.Quote(part))
		}
		for _, on := range []bool{e.Separator, e.Heading, e.Radio, e.Checked != nil} {
			b.WriteString(strconv.FormatBool(on))
		}
		b.WriteString("(" + menuShape(ctx, t, e.Children) + ")")
	}
	return b.String()
}

// latestEntries are the entries of get with their state and callbacks read from
// the list as it is when they are used, not as it was when the menu was built.
func latestEntries(get rx.Getter[[]MenuEntry]) []MenuEntry {
	out := slices.Clone(get(rx.Untracked()))
	for i := range out {
		at := func(t *rx.Track) MenuEntry {
			if list := get(t); i < len(list) {
				return list[i]
			}
			return MenuEntry{}
		}
		out[i].Disabled = func(t *rx.Track) bool { off := at(t).Disabled; return off != nil && off(t) }
		if out[i].Checked != nil {
			out[i].Checked = func(t *rx.Track) bool { on := at(t).Checked; return on != nil && on(t) }
		}
		out[i].OnSelect = func() {
			if fn := at(rx.Untracked()).OnSelect; fn != nil {
				fn()
			}
		}
		if len(out[i].Children) > 0 {
			out[i].Children = latestEntries(func(t *rx.Track) []MenuEntry { return at(t).Children })
		}
	}
	return out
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
