package engine_test

// Issue #81: layer 3 and step 11 read both readings and the birth range's
// doubt series (Q164, Q168, Q179–Q182).

import (
	"slices"
	"testing"

	"github.com/fugo101/vaxbook/engine"
	"github.com/fugo101/vaxbook/ruleset"
)

// hepbMonoThree gives hepb-mono the same plans as hepb-hexa.
func hepbMonoThree(s *ruleset.Snapshot) {
	i := slices.IndexFunc(s.Series, func(sr ruleset.Series) bool { return sr.ID == "hepb-hexa" })
	mono := s.Series[i]
	product := "hepb-mono"
	mono.ID, mono.Product = "hepb-mono-3", &product
	s.Series = append(s.Series, mono)
}

// TestSuspensionReadsRemovedReading (SAD §5.3 step 2 and step 10 layer 3,
// Q164, Q181): b + 1m = 2025-11-14, so undated m1 is possibly extra and m2
// on 2026-02-06 is certainly not extra. C floats m1 to position 1 and fixes
// m2 at 2. Both name hepb-mono, so C reads hepb-mono-3 alone and lists
// INTERVAL_UNVERIFIABLE for m2 after undated m1. R implies dose 1, whose
// unknown product adds hepb-hexa. In both readings dose 3 has E = m2 + 4w
// = 2026-03-06, Du = max(E, b + 4m = 02-14) = 03-06 and O = 03-13,
// before today. Equal keys, buckets and dates give C's 🔴, but hepb-hexa
// suspends it via R with C's seriesUsed. Without m1, hepb-hexa suspends
// the single reading directly. With notFinished at 06-01, both readings
// have Du < 06-01 and contribute one NOT_ENTERED (Q179). Rota has no dose
// or age limit and Du = max(b + 2m, b + 10w) = 2025-12-23 < 06-01 too.
func TestSuspensionReadsRemovedReading(t *testing.T) {
	t.Parallel()
	e := ruleVariant(t, "illustrative-switch", hepbMonoThree)
	m2 := doseOf("hepb", "m2", dayDate("2026-02-06"), "hepb-mono")
	m2.DoseNumbers = map[string]engine.DoseNumber{"hepb": 2}
	in := engine.Input{
		Today:   mustDate(t, "2026-07-01"),
		Profile: engine.Profile{Birth: dayDate("2025-10-14")},
		Doses:   []engine.DoseRecord{doseOf("hepb", "m1", unknownDate, "hepb-mono"), m2},
	}
	withoutM1 := in
	withoutM1.Doses = []engine.DoseRecord{m2}
	unverifiable := engine.Reason{Code: engine.ReasonIntervalUnverifiable, Params: engine.ReasonParams{Dose: "m2", Number: 2}}
	implied := engine.Reason{Code: engine.ReasonImpliedEarlierDoses, Params: engine.ReasonParams{Numbers: []int{1}}}
	mono := []string{"hepb-mono-3"}
	both := []string{"hepb-hexa", "hepb-mono-3"}
	overdue := at(t, "hepb", engine.BucketOverdue, nextDose(t, 3, "2026-03-06", "2026-03-06", "2026-03-13"), mono, true, unverifiable)
	overdue.Products = []string{"hepb-mono"}
	for _, tc := range []struct {
		name    string
		in      engine.Input
		want    engine.Assessment
		pending []string
	}{
		{"a/removed series suspended", suspendSeries(in, "hepb-hexa"), unknownAt("hepb", mono, true, unverifiable, suspended), nil},
		{"b/no suspension", in, overdue, nil},
		{"c/without m1", suspendSeries(withoutM1, "hepb-hexa"),
			unknownAt("hepb", both, true, implied, safest("hexa", "hepb-hexa", "hepb-mono", "hepb-mono-3"), unverifiable, suspended), nil},
		{"d/counted series suspended", suspendSeries(in, "hepb-mono-3"), unknownAt("hepb", mono, true, unverifiable, suspended), nil},
		{"e/both readings pending", withStatus(t, in, engine.HistoryNotFinished, "2026-06-01"),
			unknownAt("hepb", mono, true, unverifiable, notEntered), []string{"hepb", "rota"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out := historyOutput(t, e, tc.in)
			checkAssessment(t, pick(t, out, "hepb"), tc.want)
			if tc.pending != nil {
				checkPending(t, out, tc.pending...)
			}
		})
	}
}

