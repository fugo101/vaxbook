package engine_test

import (
	"testing"

	"github.com/fugo101/vaxbook/engine"
	"github.com/fugo101/vaxbook/ruleset"
)

// Engine tests of the later runs outside the goldens (issue #36, S4d): next
// dose dates checked against each later validity segment that starts by the
// overdue date (SAD §5.3 step 7, EQ26, Q97 (b), Q104 (a), Q110, Q112). Each
// expected output is derived by hand from the spec and #36. "Without" is
// the same input with the later runs switched off for the call
// (engine.EvaluateWithoutLaterRuns), which is S4c's output. In-test
// snapshots are generic, and the series of one disease form one group with
// disjoint windows and no startAge, unless stated. Dose 1 is minAge P6W due
// birth + P2M unless stated.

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
//   - The run at B's step 7 is evaluated at B (Q104 (a)): c-2026's
//     maxAgeComplete P84W (588 days, limit 2025-12-23), which lies in [E,
//     B). At B, F_B = max(B, 12-18) = B is past it → ⚪
//     [RULE_CHANGE_PENDING], seriesUsed [c-2025]. Evaluated at today it
//     would be F = 12-18 ≤ 12-23, a clean capped run, and the merge would
//     give 🟡 {2, 2025-12-18, 2025-12-23, 2025-12-23} with
//     DUE_CAPPED_BY_MAX_AGE{2025-12-23}. Without: 🟡 {2, 2025-12-18,
//     2026-01-15, 2026-01-22}.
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

// TestLaterRunProductsEmptyToday (Q122 (b)): when today's products list is
// empty and some later run's candidates at k offer products, the result is
// as under Otherwise (In scope 1, Merge › Products). A dose with no product
// is judged against every series in effect on its day, so a shown date
// with no product named would go unchecked against the series a later
// segment adds. Products prod-a (retired) and prod-b. a-old (prod-a, until
// 2027-11-05): one dose, minAge P6W due birth + P10W; from 2027-11-05 a-new
// (prod-a), the same with minAge P8W, and b (prod-b), the same as a-old.
// Birth 2027-10-15 (6w = 11-26, 8w = 12-10, 10w = 12-24), no dose.
//   - Today 2027-11-01 only a-old is in effect; its product is retired, so
//     the no-dose choice falls back to every series (Q38): [a-old], no
//     products → {1, 11-26, 12-24, 12-31}, 🟡 (Du > today + 30 days). B =
//     11-05 ≤ O.
//   - The run at B: the non-retired choice is [b], which offers prod-b: {1,
//     11-26, 12-24, 12-31}, clean. Today's list is empty and the run offers
//     a product → ⚪ [RULE_CHANGE_PENDING], seriesUsed [a-old], no next dose.
//
// Before Q122 and without later runs: 🟡 {1, 2027-11-26, 2027-12-24,
// 2027-12-31}, seriesUsed [a-old], no products; a dose with no product on
// 11-26 then meets a-new and is DOSE_INVALID{minAge}.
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

// TestLaterRunIdenticalSegments ("Identical re-issue at B"): a boundary
// whose two segments have the same rules (every series has a Q109 twin in
// the other) gets no run.
//   - Bracketed: x [6w, 2y), one dose due birth + P2Y; y [2y, —), one dose
//     due birth + P30M. Birth 2024-01-01, no dose, today 2025-12-29. The
//     windowless snapshot gives 🟠 due {1, 2024-02-12, 2026-01-01,
//     2026-01-08}, seriesUsed [x]. With y, or x, copied from 2026-01-03
//     (the original until then) → the same. A run at 01-03 would choose y
//     by the age at B and give notYetScheduled {1, 2024-02-12, 2026-07-01,
//     2026-07-08}.
//   - A catch-up twin: k (dose 2 minInterval P4W due previous + P12W,
//     catchUpAfterAge P2Y), copied as k-v2 from 2026-01-01. Birth
//     2023-12-20, r1 2025-11-10, today 2025-11-20 → 🟡 {2, 2025-12-08,
//     2026-02-02, 2026-02-09}, seriesUsed [k], as without the copy. Under
//     Q110 (a) a run at 01-01 would give the same output (it is caught at
//     F_B = B and joins the merge, and F* = 12-08 is in k's segment), so
//     the output alone does not pin the skip here.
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

