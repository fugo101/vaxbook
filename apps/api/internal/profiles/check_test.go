package profiles

import (
	"strconv"
	"testing"
	"time"

	"github.com/fugo101/vaxbook/apps/api/internal/platform/clock"
	"github.com/fugo101/vaxbook/apps/api/internal/platform/config"
	"github.com/fugo101/vaxbook/apps/api/internal/rulesource"
	"github.com/fugo101/vaxbook/engine"
)

// TestCheckRefusesOnlyTheWrittenPart: check refuses a write for the first
// problem at or under the part it writes, and for no other: a problem of
// /doses/10 is not one of /doses/1. A pointer into doseNumbers stops at
// /doseNumbers, since a key there is the caller's text (SAD §8).
func TestCheckRefusesOnlyTheWrittenPart(t *testing.T) {
	rs, err := rulesource.Embedded(config.EnvDev)
	if err != nil {
		t.Fatal(err)
	}
	today, err := engine.NewDate(2026, 11, 21)
	if err != nil {
		t.Fatal(err)
	}
	hs := engine.HistoryFinished
	in := engine.Input{
		Today:        today,
		Profile:      engine.Profile{Birth: engine.RecalledDate{Value: "2020-05-01", Precision: engine.Day}, HistoryStatus: &hs, Pregnancy: &engine.Pregnancy{Status: engine.PregnancyPregnant, SetAt: today}},
		Declarations: []engine.Declaration{{Disease: "pertussis", Kind: engine.DeclaredPostponedUntil, CreatedAt: today}},
	}
	for i := range 12 {
		in.Doses = append(in.Doses, engine.DoseRecord{ID: "d" + strconv.Itoa(i), Diseases: []string{"pertussis"}, Date: engine.RecalledDate{Precision: engine.Unknown}})
	}
	in.Doses[10].Diseases = []string{"nope"}
	in.Doses[11].DoseNumbers = map[string]engine.DoseNumber{"secret/key": 1}

	profileWrite := in
	profileWrite.Profile.Pregnancy = nil
	profileWrite.Declarations = nil
	if err := check(rs.Engine, profileWrite, "/profile"); err != nil {
		t.Errorf("check profile write with stale doses: %v", err)
	}

	for _, c := range []struct {
		prefix, want string
	}{
		{"/profile/pregnancy", "REQUIRED at /dueDate"},
		{"/profile/pregnancy/dueDate", "REQUIRED"},
		{"/declarations/0", "REQUIRED at /until"},
		{"/doses/1", ""},
		{"/doses/10", "UNKNOWN_DISEASE at /diseases/0"},
		{"/doses/11", "UNKNOWN_REFERENCE at /doseNumbers"},
	} {
		got := ""
		if err := check(rs.Engine, in, c.prefix); err != nil {
			got = err.Error()
		}
		if got != c.want {
			t.Errorf("check(%s) = %q, want %q", c.prefix, got, c.want)
		}
	}
}

func TestCheckPregnancyDueDateWindow(t *testing.T) {
	zone, err := LoadZone()
	if err != nil {
		t.Fatal(err)
	}
	// The clock is still on January 30 in UTC.
	s := New(nil, clock.NewFake(time.Date(2027, 1, 30, 17, 30, 0, 0, time.UTC)), nil, zone)
	for _, tc := range []struct {
		dueDate, want string
	}{
		{"2027-01-31", "OUT_OF_RANGE at /dueDate"},
		{"2027-02-01", ""},
		{"2027-11-30", ""},
		{"2027-12-01", "OUT_OF_RANGE at /dueDate"},
	} {
		t.Run(tc.dueDate, func(t *testing.T) {
			day, err := engine.ParseDate(tc.dueDate)
			if err != nil {
				t.Fatal(err)
			}
			got := ""
			if err := checkPregnancyDueDate(s.Today(), engine.PregnancyPregnant, &day); err != nil {
				got = err.Error()
			}
			if got != tc.want {
				t.Errorf("checkPregnancyDueDate = %q, want %q", got, tc.want)
			}
		})
	}
}
