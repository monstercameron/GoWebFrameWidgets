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
		content("text", "Text", "12.34 mm was added to the log."),
		toneParam("success"),
		choose("position", "Position", "bottom-end", "bottom-end", "bottom-start", "bottom", "top-end", "top-start", "top"),
		choose("max", "Max", "3", "1", "3", "5"),
		choose("duration", "Duration", "default", "default", "short", "stay"),
		choose("dismissPolicy", "DismissPolicy", "inherit", "inherit", "show", "hide"),
		choose("width", "Width", "default", "default", "menu", "panel"),
		choose("gap", "Gap", "sm", "none", "xs", "sm", "md", "lg"),
		choose("inset", "Inset", "md", "xs", "sm", "md", "lg"),
		toggle("actionLabel", "ActionLabel", true),
		toggle("replace", "ReplaceSameID", false),
		toggle("keepOnAction", "KeepOnAction", false),
		flagParam("noDismiss", "NoDismiss", false, true).in("behaviour"),
		flagParam("newestFirst", "NewestFirst", false, true).in("behaviour"),
	}
	return widgetLab("feedback", "toaster", "Toaster", events(params, "OnDismiss", "OnAction"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.ToasterOpts{Common: demo(l), Position: positions[l.s("position")], Max: l.num("max"), NoDismiss: l.b("noDismiss"), NewestFirst: l.b("newestFirst"), Width: widgets.ToastWidth(l.enum("width", "default")), Gap: gapFromLab(l.s("gap")), Inset: widgets.ToastInset(l.s("inset"))}
			if l.b("onDismiss") {
				o.OnDismiss = l.logValue("OnDismiss")
			}
			// Empty regions have nothing to animate. Use the first replay to
			// insert a sample, then replay the stack while it is visible.
			stackReplay := rx.New(0)
			o.Motion.Replay = stackReplay.Get
			toaster := widgets.NewToaster(ctx, o)
			count := 0
			show := func() {
				count++
				toast := widgets.Toast{Title: kit.Lit(l.s("title") + " " + strconv.Itoa(count)), Text: l.text("text"), Tone: tones[l.s("tone")], Duration: durations[l.s("duration")], KeepOnAction: l.b("keepOnAction"), DismissPolicy: widgets.ToastDismissPolicy(l.enum("dismissPolicy", "inherit"))}
				if l.b("replace") {
					toast.ID = "demo-toast"
				}
				if l.b("actionLabel") {
					toast.ActionLabel = kit.Lit("Undo")
					if l.b("onAction") {
						toast.OnAction = func() {
							l.logf("OnAction()")
							if l.b("replace") {
								toaster.Show(widgets.Toast{ID: "demo-toast", Title: kit.Lit("Reading restored"), Tone: widgets.ToneSuccess})
							}
						}
					}
				}
				l.logf("Show() = " + strconv.Quote(toaster.Show(toast)))
			}
			last := l.replay.Peek()
			rx.WatchSync(ctx, func(t *rx.Track) {
				key := l.replay.Get(t)
				if key == last {
					return
				}
				last = key
				if toaster.Count(rx.Untracked()) == 0 {
					show()
					return
				}
				stackReplay.Set(key)
			})
			return h.Div(ds.ColTight,
				kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "demo-toaster-show", Size: demo(l).Size, SizeFn: l.sFn("size"), Disabled: l.bFn("disabled")}, Label: kit.Lit("Show toast"), OnClick: show}),
				kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "demo-toaster-clear", SizeFn: l.sFn("size")}, Variant: kit.Ghost, Label: kit.Lit("Clear all"), OnClick: toaster.Clear}),
				toaster.Node(ctx))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.from("position", "Position", positionCode)
			g.number("max", "Max", "3")
			g.from("width", "Width", map[string]string{"menu": "widgets.ToastWidthMenu", "panel": "widgets.ToastWidthPanel"})
			g.from("gap", "Gap", map[string]string{"none": "widgets.GapNone", "xs": "widgets.GapXS", "sm": "widgets.GapSM", "md": "widgets.GapMD", "lg": "widgets.GapLG"})
			g.from("inset", "Inset", map[string]string{"xs": "widgets.ToastInsetXS", "sm": "widgets.ToastInsetSM", "md": "widgets.ToastInsetMD", "lg": "widgets.ToastInsetLG"})
			g.yes("noDismiss", "NoDismiss")
			g.yes("newestFirst", "NewestFirst")
			g.on("OnDismiss", "func(id string) { /* the user closed it */ }")
			toast := &literal{}
			if v := g.val("title"); v != "" {
				toast.add("Title", quote(v))
			}
			if v := g.val("text"); v != "" {
				toast.add("Text", quote(v))
			}
			if v := toneCode[g.val("tone")]; v != "" {
				toast.add("Tone", v)
			}
			if v := durationCode[g.val("duration")]; v != "" {
				toast.add("Duration", v)
			}
			if g.has("replace") {
				toast.add("ID", strconv.Quote("demo-toast"))
			}
			if v := map[string]string{"show": "widgets.ToastDismissShow", "hide": "widgets.ToastDismissHide"}[g.val("dismissPolicy")]; v != "" {
				toast.add("DismissPolicy", v)
			}
			if g.has("actionLabel") {
				toast.add("ActionLabel", quote("Undo"))
				if g.has("keepOnAction") {
					toast.add("KeepOnAction", "true")
				}
				if g.has("onAction") {
					if g.has("replace") {
						toast.add("OnAction", `func() { toaster.Show(widgets.Toast{ID: "demo-toast", Title: kit.Lit("Reading restored")}) }`)
					} else {
						toast.add("OnAction", "func() { /* take it back */ }")
					}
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
		choose("announce", "Announce", "auto", "auto", "polite", "assertive", "silent"),
		choose("actionPlacement", "ActionPlacement", "below", "below", "trailing"),
		content("icon", "Icon", ""),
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
				NoIcon: l.b("noIcon"), Banner: l.b("banner"), Dismissible: l.b("dismissible"), Live: l.b("live"), Icon: l.s("icon"), Announce: widgets.Announcement(l.enum("announce", "auto")), ActionPlacement: widgets.AlertActionPlacement(l.enum("actionPlacement", "below"))}
			if v := l.s("variant"); v != "soft" {
				o.Variant = widgets.AlertVariant(v)
			}
			if l.b("actions") {
				o.Actions = []widgets.Action{{ID: "check", Label: kit.Lit("Check now"), Variant: kit.Secondary}, {ID: "details", Label: kit.Lit("View details"), Variant: kit.Ghost}}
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
			g.add("Open", "open")
			g.from("tone", "Tone", toneCode)
			g.from("variant", "Variant", map[string]string{"outline": "widgets.AlertOutline", "accent": "widgets.AlertAccent"})
			g.plain("icon", "Icon")
			g.from("announce", "Announce", map[string]string{"polite": "widgets.AnnouncementPolite", "assertive": "widgets.AnnouncementAssertive", "silent": "widgets.AnnouncementSilent"})
			g.from("actionPlacement", "ActionPlacement", map[string]string{"trailing": "widgets.AlertActionsTrailing"})
			g.yes("noIcon", "NoIcon")
			g.yes("banner", "Banner")
			if g.has("actions") {
				g.add("Actions", `[]widgets.Action{{ID: "check", Label: kit.Lit("Check now"), Variant: kit.Secondary}, {ID: "details", Label: kit.Lit("View details"), Variant: kit.Ghost}}`)
			}
			g.yes("dismissible", "Dismissible")
			g.yes("live", "Live")
			g.on("OnDismiss", "func() { /* it was closed */ }")
			g.on("OnAction", "func(id string) { /* \"check\" */ }")
			return "open := rx.New(true)\n\n" + g.call("Alert", "AlertOpts") + "\n\n// Reopen it after dismissal:\nopen.Set(true)"
		})
}

