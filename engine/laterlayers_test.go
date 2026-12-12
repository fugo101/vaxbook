package engine_test

// Issue #82: the series and rules of later runs reach layers 3 and 6 (SAD
// §5.3 steps 7, 8 and 10; Q165–Q167, Q183–Q187, Q190). Issue #97: so do the
// extraDose rules a later run applies at its boundary (Q254–Q257). Rule and
// series windows are in-test variants so the fixtures and goldens stay
// unchanged (Q157).

import (
	"reflect"
	"slices"
	"testing"

	"github.com/fugo101/vaxbook/engine"
	"github.com/fugo101/vaxbook/ruleset"
)

// stagedSeries is a one-dose series of q (minAge 6w, due birth + due) with
// the given stage.
func stagedSeries(t *testing.T, id, due string, stage ruleset.Stage) ruleset.Series {
	t.Helper()
	sr := qSeries(t, id, "", "", "", []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, due)})
	sr.Stage = stage
	return sr
}

// zSeries is an adult-stage two-dose product series of q: dose 1 minAge
// 18y, due birth + 20y6m (P246M, since a span has one unit); dose 2
// minInterval 4w, due dose 1 + 12m.
func zSeries(t *testing.T, id, product, maxComplete string) ruleset.Series {
	t.Helper()
	sr := qSeries(t, id, product, "", maxComplete, []ruleset.DoseRule{
		rule(t, "P18Y", "", "", ruleset.FromBirth, "P246M"),
		rule(t, "", "P4W", "", ruleset.FromFirstDose, "P12M"),
	})
	sr.Stage = ruleset.Adult
	return sr
}

// copyOf returns sr re-issued as "<id>-copy".
func copyOf(sr ruleset.Series) ruleset.Series {
	sr.ID += "-copy"
	return sr
}

// historyBoosterShown is tetanus' history booster on the golden input
// booster-treat-as-due-adult-not-entered: number 3 + 1, E = Du = today,
// O = today + 7d, estimated.
func historyBoosterShown(t *testing.T) engine.Assessment {
	t.Helper()
	return at(t, "tetanus", engine.BucketDue, nextDose(t, 4, "2026-06-15", "2026-06-15", "2026-06-22"),
		tetUsed, true, boosterDue)
}

// reissuedPrimary ends tetanus-primary at cut, appends an identical copy id
// from cut and splits tetanus-booster at cut with the copy as its
// afterSeries (TestBoosterSuccessorAfterReissuedSeries' variant).
func reissuedPrimary(t *testing.T, id, cut string) func(*ruleset.Snapshot) {
	t.Helper()
	return func(s *ruleset.Snapshot) {
		s.Series[0].ValidTo = rulesetDate(t, cut)
		successor := s.Series[0]
		successor.ID, successor.ValidFrom, successor.ValidTo = id, s.Series[0].ValidTo, nil
		s.Series = append(s.Series, successor)
		splitRule(t, "tetanus-booster", cut, func(r *ruleset.Rule) { r.AfterSeries = id })(s)
	}
}

// TestBoosterSuccessorRuleSuspended (step 8 "Later segments" and step 10
// layer 3; Q166, Q185): with last dose 2024-06-01 today's rule gives dose
// 5 at E = 2029-06-01, Du = max(E, last + 10y) = 2034-06-01 and O =
// 2034-06-08. The 2028-01-01 boundary is in (today, O]; the run there
// (identical tetanus-booster-2) gives the same dose and dates, so it
// agrees, and layer 3 now reads its rule as applied and its series
// [tetanus-primary]: suspending the successor makes the booster ⚪
// SUSPENDED as suspending today's rule does, and as it does once the
// successor is in effect (today 2028-01-02). With a second split at
// 2030-01-01 to P20Y (tetanus-booster-2-2) the run there gives Du =
// max(2029-06-01, 2024-06-01 + 20y) = 2044-06-01, so the check fails with
// RULE_CHANGE_PENDING after the booster's reasons; the 2028 run agreed
// before it, so its rule is still read (Q185), the failing one's is not.
func TestBoosterSuccessorRuleSuspended(t *testing.T) {
	t.Parallel()
	in, shown := datedBoosterInput(t), datedBoosterAssessment(t)
	one := ruleVariant(t, "illustrative-boosters", splitRule(t, "tetanus-booster", "2028-01-01", nil),
		ruleset.RuleValidityBounded)
	two := ruleVariant(t, "illustrative-boosters", func(s *ruleset.Snapshot) {
		splitRule(t, "tetanus-booster", "2028-01-01", nil)(s)
		splitRule(t, "tetanus-booster-2", "2030-01-01", func(r *ruleset.Rule) { r.Every = spanOf(t, "P20Y") })(s)
	}, ruleset.RuleValidityBounded, ruleset.RuleValidityBounded)
	afterCut := in
	afterCut.Today = mustDate(t, "2028-01-02")
	susp := unknownAt("tetanus", tetUsed, false, completeR, boosterDue, suspended)
	pend := unknownAt("tetanus", tetUsed, false, completeR, boosterDue, rulePending)
	for _, tc := range []struct {
		name string
		e    *engine.Engine
		in   engine.Input
		want engine.Assessment
	}{
		{"a/successor suspended", one, suspendRule(in, "tetanus-booster-2"), susp},
		{"b/today's rule suspended", one, suspendRule(in, "tetanus-booster"), susp},
		{"c/no suspension", one, in, shown},
		{"d/successor in effect", one, suspendRule(afterCut, "tetanus-booster-2"), susp},
		{"e/failing check", two, in, pend},
		{"f/failing check, agreeing successor suspended", two, suspendRule(in, "tetanus-booster-2"),
			unknownAt("tetanus", tetUsed, false, completeR, boosterDue, rulePending, suspended)},
		{"g/failing check, failing successor suspended", two, suspendRule(in, "tetanus-booster-2-2"), pend},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			checkAssessment(t, pick(t, historyOutput(t, tc.e, tc.in), "tetanus"), tc.want)
		})
	}
}

