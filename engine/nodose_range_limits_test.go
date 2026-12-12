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
// (issues #84 and #96).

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

// doseVerdict evaluates a single dose of product ("" for none) on d,
// today d, for a person born on b.
func doseVerdict(t testing.TB, e *engine.Engine, product string, b, d string) engine.Assessment {
	t.Helper()
	return assessmentOf(t, e, "q", d, dayDate(b), doseOf("q", "r1", dayDate(d), product))
}

// TestNoDoseRangeOlderDaysLackShownGroup (SAD §5.3 step 4, issue #96
// P1-b, Q234; the #96 rule set w3): the generic group is ga [P6M, P2Y)
// until 2025-05-13 and gb [P2Y, P5Y) until 2027-11-05; group px is xb
// [P3Y, P6Y), which ended on 2020-05-11, and xa [P6M, P3Y) from
// 2011-11-11. Birth 2018 (year), today 2021-04-03: px's last bracket today
// is xa, so px is closed for births up to 2018-04-03 (b + 3y ≤ today) and
// open after. The older sub-range keeps gb alone; the later one has gb and
// xa. The latest birth, 2018-12-31, shows 🔴 {1, E 2019-06-30, Du
// 2020-12-31, O 2021-01-07} with px: due is the later of gb's b + 2y and
// xa's b + 6m. Both sub-ranges show 🔴 with no cap, so before issue #96 they
// agreed and the range showed those dates with px. The older sub-range
// has no candidate of px, a product the later one shows, so the results
// disagree (Q234): ⚪ BIRTH_DATE_IMPRECISE{fullBirthDate} with the latest
// result's series [gb xa] and its SAFEST_SERIES, estimated, no next dose.
// A px dose on the shown overdue date 2021-01-07 is
// DOSE_AFTER_MAX_AGE{maxAgeStart} for birth 2018-01-01 (xa's last day
// 2020-12-31); on 2020-12-31 it completes xa's dose 1.
func TestNoDoseRangeOlderDaysLackShownGroup(t *testing.T) {
	t.Parallel()
	s := oneDiseaseSnapshot([]string{"px"},
		ws(t, qSeries(t, "ga", "", "", "", []ruleset.DoseRule{rule(t, "P6M", "", "", ruleset.FromBirth, "P6M"), rule(t, "", "P4W", "", ruleset.FromPreviousDose, "P2M")}), "", "2025-05-13", "P6M", "P2Y"),
		ws(t, qSeries(t, "gb", "", "", "", []ruleset.DoseRule{rule(t, "P6M", "", "", ruleset.FromBirth, "P2Y")}), "", "2027-11-05", "P2Y", "P5Y"),
		ws(t, qSeries(t, "xb", "px", "", "", []ruleset.DoseRule{rule(t, "P6M", "", "", ruleset.FromBirth, "P3Y")}), "", "2020-05-11", "P3Y", "P6Y"),
		ws(t, qSeries(t, "xa", "px", "", "", []ruleset.DoseRule{rule(t, "P6M", "", "", ruleset.FromBirth, "P6M"), rule(t, "", "P4W", "", ruleset.FromPreviousDose, "P3M")}), "2011-11-11", "", "P6M", "P3Y"),
	)
	e := newEngine(t, s)
	checkAssessment(t, assessmentOf(t, e, "q", "2021-04-03", engine.RecalledDate{Value: "2018", Precision: engine.Year}), engine.Assessment{
		Disease: "q", Bucket: engine.BucketUnknown, SeriesUsed: []string{"gb", "xa"}, Estimated: true,
		Reasons: []engine.Reason{fullBirthDate, {Code: engine.ReasonSafestSeries, Params: engine.ReasonParams{Candidates: []engine.SeriesRef{{Series: "gb"}, {Product: "px", Series: "xa"}}}}},
	})
	checkAssessment(t, doseVerdict(t, e, "px", "2018-01-01", "2021-01-07"), engine.Assessment{
		Disease: "q", Bucket: engine.BucketUnknown, SeriesUsed: []string{"xa"}, Reasons: []engine.Reason{afterMaxAge("r1", 1, engine.CheckMaxAgeStart)},
	})
	if a := doseVerdict(t, e, "px", "2018-01-01", "2020-12-31"); a.Bucket == engine.BucketUnknown || a.NextDose == nil || a.NextDose.Number != 2 {
		t.Errorf("birth 2018-01-01, px dose 2020-12-31: %s, want dose 1 of xa counted", fmtAssessment(a))
	}
}

