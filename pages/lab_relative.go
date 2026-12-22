package pages

import (
	"context"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// ---- RelativeTime ------------------------------------------------------------

// relativeAges are the ages the RelativeTime lab offers, as a count of a unit.
// A negative count is in the future.
var relativeAges = map[string]struct {
	count int
	unit  time.Duration
}{
	"30 seconds": {30, time.Second}, "4 minutes": {4, time.Minute}, "3 hours": {3, time.Hour},
	"2 days": {48, time.Hour}, "3 weeks": {504, time.Hour}, "5 months": {3600, time.Hour},
	"2 years": {17520, time.Hour}, "in 3 hours": {-3, time.Hour},
}

func relativeTimeLab() *lab {
	return newLab("relativetime", "RelativeTime", []*param{
		choiceParam("at", "At", "4 minutes", false, "none", "30 seconds", "4 minutes", "3 hours", "2 days", "3 weeks", "5 months", "2 years", "in 3 hours").in("content"),
		content("nowLabel", "NowLabel", ""),
		choiceParam("wrap", "Wrap", "none", true, "none", "Updated", "Seen").in("content"),
		browser(onClick, true),
	}, func(ctx context.Context, l *lab) h.Node {
		// The moment is taken on mount: the server has no clock, so until the
		// element mounts there is no moment and nothing renders.
		anchor := rx.New(time.Time{})
		o := kit.RelativeTimeOpts{Common: l.common(), At: func(t *rx.Track) time.Time {
			age, ok := relativeAges[l.sT(t, "at")]
			now := anchor.Get(t)
			if !ok || now.IsZero() {
				return time.Time{}
			}
			return now.Add(-time.Duration(age.count) * age.unit)
		}}
		if s := l.s("nowLabel"); s != "" {
			o.NowLabel = l.text("nowLabel")
		}
		switch l.s("wrap") {
		case "Updated":
			o.Wrap = func(age string) string { return "Updated " + age }
		case "Seen":
			o.Wrap = func(age string) string { return "Seen " + age }
		}
		return h.Div(h.OnMount(func(context.Context, *h.ElRef) { anchor.Set(time.Now()) }), kit.RelativeTime(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		if l.sT(t, "at") != "none" {
			g.add("At", "at // rx.Getter[time.Time]")
		}
		if s := l.sT(t, "nowLabel"); s != "" {
			g.add("NowLabel", quote(s))
		}
		switch l.sT(t, "wrap") {
		case "Updated":
			g.add("Wrap", `func(age string) string { return "Updated " + age }`)
		case "Seen":
			g.add("Wrap", `func(age string) string { return "Seen " + age }`)
		}
		return g.render("kit.RelativeTime(ctx, kit.RelativeTimeOpts")
	})
}