// TestLaterRunBracketClosesBeforeB ("Bracket closes before B"): as
// TestLaterRunIdenticalSegments' bracketed case, but y ends on 2026-01-03
// and y2 ([2y, —), from then) is due birth + P31M. The run at 01-03
// chooses y2 by the age at B (Q104 (a)): {1, 2024-02-12, 2026-08-01,
// 2026-08-08}; e_B = B and today's e < B, so E\* = 2024-02-12; Du\* =
// 08-01 is past today + 6 months → notYetScheduled {1, 2024-02-12,
// 2026-08-01, 2026-08-08}, seriesUsed [x]. On 2026-01-01 the engine shows
// the same dates with seriesUsed [y] (today's y, then y2 at 01-03).
// Without: 🟠 due {1, 2024-02-12, 2026-01-01, 2026-01-08}.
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

// TestLaterRunCatchUpInTodaysSegment ("Catch-up in today's segment",
// Q112 (a)): k-2025 (until 2026-01-01): dose 2 minInterval P4W due
// previous + P12W, catchUpAfterAge P2Y; k-2026 (from then): minInterval
// P8W, no catchUpAfterAge. Birth 2023-12-01 (threshold 2025-12-01), r1
// 2025-10-10.
//   - Today 2025-11-01: today's run {2, 11-07, 2026-01-02, 2026-01-09}; the
//     run at B gives E_B = 12-05 ≤ B, so E\* = 11-07, in k-2025's segment,
//     below its threshold → 🟡 {2, 2025-11-07, 2026-01-02, 2026-01-09},
//     seriesUsed [k-2025]. The same on 11-30 (Du > today + 30 days).
//   - Today 2025-12-01: today's own catch-up → ⚪ [CATCH_UP_ASK_DOCTOR].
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
}

// TestLaterRunCatchUpFromLaterRun ("Catch-up from a later run"): n-old
// (until 2025-12-01): dose 2 minInterval P12W due previous + P16W, no
// catchUpAfterAge; n-new (from 2025-12-01): minInterval P4W,
// catchUpAfterAge P2Y. r1 2025-10-10, today 2025-11-01. Today's run gives
// {2, 2026-01-02, 2026-01-30, 2026-02-06}; today's own first day is past
// B, so E\* comes from the run at B: max(B, r1 + 4w) = 12-01.
//   - Birth 2023-11-15 (threshold 2025-11-15): the run at B is caught itself
//     (F_B = 12-01) and joins (Q110 (a)); F\* = 12-01 lies in n-new's
//     segment, past its threshold → ⚪ [CATCH_UP_ASK_DOCTOR], seriesUsed
//     [n-old]. Without: 🟡 {2, 2026-01-02, 2026-01-30, 2026-02-06}.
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

// TestLaterRunCatchUpInLaterRun ("Catch-up in a later run", Q110 (a)):
// n2-old (until 2026-01-01): dose 2 minInterval P4W due previous + P12W, no
// catchUpAfterAge; n2-new (from then): the same with catchUpAfterAge P2Y.
// Birth 2023-12-20 (threshold 2025-12-20), r1 2025-11-10. Today's run gives
// {2, 2025-12-08, 2026-02-02, 2026-02-09}; the run at B is ⚪
// CATCH_UP_ASK_DOCTOR at F_B = B and joins; F\* = max(today, 12-08) lies
// in n2-old's segment, which has no catch-up age → 🟡 {2, 2025-12-08,
// 2026-02-02, 2026-02-09}, seriesUsed [n2-old], on 2025-11-20, 12-20 and
// 12-31; on 2026-01-01 ⚪ [CATCH_UP_ASK_DOCTOR], seriesUsed [n2-new].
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

