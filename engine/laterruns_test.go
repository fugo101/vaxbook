package engine_test

import (
	"reflect"
	"testing"

	"github.com/fugo101/vaxbook/engine"
	"github.com/fugo101/vaxbook/ruleset"
)

// Engine tests of the later runs outside the goldens (issue #36, S4d): next
// dose dates checked against each later validity segment that starts by the
// overdue date (SAD §5.3 step 7). Each expected output is derived by hand from
// the spec and #36. "Without" is the same input with the later runs switched
// off for the call (engine.EvaluateWithoutLaterRuns), which is S4c's output.
// In-test snapshots are generic, and the series of one disease form one group
// with disjoint windows and no startAge, unless stated. Dose 1 is minAge P6W
// due birth + P2M unless stated.

var rulePending = engine.Reason{Code: engine.ReasonRuleChangePending}

// assessmentWithout is assessmentOf with the later runs switched off.
func assessmentWithout(t testing.TB, e *engine.Engine, disease, today string, birth engine.RecalledDate, doses ...engine.DoseRecord) engine.Assessment {
	t.Helper()
	in := engine.Input{Today: mustDate(t, today), Profile: engine.Profile{Birth: birth}, Doses: doses}
	if doses == nil {
		in.Doses = []engine.DoseRecord{}
	}
	out, err := engine.EvaluateWithoutLaterRuns(e, in)
	if err != nil {
		t.Fatalf("EvaluateWithoutLaterRuns(%+v): %v", in, err)
	}
	for _, a := range out.Assessments {
		checkAssessmentShape(t, "in-test without later runs", a)
		if a.Disease == disease {
			return a
		}
	}
	t.Fatalf("no %s assessment", disease)
	return engine.Assessment{}
}

// prevTwo is a two-dose series of disease q: dose 1 minAge P6W due birth +
// P2M, dose 2 minInterval interval due previous + due, maxAgeComplete
// maxComplete ("" for none).
func prevTwo(t testing.TB, id, interval, due, maxComplete string) ruleset.Series {
	t.Helper()
	return qSeries(t, id, "", "", maxComplete, []ruleset.DoseRule{
		rule(t, "P6W", "", "", ruleset.FromBirth, "P2M"),
		rule(t, "", interval, "", ruleset.FromPreviousDose, due),
	})
}

// catchUpAt returns sr with catchUpAfterAge age.
func catchUpAt(t testing.TB, sr ruleset.Series, age string) ruleset.Series {
	t.Helper()
	sr.CatchUpAfterAge = spanOf(t, age)
	return sr
}

// upcoming is a 🟡 assessment of disease q.
func upcoming(t testing.TB, series []string, est bool, nd *engine.NextDose, reasons ...engine.Reason) engine.Assessment {
	t.Helper()
	return engine.Assessment{Disease: "q", Bucket: engine.BucketUpcoming, NextDose: nd, SeriesUsed: series, Estimated: est, Reasons: reasons}
}

// TestLaterRunCap ("Cap from a later run"): c-2025 (until 2026-01-01) has
// dose 2 minInterval P4W due previous + P8W and maxAgeComplete P2Y; c-2026
// (from then) is the same with P20M. Birth 2024-05-15 (limits 2026-05-14
// and 2026-01-14), r1 2025-11-20, today 2025-12-01.
//   - Today's run: E = r1 + 28d = 12-18, Du = r1 + 8w = 2026-01-15, O =
//     01-22, F = 12-18 ≤ L = 05-14, no cap reason. B = 01-01 ≤ O.
//   - The run at B (c-2026): the same pre-cap dates, lk = lim = 01-14.
//   - Merge: e_B = max(B, 12-18) = B and today's e = 12-18 < B, so E\* =
//     12-18; Du\* = 01-15, O\* = 01-22; lk\* = 01-14 and F\* = 12-18 ≤ lk\*
//     → Du = O = 01-14 → 🟡 {2, 2025-12-18, 2026-01-14, 2026-01-14},
//     [DUE_CAPPED_BY_MAX_AGE{2026-01-14}], seriesUsed [c-2025].
//
// Without: 🟡 {2, 2025-12-18, 2026-01-15, 2026-01-22}, and a dose on 01-15
// is DOSE_AFTER_MAX_AGE under c-2026.
func TestLaterRunCap(t *testing.T) {
	t.Parallel()
	e := newEngine(t, oneDiseaseSnapshot(nil,
		ws(t, prevTwo(t, "c-2025", "P4W", "P8W", "P2Y"), "", "2026-01-01", "", ""),
		ws(t, prevTwo(t, "c-2026", "P4W", "P8W", "P20M"), "2026-01-01", "", "", ""),
	))
	birth, r1 := dayDate("2024-05-15"), qDose("r1", "2025-11-20")
	used := []string{"c-2025"}
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-01", birth, r1),
		upcoming(t, used, false, nextDose(t, 2, "2025-12-18", "2026-01-14", "2026-01-14"), capped("2026-01-14")))
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-01", birth, r1),
		upcoming(t, used, false, nextDose(t, 2, "2025-12-18", "2026-01-15", "2026-01-22")))
}

// TestLaterRunCapReplacesTodays ("Today's own cap reason is replaced by the
// merged one", In scope 1 Cap): today's run is already capped, and the run
// at B merges cleanly. c-2025 (until 2026-01-01): dose 2 minInterval P4W
// due previous + P8W, maxAgeComplete P20M (limit 2026-01-14). Birth
// 2024-05-15, r1 2025-11-20, today 2025-12-01.
//   - Today's run: E = 12-18, Du = 2026-01-15, O = 01-22; dose 2 is the last
//     dose, so L_2 = Lim = 01-14, and F = 12-18 ≤ L_2 → {2, 12-18, 01-14,
//     01-14} with DUE_CAPPED_BY_MAX_AGE{2026-01-14}; its O ≥ B = 01-01.
//   - c-2026 (from then) with minInterval P5W and P20M. The run at B: E_B =
//     r1 + 35d = 12-25, the same Du and O before the cap, L_2 = Lim = 01-14,
//     and F_B = B ≤ 01-14, so it is clean. Merge: e_B = max(B, 12-25) = B
//     and today's e = 12-18 < B, so E\* = 12-18; Du\* = 01-15, O\* = 01-22;
//     L_k\* = 01-14 and F\* = 12-18 ≤ L_k\* → 🟡 {2, 2025-12-18, 2026-01-14,
//     2026-01-14} with one cap reason, DUE_CAPPED_BY_MAX_AGE{2026-01-14}.
//     Without: the same, today's own cap.
//   - c-2026 with minInterval P5W and maxAgeComplete P86W (602 days, limit
//     2026-01-06). The run at B: L_2 = Lim = 01-06 and F_B = B ≤ 01-06, so
//     it is clean. Merge: E\* = 12-18 as above, L_k\* = 01-06 and F\* ≤
//     L_k\* → 🟡 {2, 2025-12-18, 2026-01-06, 2026-01-06} with
//     DUE_CAPPED_BY_MAX_AGE{2026-01-06} in place of today's. Without: 🟡 {2,
//     2025-12-18, 2026-01-14, 2026-01-14} with
//     DUE_CAPPED_BY_MAX_AGE{2026-01-14}.
func TestLaterRunCapReplacesTodays(t *testing.T) {
	t.Parallel()
	birth, r1, used := dayDate("2024-05-15"), qDose("r1", "2025-11-20"), []string{"c-2025"}
	todays := upcoming(t, used, false, nextDose(t, 2, "2025-12-18", "2026-01-14", "2026-01-14"), capped("2026-01-14"))
	for _, c := range []struct {
		maxComplete string
		want        engine.Assessment
	}{
		{"P20M", todays},
		{"P86W", upcoming(t, used, false, nextDose(t, 2, "2025-12-18", "2026-01-06", "2026-01-06"), capped("2026-01-06"))},
	} {
		e := newEngine(t, oneDiseaseSnapshot(nil,
			ws(t, prevTwo(t, "c-2025", "P4W", "P8W", "P20M"), "", "2026-01-01", "", ""),
			ws(t, prevTwo(t, "c-2026", "P5W", "P8W", c.maxComplete), "2026-01-01", "", "", ""),
		))
		checkAssessment(t, assessmentOf(t, e, "q", "2025-12-01", birth, r1), c.want)
		checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-01", birth, r1), todays)
	}
}

// TestLaterRunOutOfAge ("A later run out of age"): as TestLaterRunCap, with
// c-2026's maxAgeComplete P19M (limit 2025-12-14, before B).
//   - The run at B has F = B, past its limit, certainly → ⚪
//     [RULE_CHANGE_PENDING], seriesUsed [c-2025], no next dose, not
//     OUT_OF_AGE (S4d never emits it). Without: 🟡 {2, 2025-12-18,
//     2026-01-15, 2026-01-22}. That limit is also before today's E, so this
//     case alone does not tell the evaluation date B from today.
//   - The run at B's step 7 is evaluated at B: c-2026's maxAgeComplete P84W
//     (588 days, limit 2025-12-23), which lies in [E, B). At B, F_B = max(B,
//     12-18) = B is past it → ⚪ [RULE_CHANGE_PENDING], seriesUsed [c-2025].
//     Evaluated at today it would be F = 12-18 ≤ 12-23, a clean capped run, and
//     the merge would give 🟡 {2, 2025-12-18, 2025-12-23, 2025-12-23} with
//     DUE_CAPPED_BY_MAX_AGE{2025-12-23}. Without: 🟡 {2, 2025-12-18, 2026-01-15,
//     2026-01-22}.
//   - Today's cap masked (the shape exception): c-2025 P20M and c-2026
//     P19M. Today's run is capped, {2, 12-18, 2026-01-14, 2026-01-14} with
//     DUE_CAPPED_BY_MAX_AGE{2026-01-14}, and O ≥ B; the run at B is out of
//     age → ⚪ [DUE_CAPPED_BY_MAX_AGE{2026-01-14}, RULE_CHANGE_PENDING], no
//     next dose. Without: that 🟡.
func TestLaterRunOutOfAge(t *testing.T) {
	t.Parallel()
	birth, r1 := dayDate("2024-05-15"), qDose("r1", "2025-11-20")
	used := []string{"c-2025"}
	e := newEngine(t, oneDiseaseSnapshot(nil,
		ws(t, prevTwo(t, "c-2025", "P4W", "P8W", "P2Y"), "", "2026-01-01", "", ""),
		ws(t, prevTwo(t, "c-2026", "P4W", "P8W", "P19M"), "2026-01-01", "", "", ""),
	))
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-01", birth, r1), unknownWith(used, false, rulePending))
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-01", birth, r1),
		upcoming(t, used, false, nextDose(t, 2, "2025-12-18", "2026-01-15", "2026-01-22")))

	e = newEngine(t, oneDiseaseSnapshot(nil,
		ws(t, prevTwo(t, "c-2025", "P4W", "P8W", "P2Y"), "", "2026-01-01", "", ""),
		ws(t, prevTwo(t, "c-2026", "P4W", "P8W", "P84W"), "2026-01-01", "", "", ""),
	))
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-01", birth, r1), unknownWith(used, false, rulePending))
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-01", birth, r1),
		upcoming(t, used, false, nextDose(t, 2, "2025-12-18", "2026-01-15", "2026-01-22")))

	e = newEngine(t, oneDiseaseSnapshot(nil,
		ws(t, prevTwo(t, "c-2025", "P4W", "P8W", "P20M"), "", "2026-01-01", "", ""),
		ws(t, prevTwo(t, "c-2026", "P4W", "P8W", "P19M"), "2026-01-01", "", "", ""),
	))
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-01", birth, r1), unknownWith(used, false, capped("2026-01-14"), rulePending))
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-01", birth, r1),
		upcoming(t, used, false, nextDose(t, 2, "2025-12-18", "2026-01-14", "2026-01-14"), capped("2026-01-14")))
}

// TestLaterRunMergedCapSwitch ("Merged cap switch"): s-2025 (until
// 2026-01-01): dose 2 minInterval P4W due previous + P8W, dose 3
// minInterval P8W due previous + P8W, maxAgeComplete P3Y; s-2026 (from
// then): the same with P20M. r1 2025-11-20, today 2025-12-01. Today's run
// is {2, 2025-12-18, 2026-01-15, 2026-01-22} with no cap; the run at B has
// F_B = 2026-01-01; F\* = 12-18 (e_B = B, today's e < B).
//   - lk\* < F\* ≤ lim\*: birth 2024-05-15. s-2026's L = 2026-01-14 and
//     lk = L − 8w = 2025-11-19 → 🟡 {2, 2025-12-18, 2026-01-14, 2026-01-14}
//     [SERIES_MAY_NOT_COMPLETE{2026-01-14}], seriesUsed [s-2025].
//   - A later run's lk binds the merged dates: birth 2024-06-15 (L =
//     2026-02-14, lk = 2025-12-20). The run's own reason would be
//     SERIES_MAY_NOT_COMPLETE{2026-02-14} (F_B > lk); the merged F\* = 12-18
//     ≤ lk\* → 🟡 {2, 2025-12-18, 2025-12-20, 2025-12-20}
//     [DUE_CAPPED_BY_MAX_AGE{2025-12-20}] (today < E, so not 🟠).
//
// Without: s-2025 alone, F ≤ its limits → 🟡 {2, 2025-12-18, 2026-01-15,
// 2026-01-22}, no reason, for both births.
func TestLaterRunMergedCapSwitch(t *testing.T) {
	t.Parallel()
	three := func(id, maxComplete string) ruleset.Series {
		return qSeries(t, id, "", "", maxComplete, []ruleset.DoseRule{
			rule(t, "P6W", "", "", ruleset.FromBirth, "P2M"),
			rule(t, "", "P4W", "", ruleset.FromPreviousDose, "P8W"),
			rule(t, "", "P8W", "", ruleset.FromPreviousDose, "P8W"),
		})
	}
	e := newEngine(t, oneDiseaseSnapshot(nil,
		ws(t, three("s-2025", "P3Y"), "", "2026-01-01", "", ""),
		ws(t, three("s-2026", "P20M"), "2026-01-01", "", "", ""),
	))
	r1, used := qDose("r1", "2025-11-20"), []string{"s-2025"}
	uncapped := nextDose(t, 2, "2025-12-18", "2026-01-15", "2026-01-22")
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-01", dayDate("2024-05-15"), r1),
		upcoming(t, used, false, nextDose(t, 2, "2025-12-18", "2026-01-14", "2026-01-14"), mayNotComplete("2026-01-14")))
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-01", dayDate("2024-06-15"), r1),
		upcoming(t, used, false, nextDose(t, 2, "2025-12-18", "2025-12-20", "2025-12-20"), capped("2025-12-20")))
	for _, b := range []string{"2024-05-15", "2024-06-15"} {
		checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-01", dayDate(b), r1), upcoming(t, used, false, uncapped))
	}
}

