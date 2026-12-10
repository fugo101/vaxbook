package engine_test

import (
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/fugo101/vaxbook/engine"
	"github.com/fugo101/vaxbook/ruleset"
)

// Issue #61, Q152–Q156 (SAD §5.3 steps 2, 5, 7 and 8). Rule windows
// are in-test variants so the fixtures and goldens stay unchanged (Q157).

// splitRule ends id at cut and appends a successor with any requested change.
func splitRule(t *testing.T, id, cut string, change func(*ruleset.Rule)) func(*ruleset.Snapshot) {
	t.Helper()
	return func(s *ruleset.Snapshot) {
		r := ruleIn(t, s, id)
		r.ValidTo = rulesetDate(t, cut)
		successor := *r
		successor.ID, successor.ValidFrom, successor.ValidTo = id+"-2", r.ValidTo, nil
		if change != nil {
			change(&successor)
		}
		s.Rules = append(s.Rules, successor)
	}
}

// datedBoosterInput moves the last dose of the every-N golden to 2024.
func datedBoosterInput(t *testing.T) engine.Input {
	t.Helper()
	in := goldenInput(t, "booster-every-n-overdue")
	for i := range in.Doses {
		if in.Doses[i].ID == "t4" {
			in.Doses[i].Date = dayDate("2024-06-01")
		}
	}
	return in
}

func datedBoosterAssessment(t *testing.T) engine.Assessment {
	t.Helper()
	return at(t, "tetanus", engine.BucketComplete, nextDose(t, 5, "2029-06-01", "2034-06-01", "2034-06-08"),
		tetUsed, false, completeR, boosterDue)
}

// checkRuleRuns checks the whole assessment with and without later runs.
func checkRuleRuns(t *testing.T, e *engine.Engine, in engine.Input, want, without engine.Assessment) {
	t.Helper()
	checkAssessment(t, pick(t, historyOutput(t, e, in), want.Disease), want)
	out, err := engine.EvaluateWithoutLaterRuns(e, in)
	if err != nil {
		t.Fatal(err)
	}
	checkAssessment(t, pick(t, out, without.Disease), without)
}

// TestBoosterSuccessorChecked covers PR49:6d and PR49:4 (step 8, Q155).
// With last dose 2024-06-01, P10Y and P5Y give E = 2029-06-01,
// Du = 2034-06-01 and O = 2034-06-08, so the 2028 boundary is checked.
// P2Y with P1Y changes E to 2025-06-01 and Du to 2026-06-01, and P20Y
// changes Du to 2044-06-01. Both move O to seven days after the new Du.
// Ending the series and rule leaves no booster at B. These three mask
// today's dates; an identical successor agrees and keeps all of them.
func TestBoosterSuccessorChecked(t *testing.T) {
	t.Parallel()
	const cut = "2028-01-01"
	in, shown := datedBoosterInput(t), datedBoosterAssessment(t)
	masked := unknownAt("tetanus", tetUsed, false, completeR, boosterDue, rulePending)
	for _, tc := range []struct {
		name   string
		mutate func(*ruleset.Snapshot)
		want   engine.Assessment
	}{
		{"P2Y", splitRule(t, "tetanus-booster", cut, func(r *ruleset.Rule) {
			r.Every, r.MinInterval = spanOf(t, "P2Y"), spanOf(t, "P1Y")
		}), masked},
		{"P20Y", splitRule(t, "tetanus-booster", cut, func(r *ruleset.Rule) {
			r.Every = spanOf(t, "P20Y")
		}), masked},
		{"no successor", func(s *ruleset.Snapshot) {
			s.Series[0].ValidTo = rulesetDate(t, cut)
			ruleIn(t, s, "tetanus-booster").ValidTo = s.Series[0].ValidTo
		}, masked},
		{"identical successor", splitRule(t, "tetanus-booster", cut, nil), shown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := ruleVariant(t, "illustrative-boosters", tc.mutate, ruleset.RuleValidityBounded)
			checkRuleRuns(t, e, in, tc.want, shown)
		})
	}
}

