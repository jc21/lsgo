package output

import (
	"fmt"
	"time"
)

// TimeFormat selects how timestamp columns are rendered.
type TimeFormat int

const (
	// DefaultTimeFormat shows "Mon D HH:MM" for timestamps within the
	// current year, and "Mon D  YYYY" for anything older -- the same
	// shape as `ls -l`'s default.
	DefaultTimeFormat TimeFormat = iota
	// ISOTimeFormat shows "MM-DD HH:MM" for recent timestamps, and
	// "YYYY-MM-DD" for older ones.
	ISOTimeFormat
	// LongISOTimeFormat always shows "YYYY-MM-DD HH:MM".
	LongISOTimeFormat
	// FullISOTimeFormat always shows "YYYY-MM-DD HH:MM:SS.NNNNNNNNN +ZZZZ".
	FullISOTimeFormat
	// RelativeTimeFormat shows a humanized duration relative to now, e.g.
	// "3d" or "2mo".
	RelativeTimeFormat
)

// FormatTime renders t according to format, relative to now (used to
// decide whether DefaultTimeFormat/ISOTimeFormat should show a time-of-day
// or a year).
func FormatTime(format TimeFormat, t, now time.Time) string {
	if t.IsZero() {
		return "-"
	}

	recent := t.Year() == now.Year()

	switch format {
	case RelativeTimeFormat:
		return formatRelative(t, now)

	case ISOTimeFormat:
		if recent {
			return fmt.Sprintf("%02d-%02d %02d:%02d", t.Month(), t.Day(), t.Hour(), t.Minute())
		}
		return fmt.Sprintf("%04d-%02d-%02d", t.Year(), t.Month(), t.Day())

	case LongISOTimeFormat:
		return fmt.Sprintf("%04d-%02d-%02d %02d:%02d", t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute())

	case FullISOTimeFormat:
		_, offset := t.Zone()
		sign := byte('+')
		if offset < 0 {
			sign = '-'
			offset = -offset
		}
		return fmt.Sprintf("%04d-%02d-%02d %02d:%02d:%02d.%09d %c%02d%02d",
			t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(),
			sign, offset/3600, (offset%3600)/60)

	default: // DefaultTimeFormat
		if recent {
			return fmt.Sprintf("%s %2d %02d:%02d", t.Month().String()[:3], t.Day(), t.Hour(), t.Minute())
		}
		return fmt.Sprintf("%s %2d  %04d", t.Month().String()[:3], t.Day(), t.Year())
	}
}

// formatRelative renders t as a short humanized duration before now, e.g.
// "34s", "12min", "3h", "4d", "5w", "6mo", "7y". File timestamps are
// essentially never in the future, so a negative (future) duration just
// clamps to "0s" rather than growing a separate "in N units" form.
func formatRelative(t, now time.Time) string {
	d := max(now.Sub(t), 0)

	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dmin", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	case d < 7*24*time.Hour:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	case d < 30*24*time.Hour:
		return fmt.Sprintf("%dw", int(d.Hours()/24/7))
	case d < 365*24*time.Hour:
		return fmt.Sprintf("%dmo", int(d.Hours()/24/30))
	default:
		return fmt.Sprintf("%dy", int(d.Hours()/24/365))
	}
}