// TestNoDoseRangeLaterSegmentNarrowsGroupMax (SAD §5.3 steps 4 and 7,
// issue #96 P1-c, Q234; the #96 rule set s4u and its #68 variant): group
// px is x0 [P0D, P6M), x1 [P6M, P31M) until cut, and x1b [P6M, max) from
// cut, each one dose of minAge P6W due from birth at due. Birth 2028-01
// (month), today 2028-07-08: births up to 2028-01-08 are in x1, later ones
// in x0. Every evaluated date's overdue date is past cut, so each one runs
// segment cut, where x1b judges the dose and px's last bracket max is
// max. The latest birth, 2028-01-31 (b_s 01-09), shows {1, E 2028-03-13,
// Du b + due, O Du + 7d} with px: x1b's group max from b_s, 01-09 + max −
// 1 day, is after O, so no run caps it. For the older sub-range (b_s
// 01-01) x1b's last day, 01-01 + max − 1 day, is before the shown overdue
// date and strictly before the later one's, so the results disagree: ⚪
// BIRTH_DATE_IMPRECISE{fullBirthDate}, series [x0], estimated. Before
// issue #96 the comparison read today's run only (x1's P31M) and showed
// the dates. For birth 2028-01-01 a px dose on the first day past x1b's
// max and on the shown overdue date is DOSE_AFTER_MAX_AGE{maxAgeStart},
// and on the last day it completes x1b.
//   - s4u: cut 2028-09-01, max P9M, due P8M: Du 2028-09-30, O 2028-10-07;
//     last day for 2028-01-01 2028-09-30, for b_s 01-09 2028-10-08.
//   - the #68 variant: cut 2029-01-01, max P25M, due P24M: Du 2030-01-31,
//     O 2030-02-07; last day for 2028-01-01 2030-01-31, for b_s 01-09
//     2030-02-08.
func TestNoDoseRangeLaterSegmentNarrowsGroupMax(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		cut, max, due       string
		last, past, overdue string
	}{
		{"2028-09-01", "P9M", "P8M", "2028-09-30", "2028-10-01", "2028-10-07"},
		{"2029-01-01", "P25M", "P24M", "2030-01-31", "2030-02-01", "2030-02-07"},
	} {
		doses := []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, c.due)}
		s := oneDiseaseSnapshot([]string{"px"},
			ws(t, qSeries(t, "x0", "px", "", "", doses), "", "", "P0D", "P6M"),
			ws(t, qSeries(t, "x1", "px", "", "", doses), "", c.cut, "P6M", "P31M"),
			ws(t, qSeries(t, "x1b", "px", "", "", doses), c.cut, "", "P6M", c.max),
		)
		e := newEngine(t, s, ruleset.FirstDoseMinAgeAboveStartAge)
		checkAssessment(t, assessmentOf(t, e, "q", "2028-07-08", monthDate("2028-01")), engine.Assessment{
			Disease: "q", Bucket: engine.BucketUnknown, SeriesUsed: []string{"x0"}, Estimated: true, Reasons: []engine.Reason{fullBirthDate},
		})
		for _, d := range []string{c.past, c.overdue} {
			checkAssessment(t, doseVerdict(t, e, "px", "2028-01-01", d), engine.Assessment{
				Disease: "q", Bucket: engine.BucketUnknown, SeriesUsed: []string{"x1b"}, Reasons: []engine.Reason{afterMaxAge("r1", 1, engine.CheckMaxAgeStart)},
			})
		}
		checkAssessment(t, doseVerdict(t, e, "px", "2028-01-01", c.last), engine.Assessment{
			Disease: "q", Bucket: engine.BucketComplete, SeriesUsed: []string{"x1b"}, Reasons: []engine.Reason{{Code: engine.ReasonComplete}},
		})
	}
}

