package kit

import (
	"context"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
)

// Size is a control's size step.
type Size string

const (
	SizeSm Size = "sm"
	SizeMd Size = "md"
	SizeLg Size = "lg"
)

// Variant is a button's visual weight.
type Variant int

const (
	Primary Variant = iota
	Secondary
	Ghost
	Danger
	Outline // a flat button with only an outline, for a second action beside a Primary one
)

// Common holds the parameters every control shares.
type Common struct {
	ID          string // empty means a unique id is generated
	Size        Size
	SizeFn      rx.Getter[string] // reactive size, overrides Size
	Disabled    rx.Getter[bool]   // nil means enabled
	Description Text              // visible helper text, wired via aria-describedby
	AriaLabel   Text              // accessible name when it differs from the visible label
	Mode        rx.Getter[string] // per-control colour mode: light, dark or contrast; empty inherits
	Motion      Motion            // interaction feedback, optional entrance and replay
	Attrs       []h.Item          // escape hatch for extra attributes
}

// SizeAttr is the data-size attribute that the size variants of a [SizedSheet]
// match.
func (c Common) SizeAttr() h.Item {
	if c.SizeFn != nil {
		return h.BindAttr("data-size", c.SizeFn)
	}
	s := c.Size
	if s == "" {
		s = SizeMd
	}
	return h.Attr("data-size", string(s))
}

func (c Common) disabledItems() []h.Item {
	if c.Disabled == nil {
		return nil
	}
	return []h.Item{h.DisabledIf(c.Disabled), h.BindAttr("data-disabled", boolStr(c.Disabled))}
}

// IsDisabled reads the enabled state; a nil Disabled means enabled.
func (c Common) IsDisabled(t *rx.Track) bool { return orFalse(c.Disabled, t) }

// ElementID is the control's DOM id: the one given, or a unique one from the
// framework, so two controls with the same label never share an id or a radio
// group name. Set ID when something outside the control needs to find it.
func (c Common) ElementID(ctx context.Context, prefix string) string {
	if c.ID != "" {
		return c.ID
	}
	return a11y.UseID(ctx, "kit-"+prefix)
}

// groupName emits only one name source. Browsers give aria-labelledby
// precedence over aria-label, which would mask a caller's explicit name.
func (c Common) groupName(ctx context.Context, labelID string, label Text) h.Item {
	if c.AriaLabel.Zero() {
		return h.Aria("labelledby", labelID)
	}
	custom, visible := c.AriaLabel.Getter(ctx), label.Getter(ctx)
	return h.BindAttr("aria-label", func(t *rx.Track) string {
		if name := custom(t); strings.TrimSpace(name) != "" {
			return name
		}
		return visible(t)
	})
}

func descID(id string) string { return id + "-desc" }
func errID(id string) string  { return id + "-err" }

func describedBy(id string, c Common, hasErr bool, extra ...string) h.Item {
	var ids []string
	if !c.Description.Zero() {
		ids = append(ids, descID(id))
	}
	if hasErr {
		ids = append(ids, errID(id))
	}
	ids = append(ids, extra...)
	if len(ids) == 0 {
		return h.Fragment()
	}
	return h.Aria("describedby", strings.Join(ids, " "))
}

func descNode(ctx context.Context, id string, c Common) h.Node {
	if c.Description.Zero() {
		return h.Fragment()
	}
	return h.P(cHint.Sheet(), h.ID(descID(id)), c.Description.Node(ctx))
}

// Description renders text that only assistive technology reads, under id, and
// returns the aria-describedby attribute that points an element at it. Put the
// attribute on the described element and the node beside that element, not
// inside it: text inside a link or button becomes part of its name.
func Description(ctx context.Context, id string, text Text) (h.Node, h.Item) {
	return h.Span(ds.SrOnly, h.ID(id), text.Node(ctx)), h.Aria("describedby", id)
}

// errorRegion is a polite live region that shows the error text while invalid.
func errorRegion(ctx context.Context, id string, invalid rx.Getter[bool], msg Text, common Common) h.Node {
	if invalid == nil || msg.Zero() {
		return h.Fragment()
	}
	// Keep the describedby target mounted before the first validation error.
	return h.Div(h.ID(errID(id)), h.Aria("live", "polite"), feedback.Enter(common, invalid, "fade"), h.If(invalid, func(context.Context) h.Node {
		return h.P(cError.Sheet(), msg.Node(ctx))
	}))
}

func boolStr(get func(t *rx.Track) bool) func(t *rx.Track) string {
	return func(t *rx.Track) string { return cbState(get(t)) }
}

// Themed wraps a control in a stage that re-scopes the colour tokens when the
// control has its own Mode. The stage sets data-theme, so every token inside it
// resolves in that mode, and gives the control its own backdrop so the mode is
// visible. block controls fill the container width.
func (c Common) Themed(n h.Node, block bool) h.Node {
	if c.Mode == nil {
		return n
	}
	stage := stageInline.Sheet()
	if block {
		stage = stageBlock.Sheet()
	}
	return h.Div(stage, h.BindAttr("data-theme", c.Mode), n)
}

// slot runs a content builder, which may be nil.
func slot(ctx context.Context, body func(context.Context) h.Node) h.Node {
	if body == nil {
		return h.Fragment()
	}
	return body(ctx)
}