// TestBoosterLaterSeriesSuspended (step 8 "Later segments" and step 10
// layer 3; Q166): tetanus-primary ends 2028-01-01 and its identical copy
// tetanus-primary-2028 follows, with tetanus-booster-2 after the copy. The
// run at 2028-01-01 counts t1–t3 under the copy, so its booster gives the
// same dose 5 and dates (2029-06-01, 2034-06-01, 2034-06-08) and agrees;
// layer 3 reads its rule and its series [tetanus-primary-2028]. The copy
// is a Q109 twin of tetanus-primary, but the booster check runs at every
// boundary in (today, O] without the identical-segment skip (Q155), so
// this also covers a twin pair on the booster path.
func TestBoosterLaterSeriesSuspended(t *testing.T) {
	t.Parallel()
	in, shown := datedBoosterInput(t), datedBoosterAssessment(t)
	e := ruleVariant(t, "illustrative-boosters", reissuedPrimary(t, "tetanus-primary-2028", "2028-01-01"),
		ruleset.RuleValidityBounded)
	susp := unknownAt("tetanus", tetUsed, false, completeR, boosterDue, suspended)
	for _, tc := range []struct {
		name string
		in   engine.Input
		want engine.Assessment
	}{
		{"a/B's series suspended", suspendSeries(in, "tetanus-primary-2028"), susp},
		{"b/B's rule suspended", suspendRule(in, "tetanus-booster-2"), susp},
		{"c/today's series suspended", suspendSeries(in, "tetanus-primary"), susp},
		{"d/no suspension", in, shown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			checkAssessment(t, pick(t, historyOutput(t, e, tc.in), "tetanus"), tc.want)
		})
	}
}

// TestHistoryBoosterSuccessorSuspended (step 8 "Series ⚪ from the
// history" and step 10 layer 3; Q184): the 45-year-old with no record and
// historyStatus notFinished gets the history booster number 3 + 1 = 4 with
// E = Du = 2026-06-15 and O = 06-22. 06-20 is in (06-15, 06-22]: the check
// reads segment 06-20's run for this birth date (no record: its no-dose
// choice, [tetanus-primary] when only the rule is split, [tetanus-primary-2]
// when the series is re-issued too), whose treatAsDue rule has the same
// overdue date and whose afterSeries is chosen with 3 doses, so number 4
// holds. Its rule and series now reach layer 3: the suspended item is ⚪
// with [BOOSTER_DUE, SUSPENDED] (step 8 dropped the history code) and
// leaves the pending list; flu stays pending. A cut on 06-23 is after O.
func TestHistoryBoosterSuccessorSuspended(t *testing.T) {
	t.Parallel()
	in, shown := goldenInput(t, "booster-treat-as-due-adult-not-entered"), historyBoosterShown(t)
	split := ruleVariant(t, "illustrative-boosters", splitRule(t, "tetanus-booster", "2026-06-20", nil),
		ruleset.RuleValidityBounded)
	reissued := ruleVariant(t, "illustrative-boosters", reissuedPrimary(t, "tetanus-primary-2", "2026-06-20"),
		ruleset.RuleValidityBounded)
	late := ruleVariant(t, "illustrative-boosters", splitRule(t, "tetanus-booster", "2026-06-23", nil),
		ruleset.RuleValidityBounded)
	susp := unknownAt("tetanus", tetUsed, true, boosterDue, suspended)
	for _, tc := range []struct {
		name    string
		e       *engine.Engine
		in      engine.Input
		want    engine.Assessment
		pending []string
	}{
		{"a/successor rule suspended", split, suspendRule(in, "tetanus-booster-2"), susp, []string{"flu"}},
		{"b/no suspension", split, in, shown, []string{"flu"}},
		{"c/B's series suspended", reissued, suspendSeries(in, "tetanus-primary-2"), susp, []string{"flu"}},
		{"d/re-issued, no suspension", reissued, in, shown, []string{"flu"}},
		{"e/successor after O suspended", late, suspendRule(in, "tetanus-booster-2"), shown, []string{"flu"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out := historyOutput(t, tc.e, tc.in)
			checkAssessment(t, pick(t, out, "tetanus"), tc.want)
			checkPending(t, out, tc.pending...)
		})
	}
}

// TestHistoryBoosterDoubtSeriesSuspended (step 3 A3, step 8 and step 10
// layer 3; Q168, amended Q184 and Q190): tetanus-d is a copy of
// tetanus-primary for catalog product tx from 2026-06-20 with maxAgeComplete
// 45y. Today's segment has only tetanus-primary, so every evaluated birth
// date gets the history booster (number 4, O 06-22; at 1981-12-31 the
// person is 44, certainly an adult). The run at 06-20 (no record: the
// no-dose result there) has tetanus-primary and tetanus-d, whose last day
// is b + 45y − 1d: at 1981-01-01 that is 2025-12-31 < 06-20, certainly
// out; at 1981-12-31 it is 2026-12-30, so it is kept for that exact date,
// and over the year 1981 the limit from b_old removes it at the 12-31 end
// but not certainly: it is that run's A3 doubt series (Q108). afterSeries
// tetanus-primary is in the run's series with 3 doses at both ends, so the
// booster holds, the ends agree, and layer 3 reads each run's series and
// doubt series: the year range is ⚪ like its day 1981-12-31.
func TestHistoryBoosterDoubtSeriesSuspended(t *testing.T) {
	t.Parallel()
	e := ruleVariant(t, "illustrative-boosters", func(s *ruleset.Snapshot) {
		d := s.Series[0]
		d.ID, d.ValidFrom, d.MaxAgeComplete, d.Product = "tetanus-d", rulesetDate(t, "2026-06-20"), spanOf(t, "P45Y"), new("tx")
		s.Series = append(s.Series, d)
		s.Products = append(s.Products, ruleset.Product{ID: "tx", Name: "tx", Diseases: []string{"tetanus"}})
	})
	in, shown := goldenInput(t, "booster-treat-as-due-adult-not-entered"), historyBoosterShown(t)
	susp := unknownAt("tetanus", tetUsed, true, boosterDue, suspended)
	withBirth := func(birth engine.RecalledDate) engine.Input {
		out := in
		out.Profile.Birth = birth
		return out
	}
	year := withBirth(engine.RecalledDate{Value: "1981", Precision: engine.Year})
	for _, tc := range []struct {
		name string
		in   engine.Input
		want engine.Assessment
	}{
		{"f/year, doubt series suspended", suspendSeries(year, "tetanus-d"), susp},
		{"g/day kept, series suspended", suspendSeries(withBirth(dayDate("1981-12-31")), "tetanus-d"), susp},
		{"h/year, no suspension", year, shown},
		{"i/day certainly out, series suspended", suspendSeries(withBirth(dayDate("1981-01-01")), "tetanus-d"), shown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out := historyOutput(t, e, tc.in)
			checkAssessment(t, pick(t, out, "tetanus"), tc.want)
			checkPending(t, out, "flu")
		})
	}
}