// TestBoosterSuccessorAfterReissuedSeries pins afterSeries by ID (Q153).
// At B the copy still has three doses, the same records complete it, and
// its own rule gives dose 5 at last + 5y, last + 10y, and Du + 7d.
// Step 8 keeps today's seriesUsed and dates because both boosters agree.
func TestBoosterSuccessorAfterReissuedSeries(t *testing.T) {
	t.Parallel()
	const cut = "2028-01-01"
	e := ruleVariant(t, "illustrative-boosters", func(s *ruleset.Snapshot) {
		s.Series[0].ValidTo = rulesetDate(t, cut)
		successor := s.Series[0]
		successor.ID, successor.ValidFrom, successor.ValidTo = "tetanus-primary-2028", s.Series[0].ValidTo, nil
		s.Series = append(s.Series, successor)
		splitRule(t, "tetanus-booster", cut, func(r *ruleset.Rule) { r.AfterSeries = successor.ID })(s)
	}, ruleset.RuleValidityBounded)
	want := datedBoosterAssessment(t)
	checkRuleRuns(t, e, datedBoosterInput(t), want, want)
}

// TestBoosterLaterBoundaryRange pins (today, O] (step 8, Q155). A P20Y
// successor at O or tomorrow changes Du from 2034-06-01 to 2044-06-01,
// masking the dates; at O + 1 it is beyond the check. On today the P20Y
// rule supplies Du directly and O is seven days later, with E unchanged.
func TestBoosterLaterBoundaryRange(t *testing.T) {
	t.Parallel()
	in, shown := datedBoosterInput(t), datedBoosterAssessment(t)
	masked := unknownAt("tetanus", tetUsed, false, completeR, boosterDue, rulePending)
	fromToday := at(t, "tetanus", engine.BucketComplete, nextDose(t, 5, "2029-06-01", "2044-06-01", "2044-06-08"),
		tetUsed, false, completeR, boosterDue)
	for _, tc := range []struct {
		name, cut     string
		want, without engine.Assessment
	}{
		{"at overdue", "2034-06-08", masked, shown},
		{"after overdue", "2034-06-09", shown, shown},
		{"tomorrow", "2026-06-02", masked, shown},
		{"today", "2026-06-01", fromToday, fromToday},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := ruleVariant(t, "illustrative-boosters", splitRule(t, "tetanus-booster", tc.cut, func(r *ruleset.Rule) {
				r.Every = spanOf(t, "P20Y")
			}), ruleset.RuleValidityBounded)
			checkRuleRuns(t, e, in, tc.want, tc.without)
		})
	}
}

// TestSeasonalBoosterSuccessor uses the facts date in both runs (Q155).
// E = 2024-10-15 + 4w = 2024-11-12. The first season starting after f1
// and ending after today (2025-12-01) starts 2026-09-01 and ends
// 2026-12-01, even when B is that end date. Moving the season start to
// 10-01 changes Du, so step 8 masks the dates.
func TestSeasonalBoosterSuccessor(t *testing.T) {
	t.Parallel()
	in := goldenInput(t, "f13-seasonal-booster-next-season")
	shown := at(t, "flu", engine.BucketComplete, nextDose(t, 2, "2024-11-12", "2026-09-01", "2026-12-01"),
		fluUsed, false, completeR, boosterDue)
	for _, tc := range []struct {
		name, cut string
		change    func(*ruleset.Rule)
		want      engine.Assessment
	}{
		{"identical within season", "2026-10-01", nil, shown},
		{"identical at season end", "2026-12-01", nil, shown},
		{"shifted start", "2026-10-01", func(r *ruleset.Rule) {
			r.SeasonWindow = &ruleset.SeasonWindow{From: ruleset.MonthDay{Month: 10, Day: 1}, To: ruleset.MonthDay{Month: 12, Day: 1}}
		}, unknownAt("flu", fluUsed, false, completeR, boosterDue, rulePending)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := ruleVariant(t, "illustrative-boosters", splitRule(t, "flu-season", tc.cut, tc.change), ruleset.RuleValidityBounded)
			checkRuleRuns(t, e, in, tc.want, shown)
		})
	}
}

