package pages

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// A lab is one control as a form: the rendered control on the left, the
// parameters that configure it on the right, and the generated Go code below
// with a copy button. Parameter names are API field names, so they stay in
// English; the lab's own chrome is translated.

type paramKind int

const (
	pText paramKind = iota
	pFlag
	pChoice
)

// param is one adjustable control parameter.
type param struct {
	key, label string
	kind       paramKind
	opts       []kit.Option // pChoice
	remount    bool         // changing it rebuilds the preview (structural options)
	str        *rx.Signal[string]
	on         *rx.Signal[bool]
	group      string // form section: content, appearance, motion, states, behaviour, events, common
}

// in places the parameter in a form section.
func (p *param) in(group string) *param {
	p.group = group
	return p
}

func textParam(key, label, def string, remount bool) *param {
	return &param{key: key, label: label, kind: pText, remount: remount, str: rx.New(def)}
}

func flagParam(key, label string, def, remount bool) *param {
	return &param{key: key, label: label, kind: pFlag, remount: remount, on: rx.New(def)}
}

func choiceParam(key, label, def string, remount bool, values ...string) *param {
	p := &param{key: key, label: label, kind: pChoice, remount: remount, str: rx.New(def)}
	for _, v := range values {
		label := kit.Lit(v)
		if v == "" {
			label = kit.Msg("lab.col.default")
		}
		p.opts = append(p.opts, kit.Option{Value: v, Label: label})
	}
	return p
}

// lab is one control's form.
type lab struct {
	id, name string
	category string // widget labs only
	params   []*param
	byKey    map[string]*param
	preview  func(ctx context.Context, l *lab) h.Node
	code     func(t *rx.Track, l *lab) string

	replay *rx.Signal[int]
	log    *rx.Signal[string] // event log, newest first
	seq    int
}

// logf records an event in the log shown beside the preview.
func (l *lab) logf(event string) {
	l.seq++
	entry := strconv.Itoa(l.seq) + "  " + event
	l.log.Update(func(s string) string {
		lines := []string{entry}
		if s != "" {
			lines = append(lines, strings.Split(s, "\n")...)
		}
		if len(lines) > 12 {
			lines = lines[:12]
		}
		return strings.Join(lines, "\n")
	})
}

// standardParams are shared by every control.
func standardParams() []*param {
	return []*param{
		choiceParam("size", "Size", "md", false, "sm", "md", "lg").in("common"),
		choiceParam("mode", "Mode", "inherit", false, "inherit", "light", "dark", "contrast").in("common"),
		flagParam("disabled", "Disabled", false, false).in("common"),
		choiceParam("motion", "Motion.Preset", "", true, "", "none", "fade", "scale", "settle", "rise", "drop", "left", "right").in("common"),
		choiceParam("motionSpeed", "Motion.Speed", "", true, "", "fast", "slow").in("common"),
		choiceParam("motionTrigger", "Motion.Trigger", "", true, "", "in-view").in("common"),
		flagParam("motionStagger", "Motion.Stagger", false, true).in("common"),
		flagParam("motionLift", "Motion.Lift", false, true).in("common"),
		textParam("description", "Description", "", true).in("common"),
		textParam("ariaLabel", "AriaLabel", "", true).in("common"),
	}
}

func newLab(id, name string, specific []*param, preview func(context.Context, *lab) h.Node, code func(*rx.Track, *lab) string) *lab {
	l := &lab{id: id, name: name, params: append(specific, standardParams()...), byKey: map[string]*param{}, preview: preview, code: code, log: rx.New(""), replay: rx.New(0)}
	for _, p := range l.params {
		l.byKey[p.key] = p
	}
	return l
}

