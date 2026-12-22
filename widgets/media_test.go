//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestVideoRendersTheNativePlayer(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Video(withWidgetMessages(ctx), VideoOpts{
			Src: "/v/x.mp4", Sources: []VideoSource{{Src: "/v/x.webm", Type: "video/webm"}}, Poster: "/v/x.jpg",
			Tracks: []VideoTrack{{Src: "/v/en.vtt", Lang: "en", Label: kit.Lit("English"), Default: true}},
			Title:  kit.Lit("Field recording"),
		})
	})
	html := dom.HTML()
	for _, want := range []string{
		`<video`, `controls`, `preload="metadata"`, `playsinline`, `aria-label="Field recording"`,
		`<source src="/v/x.mp4"`, `<source src="/v/x.webm" type="video/webm"`,
		`<track default="" kind="captions" label="English" src="/v/en.vtt" srclang="en"`,
		`poster="/v/x.jpg"`, `download="" href="/v/x.mp4"`, `Download the video`,
		`data-aspect="16x9"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("the player has no %q; got %s", want, html)
		}
	}
}

func TestVideoDropsUnsafeURLs(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Video(withWidgetMessages(ctx), VideoOpts{
			Src: "javascript:alert(1)", Poster: "data:text/html,x", Title: kit.Lit("Bad"),
			Sources: []VideoSource{{Src: "vbscript:x", Type: "video/mp4"}},
			Tracks:  []VideoTrack{{Src: "data:text/vtt,x", Kind: TrackCaptions}},
		})
	})
	html := dom.HTML()
	for _, bad := range []string{"javascript:", "vbscript:", "data:text", "<source", "<track", "poster="} {
		if strings.Contains(html, bad) {
			t.Errorf("the player carries %q; got %s", bad, html)
		}
	}
}

func TestVideoAspectsUseTheirTokens(t *testing.T) {
	for _, tt := range []struct {
		aspect VideoAspect
		want   string
	}{
		{Aspect16x9, "16x9"}, {Aspect9x16, "9x16"}, {Aspect1x1, "1x1"}, {Aspect4x3, "4x3"},
	} {
		dom := testkit.Mount(t, func(ctx context.Context) h.Node {
			return Video(withWidgetMessages(ctx), VideoOpts{Src: "/v.mp4", Aspect: tt.aspect, Title: kit.Lit("v")})
		})
		if got := tt.aspect.aspectName(); got != tt.want {
			t.Errorf("aspect %d: got %q, want %q", tt.aspect, got, tt.want)
		}
		if !strings.Contains(dom.HTML(), `data-aspect="`+tt.want+`"`) {
			t.Errorf("aspect %d: the frame does not say data-aspect=%q", tt.aspect, tt.want)
		}
	}
}

func TestVideoProblems(t *testing.T) {
	captions := []VideoTrack{{Src: "/c.vtt", Kind: TrackCaptions}}
	for name, tt := range map[string]struct {
		opts VideoOpts
		want string // "" means no problem at all
	}{
		"nothing to play":          {VideoOpts{Title: kit.Lit("t"), Tracks: captions}, "nothing to play"},
		"unsafe src":               {VideoOpts{Src: "javascript:x", Title: kit.Lit("t"), Tracks: captions}, "Src is not"},
		"unsafe source":            {VideoOpts{Src: "/a.mp4", Sources: []VideoSource{{Src: "javascript:x"}}, Title: kit.Lit("t"), Tracks: captions}, "Sources[0]"},
		"no title":                 {VideoOpts{Src: "/a.mp4", Tracks: captions}, "accessible name"},
		"no captions":              {VideoOpts{Src: "/a.mp4", Title: kit.Lit("t")}, "no captions track"},
		"subtitles are not enough": {VideoOpts{Src: "/a.mp4", Title: kit.Lit("t"), Tracks: []VideoTrack{{Src: "/s.vtt", Kind: TrackSubtitles}}}, "no captions track"},
		"bad aspect":               {VideoOpts{Src: "/a.mp4", Title: kit.Lit("t"), Tracks: captions, Aspect: 9}, "Aspect is not"},
		"correct use":              {VideoOpts{Src: "/a.mp4", Title: kit.Lit("t"), Tracks: captions}, ""},
	} {
		got := tt.opts.problems()
		if tt.want == "" {
			if len(got) != 0 {
				t.Errorf("%s: got %q, want no problems", name, got)
			}
			continue
		}
		if !strings.Contains(strings.Join(got, "; "), tt.want) {
			t.Errorf("%s: got %q, want it to mention %q", name, got, tt.want)
		}
	}
}

func TestVideoEventsReachTheCallbacks(t *testing.T) {
	var played, paused, ended int
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Video(withWidgetMessages(ctx), VideoOpts{Src: "/a.mp4", Title: kit.Lit("t"), Tracks: []VideoTrack{{Src: "/c.vtt"}},
			OnPlay: func() { played++ }, OnPause: func() { paused++ }, OnEnded: func() { ended++ }})
	})
	video := dom.QueryAll("video")[0]
	video.DispatchEventData("play", testkit.EventData{})
	video.DispatchEventData("pause", testkit.EventData{})
	video.DispatchEventData("ended", testkit.EventData{})
	if played != 1 || paused != 1 || ended != 1 {
		t.Errorf("got play %d pause %d ended %d, want 1 each", played, paused, ended)
	}
}

func TestEmbedFacadeMakesNoProviderRequest(t *testing.T) {
	for _, tt := range []struct {
		name string
		opts EmbedOpts
		want []string
	}{
		{"youtube", EmbedOpts{Provider: YouTube, ID: "jNQXAC9IVRw", Start: 42, Title: kit.Lit("Me at the zoo")},
			[]string{`href="https://www.youtube.com/watch?v=jNQXAC9IVRw&amp;t=42s"`, `aria-label="Play Me at the zoo, from YouTube"`}},
		{"vimeo", EmbedOpts{Provider: Vimeo, ID: "76979871", Start: 5, Title: kit.Lit("Talk")},
			[]string{`href="https://vimeo.com/76979871#t=5s"`, `aria-label="Play Talk, from Vimeo"`}},
		{"untitled", EmbedOpts{Provider: YouTube, ID: "jNQXAC9IVRw"}, []string{`aria-label="Play video, from YouTube"`}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dom := testkit.Mount(t, func(ctx context.Context) h.Node { return Embed(withWidgetMessages(ctx), tt.opts) })
			html := dom.HTML()
			for _, want := range tt.want {
				if !strings.Contains(html, want) {
					t.Errorf("got %s, want %q", html, want)
				}
			}
			for _, banned := range []string{"<iframe", "youtube-nocookie", "player.vimeo", "<img", "<script"} {
				if strings.Contains(html, banned) {
					t.Errorf("before play the page has %q", banned)
				}
			}
		})
	}
}

func TestEmbedPressSwapsInThePlayer(t *testing.T) {
	var played int
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Embed(withWidgetMessages(ctx), EmbedOpts{Provider: YouTube, ID: "jNQXAC9IVRw", Start: 42, Title: kit.Lit("Me at the zoo"), OnPlay: func() { played++ }})
	})
	link := dom.QueryAll("a")[0]
	if prevented := link.DispatchEventData("click", testkit.EventData{}); !prevented {
		t.Error("a plain press did not prevent the link's navigation")
	}
	html := dom.HTML()
	if played != 1 {
		t.Errorf("OnPlay ran %d times, want 1", played)
	}
	for _, want := range []string{`src="https://www.youtube-nocookie.com/embed/jNQXAC9IVRw?autoplay=1&amp;start=42"`, `title="Me at the zoo"`,
		`allow="autoplay; fullscreen; picture-in-picture; encrypted-media"`, "allowfullscreen", `referrerpolicy="strict-origin-when-cross-origin"`} {
		if !strings.Contains(html, want) {
			t.Errorf("the player has no %q; got %s", want, html)
		}
	}
	if strings.Contains(html, "<a ") {
		t.Error("the link is still there after the press")
	}
}

func TestEmbedModifiedPressLeavesTheLink(t *testing.T) {
	for _, data := range []testkit.EventData{{CtrlKey: true}, {MetaKey: true}, {ShiftKey: true}, {AltKey: true}, {Button: 1}} {
		played := 0
		dom := testkit.Mount(t, func(ctx context.Context) h.Node {
			return Embed(withWidgetMessages(ctx), EmbedOpts{Provider: YouTube, ID: "jNQXAC9IVRw", Title: kit.Lit("t"), OnPlay: func() { played++ }})
		})
		if prevented := dom.QueryAll("a")[0].DispatchEventData("click", data); prevented {
			t.Errorf("%+v: the browser's own click was prevented, so the tab does not open", data)
		}
		if played != 0 || strings.Contains(dom.HTML(), "iframe") {
			t.Errorf("%+v: the player started on a modified click", data)
		}
	}
}

func TestEmbedInvalidIDRendersNoPlayer(t *testing.T) {
	for _, opts := range []EmbedOpts{
		{Provider: YouTube, ID: `x"><script>alert(1)</script>`, Title: kit.Lit("t")},
		{Provider: YouTube, ID: "jNQXAC9IV", Title: kit.Lit("t")},
		{Provider: Vimeo, ID: "76979871/abc", Title: kit.Lit("t")},
		{Provider: Vimeo, ID: "", Title: kit.Lit("t")},
		{Provider: "dailymotion", ID: "x1y2z3", Title: kit.Lit("t")},
	} {
		dom := testkit.Mount(t, func(ctx context.Context) h.Node { return Embed(withWidgetMessages(ctx), opts) })
		html := dom.HTML()
		for _, banned := range []string{"<a ", "<iframe", "<script", "href="} {
			if strings.Contains(html, banned) {
				t.Errorf("%+v: the page has %q; got %s", opts, banned, html)
			}
		}
		if !strings.Contains(html, `data-state="unavailable"`) {
			t.Errorf("%+v: no unavailable state", opts)
		}
	}
}