// TestTreatAsDueBoosterSuccessor uses a level-4 third dose (step 8, Q155).
// treatAsDue gives dose 4, E = Du = today and O = 06-08. An identical
// rule at 06-05 uses those dates. Without treatAsDue the later run has
// no dates and masks today's booster, unless the change is after O.
func TestTreatAsDueBoosterSuccessor(t *testing.T) {
	t.Parallel()
	in := goldenInput(t, "booster-treat-as-due-level-4")
	shown := at(t, "tetanus", engine.BucketDue, nextDose(t, 4, "2026-06-01", "2026-06-01", "2026-06-08"),
		tetUsed, true, completeR, boosterDue)
	drop := func(r *ruleset.Rule) { r.OnLastDoseUnknown = nil }
	for _, tc := range []struct {
		name, cut string
		change    func(*ruleset.Rule)
		want      engine.Assessment
	}{
		{"identical", "2026-06-05", nil, shown},
		{"drops treatAsDue", "2026-06-05", drop, unknownAt("tetanus", tetUsed, true, completeR, boosterDue, rulePending)},
		{"drops treatAsDue after overdue", "2026-06-09", drop, shown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := ruleVariant(t, "illustrative-boosters", splitRule(t, "tetanus-booster", tc.cut, tc.change), ruleset.RuleValidityBounded)
			checkRuleRuns(t, e, in, tc.want, shown)
		})
	}
}

// TestHistoryBoosterSuccessor pins the history path (step 8, Q156).
// Three primary doses give number 4 and today + 7d gives O = 06-22.
// The identical successor agrees, and a cut on 06-23 is outside reach.
// A missing treatAsDue, a 14-day buffer (O = 06-29), or a two-dose
// primary (number 3) keeps the NOT_ENTERED result and both diseases
// pending. Flu has no treatAsDue in any case.
func TestHistoryBoosterSuccessor(t *testing.T) {
	t.Parallel()
	in := goldenInput(t, "booster-treat-as-due-adult-not-entered")
	tetanus := at(t, "tetanus", engine.BucketDue, nextDose(t, 4, "2026-06-15", "2026-06-15", "2026-06-22"),
		tetUsed, true, boosterDue)
	flu := unknownAt("flu", fluUsed, false, notEnteredV)
	shown := engine.Output{
		RuleSetVersion: "illustrative-boosters-s6", Today: in.Today,
		Assessments: []engine.Assessment{tetanus, flu}, HistoryIncompletePending: []string{"flu"},
	}
	masked := shown
	masked.Assessments = []engine.Assessment{unknownAt("tetanus", tetUsed, false, notEnteredV), flu}
	masked.HistoryIncompletePending = []string{"tetanus", "flu"}
	checkOutput := func(t *testing.T, got, want engine.Output) {
		t.Helper()
		if got.RuleSetVersion != want.RuleSetVersion || got.Today != want.Today || len(got.Assessments) != len(want.Assessments) {
			t.Fatalf("output header or assessments: got %+v, want %+v", got, want)
		}
		for i, a := range got.Assessments {
			checkAssessment(t, a, want.Assessments[i])
		}
		checkPending(t, got, want.HistoryIncompletePending...)
	}
	drop := func(r *ruleset.Rule) { r.OnLastDoseUnknown = nil }
	for _, tc := range []struct {
		name   string
		mutate func(*ruleset.Snapshot)
		want   engine.Output
	}{
		{"identical", splitRule(t, "tetanus-booster", "2026-06-20", nil), shown},
		{"drops treatAsDue", splitRule(t, "tetanus-booster", "2026-06-20", drop), masked},
		{"longer buffer", splitRule(t, "tetanus-booster", "2026-06-20", func(r *ruleset.Rule) { r.Buffer = spanOf(t, "P14D") }), masked},
		{"drops treatAsDue after overdue", splitRule(t, "tetanus-booster", "2026-06-23", drop), shown},
		{"shorter series", func(s *ruleset.Snapshot) {
			const cut = "2026-06-20"
			s.Series[0].ValidTo = rulesetDate(t, cut)
			successor := s.Series[0]
			successor.ID, successor.ValidFrom, successor.ValidTo = "tetanus-primary-2", s.Series[0].ValidTo, nil
			successor.Plans = slices.Clone(successor.Plans)
			successor.Plans[0].Doses = successor.Plans[0].Doses[:2]
			s.Series = append(s.Series, successor)
			splitRule(t, "tetanus-booster", cut, func(r *ruleset.Rule) { r.AfterSeries = successor.ID })(s)
		}, masked},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := ruleVariant(t, "illustrative-boosters", tc.mutate, ruleset.RuleValidityBounded)
			checkOutput(t, historyOutput(t, e, in), tc.want)
			without, err := engine.EvaluateWithoutLaterRuns(e, in)
			if err != nil {
				t.Fatal(err)
			}
			checkOutput(t, without, shown)
		})
	}
}

