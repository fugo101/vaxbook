package engine_test

import (
	"bytes"
	"maps"
	"slices"
	"testing"

	"github.com/fugo101/vaxbook/engine"
	"github.com/fugo101/vaxbook/ruleset"
)

// Issue #83: the oracles of TestPropertyNarrowingDoseDate,
// TestPropertyWindowsCoveringHistoryChangeNothing and
// TestPropertyLaterRunsNearToday read a possibly extra record (SAD §5.3
// step 2, issue #56) as the engine does. Each row is an input those
// properties failed on at 10× propertyRuns.

// switchHepb returns the hepb assessment of in on e, an illustrative-switch
// engine.
func switchHepb(t *testing.T, e *engine.Engine, s *ruleset.Snapshot, in engine.Input) engine.Assessment {
	t.Helper()
	out, _ := evaluate(t, e, s, in)
	a := pick(t, out, "hepb")
	checkAssessmentShape(t, "illustrative-switch", a)
	return a
}

// TestNarrowingSetsAsidePossiblyExtra (SAD §5.7 "Engine testing", issue #83
// (B)): illustrative-switch, birth 2011-01-27, today 2011-03-11, r2 hepb-mono
// dated 2011-02, r3 hexa on 2011-03-06. hepb-birth-dose sets a hepb-mono dose
// aside before birth + P1M = 2011-02-27; hepb-hexa dose 1 has minAge P6W, birth
// + 6w = 2011-03-10.
//   - Wide: r2's range [02-01, 02-28] straddles 02-27, so r2 is possibly
//     extra. C counts r2: r2 (≤ 02-28) and r3 (03-06) are each dose 1
//     before 03-10, DOSE_INVALID{minAge} #1 each, ⚪, k = 1. R removes r2:
//     r3 DOSE_INVALID{minAge} #1, ⚪, k = 1. Equal keys, both ⚪, no next
//     dose: the readings agree and C's assessment shows, estimated (r2 by
//     month), with no DOSE_POSSIBLY_EXTRA.
//   - Narrowed to 2011-02-24 < 02-27: r2 is certainly extra and set aside;
//     one run, R's: ⚪ [DOSE_INVALID r3 #1], not estimated.
//
// The uncounted keys go from {r2#1, r3#1} to {r3#1}; the oracle compares
// the narrowed result with the wide input without r2, which gives {r3#1}.
func TestNarrowingSetsAsidePossiblyExtra(t *testing.T) {
	t.Parallel()
	fx := fixture{name: "illustrative-switch", snap: loadSnapshot(t, "illustrative-switch"), engine: loadEngine(t, "illustrative-switch")}
	mono, hexa := "hepb-mono", "hexa"
	in := engine.Input{Today: mustDate(t, "2011-03-11"), Profile: engine.Profile{Birth: dayDate("2011-01-27")}, Doses: []engine.DoseRecord{
		{ID: "r2", Diseases: []string{"hepb"}, Product: &mono, Date: monthDate("2011-02")},
		{ID: "r3", Diseases: []string{"hepb"}, Product: &hexa, Date: dayDate("2011-03-06")},
	}}
	narrow := cloneInput(in)
	narrow.Doses[0].Date = dayDate("2011-02-24")
	want := func(est bool, reasons ...engine.Reason) engine.Assessment {
		return engine.Assessment{Disease: "hepb", Bucket: engine.BucketUnknown, SeriesUsed: []string{"hepb-hexa"}, Estimated: est, Reasons: reasons}
	}
	checkAssessment(t, switchHepb(t, fx.engine, fx.snap, in), want(true, invalidDose("r2", 1, engine.CheckMinAge), invalidDose("r3", 1, engine.CheckMinAge)))
	checkAssessment(t, switchHepb(t, fx.engine, fx.snap, narrow), want(false, invalidDose("r3", 1, engine.CheckMinAge)))
	if got := slices.Sorted(maps.Keys(setAside(fx.snap, in, narrow, "hepb"))); !slices.Equal(got, []string{"r2"}) {
		t.Errorf("setAside: got %v, want [r2]", got)
	}
	if got := checkNarrowedDose(t, fx, in, 0, mustDate(t, "2011-02-24")); got != 1 {
		t.Errorf("checkNarrowedDose: %d validity checks with a record set aside, want 1", got)
	}
}

