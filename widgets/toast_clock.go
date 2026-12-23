package widgets

import (
	"context"
	"sync"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
)

// toastClock takes a toast down when its time is over. The time of all toasts
// stands still while the pointer or the focus is on one of them, as what goes
// away by itself has to wait for the person who is about to use it (WCAG 2.2.1).
// The framework's manager cannot do that: it starts a timer when a toast is
// pushed and has no way to stop it (FRAMEWORK_ERRORS.md, FW-067).
type toastClock struct {
	ctx    context.Context
	expire func(id string)

	mu     sync.Mutex
	toasts map[string]*toastTime // nil once the toaster is gone
}

// toastTime is the time of one toast.
type toastTime struct {
	stays   time.Duration // not above 0 for one that stays, or that the manager times
	pointer bool
	focus   bool
	stop    func() // stops the running timer; nil while the time stands still
	run     int    // counts the timers, so that one that fires late is known
}

func newToastClock(ctx context.Context, expire func(id string)) *toastClock {
	return &toastClock{ctx: ctx, expire: expire, toasts: map[string]*toastTime{}}
}

// start gives the toast id its time, from now on.
func (c *toastClock) start(id string, stays time.Duration) {
	c.change(func() {
		t := c.toast(id)
		t.halt()
		t.stays = stays
	})
}

// keep forgets the toasts that are no longer up.
func (c *toastClock) keep(up func(id string) bool) {
	c.change(func() {
		for id, t := range c.toasts {
			if !up(id) {
				t.halt()
				delete(c.toasts, id)
			}
		}
	})
}

// close stops the time for good.
func (c *toastClock) close() {
	c.change(func() {
		for _, t := range c.toasts {
			t.halt()
		}
		c.toasts = nil
	})
}

// watch goes on the card of a toast and stops the time while it is in use.
func (c *toastClock) watch(ctx context.Context, id string) h.Item {
	hold := func(set func(t *toastTime)) { c.change(func() { set(c.toast(id)) }) }
	rx.OnCleanup(ctx, func() {
		c.change(func() {
			if t := c.toasts[id]; t != nil {
				t.pointer, t.focus = false, false
			}
		})
	})
	return h.Group(
		h.OnPointerEnter(func(h.Event) { hold(func(t *toastTime) { t.pointer = true }) }),
		h.OnPointerLeave(func(h.Event) { hold(func(t *toastTime) { t.pointer = false }) }),
		h.OnFocusIn(func(h.Event) { hold(func(t *toastTime) { t.focus = true }) }),
		h.OnFocusOut(func(h.Event) { hold(func(t *toastTime) { t.focus = false }) }),
	)
}

// toast is the time of the toast id. The caller holds mu.
func (c *toastClock) toast(id string) *toastTime {
	t := c.toasts[id]
	if t == nil {
		t = &toastTime{}
		c.toasts[id] = t
	}
	return t
}

// change runs fn and then stops or starts the timers as the toasts now ask for.
func (c *toastClock) change(fn func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.toasts == nil {
		return
	}
	fn()
	held := false
	for _, t := range c.toasts {
		held = held || t.pointer || t.focus
	}
	for id, t := range c.toasts {
		switch {
		case held:
			t.halt()
		case t.stop == nil && t.stays > 0:
			t.run++
			run := t.run
			t.stop = rx.After(c.ctx, t.stays, func() { c.over(id, t, run) })
		}
	}
}

// over takes a toast down, unless its time was stopped while the timer fired.
func (c *toastClock) over(id string, t *toastTime, run int) {
	c.mu.Lock()
	due := c.toasts[id] == t && t.stop != nil && t.run == run
	c.mu.Unlock()
	if due {
		c.expire(id)
	}
}

// halt stops the running timer.
func (t *toastTime) halt() {
	if t.stop != nil {
		t.stop()
		t.stop = nil
	}
}