// TestExtraDoseJudgedOnDoseDate covers PR49:6c (step 2, Q152). m1 is
// before birth + 1m (02-01), so the rule in effect on 01-01 or today
// removes it, leaving three hexa doses. The rule remains applied for
// suspension. If neither date qualifies, m1 fails the 6w minimum at
// dose 1 (02-12). Without h3, an undated m1 may be extra or float into
// position 3 and complete the series. A January m1 only partly in the
// window may be extra or fail the same minimum. Both readings disagree:
// removing m1 leaves dose 3 at h2 + 4w (04-29), due 05-01, overdue 05-08.
func TestExtraDoseJudgedOnDoseDate(t *testing.T) {
	t.Parallel()
	in := goldenInput(t, "f13-hepb-birth-dose-6in1-complete")
	complete := at(t, "hepb", engine.BucketComplete, nil, hexaUsed, false, completeR)
	invalid := invalidDose("m1", 1, engine.CheckMinAge)
	extra := engine.Reason{Code: engine.ReasonDosePossiblyExtra, Params: engine.ReasonParams{Dose: "m1"}}
	overdue := at(t, "hepb", engine.BucketOverdue, nextDose(t, 3, "2026-04-29", "2026-05-01", "2026-05-08"), hexaUsed, true)
	overdue.Products = []string{"hexa"}
	for _, tc := range []struct {
		name, from, to string
		suspend        bool
		recall         *engine.RecalledDate // when set, also drop h3
		want           engine.Assessment
	}{
		{name: "ended", to: "2026-06-01", want: complete},
		{name: "ended and suspended", to: "2026-06-01", suspend: true,
			want: unknownAt("hepb", hexaUsed, false, completeR, engine.Reason{Code: engine.ReasonSuspended})},
		{name: "in effect today", from: "2026-02-01", want: complete},
		{name: "outside both dates", from: "2026-02-01", to: "2026-06-01",
			want: unknownAt("hepb", hexaUsed, false, switched, invalid, completeR)},
		{name: "undated with ended rule", to: "2026-06-01", recall: &unknownDate,
			want: unknownAt("hepb", hexaUsed, true, completeR, extra)},
		{name: "month only partly in window", to: "2026-01-15", recall: new(monthDate("2026-01")),
			want: unknownAt("hepb", hexaUsed, true, invalid, extra)},
		{name: "month wholly in unbounded window", recall: new(monthDate("2026-01")), want: overdue},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := switchRuleWindow(t, "hepb-birth-dose", tc.from, tc.to, nil)
			input := in
			if tc.suspend {
				input = suspendRule(input, "hepb-birth-dose")
			}
			if tc.recall != nil {
				input.Doses = slices.Clone(input.Doses[:3])
				input.Doses[0].Date = *tc.recall
			}
			checkAssessment(t, pick(t, historyOutput(t, e, input), "hepb"), tc.want)
		})
	}
}

