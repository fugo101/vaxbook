package engine_test

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/fugo101/vaxbook/engine"
	"github.com/fugo101/vaxbook/ruleset"
)

// Property tests of the later runs (issue #36, S4d): the result with the
// later runs compared with the same input evaluated with them switched off
// (engine.EvaluateWithoutLaterRuns, S4c's output), on the windowed fixtures
// and on near-today windowed variants of every windowless fixture.

// boundaryIn reports whether disease has a validity boundary b in s with
// after < b ≤ upTo; a zero upTo bounds nothing.
func boundaryIn(s *ruleset.Snapshot, disease string, after, upTo engine.Date) bool {
	return slices.ContainsFunc(boundaries(s, disease), func(b engine.Date) bool {
		return after.Before(b) && (upTo.IsZero() || !b.After(upTo))
	})
}

// laterRunsChecked counts what checkLaterRuns saw: results the later runs
// changed, of those the ⚪ RULE_CHANGE_PENDING ones, and today's own
// catch-up ⚪ that the later runs lifted to a shown next dose (PR #45 Q125).
type laterRunsChecked struct{ changed, pending, lifted int }

// checkLaterRuns evaluates in on e with and without the later runs and
// checks each assessment pair:
//   - "RULE_CHANGE_PENDING only with a boundary in (today, O]": a result
//     with RULE_CHANGE_PENDING has a validity boundary of its disease in
//     (today, O], O the latest overdue date of a clean next dose over the
//     evaluated birth dates before any later run (engine.CleanOverdues).
//     With an exact birth date that is the switched-off result's overdue
//     date; with an imprecise one an older end can have a later O than the
//     end whose dates the switched-off result shows, and a step-4 ⚪ masks
//     the dates it compares. This holds for every birth precision.
//   - "Later runs only narrow the result", with an exact birth date (one
//     evaluated date; with an imprecise one two ends can legitimately
//     differ and give ⚪ BIRTH_DATE_IMPRECISE): no result lists both
//     CATCH_UP_ASK_DOCTOR and RULE_CHANGE_PENDING (Q128 (c)); a switched-off
//     ⚪ whose only blocking reason is CATCH_UP_ASK_DOCTOR (today's own
//     catch-up, decided at the merged F\* since Q125 (a)) keeps its
//     seriesUsed and becomes ⚪ RULE_CHANGE_PENDING or CATCH_UP_ASK_DOCTOR
//     (its masked reasons may differ, the merged cap reason included), or a
//     shown next dose with a boundary in (today, max(today, earliest)], so
//     that F\* lies in a later segment; any other switched-off result with
//     no next dose is not touched; otherwise the result is ⚪
//     RULE_CHANGE_PENDING or CATCH_UP_ASK_DOCTOR, or it has the same next
//     dose number and seriesUsed, products within the switched-off ones,
//     an earliest date no earlier unless a boundary lies in (today,
//     earliest] (it then comes from a later segment, Q112 (a)), and due and
//     overdue dates no earlier unless a cap reason bounds them, its lastDay
//     no later than the switched-off result's when that has one.
func checkLaterRuns(t testing.TB, name string, s *ruleset.Snapshot, e *engine.Engine, in engine.Input) (seen laterRunsChecked) {
	t.Helper()
	out, _ := evaluate(t, e, in)
	off, err := engine.EvaluateWithoutLaterRuns(e, in)
	if err != nil {
		t.Fatalf("EvaluateWithoutLaterRuns(%+v): %v", in, err)
	}
	overdues, err := engine.CleanOverdues(e, in)
	if err != nil {
		t.Fatalf("CleanOverdues(%+v): %v", in, err)
	}
	for i, a := range out.Assessments {
		o := off.Assessments[i]
		fail := func(msg string) {
			t.Helper()
			t.Fatalf("%s %s: %s\nwith later runs %+v\nwithout         %+v\ninput %+v", name, a.Disease, msg, a, o, in)
		}
		if !reflect.DeepEqual(a, o) {
			seen.changed++
		}
		if hasCode(a, engine.ReasonRuleChangePending) {
			seen.pending++
			clean := overdues[a.Disease]
			if len(clean) == 0 {
				fail("RULE_CHANGE_PENDING with no clean next dose")
			}
			if !boundaryIn(s, a.Disease, in.Today, slices.MaxFunc(clean, engine.Date.Compare)) {
				fail("RULE_CHANGE_PENDING with no validity boundary in (today, O]")
			}
		}
		if in.Profile.Birth.Precision != engine.Day {
			continue
		}
		if hasCode(a, engine.ReasonCatchUpAskDoctor) && hasCode(a, engine.ReasonRuleChangePending) {
			fail("CATCH_UP_ASK_DOCTOR with RULE_CHANGE_PENDING")
		}
		onlyAsk := o.Bucket == engine.BucketUnknown && hasCode(o, engine.ReasonCatchUpAskDoctor) &&
			!slices.ContainsFunc(o.Reasons, func(r engine.Reason) bool { return blockingCodes[r.Code] && r.Code != engine.ReasonCatchUpAskDoctor })
		if o.NextDose == nil && onlyAsk {
			switch {
			case !slices.Equal(a.SeriesUsed, o.SeriesUsed):
				fail("another seriesUsed than today's catch-up result")
			case a.NextDose != nil:
				if !boundaryIn(s, a.Disease, in.Today, slices.MaxFunc([]engine.Date{in.Today, a.NextDose.Earliest}, engine.Date.Compare)) {
					fail("today's catch-up lifted with no boundary in (today, F]")
				}
				seen.lifted++
			case a.Bucket != engine.BucketUnknown || !hasCode(a, engine.ReasonRuleChangePending) && !hasCode(a, engine.ReasonCatchUpAskDoctor):
				fail("today's catch-up result changed otherwise")
			}
			continue
		}
		if o.NextDose == nil {
			if !reflect.DeepEqual(a, o) {
				fail("the later runs changed a result with no next dose")
			}
			continue
		}
		if a.Bucket == engine.BucketUnknown && (hasCode(a, engine.ReasonRuleChangePending) || hasCode(a, engine.ReasonCatchUpAskDoctor)) {
			continue
		}
		nd, od := a.NextDose, o.NextDose
		if nd == nil || nd.Number != od.Number || !slices.Equal(a.SeriesUsed, o.SeriesUsed) {
			fail("another next dose number or seriesUsed")
		}
		if slices.ContainsFunc(a.Products, func(p string) bool { return !slices.Contains(o.Products, p) }) {
			fail("a product the switched-off result does not offer")
		}
		if nd.Earliest.Before(od.Earliest) && !boundaryIn(s, a.Disease, in.Today, nd.Earliest) {
			fail("an earlier earliest date with no boundary in (today, earliest]")
		}
		if nd.Due.Before(od.Due) || nd.Overdue.Before(od.Overdue) {
			last, capped := capLastDay(a)
			offLast, offCapped := capLastDay(o)
			if !capped || nd.Due.After(last) || nd.Overdue.After(last) || offCapped && last.After(offLast) {
				fail("an earlier due or overdue date that no cap reason bounds")
			}
		}
	}
	return seen
}

