package timefmt_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/kakengloh/tsk/pkg/timefmt"
)

func TestRelative(t *testing.T) {
	now := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		offset time.Duration
		want   string
	}{
		{0, "about a second ago"},
		{time.Nanosecond, "in about a second"},
		{-1500 * time.Millisecond, "2 seconds ago"},
		{59500*time.Millisecond - time.Nanosecond, "in 59 seconds"},
		{59500 * time.Millisecond, "in about a minute"},
		{-90 * time.Second, "2 minutes ago"},
		{time.Hour - 30*time.Second, "in about an hour"},
		{-2 * time.Hour, "2 hours ago"},
		{-23*time.Hour - 30*time.Minute, "one day ago"},
		{73*time.Hour - time.Nanosecond, "in 3 days"},
		{73 * time.Hour, "2026-01-04"},
		{-73 * time.Hour, "2025-12-29"},
	} {
		require.Equal(t, tc.want, timefmt.Relative(now.Add(tc.offset), now), "offset %s", tc.offset)
	}
}