// twinSnapshot is q with twin series v-2025 (until 2026-01-01) and v-2026
// (from then), each: dose 1 minAge 6w due birth + 2m; dose 2 minInterval
// 4w due previous + 2m.
func twinSnapshot(t *testing.T) *ruleset.Snapshot {
	t.Helper()
	v := func(id string) ruleset.Series {
		return qSeries(t, id, "", "", "", []ruleset.DoseRule{
			rule(t, "P6W", "", "", ruleset.FromBirth, "P2M"),
			rule(t, "", "P4W", "", ruleset.FromPreviousDose, "P2M"),
		})
	}
	return oneDiseaseSnapshot(nil, ws(t, v("v-2025"), "", "2026-01-01", "", ""), ws(t, v("v-2026"), "2026-01-01", "", "", ""))
}

// TestSuspensionOverTwinSeries (step 7 "Which boundaries" and step 10 layer
// 3; Q165, Q183): birth 2025-08-28, d1 2025-11-30 (b + 6w = 10-09, valid).
// Dose 2: E = 11-30 + 4w = 2025-12-28, Du = 11-30 + 2m = 2026-01-30, O =
// 02-06; today 12-31 ≥ E → 🟠. B = 2026-01-01 is in (today, O], but the
// segments are twins, so the series later runs skip it and make no run
// (Q109, unchanged); the twin of today's v-2025 there is v-2026, which
// produces the shown dates from B on and now reaches layer 3.
func TestSuspensionOverTwinSeries(t *testing.T) {
	t.Parallel()
	e := newEngine(t, twinSnapshot(t))
	birth, d1 := dayDate("2025-08-28"), qDose("d1", "2025-11-30")
	in := engine.Input{Today: mustDate(t, "2025-12-31"), Profile: engine.Profile{Birth: birth}, Doses: []engine.DoseRecord{d1}}
	afterCut := in
	afterCut.Today = mustDate(t, "2026-01-02")
	due := engine.Assessment{Disease: "q", Bucket: engine.BucketDue, NextDose: nextDose(t, 2, "2025-12-28", "2026-01-30", "2026-02-06"),
		SeriesUsed: []string{"v-2025"}}
	for _, tc := range []struct {
		name string
		in   engine.Input
		want engine.Assessment
	}{
		{"a/no suspension", in, due},
		{"b/twin suspended", suspendSeries(in, "v-2026"), unknownAt("q", []string{"v-2025"}, false, suspended)},
		{"c/today's series suspended", suspendSeries(in, "v-2025"), unknownAt("q", []string{"v-2025"}, false, suspended)},
		{"d/twin in effect", suspendSeries(afterCut, "v-2026"), unknownAt("q", []string{"v-2026"}, false, suspended)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			checkAssessment(t, pick(t, historyOutput(t, e, tc.in), "q"), tc.want)
		})
	}
	t.Run("e/the twin is still skipped", func(t *testing.T) {
		t.Parallel()
		noLaterRun(t, e, "q", "2025-12-31", birth, d1)
	})
}

// TestSuspensionOverTwinAfterRun (step 7 "Which boundaries" and "Merge",
// step 10 layer 3; Q165, Q183): birth 2025-10-26, no dose, today
// 2025-12-31. On P, today's t-2025 gives E = 2025-12-07, Du = 2026-01-26,
// O = 02-02. The run at 01-01 (t-2026: Du_B = 12-26, O_B = 01-02; 🟠,
// clean, k = 1) joins (as in TestHistoryLayersJoinedRunDue). 01-15 is a
// twin boundary, skipped; the twin there of the joined run's t-2026 is
// t-2026-copy (the twins of the series that hold the result before the
// boundary, here the joined run's). On F, 01-01 is a twin boundary
// (t-2025-copy noted) and 01-15 has no series, so the run there is ⚪, the
// merge fails and the result is ⚪ RULE_CHANGE_PENDING; the twin noted
// before the failing run is still read, as a joined run is (SAD step 7
// "Merge": the Otherwise result carries both too).
func TestSuspensionOverTwinAfterRun(t *testing.T) {
	t.Parallel()
	ch := ruleset.Childhood
	p := newEngine(t, oneDiseaseSnapshot(nil,
		ws(t, stagedSeries(t, "t-2025", "P3M", ch), "", "2026-01-01", "", ""),
		ws(t, stagedSeries(t, "t-2026", "P2M", ch), "2026-01-01", "2026-01-15", "", ""),
		ws(t, stagedSeries(t, "t-2026-copy", "P2M", ch), "2026-01-15", "", "", "")))
	f := newEngine(t, oneDiseaseSnapshot(nil,
		ws(t, stagedSeries(t, "t-2025", "P3M", ch), "", "2026-01-01", "", ""),
		ws(t, stagedSeries(t, "t-2025-copy", "P3M", ch), "2026-01-01", "2026-01-15", "", "")))
	birth := dayDate("2025-10-26")
	in := engine.Input{Today: mustDate(t, "2025-12-31"), Profile: engine.Profile{Birth: birth}, Doses: []engine.DoseRecord{}}
	used := []string{"t-2025"}
	t.Run("a/joined run, no suspension", func(t *testing.T) {
		t.Parallel()
		checkAssessment(t, pick(t, historyOutput(t, p, in), "q"), engine.Assessment{Disease: "q", Bucket: engine.BucketDue,
			NextDose: nextDose(t, 1, "2025-12-07", "2026-01-26", "2026-02-02"), SeriesUsed: used})
		laterRunsAre(t, p, "2025-12-31", birth, []engine.LaterView{{B: mustDate(t, "2026-01-01"), AtK: []string{"t-2026"}}})
	})
	for _, tc := range []struct {
		name string
		e    *engine.Engine
		in   engine.Input
		want engine.Assessment
	}{
		{"b/twin of the joined run suspended", p, suspendSeries(in, "t-2026-copy"), unknownAt("q", used, false, suspended)},
		{"c/joined run's series suspended", p, suspendSeries(in, "t-2026"), unknownAt("q", used, false, suspended)},
		{"d/failing run", f, in, unknownAt("q", used, false, rulePending)},
		{"e/failing run, earlier twin suspended", f, suspendSeries(in, "t-2025-copy"),
			unknownAt("q", used, false, rulePending, suspended)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			checkAssessment(t, pick(t, historyOutput(t, tc.e, tc.in), "q"), tc.want)
		})
	}
}

