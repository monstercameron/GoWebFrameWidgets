//go:build !js || !wasm

package charts

import (
	"testing"
	"time"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// screen is a stage over elements in memory that show marks.
func screen(marks ...*mark) (*stage, *fakeElem) {
	root := &fakeElem{tag: "g", attrs: map[string]string{}}
	s := &stage{}
	for _, m := range marks {
		root.insert(fakeOf(m), nil)
	}
	*s = *newStage(elem{root}, marks, nil)
	return s, root
}

func fakeOf(m *mark) elem {
	e := elem{&fakeElem{tag: m.tag, content: m.text, attrs: map[string]string{}}}
	if c := m.class(); c != "" {
		e.attrs["class"] = c
	}
	for _, a := range m.attrs {
		e.attrs[a.name] = a.value
	}
	for _, k := range m.kids {
		e.insert(fakeOf(k), nil)
	}
	return e
}

// run lets ms pass for the marks that are on their way.
func (s *stage) run(ms float64) {
	if s.moving() && !s.tick(ms) {
		s.stop = nil
	}
}

func (e *fakeElem) total() int {
	n := e.writes
	for _, k := range e.kids {
		n += k.total()
	}
	return n
}

// differ reports how the elements differ from the ones of a fresh render.
func differ(t *testing.T, got, want *fakeElem) {
	t.Helper()
	if got.tag != want.tag || got.content != want.content || len(got.kids) != len(want.kids) {
		t.Fatalf("got <%s> %q with %d inside, want <%s> %q with %d", got.tag, got.content, len(got.kids), want.tag, want.content, len(want.kids))
	}
	if len(got.attrs) != len(want.attrs) {
		t.Errorf("<%s> has attributes %v, want %v", got.tag, got.attrs, want.attrs)
	}
	for k, v := range want.attrs {
		if got.attrs[k] != v {
			t.Errorf("<%s> %s = %q, want %q", got.tag, k, got.attrs[k], v)
		}
	}
	for i := range got.kids {
		differ(t, got.kids[i], want.kids[i])
	}
}

func bars(keys string, height float64) []*mark {
	var out []*mark
	for i, k := range keys {
		out = append(out, mGroup(markKey(string(k)), moving, mRect(atf("x", float64(i)*10), atf("height", height))))
	}
	return out
}

const beat = 100 * time.Millisecond

func TestStageKeepsTheElementsOfKeyedMarks(t *testing.T) {
	for _, tc := range []struct{ name, from, to string }{
		{"same", "abc", "abc"}, {"reverse", "abcd", "dcba"}, {"insert", "ac", "abc"}, {"remove", "abc", "ac"},
		{"mixed", "abcdef", "fbxcya"}, {"all new", "ab", "cd"}, {"from nothing", "", "ab"}, {"to nothing", "ab", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, root := screen(bars(tc.from, 5)...)
			was := map[rune]*fakeElem{}
			for i, k := range tc.from {
				was[k] = root.kids[i]
			}
			if !s.update(bars(tc.to, 9), beat, false) {
				t.Fatal("the stage gave up")
			}
			s.run(1000)
			_, fresh := screen(bars(tc.to, 9)...)
			differ(t, root, fresh)
			for i, k := range tc.to {
				if e := was[k]; e != nil && root.kids[i] != e {
					t.Errorf("mark %c is another element", k)
				}
			}
		})
	}
}

func TestStageWritesOnlyWhatDiffers(t *testing.T) {
	s, root := screen(bars("abc", 5)...)
	s.update(bars("abc", 5), beat, false)
	if n := root.total(); n != 0 || s.moving() {
		t.Errorf("the same marks wrote %d times and moving = %v, want nothing", n, s.moving())
	}
	s.update(bars("abc", 6), 0, false)
	if n := root.total(); n != 3 {
		t.Errorf("three new heights wrote %d times, want 3", n)
	}
}

func TestStageMovesFromWhereTheMarkIs(t *testing.T) {
	s, root := screen(bars("a", 0)...)
	height := func() float64 { return attrFloat(t, root.kids[0].kids[0].attrs["height"]) }
	s.update(bars("a", 100), beat, false)
	if got := height(); got != 0 {
		t.Errorf("height = %v before the first frame, want 0", got)
	}
	s.run(50)
	mid := height()
	if mid <= 0 || mid >= 100 {
		t.Fatalf("height = %v half way, want it between 0 and 100", mid)
	}
	// A new target in the middle starts here and takes the whole time.
	s.update(bars("a", 0), beat, false)
	if got := height(); got != mid {
		t.Errorf("height = %v after a new target, want %v", got, mid)
	}
	s.run(1)
	if got := height(); got > mid || got < mid*0.8 {
		t.Errorf("height = %v one frame later, want a little below %v", got, mid)
	}
	s.run(100)
	if got := height(); got != 0 || s.moving() {
		t.Errorf("height = %v and moving = %v at the end, want 0 at rest", got, s.moving())
	}
}