// TestNoDoseRangeNoProductShownLacksGroup (SAD §5.3 step 4, issue #96,
// Q234, Q246): with no product shown every product group of the later
// result counts. Products px and py are both retired, so the no-dose
// candidates are every series (Q38) and no product is offered: x (px)
// [P0D, P12M) and y (py) [P0D, P5Y), one dose each of minAge P6W due P2M.
// Birth 2022 (year), today 2023-04-01: x is closed for births up to
// 2022-04-01, so the older sub-range has y alone. The latest birth shows
// 🔴 {1, E 2023-02-11, Du 2023-02-28, O 2023-03-07} with no product, and
// the older end 🔴 too. The older sub-range lacks group px, and the later
// result shows no product, so the results disagree: ⚪
// BIRTH_DATE_IMPRECISE{fullBirthDate}, series [x y], SAFEST_SERIES,
// estimated. A dose with no product on 2023-03-07 is ⚪ CHECK_PRODUCT_NAME
// for birth 2022-01-01 (x rejects it, y accepts it) and completes both
// series for birth 2022-06-30.
func TestNoDoseRangeNoProductShownLacksGroup(t *testing.T) {
	t.Parallel()
	doses := []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, "P2M")}
	s := oneDiseaseSnapshot([]string{"px", "py"},
		ws(t, qSeries(t, "x", "px", "", "", doses), "", "", "P0D", "P12M"),
		ws(t, qSeries(t, "y", "py", "", "", doses), "", "", "P0D", "P5Y"),
	)
	for i := range s.Products {
		s.Products[i].Retired = true
	}
	e := newEngine(t, s, ruleset.FirstDoseMinAgeAboveStartAge, ruleset.FirstDoseMinAgeAboveStartAge)
	safest := engine.Reason{Code: engine.ReasonSafestSeries, Params: engine.ReasonParams{Candidates: []engine.SeriesRef{{Product: "px", Series: "x"}, {Product: "py", Series: "y"}}}}
	checkAssessment(t, assessmentOf(t, e, "q", "2023-04-01", engine.RecalledDate{Value: "2022", Precision: engine.Year}), engine.Assessment{
		Disease: "q", Bucket: engine.BucketUnknown, SeriesUsed: []string{"x", "y"}, Estimated: true, Reasons: []engine.Reason{fullBirthDate, safest},
	})
	checkAssessment(t, doseVerdict(t, e, "", "2022-01-01", "2023-03-07"), engine.Assessment{
		Disease: "q", Bucket: engine.BucketUnknown, SeriesUsed: []string{"x", "y"}, Reasons: []engine.Reason{safest, {Code: engine.ReasonCheckProductName}},
	})
	checkAssessment(t, doseVerdict(t, e, "", "2022-06-30", "2023-03-07"), engine.Assessment{
		Disease: "q", Bucket: engine.BucketComplete, SeriesUsed: []string{"x", "y"}, Reasons: []engine.Reason{safest, {Code: engine.ReasonComplete}},
	})
}