// TestSuspensionOverTwinOnlyProducer (step 10 layer 3; Q183, F11.8 "only
// the items that series produced"): x ([6w, 2y), due b + 2y) and y ([2y,
// —), due b + 30m) are both re-issued unchanged on 2026-01-03. Birth
// 2024-01-01, no dose, today 2025-12-29: the bracket [6w, 2y) chooses x,
// 🟠 {1, 2024-02-12, 2026-01-01, 2026-01-08} (as in
// TestLaterRunIdenticalSegments). 01-03 is a twin boundary in (today, O],
// skipped; only x's twin x-copy joins. Suspending y-copy changes nothing,
// as suspending y on the windowless snapshot changes nothing.
func TestSuspensionOverTwinOnlyProducer(t *testing.T) {
	t.Parallel()
	x, y := stagedSeries(t, "x", "P2Y", ruleset.Childhood), stagedSeries(t, "y", "P30M", ruleset.Childhood)
	const cut = "2026-01-03"
	e := newEngine(t, oneDiseaseSnapshot(nil,
		ws(t, x, "", cut, "P6W", "P2Y"), ws(t, copyOf(x), cut, "", "P6W", "P2Y"),
		ws(t, y, "", cut, "P2Y", ""), ws(t, copyOf(y), cut, "", "P2Y", "")))
	birth := dayDate("2024-01-01")
	in := engine.Input{Today: mustDate(t, "2025-12-29"), Profile: engine.Profile{Birth: birth}, Doses: []engine.DoseRecord{}}
	due := engine.Assessment{Disease: "q", Bucket: engine.BucketDue, NextDose: nextDose(t, 1, "2024-02-12", "2026-01-01", "2026-01-08"),
		SeriesUsed: []string{"x"}}
	for _, tc := range []struct {
		name string
		in   engine.Input
		want engine.Assessment
	}{
		{"a/no suspension", in, due},
		{"b/twin of the producer suspended", suspendSeries(in, "x-copy"), unknownAt("q", []string{"x"}, false, suspended)},
		{"c/twin of another series suspended", suspendSeries(in, "y-copy"), due},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			checkAssessment(t, pick(t, historyOutput(t, e, tc.in), "q"), tc.want)
		})
	}
	t.Run("d/the twin is still skipped", func(t *testing.T) {
		t.Parallel()
		noLaterRun(t, e, "q", "2025-12-29", birth)
	})
}

// zInput is q's input of items 4d and 4e: today 2039-05-23, no dose.
func zInput(t *testing.T, birth engine.RecalledDate) engine.Input {
	t.Helper()
	return engine.Input{Today: mustDate(t, "2039-05-23"), Profile: engine.Profile{Birth: birth}, Doses: []engine.DoseRecord{}}
}

// zShown is the shown result of items 4d and 4e for birth year 2019: z-b's
// dates at the 2019-12-31 end, E = 2037-12-31, Du = 2040-06-30, O =
// 2040-07-07, not yet scheduled (Du more than six months away).
func zShown(t *testing.T) engine.Assessment {
	t.Helper()
	a := at(t, "q", "", nextDose(t, 1, "2037-12-31", "2040-06-30", "2040-07-07"), []string{"z-b"}, true)
	a.Block, a.Products = engine.BlockNotYetScheduled, []string{"zb"}
	return a
}

// zFirstDay is z-b's result for the exact birth date 2019-01-01, where z-a
// is certainly out: E = 2037-01-01, Du = 2039-07-01, O = 2039-07-08.
func zFirstDay(t *testing.T) engine.Assessment {
	t.Helper()
	a := at(t, "q", engine.BucketUpcoming, nextDose(t, 1, "2037-01-01", "2039-07-01", "2039-07-08"), []string{"z-b"}, false)
	a.Products = []string{"zb"}
	return a
}