// TestLaterRunChainedBoundaries ("Chained boundaries"): f-1 (until
// 2026-01-01), f-2 [2026-01-01, 2026-02-01) and f-3 (from 2026-02-01), each
// with dose 2 due birth + P4M and minInterval P4W, P8W and P12W. Birth
// 2025-09-01, r1 2025-12-10, today 2025-12-20.
//   - Today's run: {2, 2026-01-07, 01-07, 01-14}. The run at 01-01 gives
//     {2, 02-04, 02-04, 02-11}; O moves to 02-11, so the run at 02-01
//     gives {2, 03-04, 03-04, 03-11}; each run's own first day is past its
//     B → 🟡 {2, 2026-03-04, 2026-03-04, 2026-03-11}, seriesUsed [f-1].
//   - With only the boundaries up to today's O, {2, 2026-02-04, …}, and a
//     dose on 02-04 is DOSE_INVALID under f-3.
//
// Without: {2, 2026-01-07, 2026-01-07, 2026-01-14}.
func TestLaterRunChainedBoundaries(t *testing.T) {
	t.Parallel()
	f := func(id, interval string) ruleset.Series {
		return qSeries(t, id, "", "", "", []ruleset.DoseRule{
			rule(t, "P6W", "", "", ruleset.FromBirth, "P2M"),
			rule(t, "", interval, "", ruleset.FromBirth, "P4M"),
		})
	}
	e := newEngine(t, oneDiseaseSnapshot(nil,
		ws(t, f("f-1", "P4W"), "", "2026-01-01", "", ""),
		ws(t, f("f-2", "P8W"), "2026-01-01", "2026-02-01", "", ""),
		ws(t, f("f-3", "P12W"), "2026-02-01", "", "", ""),
	))
	birth, r1, used := dayDate("2025-09-01"), qDose("r1", "2025-12-10"), []string{"f-1"}
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-20", birth, r1),
		upcoming(t, used, false, nextDose(t, 2, "2026-03-04", "2026-03-04", "2026-03-11")))
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-20", birth, r1),
		upcoming(t, used, false, nextDose(t, 2, "2026-01-07", "2026-01-07", "2026-01-14")))
}

// TestLaterRunBoundaryOnOverdue: the boundaries run are today < B ≤ O, and
// the end is inclusive, since a dose on O = B falls under segment B
// (windows are half-open). minimal-effective-dating, birth 2025-08-01, ed
// r1 2025-11-27, today 2025-12-20.
//   - Today's run (ed-2025): E = r1 + 4w = 12-25, after the 4m due date
//     12-01, so {2, 12-25, 12-25, 2026-01-01}: O = B.
//   - The run at B (ed-2026): E_B = r1 + 8w = 2026-01-22 → {2, 01-22, 01-22,
//     01-29}. e_B = 01-22 > B, so E\* = 01-22; no further boundary → 🟡 {2,
//     2026-01-22, 2026-01-22, 2026-01-29}, seriesUsed [ed-2025].
//
// Without: 🟡 {2, 2025-12-25, 2025-12-25, 2026-01-01}, and a dose on
// 2026-01-01 is DOSE_INVALID under ed-2026.
func TestLaterRunBoundaryOnOverdue(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "minimal-effective-dating")
	birth, r1 := dayDate("2025-08-01"), doseOf("ed", "r1", dayDate("2025-11-27"), "")
	want := engine.Assessment{Disease: "ed", Bucket: engine.BucketUpcoming, NextDose: nextDose(t, 2, "2026-01-22", "2026-01-22", "2026-01-29"),
		SeriesUsed: []string{"ed-2025"}}
	checkAssessment(t, assessmentOf(t, e, "ed", "2025-12-20", birth, r1), want)
	want.NextDose = nextDose(t, 2, "2025-12-25", "2025-12-25", "2026-01-01")
	checkAssessment(t, assessmentWithout(t, e, "ed", "2025-12-20", birth, r1), want)
}

// TestLaterRunPendingBeforeOnTrack: RULE_CHANGE_PENDING goes before a
// trailing ON_TRACK (In scope 1 Otherwise; SAD §5.4 order). t-old (until
// 2026-06-01): dose 2 minInterval P4W due previous + P8M, and no series
// after it. Birth 2024-01-01, r1 2025-11-20, today 2025-12-01.
//   - Today's run: E = r1 + 4w = 12-18, Du = r1 + 8m = 2026-07-20, O =
//     07-27. Du is past today + 6 months (06-01) and r1 counts → ✅ ON_TRACK.
//   - B = 2026-06-01 lies in (today, O], and segment B has no series, so
//     the run at B is ⚪ → ⚪ [RULE_CHANGE_PENDING, ON_TRACK], seriesUsed
//     [t-old], no next dose.
//
// Without: ✅ {2, 2025-12-18, 2026-07-20, 2026-07-27} with ON_TRACK.
func TestLaterRunPendingBeforeOnTrack(t *testing.T) {
	t.Parallel()
	snap := oneDiseaseSnapshot(nil, ws(t, prevTwo(t, "t-old", "P4W", "P8M", ""), "", "2026-06-01", "", ""))
	e := newEngine(t, snap, warnCodes(snap)...)
	birth, r1, used := dayDate("2024-01-01"), qDose("r1", "2025-11-20"), []string{"t-old"}
	onTrack := engine.Reason{Code: engine.ReasonOnTrack}
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-01", birth, r1), unknownWith(used, false, rulePending, onTrack))
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-01", birth, r1), engine.Assessment{Disease: "q", Bucket: engine.BucketComplete,
		NextDose: nextDose(t, 2, "2025-12-18", "2026-07-20", "2026-07-27"), SeriesUsed: used, Reasons: []engine.Reason{onTrack}})
}

// TestLaterRunCompletesSeries: a later run that completes the series makes
// the result ⚪ RULE_CHANGE_PENDING (In scope 1 Otherwise: "complete, or
// needs another dose number"; SAD §5.3 step 7). d-2025 (until 2026-01-01):
// dose 2 minInterval P4W due previous + P8W. d-2026 (from then): one dose,
// minAge P6W due birth + P2M. Birth 2025-01-01, r1 2025-11-20, today
// 2025-12-01.
//   - Today's run (d-2025): r1 at 10m counts as dose 1; E = r1 + 4w =
//     12-18, Du = r1 + 8w = 2026-01-15, O = 01-22 → 🟡 {2, …}.
//   - B = 2026-01-01 lies in (today, O]. The run at B (d-2026): r1 is past
//     6w, so it completes the one-dose series. A dose 2 on any shown day
//     from B on is one that segment does not schedule → ⚪
//     [RULE_CHANGE_PENDING], seriesUsed [d-2025], no next dose.
//
// Without: 🟡 {2, 2025-12-18, 2026-01-15, 2026-01-22}.
func TestLaterRunCompletesSeries(t *testing.T) {
	t.Parallel()
	e := newEngine(t, oneDiseaseSnapshot(nil,
		ws(t, prevTwo(t, "d-2025", "P4W", "P8W", ""), "", "2026-01-01", "", ""),
		ws(t, qSeries(t, "d-2026", "", "", "", []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, "P2M")}), "2026-01-01", "", "", ""),
	))
	birth, r1, used := dayDate("2025-01-01"), qDose("r1", "2025-11-20"), []string{"d-2025"}
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-01", birth, r1), unknownWith(used, false, rulePending))
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-01", birth, r1),
		upcoming(t, used, false, nextDose(t, 2, "2025-12-18", "2026-01-15", "2026-01-22")))
}

// TestLaterRunProductGainsSeries ("Product gains a series at B"; the
// products rule, In scope 1 Merge).
//   - Products prod-p and prod-q. Generic g (no window): dose 2 minInterval
//     P4W due previous + P4W. p-new (prod-p, from 2026-01-01): the same
//     with P8W, due previous + P8W. Birth 2025-09-01, r1 prod-q
//     2025-12-10, today 2025-12-20. Today both products fall through to g.
//     The run at B keeps g (r1's tier, the same dates), and at B g no
//     longer offers prod-p → 🟡 {2, 2026-01-07, 2026-01-07, 2026-01-14},
//     seriesUsed [g], products [prod-q]. Without: products [prod-p,
//     prod-q], and a prod-p dose on 01-07 is DOSE_INVALID under p-new.
//   - No dose: p-old (prod-p, until 2025-12-20) and p-new (prod-p, from
//     then, maxAgeStart P7W), one dose each, minAge P6W due birth + P2M; q
//     (prod-q, no window), one dose minAge P8W due birth + P2M. Birth
//     2025-11-01, today 2025-12-01. Today: p-old {1, 12-13, 01-01, 01-08}
//     and q {1, 12-27, 01-01, 01-08} → merged {1, 12-27, 01-01, 01-08} with
//     SAFEST_SERIES. At B = 12-20 A3 removes p-new (F = 12-20 past its start
//     limit 12-19), and the run keeps q: {1, 12-27, 01-01, 01-08}, e_B =
//     12-27 → 🟡 {1, 2025-12-27, 2026-01-01, 2026-01-08}, seriesUsed [p-old,
//     q], products [prod-q], [SAFEST_SERIES{p-old, q}]. Without: products
//     [prod-p, prod-q].
func TestLaterRunProductGainsSeries(t *testing.T) {
	t.Parallel()
	byPrevious := func(id, product, interval string) ruleset.Series {
		return qSeries(t, id, product, "", "", []ruleset.DoseRule{
			rule(t, "P6W", "", "", ruleset.FromBirth, "P2M"),
			rule(t, "", interval, "", ruleset.FromPreviousDose, interval),
		})
	}
	snap := oneDiseaseSnapshot([]string{"prod-p", "prod-q"},
		byPrevious("g", "", "P4W"),
		ws(t, byPrevious("p-new", "prod-p", "P8W"), "2026-01-01", "", "", ""),
	)
	e := newEngine(t, snap, warnCodes(snap)...)
	birth, r1 := dayDate("2025-09-01"), pqDose("r1", "2025-12-10", "prod-q")
	want := upcoming(t, []string{"g"}, false, nextDose(t, 2, "2026-01-07", "2026-01-07", "2026-01-14"))
	want.Products = []string{"prod-q"}
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-20", birth, r1), want)
	want.Products = []string{"prod-p", "prod-q"}
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-20", birth, r1), want)

	one := func(id, product, minAge, maxStart string) ruleset.Series {
		return qSeries(t, id, product, maxStart, "", []ruleset.DoseRule{rule(t, minAge, "", "", ruleset.FromBirth, "P2M")})
	}
	snap = oneDiseaseSnapshot([]string{"prod-p", "prod-q"},
		ws(t, one("p-old", "prod-p", "P6W", ""), "", "2025-12-20", "", ""),
		ws(t, one("p-new", "prod-p", "P6W", "P7W"), "2025-12-20", "", "", ""),
		one("q", "prod-q", "P8W", ""),
	)
	e = newEngine(t, snap, warnCodes(snap)...)
	birth = dayDate("2025-11-01")
	want = upcoming(t, []string{"p-old", "q"}, false, nextDose(t, 1, "2025-12-27", "2026-01-01", "2026-01-08"),
		safest("prod-p", "p-old", "prod-q", "q"))
	want.Products = []string{"prod-q"}
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-01", birth), want)
	want.Products = []string{"prod-p", "prod-q"}
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-01", birth), want)
}

// TestLaterRunProductsNoneLeft: when today's products are not empty and no
// later run offers any of them, the result is as under Otherwise (In scope
// 1, Merge › Products). Products prod-p and prod-q; p-old (prod-p, until
// 2026-01-01) and q-new (prod-q, from then), one dose each, minAge P6W due
// birth + P2M. Birth 2025-11-01, no dose, today 2025-12-01.
//   - Today only p-old is in effect, and no series offers prod-q → {1,
//     12-13, 2026-01-01, 01-08}, products [prod-p].
//   - The run at B (q-new) gives the same dates (e_B = B, today's e < B, so
//     E\* = 12-13), but offers only prod-q, so no product is left → ⚪
//     [RULE_CHANGE_PENDING], seriesUsed [p-old], no next dose or products.
//
// Without: 🟡 {1, 2025-12-13, 2026-01-01, 2026-01-08}, products [prod-p],
// and a prod-p dose on 2026-01-01 meets no series of its product.
func TestLaterRunProductsNoneLeft(t *testing.T) {
	t.Parallel()
	one := func(id, product string) ruleset.Series {
		return qSeries(t, id, product, "", "", []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, "P2M")})
	}
	snap := oneDiseaseSnapshot([]string{"prod-p", "prod-q"},
		ws(t, one("p-old", "prod-p"), "", "2026-01-01", "", ""),
		ws(t, one("q-new", "prod-q"), "2026-01-01", "", "", ""),
	)
	e := newEngine(t, snap, warnCodes(snap)...)
	birth, used := dayDate("2025-11-01"), []string{"p-old"}
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-01", birth), unknownWith(used, false, rulePending))
	want := upcoming(t, used, false, nextDose(t, 1, "2025-12-13", "2026-01-01", "2026-01-08"))
	want.Products = []string{"prod-p"}
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-01", birth), want)
}

// TestLaterRunProductsAtK: the products rule reads each later run's
// candidates at k only (In scope 1, Merge › Products), not its candidates
// that are complete. Products prod-p and prod-q. Generic g (until
// 2026-01-01): dose 2 minInterval P4W due previous + P4W. From 2026-01-01,
// ps (prod-p): one dose, minAge P6W due birth + P2M; qs (prod-q): as g.
// Birth 2025-09-01, r1 with no product 2025-12-10, today 2025-12-20.
//   - Today only g is in effect, generic, so it offers both products: r1 ≥
//     6w@b = 10-13 is counted; dose 2: E = Du = r1 + 4w = 2026-01-07, O =
//     01-14. B = 01-01 ≤ O.
//   - The run at B: r1 has no product, so both ps and qs count it; ps is
//     complete, qs is at k = 2 with the same dates. e_B = max(B, 01-07) =
//     01-07 ≠ B, so E\* = 01-07; Du\* = 01-07, O\* = 01-14. Its candidates
//     at k (qs) offer prod-q only → 🟡 {2, 2026-01-07, 2026-01-07,
//     2026-01-14}, seriesUsed [g], products [prod-q]. Reading every
//     candidate of the run would keep prod-p, though ps, the only prod-p
//     series from B on, is complete.
//
// Without: the same dates, products [prod-p, prod-q].
func TestLaterRunProductsAtK(t *testing.T) {
	t.Parallel()
	twoDoses := func(id, product string) ruleset.Series {
		return qSeries(t, id, product, "", "", []ruleset.DoseRule{
			rule(t, "P6W", "", "", ruleset.FromBirth, "P2M"),
			rule(t, "", "P4W", "", ruleset.FromPreviousDose, "P4W"),
		})
	}
	snap := oneDiseaseSnapshot([]string{"prod-p", "prod-q"},
		ws(t, twoDoses("g", ""), "", "2026-01-01", "", ""),
		ws(t, qSeries(t, "ps", "prod-p", "", "", []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, "P2M")}), "2026-01-01", "", "", ""),
		ws(t, twoDoses("qs", "prod-q"), "2026-01-01", "", "", ""),
	)
	e := newEngine(t, snap, warnCodes(snap)...)
	birth, r1 := dayDate("2025-09-01"), qDose("r1", "2025-12-10")
	want := upcoming(t, []string{"g"}, false, nextDose(t, 2, "2026-01-07", "2026-01-07", "2026-01-14"))
	want.Products = []string{"prod-q"}
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-20", birth, r1), want)
	want.Products = []string{"prod-p", "prod-q"}
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-20", birth, r1), want)
}