func spinnerLab() *lab {
	params := []*param{content("label", "Label", "Reading the gauge"), toggle("showLabel", "ShowLabel", true), choose("labelPosition", "LabelPosition", "inline", "inline", "below"), choose("gap", "Gap", "default", "default", "none", "xs", "md", "lg"), toggle("still", "Still", false)}
	return widgetLab("feedback", "spinner", "Spinner", events(params),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.SpinnerOpts{Common: demo(l), Label: l.text("label"), ShowLabel: l.b("showLabel"), LabelPosition: widgets.SpinnerLabelPosition(l.enum("labelPosition", "inline")), Still: l.b("still")}
			if l.s("gap") != "default" {
				gap := gapFromLab(l.s("gap"))
				o.Gap = &gap
			}
			return widgets.Spinner(ctx, o)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.yes("showLabel", "ShowLabel")
			g.from("labelPosition", "LabelPosition", map[string]string{"below": "widgets.SpinnerLabelBelow"})
			if v := map[string]string{"none": "widgets.GapNone", "xs": "widgets.GapXS", "md": "widgets.GapMD", "lg": "widgets.GapLG"}[g.val("gap")]; v != "" {
				g.add("Gap", "func() *widgets.Gap { v := "+v+"; return &v }()")
			}
			g.yes("still", "Still")
			return g.call("Spinner", "SpinnerOpts")
		})
}