// TestSuspensionOverTwinOfDoubtSeries (steps 3, 4 and 7, step 10 layer 3;
// Q108, Q168, amended Q183): z-a (product za, maxAgeComplete 20y) and z-b
// (zb, 25y) are both re-issued unchanged on 2039-06-01. Birth year 2019
// evaluates 2019-01-01 and 2019-12-31 (no bracket, one sub-range). At
// 01-01 z-a's last day 2038-12-31 is before today, so A3 removes it
// certainly; z-b gives E = 2037-01-01, Du = 2039-07-01, O = 07-08. At 12-31
// z-a is removed by the limit from b_old but its own last day 2039-12-30
// is not before today, so it is the A3 doubt series there; z-b gives E =
// 2037-12-31, Du = 2040-06-30, O = 2040-07-07. The ends agree (no run
// made), the latest is shown and layer 3 reads both ends' series and the
// doubt series (Q168). 2039-06-01 is a twin boundary in (today, O] at both
// ends, so no run is made; the series that hold the result before it are
// z-b and, at 12-31, the doubt series z-a, so z-a-copy and z-b-copy join.
// At the exact date 2019-12-31 z-a is kept, so both series are candidates
// and z-a's last day for dose 1, 2039-12-30 − 4w = 2039-12-02, caps Du and
// O; z-a's twin is read there too, so the range is ⚪ like that day. At
// the exact date 2019-01-01 neither z-a nor its copy produced the item.
func TestSuspensionOverTwinOfDoubtSeries(t *testing.T) {
	t.Parallel()
	za, zb := zSeries(t, "z-a", "za", "P20Y"), zSeries(t, "z-b", "zb", "P25Y")
	const cut = "2039-06-01"
	e := newEngine(t, oneDiseaseSnapshot([]string{"za", "zb"},
		ws(t, za, "", cut, "", ""), ws(t, copyOf(za), cut, "", "", ""),
		ws(t, zb, "", cut, "", ""), ws(t, copyOf(zb), cut, "", "", "")))
	year := zInput(t, engine.RecalledDate{Value: "2019", Precision: engine.Year})
	zbOnly := []string{"z-b"}
	for _, tc := range []struct {
		name string
		in   engine.Input
		want engine.Assessment
	}{
		{"a/year, no suspension", year, zShown(t)},
		{"b/year, twin of the doubt series suspended", suspendSeries(year, "z-a-copy"), unknownAt("q", zbOnly, true, suspended)},
		{"c/day kept, twin suspended", suspendSeries(zInput(t, dayDate("2019-12-31")), "z-a-copy"),
			unknownAt("q", []string{"z-a", "z-b"}, false, safest("za", "z-a", "zb", "z-b"), capped("2039-12-02"), suspended)},
		{"d/year, doubt series suspended", suspendSeries(year, "z-a"), unknownAt("q", zbOnly, true, suspended)},
		{"e/day certainly out, twin suspended", suspendSeries(zInput(t, dayDate("2019-01-01")), "z-a-copy"), zFirstDay(t)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			checkAssessment(t, pick(t, historyOutput(t, e, tc.in), "q"), tc.want)
		})
	}
}

// TestSuspensionOverJoinedRunDoubtSeries (steps 3, 4 and 7, step 10 layer
// 3; Q108, Q131 (a), amended Q190): z-a starts 2039-06-01 and z-b is
// unbounded, so today's segment has only z-b and both ends of birth year
// 2019 show z-b's dates as in TestSuspensionOverTwinOfDoubtSeries.
// 2039-06-01 is in (today, O] at both ends and the segments differ, so
// each end runs there. At 01-01 z-a's last day 2038-12-31 is before B:
// removed certainly. At 12-31 z-a is removed by the limit from b_old but
// not certainly: it is the run's own A3 doubt series. Both runs keep only
// z-b, are clean with k = 1 and join, and the ends agree (same ranKey).
// Layer 3 now reads the joined run's doubt series too. At the exact date
// 2019-12-31 the run at B keeps z-a and z-b; z-a offers za, not a shown
// product, so it does not cap the merged dates (no dose given, Q124 (a))
// and z-a joins laterSeries (Q131 (a)): that day is ⚪, and so is the year.
func TestSuspensionOverJoinedRunDoubtSeries(t *testing.T) {
	t.Parallel()
	za, zb := zSeries(t, "z-a", "za", "P20Y"), zSeries(t, "z-b", "zb", "P25Y")
	e := newEngine(t, oneDiseaseSnapshot([]string{"za", "zb"}, ws(t, za, "2039-06-01", "", "", ""), zb))
	yearBirth := engine.RecalledDate{Value: "2019", Precision: engine.Year}
	year := zInput(t, yearBirth)
	B := mustDate(t, "2039-06-01")
	zbOnly := []string{"z-b"}
	t.Run("a/year, no suspension", func(t *testing.T) {
		t.Parallel()
		checkAssessment(t, pick(t, historyOutput(t, e, year), "q"), zShown(t))
		laterRunsAre(t, e, "2039-05-23", yearBirth, []engine.LaterView{{B: B, AtK: zbOnly}})
	})
	t.Run("b/year, the joined run's doubt series suspended", func(t *testing.T) {
		t.Parallel()
		checkAssessment(t, pick(t, historyOutput(t, e, suspendSeries(year, "z-a")), "q"), unknownAt("q", zbOnly, true, suspended))
	})
	t.Run("c/day kept, series suspended", func(t *testing.T) {
		t.Parallel()
		day := dayDate("2019-12-31")
		checkAssessment(t, pick(t, historyOutput(t, e, suspendSeries(zInput(t, day), "z-a")), "q"), unknownAt("q", zbOnly, false, suspended))
		laterRunsAre(t, e, "2039-05-23", day, []engine.LaterView{{B: B, AtK: []string{"z-a", "z-b"}}})
	})
	t.Run("d/day certainly out, series suspended", func(t *testing.T) {
		t.Parallel()
		checkAssessment(t, pick(t, historyOutput(t, e, suspendSeries(zInput(t, dayDate("2019-01-01")), "z-a")), "q"), zFirstDay(t))
	})
}

