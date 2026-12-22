package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/sanitize"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// VideoSource is one file a Video can play. Type is its MIME type, such as
// "video/mp4"; browsers pick the first source they can play.
type VideoSource struct {
	Src  string
	Type string
}

// TrackKind says what a text track carries.
type TrackKind string

// The text track kinds. A track with no Kind is captions.
const (
	TrackCaptions     TrackKind = ""
	TrackSubtitles    TrackKind = "subtitles"
	TrackDescriptions TrackKind = "descriptions"
	TrackChapters     TrackKind = "chapters"
)

// VideoTrack is a WebVTT file that goes with a video: captions, subtitles,
// audio descriptions or chapters.
type VideoTrack struct {
	Src     string
	Lang    string   // a BCP 47 language tag, such as "en" or "es-MX"
	Label   kit.Text // the name the player's track menu shows
	Kind    TrackKind
	Default bool // on when the video starts
}

// VideoAspect is the shape of the frame a video plays in. The zero value is
// 16:9.
type VideoAspect int

// The frame shapes, from the --fw-ratio-* tokens.
const (
	Aspect16x9 VideoAspect = iota
	Aspect9x16             // portrait; the frame is limited in height to fit the viewport
	Aspect1x1
	Aspect4x3
)

// aspectName is the value of a frame's data-aspect attribute.
func (a VideoAspect) aspectName() string {
	switch a {
	case Aspect9x16:
		return "9x16"
	case Aspect1x1:
		return "1x1"
	case Aspect4x3:
		return "4x3"
	}
	return "16x9"
}

// VideoOpts parameterises Video.
type VideoOpts struct {
	kit.Common
	Src     string        // a single file; the browser tries it before Sources
	Sources []VideoSource // the same video in several formats
	Poster  string        // an image shown before the video plays
	Tracks  []VideoTrack
	Aspect  VideoAspect
	Title   kit.Text // the accessible name of the player
	Loop    bool
	Muted   bool
	OnPlay  func()
	OnPause func()
	OnEnded func()
}

