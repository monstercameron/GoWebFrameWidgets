package charts

import (
	"slices"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/web/graphics"
)

// stage is the marks of one mounted chart. It writes the differences between the
// marks on screen and those of a new model to the elements, and moves what can
// move from where it is now. The elements are the ones the framework rendered; new
// ones are made here (FW-060 in FRAMEWORK_ERRORS.md).
type stage struct {
	root    *shown
	sched   *graphics.FrameScheduler
	stop    func()
	moves   []move
	broken  bool    // a path has no way to its new shape
	entered bool    // the entrance is over
	elapsed float64 // ms
	length  float64 // ms
	seen    map[string]bool
	fresh   []css.Sheet // styles that no earlier mark used, for the frame to register
	frame   func(by float64)
}

// shown is a mark on screen: its element and the values the element has now, which
// differ from the model's while the mark moves.
type shown struct {
	mark  *mark
	class string
	el    elem
	attrs []attr
	kids  []*shown
	found bool // kids holds the elements inside
}

// move is one attribute on its way.
type move struct {
	on       *shown
	attr     int
	from, to attr
}

// newStage takes over the elements inside root, which show marks.
func newStage(root elem, marks []*mark, frame func(by float64)) *stage {
	s := &stage{root: &shown{mark: &mark{tag: "g", kids: marks}, el: root}, sched: graphics.NewFrameScheduler(), seen: map[string]bool{}, frame: frame}
	s.root.mark.styles(s.seen)
	return s
}

// styles notes the style of every mark in the tree.
func (m *mark) styles(seen map[string]bool) {
	seen[m.class()] = true
	for _, k := range m.kids {
		k.styles(seen)
	}
}

// close stops the motion for good.
func (s *stage) close() { s.sched.Close() }

// update shows other marks. Marks that move start from where they are now, so an
// update in the middle of a motion changes its aim. A length of zero jumps, and so
// does a drawing with a path that has other points. It
// reports whether the elements were the expected ones; if not, nothing useful is
// on screen and the caller has to render the chart again. frames asks for the
// frames of a motion even if no mark moves.
func (s *stage) update(marks []*mark, length time.Duration, frames bool) bool {
	s.moves, s.broken = s.moves[:0], false
	if !s.children(s.root, marks, length > 0, false) {
		return false
	}
	s.elapsed, s.length = 0, float64(length)/float64(time.Millisecond)
	if s.broken {
		// The marks of a line that jumps, and what stands on it, go with it.
		s.finish()
	} else if len(s.moves) == 0 && !frames {
		s.halt()
	} else if s.stop == nil {
		s.stop = s.sched.Subscribe(s.tick)
	}
	return true
}

// moving reports whether marks are on their way.
func (s *stage) moving() bool { return s.stop != nil }

func (s *stage) halt() {
	if s.stop != nil {
		s.stop()
		s.stop = nil
	}
}

// finish puts everything where it is going.
func (s *stage) finish() {
	s.halt()
	s.elapsed = s.length
	s.place(1)
}

func (s *stage) tick(ms float64) bool {
	s.elapsed += ms
	if s.elapsed >= s.length {
		s.stop = nil
		s.place(1)
		return false
	}
	s.place(anim.EaseOutCubic(s.elapsed / s.length))
	return true
}

// place draws the marks a fraction of their way.
func (s *stage) place(by float64) {
	for _, m := range s.moves {
		now := m.to
		if by < 1 {
			now, _ = m.from.toward(m.to, by)
		}
		if now.value != m.on.attrs[m.attr].value {
			m.on.el.set(now.name, now.value)
		}
		m.on.attrs[m.attr] = now
	}
	if by >= 1 {
		s.moves = s.moves[:0]
	}
	if s.frame != nil {
		s.frame(by)
	}
}

// id is what a mark is matched by among its siblings.
func (m *mark) id() [2]string {
	if m.key != "" {
		return [2]string{m.tag, "=" + m.key}
	}
	return [2]string{m.tag, m.class()}
}

// adopt finds the elements inside on, and reports whether they are the expected
// ones.
func (on *shown) adopt() bool {
	if on.found {
		return true
	}
	els := on.el.children()
	if len(els) != len(on.mark.kids) {
		return false
	}
	on.kids = make([]*shown, len(els))
	for i, k := range on.mark.kids {
		on.kids[i] = &shown{mark: k, class: k.class(), el: els[i], attrs: append([]attr(nil), k.attrs...)}
	}
	on.found = true
	return true
}

// enter ends the entrance for good. A browser would play it again for an element
// that is put in another place, or shown after it was hidden.
func (s *stage) enter() {
	if s.entered || !s.root.adopt() {
		return
	}
	s.entered = true
	for _, k := range s.root.kids {
		if k.mark.draws {
			k.el.unset("data-enter")
		}
	}
}

