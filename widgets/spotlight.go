package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// spotRingAttr is the attribute that rings a control. ds.Globals draws the
// outline while it is "on".
const spotRingAttr = "spot-ring"

// SpotlightOpts parameterises a Spotlight. ID, Mode and Attrs of Common apply to
// the note.
type SpotlightOpts struct {
	kit.Common
}

// Spotlight points at a control that is already on the page. Target puts the
// spotlight on the control, Point scrolls to it, rings it and shows a note, and
// Note renders the note once in the shell. Nothing is covered or blocked, and
// focus stays where it is. Clear, a press on the pointed control, and a change
// of route take the ring and the note down.
type Spotlight struct {
	o       SpotlightOpts
	ctx     context.Context
	prefix  string
	current *rx.Signal[string] // the ID last pointed at, "" when clear
	shown   *rx.Signal[uint64] // the revision of the note on screen, 0 when none
	text    kit.Text           // the note for shown
	seq     uint64             // the last revision handed out
	ring    *h.ElRef           // the control that is ringed
	mounted map[string][]*h.ElRef
	route   string // the path the shell last rendered at
	routed  bool   // the shell has rendered once
}

// spotNote is one note on screen. Each Point makes a new one, so the note is a
// new node in the status region and is announced even when its words repeat.
type spotNote struct {
	rev  uint64
	text kit.Text
}

var spotlightDock = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("position: fixed; inset-inline: var(--fw-space-md); inset-block-end: calc(max(var(--fw-space-md), env(safe-area-inset-bottom)) + var(--w-bottom-bar-space, var(--fw-inset-bar))); z-index: var(--fw-z-toast); display: flex; justify-content: center; font-family: var(--fw-font-body); font-size: var(--c-text); pointer-events: none"))
}}

var spotlightCard = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; align-items: center; gap: var(--fw-space-sm); max-inline-size: var(--fw-size-toast); min-inline-size: 0; pointer-events: auto"),
		css.AttrSel(`[data-on="true"]`, css.Decls("padding: var(--fw-space-sm) var(--fw-space-md); background: var(--fw-bg); color: var(--fw-fg); border: var(--fw-line-default); border-radius: var(--fw-radius-md); box-shadow: var(--fw-shadow-float)")))
}}

var spotlightText = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("flex: 1; min-inline-size: 0; overflow-wrap: break-word"))
}}

// NewSpotlight makes a spotlight owned by ctx. Render its Note once in the shell.
func NewSpotlight(ctx context.Context, o SpotlightOpts) *Spotlight {
	return &Spotlight{o: o, ctx: ctx, prefix: o.ElementID(ctx, "spotlight"),
		current: rx.New(""), shown: rx.New(uint64(0)), mounted: map[string][]*h.ElRef{}}
}

// Target puts the spotlight on a control that is already on the page. Pass it
// in the control's Common.Attrs. When several controls carry one ID, Point uses
// the first of them in the document.
func (s *Spotlight) Target(id string) h.Item {
	if ds.Dev && id == "" {
		ds.Warn("widgets.Spotlight: Target needs an ID, so Point has nothing to find.")
	}
	return h.Group(
		h.Attr("data-spot-target", id),
		h.OnMount(func(_ context.Context, el *h.ElRef) {
			s.forget(id)
			s.mounted[id] = append(s.mounted[id], el)
		}),
		h.Click(func() {
			if id != "" && s.current.Peek() == id {
				s.Clear()
			}
		}))
}

// Point scrolls to the control with the ID, rings it and shows note. A control
// that is not on the page gets no ring, but the note still shows, and in
// development a warning says so. Pointing again at the same control shows the
// note again and announces it again.
func (s *Spotlight) Point(id string, note kit.Text) {
	s.unring()
	s.text = note
	s.current.Set(id)
	s.seq++
	s.shown.Set(s.seq)
	el := s.find(id)
	if el == nil {
		if ds.Dev {
			ds.Warn("widgets.Spotlight: Point(" + strconv.Quote(id) + ") found no control with Target(" + strconv.Quote(id) + ") on the page, so nothing is ringed.")
		}
		return
	}
	behavior := "smooth"
	if anim.MotionPreference(s.ctx)(rx.Untracked()) {
		behavior = "instant"
	}
	el.ScrollIntoView(h.ScrollOpts{Behavior: behavior, Block: "center", Inline: "nearest"})
	el.SetData(spotRingAttr, "on")
	s.ring = el
}

// Clear takes the ring and the note down.
func (s *Spotlight) Clear() {
	s.unring()
	s.text = kit.Text{}
	s.current.Set("")
	s.shown.Set(0)
}

// Current is the ID the spotlight last pointed at, or "" when it is clear.
func (s *Spotlight) Current(t *rx.Track) string { return s.current.Get(t) }

// Node is Note with the catalogue's Close label. Render it once, in the shell.
func (s *Spotlight) Node(ctx context.Context) h.Node { return s.Note(ctx, kit.Msg("wg.close")) }

// Note is the status region and the close button. Render it once, in the shell.
// The region is always on the page, so a change of text is announced.
func (s *Spotlight) Note(ctx context.Context, closeLabel kit.Text) h.Node {
	// The shell renders again on every navigation, and the router's path getter
	// does not notify a watch that was made on an earlier render, so a route
	// change is seen here: a different path takes the ring and the note down.
	if rc := router.From(ctx); rc != nil {
		path := rc.Path(rx.Untracked())
		if s.routed && path != s.route {
			s.Clear()
		}
		s.route, s.routed = path, true
	}
	o := s.o
	on := func(t *rx.Track) string {
		if s.shown.Get(t) == 0 {
			return "false"
		}
		return "true"
	}
	status := h.Div(spotlightText.Sheet(), h.ID(s.prefix+"-status"), h.Role("status"), h.Aria("live", "polite"),
		h.ForSlice(func(t *rx.Track) []spotNote {
			rev := s.shown.Get(t)
			if rev == 0 {
				return nil
			}
			return []spotNote{{rev: rev, text: s.text}}
		}, func(n spotNote) uint64 { return n.rev }, func(a, b spotNote) bool { return a.rev == b.rev },
			func(ctx context.Context, n rx.Read[spotNote], _ rx.Read[int]) h.Node {
				return text(ctx, n.Peek().text, "span")
			}))
	card := []h.Item{spotlightCard.Sheet(), h.BindAttr("data-on", on), status,
		h.Div(h.BindBoolAttr("hidden", func(t *rx.Track) bool { return s.shown.Get(t) == 0 }),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: kit.SizeSm}, Label: closeLabel, Variant: kit.Secondary, OnClick: s.Clear}))}
	items := []h.Item{spotlightDock.Sheet(), h.Div(card...)}
	items = append(items, o.MotionItems()...)
	if o.Mode != nil {
		items = append(items, h.BindAttr("data-theme", o.Mode))
	}
	items = append(items, o.Attrs...)
	return h.Div(items...)
}

// find is the first mounted control with the ID, in the document.
func (s *Spotlight) find(id string) *h.ElRef {
	s.forget(id)
	return firstInDocument(s.mounted[id])
}

// forget drops the controls with the ID that have left the page.
func (s *Spotlight) forget(id string) {
	live := s.mounted[id][:0]
	for _, el := range s.mounted[id] {
		if el.IsConnected() {
			live = append(live, el)
		}
	}
	if len(live) == 0 {
		delete(s.mounted, id)
		return
	}
	s.mounted[id] = live
}

func (s *Spotlight) unring() {
	if s.ring != nil {
		s.ring.SetData(spotRingAttr, "")
		s.ring = nil
	}
}
