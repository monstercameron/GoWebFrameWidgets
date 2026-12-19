package pages

// Labs for the widgets that report what is happening.

import (
	"context"
	"strconv"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func toasterLab() *lab {
	positions := map[string]widgets.ToastPosition{"bottom-end": widgets.ToastBottomEnd, "bottom-start": widgets.ToastBottomStart, "bottom": widgets.ToastBottom,
		"top-end": widgets.ToastTopEnd, "top-start": widgets.ToastTopStart, "top": widgets.ToastTop}
	positionCode := map[string]string{"bottom-start": "widgets.ToastBottomStart", "bottom": "widgets.ToastBottom",
		"top-end": "widgets.ToastTopEnd", "top-start": "widgets.ToastTopStart", "top": "widgets.ToastTop"}
	durations := map[string]time.Duration{"short": ds.Duration("--fw-delay-feedback"), "stay": -1}
	durationCode := map[string]string{"short": `ds.Duration("--fw-delay-feedback")`, "stay": "-1"}
	params := []*param{
		content("title", "Title", "Reading saved"),
		content("message", "Message", "12.34 mm was added to the log."),
		toneParam("success"),
		choose("position", "Position", "bottom-end", "bottom-end", "bottom-start", "bottom", "top-end", "top-start", "top"),
		choose("max", "Max", "3", "1", "3", "5"),
		choose("duration", "Duration", "default", "default", "short", "stay"),
		toggle("actionLabel", "ActionLabel", true),
		flagParam("noDismiss", "NoDismiss", false, true).in("behaviour"),
		flagParam("newestFirst", "NewestFirst", false, true).in("behaviour"),
	}
	return widgetLab("feedback", "toaster", "Toaster", events(params, "OnDismiss", "OnAction"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.ToasterOpts{Common: demo(l), Position: positions[l.s("position")], Max: l.num("max"), NoDismiss: l.b("noDismiss"), NewestFirst: l.b("newestFirst")}
			if l.b("onDismiss") {
				o.OnDismiss = l.logValue("OnDismiss")
			}
			toaster := widgets.NewToaster(ctx, o)
			count := 0
			show := func() {
				count++
				toast := widgets.Toast{Title: kit.Lit(l.s("title") + " " + strconv.Itoa(count)), Message: l.text("message"), Tone: tones[l.s("tone")], Duration: durations[l.s("duration")]}
				if l.b("actionLabel") {
					toast.ActionLabel = kit.Lit("Undo")
					if l.b("onAction") {
						toast.OnAction = func() { l.logf("OnAction()") }
					}
				}
				l.logf("Show() = " + strconv.Quote(toaster.Show(toast)))
			}
			return h.Div(ds.ColTight,
				kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "demo-toaster-show", Size: demo(l).Size, SizeFn: l.sFn("size"), Disabled: l.bFn("disabled")}, Label: kit.Lit("Show toast"), OnClick: show}),
				kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "demo-toaster-clear", SizeFn: l.sFn("size")}, Variant: kit.Ghost, Label: kit.Lit("Clear all"), OnClick: toaster.Clear}),
				toaster.Node(ctx))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.from("position", "Position", positionCode)
			g.number("max", "Max", "3")
			g.yes("noDismiss", "NoDismiss")
			g.yes("newestFirst", "NewestFirst")
			g.on("OnDismiss", "func(id string) { /* the user closed it */ }")
			toast := &literal{}
			if v := g.val("title"); v != "" {
				toast.add("Title", quote(v))
			}
			if v := g.val("message"); v != "" {
				toast.add("Message", quote(v))
			}
			if v := toneCode[g.val("tone")]; v != "" {
				toast.add("Tone", v)
			}
			if v := durationCode[g.val("duration")]; v != "" {
				toast.add("Duration", v)
			}
			if g.has("actionLabel") {
				toast.add("ActionLabel", quote("Undo"))
				if g.has("onAction") {
					toast.add("OnAction", "func() { /* take it back */ }")
				}
			}
			return "toaster := " + g.render("widgets.NewToaster(ctx, widgets.ToasterOpts") + "\n\n// Once, anywhere in the page:\ntoaster.Node(ctx)\n\n// Whenever there is news:\n" + toast.render("toaster.Show(widgets.Toast")
		})
}