func TestStageJumps(t *testing.T) {
	plain := func(v float64) []*mark { return []*mark{mLine(atf("x1", v)), mGroup(moving, mRect(atf("x", 0)))} }
	line := func(n int) []*mark {
		return []*mark{mPath(moving, at("d", linePath(make([]pt, n), CurveLinear)))}
	}
	for _, tc := range []struct {
		name     string
		from, to []*mark
		length   time.Duration
	}{
		{"no motion", bars("a", 1), bars("a", 9), 0},
		{"a mark that does not move", plain(1), plain(9), beat},
		{"a line with more points", line(3), line(5), beat},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, root := screen(tc.from...)
			s.update(tc.to, tc.length, false)
			_, fresh := screen(tc.to...)
			differ(t, root, fresh)
			if s.moving() {
				t.Error("something is still on its way")
			}
		})
	}
	t.Run("what stands on a line that jumps", func(t *testing.T) {
		s, root := screen(append(line(3), bars("a", 1)...)...)
		to := append(line(5), bars("a", 9)...)
		s.update(to, beat, true)
		_, fresh := screen(to...)
		differ(t, root, fresh)
		if s.moving() {
			t.Error("the mark is still on its way")
		}
	})
	t.Run("finish", func(t *testing.T) {
		s, root := screen(bars("a", 1)...)
		s.update(bars("a", 9), beat, false)
		s.run(20)
		s.finish()
		_, fresh := screen(bars("a", 9)...)
		differ(t, root, fresh)
	})
}

func TestStageChangesAttributesTextAndStyle(t *testing.T) {
	from := []*mark{txt(st(chTick.Sheet()), 1, 2, "start", "one", at("data-old", "x")), mPath(st(chLine.Sheet()), at("d", "M0 0"))}
	to := []*mark{txt(st(chTick.Sheet()), 1, 2, "end", "two", at("data-new", "y")), mPath(st(chLine.Sheet()), at("d", "M0 0")), mRect(st(chHl.Sheet()), atf("x", 1))}
	s, root := screen(from...)
	s.update(to, 0, false)
	_, fresh := screen(to...)
	differ(t, root, fresh)
	if len(s.fresh) != 1 || s.fresh[0].ClassName() != chHl.Sheet().ClassName() {
		t.Errorf("%d new styles to register, want the outline's", len(s.fresh))
	}
}

func TestStageEndsTheEntranceBeforeMarksChangePlaces(t *testing.T) {
	lines := func(keys string) []*mark {
		out := bars(keys, 1)
		for _, m := range out {
			m.draws = true
		}
		return out
	}
	entering := func(root *fakeElem) (n int) {
		for _, k := range root.kids {
			if _, ok := k.attrs["data-enter"]; ok {
				n++
			}
		}
		return n
	}
	start := func() (*stage, *fakeElem) {
		s, root := screen(lines("abc")...)
		for _, k := range root.kids {
			k.attrs["data-enter"] = "ltr"
		}
		return s, root
	}
	for _, tc := range []struct {
		to   string
		want int
	}{{"abc", 3}, {"abcd", 3}, {"ab", 2}, {"acb", 0}} {
		s, root := start()
		s.update(lines(tc.to), beat, false)
		if got := entering(root); got != tc.want {
			t.Errorf("abc to %s: %d marks can draw themselves in, want %d", tc.to, got, tc.want)
		}
	}
	s, root := start()
	s.enter()
	if got := entering(root); got != 0 {
		t.Errorf("%d marks can draw themselves in after the entrance, want none", got)
	}
}

func TestStageGivesUpOnUnknownElements(t *testing.T) {
	s, root := screen(bars("ab", 1)...)
	root.kids[1].remove()
	if s.update(bars("ab", 2), 0, false) {
		t.Error("the stage went on with elements that do not match the marks")
	}
}

func attrFloat(t *testing.T, s string) float64 {
	t.Helper()
	p, ok := parsePath("M" + s)
	if !ok || len(p.nums) != 1 {
		t.Fatalf("%q is not a number", s)
	}
	return p.nums[0]
}

