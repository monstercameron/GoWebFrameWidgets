package widgets

import (
	"context"
	"math"
	"strconv"
	"sync"

	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// formState keeps in-progress control text and presentation errors local to one mount.
type formState struct {
	values     map[string]*rx.Signal[string]
	defaults   map[string]string
	errorsMu   sync.Mutex // guards errors; never held while a signal is set
	errors     map[string]kit.Text
	refused    []string        // the fields the last answer refused, guarded by errorsMu
	revision   *rx.Signal[int] // bumps when errors change
	taskMu     sync.Mutex
	taskCancel context.CancelFunc
	taskID     uint64
	busy       *rx.Signal[bool]
	formError  *rx.Signal[kit.Text]
}

func (s *formState) init() {
	if s.revision == nil {
		s.values = make(map[string]*rx.Signal[string])
		s.defaults = make(map[string]string)
		s.errors = make(map[string]kit.Text)
		s.revision = rx.New(0)
		s.busy = rx.New(false)
		s.formError = rx.NewEqual(kit.Text{}, nil)
	}
}

// Value is the signal of the field called name.
func (s *formState) Value(name string) *rx.Signal[string] {
	s.init()
	v := s.values[name]
	if v == nil {
		v = rx.New("")
		s.values[name] = v
	}
	return v
}

// Get reads a field without tracking it.
func (s *formState) Get(name string) string {
	if v := s.values[name]; v != nil {
		return v.Peek()
	}
	return ""
}

// Set changes a field.
func (s *formState) Set(name, value string) { s.Value(name).Set(value) }

// SetError marks a field as wrong; the zero Text clears it.
func (s *formState) SetError(name string, why kit.Text) {
	s.init()
	if s.storeError(name, why) {
		s.revision.Update(func(n int) int { return n + 1 })
	}
}

// storeError reports whether there is something new to show. A task stores its
// errors from its own goroutine while the page may be reading them.
func (s *formState) storeError(name string, why kit.Text) bool {
	s.errorsMu.Lock()
	defer s.errorsMu.Unlock()
	if !why.Zero() {
		s.errors[name] = why
		return true
	}
	_, had := s.errors[name]
	delete(s.errors, name)
	return had
}

// Error is what is wrong with a field, or the zero Text.
func (s *formState) Error(t *rx.Track, name string) kit.Text {
	s.init()
	s.revision.Get(t)
	s.errorsMu.Lock()
	defer s.errorsMu.Unlock()
	return s.errors[name]
}

// refuse remembers the fields that OnSubmit refused.
func (s *formState) refuse(names []string) {
	s.errorsMu.Lock()
	defer s.errorsMu.Unlock()
	s.refused = names
}

// takeRefused gives those fields, once.
func (s *formState) takeRefused() []string {
	s.errorsMu.Lock()
	defer s.errorsMu.Unlock()
	names := s.refused
	s.refused = nil
	return names
}

// Reset puts every field back and clears the errors.
func (s *formState) Reset(ctx context.Context) {
	s.init()
	s.cancelTask(ctx)
	for name, v := range s.values {
		v.Set(s.defaults[name])
	}
	s.errorsMu.Lock()
	clear(s.errors)
	s.errorsMu.Unlock()
	s.revision.Update(func(n int) int { return n + 1 })
	s.formError.Set(kit.Text{})
}

// changeTask runs fn with taskMu held, so that a late result, a reset and a new
// submission cannot mix their changes. An effect of the signals that fn sets can
// remove the form, whose cleanup takes taskMu again: the batch keeps every
// effect until the lock is free.
func (s *formState) changeTask(ctx context.Context, fn func()) {
	rx.Batch(ctx, func() {
		s.taskMu.Lock()
		defer s.taskMu.Unlock()
		fn()
	})
}

func (s *formState) startTask(ctx context.Context) (id uint64, taskCtx context.Context, started bool) {
	if ctx == nil {
		ctx = context.Background()
	}
	s.changeTask(ctx, func() {
		id = s.taskID
		if s.taskCancel != nil {
			return
		}
		s.taskID++
		id, started = s.taskID, true
		taskCtx, s.taskCancel = context.WithCancel(ctx)
		s.busy.Set(true)
		s.formError.Set(kit.Text{})
	})
	return id, taskCtx, started
}

func (s *formState) finishTask(ctx context.Context, id uint64, err kit.Text, fieldErrors map[string]kit.Text) (finished bool) {
	s.changeTask(ctx, func() {
		if id != s.taskID || s.taskCancel == nil {
			return
		}
		finished = true
		s.taskCancel()
		s.taskCancel = nil
		s.busy.Set(false)
		s.formError.Set(err)
		for name, why := range fieldErrors {
			s.SetError(name, why)
		}
	})
	return finished
}

func (s *formState) cancelTask(ctx context.Context) {
	s.changeTask(ctx, func() {
		if s.taskCancel == nil {
			return
		}
		s.taskCancel()
		s.taskCancel = nil
		s.taskID++
		s.busy.Set(false)
	})
}

func (f Field) named() bool {
	return f.Kind != FieldHeading && f.Name != ""
}

func (s *formState) prepare(f Field) {
	if !f.named() {
		return
	}
	if _, exists := s.defaults[f.Name]; exists {
		return
	}
	v := s.Value(f.Name)
	initial := v.Peek()
	if initial == "" {
		initial = f.Default
	}
	// A slider always displays a number, even before the first edit.
	if initial == "" && f.Kind == FieldSlider {
		initial = "0"
		if finiteBound(f.Min) {
			initial = strconv.FormatFloat(*f.Min, 'f', -1, 64)
		}
	}
	s.defaults[f.Name] = initial
	v.Set(initial)
}

func (s *formState) hidden(t *rx.Track, f Field) bool {
	return f.Hidden != nil && f.Hidden(t, func(name string) string { return s.Value(name).Get(t) })
}

func finiteBound(v *float64) bool {
	return v != nil && !math.IsNaN(*v) && !math.IsInf(*v, 0)
}

func (o FormOpts[T]) fieldDisabled(f Field) rx.Getter[bool] {
	if f.Disabled == nil {
		return o.Disabled
	}
	if o.Disabled == nil {
		return f.Disabled
	}
	return func(t *rx.Track) bool { return o.IsDisabled(t) || f.Disabled(t) }
}

func (o FormOpts[T]) active(t *rx.Track, f FormField[T], s *formState) bool {
	disabled := o.fieldDisabled(f.Field)
	return f.named() && (disabled == nil || !disabled(t)) && !s.hidden(t, f.Field)
}