// Value accessors. The plain forms read once (for options fixed at mount); the
// T forms track a signal; the Fn forms return getters for reactive fields.
func (l *lab) s(key string) string               { return l.byKey[key].str.Peek() }
func (l *lab) b(key string) bool                 { return l.byKey[key].on.Peek() }
func (l *lab) sT(t *rx.Track, key string) string { return l.byKey[key].str.Get(t) }
func (l *lab) bT(t *rx.Track, key string) bool   { return l.byKey[key].on.Get(t) }
func (l *lab) sFn(key string) rx.Getter[string] {
	return func(t *rx.Track) string { return l.sT(t, key) }
}
func (l *lab) bFn(key string) rx.Getter[bool] { return func(t *rx.Track) bool { return l.bT(t, key) } }
func (l *lab) text(key string) kit.Text       { return kit.Fn(l.sFn(key)) }

// revision changes whenever a structural parameter does, which rebuilds the
// preview. Everything else is reactive and updates in place.
func (l *lab) revision(t *rx.Track) string {
	var b strings.Builder
	for _, p := range l.params {
		if !p.remount {
			continue
		}
		b.WriteString(p.key)
		b.WriteByte('=')
		if p.kind == pFlag {
			b.WriteString(strconv.FormatBool(p.on.Get(t)))
		} else {
			b.WriteString(p.str.Get(t))
		}
		b.WriteByte(';')
	}
	return b.String()
}

// common builds the shared options from the standard parameters.
func (l *lab) common() kit.Common {
	c := kit.Common{
		ID:    "lab-" + l.id,
		Attrs: l.attrs(),
		Motion: kit.Motion{Preset: kit.MotionPreset(l.s("motion")), Speed: kit.MotionSpeed(l.s("motionSpeed")),
			Trigger: kit.MotionTrigger(l.s("motionTrigger")), Stagger: l.b("motionStagger"), Lift: l.b("motionLift"), Replay: l.replay.Get},
		SizeFn:   l.sFn("size"),
		Disabled: l.bFn("disabled"),
		Mode: func(t *rx.Track) string {
			if m := l.sT(t, "mode"); m != "inherit" {
				return m
			}
			return ""
		},
	}
	if d := l.s("description"); d != "" {
		c.Description = kit.Lit(d)
	}
	if a := l.s("ariaLabel"); a != "" {
		c.AriaLabel = kit.Lit(a)
	}
	return c
}

// ---- generated code ----------------------------------------------------------

// literal collects the fields of a generated Go struct literal.
type literal struct{ lines []string }

func (g *literal) add(name, val string) {
	// A trailing comment belongs after the comma so the snippet stays valid Go.
	// A quote after the slashes means they are part of a string, not a comment.
	if i := strings.LastIndex(val, " // "); i >= 0 && !strings.Contains(val[i:], `"`) {
		g.lines = append(g.lines, "\t"+name+": "+val[:i]+","+val[i:])
		return
	}
	g.lines = append(g.lines, "\t"+name+": "+val+",")
}

func (g *literal) render(call string) string {
	return call + "{\n" + strings.Join(g.lines, "\n") + "\n})"
}

func quote(s string) string { return "kit.Lit(" + strconv.Quote(s) + ")" }

