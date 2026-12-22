package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// LightboxImage is one picture shown by a Lightbox. It has a Src, or a Load for
// a picture that is on the person's own device and has no address.
//
// The viewer calls Load when it shows the picture, or preloads it as a
// neighbour, and shows the failure text when Load returns an error or a zero
// URL. Make the URL in the context Load is given, with file.PreviewURL(ctx) or
// h.NewPreviewURL(ctx, src): the viewer revokes it once the picture is neither
// shown nor a neighbour, or the viewer has closed, and calls Load again when the
// picture is needed again. It cancels that context at the same moment, so a slow
// Load can stop; a URL it still makes is revoked at once. Load runs in its own
// goroutine, may block, and never runs on the server.
//
// The default Content-Security-Policy blocks preview URLs. Pass
// app.WithImagePreviews() to the application's Handler, or add
// "img-src 'self' blob:" to a policy of your own.
type LightboxImage struct {
	Src          string                                          // Full-size source. It loads only once the viewer opens.
	Load         func(ctx context.Context) (h.PreviewURL, error) // Fetches the full size from the device, instead of Src and SrcSet.
	Thumb        string                                          // Smaller copy shown until the full size has loaded; optional.
	ThumbPreview rx.Getter[h.PreviewURL]                         // Smaller copy from the device, instead of Thumb; the application owns its URL.
	SrcSet       string                                          // Responsive candidates for the full-size source; optional.
	Alt          kit.Text                                        // Accessible description. Every picture in a viewer needs one.
	Caption      kit.Text                                        // Visible caption under the picture; the Alt text stands in when empty.
	Width        int                                             // Intrinsic width in pixels. The picture is never drawn larger than this.
	Height       int                                             // Intrinsic height in pixels.
}

// LightboxOpts parameterises Lightbox. The viewer is dark whatever the page's
// mode is, unless Mode names another.
type LightboxOpts struct {
	kit.Common
	Images   []LightboxImage
	Index    *rx.Signal[int]  // Current picture; nil keeps it inside the widget.
	Open     *rx.Signal[bool] // Whether the viewer is shown; nil keeps it inside the widget.
	NoSwipe  bool             // Turns off swiping between pictures. The buttons and keys still work.
	Preload  int              // Neighbours on each side loaded once the current picture has loaded. Zero means 1; negative means none.
	Loop     bool             // Next on the last picture goes to the first, and Previous on the first to the last.
	OnChange func(index int)  // The current picture changed, with its zero-based index.
	OnToggle func(open bool)  // The viewer was shown or hidden, whether by a press, a key or code.
}

// Lightbox is a full-screen picture viewer. Pictures open from any number of
// triggers on the page, and the viewer is rendered once with Node.
type Lightbox struct {
	opts   LightboxOpts
	index  *rx.Signal[int]
	open   *rx.Signal[bool]
	dlg    *a11y.Dialog
	state  []*rx.Signal[int] // per picture with a Src: lightboxLoading, lightboxReady or lightboxFailed
	pic    *h.ElRef          // the picture on screen, for telling a tap on it from a tap outside it
	opener *h.ElRef          // the element that opened the viewer, focused again on close
	touch  lightboxTouch
}

const (
	lightboxLoading = iota
	lightboxReady
	lightboxFailed
)

// Pointer distances in pixels: a press that moves less than lightboxTap is a
// tap, and a press that moves at least lightboxSwipe sideways is a swipe.
const (
	lightboxTap   = 8
	lightboxSwipe = 48
)

// lightboxTouch is the one pointer a viewer is tracking.
type lightboxTouch struct {
	active bool
	id     int
	kind   string
	x, y   float64
	multi  bool // a second pointer went down, so the gesture is a pinch or a multi-touch
}

// NewLightbox creates a viewer for opts.Images. Render it once per page with
// Node, and open it from any number of triggers with Trigger, Open and Close.
func NewLightbox(ctx context.Context, o LightboxOpts) *Lightbox {
	if ds.Dev {
		warn("Lightbox", o.Common, o.problems())
	}
	l := &Lightbox{opts: o, index: o.Index, open: o.Open, pic: &h.ElRef{}}
	if l.index == nil {
		l.index = rx.New(0)
	}
	if l.open == nil {
		l.open = rx.New(false)
	}
	l.state = make([]*rx.Signal[int], len(o.Images))
	for i := range l.state {
		l.state[i] = rx.New(lightboxLoading)
	}
	l.dlg = a11y.NewDialog(ctx, a11y.DialogOptions{OnOpenChange: func(v bool) {
		l.open.Set(v)
		if !v && l.opener != nil {
			if l.opener.IsConnected() {
				l.opener.Focus()
			}
			l.opener = nil
		}
		if l.opts.OnToggle != nil {
			l.opts.OnToggle(v)
		}
	}})
	rx.WatchSync(ctx, func(t *rx.Track) {
		if l.open.Get(t) {
			l.dlg.Show()
		} else {
			l.dlg.Close()
		}
	})
	return l
}