// TestLaterRunProductsEmptyToday (SAD §5.3 step 7 "Later segments"): when
// today's products list is empty and some later run's candidates at k offer
// products, the result is as under Otherwise (In scope 1, Merge › Products). A
// dose with no product is judged against every series in effect on its day, so
// a shown date with no product named would go unchecked against the series a
// later segment adds. Products prod-a (retired) and prod-b. a-old (prod-a,
// until 2027-11-05): one dose, minAge P6W due birth + P10W; from 2027-11-05
// a-new (prod-a), the same with minAge P8W, and b (prod-b), the same as a-old.
// Birth 2027-10-15 (6w = 11-26, 8w = 12-10, 10w = 12-24), no dose.
//   - Today 2027-11-01 only a-old is in effect; its product is retired, so the
//     no-dose choice falls back to every series: [a-old], no products → {1,
//     11-26, 12-24, 12-31}, 🟡 (Du > today + 30 days). B = 11-05 ≤ O.
//   - The run at B: the non-retired choice is [b], which offers prod-b: {1,
//     11-26, 12-24, 12-31}, clean. Today's list is empty and the run offers
//     a product → ⚪ [RULE_CHANGE_PENDING], seriesUsed [a-old], no next dose.
//
// Without later runs, so there is no check for a product offered later: 🟡 {1,
// 2027-11-26, 2027-12-24, 2027-12-31}, seriesUsed [a-old], no products; a dose
// with no product on 11-26 then meets a-new and is DOSE_INVALID{minAge}.
//
// With prod-b retired too, no later run offers a product, so nothing is
// pending: at B every series is retired and the fallback gives [a-new, b],
// E_B = 8w@b = 12-10 > B, so E\* = 12-10; Du\* = 12-24, O\* = 12-31 → 🟡
// {1, 2027-12-10, 2027-12-24, 2027-12-31}, seriesUsed [a-old], no products.
func TestLaterRunProductsEmptyToday(t *testing.T) {
	t.Parallel()
	one := func(id, product, minAge string) ruleset.Series {
		return qSeries(t, id, product, "", "", []ruleset.DoseRule{rule(t, minAge, "", "", ruleset.FromBirth, "P10W")})
	}
	snap := oneDiseaseSnapshot([]string{"prod-a", "prod-b"},
		ws(t, one("a-old", "prod-a", "P6W"), "", "2027-11-05", "", ""),
		ws(t, one("a-new", "prod-a", "P8W"), "2027-11-05", "", "", ""),
		ws(t, one("b", "prod-b", "P6W"), "2027-11-05", "", "", ""),
	)
	snap.Products[0].Retired = true
	e := newEngine(t, snap, warnCodes(snap)...)
	birth, used := dayDate("2027-10-15"), []string{"a-old"}
	checkAssessment(t, assessmentOf(t, e, "q", "2027-11-01", birth), unknownWith(used, false, rulePending))
	checkAssessment(t, assessmentWithout(t, e, "q", "2027-11-01", birth),
		upcoming(t, used, false, nextDose(t, 1, "2027-11-26", "2027-12-24", "2027-12-31")))

	snap.Products[1].Retired = true
	e = newEngine(t, snap, warnCodes(snap)...)
	checkAssessment(t, assessmentOf(t, e, "q", "2027-11-01", birth),
		upcoming(t, used, false, nextDose(t, 1, "2027-12-10", "2027-12-24", "2027-12-31")))
}

// TestLaterRunIdenticalSegments ("Identical re-issue at B"): a boundary whose
// two segments have the same rules (every series has an unchanged twin in the
// other) gets no run.
//   - Bracketed: x [6w, 2y), one dose due birth + P2Y; y [2y, —), one dose
//     due birth + P30M. Birth 2024-01-01, no dose, today 2025-12-29. The
//     windowless snapshot gives 🟠 due {1, 2024-02-12, 2026-01-01,
//     2026-01-08}, seriesUsed [x]. With y, or x, copied from 2026-01-03
//     (the original until then) → the same. A run at 01-03 would choose y
//     by the age at B and give notYetScheduled {1, 2024-02-12, 2026-07-01,
//     2026-07-08}.
//   - A catch-up twin: k (dose 2 minInterval P4W due previous + P12W,
//     catchUpAfterAge P2Y), copied as k-v2 from 2026-01-01. Birth 2023-12-20,
//     r1 2025-11-10, today 2025-11-20 → 🟡 {2, 2025-12-08, 2026-02-02,
//     2026-02-09}, seriesUsed [k], as without the copy. Allowing catch-up-only
//     runs to join, a run at 01-01 would give the same output (it is caught at
//     F_B = B and joins the merge, and F* = 12-08 is in k's segment), so the
//     output alone does not pin the skip here.
//
// In every case the result also has no later run (engine.ResultViews'
// Later), which is what the skip means and what pins it in the catch-up
// case.
func TestLaterRunIdenticalSegments(t *testing.T) {
	t.Parallel()
	one := func(id, due string) ruleset.Series {
		return qSeries(t, id, "", "", "", []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, due)})
	}
	x, y := one("x", "P2Y"), one("y", "P30M")
	xCopy, yCopy := x, y
	xCopy.ID, yCopy.ID = "x-copy", "y-copy"
	due := engine.Assessment{Disease: "q", Bucket: engine.BucketDue, NextDose: nextDose(t, 1, "2024-02-12", "2026-01-01", "2026-01-08"), SeriesUsed: []string{"x"}}
	birth := dayDate("2024-01-01")
	for _, snap := range []*ruleset.Snapshot{
		oneDiseaseSnapshot(nil, ws(t, x, "", "", "P6W", "P2Y"), ws(t, y, "", "", "P2Y", "")),
		oneDiseaseSnapshot(nil, ws(t, x, "", "", "P6W", "P2Y"), ws(t, y, "", "2026-01-03", "P2Y", ""), ws(t, yCopy, "2026-01-03", "", "P2Y", "")),
		oneDiseaseSnapshot(nil, ws(t, x, "", "2026-01-03", "P6W", "P2Y"), ws(t, xCopy, "2026-01-03", "", "P6W", "P2Y"), ws(t, y, "", "", "P2Y", "")),
	} {
		e := newEngine(t, snap, warnCodes(snap)...)
		checkAssessment(t, assessmentOf(t, e, "q", "2025-12-29", birth), due)
		noLaterRun(t, e, "q", "2025-12-29", birth)
	}

	k := catchUpAt(t, prevTwo(t, "k", "P4W", "P12W", ""), "P2Y")
	kv2 := k
	kv2.ID = "k-v2"
	want := upcoming(t, []string{"k"}, false, nextDose(t, 2, "2025-12-08", "2026-02-02", "2026-02-09"))
	for _, snap := range []*ruleset.Snapshot{
		oneDiseaseSnapshot(nil, k),
		oneDiseaseSnapshot(nil, ws(t, k, "", "2026-01-01", "", ""), ws(t, kv2, "2026-01-01", "", "", "")),
	} {
		e := newEngine(t, snap)
		checkAssessment(t, assessmentOf(t, e, "q", "2025-11-20", dayDate("2023-12-20"), qDose("r1", "2025-11-10")), want)
		noLaterRun(t, e, "q", "2025-11-20", dayDate("2023-12-20"), qDose("r1", "2025-11-10"))
	}
}

// noLaterRun fails unless disease's result for the profile has no later run
// (engine.ResultViews' Later).
func noLaterRun(t testing.TB, e *engine.Engine, disease, today string, birth engine.RecalledDate, doses ...engine.DoseRecord) {
	t.Helper()
	in := engine.Input{Today: mustDate(t, today), Profile: engine.Profile{Birth: birth}, Doses: doses}
	if doses == nil {
		in.Doses = []engine.DoseRecord{}
	}
	views, err := engine.ResultViews(e, in)
	if err != nil {
		t.Fatalf("ResultViews(%+v): %v", in, err)
	}
	if later := views[disease].Later; len(later) > 0 {
		t.Fatalf("%s on %s: later runs %+v, want none", disease, today, later)
	}
}

// laterRunsAre fails unless disease q's result for the profile has exactly
// the later runs want (engine.ResultViews' Later).
func laterRunsAre(t testing.TB, e *engine.Engine, today string, birth engine.RecalledDate, want []engine.LaterView, doses ...engine.DoseRecord) {
	t.Helper()
	in := engine.Input{Today: mustDate(t, today), Profile: engine.Profile{Birth: birth}, Doses: doses}
	if doses == nil {
		in.Doses = []engine.DoseRecord{}
	}
	views, err := engine.ResultViews(e, in)
	if err != nil {
		t.Fatalf("ResultViews(%+v): %v", in, err)
	}
	if got := views["q"].Later; !reflect.DeepEqual(got, want) {
		t.Errorf("q on %s: later runs %+v, want %+v", today, got, want)
	}
}

// TestLaterRunBracketClosesBeforeB ("Bracket closes before B"): as
// TestLaterRunIdenticalSegments' bracketed case, but y ends on 2026-01-03 and
// y2 ([2y, —), from then) is due birth + P31M. The run at 01-03 chooses y2 by
// the age at B: {1, 2024-02-12, 2026-08-01, 2026-08-08}; e_B = B and today's e
// < B, so E\* = 2024-02-12; Du\* = 08-01 is past today + 6 months →
// notYetScheduled {1, 2024-02-12, 2026-08-01, 2026-08-08}, seriesUsed [x]. On
// 2026-01-01 the engine shows the same dates with seriesUsed [y] (today's y,
// then y2 at 01-03). Without: 🟠 due {1, 2024-02-12, 2026-01-01, 2026-01-08}.
func TestLaterRunBracketClosesBeforeB(t *testing.T) {
	t.Parallel()
	one := func(id, due string) ruleset.Series {
		return qSeries(t, id, "", "", "", []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, due)})
	}
	snap := oneDiseaseSnapshot(nil,
		ws(t, one("x", "P2Y"), "", "", "P6W", "P2Y"),
		ws(t, one("y", "P30M"), "", "2026-01-03", "P2Y", ""),
		ws(t, one("y2", "P31M"), "2026-01-03", "", "P2Y", ""),
	)
	e := newEngine(t, snap, warnCodes(snap)...)
	birth := dayDate("2024-01-01")
	later := func(series string) engine.Assessment {
		return engine.Assessment{Disease: "q", Block: engine.BlockNotYetScheduled,
			NextDose: nextDose(t, 1, "2024-02-12", "2026-08-01", "2026-08-08"), SeriesUsed: []string{series}}
	}
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-29", birth), later("x"))
	checkAssessment(t, assessmentOf(t, e, "q", "2026-01-01", birth), later("y"))
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-29", birth), engine.Assessment{
		Disease: "q", Bucket: engine.BucketDue, NextDose: nextDose(t, 1, "2024-02-12", "2026-01-01", "2026-01-08"), SeriesUsed: []string{"x"},
	})
}

// TestLaterRunCatchUpInTodaysSegment ("Catch-up in today's segment"): k-2025
// (until 2026-01-01): dose 2 minInterval P4W due previous + P12W,
// catchUpAfterAge P2Y; k-2026 (from then): minInterval P8W, no catchUpAfterAge.
// Birth 2023-12-01 (threshold 2025-12-01), r1 2025-10-10.
//   - Today 2025-11-01: today's run {2, 11-07, 2026-01-02, 2026-01-09}; the
//     run at B gives E_B = 12-05 ≤ B, so E\* = 11-07, in k-2025's segment,
//     below its threshold → 🟡 {2, 2025-11-07, 2026-01-02, 2026-01-09},
//     seriesUsed [k-2025]. The same on 11-30 (Du > today + 30 days).
//   - Today 2025-12-01: today's run is caught (F = 12-01 at the threshold), and
//     the later runs run on its result before catch-up: {2, 11-07, 01-02,
//     01-09}, B ≤ O. The run at B gives E_B = r1 + 8w = 12-05 ≤ B, so e_B = B
//     and E\* = 11-07; F\* = 12-01 < B lies in k-2025's segment, at its
//     threshold → ⚪ [CATCH_UP_ASK_DOCTOR], seriesUsed [k-2025], with the run at
//     B made (engine.ResultViews' Later). Before later runs could use the
//     pre-catch-up dates, today's own catch-up ⚪ got no run, with the same
//     output.
func TestLaterRunCatchUpInTodaysSegment(t *testing.T) {
	t.Parallel()
	e := newEngine(t, oneDiseaseSnapshot(nil,
		ws(t, catchUpAt(t, prevTwo(t, "k-2025", "P4W", "P12W", ""), "P2Y"), "", "2026-01-01", "", ""),
		ws(t, prevTwo(t, "k-2026", "P8W", "P12W", ""), "2026-01-01", "", "", ""),
	))
	birth, r1, used := dayDate("2023-12-01"), qDose("r1", "2025-10-10"), []string{"k-2025"}
	for _, today := range []string{"2025-11-01", "2025-11-30"} {
		checkAssessment(t, assessmentOf(t, e, "q", today, birth, r1),
			upcoming(t, used, false, nextDose(t, 2, "2025-11-07", "2026-01-02", "2026-01-09")))
	}
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-01", birth, r1), unknownWith(used, false, askDoctor))
	laterRunsAre(t, e, "2025-12-01", birth, []engine.LaterView{{B: mustDate(t, "2026-01-01"), AtK: []string{"k-2026"}}}, r1)
}

// TestLaterRunCatchUpFromLaterRun ("Catch-up from a later run"): n-old
// (until 2025-12-01): dose 2 minInterval P12W due previous + P16W, no
// catchUpAfterAge; n-new (from 2025-12-01): minInterval P4W,
// catchUpAfterAge P2Y. r1 2025-10-10, today 2025-11-01. Today's run gives
// {2, 2026-01-02, 2026-01-30, 2026-02-06}; today's own first day is past
// B, so E\* comes from the run at B: max(B, r1 + 4w) = 12-01.
//   - Birth 2023-11-15 (threshold 2025-11-15): the run at B is caught itself
//     (F_B = 12-01) and joins; F\* = 12-01 lies in n-new's segment, past its
//     threshold → ⚪ [CATCH_UP_ASK_DOCTOR], seriesUsed [n-old]. Without: 🟡 {2,
//     2026-01-02, 2026-01-30, 2026-02-06}.
//   - Birth 2023-12-15: F\* = 12-01 is below the threshold 12-15 → 🟡 {2,
//     2025-12-01, 2026-01-30, 2026-02-06}, seriesUsed [n-old]; on 12-15
//     (today in n-new's segment) ⚪ [CATCH_UP_ASK_DOCTOR], seriesUsed
//     [n-new].
func TestLaterRunCatchUpFromLaterRun(t *testing.T) {
	t.Parallel()
	e := newEngine(t, oneDiseaseSnapshot(nil,
		ws(t, prevTwo(t, "n-old", "P12W", "P16W", ""), "", "2025-12-01", "", ""),
		ws(t, catchUpAt(t, prevTwo(t, "n-new", "P4W", "P16W", ""), "P2Y"), "2025-12-01", "", "", ""),
	))
	r1, old := qDose("r1", "2025-10-10"), []string{"n-old"}
	checkAssessment(t, assessmentOf(t, e, "q", "2025-11-01", dayDate("2023-11-15"), r1), unknownWith(old, false, askDoctor))
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-11-01", dayDate("2023-11-15"), r1),
		upcoming(t, old, false, nextDose(t, 2, "2026-01-02", "2026-01-30", "2026-02-06")))
	checkAssessment(t, assessmentOf(t, e, "q", "2025-11-01", dayDate("2023-12-15"), r1),
		upcoming(t, old, false, nextDose(t, 2, "2025-12-01", "2026-01-30", "2026-02-06")))
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-15", dayDate("2023-12-15"), r1), unknownWith([]string{"n-new"}, false, askDoctor))
}

