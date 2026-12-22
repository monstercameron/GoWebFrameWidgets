package widgets

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/sanitize"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// EmbedProvider is a video site that Embed plays from.
type EmbedProvider string

// The providers.
const (
	YouTube EmbedProvider = "youtube"
	Vimeo   EmbedProvider = "vimeo"
)

// name is the provider's brand name, which is not translated.
func (p EmbedProvider) name() string {
	switch p {
	case YouTube:
		return "YouTube"
	case Vimeo:
		return "Vimeo"
	}
	return ""
}

// validID reports whether id has the shape of a video ID on the provider. The
// check is strict because the ID is written into a URL: a YouTube ID is 11
// letters, digits, "-" or "_"; a Vimeo ID is up to 20 digits.
func (p EmbedProvider) validID(id string) bool {
	switch p {
	case YouTube:
		if len(id) != 11 {
			return false
		}
		for i := range len(id) {
			c := id[i]
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
				return false
			}
		}
		return true
	case Vimeo:
		if len(id) == 0 || len(id) > 20 {
			return false
		}
		for i := range len(id) {
			if id[i] < '0' || id[i] > '9' {
				return false
			}
		}
		return true
	}
	return false
}

// watchURL is the provider's own page for the video, which opens at start.
func (p EmbedProvider) watchURL(id string, start int) string {
	switch p {
	case YouTube:
		u := "https://www.youtube.com/watch?v=" + id
		if start > 0 {
			u += "&t=" + strconv.Itoa(start) + "s"
		}
		return u
	case Vimeo:
		u := "https://vimeo.com/" + id
		if start > 0 {
			u += "#t=" + strconv.Itoa(start) + "s"
		}
		return u
	}
	return ""
}

// frameSrc is the address of the provider's player. YouTube's is the
// privacy-enhanced domain, which sets no cookies until playback.
func (p EmbedProvider) frameSrc(id string, start int) string {
	switch p {
	case YouTube:
		u := "https://www.youtube-nocookie.com/embed/" + id + "?autoplay=1"
		if start > 0 {
			u += "&start=" + strconv.Itoa(start)
		}
		return u
	case Vimeo:
		u := "https://player.vimeo.com/video/" + id + "?autoplay=1&dnt=1"
		if start > 0 {
			u += "#t=" + strconv.Itoa(start) + "s"
		}
		return u
	}
	return ""
}

// EmbedOpts parameterises Embed.
type EmbedOpts struct {
	kit.Common
	Provider EmbedProvider
	ID       string   // the video's ID on the provider
	Start    int      // seconds into the video at which playing starts
	Title    kit.Text // names the video; the play link says "Play {Title}, from {provider}"
	Poster   string   // an image of the video, best served from your own site; empty shows a plain panel
	Vertical bool     // a 9:16 frame for vertical video
	OnPlay   func()   // called when the reader presses play
}