// Video plays a file with the browser's own player: a native video element with
// its controls, metadata preloaded and inline playback on phones. The frame has
// the shape of Aspect; a 9:16 frame is limited in height so it fits the screen.
// The text inside the element is a link to the file, which is what a browser
// without video support shows. Nothing is fetched beyond the metadata until
// the reader presses play.
func Video(ctx context.Context, o VideoOpts) h.Node {
	if ds.Dev {
		warn("Video", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "video")
	items := box(ctx, o.Common, id, videoBox.Sheet())
	media := []h.Item{videoMedia.Sheet(), h.ID(id + "-media"), h.Attr("controls", ""), h.Attr("preload", "metadata"), h.Attr("playsinline", ""), videoPoster(o.Poster)}
	if !o.Title.Zero() {
		media = append(media, o.Title.Attr(ctx, "aria-label"))
	}
	if o.Loop {
		media = append(media, h.Attr("loop", ""))
	}
	if o.Muted {
		media = append(media, h.Attr("muted", ""))
	}
	if o.OnPlay != nil {
		media = append(media, h.OnPlay(func(h.Event) { o.OnPlay() }))
	}
	if o.OnPause != nil {
		media = append(media, h.OnPause(func(h.Event) { o.OnPause() }))
	}
	if o.OnEnded != nil {
		media = append(media, h.OnEnded(func(h.Event) { o.OnEnded() }))
	}
	for _, s := range videoSources(o) {
		source := []h.Item{h.Src(s.Src)}
		if s.Type != "" {
			source = append(source, h.Type(s.Type))
		}
		media = append(media, h.Source(source...))
	}
	for _, t := range o.Tracks {
		src := mediaURL(t.Src)
		if src == "" {
			continue
		}
		track := []h.Item{h.Src(src), h.Attr("kind", string(trackKind(t.Kind))), h.Attr("srclang", t.Lang)}
		if !t.Label.Zero() {
			track = append(track, t.Label.Attr(ctx, "label"))
		}
		if t.Default {
			track = append(track, h.Attr("default", ""))
		}
		media = append(media, h.Track(track...))
	}
	if first := videoSources(o); len(first) > 0 {
		media = append(media, h.A(h.Href(first[0].Src), h.Download(""), kit.Msg("wg.video.download").Node(ctx)))
	}
	items = append(items, h.Div(videoFrame.Sheet(), h.Attr("data-aspect", o.Aspect.aspectName()), h.Video(media...)), hint(ctx, o.Common, id))
	return o.Themed(h.Div(items...), true)
}

// videoSources is the list of playable files, the safe ones only.
func videoSources(o VideoOpts) []VideoSource {
	var out []VideoSource
	if src := mediaURL(o.Src); src != "" {
		out = append(out, VideoSource{Src: src})
	}
	for _, s := range o.Sources {
		if src := mediaURL(s.Src); src != "" {
			out = append(out, VideoSource{Src: src, Type: s.Type})
		}
	}
	return out
}

// mediaURL is raw when it is a URL a player may load, and "" when it is not.
func mediaURL(raw string) string {
	safe, ok := sanitize.URL(raw)
	if !ok {
		return ""
	}
	return safe
}

// trackKind is the kind a track attribute carries; captions when unset.
func trackKind(k TrackKind) TrackKind {
	if k == TrackCaptions {
		return "captions"
	}
	return k
}

// videoPoster is the poster attribute, or nothing when the poster is unsafe.
func videoPoster(raw string) h.Item {
	if src := mediaURL(raw); src != "" {
		return h.Poster(src)
	}
	return nil
}

func (o VideoOpts) problems() []string {
	var p []string
	if o.Aspect < Aspect16x9 || o.Aspect > Aspect4x3 {
		p = append(p, "Aspect is not one of the Aspect constants")
	}
	if o.Src == "" && len(o.Sources) == 0 {
		p = append(p, "has no Src or Sources, so there is nothing to play")
	}
	if o.Src != "" && mediaURL(o.Src) == "" {
		p = append(p, "Src is not an http, https or relative URL")
	}
	for i, s := range o.Sources {
		if mediaURL(s.Src) == "" {
			p = append(p, "Sources["+strconv.Itoa(i)+"].Src is empty or not an http, https or relative URL")
		}
	}
	if o.Poster != "" && mediaURL(o.Poster) == "" {
		p = append(p, "Poster is not an http, https or relative URL")
	}
	captions := false
	for i, t := range o.Tracks {
		if mediaURL(t.Src) == "" {
			p = append(p, "Tracks["+strconv.Itoa(i)+"].Src is empty or not an http, https or relative URL")
		}
		if t.Kind == TrackCaptions {
			captions = true
		}
	}
	if !captions {
		p = append(p, "has no captions track, so a viewer who cannot hear the sound gets no text; add one with a VideoTrack, unless the video has no speech")
	}
	if o.Title.Zero() {
		p = append(p, "Title is empty, so the player has no accessible name")
	}
	return p
}

var (
	videoBox = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: grid; gap: var(--fw-space-sm); min-width: 0; max-width: 100%; font-size: var(--c-text); color: var(--fw-fg)"))
	}}
	videoFrame = ds.Lazy{Build: func() css.Sheet {
		// The frame keeps its shape while the video loads, and a 9:16 frame
		// takes the largest width that keeps it within the viewport height.
		return css.Style(css.Decls("position: relative; display: block; box-sizing: border-box; width: 100%; max-width: 100%; justify-self: center; aspect-ratio: var(--fw-ratio-16-9); overflow: hidden; background: var(--fw-surface-elev); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md)"),
			css.AttrSel(`[data-aspect="9x16"]`, css.Decls("aspect-ratio: var(--fw-ratio-9-16); width: min(100%, calc(var(--fw-size-video-fit) * var(--fw-ratio-9-16)))")),
			css.AttrSel(`[data-aspect="1x1"]`, css.Decls("aspect-ratio: var(--fw-ratio-square)")),
			css.AttrSel(`[data-aspect="4x3"]`, css.Decls("aspect-ratio: var(--fw-ratio-4-3)")))
	}}
	videoMedia = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: absolute; inset: 0; display: block; width: 100%; height: 100%; object-fit: contain"), ds.FocusRing)
	}}
)
