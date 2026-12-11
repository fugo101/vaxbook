package engine_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/fugo101/vaxbook/engine"
	"github.com/fugo101/vaxbook/ruleset"
)

// Engine tests of the no-dose limits over a split or open birth range
// (issue #84).

// laterBracketsSnapshot is a group q0 [P0D, q0max) and q1 [q0max, q1max),
// each with one dose of minAge P6W and the given due offset from birth.
func laterBracketsSnapshot(t testing.TB, q0max, q1max, due string) *ruleset.Snapshot {
	t.Helper()
	doses := []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, due)}
	return oneDiseaseSnapshot(nil,
		ws(t, qSeries(t, "q0", "", "", "", doses), "", "", "P0D", q0max),
		ws(t, qSeries(t, "q1", "", "", "", doses), "", "", q0max, q1max),
	)
}

// rejectedAt reports why a single dose on d is rejected for a person born
// on b, or "" when it is accepted.
func rejectedAt(t testing.TB, e *engine.Engine, b, d engine.Date) string {
	t.Helper()
	a := assessmentOf(t, e, "q", d.String(), dayDate(b.String()), doseOf("q", "r1", dayDate(d.String()), ""))
	for _, c := range []engine.ReasonCode{engine.ReasonDoseAfterMaxAge, engine.ReasonDoseInvalid, engine.ReasonDosePossiblyInvalid} {
		if hasCode(a, c) {
			return fmt.Sprintf("%s: %s", c, fmtAssessment(a))
		}
	}
	return ""
}

func fmtAssessment(a engine.Assessment) string {
	nd := "-"
	if a.NextDose != nil {
		nd = fmt.Sprintf("dose %d E %s Du %s O %s", a.NextDose.Number, a.NextDose.Earliest, a.NextDose.Due, a.NextDose.Overdue)
	}
	return fmt.Sprintf("%s%s %s seriesUsed %v products %v reasons %+v", a.Bucket, a.Block, nd, a.SeriesUsed, a.Products, a.Reasons)
}

// TestNoDoseLaterSubRangeDatesPastOlderGroupMax (SAD §5.3 steps 4 and 7,
// issue #84 PR78:3, Q196): birth 2028 (year), today 2029-07-25. q0
// is open when b + 17m > today, so the range splits at 2028-02-26: q1
// before it, q0 from it. The latest birth, 2028-12-31, gives E = b + 6w
// = 2029-02-11, due = b + 20m = 2030-08-31 and overdue = 2030-09-07.
// Both S and X for q0 give 2028-02-26 + 31m − 1 = 2030-09-25, so
// F = today leaves the dates uncapped. The older sub-range has last day
// 2028-01-01 + 31m − 1 = 2030-07-31, before q0's last day and overdue
// date. Step 4 gives ⚪ BIRTH_DATE_IMPRECISE{fullBirthDate} with q0,
// estimated and without a next dose. Either date would be rejected for
// births 2028-01-01 and 2028-01-31, whose exclusive group max is at or
// before 2030-08-31.
func TestNoDoseLaterSubRangeDatesPastOlderGroupMax(t *testing.T) {
	t.Parallel()
	s := laterBracketsSnapshot(t, "P17M", "P31M", "P20M")
	e := newEngine(t, s, ruleset.FirstDoseMinAgeAboveStartAge)
	got := assessmentOf(t, e, "q", "2029-07-25", engine.RecalledDate{Value: "2028", Precision: engine.Year})
	checkAssessment(t, got, engine.Assessment{
		Disease: "q", Bucket: engine.BucketUnknown, SeriesUsed: []string{"q0"}, Estimated: true,
		Reasons: []engine.Reason{fullBirthDate},
	})
	for _, b := range []string{"2028-01-01", "2028-01-31"} {
		for _, d := range []string{"2030-08-31", "2030-09-07"} {
			if why := rejectedAt(t, e, mustDate(t, b), mustDate(t, d)); !strings.HasPrefix(why, string(engine.ReasonDoseAfterMaxAge)+":") {
				t.Errorf("birth %s, dose %s: rejection %q, want DOSE_AFTER_MAX_AGE", b, d, why)
			}
		}
	}
}