// TestPossiblyExtraUnderSeriesWindow (SAD §5.3 step 2 "Readings agree", issue
// #83 (C)): illustrative-switch, birth 1992-11-04, today 1992-11-10, r1 hepb
// with no product on 1992-11-08. A record of unknown product is never certainly
// extra, and 11-08 is before birth + P1M = 12-04, so r1 is possibly extra.
//   - C counts r1 as hepb-hexa dose 1 before birth + 6w = 12-16:
//     DOSE_INVALID{minAge} #1, ⚪, no next dose, k = 1.
//   - R has no hepb dose: dose 1, earliest 12-16, due birth + 2m =
//     1993-01-04, overdue + 7 = 01-11, upcoming, k = 1.
//
// Windowless, the readings disagree (⚪ next to a definite R): ⚪
// [DOSE_INVALID r1 #1, DOSE_POSSIBLY_EXTRA r1]. R's today's run is a clean
// next dose, so CleanOverdues reports its overdue date 1993-01-11 (both
// readings reach the hook since #83).
//
// With hepb-hexa in effect 1992-03-11 to 1993-01-08 and nothing after, R's
// boundary lies in (today, 01-11], R's later run finds no series: R is ⚪
// RULE_CHANGE_PENDING with no next dose and k = 1. Two ⚪ readings with
// equal keys and no next dose agree (SAD §5.3 step 2), so C's assessment
// shows: ⚪ [DOSE_INVALID r1 #1], no DOSE_POSSIBLY_EXTRA. Settling r1 would
// show no date either way (hexa: C's ⚪; hepb-mono: R's ⚪). Switched off,
// the later runs leave the windowless result, so checkLaterRuns sees one
// result that the later runs made agree. With the window to 1993-01-12, the
// shortest the windows-covering property draws from O = 01-11, there is no
// later run and the output equals the windowless one.
func TestPossiblyExtraUnderSeriesWindow(t *testing.T) {
	t.Parallel()
	snap := loadSnapshot(t, "illustrative-switch")
	in := engine.Input{Today: mustDate(t, "1992-11-10"), Profile: engine.Profile{Birth: dayDate("1992-11-04")}, Doses: []engine.DoseRecord{
		{ID: "r1", Diseases: []string{"hepb"}, Date: dayDate("1992-11-08")},
	}}
	windowedTo := func(to string) (*ruleset.Snapshot, *engine.Engine) {
		v := cloneSnapshot(snap)
		i := slices.IndexFunc(v.Series, func(sr ruleset.Series) bool { return sr.ID == "hepb-hexa" })
		v.Series[i].ValidFrom, v.Series[i].ValidTo = rdate(mustDate(t, "1992-03-11")), rdate(mustDate(t, to))
		return v, newEngine(t, v, warnCodes(v)...)
	}
	invalid := invalidDose("r1", 1, engine.CheckMinAge)
	want := func(reasons ...engine.Reason) engine.Assessment {
		return engine.Assessment{Disease: "hepb", Bucket: engine.BucketUnknown, SeriesUsed: []string{"hepb-hexa"}, Reasons: reasons}
	}
	e := loadEngine(t, "illustrative-switch")
	checkAssessment(t, switchHepb(t, e, snap, in), want(invalid, possiblyExtra("r1")))
	overdues, err := engine.CleanOverdues(e, in)
	if err != nil {
		t.Fatal(err)
	}
	if got := overdues["hepb"]; !slices.Equal(got, []engine.Date{mustDate(t, "1993-01-11")}) {
		t.Errorf("CleanOverdues hepb: got %v, want [1993-01-11]", got)
	}

	v, ew := windowedTo("1993-01-08")
	checkAssessment(t, switchHepb(t, ew, v, in), want(invalid))
	off, err := engine.EvaluateWithoutLaterRuns(ew, in)
	if err != nil {
		t.Fatal(err)
	}
	checkAssessment(t, pick(t, off, "hepb"), want(invalid, possiblyExtra("r1")))
	if seen := checkLaterRuns(t, "possibly-extra-window", v, ew, in); seen.rejoined != 1 {
		t.Errorf("checkLaterRuns: %d results the later runs made agree, want 1", seen.rejoined)
	}

	vc, ec := windowedTo("1993-01-12")
	_, windowless := evaluate(t, e, snap, in)
	if _, got := evaluate(t, ec, vc, in); !bytes.Equal(got, windowless) {
		t.Errorf("a window to 1993-01-12 changed the output\nwindowless %s\nwindowed   %s", windowless, got)
	}
}
