package profiles

import (
	"strconv"
	"testing"

	"github.com/fugo101/vaxbook/apps/api/internal/platform/config"
	"github.com/fugo101/vaxbook/apps/api/internal/rulesource"
	"github.com/fugo101/vaxbook/engine"
)

// TestCheckRefusesOnlyTheWrittenPart: check refuses a write for the first
// problem at or under the part it writes, and for no other (Q230): a problem
// of /doses/10 is not one of /doses/1. A pointer into doseNumbers stops at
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
		Today:   today,
		Profile: engine.Profile{Birth: engine.RecalledDate{Value: "2020-05-01", Precision: engine.Day}, HistoryStatus: &hs},
	}
	for i := range 12 {
		in.Doses = append(in.Doses, engine.DoseRecord{ID: "d" + strconv.Itoa(i), Diseases: []string{"pertussis"}, Date: engine.RecalledDate{Precision: engine.Unknown}})
	}
	in.Doses[10].Diseases = []string{"nope"}
	in.Doses[11].DoseNumbers = map[string]engine.DoseNumber{"secret/key": 1}

	for _, c := range []struct {
		prefix, want string
	}{
		{"/profile", ""},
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