// TestNoDoseRangeDroppedGroupLastDays (SAD §5.3 step 4, issue #84 Q196,
// issue #96): last days that are equal, or later at the earlier date, do
// not make results disagree, also in a product group whose product a later
// run drops (Q124 (a)). Group px is x0 [P0D, P9M) with maxAgeStart P14M
// and x1 [P9M, P18M) until 2027-07-01; g is generic with no bracket, and
// py, with no series of its own, is its product. Each series has one dose
// of minAge P6W, due from birth at P18M (x0, x1) or P17M (g). Birth
// 2026-06 (month), today 2027-03-08: births up to 2026-06-08 are in x1
// (b_s 06-01), later ones in x0 (b_s 06-09). Every evaluated date runs
// segment 2027-07-01, where px has no open bracket (x0 ends at 9m), so px
// drops out and the merged cap reads g alone: no cap. The latest birth
// shows notYetScheduled {1, E 2026-08-11, Du 2027-12-30, O 2028-01-06}
// with py. In group px the last day is 2027-07-31 (b_old + 14m − 1) at
// every date of the later sub-range and 2027-11-30 (b_s 06-01 + 18m − 1)
// in the older one: never strictly before the latest's, so the results
// agree and the range shows the latest result. A py dose falls under g,
// which has no limit.
func TestNoDoseRangeDroppedGroupLastDays(t *testing.T) {
	t.Parallel()
	one := func(due string) []ruleset.DoseRule {
		return []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, due)}
	}
	s := oneDiseaseSnapshot([]string{"px", "py"},
		ws(t, qSeries(t, "x0", "px", "P14M", "", one("P18M")), "", "", "P0D", "P9M"),
		ws(t, qSeries(t, "x1", "px", "", "", one("P18M")), "", "2027-07-01", "P9M", "P18M"),
		qSeries(t, "g", "", "", "", one("P17M")),
	)
	e := newEngine(t, s, ruleset.FirstDoseMinAgeAboveStartAge)
	checkAssessment(t, assessmentOf(t, e, "q", "2027-03-08", monthDate("2026-06")), engine.Assessment{
		Disease: "q", Block: engine.BlockNotYetScheduled, NextDose: nextDose(t, 1, "2026-08-11", "2027-12-30", "2028-01-06"),
		SeriesUsed: []string{"x0", "g"}, Products: []string{"py"}, Estimated: true,
		Reasons: []engine.Reason{{Code: engine.ReasonSafestSeries, Params: engine.ReasonParams{Candidates: []engine.SeriesRef{{Product: "px", Series: "x0"}, {Series: "g"}}}}},
	})
}