// switchRuleWindow applies the bounds and checks the finite-end author's Warn.
func switchRuleWindow(t *testing.T, id, from, to string, change func(*ruleset.Rule)) *engine.Engine {
	t.Helper()
	var warns []ruleset.ProblemCode
	if to != "" {
		warns = []ruleset.ProblemCode{ruleset.RuleValidityBounded}
	}
	return ruleVariant(t, "illustrative-switch", func(s *ruleset.Snapshot) {
		r := ruleIn(t, s, id)
		if from != "" {
			r.ValidFrom = rulesetDate(t, from)
		}
		if to != "" {
			r.ValidTo = rulesetDate(t, to)
		}
		if change != nil {
			change(r)
		}
	}, warns...)
}

// TestExtraDoseLaterRun checks a 3m additional-dose limit (steps 2 and 7,
// Q152). With m1 counted, h1 is dose 2 and dose 3 has E = h1 + 4w,
// Du = birth + 4m and O = 05-08; both products trigger SWITCHED_PRODUCT.
// With m1 removed, h1 is dose 1 and dose 2 has E = Du = h1 + 4w and
// O = 04-19. A 04-01 start removes m1 at B; a 04-01 end keeps m1 extra
// only if its date 02-15 was inside the window. A 05-09 start is past O.
func TestExtraDoseLaterRun(t *testing.T) {
	t.Parallel()
	in := engine.Input{
		Today: mustDate(t, "2026-03-20"), Profile: engine.Profile{Birth: dayDate("2026-01-01")},
		Doses: []engine.DoseRecord{
			doseOf("hepb", "m1", dayDate("2026-02-15"), "hepb-mono"),
			doseOf("hepb", "h1", dayDate("2026-03-15"), "hexa"),
		},
	}
	counted := at(t, "hepb", engine.BucketUpcoming, nextDose(t, 3, "2026-04-12", "2026-05-01", "2026-05-08"),
		hexaUsed, false, switched)
	removed := at(t, "hepb", engine.BucketUpcoming, nextDose(t, 2, "2026-04-12", "2026-04-12", "2026-04-19"), hexaUsed, false)
	counted.Products, removed.Products = []string{"hexa"}, []string{"hexa"}
	for _, tc := range []struct {
		name, from, to string
		want, without  engine.Assessment
	}{
		{"starts before overdue", "2026-04-01", "", unknownAt("hepb", hexaUsed, false, switched, rulePending), counted},
		{"ends and holds dose date", "", "2026-04-01", removed, removed},
		{"ends and misses dose date", "2026-02-20", "2026-04-01", unknownAt("hepb", hexaUsed, false, rulePending), removed},
		{"starts after overdue", "2026-05-09", "", counted, counted},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := switchRuleWindow(t, "hepb-birth-dose", tc.from, tc.to, func(r *ruleset.Rule) { r.MaxAgeAtDose = spanOf(t, "P3M") })
			checkRuleRuns(t, e, in, tc.want, tc.without)
		})
	}
}

