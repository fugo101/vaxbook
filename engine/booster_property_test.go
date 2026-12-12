package engine_test

import (
	"math/rand/v2"
	"strconv"
	"testing"

	"github.com/fugo101/vaxbook/engine"
)

// TestPropertyBoosterNeverRed (issue #17; SAD §5.7): a seasonal booster and
// a treatAsDue booster (a level-4 last dose, or a series ⚪ from the history
// with no dated dose) are never 🔴 (SAD §5.3 step 8 "By season" and "Last
// dose unknown", step 9). Random inputs on illustrative-boosters with a
// pinned seed: today in 2001–2040, birth 2000-01-01 or 1981-06-15 (day).
// Tetanus gets a complete primary series (t1 ≥ b + 6w, t2 ≥ t1 + 4w, t3 ≥
// t2 + 4w), sometimes a dated booster after it, with the last dose dated
// (day, month or year) or level 4; or no dose with a random S5 history:
// notFinished or forgotChildhood at a day in [birth, today], an unknown
// declaration, or nothing. Records after today are left out. Flu gets one
// dose at a random day in [b + 6m, today].
//
// Property: no flu assessment with BOOSTER_DUE is overdue, and no tetanus
// assessment with BOOSTER_DUE whose last record is level 4 or that has no
// dated dose is overdue. Every assessment passes checkAssessmentShape.
//
// Counters: the test fails unless it reached a seasonal booster with today
// in its window (W.start ≤ today < W.end = O), a level-4 treatAsDue booster
// (E = Du = today) and a history treatAsDue booster (reasons exactly
// [BOOSTER_DUE]).
func TestPropertyBoosterNeverRed(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-boosters")
	rng := rand.New(rand.NewPCG(17, 6))
	lo, hi := mustDate(t, "2001-01-01"), mustDate(t, "2040-12-31")
	births := []engine.Date{mustDate(t, "2000-01-01"), mustDate(t, "1981-06-15")}
	span := daysBetween(lo, hi)
	var inWindow, levelFour, history int
	for i := range 2 * propertyRuns {
		today := lo.AddDays(rng.IntN(span + 1))
		birth := births[rng.IntN(len(births))]
		in := engine.Input{Today: today, Profile: engine.Profile{Birth: dayDate(birth.String())}, Doses: []engine.DoseRecord{}}
		lastLevelFour, tetDated := false, false
		if rng.IntN(10) < 6 {
			d := []engine.Date{birth.AddDays(42 + rng.IntN(400))}
			d = append(d, d[0].AddDays(28+rng.IntN(200)))
			d = append(d, d[1].AddDays(28+rng.IntN(200)))
			if rng.IntN(3) == 0 {
				d = append(d, d[2].AddDays(1+rng.IntN(15*365)))
			}
			for len(d) > 0 && d[len(d)-1].After(today) {
				d = d[:len(d)-1]
			}
			for j, date := range d {
				rd := dayDate(date.String())
				if j == len(d)-1 {
					switch n := rng.IntN(100); {
					case n < 25:
						rd, lastLevelFour = engine.RecalledDate{Precision: engine.Unknown}, true
					case n < 45:
						rd = monthDate(date.String()[:7])
					case n < 60:
						rd = engine.RecalledDate{Value: date.String()[:4], Precision: engine.Year}
					}
				}
				tetDated = tetDated || rd.Precision != engine.Unknown
				in.Doses = append(in.Doses, doseOf("tetanus", "t"+strconv.Itoa(j+1), rd, ""))
			}
		} else {
			statusDay := birth.AddDays(rng.IntN(daysBetween(birth, today) + 1))
			switch rng.IntN(4) {
			case 0:
				in = withStatus(t, in, engine.HistoryNotFinished, statusDay.String())
			case 1:
				in = withStatus(t, in, engine.HistoryForgotChildhood, statusDay.String())
			case 2:
				in.Declarations = []engine.Declaration{{Disease: "tetanus", Kind: engine.DeclaredUnknown, CreatedAt: statusDay}}
			}
		}
		fluFrom := birth.AddDays(184)
		if f := fluFrom.AddDays(rng.IntN(daysBetween(fluFrom, today) + 1)); !f.After(today) {
			in.Doses = append(in.Doses, doseOf("flu", "f1", dayDate(f.String()), ""))
		}
		out := historyOutput(t, e, in)
		for _, a := range out.Assessments {
			if !hasCode(a, engine.ReasonBoosterDue) {
				continue
			}
			switch a.Disease {
			case "flu":
				if a.Bucket == engine.BucketOverdue {
					t.Fatalf("run %d: seasonal booster overdue %+v (input %+v)", i, a, in)
				}
				if nd := a.NextDose; nd != nil && seasonContains(t, today) && nd.Overdue == decemberFirst(t, today) {
					inWindow++
				}
			case "tetanus":
				if (lastLevelFour || !tetDated) && a.Bucket == engine.BucketOverdue {
					t.Fatalf("run %d: treatAsDue booster overdue %+v (input %+v)", i, a, in)
				}
				switch nd := a.NextDose; {
				case len(a.Reasons) == 1 && a.Reasons[0].Code == engine.ReasonBoosterDue:
					history++
				case lastLevelFour && nd != nil && nd.Earliest == today && nd.Due == today:
					levelFour++
				}
			}
		}
	}
	if inWindow == 0 || levelFour == 0 || history == 0 {
		t.Errorf("seasonal booster with today in its window %d, level-4 treatAsDue booster %d, history treatAsDue booster %d: want each > 0",
			inWindow, levelFour, history)
	}
}

// seasonContains reports whether today lies in the window [09-01, 12-01) of
// its year (illustrative-boosters' flu-season).
func seasonContains(t testing.TB, today engine.Date) bool {
	t.Helper()
	md := today.String()[5:]
	return md >= "09-01" && md < "12-01"
}

// decemberFirst is 12-01 of today's year: the end of the flu-season window
// that contains today.
func decemberFirst(t testing.TB, today engine.Date) engine.Date {
	t.Helper()
	return mustDate(t, today.String()[:4]+"-12-01")
}