// TestNoDoseRangeLastDayFromShownEarliest (SAD §5.3 steps 4 and 7, issue
// #84 Q196): a group's last day switches from L_k to Lim at F = max(today,
// the later result's earliest date), as the cap does. Every series has
// maxAgeComplete P20M. Group px is x0 [P0D, P3M), dose 1 minAge P7M due
// P8M, dose 2 P10M after it, and x1 [P3M, P26M), dose 1 minAge P3M due
// P15M, dose 2 P8M after it; g is generic with no bracket, dose 1 minAge
// P6W due P14M, dose 2 P16M after it. Birth 2020 (year), today 2020-05-08,
// so the range ends at today: births up to 2020-02-08 are in x1, later ones
// in x0. b_old 2020-01-01 gives L_c = 2021-08-31 for every series. g's
// dose 1 must come by 2021-08-31 − 16m = 2020-04-30, before today, so every
// date is SERIES_MAY_NOT_COMPLETE{2021-08-31}. The latest birth, today,
// shows E = b + 7m = 2020-12-08, Du 2021-07-08 (g's b + 14m), O 2021-07-15.
// With F = 2020-12-08, px's last day at the older end is x1's L_k,
// 2021-08-31 − 8m = 2020-12-31, while at the latest it is x0's Lim
// 2021-08-31 (x0's L_k 2020-10-31 is before F). 2020-12-31 is strictly
// earlier and before the overdue date, so the results disagree: ⚪
// BIRTH_DATE_IMPRECISE{fullBirthDate}, the masked cap reason and both
// SAFEST_SERIES, series [x0 g], estimated. Taking F = today, or Lim
// always, would compare 2020-12-31 with 2020-10-31, or 2021-08-31 with
// 2021-08-31, and show the dates.
func TestNoDoseRangeLastDayFromShownEarliest(t *testing.T) {
	t.Parallel()
	two := func(minAge, due, gap string) []ruleset.DoseRule {
		return []ruleset.DoseRule{rule(t, minAge, "", "", ruleset.FromBirth, due), rule(t, "", gap, "", ruleset.FromPreviousDose, gap)}
	}
	s := oneDiseaseSnapshot([]string{"px"},
		ws(t, qSeries(t, "x0", "px", "", "P20M", two("P7M", "P8M", "P10M")), "", "", "P0D", "P3M"),
		ws(t, qSeries(t, "x1", "px", "", "P20M", two("P3M", "P15M", "P8M")), "", "", "P3M", "P26M"),
		qSeries(t, "g", "", "", "P20M", two("P6W", "P14M", "P16M")),
	)
	e := newEngine(t, s, ruleset.DuePastBracketMax, ruleset.FirstDoseMinAgeAboveStartAge, ruleset.FirstDoseMinAgeDiffers)
	safest := func(x string) engine.Reason {
		return engine.Reason{Code: engine.ReasonSafestSeries, Params: engine.ReasonParams{Candidates: []engine.SeriesRef{{Product: "px", Series: x}, {Series: "g"}}}}
	}
	mayNot := engine.Reason{Code: engine.ReasonSeriesMayNotComplete, Params: engine.ReasonParams{LastDay: mustDate(t, "2021-08-31")}}
	checkAssessment(t, assessmentOf(t, e, "q", "2020-05-08", engine.RecalledDate{Value: "2020", Precision: engine.Year}), engine.Assessment{
		Disease: "q", Bucket: engine.BucketUnknown, SeriesUsed: []string{"x0", "g"}, Estimated: true,
		Reasons: []engine.Reason{fullBirthDate, safest("x0"), mayNot, safest("x1")},
	})
}

// TestNoDoseRangeLaterRunLimitsPerGroup (SAD §5.3 steps 4 and 7, issue
// #96, Q247): a later run's limits count only in their own product group.
// Group px is x0 [P0D, P9M) with maxAgeComplete P11M and x1n [P9M, P11M)
// from 2023-04-23; g is generic with no bracket, and py, with no series of
// its own, is its product. Each series has one dose of minAge P6W, due
// from birth at P5M (x0), P3M (x1n) or P13M (g). Birth 2022 (year), today
// 2023-03-03: births up to 2022-06-03 have g alone and show a next dose
// with py and no cap; later births have x0 and g, capped by an age limit
// (DUE_CAPPED_BY_MAX_AGE), the latest notYetScheduled {1, E 2023-02-11,
// Du = O 2023-09-29} with px and py. The classes differ, so the range is ⚪
// BIRTH_DATE_IMPRECISE, series [g]. No result is outOfAge or has an
// age-limit reason (ageLimit), and no group's last day is earlier at an
// older date, so the hint is birthMonth. Reading px's later-run limits
// (x1n's bracket max) in g's group would give the older dates an earlier
// last day there, and the hint would be fullBirthDate.
func TestNoDoseRangeLaterRunLimitsPerGroup(t *testing.T) {
	t.Parallel()
	one := func(due string) []ruleset.DoseRule {
		return []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, due)}
	}
	s := oneDiseaseSnapshot([]string{"px", "py"},
		ws(t, qSeries(t, "x0", "px", "", "P11M", one("P5M")), "", "", "P0D", "P9M"),
		ws(t, qSeries(t, "x1n", "px", "", "", one("P3M")), "2023-04-23", "", "P9M", "P11M"),
		qSeries(t, "g", "", "", "", one("P13M")),
	)
	e := newEngine(t, s, ruleset.FirstDoseMinAgeAboveStartAge)
	checkAssessment(t, assessmentOf(t, e, "q", "2023-03-03", engine.RecalledDate{Value: "2022", Precision: engine.Year}), engine.Assessment{
		Disease: "q", Bucket: engine.BucketUnknown, SeriesUsed: []string{"g"}, Estimated: true,
		Reasons: []engine.Reason{{Code: engine.ReasonBirthDateImprecise, Params: engine.ReasonParams{Hint: engine.HintBirthMonth}}},
	})
}