func alertLab() *lab {
	params := []*param{
		content("title", "Title", "Calibration due"),
		content("text", "Text", "This gauge was last checked 92 days ago."),
		toneParam("warning"),
		choose("variant", "Variant", "soft", "soft", "outline", "accent"),
		toggle("noIcon", "NoIcon", false),
		toggle("banner", "Banner", false),
		toggle("actions", "Actions", true),
		flagParam("dismissible", "Dismissible", true, true).in("behaviour"),
		flagParam("live", "Live", false, true).in("behaviour"),
	}
	return widgetLab("feedback", "alert", "Alert", events(params, "OnDismiss", "OnAction"),
		func(ctx context.Context, l *lab) h.Node {
			open := rx.New(true)
			o := widgets.AlertOpts{Common: demo(l), Open: open, Title: l.text("title"), Text: l.text("text"), Tone: tones[l.s("tone")],
				NoIcon: l.b("noIcon"), Banner: l.b("banner"), Dismissible: l.b("dismissible"), Live: l.b("live")}
			if v := l.s("variant"); v != "soft" {
				o.Variant = widgets.AlertVariant(v)
			}
			if l.b("actions") {
				o.Actions = []widgets.Action{{ID: "check", Label: kit.Lit("Check now"), Variant: kit.Secondary}}
			}
			if l.b("onDismiss") {
				o.OnDismiss = func() { l.logf("OnDismiss()") }
			}
			if l.b("onAction") {
				o.OnAction = l.logValue("OnAction")
			}
			return wide(widgets.Alert(ctx, o), h.If(func(t *rx.Track) bool { return !open.Get(t) }, func(ctx context.Context) h.Node {
				return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "demo-alert-again"}, Variant: kit.Ghost, Label: kit.Lit("Show it again"), OnClick: func() { open.Set(true) }})
			}))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("title", "Title")
			g.str("text", "Text")
			g.from("tone", "Tone", toneCode)
			g.from("variant", "Variant", map[string]string{"outline": "widgets.AlertOutline", "accent": "widgets.AlertAccent"})
			g.yes("noIcon", "NoIcon")
			g.yes("banner", "Banner")
			if g.has("actions") {
				g.add("Actions", `[]widgets.Action{{ID: "check", Label: kit.Lit("Check now"), Variant: kit.Secondary}}`)
			}
			g.yes("dismissible", "Dismissible")
			g.yes("live", "Live")
			g.on("OnDismiss", "func() { /* it was closed */ }")
			g.on("OnAction", "func(id string) { /* \"check\" */ }")
			return g.call("Alert", "AlertOpts")
		})
}

func spinnerLab() *lab {
	params := []*param{content("label", "Label", "Reading the gauge"), toggle("showLabel", "ShowLabel", true)}
	return widgetLab("feedback", "spinner", "Spinner", events(params),
		func(ctx context.Context, l *lab) h.Node {
			return widgets.Spinner(ctx, widgets.SpinnerOpts{Common: demo(l), Label: l.text("label"), ShowLabel: l.b("showLabel")})
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.yes("showLabel", "ShowLabel")
			return g.call("Spinner", "SpinnerOpts")
		})
}

