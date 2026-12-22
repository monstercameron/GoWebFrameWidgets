package kit

import (
	"context"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/intl"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// RelativeTimeOpts parameterises RelativeTime.
type RelativeTimeOpts struct {
	Common
	At       rx.Getter[time.Time]    // the moment; nothing renders while it is nil or zero
	NowLabel Text                    // shown for an age under a minute; zero means "just now"
	Wrap     func(age string) string // frames the text, such as "Updated 4 minutes ago"; nil shows it alone
}

// relativeClock is the clock a mounted RelativeTime reads. Tests replace it.
var relativeClock = time.Now

// RelativeTime renders how long ago, or how far ahead, a moment is, in a time
// element whose datetime and title carry the exact moment. The server renders
// the element without its text. Once the element mounts it reads the clock and
// keeps the text current with one timer, which stops when the element leaves.
// The text is not a live region: it changes as time passes, not as news.
func RelativeTime(ctx context.Context, o RelativeTimeOpts) h.Node {
	if o.At == nil {
		return h.Fragment()
	}
	nowLabel := o.NowLabel
	if nowLabel.Zero() {
		nowLabel = Msg("kit.relative.now")
	}
	id := o.ElementID(ctx, "rt")
	exact := i18n.BindDateTime(ctx, o.At, intl.DateTimeOptions{DateStyle: "medium", TimeStyle: "short"})
	return h.If(func(t *rx.Track) bool { return !o.At(t).IsZero() }, func(context.Context) h.Node {
		now := rx.New(time.Time{})
		var stop func()
		age := func(t *rx.Track) string {
			at, current := o.At(t), now.Get(t)
			if at.IsZero() || current.IsZero() {
				return ""
			}
			text := nowLabel.Getter(ctx)(t)
			if n, unit := relativeUnit(current.Sub(at)); unit != "" {
				text = intl.FormatRelativeTime(i18n.Locale(ctx)(t), n, unit)
			}
			if o.Wrap != nil {
				return o.Wrap(text)
			}
			return text
		}
		items := []h.Item{ds.TNum, h.ID(id),
			h.BindAttr("datetime", func(t *rx.Track) string { return o.At(t).Format(time.RFC3339) }),
			h.BindAttr("title", exact),
			h.Text(age),
			h.OnMount(func(ctx context.Context, _ *h.ElRef) {
				now.Set(relativeClock())
				stop = rx.Every(ctx, ds.Duration("--fw-delay-clock"), func() { now.Set(relativeClock()) })
			}),
			h.OnUnmount(func(*h.ElRef) {
				if stop != nil {
					stop()
					stop = nil
				}
			}),
		}
		items = append(items, o.MotionItems()...)
		return o.Themed(h.Time(append(items, o.Attrs...)...), false)
	})
}

// Calendar lengths for the age units. A month is 30 days and a year 365, which
// is as close as a count of whole days gets.
const (
	hoursPerDay  = 24
	daysPerWeek  = 7
	daysPerMonth = 30
	daysPerYear  = 365
)

// relativeSteps are the age units, smallest first.
var relativeSteps = [...]struct {
	unit intl.RelativeTimeUnit
	size time.Duration
}{
	{intl.UnitMinute, time.Minute},
	{intl.UnitHour, time.Hour},
	{intl.UnitDay, hoursPerDay * time.Hour},
	{intl.UnitWeek, daysPerWeek * hoursPerDay * time.Hour},
	{intl.UnitMonth, daysPerMonth * hoursPerDay * time.Hour},
	{intl.UnitYear, daysPerYear * hoursPerDay * time.Hour},
}

// relativeUnit picks the unit an age reads in, and the count to format in it.
// age is now minus the moment: positive for the past, negative for the future,
// and the count is negative for the past, as intl.FormatRelativeTime expects.
// Under a minute there is no unit, and the caller shows NowLabel instead.
func relativeUnit(age time.Duration) (float64, intl.RelativeTimeUnit) {
	size := age
	if size < 0 {
		size = -size
	}
	if size < time.Minute {
		return 0, ""
	}
	step := relativeSteps[0]
	for _, s := range relativeSteps {
		if size >= s.size {
			step = s
		}
	}
	n := float64(size / step.size)
	if age > 0 {
		n = -n
	}
	return n, step.unit
}