func skeletonLab() *lab {
	params := []*param{
		content("label", "Label", "Loading readings"),
		choose("shape", "Shape", "text", "text", "block", "circle"),
		choose("lines", "Lines", "3", "1", "3", "5"),
		choose("lastLine", "LastLine", "half", "full", "half", "short"),
		choose("blockHeight", "BlockHeight", "default", "default", "short", "tall"),
		choose("diameter", "Diameter", "default", "default", "small", "large"),
		toggle("still", "Still", false),
	}
	return widgetLab("feedback", "skeleton", "Skeleton", events(params),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.SkeletonOpts{Common: demo(l), Label: l.text("label"), Still: l.b("still")}
			if v := l.s("shape"); v != "text" {
				o.Shape = widgets.SkeletonShape(v)
			} else {
				o.Lines = l.num("lines")
				o.LastLine = widgets.SkeletonMeasure(l.s("lastLine"))
			}
			if l.s("shape") == "block" {
				o.BlockHeight = widgets.SkeletonBlockHeight(l.enum("blockHeight", "default"))
			}
			if l.s("shape") == "circle" {
				o.Diameter = widgets.SkeletonDiameter(l.enum("diameter", "default"))
			}
			return wide(widgets.Skeleton(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.from("shape", "Shape", map[string]string{"block": "widgets.SkeletonBlock", "circle": "widgets.SkeletonCircle"})
			if g.val("shape") == "text" {
				g.number("lines", "Lines", "3")
				g.from("lastLine", "LastLine", map[string]string{"full": "widgets.SkeletonMeasureFull", "short": "widgets.SkeletonMeasureShort"})
			}
			if g.val("shape") == "block" {
				g.from("blockHeight", "BlockHeight", map[string]string{"short": "widgets.SkeletonBlockHeightShort", "tall": "widgets.SkeletonBlockHeightTall"})
			}
			if g.val("shape") == "circle" {
				g.from("diameter", "Diameter", map[string]string{"small": "widgets.SkeletonDiameterSmall", "large": "widgets.SkeletonDiameterLarge"})
			}
			g.yes("still", "Still")
			return g.call("Skeleton", "SkeletonOpts")
		})
}

func emptyStateLab() *lab {
	params := []*param{
		content("icon", "Icon", "\u25ce"),
		flagParam("leading", "Leading", false, true).in("content"),
		content("title", "Title", "No readings yet"),
		content("text", "Text", "Zero the dial, then record your first reading."),
		choose("headingLevel", "HeadingLevel", "3", "2", "3", "4"),
		choose("alignment", "Alignment", "center", "center", "start"),
		choose("layout", "Layout", "stacked", "stacked", "side-by-side"),
		choose("gap", "Gap", "md", "xs", "md", "lg"),
		toggle("actions", "Actions", true),
		toggle("bordered", "Bordered", true),
		toggle("compact", "Compact", false),
	}
	return widgetLab("feedback", "emptystate", "EmptyState", events(params, "OnAction"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.EmptyOpts{Common: demo(l), Icon: l.s("icon"), Title: l.text("title"), Text: l.text("text"), HeadingLevel: l.num("headingLevel"),
				Alignment: widgets.EmptyAlignment(l.enum("alignment", "center")), Layout: widgets.EmptyLayout(l.enum("layout", "stacked")), Gap: gapFromLab(l.s("gap")),
				Bordered: l.b("bordered"), Compact: l.b("compact")}
			if l.b("leading") {
				o.Leading = func(context.Context) h.Node { return h.Span(ds.Soft, h.T("◉")) }
			}
			if l.b("actions") {
				o.Actions = []widgets.Action{{ID: "record", Label: kit.Lit("Record reading")}, {ID: "import", Label: kit.Lit("Import readings"), Variant: kit.Ghost}}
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
			g.from("alignment", "Alignment", map[string]string{"start": "widgets.EmptyStart"})
			g.from("layout", "Layout", map[string]string{"side-by-side": "widgets.EmptySideBySide"})
			g.from("gap", "Gap", map[string]string{"xs": "widgets.GapXS", "md": "widgets.GapMD", "lg": "widgets.GapLG"})
			if g.has("leading") {
				g.add("Leading", "func(context.Context) h.Node { return h.Span(ds.Soft, h.T(\"◉\")) }")
			}
			if g.has("actions") {
				g.add("Actions", `[]widgets.Action{{ID: "record", Label: kit.Lit("Record reading")}, {ID: "import", Label: kit.Lit("Import readings"), Variant: kit.Ghost}}`)
			}
			g.yes("bordered", "Bordered")
			g.yes("compact", "Compact")
			g.on("OnAction", "func(id string) { /* \"record\" */ }")
			return g.call("EmptyState", "EmptyOpts")
		})
}

func badgeLab() *lab {
	params := []*param{
		content("label", "Label", ""),
		content("removeLabel", "RemoveLabel", ""),
		choose("count", "Count", "3", "none", "0", "3", "120"),
		choose("max", "Max", "99", "9", "99", "999"),
		toneParam("danger"),
		choose("variant", "Variant", "soft", "soft", "solid", "outline"),
		toggle("dot", "Dot", false),
		toggle("square", "Square", false),
		flagParam("hideZero", "HideZero", false, true).in("behaviour"),
		choose("placement", "Placement", "top-end", "top-end", "top-start", "bottom-end", "bottom-start"),
	}
	return widgetLab("feedback", "badge", "Badge", events(params, "OnRemove"),
		func(ctx context.Context, l *lab) h.Node {
			shown := rx.New(true)
			o := widgets.BadgeOpts{Common: demo(l), Label: l.text("label"), RemoveLabel: l.text("removeLabel"), Tone: tones[l.s("tone")], Max: l.num("max"), Dot: l.b("dot"), Square: l.b("square"), HideZero: l.b("hideZero"), Placement: widgets.BadgePlacement(l.enum("placement", "top-end")),
				Anchor: func(ctx context.Context) h.Node {
					return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "demo-notification-anchor"}, Label: kit.Msg("wg.notifications"), Variant: kit.Ghost})
				}}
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
			g.str("removeLabel", "RemoveLabel")
			if g.val("count") != "none" {
				g.add("Count", "count // rx.Getter[int], now "+g.val("count"))
			}
			g.number("max", "Max", "99")
			g.from("tone", "Tone", toneCode)
			g.from("variant", "Variant", map[string]string{"solid": "widgets.BadgeSolid", "outline": "widgets.BadgeOutline"})
			g.yes("dot", "Dot")
			g.yes("square", "Square")
			g.yes("hideZero", "HideZero")
			g.from("placement", "Placement", map[string]string{"top-start": "widgets.BadgeTopStart", "bottom-end": "widgets.BadgeBottomEnd", "bottom-start": "widgets.BadgeBottomStart"})
			g.add("Anchor", `func(ctx context.Context) h.Node { return kit.Button(ctx, kit.ButtonOpts{Label: kit.Msg("wg.notifications")}) }`)
			g.on("OnRemove", "func() { /* drop it */ }")
			return g.call("Badge", "BadgeOpts")
		})
}

