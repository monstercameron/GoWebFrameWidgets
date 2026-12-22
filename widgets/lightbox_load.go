package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
)

// lightboxView is one showing of the viewer, from opening to the end of its
// closing animation. It holds the pictures that come from a Load, so nothing
// read from the device outlives the viewer that showed it.
type lightboxView struct {
	*Lightbox
	loads []*rx.Signal[*lightboxLoad] // per picture: its load, or nil before one starts; a nil signal for a picture with a Src
}

// lightboxLoad is one call of a picture's Load. The call runs in a scope of its
// own, which owns the URL made in it: disposing the scope cancels a call under
// way, drops its result and revokes the URL, also one made after the disposal.
type lightboxLoad struct {
	owner *rx.Owner
	url   *rx.Resource[h.PreviewURL]
	drawn *rx.Signal[int] // what the browser made of the URL: lightboxLoading, lightboxReady or lightboxFailed
}

// newView prepares a showing of the viewer in the scope of ctx. The loads start
// in an effect, so Load never runs on the server.
func (l *Lightbox) newView(ctx context.Context) *lightboxView {
	v := &lightboxView{Lightbox: l, loads: make([]*rx.Signal[*lightboxLoad], len(l.opts.Images))}
	fromDevice := false
	for i, img := range l.opts.Images {
		if img.Load != nil {
			v.loads[i], fromDevice = rx.New[*lightboxLoad](nil), true
		}
	}
	if !fromDevice {
		return v
	}
	last := -1
	rx.Effect(ctx, func(_ context.Context, t *rx.Track) {
		cur, _ := l.at(t)
		ready := v.pictureState(t, cur) == lightboxReady
		entered := cur != last
		last = cur
		v.follow(ctx, cur, entered, ready)
	})
	return v
}

// follow keeps the loads of picture cur and its neighbours and releases the
// rest. The neighbours start once cur is ready, as they do for a Src. A picture
// that failed is tried again when the viewer comes back to it.
func (v *lightboxView) follow(ctx context.Context, cur int, entered, ready bool) {
	near := v.neighbours(cur)
	for i, load := range v.loads {
		if load == nil || load.Peek() == nil {
			continue
		}
		retry := i == cur && entered && load.Peek().state(rx.Untracked()) == lightboxFailed
		if retry || (i != cur && !containsInt(near, i)) {
			old := load.Peek()
			load.Set(nil)
			old.owner.Dispose()
		}
	}
	v.start(ctx, cur)
	if ready {
		for _, i := range near {
			v.start(ctx, i)
		}
	}
}

// start calls the Load of picture i unless it has none or is loaded already.
func (v *lightboxView) start(ctx context.Context, i int) {
	load := v.loads[i]
	if load == nil || load.Peek() != nil {
		return
	}
	parent, ok := rx.OwnerFromContext(ctx)
	if !ok {
		return
	}
	owner := parent.NewChild()
	load.Set(&lightboxLoad{owner: owner, url: rx.NewResource(rx.WithOwner(ctx, owner), v.opts.Images[i].Load), drawn: rx.New(lightboxLoading)})
}

// state is how far the picture has come. A nil load has not started. A Load
// that returns no error and no URL has nothing to show, which is a failure.
func (d *lightboxLoad) state(t *rx.Track) int {
	if d == nil {
		return lightboxLoading
	}
	switch d.url.State(t) {
	case rx.ResourceErrored:
		return lightboxFailed
	case rx.ResourceReady:
		if d.url.Get(t).IsZero() {
			return lightboxFailed
		}
		return d.drawn.Get(t)
	}
	return lightboxLoading
}

// pictureState is the state of picture i, whichever way it is loaded.
func (v *lightboxView) pictureState(t *rx.Track, i int) int {
	if load := v.loads[i]; load != nil {
		return load.Get(t).state(t)
	}
	return v.state[i].Get(t)
}

// preview is the URL that the Load of picture i returned, zero until it has.
func (v *lightboxView) preview(t *rx.Track, i int) h.PreviewURL {
	if d := v.loads[i].Get(t); d != nil {
		return d.url.Get(t)
	}
	return h.PreviewURL{}
}

// hiddenPreview is the hidden copy of a loaded picture. It tells when the
// browser has the picture, or that it cannot show it.
func (v *lightboxView) hiddenPreview(i int) h.Node {
	return h.Key(func(t *rx.Track) h.PreviewURL { return v.preview(t, i) }, func(_ context.Context, p h.PreviewURL) h.Node {
		d := v.loads[i].Peek()
		if p.IsZero() || d == nil {
			return h.None()
		}
		return h.ImagePreview(p, "", v.imageOpts(v.opts.Images[i], false, h.Attr("hidden", ""),
			h.On("load", func(h.Event) { d.drawn.Set(lightboxReady) }), h.On("error", func(h.Event) { d.drawn.Set(lightboxFailed) }))...)
	})
}
