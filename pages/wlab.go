package pages

// The widget labs reuse the control lab engine. This file holds what they share:
// parameter shorthands, the generated-code writer and the registry.

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// widgetLabs is one lab for each widget, in picker order.
func widgetLabs() []*lab {
	return []*lab{
		dialogLab(), drawerLab(),
		avatarGroupLab(), conversationLab(), dashboardFlowLab(), dashboardGridLab(), expressionEditorLab(),
		FilterBarLab(), iconLab(), glyphLab(), imageGalleryLab(), lightboxLab(), matrixTableLab(),
		dataGridLab(), nodeEditorLab(), flowStepsLab(), periodPickerLab(), RecordRowLab(), recordListLab(), selectionBarLab(),
		reviewQueueLab(), changeReviewLab(), ruleBuilderLab(), statusPipelineLab(), TransferListLab(),
		TreeSelectLab(), boardLab(), uploadQueueLab(), importWizardLab(),
		repeaterLab(), editablePanelLab(), sortableListLab(), splitButtonLab(),
		tokenFieldLab(), popoverLab(), tooltipLab(), commandLab(),
		menuLab(), contextMenuLab(), menubarLab(), toolbarLab(), tabsLab(), breadcrumbsLab(), paginationLab(), stepperLab(), treeLab(),
		formLab(), fieldsLab(), calendarLab(), tagInputLab(),
		toasterLab(), spotlightLab(), alertLab(), spinnerLab(), skeletonLab(), emptyStateLab(), badgeLab(), avatarLab(),
		tableLab(), statLab(), descriptionsLab(), timelineLab(),
		panelLab(), splitPaneLab(), accordionLab(),
		dataTableLab(), listLab(), showMoreLab(), virtualListLab(), cardLab(), featureGridLab(), calloutLab(), bannerLab(), statGridLab(), indexListLab(), carouselLab(), hoverCardLab(),
		fileDropLab(), dateRangeLab(), modeToggleLab(), copyFieldLab(), codeBlockLab(), videoLab(), embedLab(),
		navBarLab(), languageSwitchLab(), skipLinkLab(), backToTopLab(), sectionNavLab(), navRailLab(), bottomBarLab(), footerLab(), appShellLab(), heroLab(), pageHeaderLab(), specSectionLab(), containerLab(), stackLab(), gridLab(), dividerLab(),
	}
}

func widgetLab(category, id, name string, specific []*param, preview func(context.Context, *lab) h.Node, code func(*rx.Track, *lab) string) *lab {
	// A widget may opt into a smaller selection of native events.
	hasBrowserEvents := false
	for _, p := range specific {
		if p.group == "rawevents" {
			hasBrowserEvents = true
			break
		}
	}
	if !hasBrowserEvents {
		specific = events(specific)
	}
	l := newLab(id, name, specific, preview, code)
	l.category = category
	return l
}

// demo is the Common of the previewed widget. Its ID differs from the lab's own,
// so a widget's inner IDs never collide with those of the parameter inputs.
func demo(l *lab) kit.Common { return withID(l.common(), "demo-"+l.id) }

var wideStyle = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("align-self: stretch; min-width: 0")) }}

// wide gives a block widget the whole width of the stage.
func wide(items ...h.Item) h.Node { return h.Div(append([]h.Item{wideStyle.Sheet()}, items...)...) }

// para is a body of plain text for surfaces that need one.
func para(text kit.Text) func(context.Context) h.Node {
	return func(ctx context.Context) h.Node { return h.P(ds.Soft, flush.Sheet(), text.Node(ctx)) }
}

// num reads a numeric choice.
func (l *lab) num(key string) int {
	n, _ := strconv.Atoi(l.s(key))
	return n
}

// ---- parameters --------------------------------------------------------------

func content(key, label, def string) *param { return textParam(key, label, def, true).in("content") }

func toggle(key, label string, def bool) *param {
	return flagParam(key, label, def, true).in("appearance")
}

func choose(key, label, def string, values ...string) *param {
	return choiceParam(key, label, def, true, values...).in("appearance")
}

// enum maps a lab's visible default choice to the option's Go zero value.
// This keeps the live preview consistent with snippets that omit the field.
func (l *lab) enum(key, zero string) string {
	value := l.s(key)
	if value == zero {
		return ""
	}
	return value
}

func gapFromLab(value string) widgets.Gap {
	if value == "md" {
		return widgets.GapMD
	}
	return widgets.Gap(value)
}