// commonCode returns the Common field for the non-default standard parameters.
func (l *lab) commonCode(t *rx.Track) string {
	var parts []string
	parts = append(parts, "ID: "+strconv.Quote(l.id))
	switch sz := l.sT(t, "size"); sz {
	case "sm":
		parts = append(parts, "Size: kit.SizeSm")
	case "lg":
		parts = append(parts, "Size: kit.SizeLg")
	}
	if l.bT(t, "disabled") {
		parts = append(parts, "Disabled: rx.New(true).Get")
	}
	if m := l.sT(t, "mode"); m != "inherit" {
		parts = append(parts, "Mode: func(*rx.Track) string { return "+strconv.Quote(m)+" }")
	}
	var motion []string
	if preset := l.sT(t, "motion"); preset != "" {
		name := map[string]string{"none": "MotionNone", "fade": "MotionFade", "scale": "MotionScale", "settle": "MotionSettle", "rise": "MotionRise", "drop": "MotionDrop", "left": "MotionLeft", "right": "MotionRight"}[preset]
		motion = append(motion, "Preset: kit."+name)
	}
	if speed := l.sT(t, "motionSpeed"); speed != "" {
		name := map[string]string{"fast": "MotionFast", "slow": "MotionSlow"}[speed]
		motion = append(motion, "Speed: kit."+name)
	}
	if l.sT(t, "motionTrigger") == "in-view" {
		motion = append(motion, "Trigger: kit.MotionInView")
	}
	if l.bT(t, "motionStagger") {
		motion = append(motion, "Stagger: true")
	}
	if l.bT(t, "motionLift") {
		motion = append(motion, "Lift: true")
	}
	if len(motion) != 0 {
		parts = append(parts, "Motion: kit.Motion{"+strings.Join(motion, ", ")+"}")
	}
	if d := l.sT(t, "description"); d != "" {
		parts = append(parts, "Description: "+quote(d))
	}
	if a := l.sT(t, "ariaLabel"); a != "" {
		parts = append(parts, "AriaLabel: "+quote(a))
	}
	common := "kit.Common{" + strings.Join(parts, ", ")
	if attrs := l.attrsCode(t); attrs != "" {
		common += ", Attrs: []h.Item{\n" + attrs + "\t}"
	}
	return common + "}"
}

// ---- the form ----------------------------------------------------------------