// TestHistoryLayersJoinedRunStage (step 10 layer 6 option 2; #55, Q167):
// L(a, b) has t-2025 (stage a, due b + 3m) until 2026-01-01 and t-2026
// (stage b, due b + 2m) from then. Birth 2025-10-26, no dose, today
// 2025-12-31, forgotChildhood at 2025-12-31. As in
// TestHistoryLayersJoinedRunDue, the run at 01-01 joins with its own Du_B
// = 2025-12-26 < 12-31, so layer 6's due date is 12-26 (#55). Option 2
// needs no dose record (none) and a childhood-stage series: until now only
// today's t-2025 was tested, now the joined run's t-2026 is too. A child
// (born 2025), so no variant; FORGOT_CHILDHOOD never makes a disease
// pending. With the later runs switched off nothing is joined, so only
// the joined run's stage masks.
func TestHistoryLayersJoinedRunStage(t *testing.T) {
	t.Parallel()
	engineOf := func(a, b ruleset.Stage) *engine.Engine {
		return newEngine(t, oneDiseaseSnapshot(nil,
			ws(t, stagedSeries(t, "t-2025", "P3M", a), "", "2026-01-01", "", ""),
			ws(t, stagedSeries(t, "t-2026", "P2M", b), "2026-01-01", "", "", "")))
	}
	in := withStatus(t, engine.Input{Today: mustDate(t, "2025-12-31"), Profile: engine.Profile{Birth: dayDate("2025-10-26")},
		Doses: []engine.DoseRecord{}}, engine.HistoryForgotChildhood, "2025-12-31")
	used := []string{"t-2025"}
	shown := engine.Assessment{Disease: "q", Bucket: engine.BucketDue, NextDose: nextDose(t, 1, "2025-12-07", "2026-01-26", "2026-02-02"),
		SeriesUsed: used}
	for _, tc := range []struct {
		name string
		a, b ruleset.Stage
		want engine.Assessment
	}{
		{"a/adult today, childhood joined", ruleset.Adult, ruleset.Childhood, unknownAt("q", used, false, forgot)},
		{"b/childhood today, adult joined", ruleset.Childhood, ruleset.Adult, unknownAt("q", used, false, forgot)},
		{"c/both adult", ruleset.Adult, ruleset.Adult, shown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out := historyOutput(t, engineOf(tc.a, tc.b), in)
			checkAssessment(t, pick(t, out, "q"), tc.want)
			checkPending(t, out)
		})
	}
	t.Run("d/later runs off", func(t *testing.T) {
		t.Parallel()
		out, err := engine.EvaluateWithoutLaterRuns(engineOf(ruleset.Adult, ruleset.Childhood), in)
		if err != nil {
			t.Fatal(err)
		}
		checkAssessment(t, pick(t, out, "q"), shown)
	})
}

// choiceAtB ends tetanus-primary on 2026-06-20; from then tetanus-primary-2
// (a copy, start age [0d, 18y), keeping only its first two doses when
// short) and tetanus-adult (a copy, [18y, —)) follow, and tetanus-booster
// is split there with the given afterSeries.
func choiceAtB(t *testing.T, after string, short bool) func(*ruleset.Snapshot) {
	t.Helper()
	return func(s *ruleset.Snapshot) {
		const cut = "2026-06-20"
		s.Series[0].ValidTo = rulesetDate(t, cut)
		child := s.Series[0]
		child.ID, child.ValidFrom, child.ValidTo = "tetanus-primary-2", rulesetDate(t, cut), nil
		child.StartAge = &ruleset.StartAge{Min: *spanOf(t, "P0D"), Max: spanOf(t, "P18Y")}
		adult := child
		adult.ID = "tetanus-adult"
		adult.StartAge = &ruleset.StartAge{Min: *spanOf(t, "P18Y")}
		if short {
			child.Plans = slices.Clone(child.Plans)
			child.Plans[0].Doses = child.Plans[0].Doses[:2]
		}
		s.Series = append(s.Series, child, adult)
		splitRule(t, "tetanus-booster", cut, func(r *ruleset.Rule) { r.AfterSeries = after })(s)
	}
}

// TestHistoryBoosterReadsChoiceAtB (step 8 "Series ⚪ from the history";
// PR79:5 gap 1, Q187): today's segment gives tetanus-primary's dose 1
// (due 1981-08-15 < 06-15), so the 45-year-old with no record is ⚪
// NOT_ENTERED{everVaccinated}; step 8 from the history gives number 3 + 1
// = 4, O = 06-22. 06-20 is in (06-15, 06-22]: the run there for birth
// 1981-06-15 (no record, so segment 06-20's no-dose choice at 06-20, age
// 45) chooses tetanus-adult. With afterSeries tetanus-primary-2 the booster
// does not follow that choice, so the S5 ⚪ stays and tetanus is pending
// again; with tetanus-adult (3 doses) it holds. When tetanus-primary-2 has
// only two doses, the run's series list is [1] (tetanus-adult only), and
// the count is that of tetanus-adult, the chosen series: 3 + 1 = 4.
func TestHistoryBoosterReadsChoiceAtB(t *testing.T) {
	t.Parallel()
	in := goldenInput(t, "booster-treat-as-due-adult-not-entered")
	flu := unknownAt("flu", fluUsed, false, notEnteredV)
	for _, tc := range []struct {
		name    string
		after   string
		short   bool
		want    engine.Assessment
		pending []string
	}{
		{"a/afterSeries not chosen at B", "tetanus-primary-2", false, unknownAt("tetanus", tetUsed, false, notEnteredV),
			[]string{"tetanus", "flu"}},
		{"b/afterSeries chosen at B", "tetanus-adult", false, historyBoosterShown(t), []string{"flu"}},
		{"c/afterSeries chosen at B after a shorter series", "tetanus-adult", true, historyBoosterShown(t), []string{"flu"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			e := ruleVariant(t, "illustrative-boosters", choiceAtB(t, tc.after, tc.short),
				ruleset.FirstDoseMinAgeAboveStartAge, ruleset.RuleValidityBounded)
			out := historyOutput(t, e, in)
			checkAssessment(t, pick(t, out, "tetanus"), tc.want)
			checkAssessment(t, pick(t, out, "flu"), flu)
			checkPending(t, out, tc.pending...)
		})
	}
}

