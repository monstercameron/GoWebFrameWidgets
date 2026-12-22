package widgets

import (
	"context"
	"slices"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/observers"
	"github.com/monstercameron/GoWebFrameWerks/web/storage"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// DefaultModeKey is where ModeToggle remembers the visitor's choice.
const DefaultModeKey = "gwfw.mode"

// ModeToggleOpts parameterises NewModeToggle.
type ModeToggleOpts struct {
	kit.Common
	Modes       []string // the modes it cycles through, from "light", "dark" and "contrast"; all three when empty
	StorageKey  string   // where the choice is kept; DefaultModeKey when unset
	Segmented   bool     // every mode as a button of its own instead of one button that cycles
	IconOnly    bool     // the button shows only its icon
	Bar         bool     // the quiet outlined button of a top bar, with a drawn half-disc for its icon
	ShowSystem  bool     // include the automatic system preference
	SystemLabel kit.Text
	// OnChange fires when the visitor chooses a mode, with the new mode, or empty
	// for the system's. It does not fire for the stored choice read at hydration
	// (use OnLoad for that), nor when the stored choice changes in another tab.
	OnChange func(mode string)
	// OnLoad fires once in the browser after hydration with the stored choice, or
	// empty while following the system. The server never calls it. Use it to act
	// on the preference the visitor left, such as mirroring it into a cookie.
	OnLoad func(mode string)
}

// ModeToggle is the colour mode switch. It follows the system until the visitor
// chooses, keeps the choice in local storage and exposes the mode in effect for
// the data-theme attribute of the page.
type ModeToggle struct {
	o      ModeToggleOpts
	modes  []string
	chosen *storage.StoredSignal[string]
	dark   rx.Getter[bool]
	more   rx.Getter[bool]
}

// NewModeToggle makes the switch and starts watching the system setting.
func NewModeToggle(ctx context.Context, o ModeToggleOpts) *ModeToggle {
	modes := o.Modes
	if len(modes) == 0 {
		for _, m := range ds.Modes {
			modes = append(modes, m.ID)
		}
	}
	key := o.StorageKey
	if key == "" {
		key = DefaultModeKey
	}
	if ds.Dev {
		var p []string
		for _, m := range modes {
			p = append(p, unknownValue("Modes entry", m, "light", "dark", "contrast")...)
		}
		if len(o.Modes) == 1 {
			p = append(p, "Modes has one entry, so there is nothing to switch to")
		}
		warn("ModeToggle", o.Common, p)
	}
	m := &ModeToggle{o: o, modes: modes, chosen: storage.LocalSignal(ctx, key, ""),
		dark: observers.MatchMedia(ctx, "(prefers-color-scheme: dark)"), more: observers.MatchMedia(ctx, "(prefers-contrast: more)")}
	if o.OnLoad != nil {
		// Effect runs after mount and never on the server, and the stored choice
		// is already read by then, so OnLoad sees the visitor's real preference.
		rx.Effect(ctx, func(context.Context, *rx.Track) { o.OnLoad(m.chosen.Peek()) })
	}
	return m
}

// Mode is the mode in effect: the visitor's choice, or the system's until they
// choose. The server cannot read either, so it renders "light" and hydration
// applies the real one. Bind it to data-theme.
func (m *ModeToggle) Mode() rx.Getter[string] {
	return func(t *rx.Track) string {
		if v := m.chosen.Get(t); slices.Contains(m.modes, v) {
			return v
		}
		switch {
		case m.more(t) && slices.Contains(m.modes, "contrast"):
			return "contrast"
		case m.dark(t) && slices.Contains(m.modes, "dark"):
			return "dark"
		}
		return m.modes[0]
	}
}

// Preference reports the explicit stored mode, or an empty string while following the system.
func (m *ModeToggle) Preference() rx.Getter[string] { return m.chosen.Get }

// Set chooses a mode, or an empty string to follow the system again.
func (m *ModeToggle) Set(mode string) {
	if mode != "" && !slices.Contains(m.modes, mode) {
		return
	}
	if m.chosen.Peek() == mode {
		return
	}
	m.chosen.Set(mode)
	if m.o.OnChange != nil {
		m.o.OnChange(mode)
	}
}

// Next chooses the mode after the current one, around.
func (m *ModeToggle) Next() { m.Set(m.after(m.Mode()(rx.Untracked()))) }

// after is the mode that follows cur in the list.
func (m *ModeToggle) after(cur string) string {
	choices := m.choices()
	i := slices.Index(choices, cur)
	return choices[(i+1+len(choices))%len(choices)]
}

func (m *ModeToggle) choices() []string {
	if !m.o.ShowSystem {
		return m.modes
	}
	return append(append([]string(nil), m.modes...), "")
}

var modeBar = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: inline-flex; align-items: center; gap: var(--fw-space-icon); height: var(--fw-size-bar-button); padding: var(--fw-pad-bar-button); font-family: var(--fw-font-body); font-size: var(--fw-text-md); font-weight: var(--fw-weight-medium); line-height: inherit; background: transparent; color: var(--fw-fg-soft); border: var(--fw-line-subtle); border-radius: var(--fw-radius-sm); cursor: pointer"),
		motion(css.Transition("var(--fw-transition-control)"), css.Active(css.Transform("scale(var(--fw-scale-press))"))),
		css.Disabled(css.Decls(disabledLook+"; transform: none")),
		pointerHover(css.Decls("border-color: var(--fw-border-strong); color: var(--fw-fg)")), ds.FocusRing)
}}

