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
)

// The theme lab tunes a ds.Config live. The page takes the configured token
// values as custom properties on its <main>, so every control on it is drawn
// with the configuration while the top bar keeps the site's own.
var (
	themeForm = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-2xs)"))
	}}
	themeLabel = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin-top: var(--fw-space-xs); font-size: var(--fw-text-sm); font-weight: var(--fw-weight-semibold); color: var(--fw-fg-soft)"))
	}}
	themeCodeHd = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; align-items: center; justify-content: space-between; gap: var(--fw-space-sm)"))
	}}
	themeCodeT = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-size: var(--fw-text-md); font-weight: var(--fw-weight-semibold); color: var(--fw-fg-soft)"))
	}}
)

// themeLab holds the choices of the theme lab.
type themeLab struct {
	accent, signal, corners, density, fonts *rx.Signal[string]
}

var (
	cornerIDs  = []string{"square", "soft", "round"}
	densityIDs = []string{"compact", "standard", "comfortable", "touch"}
	fontIDs    = []string{"barlow", "system"}
)

func newThemeLab() *themeLab {
	return &themeLab{accent: rx.New(ds.Accents[0].ID), signal: rx.New(ds.Signals[0].ID), corners: rx.New(cornerIDs[0]), density: rx.New(densityIDs[1]), fonts: rx.New(fontIDs[0])}
}

// config is the ds.Config the choices make.
func (l *themeLab) config(t *rx.Track) ds.Config {
	var c ds.Config
	c.Accent = chosen(ds.Accents, l.accent.Get(t))
	c.Signal = chosen(ds.Signals, l.signal.Get(t))
	switch l.corners.Get(t) {
	case "soft":
		c.Corners = ds.CornersSoft
	case "round":
		c.Corners = ds.CornersRound
	}
	switch l.density.Get(t) {
	case "compact":
		c.Density = ds.DensityCompact
	case "comfortable":
		c.Density = ds.DensityComfortable
	case "touch":
		c.Density = ds.DensityTouch
	}
	if l.fonts.Get(t) == "system" {
		c.Fonts = ds.SystemFonts
	}
	return c
}

// props binds every token a configuration can change, and every token built
// from other tokens, to its configured value in the current colour mode. The
// built ones are bound too because a var() resolves where it is declared: left
// at the root, --fw-pad-control-md would keep the root's padding.
func (l *themeLab) props(mode rx.Getter[string]) []h.Item {
	names := ds.Configurable()
	for _, t := range ds.Derived() {
		names = append(names, t.Name)
	}
	items := make([]h.Item, 0, len(names))
	for _, name := range names {
		items = append(items, css.BindProp(name, func(t *rx.Track) string { return l.config(t).ValueIn(name, mode(t)) }))
	}
	return items
}

// form is the theme lab's controls and the Go code of the configuration.
func (l *themeLab) form(ctx context.Context, copy copyCode) h.Node {
	row := func(id, label string, sig *rx.Signal[string], ids []string) []h.Item {
		opts := make([]kit.Option, len(ids))
		for i, v := range ids {
			opts[i] = kit.Option{Value: v, Label: kit.Msg("theme." + id + "." + v)}
		}
		return []h.Item{
			h.Span(themeLabel.Sheet(), h.ID("theme-"+id+"-label"), kit.Msg(label).Node(ctx)),
			kit.Segmented(ctx, kit.SegmentedOpts{Common: kit.Common{ID: "theme-" + id}, Label: kit.Msg(label), Value: sig, Options: opts, Wrap: true}),
		}
	}
	form := []h.Item{themeForm.Sheet()}
	form = append(form, row("accent", "theme.accent", l.accent, presetIDs(ds.Accents))...)
	form = append(form, row("signal", "theme.signal", l.signal, presetIDs(ds.Signals))...)
	form = append(form, row("corners", "theme.corners", l.corners, cornerIDs)...)
	form = append(form, row("density", "theme.density", l.density, densityIDs)...)
	form = append(form, row("type", "theme.type", l.fonts, fontIDs)...)
	code := func(t *rx.Track) string { return l.code(t) }
	return h.Div(ds.ColStack,
		h.Div(form...),
		h.Div(ds.ColTight,
			h.Div(themeCodeHd.Sheet(),
				h.H3(themeCodeT.Sheet(), kit.Msg("lab.code").Node(ctx)),
				h.Div(ds.RowWrap,
					kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "theme-reset", Size: kit.SizeSm}, Variant: kit.Ghost, Label: kit.Msg("theme.reset"),
						OnClick: func() {
							fresh := newThemeLab()
							l.accent.Set(fresh.accent.Peek())
							l.signal.Set(fresh.signal.Peek())
							l.corners.Set(fresh.corners.Peek())
							l.density.Set(fresh.density.Peek())
							l.fonts.Set(fresh.fonts.Peek())
						}}),
					kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "theme-copy", Size: kit.SizeSm}, Variant: kit.Secondary, Label: kit.Msg("lab.copy"),
						OnClick: func() { copy(l.code(rx.Untracked()), nil) }}))),
			h.Pre(labCode.Sheet(), h.TabIndex(0), h.Code(h.Text(code)))))
}

// code is the Go that sets up the chosen theme.
func (l *themeLab) code(t *rx.Track) string {
	var fields []string
	if i := presetIndex(ds.Accents, l.accent.Get(t)); i > 0 {
		fields = append(fields, "Accent:  ds.Accents["+strconv.Itoa(i)+"].Colour, // "+ds.Accents[i].ID)
	}
	if i := presetIndex(ds.Signals, l.signal.Get(t)); i > 0 {
		fields = append(fields, "Signal:  ds.Signals["+strconv.Itoa(i)+"].Colour, // "+ds.Signals[i].ID)
	}
	switch l.corners.Get(t) {
	case "soft":
		fields = append(fields, "Corners: ds.CornersSoft,")
	case "round":
		fields = append(fields, "Corners: ds.CornersRound,")
	}
	switch l.density.Get(t) {
	case "compact":
		fields = append(fields, "Density: ds.DensityCompact,")
	case "comfortable":
		fields = append(fields, "Density: ds.DensityComfortable,")
	case "touch":
		fields = append(fields, "Density: ds.DensityTouch,")
	}
	if l.fonts.Get(t) == "system" {
		fields = append(fields, "Fonts:   ds.SystemFonts,")
	}
	if len(fields) == 0 {
		return "// The stock design.\napp.WithGlobalCSS(ds.Config{}.Globals()...)"
	}
	return "app.WithGlobalCSS(ds.Config{\n\t" + strings.Join(fields, "\n\t") + "\n}.Globals()...)"
}

// presetIndex is the index of the preset with that id, or -1.
func presetIndex(ps []ds.Preset, id string) int {
	for i, p := range ps {
		if p.ID == id {
			return i
		}
	}
	return -1
}

// chosen is the colour of the preset with that id; the stock first preset and
// an unknown id give the zero Pair, which keeps the stock colour.
func chosen(ps []ds.Preset, id string) ds.Pair {
	if i := presetIndex(ps, id); i > 0 {
		return ps[i].Colour
	}
	return ds.Pair{}
}

func presetIDs(ps []ds.Preset) []string {
	ids := make([]string, len(ps))
	for i, p := range ps {
		ids[i] = p.ID
	}
	return ids
}