// TestNoDoseNotCertainlyOutBeforeOpenBracket (SAD §5.3 step 7, issue #84
// PR78:2, Q197, Q198): c [P0D, P12M) with dose-1 minAge P15M, u
// [P12M, P18M) with maxAgeStart P13M, and w [P18M, —) with no limit.
// Birth 2024-01-01, today 2024-03-01: c is open but its F = 2025-04-01
// is past X_c = max(2024-12-31, u's own 2025-01-31) = 2025-01-31.
// w has no bound, and u's own limit is on or after max(today, u's entry
// 2025-01-01), so a later bracket can still accept dose 1. Limit^b_c,1
// is absent and the exact birth date gives ⚪
// BIRTH_DATE_IMPRECISE{fullBirthDate}, with no series or dates shown.
// A dose on 2025-07-01, w's entry at b + 18m, completes w.
func TestNoDoseNotCertainlyOutBeforeOpenBracket(t *testing.T) {
	t.Parallel()
	c := ws(t, qSeries(t, "c", "", "", "", []ruleset.DoseRule{rule(t, "P15M", "", "", ruleset.FromBirth, "P15M")}), "", "", "P0D", "P12M")
	u := ws(t, qSeries(t, "u", "", "P13M", "", []ruleset.DoseRule{rule(t, "P12M", "", "", ruleset.FromBirth, "P12M")}), "", "", "P12M", "P18M")
	w := ws(t, qSeries(t, "w", "", "", "", []ruleset.DoseRule{rule(t, "P18M", "", "", ruleset.FromBirth, "P18M")}), "", "", "P18M", "")
	e := newEngine(t, oneDiseaseSnapshot(nil, c, u, w),
		ruleset.DuePastBracketMax, ruleset.FirstDoseMinAgeAboveStartAge, ruleset.FirstDoseMinAgeDiffers, ruleset.FirstDoseMinAgeDiffers)
	got := assessmentOf(t, e, "q", "2024-03-01", dayDate("2024-01-01"))
	if got.Block == engine.BlockOutOfAge || hasCode(got, engine.ReasonOutOfAge) {
		t.Fatalf("certain OUT_OF_AGE although w can still be started: %s", fmtAssessment(got))
	}
	checkAssessment(t, got, engine.Assessment{Disease: "q", Bucket: engine.BucketUnknown, Reasons: []engine.Reason{fullBirthDate}})
	checkAssessment(t, assessmentOf(t, e, "q", "2025-07-01", dayDate("2024-01-01"), doseOf("q", "r1", dayDate("2025-07-01"), "")), engine.Assessment{
		Disease: "q", Bucket: engine.BucketComplete, SeriesUsed: []string{"w"}, Reasons: []engine.Reason{{Code: engine.ReasonComplete}},
	})
}

// TestNoDoseNotCertainlyOutBeforeLimitedBracket (SAD §5.3 step 7, issue
// #84 PR78:2, Q197, Q198): the PR78:2 shape without w. c [P0D, P12M) with dose-1
// minAge P15M, u [P12M, P18M) with maxAgeStart P13M and dose-1 minAge P12M.
// Birth 2024-01-01, today 2024-03-01: c's F = 2025-04-01 is past X_c =
// max(2024-12-31, u's own 2025-01-31) = 2025-01-31, so c is out. But u's
// own limit at b, 2025-01-31, is not before max(today, u's entry
// 2025-01-01), so u may still take dose 1, Limit^b_c,1 is absent and the
// removal is not certain: ⚪ BIRTH_DATE_IMPRECISE{fullBirthDate}, no
// seriesUsed. From 2025-01-01 the choice is u: due 2025-01-01, overdue
// 2025-01-08. A dose on 2025-01-15 completes u.
func TestNoDoseNotCertainlyOutBeforeLimitedBracket(t *testing.T) {
	t.Parallel()
	c := ws(t, qSeries(t, "c", "", "", "", []ruleset.DoseRule{rule(t, "P15M", "", "", ruleset.FromBirth, "P15M")}), "", "", "P0D", "P12M")
	u := ws(t, qSeries(t, "u", "", "P13M", "", []ruleset.DoseRule{rule(t, "P12M", "", "", ruleset.FromBirth, "P12M")}), "", "", "P12M", "P18M")
	e := newEngine(t, oneDiseaseSnapshot(nil, c, u),
		ruleset.DuePastBracketMax, ruleset.FirstDoseMinAgeAboveStartAge, ruleset.FirstDoseMinAgeDiffers)
	checkAssessment(t, assessmentOf(t, e, "q", "2024-03-01", dayDate("2024-01-01")),
		engine.Assessment{Disease: "q", Bucket: engine.BucketUnknown, Reasons: []engine.Reason{fullBirthDate}})
	got := assessmentOf(t, e, "q", "2025-01-01", dayDate("2024-01-01"))
	if got.Bucket != engine.BucketDue || got.NextDose == nil || got.NextDose.Due.String() != "2025-01-01" || got.NextDose.Overdue.String() != "2025-01-08" || !slices.Equal(got.SeriesUsed, []string{"u"}) {
		t.Errorf("2025-01-01: %s, want due under u, due 2025-01-01, overdue 2025-01-08", fmtAssessment(got))
	}
	checkAssessment(t, assessmentOf(t, e, "q", "2025-01-15", dayDate("2024-01-01"), doseOf("q", "r1", dayDate("2025-01-15"), "")), engine.Assessment{
		Disease: "q", Bucket: engine.BucketComplete, SeriesUsed: []string{"u"}, Reasons: []engine.Reason{{Code: engine.ReasonComplete}},
	})
}