func skeletonLab() *lab {
	params := []*param{
		content("label", "Label", "Loading readings"),
		choose("shape", "Shape", "text", "text", "block", "circle"),
		choose("lines", "Lines", "3", "1", "3", "5"),
		toggle("still", "Still", false),
	}
	return widgetLab("feedback", "skeleton", "Skeleton", events(params),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.SkeletonOpts{Common: demo(l), Label: l.text("label"), Lines: l.num("lines"), Still: l.b("still")}
			if v := l.s("shape"); v != "text" {
				o.Shape = widgets.SkeletonShape(v)
			}
			return wide(widgets.Skeleton(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.from("shape", "Shape", map[string]string{"block": "widgets.SkeletonBlock", "circle": "widgets.SkeletonCircle"})
			g.number("lines", "Lines", "3")
			g.yes("still", "Still")
			return g.call("Skeleton", "SkeletonOpts")
		})
}

func emptyStateLab() *lab {
	params := []*param{
		content("icon", "Icon", "\u25ce"),
		content("title", "Title", "No readings yet"),
		content("text", "Text", "Zero the dial, then record your first reading."),
		choose("headingLevel", "HeadingLevel", "3", "2", "3", "4"),
		toggle("actions", "Actions", true),
		toggle("bordered", "Bordered", true),
		toggle("compact", "Compact", false),
	}
	return widgetLab("feedback", "emptystate", "EmptyState", events(params, "OnAction"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.EmptyOpts{Common: demo(l), Icon: l.s("icon"), Title: l.text("title"), Text: l.text("text"), HeadingLevel: l.num("headingLevel"),
				Bordered: l.b("bordered"), Compact: l.b("compact")}
			if l.b("actions") {
				o.Actions = []widgets.Action{{ID: "record", Label: kit.Lit("Record reading")}}
			}
			if l.b("onAction") {
				o.OnAction = l.logValue("OnAction")
			}
			return wide(widgets.EmptyState(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.plain("icon", "Icon")
			g.str("title", "Title")
			g.str("text", "Text")
			g.number("headingLevel", "HeadingLevel", "3")
			if g.has("actions") {
				g.add("Actions", `[]widgets.Action{{ID: "record", Label: kit.Lit("Record reading")}}`)
			}
			g.yes("bordered", "Bordered")
			g.yes("compact", "Compact")
			g.on("OnAction", "func(id string) { /* \"record\" */ }")
			return g.call("EmptyState", "EmptyOpts")
		})
}

func badgeLab() *lab {
	params := []*param{
		content("label", "Label", "Alarms"),
		choose("count", "Count", "3", "none", "0", "3", "120"),
		choose("max", "Max", "99", "9", "99", "999"),
		toneParam("danger"),
		choose("variant", "Variant", "soft", "soft", "solid", "outline"),
		toggle("dot", "Dot", false),
		toggle("square", "Square", false),
		flagParam("hideZero", "HideZero", false, true).in("behaviour"),
	}
	return widgetLab("feedback", "badge", "Badge", events(params, "OnRemove"),
		func(ctx context.Context, l *lab) h.Node {
			shown := rx.New(true)
			o := widgets.BadgeOpts{Common: demo(l), Label: l.text("label"), Tone: tones[l.s("tone")], Max: l.num("max"), Dot: l.b("dot"), Square: l.b("square"), HideZero: l.b("hideZero")}
			if v := l.s("variant"); v != "soft" {
				o.Variant = widgets.BadgeVariant(v)
			}
			if l.s("count") != "none" {
				n := l.num("count")
				o.Count = func(*rx.Track) int { return n }
			}
			if l.b("onRemove") {
				o.OnRemove = func() { l.logf("OnRemove()"); shown.Set(false) }
			}
			return h.Div(h.If(shown.Get, func(ctx context.Context) h.Node { return widgets.Badge(ctx, o) }),
				h.If(func(t *rx.Track) bool { return !shown.Get(t) }, func(ctx context.Context) h.Node {
					return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "demo-badge-again"}, Variant: kit.Ghost, Label: kit.Lit("Put it back"), OnClick: func() { shown.Set(true) }})
				}))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			if g.val("count") != "none" {
				g.add("Count", "count // rx.Getter[int], now "+g.val("count"))
			}
			g.number("max", "Max", "99")
			g.from("tone", "Tone", toneCode)
			g.from("variant", "Variant", map[string]string{"solid": "widgets.BadgeSolid", "outline": "widgets.BadgeOutline"})
			g.yes("dot", "Dot")
			g.yes("square", "Square")
			g.yes("hideZero", "HideZero")
			g.on("OnRemove", "func() { /* drop it */ }")
			return g.call("Badge", "BadgeOpts")
		})
}

func avatarLab() *lab {
	params := []*param{
		content("name", "Name", "Ada Lovelace"),
		content("src", "Src", ""),
		content("statusLabel", "StatusLabel", "On shift"),
		choose("status", "Status", "success", "neutral", "info", "success", "warning", "danger"),
		toggle("square", "Square", false),
	}
	return widgetLab("feedback", "avatar", "Avatar", events(params),
		func(ctx context.Context, l *lab) h.Node {
			return widgets.Avatar(ctx, widgets.AvatarOpts{Common: demo(l), Name: l.s("name"), Src: l.s("src"), Square: l.b("square"),
				Status: tones[l.s("status")], StatusLabel: l.text("statusLabel")})
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.plain("name", "Name")
			g.plain("src", "Src")
			g.yes("square", "Square")
			g.from("status", "Status", toneCode)
			g.str("statusLabel", "StatusLabel")
			return g.call("Avatar", "AvatarOpts")
		})
}
