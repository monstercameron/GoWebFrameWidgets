package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

var videoAspects = map[string]widgets.VideoAspect{"16x9": widgets.Aspect16x9, "9x16": widgets.Aspect9x16, "1x1": widgets.Aspect1x1, "4x3": widgets.Aspect4x3}

// videoLab is the Video widget: a native player with a poster and captions.
func videoLab() *lab {
	params := []*param{
		content("title", "Title", "Test pattern"),
		choose("aspect", "Aspect", "16x9", "16x9", "9x16", "1x1", "4x3"),
		toggle("poster", "Poster", false),
		toggle("captions", "Captions track", true),
		toggle("loop", "Loop", false),
		toggle("muted", "Muted", false),
	}
	return widgetLab("data", "video", "Video", events(params, "OnPlay", "OnPause", "OnEnded"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.VideoOpts{Common: demo(l), Src: "/video/sample.webm", Title: l.text("title"), Aspect: videoAspects[l.s("aspect")], Loop: l.b("loop"), Muted: l.b("muted")}
			if l.b("poster") {
				o.Poster = "/video/sample.jpg"
			}
			if l.b("captions") {
				o.Tracks = []widgets.VideoTrack{{Src: "/video/sample.en.vtt", Lang: "en", Label: kit.Lit("English"), Default: true}}
			}
			if l.b("onPlay") {
				o.OnPlay = func() { l.logf("OnPlay()") }
			}
			if l.b("onPause") {
				o.OnPause = func() { l.logf("OnPause()") }
			}
			if l.b("onEnded") {
				o.OnEnded = func() { l.logf("OnEnded()") }
			}
			return wide(widgets.Video(ctx, o))
		}, func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.add("Src", strconv.Quote("/video/sample.webm"))
			g.add("Title", quote(l.s("title")))
			g.from("aspect", "Aspect", map[string]string{"9x16": "widgets.Aspect9x16", "1x1": "widgets.Aspect1x1", "4x3": "widgets.Aspect4x3"})
			if g.has("poster") {
				g.add("Poster", strconv.Quote("/video/sample.jpg"))
			}
			if g.has("captions") {
				g.add("Tracks", `[]widgets.VideoTrack{{Src: "/video/sample.en.vtt", Lang: "en", Label: kit.Lit("English"), Default: true}}`)
			}
			g.yes("loop", "Loop")
			g.yes("muted", "Muted")
			g.on("OnPlay", "func() { /* the reader pressed play */ }")
			g.on("OnPause", "func() { /* paused */ }")
			g.on("OnEnded", "func() { /* finished */ }")
			return g.call("Video", "VideoOpts")
		})
}

var embedProviders = map[string]widgets.EmbedProvider{"youtube": widgets.YouTube, "vimeo": widgets.Vimeo}

// embedLab is the Embed widget: a facade that loads the provider's player on press.
func embedLab() *lab {
	params := []*param{
		choose("provider", "Provider", "youtube", "youtube", "vimeo"),
		content("id", "ID", "jNQXAC9IVRw"),
		content("title", "Title", "Me at the zoo"),
		choose("start", "Start", "0", "0", "42", "90"),
		toggle("poster", "Poster", true),
		toggle("vertical", "Vertical", false),
	}
	return widgetLab("data", "embed", "Embed", events(params, "OnPlay"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.EmbedOpts{Common: demo(l), Provider: embedProviders[l.s("provider")], ID: l.s("id"), Start: l.num("start"), Title: l.text("title"), Vertical: l.b("vertical")}
			if l.b("poster") {
				o.Poster = "/video/sample.jpg"
			}
			if l.b("onPlay") {
				o.OnPlay = func() { l.logf("OnPlay()") }
			}
			return wide(widgets.Embed(ctx, o))
		}, func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			provider := "widgets.YouTube"
			if g.val("provider") == "vimeo" {
				provider = "widgets.Vimeo"
			}
			g.add("Provider", provider)
			g.plain("id", "ID")
			g.add("Title", quote(l.s("title")))
			g.number("start", "Start", "0")
			if g.has("poster") {
				g.add("Poster", strconv.Quote("/video/sample.jpg"))
			}
			g.yes("vertical", "Vertical")
			g.on("OnPlay", "func() { /* the reader pressed play */ }")
			return g.call("Embed", "EmbedOpts")
		})
}