// TestHistoryBoosterCleanOverdue (PR79:5 gap 2): tetanus' series result
// (dose 1 due 1981-08-15, 🔴, clean) reports O = 08-22 before layer 6
// masks it; the history booster then reports its O = today + 7d =
// 2026-06-22. Flu's dose 1 (due 1981-12-15) reports 12-22, and flu-season
// has no treatAsDue, so flu has no history booster.
func TestHistoryBoosterCleanOverdue(t *testing.T) {
	t.Parallel()
	got, err := engine.CleanOverdues(loadEngine(t, "illustrative-boosters"), goldenInput(t, "booster-treat-as-due-adult-not-entered"))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]engine.Date{
		"tetanus": {mustDate(t, "1981-08-22"), mustDate(t, "2026-06-22")},
		"flu":     {mustDate(t, "1981-12-22")},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("CleanOverdues: got %v, want %v", got, want)
	}
}

// splitBirthDose is illustrative-switch with hepb-birth-dose at maxAgeAtDose
// P3M, valid [2026-03-01, 2026-04-01), followed by the successors in
// order: hepb-birth-dose-2 from 2026-04-01, valid until to2 when it is not
// "", and then an identical hepb-birth-dose-3 from to2. With seriesEnd,
// hepb-hexa also ends at to2, so the segment from to2 has no series.
// Validate gives one RULE_VALIDITY_BOUNDED per bounded rule.
func splitBirthDose(t *testing.T, to2 string, seriesEnd bool) *engine.Engine {
	t.Helper()
	warns := []ruleset.ProblemCode{ruleset.RuleValidityBounded}
	if to2 != "" {
		warns = append(warns, ruleset.RuleValidityBounded)
	}
	return ruleVariant(t, "illustrative-switch", func(s *ruleset.Snapshot) {
		r := ruleIn(t, s, "hepb-birth-dose")
		r.MaxAgeAtDose, r.ValidFrom = spanOf(t, "P3M"), rulesetDate(t, "2026-03-01")
		splitRule(t, "hepb-birth-dose", "2026-04-01", nil)(s)
		if to2 != "" {
			splitRule(t, "hepb-birth-dose-2", to2, func(x *ruleset.Rule) { x.ID = "hepb-birth-dose-3" })(s)
		}
		if seriesEnd {
			s.Series[0].ValidTo = rulesetDate(t, to2)
		}
	}, warns...)
}

// TestExtraDoseSuccessorSuspended (step 7 "Later segments" and step 10
// layer 3; issue #97, Q254): birth 2026-01-01, m1 hepb-mono 2026-02-15, h1
// hexa 2026-03-15. m1 is before birth + 3m = 04-01, so the rule in effect
// on the evaluation date removes it: hepb-birth-dose today (it is not in
// effect on 02-15), hepb-birth-dose-2 at B = 04-01. h1 is dose 1 and dose
// 2 is E = Du = h1 + 4w = 04-12, O = 04-19 → 🟡 with [hexa]. Before 04-01
// the run at B joins, so the shown dates from B on rest on
// hepb-birth-dose-2, and suspending it now gives ⚪ SUSPENDED as suspending
// hepb-birth-dose does. From 04-01 on no run applies hepb-birth-dose (it is
// not in effect on today or on 02-15), so suspending it changes nothing.
func TestExtraDoseSuccessorSuspended(t *testing.T) {
	t.Parallel()
	e := splitBirthDose(t, "", false)
	shown := at(t, "hepb", engine.BucketUpcoming, nextDose(t, 2, "2026-04-12", "2026-04-12", "2026-04-19"), hexaUsed, false)
	shown.Products = []string{"hexa"}
	susp := unknownAt("hepb", hexaUsed, false, suspended)
	for _, tc := range []struct {
		today, suspend string
		want           engine.Assessment
	}{
		{"2026-03-20", "", shown},
		{"2026-03-20", "hepb-birth-dose", susp},
		{"2026-03-20", "hepb-birth-dose-2", susp},
		{"2026-03-31", "", shown},
		{"2026-03-31", "hepb-birth-dose", susp},
		{"2026-03-31", "hepb-birth-dose-2", susp},
		{"2026-04-01", "", shown},
		{"2026-04-01", "hepb-birth-dose", shown},
		{"2026-04-01", "hepb-birth-dose-2", susp},
		{"2026-04-02", "", shown},
		{"2026-04-02", "hepb-birth-dose", shown},
		{"2026-04-02", "hepb-birth-dose-2", susp},
	} {
		name := tc.suspend
		if name == "" {
			name = "none"
		}
		t.Run(tc.today+"/"+name, func(t *testing.T) {
			t.Parallel()
			in := engine.Input{
				Today: mustDate(t, tc.today), Profile: engine.Profile{Birth: dayDate("2026-01-01")},
				Doses: []engine.DoseRecord{
					doseOf("hepb", "m1", dayDate("2026-02-15"), "hepb-mono"),
					doseOf("hepb", "h1", dayDate("2026-03-15"), "hexa"),
				},
			}
			if tc.suspend != "" {
				in = suspendRule(in, tc.suspend)
			}
			checkAssessment(t, pick(t, historyOutput(t, e, in), "hepb"), tc.want)
		})
	}
}