// TestNoDoseExactBirthExcludesOutOfAgeCatchUp (Q108, Q197): on
// 2024-03-01, c's earliest date (2025-04-01) is past its limit at the
// exact birth date (2025-01-31). Although u can still take dose 1 within
// its own window, c's catch-up age must not mask y's dates. For y, birth
// + 6 weeks is 2024-02-12 and birth + 2 months is 2024-03-01, with a
// 7-day overdue buffer.
func TestNoDoseExactBirthExcludesOutOfAgeCatchUp(t *testing.T) {
	t.Parallel()
	c := oneDoseBracket(t, "c", "pa", "P0D", "P12M", "P15M", "P15M")
	c.CatchUpAfterAge = spanOf(t, "P1M")
	u := oneDoseBracket(t, "u", "pa", "P12M", "P18M", "P12M", "P12M")
	u.MaxAgeStart = spanOf(t, "P13M")
	y := qSeries(t, "y", "pb", "", "", []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, "P2M")})
	e := newEngine(t, oneDiseaseSnapshot([]string{"pa", "pb"}, c, u, y),
		ruleset.DuePastBracketMax, ruleset.FirstDoseMinAgeAboveStartAge, ruleset.FirstDoseMinAgeDiffers)
	checkAssessment(t, assessmentOf(t, e, "q", "2024-03-01", dayDate("2024-01-01")), engine.Assessment{
		Disease: "q", Bucket: engine.BucketDue, SeriesUsed: []string{"y"}, Products: []string{"pb"},
		NextDose: nextDose(t, 1, "2024-02-12", "2024-03-01", "2024-03-08"),
	})
}

// TestNoDoseRangeLastDayOfShownGroupsOnly (SAD §5.3 step 4, issue #84,
// PR78:3, Q196): step 4's last-day comparison reads only the product groups the
// later result shows. p-old (prod-p, maxAgeComplete P8W, valid to
// 2020-07-12) and q (prod-q, maxAgeComplete P9W), each one dose of minAge
// P6W due P2M; birth 2020-06 (month), today 2020-06-21, so b_late is
// 2020-06-21. At the older end the later run on 2020-07-12 narrows the
// products from prod-p and prod-q to prod-q, so the merged cap reads q
// alone (Q124 (a)). At the later end, p-old's last day b_old + 8w − 1 =
// 2020-07-26 is before F = 2020-06-21 + 6w = 2020-08-02, so only q
// remains. q's last day b_old + 9w − 1 = 2020-08-02 agrees at both ends.
// The range shows upcoming with q and prod-q, E = due = overdue =
// 2020-08-02 and DUE_CAPPED_BY_MAX_AGE{2020-08-02}.
func TestNoDoseRangeLastDayOfShownGroupsOnly(t *testing.T) {
	t.Parallel()
	one := func(id, product, maxComplete string) ruleset.Series {
		return qSeries(t, id, product, "", maxComplete, []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, "P2M")})
	}
	s := oneDiseaseSnapshot([]string{"prod-p", "prod-q"}, ws(t, one("p-old", "prod-p", "P8W"), "", "2020-07-12", "", ""), one("q", "prod-q", "P9W"))
	e := newEngine(t, s)
	got := assessmentOf(t, e, "q", "2020-06-21", monthDate("2020-06"))
	last := mustDate(t, "2020-08-02")
	if got.Bucket != engine.BucketUpcoming || got.NextDose == nil || got.NextDose.Earliest != last || got.NextDose.Due != last || got.NextDose.Overdue != last ||
		!slices.Equal(got.SeriesUsed, []string{"q"}) || !slices.Equal(got.Products, []string{"prod-q"}) || !slices.ContainsFunc(got.Reasons, func(r engine.Reason) bool {
		return r.Code == engine.ReasonDueCappedByMaxAge && r.Params.LastDay == last
	}) {
		t.Errorf("got %s, want upcoming q with prod-q, E, due and overdue 2020-08-02 and DUE_CAPPED_BY_MAX_AGE{2020-08-02}", fmtAssessment(got))
	}
}