// TestLaterRunCatchUpGuardOnMergedDates ("Catch-up guard on the merged
// dates", Q108): cu-2025 (until 2026-01-01): one dose, minAge P103W (721
// days), due birth + P30M, no catch-up age; cu-2026 (from then): the same
// with catchUpAfterAge P2Y. No dose, today 2025-12-15.
//   - Birth month 2024-01. At b_late 01-31 today's run gives {1,
//     2026-01-21, 2026-07-31, 2026-08-07}; the run at B fires its own b_old
//     guard and joins (Q110); F\* = 01-21 lies in cu-2026's segment, before
//     b + 2y = 2026-01-31 but past b_old + 2y = 2026-01-01 →
//     BIRTH_DATE_IMPRECISE{fullBirthDate}. At b_old, F\* = 12-22 lies in
//     cu-2025's segment → clean. → ⚪ [BIRTH_DATE_IMPRECISE{fullBirthDate}],
//     est, seriesUsed [cu-2025]. Without: notYetScheduled {1, 2026-01-21,
//     2026-07-31, 2026-08-07}, est.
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

// TestLaterRunCatchUpDoubtOnMergedDates: the catch-up check on the merged
// dates reads the candidates at k and the doubt list (Q108 and its
// extension) of the run whose segment contains F\* (In scope 1, Catch-up on
// the merged dates). Products prod-c and prod-d. Generic g (no window): one
// dose, minAge P105W (735 days), due birth + P30M. c (prod-c, from
// 2026-01-01): one dose, minAge P6W due birth + P2M, maxAgeStart P2Y,
// catchUpAfterAge P23M. Birth month 2024-01, no dose, today 2025-12-15.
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

// TestLaterRunNoBirthDate ("No birth date"): nb-2025 (until 2026-01-01):
// dose 2 minInterval P4W due previous + P8W; nb-2026 (from then): the same
// with catchUpAfterAge P2Y. No birth date, so the run at B stops on
// NO_BIRTH_DATE (S4c In scope 5); that stop has no dates and does not join
// under Q110.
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

// TestLaterRunFactsAsOfToday ("Facts as of today", Q104 (a)):
// minimal-effective-dating, birth 2025-09-01, ed r1 in 2025-12, today
// 2025-12-20 (R = [12-01, 12-20]). Today's run: E = R.Hi + 4w = 2026-01-17,
// Du = 01-17, O = 01-24, est. The run at B keeps R as of today, so E_B =
// R.Hi + 8w = 02-14 → 🟡 {2, 2026-02-14, 2026-02-14, 2026-02-21}, est,
// seriesUsed [ed-2025]. Under Q104 (b) (R widened to [12-01, 12-31]) it
// would be {2, 2026-02-25, …}. Without: 🟡 {2, 2026-01-17, 2026-01-17,
// 2026-01-24}, est.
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

// TestLaterRunPossibleVersion ("Possible version in the run at B", Q93):
// bracketed x [6w, 2y) (doses 2 and 3 minInterval P4W due previous + P4W)
// and y [2y, —) (one dose), both until 2026-01-01; z (from 2026-01-01, no
// bracket) is x with dose 2 minInterval P8W due previous + P8W. r1
// 2025-11-15, r2 2025-12-15, today 2025-12-20.
//   - Birth month 2023-11: the age at r1 straddles 2y, so today x (most
//     doses) is kept with AGE_AT_START_UNCERTAIN{x, y}; today's run gives
//     {3, 2026-01-12, 01-12, 01-19}. In the run at B, z fails r2 (30 days <
//     8w) definitely; x only possibly holds dose 1 (2y + 14d at b_old), so
//     it softens the failure to DOSE_POSSIBLY_INVALID; Q96 excludes y → ⚪
//     [AGE_AT_START_UNCERTAIN{x, y}, RULE_CHANGE_PENDING], est, seriesUsed
//     [x]. Without: 🟡 {3, 2026-01-12, 2026-01-12, 2026-01-19}, est, with
//     AGE_AT_START_UNCERTAIN.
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