// events adds a callback switch for each name, then the focus and key listeners.
func events(params []*param, names ...string) []*param {
	for _, n := range names {
		params = append(params, callback(lowerFirst(n), n))
	}
	return append(params, browser(onFocus, false), browser(onKey, false), browser(onClick, false), browser(onPointer, false))
}

var placements = map[string]a11y.Placement{
	"bottom-start": a11y.BottomStart, "bottom": a11y.Bottom, "bottom-end": a11y.BottomEnd,
	"top-start": a11y.TopStart, "top": a11y.Top, "top-end": a11y.TopEnd, "right": a11y.Right, "left": a11y.Left,
}

var placementCode = map[string]string{
	"bottom": "a11y.Bottom", "bottom-end": "a11y.BottomEnd", "top-start": "a11y.TopStart", "top": "a11y.Top",
	"top-end": "a11y.TopEnd", "right": "a11y.Right", "left": "a11y.Left",
}

func placementParam(def string) *param {
	return choose("placement", "Placement", def, "bottom-start", "bottom", "bottom-end", "top-start", "top", "top-end", "right", "left")
}

var variants = map[string]kit.Variant{"primary": kit.Primary, "secondary": kit.Secondary, "ghost": kit.Ghost, "danger": kit.Danger}

var variantCode = map[string]string{"secondary": "kit.Secondary", "ghost": "kit.Ghost", "danger": "kit.Danger"}

func variantParam(def string) *param {
	return choose("variant", "Variant", def, "primary", "secondary", "ghost", "danger")
}

var tones = map[string]widgets.Tone{"neutral": widgets.ToneNeutral, "info": widgets.ToneInfo, "success": widgets.ToneSuccess, "warning": widgets.ToneWarning, "danger": widgets.ToneDanger}

var toneCode = map[string]string{"info": "widgets.ToneInfo", "success": "widgets.ToneSuccess", "warning": "widgets.ToneWarning", "danger": "widgets.ToneDanger"}

func toneParam(def string) *param {
	return choose("tone", "Tone", def, "neutral", "info", "success", "warning", "danger")
}

// ---- generated code ----------------------------------------------------------

// source writes one struct literal from the lab's parameters. A field is left
// out while its parameter holds the zero value.
type source struct {
	literal
	t *rx.Track
	l *lab
}

// sourceFor starts a literal with the shared options.
func sourceFor(t *rx.Track, l *lab) *source {
	g := &source{t: t, l: l}
	g.add("Common", l.commonCode(t))
	return g
}

func (g *source) has(key string) bool   { return g.l.bT(g.t, key) }
func (g *source) val(key string) string { return g.l.sT(g.t, key) }

// str writes a kit.Text field.
func (g *source) str(key, field string) {
	if v := g.val(key); v != "" {
		g.add(field, quote(v))
	}
}

// plain writes a string field.
func (g *source) plain(key, field string) {
	if v := g.val(key); v != "" {
		g.add(field, strconv.Quote(v))
	}
}

// yes writes a bool field.
func (g *source) yes(key, field string) {
	if g.has(key) {
		g.add(field, "true")
	}
}

// from writes the field that the chosen value maps to.
func (g *source) from(key, field string, table map[string]string) {
	if v := table[g.val(key)]; v != "" {
		g.add(field, v)
	}
}

// number writes a number that differs from the widget's own default.
func (g *source) number(key, field, def string) {
	if v := g.val(key); v != def && v != "" {
		if _, err := strconv.Atoi(v); err == nil {
			g.add(field, v)
		}
	}
}

// on writes a callback when its switch is on.
func (g *source) on(field, signature string) {
	g.l.addCallback(g.t, &g.literal, lowerFirst(field), field, signature)
}

// call renders the whole expression, for example widgets.Alert(ctx, widgets.AlertOpts{…}).
func (g *source) call(widget, opts string) string {
	return g.render("widgets." + widget + "(ctx, widgets." + opts)
}

// surface nests the fields under an embedded SurfaceOpts.
func (g *source) surface(widget, opts string, own ...string) string {
	inner := "\tSurfaceOpts: widgets.SurfaceOpts{\n"
	for _, line := range g.lines {
		inner += "\t" + strings.ReplaceAll(line, "\n", "\n\t") + "\n"
	}
	outer := &literal{lines: []string{inner + "\t},"}}
	for i := 0; i+1 < len(own); i += 2 {
		outer.add(own[i], own[i+1])
	}
	return outer.render("widgets." + widget + "(ctx, widgets." + opts)
}