func avatarLab() *lab {
	params := []*param{
		content("name", "Name", "Ada Lovelace"),
		content("src", "Src", ""),
		content("fallback", "Fallback", ""),
		choose("background", "Background", "neutral", "neutral", "info", "success", "warning", "danger"),
		content("statusLabel", "StatusLabel", "On shift"),
		choose("status", "Status", "success", "neutral", "info", "success", "warning", "danger"),
		toggle("square", "Square", false),
	}
	return widgetLab("feedback", "avatar", "Avatar", events(params, "OnImageError"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.AvatarOpts{Common: demo(l), Name: l.s("name"), Src: l.s("src"), Fallback: l.text("fallback"), Background: tones[l.s("background")], Square: l.b("square"),
				Status: tones[l.s("status")], StatusLabel: l.text("statusLabel")}
			if l.b("onImageError") {
				o.OnImageError = func(src string) { l.logf("OnImageError(" + strconv.Quote(src) + ")") }
			}
			return widgets.Avatar(ctx, o)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.plain("name", "Name")
			g.plain("src", "Src")
			g.str("fallback", "Fallback")
			g.from("background", "Background", toneCode)
			g.yes("square", "Square")
			g.from("status", "Status", toneCode)
			g.str("statusLabel", "StatusLabel")
			g.on("OnImageError", "func(src string) { /* image failed */ }")
			return g.call("Avatar", "AvatarOpts")
		})
}