var (
	// On phones the grid becomes one flex column, and the preview column dissolves
	// into it, so the preview itself can stick over all the parameters.
	labGrid = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: var(--fw-space-md); align-items: start"), css.Media(ds.BelowMD, css.Decls("display: flex; flex-direction: column; align-items: stretch")), css.Media(ds.At2XL, css.Decls("grid-template-columns: minmax(0, 2fr) minmax(0, 3fr)")))
	}}
	// The preview column sticks below the top bar (and, below LG, the pinned search) while the parameters scroll.
	// The bar wraps onto two rows below the LG breakpoint, and scrolls away on
	// short screens.
	labLeft = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm); position: sticky; top: calc(var(--fw-size-bar) + var(--fw-space-md))"),
			css.Media(ds.BelowLG, css.Decls("top: calc(var(--fw-size-bar-wrapped) + var(--fw-size-browse) + var(--fw-space-md))")),
			css.Media(ds.Short, css.Decls("top: var(--fw-space-xs)")),
			css.Media(ds.BelowMD, css.Decls("display: contents")))
	}}
	labGroup = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("grid-column: 1 / -1; margin: var(--fw-space-sm) 0 0; padding-top: var(--fw-space-sm); border-top: var(--fw-border-width) solid var(--fw-border); font-size: var(--fw-text-sm); font-weight: var(--fw-weight-semibold); color: var(--fw-muted)"))
	}}
	labLog = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; min-height: var(--fw-size-log-min); max-height: var(--fw-size-log); overflow-y: auto; padding: var(--fw-space-sm) var(--fw-space-md); font-family: var(--fw-font-code); font-size: var(--fw-text-xs); line-height: var(--fw-leading-normal); background: var(--fw-code-bg); color: var(--fw-code-fg); border-radius: var(--fw-radius-md); white-space: pre"),
			css.Media(ds.Short, css.Decls("min-height: var(--fw-control-icon); max-height: var(--fw-size-log-short)")))
	}}
	labStage = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; align-items: flex-start; justify-content: center; gap: var(--fw-space-sm); min-height: var(--fw-size-stage); padding: var(--fw-space-lg); background: var(--fw-surface-alt); border: var(--fw-border-width) solid var(--fw-border); border-radius: var(--fw-radius-md)"),
			css.Media(ds.BelowMD, css.Decls("min-height: var(--fw-size-stage-compact); padding: var(--fw-space-md)")),
			css.Media(ds.Short, css.Decls("min-height: var(--fw-size-stage-compact); padding: var(--fw-space-sm)")))
	}}
	labConfig = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm); padding: var(--fw-space-md); background: var(--fw-surface); border: var(--fw-border-width) solid var(--fw-border); border-radius: var(--fw-radius-md)"), css.Media(ds.At2XL, css.Decls("display: grid; grid-template-columns: repeat(auto-fit, minmax(var(--fw-size-col-form), 1fr)); align-items: start")))
	}}
	labHeading = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("grid-column: 1 / -1; margin: 0; font-size: var(--fw-text-md); font-weight: var(--fw-weight-semibold); color: var(--fw-fg-soft)"))
	}}
	labCode = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; padding: var(--fw-space-md); font-family: var(--fw-font-code); font-size: var(--fw-text-sm); line-height: var(--fw-leading-normal); background: var(--fw-code-bg); color: var(--fw-code-fg); border-radius: var(--fw-radius-md); overflow-x: auto; white-space: pre"))
	}}
	labHidden = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.AttrSel(`[data-hidden="true"]`, css.Decls("display: none")))
	}}

	apiWrap = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: relative; overflow-x: auto; border: var(--fw-border-width) solid var(--fw-border); border-radius: var(--fw-radius-md)"))
	}}
	apiTable = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("width: 100%; border-collapse: collapse; font-size: var(--fw-text-sm)"), css.Media(ds.BelowMD, css.Decls("display: block")))
	}}
	// On phones each row becomes a block of its own, with the column names
	// repeated inside the cells and the header row kept for screen readers only.
	apiHeadGroup = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Media(ds.BelowMD, ds.SrOnly)) }}
	apiBody      = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Media(ds.BelowMD, css.Decls("display: block"))) }}
	apiRow       = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Media(ds.BelowMD, css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-2xs); padding: var(--fw-space-sm); border-bottom: var(--fw-border-width) solid var(--fw-border)")))
	}}
	apiHead = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("text-align: start; padding: var(--fw-space-xs) var(--fw-space-sm); font-weight: var(--fw-weight-semibold); color: var(--fw-fg-soft); background: var(--fw-surface-alt); border-bottom: var(--fw-border-width) solid var(--fw-border-strong); white-space: nowrap"))
	}}
	apiCell = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("padding: var(--fw-space-xs) var(--fw-space-sm); text-align: start; vertical-align: top; border-bottom: var(--fw-border-width) solid var(--fw-border)"), css.Media(ds.BelowMD, css.Decls("display: block; padding: 0; border: none")))
	}}
	apiCode = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-family: var(--fw-font-code); font-size: var(--fw-text-xs); overflow-wrap: break-word"))
	}}
	apiName = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-family: var(--fw-font-code); font-size: var(--fw-text-xs); overflow-wrap: break-word"))
	}}
	apiLive = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("color: var(--fw-signal); text-align: center"), css.Media(ds.BelowMD, css.Decls("text-align: start")))
	}}
	apiLabel = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: none"), css.Media(ds.BelowMD, css.Decls("display: inline; margin-inline-end: var(--fw-space-xs); font-family: var(--fw-font-body); color: var(--fw-muted)")))
	}}
)