// TestLaterRunStepFourRuns (Q123 (a)): step 4's agreement key also holds
// each evaluated birth date's later runs, the boundary of each run and the
// candidate series it used, so dates whose later runs differ disagree and
// give ⚪ BIRTH_DATE_IMPRECISE{fullBirthDate}; dates alone still never make
// results differ. One dose each: w (until 2026-02-15, no bracket) minAge
// P50W due birth + P50W; from 2026-02-15, x [6w, 1y) minAge P6W due birth
// + P2M and y [1y, —) minAge P56W due birth + P56W. Birth month 2025-02,
// no dose, today 2025-12-01. Today's choice is w alone, one sub-range.
//   - 02-01: {1, 2026-01-17, 01-17, 01-24}, O < B, no run, 🟡.
//   - 02-28: {1, 2026-02-13, 02-13, 02-20}, O ≥ B. The run at B chooses x
//     (b + 1y = 2026-02-28 > B), whose dates lie in 2025, so e_B = B and
//     today's e = 02-13 < B: E\* = 02-13, Du\* = 02-13, O\* = 02-20, 🟡.
//   - The split at B (x open at B iff b + 1y > B, c = 02-16) adds 02-15
//     ({1, 01-31, 01-31, 02-07}) and 02-16 ({1, 02-01, 02-01, 02-08}),
//     both with O < B, no run, 🟡.
//
// Only 02-28 ran B → ⚪ [BIRTH_DATE_IMPRECISE{fullBirthDate}], est,
// seriesUsed [w]. Before Q123 the dates agreed on the latest's: 🟡 {1,
// 2026-02-13, 2026-02-13, 2026-02-20}, est; for a birth date of 2025-02-15
// a dose on 2026-02-15 (age 1y, so y) is DOSE_INVALID{minAge}.
//
// Two dates that ran the same B with different series disagree too. w with
// minAge P52W due birth + P52W, and the boundary on 2026-02-01 (x open at B
// iff b + 1y > B, c = 02-02):
//   - 02-01: {1, 2026-01-31, 01-31, 02-07}; the run at B chooses y (age 1y
//     at B): E_B = Du_B = 56w@b = 02-28, O_B = 03-07, e_B = 02-28 → {1,
//     2026-02-28, 02-28, 03-07}, 🟡.
//   - 02-28: {1, 2026-02-27, 02-27, 03-06}; the run at B chooses x, e_B = B,
//     today's e = 02-27 is not before B, so E\* = B → {1, 2026-02-01, 02-27,
//     03-06}, 🟡. The split adds c = 02-02: {1, 02-01, 02-01, 02-08}, run
//     at B with x, E\* = B → {1, 2026-02-01, 02-01, 02-08}, 🟡.
//
// → ⚪ [BIRTH_DATE_IMPRECISE{fullBirthDate}], est, seriesUsed [w]. Before
// Q123: 🟡 {1, 2026-02-01, 2026-02-27, 2026-03-06}, est; for a birth date
// of 2025-02-01 a dose on 2026-02-01 (age 1y, so y) is DOSE_INVALID{minAge}.
// With the later runs switched off both cases show today's latest dates.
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
			ws(t, one("y", "P56W", "P56W"), c.b, "", "P1Y", ""),
		)
		e := newEngine(t, snap, warnCodes(snap)...)
		month, used := monthDate("2025-02"), []string{"w"}
		checkAssessment(t, assessmentOf(t, e, "q", "2025-12-01", month), unknownWith(used, true, fullBirthDate))
		checkAssessment(t, assessmentWithout(t, e, "q", "2025-12-01", month), upcoming(t, used, true, nextDose(t, 1, c.e, c.due, c.over)))
	}
}
