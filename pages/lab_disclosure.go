package pages

import (
	"context"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// flush drops a paragraph's own margins: the disclosure body already pads it.
var flush = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("margin: 0")) }}

// disclosureLab shows the browser's details and summary. With a group name two
// disclosures are rendered so the one-at-a-time behaviour is visible.
func disclosureLab() *lab {
	return newLab("disclosure", "Disclosure", []*param{
		textParam("summary", "Summary", "Calibration notes", false).in("content"),
		textParam("body", "Body", "Zero the dial against the reference block before every session.", false).in("content"),
		flagParam("open", "Open", false, true).in("states"),
		choiceParam("mount", "Mount", "eager", true, "eager", "lazy-once", "dispose-on-close").in("behaviour"),
		choiceParam("indicator", "Indicator", "start", true, "start", "end").in("appearance"),
		flagParam("quiet", "Quiet", false, true).in("appearance"),
		textParam("group", "Group", "", true).in("behaviour"),
		callback("onToggle", "OnToggle"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		mount := kit.DisclosureEager
		switch l.s("mount") {
		case "lazy-once":
			mount = kit.DisclosureLazyOnce
		case "dispose-on-close":
			mount = kit.DisclosureDisposeOnClose
		}
		indicator := kit.DisclosureIndicatorStart
		if l.s("indicator") == "end" {
			indicator = kit.DisclosureIndicatorEnd
		}
		o := kit.DisclosureOpts{Common: withID(l.common(), "lab-disclosure"), Summary: l.text("summary"), Open: l.b("open"), Mount: mount, Indicator: indicator, Group: l.s("group"), Quiet: l.b("quiet"),
			Body: func(context.Context) h.Node { return h.P(ds.Soft, flush.Sheet(), h.Text(l.sFn("body"))) }}
		if l.b("onToggle") {
			o.OnToggle = l.logBool("OnToggle")
		}
		first := kit.Disclosure(ctx, o)
		if l.s("group") == "" {
			return first
		}
		other := kit.DisclosureOpts{Common: withID(l.common(), "lab-disclosure-2"), Summary: kit.Lit("Storage"), Group: l.s("group"),
			Body: func(context.Context) h.Node {
				return h.P(ds.Soft, flush.Sheet(), h.T("Retract the plunger and store the indicator face up."))
			}}
		if l.b("onToggle") {
			other.OnToggle = l.logBool("Storage OnToggle")
		}
		second := kit.Disclosure(ctx, other)
		return h.Div(ds.ColTight, first, second)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Summary", quote(l.sT(t, "summary")))
		if l.bT(t, "open") {
			g.add("Open", "true")
		}
		if m := l.sT(t, "mount"); m == "lazy-once" {
			g.add("Mount", "kit.DisclosureLazyOnce")
		} else if m == "dispose-on-close" {
			g.add("Mount", "kit.DisclosureDisposeOnClose")
		}
		if l.sT(t, "indicator") == "end" {
			g.add("Indicator", "kit.DisclosureIndicatorEnd")
		}
		if l.bT(t, "quiet") {
			g.add("Quiet", "true")
		}
		if s := l.sT(t, "group"); s != "" {
			g.add("Group", strconv.Quote(s))
		}
		g.add("Body", "func(ctx context.Context) h.Node { return h.P(h.T("+strconv.Quote(l.sT(t, "body"))+")) }")
		l.addCallback(t, g, "onToggle", "OnToggle", "func(open bool) { /* shown or hidden */ }")
		return g.render("kit.Disclosure(ctx, kit.DisclosureOpts")
	})
}

func withID(c kit.Common, id string) kit.Common {
	c.ID = id
	return c
}