// form renders one lab: preview and configuration side by side, then the code.
func (l *lab) form(ctx context.Context, visible rx.Getter[bool], copy copyCode) h.Node {
	var fields []h.Item
	fields = append(fields, labConfig.Sheet(), h.P(labHeading.Sheet(), kit.Msg("lab.config").Node(ctx)))
	var order []string
	byGroup := map[string][]*param{}
	for _, p := range l.params {
		g := p.group
		if g == "" {
			g = "general"
		}
		if _, seen := byGroup[g]; !seen {
			order = append(order, g)
		}
		byGroup[g] = append(byGroup[g], p)
	}
	for _, g := range order {
		if len(order) > 1 || g != "general" {
			fields = append(fields, h.P(labGroup.Sheet(), kit.Msg("lab.group."+g).Node(ctx)))
		}
		for _, p := range byGroup[g] {
			fields = append(fields, paramInput(ctx, l, p))
		}
	}

	codeText := func(t *rx.Track) string { return l.code(t, l) }
	preview := h.ForSlice(func(t *rx.Track) []string { return []string{l.revision(t)} },
		func(s string) string { return s }, func(a, b string) bool { return a == b },
		func(rowCtx context.Context, _ rx.Read[string], _ rx.Read[int]) h.Node { return l.preview(rowCtx, l) })

	copied := rx.New(false)
	var cancel func()
	copyLabel, copiedLabel := i18n.BindT(ctx, "lab.copy"), i18n.BindT(ctx, "lab.copied")

	replay := h.If(func(t *rx.Track) bool {
		preset := l.sT(t, "motion")
		return preset != "" && preset != "none"
	}, func(ctx context.Context) h.Node {
		return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "replay-" + l.id, Size: kit.SizeSm}, Variant: kit.Secondary, Label: kit.Msg("lab.replayMotion"), OnClick: func() { l.replay.Update(func(n int) int { return n + 1 }) }})
	})
	left := []h.Item{labLeft.Sheet(), h.Div(labStage.Sheet(), h.Div(ds.RowBetween, h.P(labHeading.Sheet(), kit.Msg("lab.preview").Node(ctx)), replay), preview),
		h.Div(ds.ColTight,
			h.Div(ds.RowBetween, h.P(labHeading.Sheet(), kit.Msg("lab.log").Node(ctx)),
				kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "clear-" + l.id, Size: kit.SizeSm}, Variant: kit.Ghost, Label: kit.Msg("lab.clear"),
					OnClick: func() { l.log.Set("") }})),
			h.Pre(labLog.Sheet(), h.TabIndex(0), h.Aria("live", "off"), h.Text(l.log.Get)))}

	return h.Section(labHidden.Sheet(), h.BindAttr("data-hidden", func(t *rx.Track) string { return strconv.FormatBool(!visible(t)) }),
		h.Div(ds.ColStack,
			h.Div(labGrid.Sheet(),
				h.Div(left...),
				h.Div(fields...)),
			h.Div(ds.ColTight,
				h.Div(ds.RowBetween, h.P(labHeading.Sheet(), kit.Msg("lab.code").Node(ctx)),
					kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "copy-" + l.id, Size: kit.SizeSm}, Variant: kit.Secondary,
						Label: kit.Fn(func(t *rx.Track) string {
							if copied.Get(t) {
								return copiedLabel(t)
							}
							return copyLabel(t)
						}),
						OnClick: func() {
							copy(codeText(rx.Untracked()), func(ok bool) {
								copied.Set(ok)
								if cancel != nil {
									cancel()
								}
								if ok {
									cancel = rx.After(ctx, ds.Duration("--fw-delay-feedback"), func() { copied.Set(false) })
								}
							})
						}})),
				h.Pre(labCode.Sheet(), h.TabIndex(0), h.Text(codeText))),
			l.apiTable(ctx)))
}

// paramInput renders the right kind of input for a parameter, using the kit's
// own controls. Their ids start with "param-", which no control id does: a
// control derives its own ids (label, hint, count) from "lab-<id>".
func paramInput(ctx context.Context, l *lab, p *param) h.Node {
	id := "param-" + l.id + "-" + p.key
	switch p.kind {
	case pFlag:
		return kit.Switch(ctx, kit.SwitchOpts{Common: kit.Common{ID: id, Size: kit.SizeSm}, Label: kit.Lit(p.label), On: p.on})
	case pChoice:
		return h.Div(ds.ColTight, h.Span(labHeading.Sheet(), h.T(p.label)),
			kit.Segmented(ctx, kit.SegmentedOpts{Common: kit.Common{ID: id, Size: kit.SizeSm}, Label: kit.Lit(p.label), Value: p.str, Options: p.opts, Wrap: true}))
	}
	return kit.TextField(ctx, kit.TextFieldOpts{Common: kit.Common{ID: id, Size: kit.SizeSm}, Label: kit.Lit(p.label), Value: p.str})
}