// TestLaterRunCatchUpInLaterRun ("Catch-up in a later run"): n2-old (until
// 2026-01-01): dose 2 minInterval P4W due previous + P12W, no catchUpAfterAge;
// n2-new (from then): the same with catchUpAfterAge P2Y. Birth 2023-12-20
// (threshold 2025-12-20), r1 2025-11-10. Today's run gives {2, 2025-12-08,
// 2026-02-02, 2026-02-09}; the run at B is ⚪ CATCH_UP_ASK_DOCTOR at F_B = B and
// joins; F\* = max(today, 12-08) lies in n2-old's segment, which has no
// catch-up age → 🟡 {2, 2025-12-08, 2026-02-02, 2026-02-09}, seriesUsed
// [n2-old], on 2025-11-20, 12-20 and 12-31; on 2026-01-01 ⚪
// [CATCH_UP_ASK_DOCTOR], seriesUsed [n2-new].
func TestLaterRunCatchUpInLaterRun(t *testing.T) {
	t.Parallel()
	e := newEngine(t, oneDiseaseSnapshot(nil,
		ws(t, prevTwo(t, "n2-old", "P4W", "P12W", ""), "", "2026-01-01", "", ""),
		ws(t, catchUpAt(t, prevTwo(t, "n2-new", "P4W", "P12W", ""), "P2Y"), "2026-01-01", "", "", ""),
	))
	birth, r1 := dayDate("2023-12-20"), qDose("r1", "2025-11-10")
	for _, today := range []string{"2025-11-20", "2025-12-20", "2025-12-31"} {
		checkAssessment(t, assessmentOf(t, e, "q", today, birth, r1),
			upcoming(t, []string{"n2-old"}, false, nextDose(t, 2, "2025-12-08", "2026-02-02", "2026-02-09")))
	}
	checkAssessment(t, assessmentOf(t, e, "q", "2026-01-01", birth, r1), unknownWith([]string{"n2-new"}, false, askDoctor))
}

// TestLaterRunCatchUpGuardOnMergedDates ("Catch-up guard on the merged dates"):
// cu-2025 (until 2026-01-01): one dose, minAge P103W (721 days), due birth +
// P30M, no catch-up age; cu-2026 (from then): the same with catchUpAfterAge
// P2Y. No dose, today 2025-12-15.
//   - Birth month 2024-01. At b_late 01-31 today's run gives {1, 2026-01-21,
//     2026-07-31, 2026-08-07}; the run at B fires its own b_old guard and
//     joins; F\* = 01-21 lies in cu-2026's segment, before b + 2y = 2026-01-31
//     but past b_old + 2y = 2026-01-01 → BIRTH_DATE_IMPRECISE{fullBirthDate}.
//     At b_old, F\* = 12-22 lies in cu-2025's segment → clean. → ⚪
//     [BIRTH_DATE_IMPRECISE{fullBirthDate}], est, seriesUsed [cu-2025].
//     Without: notYetScheduled {1, 2026-01-21, 2026-07-31, 2026-08-07}, est.
//   - Birth 2024-01-01: notYetScheduled {1, 2025-12-22, 2026-07-01,
//     2026-07-08}.
func TestLaterRunCatchUpGuardOnMergedDates(t *testing.T) {
	t.Parallel()
	one := func(id string) ruleset.Series {
		return qSeries(t, id, "", "", "", []ruleset.DoseRule{rule(t, "P103W", "", "", ruleset.FromBirth, "P30M")})
	}
	snap := oneDiseaseSnapshot(nil,
		ws(t, one("cu-2025"), "", "2026-01-01", "", ""),
		ws(t, catchUpAt(t, one("cu-2026"), "P2Y"), "2026-01-01", "", "", ""),
	)
	e := newEngine(t, snap, warnCodes(snap)...)
	used, month := []string{"cu-2025"}, monthDate("2024-01")
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-15", month), unknownWith(used, true, fullBirthDate))
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-15", month), engine.Assessment{
		Disease: "q", Block: engine.BlockNotYetScheduled, NextDose: nextDose(t, 1, "2026-01-21", "2026-07-31", "2026-08-07"), SeriesUsed: used, Estimated: true,
	})
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-15", dayDate("2024-01-01")), engine.Assessment{
		Disease: "q", Block: engine.BlockNotYetScheduled, NextDose: nextDose(t, 1, "2025-12-22", "2026-07-01", "2026-07-08"), SeriesUsed: used,
	})
}

// TestLaterRunCatchUpDoubtOnMergedDates: the catch-up check on the merged dates
// reads the candidates at k and the doubt list (including candidates removed
// only at the oldest possible birth date) of the run whose segment contains F\*
// (In scope 1, Catch-up on the merged dates). Products prod-c and prod-d.
// Generic g (no window): one dose, minAge P105W (735 days), due birth + P30M. c
// (prod-c, from 2026-01-01): one dose, minAge P6W due birth + P2M, maxAgeStart
// P2Y, catchUpAfterAge P23M. Birth month 2024-01, no dose, today 2025-12-15.
//   - Today only g is in effect, offering both products. At b_late 01-31:
//     {1, 2026-02-04, 2026-07-31, 2026-08-07}, notYetScheduled. The run at
//     B: c's F = B is past its limit from b_old (2025-12-31) but not from
//     b_late (2026-01-30), so A3 removes it as a doubt entry, and g alone
//     gives the same dates. F\* = 02-04 lies in segment B, and max(F\*, c's
//     earliest) ≥ b_old + 23m = 2025-12-01 → ⚪
//     BIRTH_DATE_IMPRECISE{fullBirthDate}.
//   - At b_old 01-01: {1, 2026-01-05, 2026-07-01, 2026-07-08}; at B, c is
//     past its limit at b_old itself, so it is no doubt entry, and g has no
//     catch-up age → notYetScheduled, products [prod-d].
//
// The ends disagree → ⚪ [BIRTH_DATE_IMPRECISE{fullBirthDate}], est,
// seriesUsed [g]. Reading only the candidates at k, the merged check would
// let b_late's merge through: notYetScheduled {1, 2026-02-04, 2026-07-31,
// 2026-08-07}, est, products [prod-d]. Without later runs: g alone, both
// ends notYetScheduled → the latest's {1, 2026-02-04, 2026-07-31,
// 2026-08-07}, est, products [prod-c, prod-d].
func TestLaterRunCatchUpDoubtOnMergedDates(t *testing.T) {
	t.Parallel()
	c := catchUpAt(t, qSeries(t, "c", "prod-c", "P2Y", "", []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, "P2M")}), "P23M")
	snap := oneDiseaseSnapshot([]string{"prod-c", "prod-d"},
		qSeries(t, "g", "", "", "", []ruleset.DoseRule{rule(t, "P105W", "", "", ruleset.FromBirth, "P30M")}),
		ws(t, c, "2026-01-01", "", "", ""),
	)
	e := newEngine(t, snap, warnCodes(snap)...)
	used, month := []string{"g"}, monthDate("2024-01")
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-15", month), unknownWith(used, true, fullBirthDate))
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-15", month), engine.Assessment{
		Disease: "q", Block: engine.BlockNotYetScheduled, NextDose: nextDose(t, 1, "2026-02-04", "2026-07-31", "2026-08-07"),
		SeriesUsed: used, Estimated: true, Products: []string{"prod-c", "prod-d"},
	})
}

// TestLaterRunNoBirthDate ("No birth date"): nb-2025 (until 2026-01-01): dose 2
// minInterval P4W due previous + P8W; nb-2026 (from then): the same with
// catchUpAfterAge P2Y. No birth date, so the run at B stops on NO_BIRTH_DATE
// (S4c In scope 5); that stop has no dates and does not join under the rule for
// catch-up-only runs.
//   - r1 2025-12-10, today 2025-12-20: today's run {2, 2026-01-07,
//     2026-02-04, 2026-02-11} → ⚪ [RULE_CHANGE_PENDING], est, seriesUsed
//     [nb-2025]. Without: 🟡 {2, 2026-01-07, 2026-02-04, 2026-02-11}, est.
//   - E < B: r1 2025-11-20, today 2025-12-01 → ⚪ [RULE_CHANGE_PENDING],
//     est. Without: 🟡 {2, 2025-12-18, 2026-01-15, 2026-01-22}, est.
//
// A run at B that needs no birth date merges as with one (In scope 1
// When: "with or without a birth date"), with no catch-up test: nb-2026
// from then with dose 2 minInterval P8W due previous + P8W and no
// catchUpAfterAge. r1 2025-12-10, today 2025-12-20: today's run {2,
// 2026-01-07, 2026-02-04, 2026-02-11}; the run at B gives E_B = Du_B = r1 +
// 8w = 02-04, O_B = 02-11, clean at k = 2. e_B = max(B, 02-04) = 02-04 ≠
// B, so E\* = 02-04; Du\* = 02-04, O\* = 02-11; today < E\*, Du\* > T30 =
// 2026-01-19 and ≤ T6m → 🟡 upcoming {2, 2026-02-04, 2026-02-04,
// 2026-02-11}, est, seriesUsed [nb-2025]. Without: 🟡 {2, 2026-01-07,
// 2026-02-04, 2026-02-11}, est.
func TestLaterRunNoBirthDate(t *testing.T) {
	t.Parallel()
	e := newEngine(t, oneDiseaseSnapshot(nil,
		ws(t, prevTwo(t, "nb-2025", "P4W", "P8W", ""), "", "2026-01-01", "", ""),
		ws(t, catchUpAt(t, prevTwo(t, "nb-2026", "P4W", "P8W", ""), "P2Y"), "2026-01-01", "", "", ""),
	))
	none, used := engine.RecalledDate{Precision: engine.None}, []string{"nb-2025"}
	for _, c := range []struct{ r1, today, e, du, o string }{
		{"2025-12-10", "2025-12-20", "2026-01-07", "2026-02-04", "2026-02-11"},
		{"2025-11-20", "2025-12-01", "2025-12-18", "2026-01-15", "2026-01-22"},
	} {
		checkAssessment(t, assessmentOf(t, e, "q", c.today, none, qDose("r1", c.r1)), unknownWith(used, true, rulePending))
		checkAssessment(t, assessmentWithout(t, e, "q", c.today, none, qDose("r1", c.r1)),
			upcoming(t, used, true, nextDose(t, 2, c.e, c.du, c.o)))
	}

	e = newEngine(t, oneDiseaseSnapshot(nil,
		ws(t, prevTwo(t, "nb-2025", "P4W", "P8W", ""), "", "2026-01-01", "", ""),
		ws(t, prevTwo(t, "nb-2026", "P8W", "P8W", ""), "2026-01-01", "", "", ""),
	))
	r1 := qDose("r1", "2025-12-10")
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-20", none, r1),
		upcoming(t, used, true, nextDose(t, 2, "2026-02-04", "2026-02-04", "2026-02-11")))
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-20", none, r1),
		upcoming(t, used, true, nextDose(t, 2, "2026-01-07", "2026-02-04", "2026-02-11")))
}

// TestLaterRunBirthEndsDisagree ("Birth ends disagree"): RULE_CHANGE_PENDING
// is in the step-4 key and is an age limit for the hint.
// minimal-effective-dating, no dose, today 2025-12-01.
//   - Birth month 2025-10. gone: b_lo 10-01 gives {1, 11-12, 12-01, 12-08}
//     (O < B, no run) → 🟠; b_hi 10-31 gives O = 2026-01-07 ≥ B and its run
//     at B is ⚪ (no series) → RULE_CHANGE_PENDING → ⚪
//     [BIRTH_DATE_IMPRECISE{fullBirthDate}, RULE_CHANGE_PENDING], est,
//     seriesUsed [gone-1]. ed: 🟠 against 🟡 (as in S4c) → ⚪
//     [BIRTH_DATE_IMPRECISE{fullBirthDate}], est, seriesUsed [ed-2025].
//   - Birth year 2025 (b_hi = today). gone: 🔴 against ⚪ RULE_CHANGE_PENDING
//     → ⚪ [BIRTH_DATE_IMPRECISE{fullBirthDate}, RULE_CHANGE_PENDING], est
//     (without the age limit the hint would be birthMonth). ed: 🔴 against
//     🟡, no end pending → ⚪ [BIRTH_DATE_IMPRECISE{birthMonth}], est.
func TestLaterRunBirthEndsDisagree(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "minimal-effective-dating")
	birthMonth := engine.Reason{Code: engine.ReasonBirthDateImprecise, Params: engine.ReasonParams{Hint: engine.HintBirthMonth}}
	unknown := func(disease, series string, reasons ...engine.Reason) engine.Assessment {
		return engine.Assessment{Disease: disease, Bucket: engine.BucketUnknown, SeriesUsed: []string{series}, Estimated: true, Reasons: reasons}
	}
	month := monthDate("2025-10")
	year := engine.RecalledDate{Value: "2025", Precision: engine.Year}
	checkAssessment(t, assessmentOf(t, e, "gone", "2025-12-01", month), unknown("gone", "gone-1", fullBirthDate, rulePending))
	checkAssessment(t, assessmentOf(t, e, "ed", "2025-12-01", month), unknown("ed", "ed-2025", fullBirthDate))
	checkAssessment(t, assessmentOf(t, e, "gone", "2025-12-01", year), unknown("gone", "gone-1", fullBirthDate, rulePending))
	checkAssessment(t, assessmentOf(t, e, "ed", "2025-12-01", year), unknown("ed", "ed-2025", birthMonth))
}

// TestLaterRunFactsAsOfToday ("Facts as of today"): minimal-effective-dating,
// birth 2025-09-01, ed r1 in 2025-12, today 2025-12-20 (R = [12-01, 12-20]).
// Today's run: E = R.Hi + 4w = 2026-01-17, Du = 01-17, O = 01-24, est. The run
// at B keeps R as of today, so E_B = R.Hi + 8w = 02-14 → 🟡 {2, 2026-02-14,
// 2026-02-14, 2026-02-21}, est, seriesUsed [ed-2025]. If the run used B as the
// facts date (R widened to [12-01, 12-31]) it would be {2, 2026-02-25, …}.
// Without: 🟡 {2, 2026-01-17, 2026-01-17, 2026-01-24}, est.
func TestLaterRunFactsAsOfToday(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "minimal-effective-dating")
	birth, r1 := dayDate("2025-09-01"), doseOf("ed", "r1", monthDate("2025-12"), "")
	want := engine.Assessment{Disease: "ed", Bucket: engine.BucketUpcoming, NextDose: nextDose(t, 2, "2026-02-14", "2026-02-14", "2026-02-21"),
		SeriesUsed: []string{"ed-2025"}, Estimated: true}
	checkAssessment(t, assessmentOf(t, e, "ed", "2025-12-20", birth, r1), want)
	want.NextDose = nextDose(t, 2, "2026-01-17", "2026-01-17", "2026-01-24")
	checkAssessment(t, assessmentWithout(t, e, "ed", "2025-12-20", birth, r1), want)
}

// TestLaterRunPossibleVersion ("Possible version in the run at B"): bracketed x
// [6w, 2y) (doses 2 and 3 minInterval P4W due previous + P4W) and y [2y, —)
// (one dose), both until 2026-01-01; z (from 2026-01-01, no bracket) is x with
// dose 2 minInterval P8W due previous + P8W. r1 2025-11-15, r2 2025-12-15,
// today 2025-12-20.
//   - Birth month 2023-11: the age at r1 straddles 2y, so today x (most doses)
//     is kept with AGE_AT_START_UNCERTAIN{x, y}; today's run gives {3,
//     2026-01-12, 01-12, 01-19}. In the run at B, z fails r2 (30 days < 8w)
//     definitely; x only possibly holds dose 1 (2y + 14d at b_old), so it
//     softens the failure to DOSE_POSSIBLY_INVALID; the final-dose rule
//     excludes y → ⚪ [AGE_AT_START_UNCERTAIN{x, y}, RULE_CHANGE_PENDING], est,
//     seriesUsed [x]. Without: 🟡 {3, 2026-01-12, 2026-01-12, 2026-01-19}, est,
//     with AGE_AT_START_UNCERTAIN.
//   - Birth 2023-11-30: x certainly holds dose 1 and passes r2 at B, and
//     z's dose 3 gives the same dates → 🟡 {3, 2026-01-12, 2026-01-12,
//     2026-01-19}, seriesUsed [x].
func TestLaterRunPossibleVersion(t *testing.T) {
	t.Parallel()
	x := qSeries(t, "x", "", "", "", []ruleset.DoseRule{
		rule(t, "P6W", "", "", ruleset.FromBirth, "P2M"),
		rule(t, "", "P4W", "", ruleset.FromPreviousDose, "P4W"),
		rule(t, "", "P4W", "", ruleset.FromPreviousDose, "P4W"),
	})
	y := qSeries(t, "y", "", "", "", []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, "P2M")})
	z := qSeries(t, "z", "", "", "", []ruleset.DoseRule{
		rule(t, "P6W", "", "", ruleset.FromBirth, "P2M"),
		rule(t, "", "P8W", "", ruleset.FromPreviousDose, "P8W"),
		rule(t, "", "P4W", "", ruleset.FromPreviousDose, "P4W"),
	})
	snap := oneDiseaseSnapshot(nil, ws(t, x, "", "2026-01-01", "P6W", "P2Y"), ws(t, y, "", "2026-01-01", "P2Y", ""), ws(t, z, "2026-01-01", "", "", ""))
	e := newEngine(t, snap, warnCodes(snap)...)
	doses := []engine.DoseRecord{qDose("r1", "2025-11-15"), qDose("r2", "2025-12-15")}
	uncertain := engine.Reason{Code: engine.ReasonAgeAtStartUncertain, Params: engine.ReasonParams{Candidates: []engine.SeriesRef{{Series: "x"}, {Series: "y"}}}}
	used, nd := []string{"x"}, nextDose(t, 3, "2026-01-12", "2026-01-12", "2026-01-19")
	month := monthDate("2023-11")
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-20", month, doses...), unknownWith(used, true, uncertain, rulePending))
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-20", month, doses...), upcoming(t, used, true, nd, uncertain))
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-20", dayDate("2023-11-30"), doses...), upcoming(t, used, false, nd))
}

