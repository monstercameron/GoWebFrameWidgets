package widgets

import (
	"context"
	"math"
	"strconv"
	"sync"

	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// FormState holds what a form's fields contain. Its zero value is ready to use.
type FormState struct {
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

// NewFormState starts with the given values. These take precedence over field
// defaults, including when a value is explicitly empty.
func NewFormState(initial map[string]string) *FormState {
	s := &FormState{}
	s.init()
	for name, v := range initial {
		s.values[name], s.defaults[name] = rx.New(v), v
	}
	return s
}

func (s *FormState) init() {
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
func (s *FormState) Value(name string) *rx.Signal[string] {
	s.init()
	v := s.values[name]
	if v == nil {
		v = rx.New("")
		s.values[name] = v
	}
	return v
}

// Get reads a field without tracking it.
func (s *FormState) Get(name string) string {
	if v := s.values[name]; v != nil {
		return v.Peek()
	}
	return ""
}

// Set changes a field.
func (s *FormState) Set(name, value string) { s.Value(name).Set(value) }

// Values returns all stored values, including hidden, disabled and undeclared
// fields. OnSubmit receives only the active fields declared by that form.
func (s *FormState) Values() map[string]string {
	out := make(map[string]string, len(s.values))
	for name, v := range s.values {
		out[name] = v.Peek()
	}
	return out
}

// SetError marks a field as wrong; the zero Text clears it.
func (s *FormState) SetError(name string, why kit.Text) {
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
func (s *FormState) Error(t *rx.Track, name string) kit.Text {
	s.init()
	s.revision.Get(t)
	return s.errors[name]
}

// Reset puts every field back and clears the errors.
func (s *FormState) Reset() {
	s.init()
	s.cancelTask()
	for name, v := range s.values {
		v.Set(s.defaults[name])
	}
	clear(s.errors)
	s.revision.Update(func(n int) int { return n + 1 })
	s.formError.Set(kit.Text{})
}

func (s *FormState) startTask(ctx context.Context) (uint64, context.Context, bool) {
	if owner, ok := rx.OwnerFromContext(ctx); ok && owner != nil {
		owner.OnCleanup(s.cancelTask)
	}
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

func (s *FormState) finishTask(id uint64, err kit.Text, fieldErrors map[string]kit.Text) bool {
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

func (s *FormState) cancelTask() {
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

// prepare records each reset target once. Rebuilding the form with the same
// state must neither restore a cleared field nor adopt edits as new defaults.
func (s *FormState) prepare(fields []Field) {
	s.init()
	for _, f := range fields {
		if !f.named() {
			continue
		}
		if _, exists := s.defaults[f.Name]; exists {
			continue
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
}

func (s *FormState) hidden(t *rx.Track, f Field) bool {
	return f.Hidden != nil && f.Hidden(t, func(name string) string { return s.Value(name).Get(t) })
}

func finiteBound(v *float64) bool {
	return v != nil && !math.IsNaN(*v) && !math.IsInf(*v, 0)
}

func (o FormOpts) fieldDisabled(f Field) rx.Getter[bool] {
	if f.Disabled == nil {
		return o.Disabled
	}
	if o.Disabled == nil {
		return f.Disabled
	}
	return func(t *rx.Track) bool { return o.IsDisabled(t) || f.Disabled(t) }
}

func (o FormOpts) active(t *rx.Track, f Field, s *FormState) bool {
	disabled := o.fieldDisabled(f)
	return f.named() && (disabled == nil || !disabled(t)) && !s.hidden(t, f)
}