// watchEntrance ends the entrance if nothing plays once the page has drawn a frame.
// On a page from a server it can be over before the chart is mounted, so that
// nobody hears of its end.
func (s *stage) watchEntrance() {
	s.sched.Subscribe(func(float64) bool {
		if !s.entered && s.root.adopt() && !slices.ContainsFunc(s.root.kids, func(k *shown) bool { return k.mark.draws && k.el.entering() }) {
			s.enter()
		}
		return false
	})
}

// children makes the elements inside on those of marks, in their order.
func (s *stage) children(on *shown, marks []*mark, animate, moves bool) bool {
	if !on.adopt() {
		return false
	}
	old := on.kids
	next := make([]*shown, len(marks))
	was := make([]int, len(marks)) // the place each kept mark had, or -1
	same := 0
	for same < len(marks) && same < len(old) && old[same].mark.id() == marks[same].id() {
		next[same], was[same] = old[same], same
		same++
	}
	if same < len(marks) || same < len(old) {
		left := make(map[[2]string][]int, len(old)-same)
		for i := same; i < len(old); i++ {
			id := old[i].mark.id()
			left[id] = append(left[id], i)
		}
		for i := same; i < len(marks); i++ {
			id := marks[i].id()
			was[i] = -1
			if at := left[id]; len(at) > 0 {
				next[i], was[i] = old[at[0]], at[0]
				left[id] = at[1:]
			}
		}
		for _, at := range left {
			for _, i := range at {
				old[i].el.remove()
			}
		}
	}
	for i, m := range marks {
		if next[i] == nil {
			next[i] = s.create(on.el, m)
		} else if !s.apply(next[i], m, animate, moves || m.moves) {
			return false
		}
	}
	// Only the marks that are not in their old order among each other move in the
	// document.
	stays := make([]bool, len(next))
	last := -1
	for i, k := range was {
		if k > last {
			stays[i], last = true, k
		}
	}
	for i := len(next) - 1; i >= 0; i-- {
		if stays[i] {
			continue
		}
		if was[i] >= 0 {
			s.enter()
		}
		var before *elem
		if i+1 < len(next) {
			before = &next[i+1].el
		}
		on.el.insert(next[i].el, before)
	}
	on.kids = next
	return true
}

// apply writes what differs between a mark on screen and its new description.
func (s *stage) apply(on *shown, m *mark, animate, moves bool) bool {
	if class := m.class(); class != on.class {
		s.style(m)
		on.class = class
		on.el.set("class", class)
	}
	if m.text != on.mark.text {
		on.el.text(m.text)
	}
	attrs := make([]attr, len(m.attrs))
	kept := 0
	for i, to := range m.attrs {
		at := i
		if at >= len(on.attrs) || on.attrs[at].name != to.name {
			at = on.find(to.name)
		}
		attrs[i] = to
		if at < 0 {
			on.el.set(to.name, to.value)
			continue
		}
		kept++
		from := on.attrs[at]
		if from.value == to.value {
			continue
		}
		if animate && moves {
			from.shape, to.shape = from.shaped(), to.shaped()
			if from.movable(to) {
				attrs[i] = from
				s.moves = append(s.moves, move{on: on, attr: i, from: from, to: to})
				continue
			}
			s.broken = s.broken || to.name == "d"
		}
		on.el.set(to.name, to.value)
	}
	if kept < len(on.attrs) {
		for _, a := range on.attrs {
			if m.find(a.name) < 0 {
				on.el.unset(a.name)
			}
		}
	}
	on.attrs = attrs
	if len(on.mark.kids) > 0 || len(m.kids) > 0 {
		if !s.children(on, m.kids, animate, moves) {
			return false
		}
	}
	on.mark = m
	return true
}

func (on *shown) find(name string) int { return findAttr(on.attrs, name) }
func (m *mark) find(name string) int   { return findAttr(m.attrs, name) }

func findAttr(list []attr, name string) int {
	for i, a := range list {
		if a.name == name {
			return i
		}
	}
	return -1
}

// create makes the element of a new mark and everything inside it. The caller
// puts it in its place.
func (s *stage) create(near elem, m *mark) *shown {
	on := &shown{mark: m, class: m.class(), el: near.create(m.tag), attrs: append([]attr(nil), m.attrs...), found: true}
	if on.class != "" {
		s.style(m)
		on.el.set("class", on.class)
	}
	for _, a := range m.attrs {
		on.el.set(a.name, a.value)
	}
	if m.text != "" {
		on.el.text(m.text)
	}
	for _, k := range m.kids {
		kid := s.create(near, k)
		on.el.insert(kid.el, nil)
		on.kids = append(on.kids, kid)
	}
	return on
}

// style notes a style that the page may not have yet.
func (s *stage) style(m *mark) {
	if class := m.class(); class != "" && !s.seen[class] {
		s.seen[class] = true
		s.fresh = append(s.fresh, m.sheet)
	}
}