// TestNoDoseRangeLastDayPerShownGroup (SAD §5.3 step 4, issue #84
// PR78:3, Q196): step 4's last-day comparison is made per product group. Group px is x0
// [P0D, P6M) and x1 [P6M, P31M), each one dose of minAge P6W due P30M; py
// is y (maxAgeComplete P30M, one dose of minAge P6W due P2M), in effect
// until 2029-01-01. Birth 2028-01 (month), today 2028-07-08: x0 is open from
// 2028-01-09, so the sub-ranges are [01-01, 01-08] (x1, y) and [01-09,
// 01-31] (x0, y). Today's run caps every evaluated date at y's last day
// b_old + 30m − 1 = 2030-06-30. The later run at 2029-01-01 has x1 alone,
// so the products narrow to px and the merged cap reads px only (Q124
// (a)): 2028-01-31 shows due 2030-07-31 and overdue 2030-08-07 under x0's
// 2030-08-08 (b_s 01-09 + 31m − 1), and 2028-01-01 shows 2030-07-01 and
// 2030-07-08 under x1's 2030-07-31 (b_s 01-01 + 31m − 1); every date is
// uncapped with the same later run, x1. Over both groups at once the last days are
// 2030-06-30 (y) at every date. In group px alone 2028-01-01's 2030-07-31 is
// strictly before 2028-01-31's 2030-08-08 and before the shown overdue
// 2030-08-07, so the results disagree: ⚪ BIRTH_DATE_IMPRECISE{fullBirthDate},
// no date or products shown, with estimated series [x0 y] and the two
// SAFEST_SERIES reasons. A px dose on 2030-08-07 is
// DOSE_AFTER_MAX_AGE{maxAgeStart} for births 2028-01-01 to 2028-01-07,
// whose exclusive group max is at or before 2030-08-07.
func TestNoDoseRangeLastDayPerShownGroup(t *testing.T) {
	t.Parallel()
	px := []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, "P30M")}
	s := oneDiseaseSnapshot([]string{"px", "py"},
		ws(t, qSeries(t, "x0", "px", "", "", px), "", "", "P0D", "P6M"),
		ws(t, qSeries(t, "x1", "px", "", "", px), "", "", "P6M", "P31M"),
		ws(t, qSeries(t, "y", "py", "", "P30M", []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, "P2M")}), "", "2029-01-01", "", ""),
	)
	e := newEngine(t, s, ruleset.FirstDoseMinAgeAboveStartAge)
	safest := func(x string) engine.Reason {
		return engine.Reason{Code: engine.ReasonSafestSeries, Params: engine.ReasonParams{Candidates: []engine.SeriesRef{{Product: "px", Series: x}, {Product: "py", Series: "y"}}}}
	}
	checkAssessment(t, assessmentOf(t, e, "q", "2028-07-08", monthDate("2028-01")), engine.Assessment{
		Disease: "q", Bucket: engine.BucketUnknown, SeriesUsed: []string{"x0", "y"}, Estimated: true,
		Reasons: []engine.Reason{fullBirthDate, safest("x0"), safest("x1")},
	})
	for _, b := range []string{"2028-01-01", "2028-01-07"} {
		a := assessmentOf(t, e, "q", "2030-08-07", dayDate(b), doseOf("q", "r1", dayDate("2030-08-07"), "px"))
		if !hasCode(a, engine.ReasonDoseAfterMaxAge) {
			t.Errorf("birth %s, px dose 2030-08-07: %s, want the DOSE_AFTER_MAX_AGE this test guards against", b, fmtAssessment(a))
		}
	}
}