// TestLaterRunSplitAtB ("Sub-range split at B", In scope 1 Hook and
// wiring): w (until 2026-02-15, no bracket): one dose, minAge P54W, due
// birth + P54W; x [6w, 1y) and y [1y, —) (from 2026-02-15): one dose each,
// y with maxAgeComplete P56W. Birth month 2025-02, no dose, today
// 2026-01-20. Today's choice is w alone (one sub-range); at B, x is open
// iff b + 1y > B, so c = 2025-02-16.
//   - 02-01: {1, 2026-02-14, 02-14, 02-21}; the run at B (y) is clean with
//     E_B ≤ B, so E\* = 02-14; lk = y's L from b_old = 2026-02-27 ≥ O → 🟡.
//   - 02-28: today's first day 03-13 is past B, and the run at B (x) gives
//     E\* = B → 🟡 {1, 2026-02-15, 03-13, 03-20}.
//   - The split adds c − 1 = 02-15 (run at B: y): E\* = 02-15, F\* ≤ lk\* =
//     02-27 < Du = 02-28 → {1, 02-15, 02-27, 02-27} with
//     DUE_CAPPED_BY_MAX_AGE{2026-02-27}. It also adds c = 02-16 → 🟡.
//
// → ⚪ [BIRTH_DATE_IMPRECISE{fullBirthDate},
// DUE_CAPPED_BY_MAX_AGE{2026-02-27}], est, seriesUsed [w]. Without the
// split the two ends agree: 🟡 {1, 2026-02-15, 2026-03-13, 2026-03-20},
// and for a birth date of 2025-02-01 a dose on 03-13 is DOSE_AFTER_MAX_AGE
// under y. Without later runs: w alone, both ends 🟡 → the latest's {1,
// 2026-03-13, 2026-03-13, 2026-03-20}, est.
func TestLaterRunSplitAtB(t *testing.T) {
	t.Parallel()
	one := func(id, minAge, due, maxComplete string) ruleset.Series {
		return qSeries(t, id, "", "", maxComplete, []ruleset.DoseRule{rule(t, minAge, "", "", ruleset.FromBirth, due)})
	}
	snap := oneDiseaseSnapshot(nil,
		ws(t, one("w", "P54W", "P54W", ""), "", "2026-02-15", "", ""),
		ws(t, one("x", "P6W", "P2M", ""), "2026-02-15", "", "P6W", "P1Y"),
		ws(t, one("y", "P6W", "P2M", "P56W"), "2026-02-15", "", "P1Y", ""),
	)
	e := newEngine(t, snap, warnCodes(snap)...)
	month, used := monthDate("2025-02"), []string{"w"}
	checkAssessment(t, assessmentOf(t, e, "q", "2026-01-20", month), unknownWith(used, true, fullBirthDate, capped("2026-02-27")))
	checkAssessment(t, assessmentWithout(t, e, "q", "2026-01-20", month),
		upcoming(t, used, true, nextDose(t, 1, "2026-03-13", "2026-03-13", "2026-03-20")))
}

// TestLaterRunStepFourRuns (SAD §5.3 step 4 "Evaluate at both ends of the
// birth-date range and compare"): step 4's agreement key also holds each
// evaluated birth date's later runs, the boundary of each run and the candidate
// series it used, so dates whose later runs differ disagree and give ⚪
// BIRTH_DATE_IMPRECISE{fullBirthDate}; dates alone still never make results
// differ. One dose each: w (until 2026-02-15, no bracket) minAge P50W due birth
// + P50W; from 2026-02-15, x [6w, 1y) minAge P6W due birth
// + P2M and y [1y, —) minAge P1Y due birth + P56W. Birth month 2025-02,
// no dose, today 2025-12-01. Today's choice is w alone, one sub-range.
//   - 02-01: {1, 2026-01-17, 01-17, 01-24}, O < B, no run, 🟡.
//   - 02-28: {1, 2026-02-13, 02-13, 02-20}, O ≥ B. The run at B chooses x
//     (b + 1y = 2026-02-28 > B), whose dates lie in 2025, so e_B = B and
//     today's e = 02-13 < B: E\* = 02-13, Du\* = 02-13, O\* = 02-20, 🟡.
//   - The split at B (x open at B iff b + 1y > B, c = 02-16) adds 02-15
//     ({1, 01-31, 01-31, 02-07}) and 02-16 ({1, 02-01, 02-01, 02-08}),
//     both with O < B, no run, 🟡.
//
// Only 02-28 ran B → ⚪ [BIRTH_DATE_IMPRECISE{fullBirthDate}], est, seriesUsed
// [w]. Without comparing which later runs decided those dates, the ends agreed
// on the latest's: 🟡 {1, 2026-02-13, 2026-02-13, 2026-02-20}, est. That
// mattered while y's minAge was P56W: for a birth date of 2025-02-15 a dose on
// 2026-02-15 (age 1y, so y) was DOSE_INVALID{minAge}. Validate now rejects that
// minAge as FIRST_DOSE_MIN_AGE_ABOVE_REACH (issue #95), so y's is P1Y.
//
// Two dates that ran the same B with different series disagree too. w with
// minAge P52W due birth + P52W, and the boundary on 2026-02-01 (x open at B
// iff b + 1y > B, c = 02-02):
//   - 02-01: {1, 2026-01-31, 01-31, 02-07}; the run at B chooses y (age 1y
//     at B): E_B = 1y@b = B, Du_B = 56w@b = 02-28, O_B = 03-07, and today's
//     e = 01-31 < B → {1, 2026-01-31, 02-28, 03-07}, 🟡.
//   - 02-28: {1, 2026-02-27, 02-27, 03-06}; the run at B chooses x, e_B = B,
//     today's e = 02-27 is not before B, so E\* = B → {1, 2026-02-01, 02-27,
//     03-06}, 🟡. The split adds c = 02-02: {1, 02-01, 02-01, 02-08}, run
//     at B with x, E\* = B → {1, 2026-02-01, 02-01, 02-08}, 🟡.
//
// → ⚪ [BIRTH_DATE_IMPRECISE{fullBirthDate}], est, seriesUsed [w]. Without
// comparing which later runs decided the dates: 🟡 {1, 2026-02-01, 2026-02-27,
// 2026-03-06}, est; with y's old minAge P56W, a dose on 2026-02-01 for a birth
// date of 2025-02-01 (age 1y, so y) was DOSE_INVALID{minAge}. With the later
// runs switched off both cases show today's latest dates.
//
// Later runs that differ give the hint as usual: the first snapshot with birth
// year 2025, today 2025-12-01 (b_hi = today):
//   - 01-01: {1, 2025-12-17, 12-17, 12-24}, O < B, no run, 🟡.
//   - 12-01: {1, 2026-11-16, 11-16, 11-23}, O ≥ B. The run at B chooses x
//     (age 2m at B): e_B = B, and today's e = 11-16 is not before B, so
//     E\* = B; Du\* = 11-16, O\* = 11-23 → notYetScheduled (Du\* past today +
//     6 months).
//   - The split at B (c = 02-16) adds 02-15 ({1, 01-31, 01-31, 02-07}) and
//     02-16 ({1, 02-01, 02-01, 02-08}), both with O < B, no run, 🟡.
//
// The classes differ by distance only and no date has an age-limit reason,
// so only the later runs differ → ⚪ [BIRTH_DATE_IMPRECISE{birthMonth}],
// est, seriesUsed [w]: a difference in later runs alone does not force
// fullBirthDate. Without later runs: notYetScheduled {1, 2026-11-16,
// 2026-11-16, 2026-11-23}, est.
func TestLaterRunStepFourRuns(t *testing.T) {
	t.Parallel()
	one := func(id, minAge, due string) ruleset.Series {
		return qSeries(t, id, "", "", "", []ruleset.DoseRule{rule(t, minAge, "", "", ruleset.FromBirth, due)})
	}
	for _, c := range []struct {
		w, b         string
		e, due, over string
	}{
		{"P50W", "2026-02-15", "2026-02-13", "2026-02-13", "2026-02-20"},
		{"P52W", "2026-02-01", "2026-02-27", "2026-02-27", "2026-03-06"},
	} {
		snap := oneDiseaseSnapshot(nil,
			ws(t, one("w", c.w, c.w), "", c.b, "", ""),
			ws(t, one("x", "P6W", "P2M"), c.b, "", "P6W", "P1Y"),
			ws(t, one("y", "P1Y", "P56W"), c.b, "", "P1Y", ""),
		)
		e := newEngine(t, snap, warnCodes(snap)...)
		month, used := monthDate("2025-02"), []string{"w"}
		checkAssessment(t, assessmentOf(t, e, "q", "2025-12-01", month), unknownWith(used, true, fullBirthDate))
		checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-01", month), upcoming(t, used, true, nextDose(t, 1, c.e, c.due, c.over)))
		if c.w != "P50W" {
			continue
		}
		year := engine.RecalledDate{Value: "2025", Precision: engine.Year}
		birthMonth := engine.Reason{Code: engine.ReasonBirthDateImprecise, Params: engine.ReasonParams{Hint: engine.HintBirthMonth}}
		checkAssessment(t, assessmentOf(t, e, "q", "2025-12-01", year), unknownWith(used, true, birthMonth))
		checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-01", year), engine.Assessment{Disease: "q", Block: engine.BlockNotYetScheduled,
			NextDose: nextDose(t, 1, "2026-11-16", "2026-11-16", "2026-11-23"), SeriesUsed: used, Estimated: true})
	}
}

// TestLaterRunKeyBothCaught (issue #47): step 4 compares the later-run key only
// when the results show dates, so two ⚪ ends with the same blocking reasons
// agree whatever runs they made. k-2025 (until 2026-01-01; one dose minAge P6W
// due birth + P30M, catchUpAfterAge P2Y) and k-2026 (from then; the same with
// due birth + P31M). Birth month 2023-06 (b_old 06-01, b_late 06-30), no dose,
// today 2025-12-15.
//   - b_old: E = 2023-07-13; F = today ≥ b + 2y = 2025-06-01 → caught. The
//     result before catch-up has Du = 2025-12-01, O = 12-08 < B → no run →
//     ⚪ [CATCH_UP_ASK_DOCTOR], no later-run key.
//   - b_late: caught (today ≥ 2025-06-30); before catch-up Du = 12-30, O =
//     2026-01-06 ≥ B → the run at B (k-2026: Du_B = 2026-01-30, O_B = 02-06,
//     F_B = B ≥ b + 2y, so its own catch-up; it joins). E\* = e_0 = 2023-08-11
//     (e_B = B); F\* = today < B lies in today's segment, at its catch-up age →
//     ⚪ [CATCH_UP_ASK_DOCTOR], key "2026-01-01 k-2026".
//
// Both ⚪ with the same blocking reason → they agree → ⚪
// [CATCH_UP_ASK_DOCTOR], est, seriesUsed [k-2025], as without later runs.
// (Main: ⚪ [BIRTH_DATE_IMPRECISE{fullBirthDate}, CATCH_UP_ASK_DOCTOR]: the
// keys differ.) The exact dates' later runs show that the ends' runs differ.
func TestLaterRunKeyBothCaught(t *testing.T) {
	t.Parallel()
	one := func(id, due string) ruleset.Series {
		return catchUpAt(t, qSeries(t, id, "", "", "", []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, due)}), "P2Y")
	}
	snap := oneDiseaseSnapshot(nil, ws(t, one("k-2025", "P30M"), "", "2026-01-01", "", ""), ws(t, one("k-2026", "P31M"), "2026-01-01", "", "", ""))
	e := newEngine(t, snap, warnCodes(snap)...)
	month, used := monthDate("2023-06"), []string{"k-2025"}
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-15", month), unknownWith(used, true, askDoctor))
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-15", month), unknownWith(used, true, askDoctor))
	noLaterRun(t, e, "q", "2025-12-15", dayDate("2023-06-01"))
	laterRunsAre(t, e, "2025-12-15", dayDate("2023-06-30"), []engine.LaterView{{B: mustDate(t, "2026-01-01"), AtK: []string{"k-2026"}}})
}

// TestLaterRunKeyBothPending (issue #47): two ⚪ RULE_CHANGE_PENDING ends whose
// runs differ agree. g-2025 (until 2026-01-01; one dose minAge P6W due birth +
// P2Y); from 2026-01-01 to 2026-01-05 the same dose under s-young [6w, 2y) and
// s-old [2y, —); nothing from 2026-01-05. Birth month 2024-01, no dose, today
// 2025-12-15.
//   - b_old 01-01: Du = 2026-01-01, O = 01-08 → runs at 01-01 (age 2y at B
//     → s-old, clean, joins) and 01-05 (no series → fails) → ⚪
//     [RULE_CHANGE_PENDING], key "2026-01-01 s-old;2026-01-05 ".
//   - b_late 01-31, and the split points of segment B's sub-ranges (01-02):
//     Du = 01-31 (01-02: 01-02), O ≥ 01-05 → runs at 01-01 (s-young) and
//     01-05 (fails) → ⚪ [RULE_CHANGE_PENDING], key "2026-01-01
//     s-young;2026-01-05 ".
//
// → ⚪ [RULE_CHANGE_PENDING], est, seriesUsed [g-2025]. (Main: ⚪
// [BIRTH_DATE_IMPRECISE{fullBirthDate}, RULE_CHANGE_PENDING].) Without
// later runs: b_old 🟠 (Du 01-01 ≤ T30), b_late 🟡 → ⚪
// [BIRTH_DATE_IMPRECISE{fullBirthDate}].
//
// Layer 3 reads the union over the evaluated dates of their joined runs'
// series (#53 Fix), not only the latest end's: a {series s-old} suspension
// → ⚪ [RULE_CHANGE_PENDING, SUSPENDED], though only b_old joined s-old.
func TestLaterRunKeyBothPending(t *testing.T) {
	t.Parallel()
	one := func(id string) ruleset.Series {
		return qSeries(t, id, "", "", "", []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, "P2Y")})
	}
	snap := oneDiseaseSnapshot(nil,
		ws(t, one("g-2025"), "", "2026-01-01", "", ""),
		ws(t, one("s-young"), "2026-01-01", "2026-01-05", "P6W", "P2Y"),
		ws(t, one("s-old"), "2026-01-01", "2026-01-05", "P2Y", ""),
	)
	e := newEngine(t, snap, warnCodes(snap)...)
	month, used := monthDate("2024-01"), []string{"g-2025"}
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-15", month), unknownWith(used, true, rulePending))
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-15", month), unknownWith(used, true, fullBirthDate))
	B := mustDate(t, "2026-01-01")
	laterRunsAre(t, e, "2025-12-15", dayDate("2024-01-01"), []engine.LaterView{{B: B, AtK: []string{"s-old"}}})
	laterRunsAre(t, e, "2025-12-15", dayDate("2024-01-31"), []engine.LaterView{{B: B, AtK: []string{"s-young"}}})

	in := engine.Input{Today: mustDate(t, "2025-12-15"), Profile: engine.Profile{Birth: month}, Doses: []engine.DoseRecord{},
		Suspensions: []engine.Suspension{{Kind: engine.SuspendSeries, ID: "s-old"}}}
	out, _ := evaluate(t, e, snap, in)
	checkAssessment(t, pick(t, out, "q"), unknownWith(used, true, rulePending, suspended))
}