func TestEmbedFrameEscapesTheTitle(t *testing.T) {
	frame, ok := embedFrame(YouTube, "jNQXAC9IVRw", 0, `"><img src=x onerror=alert(1)><iframe srcdoc='x'>`)
	if !ok {
		t.Fatal("a valid ID was refused")
	}
	got := frame.String()
	for _, banned := range []string{"<img", "<iframe srcdoc", `" onerror`} {
		if strings.Contains(got, banned) {
			t.Errorf("the frame carries %q; got %s", banned, got)
		}
	}
	if !strings.Contains(got, `title="&quot;&gt;&lt;img`) {
		t.Errorf("the title is not escaped; got %s", got)
	}
	if strings.Count(got, "<iframe") != 1 || strings.Count(got, "</iframe>") != 1 {
		t.Errorf("the frame is not one iframe; got %s", got)
	}
}

func TestEmbedFrameRefusesBadIDs(t *testing.T) {
	for _, tt := range []struct {
		p  EmbedProvider
		id string
		ok bool
	}{
		{YouTube, "jNQXAC9IVRw", true},
		{YouTube, "abc-_DEF123", true},
		{YouTube, "jNQXAC9IV", false},
		{YouTube, "jNQXAC9IVRwX", false},
		{YouTube, `jNQX"onload=x`, false},
		{YouTube, "jNQXAC9IV/.", false},
		{Vimeo, "76979871", true},
		{Vimeo, "76979871a", false},
		{Vimeo, "", false},
		{Vimeo, strings.Repeat("9", 21), false},
		{"", "76979871", false},
	} {
		frame, ok := embedFrame(tt.p, tt.id, 0, "t")
		if ok != tt.ok {
			t.Errorf("%s %q: got ok=%v, want %v", tt.p, tt.id, ok, tt.ok)
		}
		if !ok && frame.String() != "" {
			t.Errorf("%s %q: a refused ID still produced %q", tt.p, tt.id, frame.String())
		}
	}
}

