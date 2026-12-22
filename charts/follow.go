package charts

import (
	"context"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// plotKey names one render of the plot by the framework.
type plotKey struct {
	seq   int
	cross bool
}

// plotKey changes when the framework has to render the plot again: in the browser
// only when the crosshair comes or goes, elsewhere for every model.
func (f *frame) plotKey(t *rx.Track) plotKey {
	m := f.mm.Get(t)
	if retained {
		return plotKey{f.again.Get(t), m.cross}
	}
	return plotKey{m.seq, m.cross}
}

// lag is where the outline and the dot of the active cell are while its mark is
// still on its way.
type lag struct {
	on   bool
	x, y float64
	hl   string
}

// follow keeps the marks inside el, which show the model m, up to date. own are
// the marks that the application draws and way how far they are from their last
// place to the new one. entered, if not nil, is
// set to what ends the entrance.
func (f *frame) follow(ctx context.Context, el *h.ElRef, m *model, own *rx.Signal[[]ownMark], way *rx.Signal[float64], entered *func()) {
	root, ok := elemOf(el)
	if !ok {
		return
	}
	reduced := anim.MotionPreference(ctx)
	length := motionLength(f.sp.c.Motion)
	// The active cell on its way: which one, where it was, and where the model has it.
	var held pos
	var from, to cell
	var moving bool
	st := newStage(root, m.body, func(by float64) {
		way.Set(by)
		if !moving {
			return
		}
		if by >= 1 || f.act.Peek() != held {
			// Another cell has the dot now, at its place in the data.
			moving = false
			f.lag.Set(lag{})
			return
		}
		f.lag.Set(cellBetween(from, to, by))
	})
	rx.OnCleanup(ctx, st.close)
	if entered != nil {
		*entered = st.enter
		st.watchEntrance()
	} else {
		st.entered = true
	}
	rx.WatchSync(ctx, func(t *rx.Track) {
		next, still := f.mm.Get(t), reduced(t)
		if still {
			st.enter()
		}
		if next == m {
			if still {
				st.finish()
			}
			return
		}
		last := m
		m = next
		d := length
		if still || last.size != next.size || last.w != next.w || last.h != next.h || last.empty || next.empty {
			d = 0
		}
		held = f.act.Peek()
		before, was := last.at(held)
		if l := f.lag.Peek(); was && l.on {
			before.x, before.y, before.hl = l.x, l.y, l.hl
		}
		ownMoves := d > 0 && moveOwn(own.Peek(), next.own, way.Peek())
		own.Set(next.own)
		if !st.update(next.body, d, ownMoves) {
			f.again.Update(func(n int) int { return n + 1 })
			return
		}
		if len(st.fresh) > 0 {
			f.extra.Set(append(f.extra.Peek()[:len(f.extra.Peek()):len(f.extra.Peek())], st.fresh...))
			st.fresh = nil
		}
		if st.moving() {
			way.Set(0)
		} else {
			way.Set(1)
		}
		after, is := next.at(held)
		// The same place can hold another datum, whose mark comes from elsewhere.
		same := before.key == after.key && before.seriesKey == after.seriesKey
		moving = was && is && same && st.moving()
		if !moving {
			f.lag.Set(lag{})
			return
		}
		from, to = before, after
		f.lag.Set(cellBetween(from, to, 0))
	})
}

// cellBetween is the place a fraction of the way from one cell to another. An
// outline that cannot move is at its end at once.
func cellBetween(from, to cell, by float64) lag {
	l := lag{on: true, x: lerp(from.x, to.x, by), y: lerp(from.y, to.y, by), hl: to.hl}
	if a, ok := (attr{name: "d", value: from.hl}).toward(attr{name: "d", value: to.hl}, by); ok {
		l.hl = a.value
	}
	return l
}

// motionSpeed is the data-chart-motion value: the speed, or empty without motion.
func motionSpeed(m kit.Motion) string {
	switch {
	case m.Preset == kit.MotionNone:
		return ""
	case m.Speed == "":
		return "normal"
	}
	return string(m.Speed)
}

// motionLength is how long marks take to reach new data, at the chart's speed.
func motionLength(m kit.Motion) time.Duration {
	if m.Preset == kit.MotionNone {
		return 0
	}
	d, base := ds.Duration("--fw-duration-long"), ds.Duration("--fw-duration-base")
	switch m.Speed {
	case kit.MotionFast:
		return d * ds.Duration("--fw-duration-fast") / base
	case kit.MotionSlow:
		return d * ds.Duration("--fw-duration-slow") / base
	}
	return d
}

// extraStyles hands the framework the styles of marks that the first render did
// not have, because it only adds the styles of what it renders itself.
func (f *frame) extraStyles() h.Node {
	return h.ForSlice(f.extra.Get, css.Sheet.ClassName, func(a, b css.Sheet) bool { return a.ClassName() == b.ClassName() },
		func(_ context.Context, sheet rx.Read[css.Sheet], _ rx.Read[int]) h.Node {
			return h.Span(sheet.Peek(), h.Hidden(true))
		})
}