// TestExtraDoseSuccessorScope (step 7 "Later segments" and step 10 layer
// 3; issue #97, Q254–Q256): today 2026-03-20.
//   - No dose left (a): birth 2026-02-20 and m1 hepb-mono 2026-03-01 alone.
//     m1 is in hepb-birth-dose's window and before birth + 3m, so it is
//     removed today and at B; dose 1 is E = b + 6w = 04-03, Du = b + 2m =
//     04-20, O = 04-27 → 🟡. The run at 04-01 joins: suspending
//     hepb-birth-dose-2 gives ⚪ SUSPENDED.
//   - A successor after O (b, c): with hepb-birth-dose-2 until 2026-05-01
//     and hepb-birth-dose-3 from then, the repro input still shows O =
//     04-19, so no run is made at 05-01: suspending hepb-birth-dose-3
//     changes nothing, suspending hepb-birth-dose-2 gives ⚪ SUSPENDED.
//   - A failing run (d–f): with hepb-birth-dose-2 until 2026-04-10,
//     hepb-birth-dose-3 from then and hepb-hexa ending on 04-10, the run at
//     04-10 removes m1 with hepb-birth-dose-3 but has no series (⚪
//     NO_SERIES_IN_EFFECT), so it fails: ⚪ RULE_CHANGE_PENDING. The run at
//     04-01 joined before it, so its rule is still read (as Q185 does for
//     booster rules); the failing run's rule is not (Q256).
func TestExtraDoseSuccessorScope(t *testing.T) {
	t.Parallel()
	today := mustDate(t, "2026-03-20")
	repro := engine.Input{Today: today, Profile: engine.Profile{Birth: dayDate("2026-01-01")}, Doses: []engine.DoseRecord{
		doseOf("hepb", "m1", dayDate("2026-02-15"), "hepb-mono"), doseOf("hepb", "h1", dayDate("2026-03-15"), "hexa"),
	}}
	noDose := engine.Input{Today: today, Profile: engine.Profile{Birth: dayDate("2026-02-20")}, Doses: []engine.DoseRecord{
		doseOf("hepb", "m1", dayDate("2026-03-01"), "hepb-mono"),
	}}
	shown := at(t, "hepb", engine.BucketUpcoming, nextDose(t, 2, "2026-04-12", "2026-04-12", "2026-04-19"), hexaUsed, false)
	first := at(t, "hepb", engine.BucketUpcoming, nextDose(t, 1, "2026-04-03", "2026-04-20", "2026-04-27"), hexaUsed, false)
	shown.Products, first.Products = []string{"hexa"}, []string{"hexa"}
	susp := unknownAt("hepb", hexaUsed, false, suspended)
	pend := unknownAt("hepb", hexaUsed, false, rulePending)
	one, late, fails := splitBirthDose(t, "", false), splitBirthDose(t, "2026-05-01", false), splitBirthDose(t, "2026-04-10", true)
	for _, tc := range []struct {
		name string
		e    *engine.Engine
		in   engine.Input
		want engine.Assessment
	}{
		{"a/no dose left, successor suspended", one, suspendRule(noDose, "hepb-birth-dose-2"), susp},
		{"a/no dose left, no suspension", one, noDose, first},
		{"b/successor after O suspended", late, suspendRule(repro, "hepb-birth-dose-3"), shown},
		{"c/joined successor suspended", late, suspendRule(repro, "hepb-birth-dose-2"), susp},
		{"d/failing run, no suspension", fails, repro, pend},
		{"e/failing run, joined successor suspended", fails, suspendRule(repro, "hepb-birth-dose-2"),
			unknownAt("hepb", hexaUsed, false, rulePending, suspended)},
		{"f/failing run, its own rule suspended", fails, suspendRule(repro, "hepb-birth-dose-3"), pend},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			checkAssessment(t, pick(t, historyOutput(t, tc.e, tc.in), "hepb"), tc.want)
		})
	}
}

// TestBoosterExtraSuccessorSuspended (step 8 "Later segments" and step 10
// layer 3; issue #97, Q254): illustrative-boosters with product tet-mono
// [tetanus] and rule tet-extra {extraDose, [tet-mono], P1M} split at
// 2028-01-01 into an identical tet-extra-2. datedBoosterInput plus m
// tet-mono on 2000-01-10 (before birth + 1m): m is removed today by
// tet-extra and at B by tet-extra-2, so the booster stays dose 5 at
// 2029-06-01, 2034-06-01, 2034-06-08, and the run at B agrees. Its
// extraDose rule now reaches layer 3 with its booster rule. With
// tetanus-booster also split at 2028-01-01 into tetanus-booster-2 with
// every P20Y (d, e), the run at B gives Du 2044-06-01, so the check fails:
// ⚪ RULE_CHANGE_PENDING, and tet-extra-2, which only the failing run
// applied, is not read (Q256).
func TestBoosterExtraSuccessorSuspended(t *testing.T) {
	t.Parallel()
	variant := func(boosterSplit bool) *engine.Engine {
		warns := []ruleset.ProblemCode{ruleset.RuleValidityBounded}
		if boosterSplit {
			warns = append(warns, ruleset.RuleValidityBounded)
		}
		return ruleVariant(t, "illustrative-boosters", func(s *ruleset.Snapshot) {
			s.Products = append(s.Products, ruleset.Product{ID: "tet-mono", Name: "tet-mono", Diseases: []string{"tetanus"}})
			s.Rules = append(s.Rules, ruleset.Rule{ID: "tet-extra", Kind: ruleset.RuleExtraDose, Disease: "tetanus",
				Products: []string{"tet-mono"}, MaxAgeAtDose: spanOf(t, "P1M")})
			splitRule(t, "tet-extra", "2028-01-01", nil)(s)
			if boosterSplit {
				splitRule(t, "tetanus-booster", "2028-01-01", func(r *ruleset.Rule) { r.Every = spanOf(t, "P20Y") })(s)
			}
		}, warns...)
	}
	e, fails := variant(false), variant(true)
	in := datedBoosterInput(t)
	in.Doses = append(in.Doses, doseOf("tetanus", "m", dayDate("2000-01-10"), "tet-mono"))
	susp := unknownAt("tetanus", tetUsed, false, completeR, boosterDue, suspended)
	pend := unknownAt("tetanus", tetUsed, false, completeR, boosterDue, rulePending)
	for _, tc := range []struct {
		name string
		e    *engine.Engine
		in   engine.Input
		want engine.Assessment
	}{
		{"a/no suspension", e, in, datedBoosterAssessment(t)},
		{"b/today's extraDose rule suspended", e, suspendRule(in, "tet-extra"), susp},
		{"c/B's extraDose rule suspended", e, suspendRule(in, "tet-extra-2"), susp},
		{"d/failing check, no suspension", fails, in, pend},
		{"e/failing check, B's extraDose rule suspended", fails, suspendRule(in, "tet-extra-2"), pend},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			checkAssessment(t, pick(t, historyOutput(t, tc.e, tc.in), "tetanus"), tc.want)
		})
	}
}