func TestEmbedURLsCarryTheStart(t *testing.T) {
	for _, tt := range []struct {
		p          EmbedProvider
		id         string
		start      int
		watch, src string
	}{
		{YouTube, "jNQXAC9IVRw", 0, "https://www.youtube.com/watch?v=jNQXAC9IVRw", "https://www.youtube-nocookie.com/embed/jNQXAC9IVRw?autoplay=1"},
		{YouTube, "jNQXAC9IVRw", 42, "https://www.youtube.com/watch?v=jNQXAC9IVRw&t=42s", "https://www.youtube-nocookie.com/embed/jNQXAC9IVRw?autoplay=1&start=42"},
		{Vimeo, "76979871", 0, "https://vimeo.com/76979871", "https://player.vimeo.com/video/76979871?autoplay=1&dnt=1"},
		{Vimeo, "76979871", 5, "https://vimeo.com/76979871#t=5s", "https://player.vimeo.com/video/76979871?autoplay=1&dnt=1#t=5s"},
		{Vimeo, "76979871", -3, "https://vimeo.com/76979871", "https://player.vimeo.com/video/76979871?autoplay=1&dnt=1"},
	} {
		if got := tt.p.watchURL(tt.id, tt.start); got != tt.watch {
			t.Errorf("%s watch %d: got %q, want %q", tt.p, tt.start, got, tt.watch)
		}
		if got := tt.p.frameSrc(tt.id, tt.start); got != tt.src {
			t.Errorf("%s src %d: got %q, want %q", tt.p, tt.start, got, tt.src)
		}
	}
}

func TestEmbedProblems(t *testing.T) {
	for name, tt := range map[string]struct {
		opts EmbedOpts
		want string
	}{
		"unknown provider": {EmbedOpts{ID: "jNQXAC9IVRw", Title: kit.Lit("t")}, "Provider is not"},
		"bad id":           {EmbedOpts{Provider: YouTube, ID: "short", Title: kit.Lit("t")}, "not a valid YouTube"},
		"negative start":   {EmbedOpts{Provider: YouTube, ID: "jNQXAC9IVRw", Start: -1, Title: kit.Lit("t")}, "Start is negative"},
		"no title":         {EmbedOpts{Provider: YouTube, ID: "jNQXAC9IVRw"}, "Title is empty"},
		"unsafe poster":    {EmbedOpts{Provider: Vimeo, ID: "76979871", Title: kit.Lit("t"), Poster: "javascript:x"}, "Poster is not"},
		"correct use":      {EmbedOpts{Provider: Vimeo, ID: "76979871", Title: kit.Lit("t"), Poster: "/p.jpg"}, ""},
	} {
		got := strings.Join(tt.opts.problems(), "; ")
		if tt.want == "" {
			if got != "" {
				t.Errorf("%s: got %q, want no problems", name, got)
			}
			continue
		}
		if !strings.Contains(got, tt.want) {
			t.Errorf("%s: got %q, want it to mention %q", name, got, tt.want)
		}
	}
}