// TestNoDoseRangeLaterSegmentMovesGroup (SAD §5.3 steps 4 and 7, issue
// #96, Q253): the s4u shape of TestNoDoseRangeLaterSegmentNarrowsGroupMax,
// but at the cut px's doses move to another product group (A2). Each
// series has one dose of minAge P6W due from birth at P8M.
//   - own to generic: px is x0 [P0D, P6M) and x1 [P6M, P31M) until
//     2028-09-01; from then px has no series of its own, and the generic
//     g0n [P0D, P6M) and g1n [P6M, P9M) offer it.
//   - generic to own: the generic gx0 [P0D, P6M) and gx1 [P6M, P31M) offer
//     px until 2028-09-01; from then px is x0n [P0D, P6M) and x1n [P6M,
//     P9M).
//
// Birth 2028-01 (month), today 2028-07-08: births up to 2028-01-08 are in
// the upper bracket today, later ones in the lower. Every evaluated date
// runs segment 2028-09-01, where a px dose falls under the group that
// takes over, whose last bracket max is P9M. The latest birth, 2028-01-31
// (b_s 01-09), shows {1, E 2028-03-13, Du 2028-09-30, O 2028-10-07} with
// px. That group has no candidate in today's run, so only the later run
// holds its last day: 2028-09-30 for the older sub-range (b_s 01-01),
// before the shown overdue date and strictly before the later one's
// 2028-10-08. The results disagree: ⚪ BIRTH_DATE_IMPRECISE{fullBirthDate}
// with the latest result's series, estimated. Comparing only the groups of
// today's run showed the dates. For birth 2028-01-01 a px dose on
// 2028-10-01 or on the shown overdue date is DOSE_AFTER_MAX_AGE{maxAgeStart}
// under the upper bracket that takes over, and on 2028-09-30 it completes
// it.
func TestNoDoseRangeLaterSegmentMovesGroup(t *testing.T) {
	t.Parallel()
	doses := []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, "P8M")}
	const cut = "2028-09-01"
	for _, c := range []struct {
		name        string
		series      []ruleset.Series
		used, upper string
	}{
		{"own to generic", []ruleset.Series{
			ws(t, qSeries(t, "x0", "px", "", "", doses), "", cut, "P0D", "P6M"),
			ws(t, qSeries(t, "x1", "px", "", "", doses), "", cut, "P6M", "P31M"),
			ws(t, qSeries(t, "g0n", "", "", "", doses), cut, "", "P0D", "P6M"),
			ws(t, qSeries(t, "g1n", "", "", "", doses), cut, "", "P6M", "P9M"),
		}, "x0", "g1n"},
		{"generic to own", []ruleset.Series{
			ws(t, qSeries(t, "gx0", "", "", "", doses), "", cut, "P0D", "P6M"),
			ws(t, qSeries(t, "gx1", "", "", "", doses), "", cut, "P6M", "P31M"),
			ws(t, qSeries(t, "x0n", "px", "", "", doses), cut, "", "P0D", "P6M"),
			ws(t, qSeries(t, "x1n", "px", "", "", doses), cut, "", "P6M", "P9M"),
		}, "gx0", "x1n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s := oneDiseaseSnapshot([]string{"px"}, c.series...)
			e := newEngine(t, s, ruleset.FirstDoseMinAgeAboveStartAge, ruleset.FirstDoseMinAgeAboveStartAge)
			checkAssessment(t, assessmentOf(t, e, "q", "2028-07-08", monthDate("2028-01")), engine.Assessment{
				Disease: "q", Bucket: engine.BucketUnknown, SeriesUsed: []string{c.used}, Estimated: true, Reasons: []engine.Reason{fullBirthDate},
			})
			for _, d := range []string{"2028-10-01", "2028-10-07"} {
				checkAssessment(t, doseVerdict(t, e, "px", "2028-01-01", d), engine.Assessment{
					Disease: "q", Bucket: engine.BucketUnknown, SeriesUsed: []string{c.upper}, Reasons: []engine.Reason{afterMaxAge("r1", 1, engine.CheckMaxAgeStart)},
				})
			}
			checkAssessment(t, doseVerdict(t, e, "px", "2028-01-01", "2028-09-30"), engine.Assessment{
				Disease: "q", Bucket: engine.BucketComplete, SeriesUsed: []string{c.upper}, Reasons: []engine.Reason{{Code: engine.ReasonComplete}},
			})
		})
	}
}

