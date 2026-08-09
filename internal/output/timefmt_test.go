package output

import (
	"testing"
	"time"
)

func TestFormatTimeDefaultRecentVsOld(t *testing.T) {
	now := time.Date(2026, time.August, 5, 12, 0, 0, 0, time.UTC)
	recent := time.Date(2026, time.June, 29, 16, 16, 0, 0, time.UTC)
	old := time.Date(2014, time.November, 23, 10, 0, 0, 0, time.UTC)

	if got := FormatTime(DefaultTimeFormat, recent, now); got != "Jun 29 16:16" {
		t.Errorf("recent = %q", got)
	}
	if got := FormatTime(DefaultTimeFormat, old, now); got != "Nov 23  2014" {
		t.Errorf("old = %q", got)
	}
}

func TestFormatTimeISO(t *testing.T) {
	now := time.Date(2026, time.August, 5, 12, 0, 0, 0, time.UTC)
	recent := time.Date(2026, time.June, 29, 16, 16, 0, 0, time.UTC)
	old := time.Date(2014, time.November, 23, 10, 0, 0, 0, time.UTC)

	if got := FormatTime(ISOTimeFormat, recent, now); got != "06-29 16:16" {
		t.Errorf("recent ISO = %q", got)
	}
	if got := FormatTime(ISOTimeFormat, old, now); got != "2014-11-23" {
		t.Errorf("old ISO = %q", got)
	}
}

func TestFormatTimeLongISO(t *testing.T) {
	now := time.Now()
	tm := time.Date(2026, time.June, 29, 16, 16, 0, 0, time.UTC)
	if got := FormatTime(LongISOTimeFormat, tm, now); got != "2026-06-29 16:16" {
		t.Errorf("got %q", got)
	}
}

func TestFormatTimeFullISO(t *testing.T) {
	now := time.Now()
	tm := time.Date(2026, time.June, 29, 16, 16, 30, 123456789, time.UTC)
	got := FormatTime(FullISOTimeFormat, tm, now)
	want := "2026-06-29 16:16:30.123456789 +0000"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestFormatTimeZeroIsDash(t *testing.T) {
	if got := FormatTime(DefaultTimeFormat, time.Time{}, time.Now()); got != "-" {
		t.Errorf("expected dash for zero time, got %q", got)
	}
}

func TestFormatTimeRelative(t *testing.T) {
	now := time.Date(2026, time.August, 10, 12, 0, 0, 0, time.UTC)

	cases := []struct {
		when time.Time
		want string
	}{
		{now.Add(-30 * time.Second), "30s"},
		{now.Add(-5 * time.Minute), "5min"},
		{now.Add(-3 * time.Hour), "3h"},
		{now.Add(-2 * 24 * time.Hour), "2d"},
		{now.Add(-2 * 7 * 24 * time.Hour), "2w"},
		{now.Add(-2 * 30 * 24 * time.Hour), "2mo"},
		{now.Add(-2 * 365 * 24 * time.Hour), "2y"},
		// A future timestamp (clock skew, etc.) clamps to "0s" rather
		// than growing a separate future-tense form.
		{now.Add(time.Hour), "0s"},
	}
	for _, c := range cases {
		if got := FormatTime(RelativeTimeFormat, c.when, now); got != c.want {
			t.Errorf("FormatTime(RelativeTimeFormat, %v, now) = %q, want %q", c.when, got, c.want)
		}
	}
}