// TestSameProductJudgedOnDoseDate covers step 5 (Q152). The two rota
// products give both candidates and dose 3 needs rotateq. E = 05-01
// + 4w, Du = 01-01 + 6m, O = Du + 7d. An end after r1 (03-01)
// makes the rule apply; an end on r1 excludes both doses. With r1
// undated it can float last, masking dose 3, and can be in the rule's
// window only if the end is after the earliest birth date (01-01).
func TestSameProductJudgedOnDoseDate(t *testing.T) {
	t.Parallel()
	in := goldenInput(t, "f13-rotarix-rotateq-switched-product")
	noSwitch := at(t, "rota", engine.BucketDue, nextDose(t, 3, "2026-05-29", "2026-07-01", "2026-07-08"),
		rotaBoth, false, rotaSafest)
	noSwitch.Products = []string{"rotateq"}
	withSwitch := noSwitch
	withSwitch.Reasons = []engine.Reason{rotaSafest, switched}
	unknownLast := engine.Reason{Code: engine.ReasonPreviousDoseDateUnknown, Params: engine.ReasonParams{Dose: "r1"}}
	for _, tc := range []struct {
		name, to string
		undated  bool
		want     engine.Assessment
	}{
		{"ends today", "2026-06-01", false, withSwitch},
		{"only r1 in window", "2026-03-02", false, withSwitch},
		{"neither record in window", "2026-03-01", false, noSwitch},
		{"undated end at birth", "2026-01-01", true, unknownAt("rota", rotaBoth, true, rotaSafest, unknownLast)},
		{"undated end after birth", "2026-01-02", true, unknownAt("rota", rotaBoth, true, rotaSafest, switched, unknownLast)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := switchRuleWindow(t, "rota-same-product", "", tc.to, nil)
			input := in
			if tc.undated {
				input.Doses = slices.Clone(input.Doses)
				input.Doses[0].Date = unknownDate
			}
			checkAssessment(t, pick(t, historyOutput(t, e, input), "rota"), tc.want)
		})
	}
}

// TestLaterRulesLinear checks the record cost of the later runs (SAD §5.3
// steps 7 and 8, Q152, Q155). All added tetanus records precede t4, so its
// booster stays due 10y after 2024-06-01 on both sides of the cut. The
// added hepb-mono records are dated before birth + 3m and in the rule's
// window, so h1 is dose 1 both today and at B and the next dose stays 2.
func TestLaterRulesLinear(t *testing.T) {
	t.Parallel()
	if testing.Short() || runtime.GOOS == "js" {
		t.Skip("timing test")
	}
	booster := ruleVariant(t, "illustrative-boosters", splitRule(t, "tetanus-booster", "2028-01-01", nil), ruleset.RuleValidityBounded)
	first, due := mustDate(t, "2001-01-01"), mustDate(t, "2034-06-01")
	base := datedBoosterInput(t)
	assertLinear(t, 2000, func(n int) time.Duration {
		in := base
		in.Doses = make([]engine.DoseRecord, 0, len(base.Doses)+n)
		in.Doses = append(in.Doses, base.Doses...)
		for i := range n {
			in.Doses = append(in.Doses, doseOf("tetanus", fmt.Sprintf("b%05d", i), dayDate(first.AddDays(i%8000).String()), ""))
		}
		began := time.Now()
		out, err := booster.Evaluate(in)
		elapsed := time.Since(began)
		if err != nil {
			t.Fatal(err)
		}
		if a := pick(t, out, "tetanus"); a.NextDose == nil || a.NextDose.Due != due {
			t.Fatalf("tetanus: %+v, want booster due %s", a, due)
		}
		return elapsed
	})
	extra := switchRuleWindow(t, "hepb-birth-dose", "", "2026-04-01", func(r *ruleset.Rule) { r.MaxAgeAtDose = spanOf(t, "P3M") })
	firstMono, today := mustDate(t, "2026-01-02"), mustDate(t, "2026-03-20")
	assertLinear(t, 20000, func(n int) time.Duration {
		in := engine.Input{
			Today: today, Profile: engine.Profile{Birth: dayDate("2026-01-01")},
			Doses: make([]engine.DoseRecord, 0, n+1),
		}
		in.Doses = append(in.Doses, doseOf("hepb", "h1", dayDate("2026-03-15"), "hexa"))
		for i := range n {
			in.Doses = append(in.Doses, doseOf("hepb", fmt.Sprintf("m%05d", i), dayDate(firstMono.AddDays(i%40).String()), "hepb-mono"))
		}
		began := time.Now()
		out, err := extra.Evaluate(in)
		elapsed := time.Since(began)
		if err != nil {
			t.Fatal(err)
		}
		if a := pick(t, out, "hepb"); a.NextDose == nil || a.NextDose.Number != 2 {
			t.Fatalf("hepb: %+v, want next dose 2", a)
		}
		return elapsed
	})
}
