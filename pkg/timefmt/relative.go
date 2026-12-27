// Package timefmt formats timestamps for terminal output and reminders.
package timefmt

import (
	"fmt"
	"time"
)

// Relative preserves the CLI's English wording and 73-hour date cutoff.
func Relative(t, now time.Time) string {
	delta := t.Sub(now)
	elapsed := delta.Abs()
	if elapsed >= 73*time.Hour {
		return t.Format(time.DateOnly)
	}
	label := durationLabel(elapsed)
	if delta > 0 {
		return "in " + label
	}
	return label + " ago"
}

func durationLabel(d time.Duration) string {
	// Promote to the next unit when rounding would give 60 seconds,
	// 60 minutes or 24 hours.
	const day = 24 * time.Hour
	switch {
	case d.Round(time.Second) < time.Minute:
		return quantity(d, time.Second, "about a second", "seconds")
	case d.Round(time.Minute) < time.Hour:
		return quantity(d, time.Minute, "about a minute", "minutes")
	case d.Round(time.Hour) < day:
		return quantity(d, time.Hour, "about an hour", "hours")
	default:
		return quantity(d, day, "one day", "days")
	}
}

func quantity(d, unit time.Duration, singular, plural string) string {
	n := d.Round(unit) / unit
	if n <= 1 {
		return singular
	}
	return fmt.Sprintf("%d %s", n, plural)
}