// Embed is a video from YouTube or Vimeo behind a facade. Until the reader
// presses play it is a link to the provider's watch page, so the page makes no
// request to the provider and sets no cookies. Pressing it, without a modifier
// key, replaces the link with the provider's player, autoplaying, and moves
// focus into the player. Ctrl, Cmd, Shift, Alt and middle click still open the
// watch page. The press is the reader's consent to play, so the player starts
// under reduced motion too; the facade has no transition to drop.
func Embed(ctx context.Context, o EmbedOpts) h.Node {
	if ds.Dev {
		warn("Embed", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "embed")
	aspect := Aspect16x9
	if o.Vertical {
		aspect = Aspect9x16
	}
	items := box(ctx, o.Common, id, videoBox.Sheet())
	frame := []h.Item{videoFrame.Sheet(), h.Attr("data-aspect", aspect.aspectName())}
	if !o.Provider.validID(o.ID) || o.Provider.name() == "" {
		frame = append(frame, h.Attr("data-state", "unavailable"), kit.Msg("wg.embed.unavailable").Node(ctx))
		items = append(items, h.Div(frame...), hint(ctx, o.Common, id))
		return o.Themed(h.Div(items...), true)
	}
	provider := o.Provider.name()
	playing := rx.New(false)
	name := kit.Fn(func(t *rx.Track) string {
		if o.Title.Zero() {
			return kit.Msg("wg.embed.playuntitled", i18n.Str("provider", provider)).Getter(ctx)(t)
		}
		return kit.Msg("wg.embed.play", i18n.Str("title", o.Title.Getter(ctx)(t)), i18n.Str("provider", provider)).Getter(ctx)(t)
	})
	press := func(e h.Event) {
		if e.CtrlKey() || e.MetaKey() || e.ShiftKey() || e.AltKey() || e.Button() != 0 {
			return // the browser opens the watch page in a tab
		}
		e.PreventDefault()
		if o.IsDisabled(rx.Untracked()) {
			return
		}
		playing.Set(true)
		if o.OnPlay != nil {
			o.OnPlay()
		}
	}
	facade := func(ctx context.Context) h.Node {
		link := []h.Item{embedPlay.Sheet(), h.ID(id + "-play"), h.Href(o.Provider.watchURL(o.ID, o.Start)), name.Attr(ctx, "aria-label"),
			h.BindAttr("aria-disabled", flag(o.Disabled)), h.OnClick(press)}
		if src := mediaURL(o.Poster); o.Poster != "" && src != "" {
			link = append(link, h.Img(h.Src(src), h.Alt(""), h.Attr("loading", "lazy"), embedPoster.Sheet()))
		}
		link = append(link, h.Span(embedMark.Sheet(), h.Aria("hidden", "true"), h.T("\u25b6")))
		return h.A(link...)
	}
	// The player replaces the facade and takes focus. The wrapper's mount hook
	// runs once the iframe is in the page.
	player := func(ctx context.Context) h.Node {
		title := o.Title.Resolve(ctx)
		if o.Title.Zero() {
			title = kit.Msg("wg.embed.frame", i18n.Str("provider", provider)).Resolve(ctx)
		}
		frameHTML, ok := embedFrame(o.Provider, o.ID, o.Start, title)
		if !ok {
			return h.None()
		}
		return h.Div(videoMedia.Sheet(), h.OnMount(func(_ context.Context, el *h.ElRef) { el.Find("iframe").Focus() }), h.RawHTML(frameHTML))
	}
	frame = append(frame, h.IfElse(playing.Get, player, facade))
	items = append(items, h.Div(frame...), hint(ctx, o.Common, id))
	return o.Themed(h.Div(items...), true)
}

// embedFrame returns the player's iframe, or false when the ID is not valid for
// the provider. The framework cannot build an iframe: h.Elem refuses it, and
// sanitize.HTML drops it (FRAMEWORK_ERRORS.md). So the markup is assembled here
// from parts that are checked or escaped, and nowhere else: the ID passes the
// provider's character check, the start is an integer, the title is escaped,
// and the attributes are fixed.
func embedFrame(p EmbedProvider, id string, start int, title string) (sanitize.SafeHTML, bool) {
	if !p.validID(id) {
		return sanitize.SafeHTML{}, false
	}
	return sanitize.TrustedHTML(`<iframe src="` + attrEscape(p.frameSrc(id, start)) + `" title="` + attrEscape(title) +
		`" allow="autoplay; fullscreen; picture-in-picture; encrypted-media" allowfullscreen referrerpolicy="strict-origin-when-cross-origin" width="100%" height="100%" frameborder="0"></iframe>`), true
}

var attrEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;")

// attrEscape makes s safe inside a double-quoted HTML attribute.
func attrEscape(s string) string { return attrEscaper.Replace(s) }

func (o EmbedOpts) problems() []string {
	var p []string
	switch {
	case o.Provider.name() == "":
		p = append(p, "Provider is not YouTube or Vimeo, so nothing will play")
	case !o.Provider.validID(o.ID):
		p = append(p, "ID "+strconv.Quote(o.ID)+" is not a valid "+o.Provider.name()+" video ID, so nothing will play")
	}
	if o.Start < 0 {
		p = append(p, "Start is negative; playing starts at 0")
	}
	if o.Poster != "" && mediaURL(o.Poster) == "" {
		p = append(p, "Poster is not an http, https or relative URL")
	}
	if o.Title.Zero() {
		p = append(p, "Title is empty, so the play link does not say what plays")
	}
	return p
}

var (
	embedPlay = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: absolute; inset: 0; display: grid; place-items: center; box-sizing: border-box; color: var(--fw-fg); text-decoration: none; background: var(--fw-surface-elev); border-radius: inherit"), ds.FocusRing)
	}}
	embedPoster = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover"))
	}}
	embedMark = ds.Lazy{Build: func() css.Sheet {
		// The mark is positioned so that it paints above the poster.
		return css.Style(css.Decls("position: relative; display: grid; place-items: center; box-sizing: border-box; width: var(--fw-size-play); height: var(--fw-size-play); padding-inline-start: var(--fw-space-2xs); border: var(--fw-line-default); border-radius: var(--fw-radius-full); background: var(--fw-surface); color: var(--fw-fg); font-size: var(--fw-text-lg)"))
	}}
)