// TestLaterRunCapFromOfferedProducts (SAD §5.3 step 7 "Later segments"): with
// no dose of the disease given, L_k\* and Lim\* come only from the candidates
// at k whose products survive the narrowing, or that offer no product. Products
// prod-p and prod-q, one dose each, minAge P6W due birth
// + P2M: p-old (prod-p, until 2025-12-20) with maxAgeComplete P2M, and q
// (prod-q, no window, no maximum age). Birth 2025-11-01 (L = 2025-12-31),
// no dose, today 2025-12-01.
//   - Today's run: [p-old, q], {1, 12-13, 2026-01-01, 01-08}; F = 12-13 ≤ L
//     → {1, 12-13, 12-31, 12-31} with DUE_CAPPED_BY_MAX_AGE{2025-12-31},
//     products [prod-p, prod-q]. B = 12-20 ≤ O.
//   - The run at B: [q], the same dates, no limit; it offers prod-q only.
//   - Merge: products [prod-q]; p-old offers only prod-p, which is not
//     shown, so it leaves the cap, and no candidate at k has a limit. e_B =
//     B and today's e = 12-13 < B, so E\* = 12-13; Du\* = 01-01, O\* = 01-08
//     → 🟡 {1, 2025-12-13, 2026-01-01, 2026-01-08}, seriesUsed [p-old, q],
//     products [prod-q], [SAFEST_SERIES{prod-p/p-old, prod-q/q}].
//
// Before filtering cap candidates for a profile with no doses: {1, 2025-12-13,
// 2025-12-31, 2025-12-31} with DUE_CAPPED_BY_MAX_AGE{2025-12-31}, products
// [prod-q], though no shown product has a series with that limit on any day.
// Without later runs: that capped result with products [prod-p, prod-q].
//
// When every product survives, today's candidates keep their limits: p-new
// (prod-p, from 2025-12-20; minAge P6W due birth + P9W, no maximum age, so
// not a twin of p-old). The run at B is [p-new, q], {1, 12-13, 2026-01-03,
// 01-10} with no limit, and offers both products. p-old, today's
// candidate, offers prod-p, which is shown, so it counts and gives the only
// limit: L_k\* = 12-31; Du\* = 01-03, O\* = 01-10, F\* = 12-13 ≤ L_k\* → 🟡
// {1, 2025-12-13, 2025-12-31, 2025-12-31}, [SAFEST_SERIES{prod-p/p-old,
// prod-q/q}, DUE_CAPPED_BY_MAX_AGE{2025-12-31}], products [prod-p, prod-q].
// Leaving today's candidates out of the cap would give {1, 2025-12-13,
// 2026-01-03, 2026-01-10}.
//
// The narrowed cap decides which boundaries run, so the products are
// narrowed in every round, before the merge: as the first snapshot, with q
// until 2026-01-05 and q2 (prod-q, from then) one dose minAge P10W due birth
// + P10W.
//   - Round 1 (B = 12-20, [q]): as above, O\* = 01-08 ≥ B2 = 01-05.
//   - Round 2, the run at B2: [q2], {1, 01-10, 01-10, 01-17}, clean. e_B2 =
//     01-10 ≠ B2, so E\* = 01-10; Du\* = 01-10, O\* = 01-17, no boundary left
//     → 🟡 {1, 2026-01-10, 2026-01-10, 2026-01-17}, seriesUsed [p-old, q],
//     products [prod-q], [SAFEST_SERIES{prod-p/p-old, prod-q/q}].
//
// With the cap taken over every candidate inside the loop, O stays 12-31 <
// B2, B2 gets no run, and narrowing afterwards would show {1, 2025-12-13,
// 2026-01-01, 2026-01-08}: a prod-q dose on 01-05 to 01-08 then falls under
// q2 and fails its minimum age.
func TestLaterRunCapFromOfferedProducts(t *testing.T) {
	t.Parallel()
	one := func(id, product, due, maxComplete string) ruleset.Series {
		return qSeries(t, id, product, "", maxComplete, []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, due)})
	}
	birth, used := dayDate("2025-11-01"), []string{"p-old", "q"}
	sameRule := safest("prod-p", "p-old", "prod-q", "q")
	capped31 := nextDose(t, 1, "2025-12-13", "2025-12-31", "2025-12-31")

	snap := oneDiseaseSnapshot([]string{"prod-p", "prod-q"},
		ws(t, one("p-old", "prod-p", "P2M", "P2M"), "", "2025-12-20", "", ""),
		one("q", "prod-q", "P2M", ""),
	)
	e := newEngine(t, snap, warnCodes(snap)...)
	want := upcoming(t, used, false, nextDose(t, 1, "2025-12-13", "2026-01-01", "2026-01-08"), sameRule)
	want.Products = []string{"prod-q"}
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-01", birth), want)
	want = upcoming(t, used, false, capped31, sameRule, capped("2025-12-31"))
	want.Products = []string{"prod-p", "prod-q"}
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-01", birth), want)

	snap = oneDiseaseSnapshot([]string{"prod-p", "prod-q"},
		ws(t, one("p-old", "prod-p", "P2M", "P2M"), "", "2025-12-20", "", ""),
		ws(t, one("p-new", "prod-p", "P9W", ""), "2025-12-20", "", "", ""),
		one("q", "prod-q", "P2M", ""),
	)
	e = newEngine(t, snap, warnCodes(snap)...)
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-01", birth), want)

	snap = oneDiseaseSnapshot([]string{"prod-p", "prod-q"},
		ws(t, one("p-old", "prod-p", "P2M", "P2M"), "", "2025-12-20", "", ""),
		ws(t, one("q", "prod-q", "P2M", ""), "", "2026-01-05", "", ""),
		ws(t, qSeries(t, "q2", "prod-q", "", "", []ruleset.DoseRule{rule(t, "P10W", "", "", ruleset.FromBirth, "P10W")}), "2026-01-05", "", "", ""),
	)
	e = newEngine(t, snap, warnCodes(snap)...)
	want = upcoming(t, used, false, nextDose(t, 1, "2026-01-10", "2026-01-10", "2026-01-17"), sameRule)
	want.Products = []string{"prod-q"}
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-01", birth), want)
	want = upcoming(t, used, false, capped31, sameRule, capped("2025-12-31"))
	want.Products = []string{"prod-p", "prod-q"}
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-01", birth), want)
}

// TestLaterRunCapNoProductCandidate (SAD §5.3 step 7 "Later segments"): a
// candidate at k that offers no product at all still counts toward the cap when
// it applies. Products prod-p and prod-q, one dose each, minAge P6W due birth +
// P2M: p-old (prod-p, until 2025-12-20), q-s (prod-q, no window) and g-old
// (generic, until 2025-12-20, maxAgeComplete P2M). Every product has a series
// of its own today, so g-old offers no product. Birth 2025-11-01 (L =
// 2025-12-31), no dose, today 2025-12-01.
//   - Today's run: [p-old, q-s, g-old], {1, 12-13, 2026-01-01, 01-08};
//     g-old's L caps it → {1, 12-13, 12-31, 12-31} with
//     DUE_CAPPED_BY_MAX_AGE{2025-12-31}. B = 12-20 ≤ O.
//   - The run at B: [q-s], the same dates, no limit, offering prod-q.
//   - Merge: products [prod-q]; p-old leaves the cap, g-old stays (it offers
//     nothing), so L_k\* = 12-31 and F\* = 12-13 ≤ L_k\* → 🟡 {1, 2025-12-13,
//     2025-12-31, 2025-12-31}, seriesUsed [p-old, q-s, g-old], products
//     [prod-q], [SAFEST_SERIES{prod-p/p-old, prod-q/q-s, ""/g-old},
//     DUE_CAPPED_BY_MAX_AGE{2025-12-31}]. The same before filtering cap
//     candidates for a profile with no doses.
//
// Dropping g-old from the cap would give {1, 2025-12-13, 2026-01-01,
// 2026-01-08} with SAFEST_SERIES only.
func TestLaterRunCapNoProductCandidate(t *testing.T) {
	t.Parallel()
	one := func(id, product, maxComplete string) ruleset.Series {
		return qSeries(t, id, product, "", maxComplete, []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, "P2M")})
	}
	snap := oneDiseaseSnapshot([]string{"prod-p", "prod-q"},
		ws(t, one("p-old", "prod-p", ""), "", "2025-12-20", "", ""),
		one("q-s", "prod-q", ""),
		ws(t, one("g-old", "", "P2M"), "", "2025-12-20", "", ""),
	)
	e := newEngine(t, snap, warnCodes(snap)...)
	want := upcoming(t, []string{"p-old", "q-s", "g-old"}, false, nextDose(t, 1, "2025-12-13", "2025-12-31", "2025-12-31"),
		safest("prod-p", "p-old", "prod-q", "q-s", "", "g-old"), capped("2025-12-31"))
	want.Products = []string{"prod-q"}
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-01", dayDate("2025-11-01")), want)
}

// TestLaterRunCapWithDoses (SAD §5.3 step 7 "Later segments"): with a dose of
// the disease given, L_k\* and Lim\* stay over every candidate at k of every
// run, as in #36, whatever products are shown. Products prod-p and prod-q;
// two-dose series, dose 1 minAge P6W due birth + P2M, dose 2 minInterval P4W
// due previous + P8W: q-s (prod-q, no window, no maximum age) and p-s2 (prod-p,
// from 2026-01-01, maxAgeComplete P20M). Birth 2024-05-15 (p-s2's L =
// 2026-01-14), r1 with no product 2025-11-20, today 2025-12-01.
//   - Today's run: [q-s], {2, 12-18, 2026-01-15, 01-22}, products [prod-q].
//     B = 01-01 ≤ O.
//   - The run at B: r1 names no product, so every series of segment B holds
//     it: [q-s, p-s2], the same dates, L_2 = Lim = 01-14 (p-s2's), clean at
//     F_B = B.
//   - Merge: products [prod-q]; with a dose given p-s2 still counts, since r1
//     may be a prod-p dose and p-s2 then holds the series from B on. E\* =
//     12-18 (e_B = B), L_k\* = 01-14, F\* ≤ L_k\* → 🟡 {2, 2025-12-18,
//     2026-01-14, 2026-01-14}, [DUE_CAPPED_BY_MAX_AGE{2026-01-14}], seriesUsed
//     [q-s], products [prod-q]. The same before filtering cap candidates for a
//     profile with no doses.
//
// Narrowing the cap here too would give 🟡 {2, 2025-12-18, 2026-01-15,
// 2026-01-22} with no reason, and a dose 2 on 01-15 is past p-s2's maximum
// age if r1 was a prod-p dose. Without later runs: that uncapped result.
func TestLaterRunCapWithDoses(t *testing.T) {
	t.Parallel()
	two := func(id, product, maxComplete string) ruleset.Series {
		return qSeries(t, id, product, "", maxComplete, []ruleset.DoseRule{
			rule(t, "P6W", "", "", ruleset.FromBirth, "P2M"),
			rule(t, "", "P4W", "", ruleset.FromPreviousDose, "P8W"),
		})
	}
	snap := oneDiseaseSnapshot([]string{"prod-p", "prod-q"},
		two("q-s", "prod-q", ""),
		ws(t, two("p-s2", "prod-p", "P20M"), "2026-01-01", "", "", ""),
	)
	e := newEngine(t, snap, warnCodes(snap)...)
	birth, r1, used := dayDate("2024-05-15"), qDose("r1", "2025-11-20"), []string{"q-s"}
	want := upcoming(t, used, false, nextDose(t, 2, "2025-12-18", "2026-01-14", "2026-01-14"), capped("2026-01-14"))
	want.Products = []string{"prod-q"}
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-01", birth, r1), want)
	want = upcoming(t, used, false, nextDose(t, 2, "2025-12-18", "2026-01-15", "2026-01-22"))
	want.Products = []string{"prod-q"}
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-01", birth, r1), want)
}

// TestLaterRunCapPartlyShownCandidate (SAD §5.3 step 7 "Later segments"): with
// no dose given, a candidate at k that offers some shown product counts toward
// the cap, though another product it offers is dropped: a dose of the shown
// product falls under it. Products prod-p, prod-q and prod-r, one dose each,
// minAge P6W due birth + P2M: g (generic, until 2025-12-20, maxAgeComplete
// P2M), q-s (prod-q, no window) and p-s2 (prod-p, from 2025-12-20). Today
// prod-p and prod-r have no series of their own, so g offers both. Birth
// 2025-11-01 (L = 2025-12-31), no dose, today 2025-12-01.
//   - Today's run: [g, q-s], {1, 12-13, 2026-01-01, 01-08}; g's L caps it
//     → {1, 12-13, 12-31, 12-31}, products [prod-p, prod-q, prod-r]. B =
//     12-20 ≤ O.
//   - The run at B: [q-s, p-s2], the same dates, no limit. It offers prod-p
//     and prod-q; prod-r has no series and no generic series there, so no
//     candidate offers it.
//   - Merge: products [prod-p, prod-q]. g offers prod-p, which is shown, so it
//     counts: L_k\* = 12-31, F\* = 12-13 ≤ L_k\* → 🟡 {1, 2025-12-13,
//     2025-12-31, 2025-12-31}, [SAFEST_SERIES{""/g, prod-q/q-s},
//     DUE_CAPPED_BY_MAX_AGE{2025-12-31}], seriesUsed [g, q-s], products
//     [prod-p, prod-q]. The same before filtering cap candidates for a profile
//     with no doses.
//
// Counting only a candidate whose every product is shown would drop g and
// give {1, 2025-12-13, 2026-01-01, 2026-01-08} with no cap.
func TestLaterRunCapPartlyShownCandidate(t *testing.T) {
	t.Parallel()
	one := func(id, product, maxComplete string) ruleset.Series {
		return qSeries(t, id, product, "", maxComplete, []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, "P2M")})
	}
	snap := oneDiseaseSnapshot([]string{"prod-p", "prod-q", "prod-r"},
		ws(t, one("g", "", "P2M"), "", "2025-12-20", "", ""),
		one("q-s", "prod-q", ""),
		ws(t, one("p-s2", "prod-p", ""), "2025-12-20", "", "", ""),
	)
	e := newEngine(t, snap, warnCodes(snap)...)
	want := upcoming(t, []string{"g", "q-s"}, false, nextDose(t, 1, "2025-12-13", "2025-12-31", "2025-12-31"),
		safest("", "g", "prod-q", "q-s"), capped("2025-12-31"))
	want.Products = []string{"prod-p", "prod-q"}
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-01", dayDate("2025-11-01")), want)
}