// Open shows the viewer at picture i. An index outside the pictures opens the
// nearest one. A disabled viewer stays shut.
func (l *Lightbox) Open(i int) { l.openFrom(i, nil) }

// openFrom opens picture i for the element from, which gets focus back when
// the viewer closes. Without one, the dialog's focus trap restores focus.
func (l *Lightbox) openFrom(i int, from *h.ElRef) {
	if len(l.opts.Images) == 0 || l.opts.IsDisabled(rx.Untracked()) {
		return
	}
	l.opener = from
	l.goTo(clampIndex(i, len(l.opts.Images)))
	l.open.Set(true)
}

// Close hides the viewer. Focus returns to whatever opened it.
func (l *Lightbox) Close() { l.open.Set(false) }

// Trigger renders an element that opens the viewer at picture i. It is a link
// to the full-size picture, so it still opens the picture before the client has
// loaded, and a ctrl, cmd, shift or middle click opens it in a new tab as usual.
// A picture with a Load has no address, so its trigger is a button.
func (l *Lightbox) Trigger(i int, items ...h.Item) h.Node {
	if i < 0 || i >= len(l.opts.Images) {
		if ds.Dev {
			warn("Lightbox", kit.Common{}, []string{"Trigger index " + strconv.Itoa(i) + " is outside the " + strconv.Itoa(len(l.opts.Images)) + " Images: give an index from 0 to " + strconv.Itoa(len(l.opts.Images)-1)})
		}
		return h.Span(items...)
	}
	from := &h.ElRef{}
	if l.opts.Images[i].Load != nil {
		attrs := []h.Item{lightboxTriggerButton.Sheet(), lightboxTrigger.Sheet(), h.Ref(from), h.Type("button"), h.Aria("haspopup", "dialog"),
			h.OnClick(func(h.Event) { l.openFrom(i, from) })}
		return h.Button(append(attrs, items...)...)
	}
	attrs := []h.Item{lightboxTrigger.Sheet(), h.Ref(from), h.Href(l.opts.Images[i].Src), h.Aria("haspopup", "dialog"),
		h.OnClick(func(e h.Event) {
			if e.CtrlKey() || e.MetaKey() || e.ShiftKey() || e.AltKey() || !e.IsPrimaryButton() {
				return // the browser opens the full-size picture in a tab or window
			}
			e.PreventDefault()
			l.openFrom(i, from)
		})}
	return h.A(append(attrs, items...)...)
}

// goTo moves to picture i and reports the change.
func (l *Lightbox) goTo(i int) {
	if i == l.index.Peek() {
		return
	}
	l.index.Set(i)
	if l.opts.OnChange != nil {
		l.opts.OnChange(i)
	}
}

// at is the picture on screen: the one the index names, or the nearest when an
// application's own Index is outside the pictures. ok is false without pictures.
func (l *Lightbox) at(t *rx.Track) (i int, ok bool) {
	n := len(l.opts.Images)
	return clampIndex(l.index.Get(t), n), n > 0
}

// onScreen is the picture on screen as a list, for the parts that rebuild with it.
func (l *Lightbox) onScreen(t *rx.Track) []int {
	if i, ok := l.at(t); ok {
		return []int{i}
	}
	return nil
}

// step moves by delta pictures, wrapping when Loop is set and stopping at the
// ends otherwise.
func (l *Lightbox) step(delta int) {
	n := len(l.opts.Images)
	i, ok := l.at(rx.Untracked())
	if !ok {
		return
	}
	next := i + delta
	if l.opts.Loop {
		next = (next%n + n) % n
	} else if next < 0 || next >= n {
		return
	}
	l.goTo(next)
}