// modeIcon is the half-filled disc of the bar button.
func modeIcon() h.Node {
	at := func(k, v string) h.Item { return h.Attr(k, v) }
	return h.Svg(at("viewBox", "0 0 16 16"), at("width", "var(--fw-control-icon-sm)"), at("height", "var(--fw-control-icon-sm)"), h.Aria("hidden", "true"),
		h.Circle(at("cx", "8"), at("cy", "8"), at("r", "6.5"), at("fill", "none"), at("stroke", "currentColor"), at("stroke-width", "1.5")),
		h.Path(at("d", "M8 1.5a6.5 6.5 0 0 1 0 13z"), at("fill", "currentColor")))
}

// modeRoot paints the page: the surface and text of the mode in effect, the
// colour scheme for native parts, and the body font, all from tokens.
var modeRoot = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("min-block-size: var(--fw-size-viewport); background: var(--fw-bg); color: var(--fw-fg); color-scheme: var(--fw-color-scheme); font-family: var(--fw-font-body)"))
}}

var modeGroup = ds.Lazy{Build: func() css.Sheet {
	return kit.SizedSheet(css.Decls("display: inline-flex; align-items: center; gap: var(--fw-space-xs); max-width: 100%; font-size: var(--c-text); color: var(--fw-fg)"))
}}

// Node renders the switch.
func (m *ModeToggle) Node(ctx context.Context) h.Node {
	o := m.o
	id := o.ElementID(ctx, "mode")
	name := func(mode string) kit.Text { return kit.Msg("wg.mode." + mode) }
	modeName := func(mode string) kit.Text {
		if mode == "" {
			if !o.SystemLabel.Zero() {
				return o.SystemLabel
			}
			return kit.Msg("wg.mode.system")
		}
		return name(mode)
	}
	if o.Segmented {
		choices := m.choices()
		opts := make([]kit.Option, len(choices))
		for i, mode := range choices {
			opts[i] = kit.Option{Value: mode, Label: modeName(mode)}
		}
		selected := m.Mode()
		if o.ShowSystem {
			selected = m.Preference()
		}
		current := rx.New(selected(rx.Untracked()))
		rx.WatchSync(ctx, func(t *rx.Track) { current.Set(selected(t)) })
		label := kit.Msg("wg.mode.label")
		if !o.AriaLabel.Zero() {
			label = o.AriaLabel
		}
		attrs := append([]h.Item{feedback.Change(o.Common, m.Mode(), "fade")}, o.Attrs...)
		return o.Themed(kit.Segmented(ctx, kit.SegmentedOpts{Common: kit.Common{ID: id, Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, Description: o.Description, Motion: o.Motion, Attrs: attrs},
			Label: label, Value: current, Options: opts, OnChange: m.Set}), false)
	}
	locale := i18n.Locale(ctx)
	// The names are looked up inside the getters so they follow the language.
	switchTo := func(t *rx.Track) string {
		locale(t)
		return kit.Msg("wg.mode.switch", i18n.Str("mode", modeName(m.after(m.Mode()(t))).Resolve(ctx))).Resolve(ctx)
	}
	next := func(t *rx.Track) string {
		locale(t)
		mode := m.after(m.Mode()(t))
		return modeName(mode).Resolve(ctx)
	}
	label := kit.Fn(next)
	if o.IconOnly {
		label = kit.Fn(switchTo)
	}
	attrs := append([]h.Item{feedback.Change(o.Common, m.Mode(), "fade"), h.TestID("mode-toggle"), h.BindAttr("data-mode", m.Mode())}, o.Attrs...)
	if o.Bar {
		barItems := []h.Item{modeBar.Sheet(), h.ID(id), h.Type("button"), h.DisabledIf(o.Disabled), kit.Fn(switchTo).Attr(ctx, "aria-label"), h.Click(func() {
			if !o.IsDisabled(rx.Untracked()) {
				m.Next()
			}
		}), modeIcon()}
		if !o.IconOnly {
			barItems = append(barItems, h.Span(h.Text(next)))
		}
		bar := append(barItems, attrs...)
		return o.Themed(h.Span(modeGroup.Sheet(), h.Button(bar...)), false)
	}
	button := kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id, Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, AriaLabel: kit.Fn(switchTo), Description: o.Description, Motion: o.Motion, Attrs: attrs},
		Label: label, Icon: "◐", IconOnly: o.IconOnly, Variant: kit.Secondary, OnClick: m.Next})
	return o.Themed(h.Span(modeGroup.Sheet(), button), false)
}

// Root is the page for this switch: a div whose data-theme follows Mode, so
// the tokens of the mode in effect colour everything inside it. Put the whole
// page in it; outside it the switch changes its own label and nothing else.
func (m *ModeToggle) Root(items ...h.Item) h.Node {
	return h.Div(append([]h.Item{modeRoot.Sheet(), h.BindAttr("data-theme", m.Mode())}, items...)...)
}
