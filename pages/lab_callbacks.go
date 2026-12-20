package pages

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
)

// Every lab demonstrates two kinds of events: the control's own callbacks, and
// plain browser events attached through kit.Common.Attrs. Both land in the
// event log and in the generated code.

// callback is the switch for one of a control's own handlers.
func callback(key, label string) *param { return flagParam(key, label, true, true).in("events") }

type listener struct {
	name string
	on   func(func(h.Event), ...h.EventOption) h.Item
}

type browserEvent struct {
	key, label string
	listeners  []listener
}

const (
	onFocus = iota
	onKey
	onClick
	onPointer
)

// The keys differ from those of the button lab's raw event switches, so that
// lab never attaches a handler twice.
var browserEvents = []browserEvent{
	onFocus:   {"attrFocus", "OnFocusIn / Out", []listener{{"OnFocusIn", h.OnFocusIn}, {"OnFocusOut", h.OnFocusOut}}},
	onKey:     {"attrKey", "OnKeyDown / Up", []listener{{"OnKeyDown", h.OnKeyDown}, {"OnKeyUp", h.OnKeyUp}}},
	onClick:   {"attrClick", "OnClick", []listener{{"OnClick", h.OnClick}}},
	onPointer: {"attrPointer", "OnPointerEnter / Leave", []listener{{"OnPointerEnter", h.OnPointerEnter}, {"OnPointerLeave", h.OnPointerLeave}}},
}

// browser is the switch for one group of browser events.
func browser(kind int, on bool) *param {
	e := browserEvents[kind]
	return flagParam(e.key, e.label, on, true).in("rawevents")
}

func (l *lab) has(key string) bool { return l.byKey[key] != nil }

// secret reports whether what is typed must stay out of the log.
func (l *lab) secret() bool {
	return (l.has("kind") && l.s("kind") == "password") || (l.has("mask") && l.byKey["mask"].kind == pFlag && l.b("mask"))
}

// attrs are the listeners for the browser events that are switched on.
func (l *lab) attrs() []h.Item {
	var items []h.Item
	for i, e := range browserEvents {
		if !l.has(e.key) || !l.b(e.key) {
			continue
		}
		log := l.logEvent()
		if i == onKey && l.secret() {
			log = func(ev h.Event) { l.logf(ev.Type()) }
		}
		for _, ls := range e.listeners {
			items = append(items, ls.on(log))
		}
	}
	return items
}

// attrsCode is the generated form of attrs, one listener to a line.
func (l *lab) attrsCode(t *rx.Track) string {
	var b strings.Builder
	for _, e := range browserEvents {
		if !l.has(e.key) || !l.bT(t, e.key) {
			continue
		}
		for _, ls := range e.listeners {
			b.WriteString("\t\th." + ls.name + "(func(e h.Event) { /* " + strings.ToLower(strings.TrimPrefix(ls.name, "On")) + " */ }),\n")
		}
	}
	return b.String()
}

// addCallback writes a callback field when its switch is on.
func (l *lab) addCallback(t *rx.Track, g *literal, key, field, fn string) {
	if l.bT(t, key) {
		g.add(field, fn)
	}
}

// logValue returns a string callback that writes its argument to the log.
func (l *lab) logValue(name string) func(string) {
	return func(v string) {
		switch r := []rune(v); {
		case l.secret():
			v = strconv.Itoa(len(r)) + " characters"
		case len(r) > 40:
			v = strconv.Quote(string(r[:40]) + "\u2026")
		default:
			v = strconv.Quote(v)
		}
		l.logf(name + "(" + v + ")")
	}
}

func (l *lab) logBool(name string) func(bool) {
	return func(v bool) { l.logf(name + "(" + strconv.FormatBool(v) + ")") }
}

func (l *lab) logNumber(name string) func(float64) {
	return func(v float64) { l.logf(name + "(" + strconv.FormatFloat(v, 'f', -1, 64) + ")") }
}

// watchValue logs changes of a display control's value. Progress and Meter take
// no input, so watching the getter is how code reacts to them.
func (l *lab) watchValue(ctx context.Context, get rx.Getter[float64]) {
	if !l.b("onValue") {
		return
	}
	first := true
	log := l.logNumber("Value")
	rx.WatchSync(ctx, func(t *rx.Track) {
		v := get(t)
		if first {
			first = false
			return
		}
		log(v)
	})
}

func (l *lab) watchCode(t *rx.Track) string {
	if !l.bT(t, "onValue") {
		return ""
	}
	return "rx.WatchSync(ctx, func(t *rx.Track) {\n\tv := value(t) // runs now and after every change\n\t_ = v\n})\n\n"
}

// logList returns a callback for a list of chosen values that writes it to the log.
func (l *lab) logList(name string) func([]string) {
	return func(v []string) {
		quoted := make([]string, len(v))
		for i, s := range v {
			quoted[i] = strconv.Quote(s)
		}
		l.logf(name + "([" + strings.Join(quoted, ", ") + "])")
	}
}

// logInt returns a callback for a whole number that writes it to the log.
func (l *lab) logInt(name string) func(int) {
	return func(v int) { l.logf(name + "(" + strconv.Itoa(v) + ")") }
}

// logRange returns a callback for a pair of numbers that writes both to the log.
func (l *lab) logRange(name string) func(low, high float64) {
	f := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	return func(low, high float64) { l.logf(name + "(" + f(low) + ", " + f(high) + ")") }
}

// logNone returns a callback without arguments that writes its name to the log.
func (l *lab) logNone(name string) func() { return func() { l.logf(name + "()") } }