// canStep reports whether a step by delta from picture cur lands on a picture.
func (l *Lightbox) canStep(cur, delta int) bool {
	next := cur + delta
	return l.opts.Loop || (next >= 0 && next < len(l.opts.Images))
}

// neighbours lists the pictures to load after picture i, nearest first.
func (l *Lightbox) neighbours(i int) []int {
	n := len(l.opts.Images)
	radius := l.opts.Preload
	if radius == 0 {
		radius = 1
	}
	var out []int
	for d := 1; d <= radius && d < n; d++ {
		for _, j := range []int{i - d, i + d} {
			if l.opts.Loop {
				j = (j%n + n) % n
			} else if j < 0 || j >= n {
				continue
			}
			if j != i && !containsInt(out, j) {
				out = append(out, j)
			}
		}
	}
	return out
}

// pointerDown starts tracking a press. A second pointer marks the gesture as a
// pinch, which never turns the picture.
func (l *Lightbox) pointerDown(e h.Event) {
	if l.touch.active {
		if e.PointerID() != l.touch.id {
			l.touch.multi = true
		}
		return
	}
	l.touch = lightboxTouch{active: true, id: e.PointerID(), kind: e.PointerType(), x: e.ClientX(), y: e.ClientY()}
}

// pointerUp decides what the press was: a tap on the backdrop closes the
// viewer, and a sideways swipe by touch or pen turns the page.
func (l *Lightbox) pointerUp(e h.Event, rtl bool) {
	p := l.touch
	if !p.active || e.PointerID() != p.id {
		return
	}
	l.touch = lightboxTouch{}
	if p.multi {
		return
	}
	dx, dy := e.ClientX()-p.x, e.ClientY()-p.y
	adx, ady := abs(dx), abs(dy)
	if adx < lightboxTap && ady < lightboxTap {
		if !l.onPicture(e.ClientX(), e.ClientY()) {
			l.dlg.Close()
		}
		return
	}
	if l.opts.NoSwipe || len(l.opts.Images) < 2 || (p.kind != "touch" && p.kind != "pen") {
		return
	}
	if adx < lightboxSwipe || adx < 2*ady {
		return
	}
	// A finger moving left reaches the next picture in a left-to-right layout,
	// and a finger moving right does in a right-to-left one.
	delta := -1
	if (dx < 0) != rtl {
		delta = 1
	}
	l.step(delta)
}

// pointerCancel drops the press without acting on it.
func (l *Lightbox) pointerCancel(h.Event) { l.touch = lightboxTouch{} }

// onPicture reports whether a point lies on the picture on screen. Before the
// picture is mounted it counts as on it, so nothing closes by accident.
func (l *Lightbox) onPicture(x, y float64) bool {
	r := l.pic.BoundingRect()
	if r.Width == 0 && r.Height == 0 {
		return true
	}
	return x >= r.Left && x <= r.Right && y >= r.Top && y <= r.Bottom
}

// key handles the navigation keys. Escape is left to the dialog's focus trap.
func (l *Lightbox) key(e h.Event, rtl bool) {
	if len(l.opts.Images) < 2 {
		return
	}
	switch e.Key() {
	case "ArrowLeft":
		l.step(map[bool]int{true: 1, false: -1}[rtl])
	case "ArrowRight":
		l.step(map[bool]int{true: -1, false: 1}[rtl])
	case "Home":
		l.goTo(0)
	case "End":
		l.goTo(len(l.opts.Images) - 1)
	default:
		return
	}
	e.PreventDefault()
}

func (o LightboxOpts) problems() []string {
	var out []string
	if len(o.Images) == 0 {
		out = append(out, "Images is empty: give the viewer at least one LightboxImage")
	}
	for i, img := range o.Images {
		n := strconv.Itoa(i)
		if img.Src == "" && img.Load == nil {
			out = append(out, "Images["+n+"] has no Src or Load")
		}
		if img.Load != nil && (img.Src != "" || img.SrcSet != "") {
			out = append(out, "Images["+n+"].Src and SrcSet are ignored with Load")
		}
		if img.ThumbPreview != nil && img.Thumb != "" {
			out = append(out, "Images["+n+"].Thumb is ignored with ThumbPreview")
		}
		if img.Alt.Zero() {
			out = append(out, "Images["+n+"] has no Alt: a picture in the viewer needs a description")
		}
	}
	return out
}

func clampIndex(i, n int) int {
	return max(0, min(i, n-1))
}

func containsInt(xs []int, x int) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
