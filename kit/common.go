package kit

import (
	"context"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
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
)

// Common holds the parameters every control shares.
type Common struct {
	ID          string
	Size        Size
	SizeFn      rx.Getter[string] // reactive size, overrides Size
	Disabled    rx.Getter[bool]   // nil means enabled
	Description Text              // visible helper text, wired via aria-describedby
	AriaLabel   Text              // accessible name when it differs from the visible label
	Mode        rx.Getter[string] // per-control colour mode: light, dark or contrast; empty inherits
	Attrs       []h.Item          // escape hatch for extra attributes
}

func (c Common) sizeItem() h.Item {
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

func slug(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

func (c Common) id(prefix string, label Text) string {
	if c.ID != "" {
		return c.ID
	}
	base := label.key
	if base == "" {
		base = label.lit
	}
	return prefix + "-" + slug(base)
}

func descID(id string) string { return id + "-desc" }
func errID(id string) string  { return id + "-err" }

func describedBy(id string, c Common, hasErr bool) h.Item {
	var ids []string
	if !c.Description.Zero() {
		ids = append(ids, descID(id))
	}
	if hasErr {
		ids = append(ids, errID(id))
	}
	if len(ids) == 0 {
		return h.Fragment()
	}
	return h.Aria("describedby", strings.Join(ids, " "))
}

func descNode(ctx context.Context, id string, c Common) h.Node {
	if c.Description.Zero() {
		return h.Fragment()
	}
	return h.P(cHint, h.ID(descID(id)), c.Description.Node(ctx))
}

// errorRegion is a polite live region that shows the error text while invalid.
func errorRegion(ctx context.Context, id string, invalid rx.Getter[bool], msg Text) h.Node {
	if invalid == nil || msg.Zero() {
		return h.Fragment()
	}
	return h.Div(h.Aria("live", "polite"), h.If(invalid, func(context.Context) h.Node {
		return h.P(cError, h.ID(errID(id)), msg.Node(ctx))
	}))
}

func boolStr(get func(t *rx.Track) bool) func(t *rx.Track) string {
	return func(t *rx.Track) string { return cbState(get(t)) }
}

// themed wraps a control in a stage that re-scopes the colour tokens when the
// control has its own Mode. The stage sets data-theme, so every token inside it
// resolves in that mode, and gives the control its own backdrop so the mode is
// visible. block controls fill the container width.
func (c Common) themed(n h.Node, block bool) h.Node {
	if c.Mode == nil {
		return n
	}
	stage := stageInline
	if block {
		stage = stageBlock
	}
	return h.Div(stage, h.BindAttr("data-theme", c.Mode), n)
}