// TestNoDoseRangeLaterRunGroupOffersNoShownProduct (SAD §5.3 steps 4 and
// 7, issue #96, Q253): a later run's product group counts only when its
// series offers a product the later result shows. Group px is x0 [P0D,
// P6M) and x1 [P6M, P31M) until 2028-09-01; from then the generic g1n
// [P6M, P9M) follows x1, but px keeps x0 there, so g1n offers no product.
// py is y [P0D, open). Each series has one dose of minAge P6W due from
// birth at P8M. Birth 2028-01 (month), today 2028-07-08: births up to
// 2028-01-08 are in x1 today, later ones in x0. At 2028-09-01 no px
// bracket is open at any birth date of the range, so the run drops px and
// the range shows the latest result: 🟡 {1, E 2028-03-13, Du 2028-09-30, O
// 2028-10-07} with py, series [x0 y]. g1n's last day for the older
// sub-range (b_s 01-01), 2028-09-30, is before the shown overdue date, but
// a py dose falls under y, which no birth date of the range has closed:
// comparing g1n's group too would make the range ⚪ for nothing. A py dose
// on the shown overdue date completes y for birth 2028-01-01.
func TestNoDoseRangeLaterRunGroupOffersNoShownProduct(t *testing.T) {
	t.Parallel()
	doses := []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, "P8M")}
	s := oneDiseaseSnapshot([]string{"px", "py"},
		ws(t, qSeries(t, "x0", "px", "", "", doses), "", "", "P0D", "P6M"),
		ws(t, qSeries(t, "x1", "px", "", "", doses), "", "2028-09-01", "P6M", "P31M"),
		ws(t, qSeries(t, "g1n", "", "", "", doses), "2028-09-01", "", "P6M", "P9M"),
		ws(t, qSeries(t, "y", "py", "", "", doses), "", "", "P0D", ""),
	)
	e := newEngine(t, s, ruleset.FirstDoseMinAgeAboveStartAge, ruleset.FirstDoseMinAgeAboveStartAge)
	checkAssessment(t, assessmentOf(t, e, "q", "2028-07-08", monthDate("2028-01")), engine.Assessment{
		Disease: "q", Bucket: engine.BucketUpcoming, NextDose: nextDose(t, 1, "2028-03-13", "2028-09-30", "2028-10-07"),
		SeriesUsed: []string{"x0", "y"}, Products: []string{"py"}, Estimated: true,
		Reasons: []engine.Reason{{Code: engine.ReasonSafestSeries, Params: engine.ReasonParams{Candidates: []engine.SeriesRef{{Product: "px", Series: "x0"}, {Product: "py", Series: "y"}}}}},
	})
	checkAssessment(t, doseVerdict(t, e, "py", "2028-01-01", "2028-10-07"), engine.Assessment{
		Disease: "q", Bucket: engine.BucketComplete, SeriesUsed: []string{"y"}, Reasons: []engine.Reason{{Code: engine.ReasonComplete}},
	})
}