func TestPathsMovePointByPoint(t *testing.T) {
	for _, curve := range []Curve{CurveLinear, CurveSmooth, CurveStep} {
		a := []pt{{0, 10}, {10, 20.5}, {20, -3}}
		b := []pt{{0, 30}, {10, 0.5}, {20, 7}}
		from, to := at("d", linePath(a, curve)), at("d", linePath(b, curve))
		for by, want := range map[float64]string{0: from.value, 1: to.value} {
			if got, ok := from.toward(to, by); !ok || got.value != want {
				t.Errorf("curve %d at %v: %q, want %q", curve, by, got.value, want)
			}
		}
		if got, _ := from.toward(to, 0.5); curve == CurveLinear && got.value != linePath([]pt{{0, 20}, {10, 10.5}, {20, 2}}, curve) {
			t.Errorf("half way is %q", got.value)
		}
	}
	for _, tc := range [][2]string{{"M0 0L1 1", "M0 0L1 1L2 2"}, {"M0 0A5 5 0 0 1 3 3", "M0 0A5 5 0 0 1 4 4"}, {"M0 0", "nonsense"}, {"", "M0 0"}} {
		if _, ok := at("d", tc[0]).toward(at("d", tc[1]), 0.5); ok {
			t.Errorf("%q moved to %q, want a jump", tc[0], tc[1])
		}
	}
}

func TestSlicesTurnByTheirAngles(t *testing.T) {
	a, b := arcShape{50, 50, 20, 40, 0, 1}, arcShape{50, 50, 20, 40, 1, 4}
	got, ok := atShape(a).toward(atShape(b), 0.5)
	if want := arcPath(50, 50, 20, 40, 0.5, 2.5); !ok || got.value != want {
		t.Errorf("half way is %q, want %q", got.value, want)
	}
	if _, ok := atShape(a).toward(at("d", "M0 0L1 1"), 0.5); ok {
		t.Error("a slice moved to a line, want a jump")
	}
}

func TestPlacesMove(t *testing.T) {
	got, ok := atPlace(pt{0, 10}).toward(atPlace(pt{20, 30}), 0.25)
	if !ok || got.name != "transform" || got.value != "translate(5 15)" {
		t.Errorf("a quarter of the way is %s=%q", got.name, got.value)
	}
}

func TestMotionLengthFollowsTheOptions(t *testing.T) {
	for _, tc := range []struct {
		m     kit.Motion
		want  time.Duration
		speed string
	}{
		{kit.Motion{}, 320 * time.Millisecond, "normal"},
		{kit.Motion{Speed: kit.MotionFast}, 240 * time.Millisecond, "fast"},
		{kit.Motion{Speed: kit.MotionSlow}, 480 * time.Millisecond, "slow"},
		{kit.Motion{Preset: kit.MotionNone, Speed: kit.MotionSlow}, 0, ""},
	} {
		if got, speed := motionLength(tc.m), motionSpeed(tc.m); got != tc.want || speed != tc.speed {
			t.Errorf("%+v: %v %q, want %v %q", tc.m, got, speed, tc.want, tc.speed)
		}
	}
}

func TestActiveCellFollowsItsMark(t *testing.T) {
	from, to := cell{x: 0, y: 0, hl: "M0 0h4"}, cell{x: 10, y: 20, hl: "M8 0h4"}
	if got := cellBetween(from, to, 0.5); got != (lag{on: true, x: 5, y: 10, hl: "M4 0h4"}) {
		t.Errorf("half way is %+v", got)
	}
}

func TestOwnMarksStartWhereTheyAre(t *testing.T) {
	mark := func(key markKey, from, at pt) ownMark {
		return ownMark{placedMark: placedMark{key: key, at: at}, from: from}
	}
	last := []ownMark{mark("a", pt{0, 0}, pt{10, 10}), mark("b", pt{5, 5}, pt{5, 5})}
	next := []ownMark{mark("a", pt{20, 0}, pt{20, 0}), mark("c", pt{1, 1}, pt{1, 1})}
	if !moveOwn(last, next, 0.5) {
		t.Error("nothing moves, want mark a to")
	}
	if next[0].from != (pt{5, 5}) || next[1].from != (pt{1, 1}) {
		t.Errorf("starts are %v and %v, want where a was and where c is", next[0].from, next[1].from)
	}
}

func TestTextsFormatOnceForEachLocale(t *testing.T) {
	calls := 0
	c := new(texts)
	get := func(locale string, v float64) string {
		return c.get(locale, textKey{'0', v}, func() string { calls++; return locale + num(v) })
	}
	for _, want := range []string{"en1", "en1", "en2", "ar1", "ar1"} {
		if got := get(want[:2], float64(want[2]-'0')); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	if calls != 3 {
		t.Errorf("formatted %d times, want 3", calls)
	}
}