// TestLaterRunMayNotCompleteFromOfferedProducts (SAD §5.3 step 7 "Later
// segments"): with no dose given, Lim\* too comes only from the candidates at k
// whose products survive. Products prod-p and prod-q, no dose, birth
// 2024-11-01, today 2026-10-01:
//   - q (prod-q, no window): dose 1 minAge P2Y due birth + P2Y; dose 2
//     minInterval P8W due previous + P8W; maxAgeComplete P25M, so L_q =
//     2026-11-30 and C_q,1 = 11-30 − 8w = 10-05.
//   - p-old (prod-p, until 2026-11-05): one dose minAge P2Y due birth + P2Y,
//     maxAgeComplete P106W (742 days), so L_p = 2026-11-12.
//
// Today's run: [p-old, q], {1, 11-01, 11-01, 11-08}; L_k = 10-05 < F =
// 11-01 ≤ Lim = 11-12 → SERIES_MAY_NOT_COMPLETE{2026-11-12}, products
// [prod-p, prod-q]. B = 11-05 ≤ O. The run at B: [q], the same dates,
// offering prod-q only. Merge: products [prod-q]; p-old leaves the cap, so
// L_k\* = 10-05 and Lim\* = 11-30; e_B = B, so E\* = 11-01 and F\* = 11-01 →
// 🟡 {1, 2026-11-01, 2026-11-01, 2026-11-08}, [SAFEST_SERIES{prod-p/p-old,
// prod-q/q}, SERIES_MAY_NOT_COMPLETE{2026-11-30}], seriesUsed [p-old, q],
// products [prod-q]. Taking Lim\* over every candidate would give
// SERIES_MAY_NOT_COMPLETE{2026-11-12}, as without later runs (there with
// products [prod-p, prod-q]).
func TestLaterRunMayNotCompleteFromOfferedProducts(t *testing.T) {
	t.Parallel()
	q := qSeries(t, "q", "prod-q", "", "P25M", []ruleset.DoseRule{
		rule(t, "P2Y", "", "", ruleset.FromBirth, "P2Y"),
		rule(t, "", "P8W", "", ruleset.FromPreviousDose, "P8W"),
	})
	p := qSeries(t, "p-old", "prod-p", "", "P106W", []ruleset.DoseRule{rule(t, "P2Y", "", "", ruleset.FromBirth, "P2Y")})
	snap := oneDiseaseSnapshot([]string{"prod-p", "prod-q"}, ws(t, p, "", "2026-11-05", "", ""), q)
	e := newEngine(t, snap, warnCodes(snap)...)
	birth, used, sameRule := dayDate("2024-11-01"), []string{"p-old", "q"}, safest("prod-p", "p-old", "prod-q", "q")
	nd := nextDose(t, 1, "2026-11-01", "2026-11-01", "2026-11-08")
	want := upcoming(t, used, false, nd, sameRule, mayNotComplete("2026-11-30"))
	want.Products = []string{"prod-q"}
	checkAssessment(t, assessmentOf(t, e, "q", "2026-10-01", birth), want)
	want = upcoming(t, used, false, nd, sameRule, mayNotComplete("2026-11-12"))
	want.Products = []string{"prod-p", "prod-q"}
	checkAssessment(t, assessmentWithout(t, e, "q", "2026-10-01", birth), want)
}

// TestLaterRunCapDropsLaterRunCandidate (SAD §5.3 step 7 "Later segments"):
// with no dose given, a later run's candidate at k whose products were all
// dropped leaves the cap too, not only today's. Products prod-p and prod-q, one
// dose each, minAge P6W due birth + P2M: p (prod-p, until 2025-12-15), q
// (prod-q, no window) and p1 (prod-p, 2025-12-15 to 2025-12-25, maxAgeComplete
// P2M). Birth 2025-11-01, no dose, today 2025-12-01.
//   - Today's run: [p, q], {1, 12-13, 2026-01-01, 01-08}, no limit,
//     products [prod-p, prod-q]. 12-15 and 12-25 both lie in (today, O], so
//     round 1 runs both.
//   - The run at 12-15: [p1, q], the same dates, L = 12-31 (p1's); it
//     offers both products. The run at 12-25: [q] (prod-p has no series
//     there), the same dates, no limit; it offers prod-q only.
//   - Merge: products [prod-q]; p and p1 offer only prod-p, so both leave
//     the cap and no limit is left. E\* walks back to 12-13 (e = B at both
//     boundaries, today's e = 12-13 < 12-15) → 🟡 {1, 2025-12-13,
//     2026-01-01, 2026-01-08}, [SAFEST_SERIES{prod-p/p, prod-q/q}],
//     seriesUsed [p, q], products [prod-q].
//
// Narrowing only today's run's candidates would keep p1 and give {1,
// 2025-12-13, 2025-12-31, 2025-12-31} with DUE_CAPPED_BY_MAX_AGE{2025-12-31},
// as before filtering cap candidates for a profile with no doses. Without later
// runs: the uncapped dates, products [prod-p, prod-q].
func TestLaterRunCapDropsLaterRunCandidate(t *testing.T) {
	t.Parallel()
	one := func(id, product, maxComplete string) ruleset.Series {
		return qSeries(t, id, product, "", maxComplete, []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, "P2M")})
	}
	snap := oneDiseaseSnapshot([]string{"prod-p", "prod-q"},
		ws(t, one("p", "prod-p", ""), "", "2025-12-15", "", ""),
		one("q", "prod-q", ""),
		ws(t, one("p1", "prod-p", "P2M"), "2025-12-15", "2025-12-25", "", ""),
	)
	e := newEngine(t, snap, warnCodes(snap)...)
	birth, used, sameRule := dayDate("2025-11-01"), []string{"p", "q"}, safest("prod-p", "p", "prod-q", "q")
	nd := nextDose(t, 1, "2025-12-13", "2026-01-01", "2026-01-08")
	want := upcoming(t, used, false, nd, sameRule)
	want.Products = []string{"prod-q"}
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-01", birth), want)
	want.Products = []string{"prod-p", "prod-q"}
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-01", birth), want)
}

// TestLaterRunCatchUpTodayAtMergedDate (SAD §5.3 step 7 "Later segments"): when
// today's result is ⚪ only through its own S4c catch-up (endResult.caught:
// CATCH_UP_ASK_DOCTOR, or the oldest-birth-date catch-up guard
// BIRTH_DATE_IMPRECISE{fullBirthDate}) and a boundary B lies in (today, O], O
// the clean next dose's overdue date before catch-up, the later runs run on
// today's result before catch-up, and catch-up is decided at the merged F\* by
// the run whose segment holds F\* (with E\* from the first valid day of the
// continuous suffix). The catch-up check at F\*, preservation of masked
// reasons, and the oldest-birth-date catch-up guard (at b_old, also over doubt)
// hold.
//
// (1) k-2025 (until 2026-01-01): dose 2 minInterval P4W due previous +
// P12W, catchUpAfterAge P2Y; k-2026 (from then): minInterval P8W, no
// catch-up age. Birth 2023-11-01 (threshold 2025-11-01), r1 2025-11-20.
//   - Today 2025-12-01: before catch-up {2, 12-18, 2026-02-12, 02-19}; F =
//     12-18 is past the threshold, so it is caught. B = 01-01 ≤ O. The run
//     at B: E_B = r1 + 8w = 01-15, clean. e_B = 01-15 ≠ B, so E\* = 01-15;
//     F\* = 01-15 lies in k-2026's segment, with no catch-up age → 🟡 {2,
//     2026-01-15, 2026-02-12, 2026-02-19}, seriesUsed [k-2025]. The same on
//     12-31 (Du\* past today + 30 days). On 2026-01-01 (S4c in k-2026's
//     segment): the same dates, seriesUsed [k-2026].
//   - Without later runs, on 12-01 and 12-31: ⚪ [CATCH_UP_ASK_DOCTOR].
//
// (2) As (1), with k-2026 also catchUpAfterAge P2Y: the run at B is caught
// at F_B = 01-15 and joins; F\* = 01-15 lies in its segment, past its
// threshold → ⚪ [CATCH_UP_ASK_DOCTOR], seriesUsed [k-2025]. With P27M
// (threshold 2026-02-01) instead: F\* is below it → 🟡 as in (1).
//
// (3) The merged reasons are kept masked, the merged cap reason included, with
// F\* in today's segment. k-2025: dose 2 minInterval P4W due previous + P16W,
// catchUpAfterAge P2Y, until 2026-01-01; k-2026: P8W due previous + P16W,
// maxAgeComplete P26M (L = 2026-01-31), from then. Birth 2023-12-01 (threshold
// 2025-12-01), r1 2025-10-10, today 2025-12-01. Before catch-up {2, 11-07,
// 2026-01-30, 02-06}, caught at F = 12-01. The run at B: E_B = 12-05 ≤ B, L_2 =
// 01-31. E\* = 11-07, F\* = 12-01 < B, so today's run holds F\* and is caught;
// O\* = 02-06 is capped to 01-31 → ⚪ [DUE_CAPPED_BY_MAX_AGE{2026-01-31},
// CATCH_UP_ASK_DOCTOR], seriesUsed [k-2025]. Without later runs: ⚪
// [CATCH_UP_ASK_DOCTOR].
//
// (5) the oldest-birth-date catch-up guard lifted. cu-2025 (until 2026-01-01):
// one dose, minAge P103W (721 days), due birth + P30M, catchUpAfterAge P2Y;
// cu-2026 (from then): the same with no catch-up age. No dose, today
// 2025-12-15, birth month 2024-01.
//   - b_late 01-31: {1, 2026-01-21, 07-31, 08-07}; F = 01-21 ≥ b_old + 2y =
//     2026-01-01, so the guard catches it. The run at B: E_B = 01-21 ≥ B,
//     so E\* = 01-21, held by cu-2026 → clean, notYetScheduled.
//   - b_old 01-01: {1, 2025-12-22, 2026-07-01, 07-08}, clean. The run at B:
//     e_B = B, so E\* = 12-22, held by today's run, below b_old + 2y →
//     clean, notYetScheduled.
//   - Both ran B with cu-2026, so they agree → notYetScheduled {1,
//     2026-01-21, 2026-07-31, 2026-08-07}, est, seriesUsed [cu-2025].
//     Without later runs: ⚪ [BIRTH_DATE_IMPRECISE{fullBirthDate}], est.
//
// (6) the oldest-birth-date catch-up guard kept: the same, birth month 2023-12.
// b_late 12-31: E = 2025-12-21, F\* = 12-21 < B, held by today's run, guarded
// at b_old (2023-12-01 + 2y ≤ 12-21). b_old 12-01: E = 11-21, F\* = 12-15 < B,
// caught at b → ⚪ [BIRTH_DATE_IMPRECISE{fullBirthDate}, CATCH_UP_ASK_DOCTOR],
// est, seriesUsed [cu-2025], as without later runs.
//
// (7) Doubt lifted. Products prod-c and prod-d. g (generic, no window): one
// dose, minAge P105W (735 days), due birth + P30M; c (prod-c, until
// 2026-02-01): one dose, minAge P6W due birth + P2M, maxAgeStart P2Y,
// catchUpAfterAge P23M. Birth month 2024-01, no dose, today 2026-01-10.
//   - b_late 01-31: c is out of age only from b_old's limit (2025-12-31 <
//     today ≤ 2026-01-30), so A3 removes it as a doubt entry; g gives {1,
//     2026-02-04, 07-31, 08-07}, and max(F, c's earliest) ≥ b_old + 23m =
//     2025-12-01, so the doubt guard catches it. The run at B (02-01, [g]):
//     E\* = 02-04 ≥ B, held by the run at B, which has no catch-up age and no
//     doubt → clean, notYetScheduled, products [prod-d].
//   - b_old 01-01: c is certainly out; g gives {1, 2026-01-05, 07-01, 07-08},
//     🟡. The run at B: E\* = 01-05, F\* = today < B, held by today's run,
//     whose doubt list is empty → clean.
//   - They agree → notYetScheduled {1, 2026-02-04, 2026-07-31, 2026-08-07},
//     est, seriesUsed [g], products [prod-d]. Without later runs: ⚪
//     [BIRTH_DATE_IMPRECISE{fullBirthDate}], est.
//
// (8) Doubt kept: as (7) with g's minAge P100W (700 days). b_late: E =
// 2025-12-31, so F\* = today < B, held by today's run, whose doubt fires;
// b_old is clean → ⚪ [BIRTH_DATE_IMPRECISE{fullBirthDate}], est, seriesUsed
// [g], as without later runs.
//
// (9) the oldest-birth-date catch-up guard kept on the merged dates, with b_old
// clean: as (5), with the boundary on 2026-02-01; birth month 2024-01, today
// 2025-12-15.
//   - b_late 01-31: {1, 2026-01-21, 07-31, 08-07}, caught by the guard as in
//     (5). The run at B (cu-2026) is clean with e_B = B, so E\* = 01-21 < B,
//     held by today's run, and the guard at b_old (2024-01-01 + 2y ≤ 01-21)
//     still applies → ⚪ [BIRTH_DATE_IMPRECISE{fullBirthDate}].
//   - b_old 01-01: {1, 2025-12-22, 2026-07-01, 07-08}; the run at B gives
//     E\* = 12-22, held by today's run, below b_old + 2y → clean,
//     notYetScheduled.
//   - Both ran B with cu-2026, so their keys agree, but b_late is ⚪ → ⚪
//     [BIRTH_DATE_IMPRECISE{fullBirthDate}], est, seriesUsed [cu-2025], as
//     without later runs. Dropping the guard where today's run holds F\*
//     would show notYetScheduled {1, 2026-01-21, 2026-07-31, 2026-08-07}.
//     Case (6) cannot tell: its b_old is ⚪ CATCH_UP_ASK_DOCTOR on its own.
//
// TestLaterRunCatchUpInTodaysSegment is case (4).
func TestLaterRunCatchUpTodayAtMergedDate(t *testing.T) {
	t.Parallel()
	ask := askDoctor
	used := []string{"k-2025"}

	// (1) and (2).
	k2026 := prevTwo(t, "k-2026", "P8W", "P12W", "")
	for _, c := range []struct {
		catchUp string
		want    engine.Assessment
	}{
		{"", upcoming(t, used, false, nextDose(t, 2, "2026-01-15", "2026-02-12", "2026-02-19"))},
		{"P2Y", unknownWith(used, false, ask)},
		{"P27M", upcoming(t, used, false, nextDose(t, 2, "2026-01-15", "2026-02-12", "2026-02-19"))},
	} {
		later := k2026
		if c.catchUp != "" {
			later = catchUpAt(t, k2026, c.catchUp)
		}
		e := newEngine(t, oneDiseaseSnapshot(nil,
			ws(t, catchUpAt(t, prevTwo(t, "k-2025", "P4W", "P12W", ""), "P2Y"), "", "2026-01-01", "", ""),
			ws(t, later, "2026-01-01", "", "", ""),
		))
		birth, r1 := dayDate("2023-11-01"), qDose("r1", "2025-11-20")
		for _, today := range []string{"2025-12-01", "2025-12-31"} {
			checkAssessment(t, assessmentOf(t, e, "q", today, birth, r1), c.want)
			checkAssessment(t, assessmentWithout(t, e, "q", today, birth, r1), unknownWith(used, false, ask))
		}
		if c.catchUp == "" {
			checkAssessment(t, assessmentOf(t, e, "q", "2026-01-01", birth, r1),
				upcoming(t, []string{"k-2026"}, false, nextDose(t, 2, "2026-01-15", "2026-02-12", "2026-02-19")))
		}
	}

	// (3)
	e := newEngine(t, oneDiseaseSnapshot(nil,
		ws(t, catchUpAt(t, prevTwo(t, "k-2025", "P4W", "P16W", ""), "P2Y"), "", "2026-01-01", "", ""),
		ws(t, prevTwo(t, "k-2026", "P8W", "P16W", "P26M"), "2026-01-01", "", "", ""),
	))
	birth, r1 := dayDate("2023-12-01"), qDose("r1", "2025-10-10")
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-01", birth, r1), unknownWith(used, false, capped("2026-01-31"), ask))
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-01", birth, r1), unknownWith(used, false, ask))

	// (5) and (6).
	cu := func(id string) ruleset.Series {
		return qSeries(t, id, "", "", "", []ruleset.DoseRule{rule(t, "P103W", "", "", ruleset.FromBirth, "P30M")})
	}
	snap := oneDiseaseSnapshot(nil,
		ws(t, catchUpAt(t, cu("cu-2025"), "P2Y"), "", "2026-01-01", "", ""),
		ws(t, cu("cu-2026"), "2026-01-01", "", "", ""),
	)
	e = newEngine(t, snap, warnCodes(snap)...)
	cuUsed := []string{"cu-2025"}
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-15", monthDate("2024-01")), engine.Assessment{
		Disease: "q", Block: engine.BlockNotYetScheduled, NextDose: nextDose(t, 1, "2026-01-21", "2026-07-31", "2026-08-07"), SeriesUsed: cuUsed, Estimated: true,
	})
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-15", monthDate("2024-01")), unknownWith(cuUsed, true, fullBirthDate))
	for _, eval := range []func(testing.TB, *engine.Engine, string, string, engine.RecalledDate, ...engine.DoseRecord) engine.Assessment{assessmentOf, assessmentWithout} {
		checkAssessment(t, eval(t, e, "q", "2025-12-15", monthDate("2023-12")), unknownWith(cuUsed, true, fullBirthDate, ask))
	}

	// (7) and (8).
	for _, c := range []struct {
		minAge string
		want   engine.Assessment
	}{
		{"P105W", engine.Assessment{Disease: "q", Block: engine.BlockNotYetScheduled, NextDose: nextDose(t, 1, "2026-02-04", "2026-07-31", "2026-08-07"),
			SeriesUsed: []string{"g"}, Estimated: true, Products: []string{"prod-d"}}},
		{"P100W", unknownWith([]string{"g"}, true, fullBirthDate)},
	} {
		c1 := catchUpAt(t, qSeries(t, "c", "prod-c", "P2Y", "", []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, "P2M")}), "P23M")
		snap := oneDiseaseSnapshot([]string{"prod-c", "prod-d"},
			qSeries(t, "g", "", "", "", []ruleset.DoseRule{rule(t, c.minAge, "", "", ruleset.FromBirth, "P30M")}),
			ws(t, c1, "", "2026-02-01", "", ""),
		)
		e := newEngine(t, snap, warnCodes(snap)...)
		checkAssessment(t, assessmentOf(t, e, "q", "2026-01-10", monthDate("2024-01")), c.want)
		checkAssessment(t, assessmentWithout(t, e, "q", "2026-01-10", monthDate("2024-01")), unknownWith([]string{"g"}, true, fullBirthDate))
	}

	// (9)
	snap = oneDiseaseSnapshot(nil,
		ws(t, catchUpAt(t, cu("cu-2025"), "P2Y"), "", "2026-02-01", "", ""),
		ws(t, cu("cu-2026"), "2026-02-01", "", "", ""),
	)
	e = newEngine(t, snap, warnCodes(snap)...)
	for _, eval := range []func(testing.TB, *engine.Engine, string, string, engine.RecalledDate, ...engine.DoseRecord) engine.Assessment{assessmentOf, assessmentWithout} {
		checkAssessment(t, eval(t, e, "q", "2025-12-15", monthDate("2024-01")), unknownWith(cuUsed, true, fullBirthDate))
	}
}

