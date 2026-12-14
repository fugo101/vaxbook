package profiles_test

import (
	"testing"
	"time"

	"github.com/fugo101/vaxbook/apps/api/internal/platform/clock"
	"github.com/fugo101/vaxbook/apps/api/internal/profiles"
)

// TestTodayIsTheVietnamDay: the engine's today is the calendar date in
// Asia/Ho_Chi_Minh (UTC+7, SAD §5.1), whatever the zone of the clock.
func TestTodayIsTheVietnamDay(t *testing.T) {
	zone, err := profiles.LoadZone()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		at   time.Time
		want string
	}{
		{time.Date(2026, 11, 21, 16, 59, 59, 999999999, time.UTC), "2026-11-21"},
		{time.Date(2026, 11, 21, 17, 0, 0, 0, time.UTC), "2026-11-22"},
		{time.Date(2026, 11, 21, 23, 0, 0, 0, time.FixedZone("UTC-8", -8*3600)), "2026-11-22"},
		{time.Date(2026, 12, 31, 17, 0, 0, 0, time.UTC), "2027-01-01"},
	} {
		s := profiles.New(nil, clock.NewFake(c.at), nil, zone)
		if got := s.Today().String(); got != c.want {
			t.Errorf("Today at %v = %s, want %s", c.at, got, c.want)
		}
	}
}