// capLastDay returns the lastDay of a's cap reason, if it has one.
func capLastDay(a engine.Assessment) (engine.Date, bool) {
	for _, r := range a.Reasons {
		if r.Code == engine.ReasonDueCappedByMaxAge || r.Code == engine.ReasonSeriesMayNotComplete {
			return r.Params.LastDay, true
		}
	}
	return engine.Date{}, false
}

// TestCheckLaterRunsOlderOverdue: with an imprecise birth date the
// RULE_CHANGE_PENDING property bounds its boundary by the latest overdue
// date of a clean next dose over the evaluated birth dates, not by the
// switched-off result's. Bracketed x [6w, 2y), one dose minAge P6W due
// birth + P26M, and y [2y, —), one dose minAge P6W due birth + P30M, both
// until 2026-05-01; nothing is in effect from then. Birth month 2024-01, no
// dose, today 2026-01-15, so x is closed today for b ≤ 01-15.
//   - Switched off, every end is upcoming, so they agree, and the result
//     shows b_hi 01-31's x dates {1, 2024-03-13, 2026-03-31, 2026-04-07}.
//   - With later runs, x's ends have O ≤ 2026-04-07 < B = 05-01 and get no
//     run; y's ends have O ≥ b_lo + 30m + 7d = 2026-07-08 ≥ B, and the run
//     at B finds no series → RULE_CHANGE_PENDING. An age limit against 🟡 →
//     ⚪ [BIRTH_DATE_IMPRECISE{fullBirthDate}, RULE_CHANGE_PENDING], est,
//     seriesUsed [x] (b_hi's).
//
// B lies after the switched-off O, but within y's clean overdue dates.
func TestCheckLaterRunsOlderOverdue(t *testing.T) {
	t.Parallel()
	one := func(id, due string) ruleset.Series {
		return qSeries(t, id, "", "", "", []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, due)})
	}
	snap := oneDiseaseSnapshot(nil,
		ws(t, one("x", "P26M"), "", "2026-05-01", "P6W", "P2Y"),
		ws(t, one("y", "P30M"), "", "2026-05-01", "P2Y", ""),
	)
	e := newEngine(t, snap, warnCodes(snap)...)
	month := monthDate("2024-01")
	checkAssessment(t, assessmentOf(t, e, "q", "2026-01-15", month), unknownWith([]string{"x"}, true, fullBirthDate, rulePending))
	checkAssessment(t, assessmentWithout(t, e, "q", "2026-01-15", month),
		upcoming(t, []string{"x"}, true, nextDose(t, 1, "2024-03-13", "2026-03-31", "2026-04-07")))
	in := engine.Input{Today: mustDate(t, "2026-01-15"), Profile: engine.Profile{Birth: month}, Doses: []engine.DoseRecord{}}
	checkLaterRuns(t, "older-overdue", snap, e, in)
}