// TestLaterRunCatchUpTodayMergeFails (SAD §5.3 step 7 "Later segments"): when
// today is caught (SAD §5.3 step 7 "Later segments") and the merge then fails,
// the segment that holds today's own F decides: F_today before the first
// boundary run → today's catch-up ⚪ stands ([CATCH_UP_ASK_DOCTOR], or the
// oldest-birth-date catch-up guard [BIRTH_DATE_IMPRECISE{fullBirthDate}]);
// otherwise ⚪ [RULE_CHANGE_PENDING], built from the result before catch-up.
// Never both codes. k-2025 (until 2026-01-01): dose 2 minInterval P4W due
// previous + P12W, catchUpAfterAge P2Y; no series from then. Birth 2023-11-01
// (threshold 2025-11-01).
//   - r1 2025-11-20, today 2025-12-01: before catch-up {2, 12-18,
//     2026-02-12, 02-19}, caught at F = 12-18; the run at B = 01-01 is ⚪
//     NO_SERIES_IN_EFFECT, and F_today = 12-18 < B → ⚪
//     [CATCH_UP_ASK_DOCTOR], seriesUsed [k-2025], as without later runs.
//   - r1 2025-12-10, today 2025-12-20: before catch-up {2, 2026-01-07,
//     03-04, 03-11}, caught at F = 01-07; the run at B fails, and F_today =
//     01-07 ≥ B → ⚪ [RULE_CHANGE_PENDING], seriesUsed [k-2025]. Without
//     later runs: ⚪ [CATCH_UP_ASK_DOCTOR].
//
// The first boundary run decides, not the one that fails: as above, plus
// k-mid (the same doses, no catch-up age) from 2026-01-01 to 2026-02-01,
// nothing from then. r1 2025-12-10, today 2025-12-20: before catch-up {2,
// 2026-01-07, 03-04, 03-11}, caught at F = 01-07. 01-01 and 02-01 both lie
// in (today, O], so round 1 runs both: the run at 01-01 (k-mid) is clean,
// the run at 02-01 is ⚪ NO_SERIES_IN_EFFECT. F_today = 01-07 ≥ 01-01, the
// first boundary run → ⚪ [RULE_CHANGE_PENDING], seriesUsed [k-2025]: a
// dose on F_today falls under k-mid, which has no catch-up age. Comparing
// F_today with the failing run's 02-01 would keep CATCH_UP_ASK_DOCTOR.
//
// Every failure in the later-segment merge decides the same way, not only a run
// that is ⚪:
//   - The products trigger. Products prod-a and prod-b: k-a (prod-a, the
//     doses of k-2025, catchUpAfterAge P2Y, until 2026-01-01) and k-b
//     (prod-b, the same doses, no catch-up age, from then). r1 of prod-a on
//     2025-11-20, today 2025-12-01: today's run [k-a], {2, 12-18,
//     2026-02-12, 02-19}, products [prod-a], caught at F = 12-18. At B
//     prod-a has no series, so r1 falls through to every series: the run
//     [k-b] is clean with the same dates and offers prod-b only, so no
//     product is left. F_today = 12-18 < B → ⚪ [CATCH_UP_ASK_DOCTOR],
//     seriesUsed [k-a], as without later runs.
//   - F\* past Lim\*. k-2025 with maxAgeComplete P26M; k-2026 (from
//     2026-01-01): dose 2 minInterval P8W due previous + P12W. Birth
//     2023-11-05 (L = 2026-01-04, threshold 2025-11-05), r1 2025-11-20,
//     today 2025-12-01: before catch-up {2, 12-18, 01-04, 01-04} with
//     DUE_CAPPED_BY_MAX_AGE{2026-01-04}, caught at F = 12-18. O = 01-04 ≥ B;
//     the run at B is clean at E_B = r1 + 8w = 01-15, and e_B ≠ B, so E\* =
//     01-15, past Lim\* = 01-04 (a dose is given, so k-2025 counts): the
//     merge fails. F_today = 12-18 < B → ⚪ [DUE_CAPPED_BY_MAX_AGE{2026-01-04},
//     CATCH_UP_ASK_DOCTOR], seriesUsed [k-2025], as without later runs.
//
// The same two triggers with F_today ≥ B give ⚪ [RULE_CHANGE_PENDING],
// built from the result before catch-up:
//   - The products shape, r1 of prod-a on 2025-12-10, today 2025-12-20:
//     today's run [k-a], {2, 2026-01-07, 03-04, 03-11}, products [prod-a],
//     caught at F = 01-07. The run at B ([k-b]) is clean and offers prod-b
//     only, so no product is left. F_today = 01-07 ≥ B → ⚪
//     [RULE_CHANGE_PENDING], seriesUsed [k-a]. Without later runs: ⚪
//     [CATCH_UP_ASK_DOCTOR].
//   - The F\* past Lim\* shape, birth 2023-11-20 (limit 2026-01-20, L =
//     01-19, threshold 2025-11-20), r1 2025-12-10, today 2025-12-20: before
//     catch-up {2, 01-07, 01-19, 01-19} with
//     DUE_CAPPED_BY_MAX_AGE{2026-01-19}, caught at F = 01-07. O = 01-19 ≥
//     B; the run at B is clean at E_B = r1 + 8w = 02-04, and e_B ≠ B, so
//     E\* = 02-04, past Lim\* = 01-19: the merge fails. F_today = 01-07 ≥ B
//     → ⚪ [DUE_CAPPED_BY_MAX_AGE{2026-01-19}, RULE_CHANGE_PENDING],
//     seriesUsed [k-2025]. Without later runs: ⚪
//     [DUE_CAPPED_BY_MAX_AGE{2026-01-19}, CATCH_UP_ASK_DOCTOR].
//
// Today caught by the oldest-birth-date catch-up guard: today's catch-up ⚪ is
// then BIRTH_DATE_IMPRECISE{fullBirthDate}, and it is what stands. cu-2025: one
// dose, minAge P103W (721 days), due birth + P30M, catchUpAfterAge P2Y, until
// B; nothing from B on. No dose, birth month 2024-01, today 2025-12-15.
//   - B = 2026-02-01. b_late 01-31: {1, 2026-01-21, 07-31, 08-07}, F =
//     01-21 below its own threshold 2026-01-31 but at or after b_old + 2y =
//     01-01, so the guard catches it; the run at B is ⚪
//     NO_SERIES_IN_EFFECT, and F_today = 01-21 < B → its guard ⚪ stands.
//     b_old 01-01: {1, 2025-12-22, 2026-07-01, 07-08}, not caught; the run
//     at B fails → ⚪ [RULE_CHANGE_PENDING]. The ends disagree → ⚪
//     [BIRTH_DATE_IMPRECISE{fullBirthDate}, RULE_CHANGE_PENDING], est,
//     seriesUsed [cu-2025]. Without later runs: ⚪
//     [BIRTH_DATE_IMPRECISE{fullBirthDate}].
//   - B = 2026-01-01. b_late: guard caught at F = 01-21 ≥ B, the run at B
//     fails → ⚪ [RULE_CHANGE_PENDING] from the result before catch-up.
//     b_old: as above → ⚪ [RULE_CHANGE_PENDING]. Both ran B with no series,
//     so they agree → ⚪ [RULE_CHANGE_PENDING], est, seriesUsed [cu-2025].
//     Without later runs: ⚪ [BIRTH_DATE_IMPRECISE{fullBirthDate}].
func TestLaterRunCatchUpTodayMergeFails(t *testing.T) {
	t.Parallel()
	k2025 := catchUpAt(t, prevTwo(t, "k-2025", "P4W", "P12W", ""), "P2Y")
	snap := oneDiseaseSnapshot(nil, ws(t, k2025, "", "2026-01-01", "", ""))
	e := newEngine(t, snap, warnCodes(snap)...)
	birth, used := dayDate("2023-11-01"), []string{"k-2025"}
	r1 := qDose("r1", "2025-11-20")
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-01", birth, r1), unknownWith(used, false, askDoctor))
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-01", birth, r1), unknownWith(used, false, askDoctor))
	r1 = qDose("r1", "2025-12-10")
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-20", birth, r1), unknownWith(used, false, rulePending))
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-20", birth, r1), unknownWith(used, false, askDoctor))

	// The first boundary run decides.
	snap = oneDiseaseSnapshot(nil,
		ws(t, k2025, "", "2026-01-01", "", ""),
		ws(t, prevTwo(t, "k-mid", "P4W", "P12W", ""), "2026-01-01", "2026-02-01", "", ""),
	)
	e = newEngine(t, snap, warnCodes(snap)...)
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-20", birth, r1), unknownWith(used, false, rulePending))
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-20", birth, r1), unknownWith(used, false, askDoctor))

	// The products trigger.
	product := func(sr ruleset.Series, p string) ruleset.Series {
		sr.Product = new(p)
		return sr
	}
	snap = oneDiseaseSnapshot([]string{"prod-a", "prod-b"},
		ws(t, product(catchUpAt(t, prevTwo(t, "k-a", "P4W", "P12W", ""), "P2Y"), "prod-a"), "", "2026-01-01", "", ""),
		ws(t, product(prevTwo(t, "k-b", "P4W", "P12W", ""), "prod-b"), "2026-01-01", "", "", ""),
	)
	e = newEngine(t, snap, warnCodes(snap)...)
	ra := pqDose("r1", "2025-11-20", "prod-a")
	for _, eval := range []func(testing.TB, *engine.Engine, string, string, engine.RecalledDate, ...engine.DoseRecord) engine.Assessment{assessmentOf, assessmentWithout} {
		checkAssessment(t, eval(t, e, "q", "2025-12-01", birth, ra), unknownWith([]string{"k-a"}, false, askDoctor))
	}
	ra = pqDose("r1", "2025-12-10", "prod-a")
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-20", birth, ra), unknownWith([]string{"k-a"}, false, rulePending))
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-20", birth, ra), unknownWith([]string{"k-a"}, false, askDoctor))

	// F* past Lim*.
	snap = oneDiseaseSnapshot(nil,
		ws(t, catchUpAt(t, prevTwo(t, "k-2025", "P4W", "P12W", "P26M"), "P2Y"), "", "2026-01-01", "", ""),
		ws(t, prevTwo(t, "k-2026", "P8W", "P12W", ""), "2026-01-01", "", "", ""),
	)
	e = newEngine(t, snap, warnCodes(snap)...)
	r1 = qDose("r1", "2025-11-20")
	for _, eval := range []func(testing.TB, *engine.Engine, string, string, engine.RecalledDate, ...engine.DoseRecord) engine.Assessment{assessmentOf, assessmentWithout} {
		checkAssessment(t, eval(t, e, "q", "2025-12-01", dayDate("2023-11-05"), r1), unknownWith(used, false, capped("2026-01-04"), askDoctor))
	}
	r1 = qDose("r1", "2025-12-10")
	checkAssessment(t, assessmentOf(t, e, "q", "2025-12-20", dayDate("2023-11-20"), r1), unknownWith(used, false, capped("2026-01-19"), rulePending))
	checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-20", dayDate("2023-11-20"), r1), unknownWith(used, false, capped("2026-01-19"), askDoctor))

	// Today caught by the oldest-birth-date catch-up guard.
	cu := catchUpAt(t, qSeries(t, "cu-2025", "", "", "", []ruleset.DoseRule{rule(t, "P103W", "", "", ruleset.FromBirth, "P30M")}), "P2Y")
	for _, c := range []struct {
		until string
		want  engine.Assessment
	}{
		{"2026-02-01", unknownWith([]string{"cu-2025"}, true, fullBirthDate, rulePending)},
		{"2026-01-01", unknownWith([]string{"cu-2025"}, true, rulePending)},
	} {
		snap := oneDiseaseSnapshot(nil, ws(t, cu, "", c.until, "", ""))
		e := newEngine(t, snap, warnCodes(snap)...)
		checkAssessment(t, assessmentOf(t, e, "q", "2025-12-15", monthDate("2024-01")), c.want)
		checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-15", monthDate("2024-01")), unknownWith([]string{"cu-2025"}, true, fullBirthDate))
	}
}