// TestSuspensionReadsDoubtSeries (SAD §5.3 steps 3 and 4 and step 10 layer
// 3, Q108, Q168): z-a's last day is b + 20y − 1d. For birth year 2019,
// A3 removes it at both ends from b_old = 01-01 (last day 2038-12-31 <
// today), yet at b = 12-31 its own last day is 2039-12-30 ≥ today, so it
// joins doubt there. Both ends are 🔴 under z-b, so the range takes the
// latest dates E = Du = 12-31 + 18y = 2037-12-31, O = 2038-01-07. For
// birth month 2019-05, z-a's last day from b_old is 2039-04-30 < today
// and its own last day from 05-31 is 2039-05-30 ≥ today. The ends again
// agree, with E = Du = 2037-05-31 and O = 2037-06-07. In both cases the
// agreeing results' doubt series reach layer 3, with z-b as seriesUsed.
// Exact 2019-01-01 removes z-a certainly, so its suspension leaves z-b's
// E = Du = 2037-01-01, O = 2037-01-08. Exact 2019-05-24 keeps both
// series because z-a's last day equals today, giving SAFEST_SERIES and
// SERIES_MAY_NOT_COMPLETE{lastDay 2039-05-23} before SUSPENDED.
func TestSuspensionReadsDoubtSeries(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "minimal-max-age-complete")
	in := engine.Input{Today: mustDate(t, "2039-05-23"), Doses: []engine.DoseRecord{}}
	year := engine.RecalledDate{Value: "2019", Precision: engine.Year}
	month := monthDate("2019-05")
	zb := []string{"z-b"}
	rangeSuspended := unknownAt("z", zb, true, suspended)
	yearOverdue := at(t, "z", engine.BucketOverdue, nextDose(t, 1, "2037-12-31", "2037-12-31", "2038-01-07"), zb, true)
	yearOverdue.Products = []string{"zb"}
	dayOverdue := at(t, "z", engine.BucketOverdue, nextDose(t, 1, "2037-01-01", "2037-01-01", "2037-01-08"), zb, false)
	dayOverdue.Products = []string{"zb"}
	mayNotComplete := engine.Reason{Code: engine.ReasonSeriesMayNotComplete, Params: engine.ReasonParams{LastDay: in.Today}}
	for _, tc := range []struct {
		name   string
		birth  engine.RecalledDate
		series string
		want   engine.Assessment
	}{
		{"a/year doubt series suspended", year, "z-a", rangeSuspended},
		{"b/month doubt series suspended", month, "z-a", rangeSuspended},
		{"c/year used series suspended", year, "z-b", rangeSuspended},
		{"d/month used series suspended", month, "z-b", rangeSuspended},
		{"e/year without suspension", year, "", yearOverdue},
		{"f/day certainly out of age for z-a", dayDate("2019-01-01"), "z-a", dayOverdue},
		{"g/day on z-a's last day", dayDate("2019-05-24"), "z-a",
			unknownAt("z", []string{"z-a", "z-b"}, false, safest("za", "z-a", "zb", "z-b"), mayNotComplete, suspended)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			input := in
			input.Profile.Birth = tc.birth
			if tc.series != "" {
				input = suspendSeries(input, tc.series)
			}
			checkAssessment(t, pick(t, historyOutput(t, e, input), "z"), tc.want)
		})
	}
}

// TestPendingReadsRemovedReading (SAD §5.3 steps 2 and 11, Q164, Q179):
// m1 is undated and possibly extra, while x1's product is outside the
// extraDose rule. Earliest dose 1 is 2024-10-01 + 6w = 11-12, so dose 2
// needs at least 11-12 + 4w = 12-10 and x1 on 11-17 is invalid at every
// birth date. C has k = 2 with undated m1 at 1, so it has no due date for
// layer 6. R implies dose 1 and has k = 2 with masked dates at the latest
// birth date: E = x1 + 4w = 2024-12-15, Du = 2024-10-31 + 3m =
// 2025-01-31 and O = 2025-02-07. The older end's Du is 2025-01-01. Both
// readings are ⚪ with key (not complete, 2) and no next dose, so they
// agree. Possibly extra m1 cannot trigger SWITCHED_PRODUCT. With
// notFinished at 2026-04-09, R's Du is before the cutoff and R alone
// lists NOT_ENTERED for hepb, so step 11 keeps it pending with rota.
func TestPendingReadsRemovedReading(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-switch")
	x1 := doseOf("hepb", "x1", dayDate("2024-11-17"), "hexa")
	x1.DoseNumbers = map[string]engine.DoseNumber{"hepb": 2}
	in := engine.Input{
		Today:   mustDate(t, "2026-07-01"),
		Profile: engine.Profile{Birth: monthDate("2024-10")},
		Doses:   []engine.DoseRecord{doseOf("hepb", "m1", unknownDate, "hepb-mono"), x1},
	}
	invalid := engine.Reason{Code: engine.ReasonDoseInvalid, Params: engine.ReasonParams{Checks: []engine.Check{engine.CheckMinInterval}, Dose: "x1", Number: 2}}
	previousUnknown := engine.Reason{Code: engine.ReasonPreviousDoseDateUnknown, Params: engine.ReasonParams{Dose: "m1"}}
	t.Run("a/removed reading pending", func(t *testing.T) {
		t.Parallel()
		out := historyOutput(t, e, withStatus(t, in, engine.HistoryNotFinished, "2026-04-09"))
		checkAssessment(t, pick(t, out, "hepb"), unknownAt("hepb", hexaUsed, true, invalid, previousUnknown, notEntered))
		checkPending(t, out, "hepb", "rota")
	})
	t.Run("b/no history status", func(t *testing.T) {
		t.Parallel()
		out := historyOutput(t, e, in)
		checkAssessment(t, pick(t, out, "hepb"), unknownAt("hepb", hexaUsed, true, invalid, previousUnknown))
		checkPending(t, out)
	})
}
