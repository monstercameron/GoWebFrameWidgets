package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"gowebframewidgets/ds"
	"gowebframewidgets/kit"
)

// disclosureLab shows the browser's details and summary. With a group name two
// disclosures are rendered so the one-at-a-time behaviour is visible.
func disclosureLab() *lab {
	return newLab("disclosure", "Disclosure", []*param{
		textParam("summary", "Summary", "Calibration notes", false).in("content"),
		textParam("body", "Body", "Zero the dial against the reference block before every session.", false).in("content"),
		flagParam("open", "Open", false, true).in("states"),
		textParam("group", "Group", "", true).in("behaviour"),
	}, func(ctx context.Context, l *lab) h.Node {
		first := kit.Disclosure(ctx, kit.DisclosureOpts{Common: withID(l.common(), "lab-disclosure"), Summary: l.text("summary"), Open: l.b("open"), Group: l.s("group"),
			Body: []h.Item{h.P(ds.Soft, h.Text(l.sFn("body")))}})
		if l.s("group") == "" {
			return first
		}
		second := kit.Disclosure(ctx, kit.DisclosureOpts{Common: withID(l.common(), "lab-disclosure-2"), Summary: kit.Lit("Storage"), Group: l.s("group"),
			Body: []h.Item{h.P(ds.Soft, h.T("Retract the plunger and store the indicator face up."))}})
		return h.Div(ds.ColTight, first, second)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Summary", quote(l.sT(t, "summary")))
		if l.bT(t, "open") {
			g.add("Open", "true")
		}
		if s := l.sT(t, "group"); s != "" {
			g.add("Group", strconv.Quote(s))
		}
		g.add("Body", "[]h.Item{h.P(h.T("+strconv.Quote(l.sT(t, "body"))+"))}")
		return g.render("kit.Disclosure(ctx, kit.DisclosureOpts")
	})
}

func withID(c kit.Common, id string) kit.Common {
	c.ID = id
	return c
}