// TestPropertyLaterRunsOnlyNarrow runs checkLaterRuns on random inputs of
// the windowed fixtures (issue #36 Property tests, "Later runs only narrow
// the result" and "RULE_CHANGE_PENDING only with a boundary in (today,
// O]"). The seeded windows lie in 1995–2035, so later runs are rare here;
// TestPropertyLaterRunsNearToday draws them near today.
func TestPropertyLaterRunsOnlyNarrow(t *testing.T) {
	t.Parallel()
	var seen laterRunsChecked
	for _, fx := range fixtures(t) {
		if !windowed(fx.snap) {
			continue
		}
		rng := rand.New(rand.NewPCG(97, uint64(len(fx.name))))
		for i := range 2 * propertyRuns {
			in := randomInput(t, rng, fx.snap)
			if i%2 == 0 {
				in = randomDayInput(t, rng, fx.snap)
			}
			got := checkLaterRuns(t, fx.name, fx.snap, fx.engine, in)
			seen.changed += got.changed
			seen.pending += got.pending
			seen.lifted += got.lifted
		}
	}
	t.Logf("%d results changed by later runs, %d of them RULE_CHANGE_PENDING, %d catch-up results lifted", seen.changed, seen.pending, seen.lifted)
}

// TestPropertyLaterRunsNearToday (issue #36 Property tests, Generators):
// for each windowless fixture and input it draws a windowedVariant whose
// bounds lie in (today, today + 300d], so that later runs happen in a fair
// share of inputs (the variant's successors double or halve their
// intervals and some ages, so later series with other rules are drawn),
// builds an engine for it and runs on it:
//   - checkLaterRuns (both later-run properties);
//   - checkAssessmentShape;
//   - the dose-on-shown-dates check (checkDoseOnEarliestDate), on
//     day-precise inputs;
//   - TestPropertyCapP1's oracle (checkCapP1), with the later runs'
//     candidates at k;
//   - TestPropertyUnknownProductNeverLessSafe's check on a random dose with
//     a catalog product (P1 of issue #39 across later runs).
//
// A counter fails the test when no later run took place (ResultView.Later).
// The log counts the inputs, those with a later run, and the unknown-product
// checks, of them those on an input with a later run.
func TestPropertyLaterRunsNearToday(t *testing.T) {
	t.Parallel()
	inputs, ran, unknownChecks, unknownLater := 0, 0, 0, 0
	var seen laterRunsChecked
	for _, fx := range fixtures(t) {
		if windowed(fx.snap) {
			continue
		}
		rng := rand.New(rand.NewPCG(101, uint64(len(fx.name))))
		for range propertyRuns / 2 {
			in, dayInput := randomDayInput(t, rng, fx.snap), true
			if rng.IntN(3) == 0 {
				in, dayInput = randomInput(t, rng, fx.snap), false
			}
			var v *ruleset.Snapshot
			for ok := false; !ok; {
				v, ok = windowedVariant(rng, fx.snap, in.Today.AddDays(1), in.Today.AddDays(2+rng.IntN(299)))
			}
			e, err := engine.New(v)
			if err != nil {
				t.Fatal(err)
			}
			near := fixture{name: fx.name + "~near", snap: v, engine: e}
			inputs++
			out, _ := evaluate(t, e, in)
			views, err := engine.ResultViews(e, in)
			if err != nil {
				t.Fatal(err)
			}
			_, clean := near.on(in)
			later := false
			for _, a := range out.Assessments {
				checkAssessmentShape(t, near.name, a)
				later = later || len(views[a.Disease].Later) > 0
				if clean(a.Disease) {
					checkCapP1(t, near.name, v, in, a, views[a.Disease])
				}
			}
			if later {
				ran++
			}
			got := checkLaterRuns(t, near.name, v, e, in)
			seen.changed += got.changed
			seen.pending += got.pending
			seen.lifted += got.lifted
			if dayInput {
				checkDoseOnEarliestDate(t, near, in)
			}
			var known []int
			for i, r := range in.Doses {
				if r.Product != nil && *r.Product != unknownProductID {
					known = append(known, i)
				}
			}
			if len(v.Products) > 0 && len(known) > 0 {
				checkUnknownNeverLessSafe(t, near.name, e, in, known[rng.IntN(len(known))])
				unknownChecks++
				if later {
					unknownLater++
				}
			}
		}
	}
	t.Logf("%d inputs, %d with a later run, %d results changed by later runs, %d of them RULE_CHANGE_PENDING, %d catch-up results lifted",
		inputs, ran, seen.changed, seen.pending, seen.lifted)
	t.Logf("%d unknown-product checks, %d of them on an input with a later run", unknownChecks, unknownLater)
	if ran == 0 {
		t.Fatal("no near-today input had a later run: the later-run properties are vacuous")
	}
}
