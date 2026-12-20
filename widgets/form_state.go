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
	errors     map[string]kit.Text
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
	if why.Zero() {
		if _, had := s.errors[name]; !had {
			return
		}
		delete(s.errors, name)
	} else {
		s.errors[name] = why
	}
	s.revision.Update(func(n int) int { return n + 1 })
}

// Error is what is wrong with a field, or the zero Text.
func (s *formState) Error(t *rx.Track, name string) kit.Text {
	s.init()
	s.revision.Get(t)
	return s.errors[name]
}

// Reset puts every field back and clears the errors.
func (s *formState) Reset() {
	s.init()
	s.cancelTask()
	for name, v := range s.values {
		v.Set(s.defaults[name])
	}
	clear(s.errors)
	s.revision.Update(func(n int) int { return n + 1 })
	s.formError.Set(kit.Text{})
}

func (s *formState) startTask(ctx context.Context) (uint64, context.Context, bool) {
	s.taskMu.Lock()
	defer s.taskMu.Unlock()
	if s.taskCancel != nil {
		return s.taskID, nil, false
	}
	if ctx == nil {
		ctx = context.Background()
	}
	taskCtx, cancel := context.WithCancel(ctx)
	s.taskID++
	s.taskCancel = cancel
	s.busy.Set(true)
	s.formError.Set(kit.Text{})
	return s.taskID, taskCtx, true
}

func (s *formState) finishTask(id uint64, err kit.Text, fieldErrors map[string]kit.Text) bool {
	s.taskMu.Lock()
	if id != s.taskID || s.taskCancel == nil {
		s.taskMu.Unlock()
		return false
	}
	s.taskCancel()
	s.taskCancel = nil
	s.busy.Set(false)
	s.formError.Set(err)
	for name, why := range fieldErrors {
		s.SetError(name, why)
	}
	s.taskMu.Unlock()
	return true
}

func (s *formState) cancelTask() {
	s.taskMu.Lock()
	if s.taskCancel != nil {
		s.taskCancel()
		s.taskCancel = nil
		s.taskID++
	}
	if s.busy != nil {
		s.busy.Set(false)
	}
	s.taskMu.Unlock()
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