// TestNoDoseBirthRangeSweep (SAD §5.3 steps 4 and 7, issue #84 PR78:3,
// Q196): the #68 triage sweep
// as a table. Each row is a group q0 [P0D, q0max) and q1 [q0max, q1max),
// one dose each with minAge P6W and the same due offset, at or past q0max.
// Births are the years 2027 and 2028 and the months 2028-01, 2028-02 and
// 2028-08; today steps through the window where the no-dose choice changes
// inside the range. Whenever the range shows a next dose, its due and
// overdue dates must be (a) on or before b_old + q1max − 1 day, the group
// max from the range's older end, and (b) accepted for a dose given on
// them at every birth day of the range (no DOSE_AFTER_MAX_AGE, DOSE_INVALID
// or DOSE_POSSIBLY_INVALID). Every row with q1max ≠ due + 1 must show a next
// dose for some input. The three rows with due 30m and q1max 31m show none:
// the later end's overdue date passes b_old + 31m − 1 for any month or year
// birth, so an unsplit range is ⚪ from a capped and an uncapped end and a
// split one by the older sub-range's last day.
func TestNoDoseBirthRangeSweep(t *testing.T) {
	t.Parallel()
	births := []engine.RecalledDate{
		{Value: "2027", Precision: engine.Year}, {Value: "2028", Precision: engine.Year},
		monthDate("2028-01"), monthDate("2028-02"), monthDate("2028-08"),
	}
	for _, q0max := range []int{6, 12, 17} {
		for _, due := range slices.Compact([]int{q0max, q0max + 1, q0max + 3, 30}) {
			for _, q1max := range slices.Compact([]int{q0max + 6, q0max + 14, 31}) {
				name := fmt.Sprintf("q0max=%dm due=%dm q1max=%dm", q0max, due, q1max)
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					s := laterBracketsSnapshot(t, fmt.Sprintf("P%dM", q0max), fmt.Sprintf("P%dM", q1max), fmt.Sprintf("P%dM", due))
					if rejects := ruleset.Rejects(ruleset.Validate(s)); len(rejects) > 0 {
						t.Fatalf("snapshot rejected: %v", rejects)
					}
					e, err := engine.New(s)
					if err != nil {
						t.Fatal(err)
					}
					shown := 0
					for _, birth := range births {
						lo, hi, _ := testPeriod(birth, mustDate(t, "2100-01-01"))
						step := 3
						if birth.Precision == engine.Year {
							step = 7
						}
						last := spanLimit(lo, spanOf(t, fmt.Sprintf("P%dM", q1max)))
						for today := lo.AddMonths(q0max).AddDays(-14); !today.After(hi.AddMonths(q1max)); today = today.AddDays(step) {
							a := assessmentOf(t, e, "q", today.String(), birth)
							if a.NextDose == nil {
								continue
							}
							shown++
							for _, d := range []engine.Date{a.NextDose.Due, a.NextDose.Overdue} {
								if last.exceededBy(d) {
									t.Fatalf("birth %s, today %s: shown %s is past the group max from %s (%s): %s", birth.Value, today, d, lo, last.day, fmtAssessment(a))
								}
								for b := lo; !b.After(hi) && !b.After(today); b = b.AddDays(1) {
									if why := rejectedAt(t, e, b, d); why != "" {
										t.Fatalf("birth %s, today %s: shown %s is rejected for birth day %s: %s\nrange %s", birth.Value, today, d, b, why, fmtAssessment(a))
									}
								}
							}
						}
					}
					t.Logf("%d inputs show a next dose", shown)
					if shown == 0 && q1max != due+1 {
						t.Errorf("no input shows a next dose")
					}
				})
			}
		}
	}
}
