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
// changed, of those the ⚪ RULE_CHANGE_PENDING ones, today's own catch-up ⚪
// that the later runs lifted to a shown next dose (PR #45 Q125), and the
// switched-off ⚪ with DOSE_POSSIBLY_EXTRA whose readings the later runs made
// agree, which drops that reason (rejoined, issue #83).
type laterRunsChecked struct{ changed, pending, lifted, rejoined int }

// checkLaterRuns evaluates in on e with and without the later runs and
// checks each assessment pair:
//   - "RULE_CHANGE_PENDING only with a boundary in (today, O]": a result
//     with RULE_CHANGE_PENDING has a validity boundary of its disease in
//     (today, O], O the latest overdue date of a clean next dose over the
//     evaluated birth dates, in either reading of SAD §5.3 step 2 (issue
//     #83), before any later run (engine.CleanOverdues).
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
//     no next dose is not touched, or, a ⚪ with DOSE_POSSIBLY_EXTRA, loses
//     only those reasons, since a later run can make the two readings of
//     SAD §5.3 step 2 agree (issue #83); otherwise the result is ⚪
//     RULE_CHANGE_PENDING or CATCH_UP_ASK_DOCTOR, or, for a booster from
//     the history, S5's history ⚪ with the same seriesUsed (issue #61,
//     Q156). A shown next dose keeps its number and seriesUsed, products
//     within the switched-off ones,
//     an earliest date no earlier unless a boundary lies in (today,
//     earliest] (it then comes from a later segment, Q112 (a)), and due and
//     overdue dates no earlier unless a cap reason bounds them, its lastDay
//     no later than the switched-off result's when that has one.
func checkLaterRuns(t testing.TB, name string, s *ruleset.Snapshot, e *engine.Engine, in engine.Input) (seen laterRunsChecked) {
	t.Helper()
	out, _ := evaluate(t, e, s, in)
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
			// Two readings that disagree without the later runs can agree
			// with them: a later run can turn R into a ⚪ with no next
			// dose and C's key, and two such readings agree, so the result
			// is C's without DOSE_POSSIBLY_EXTRA (SAD §5.3 step 2, issue
			// #83).
			switch {
			case reflect.DeepEqual(a, o):
			case reflect.DeepEqual(a, withoutPossiblyExtra(o)):
				seen.rejoined++
			default:
				fail("the later runs changed a result with no next dose")
			}
			continue
		}
		if a.Bucket == engine.BucketUnknown && (hasCode(a, engine.ReasonRuleChangePending) || hasCode(a, engine.ReasonCatchUpAskDoctor)) {
			continue
		}
		// Step 8 can leave the original S5 history result in place (Q156).
		if len(o.Reasons) == 1 && o.Reasons[0].Code == engine.ReasonBoosterDue &&
			a.Bucket == engine.BucketUnknown && slices.Equal(a.SeriesUsed, o.SeriesUsed) && len(a.Reasons) > 0 {
			switch a.Reasons[len(a.Reasons)-1].Code {
			case engine.ReasonNotEntered, engine.ReasonForgotChildhood, engine.ReasonDeclaredUnknown:
				continue
			}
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

// withoutPossiblyExtra returns a copy of a without its DOSE_POSSIBLY_EXTRA
// reasons.
func withoutPossiblyExtra(a engine.Assessment) engine.Assessment {
	a.Reasons = slices.DeleteFunc(slices.Clone(a.Reasons), func(r engine.Reason) bool { return r.Code == engine.ReasonDosePossiblyExtra })
	return a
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
			seen.rejoined += got.rejoined
		}
	}
	t.Logf("%d results changed by later runs, %d of them RULE_CHANGE_PENDING, %d catch-up results lifted, %d possibly-extra ⚪ whose readings the later runs made agree",
		seen.changed, seen.pending, seen.lifted, seen.rejoined)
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
			out, _ := evaluate(t, e, v, in)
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
			seen.rejoined += got.rejoined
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
				checkUnknownNeverLessSafe(t, near.name, e, v, in, known[rng.IntN(len(known))])
				unknownChecks++
				if later {
					unknownLater++
				}
			}
		}
	}
	t.Logf("%d inputs, %d with a later run, %d results changed by later runs, %d of them RULE_CHANGE_PENDING, %d catch-up results lifted, %d possibly-extra ⚪ whose readings the later runs made agree",
		inputs, ran, seen.changed, seen.pending, seen.lifted, seen.rejoined)
	t.Logf("%d unknown-product checks, %d of them on an input with a later run", unknownChecks, unknownLater)
	if ran == 0 {
		t.Fatal("no near-today input had a later run: the later-run properties are vacuous")
	}
}

// TestPropertyCapFromOfferedProducts (PR #45 Q124 (a), Q126 (a)): checkCapP1
// on an in-test family where a later run drops a product whose series has
// the earliest limit, so that the oracle's Q124 filter decides. Products
// prod-p and prod-q, one dose each, minAge P6W, no dose given:
//   - p-old (prod-p, until B): due birth + P2M, maxAgeComplete P7W, P8W or
//     P2M, so that its limit is before the due date;
//   - q (prod-q, no window): due birth + P2M, maxAgeComplete P9W, P10W or
//     P3M, or none;
//   - in one input of four, p-new (prod-p, from B): due birth + P9W, no
//     maximum age, so that prod-p survives.
//
// Birth: a random day in 2020–2025, or in one input of three its month;
// today 20–50 days after the earliest birth date, B 1–40 days after today.
// The shipped fixtures and their near-today variants never make the filter
// decide (no product loses its series while another keeps one), so a
// counter fails the test when no result is one that the same clauses over
// every candidate at k would reject.
func TestPropertyCapFromOfferedProducts(t *testing.T) {
	t.Parallel()
	rng := rand.New(rand.NewPCG(124, 0))
	base := mustDate(t, "2020-01-01")
	one := func(id, product, due, maxComplete string) ruleset.Series {
		return qSeries(t, id, product, "", maxComplete, []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, due)})
	}
	decided := 0
	for i := range propertyRuns {
		bOld := base.AddDays(rng.IntN(6 * 365))
		birth := dayDate(bOld.String())
		if i%3 == 0 {
			y, m, _ := bOld.YMD()
			lo, err := engine.NewDate(y, m, 1)
			if err != nil {
				t.Fatal(err)
			}
			bOld, birth = lo, monthDate(lo.String()[:7])
		}
		today := bOld.AddDays(20 + rng.IntN(31))
		b := today.AddDays(1 + rng.IntN(40))
		snap := oneDiseaseSnapshot([]string{"prod-p", "prod-q"},
			ws(t, one("p-old", "prod-p", "P2M", []string{"P7W", "P8W", "P2M"}[rng.IntN(3)]), "", b.String(), "", ""),
			one("q", "prod-q", "P2M", []string{"", "P9W", "P10W", "P3M"}[rng.IntN(4)]),
		)
		if i%4 == 3 {
			snap.Series = append(snap.Series, ws(t, one("p-new", "prod-p", "P9W", ""), b.String(), "", "", ""))
		}
		e := newEngine(t, snap, warnCodes(snap)...)
		in := engine.Input{Today: today, Profile: engine.Profile{Birth: birth}, Doses: []engine.DoseRecord{}}
		out, _ := evaluate(t, e, snap, in)
		views, err := engine.ResultViews(e, in)
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range out.Assessments {
			checkAssessmentShape(t, "cap-offered", a)
			if checkCapP1(t, "cap-offered", snap, in, a, views[a.Disease]) {
				decided++
			}
		}
	}
	t.Logf("%d results decided by the Q124 filter", decided)
	if decided == 0 {
		t.Fatal("the Q124 filter never decides: the property is vacuous")
	}
}

// historyCodes are the codes of layers 6 and 7 (SAD §5.3 step 10).
var historyCodes = []engine.ReasonCode{engine.ReasonNotEntered, engine.ReasonForgotChildhood, engine.ReasonDeclaredUnknown}

// historyChecked counts what checkLaterRunsHistory saw: switched-off
// results that carry a code of layers 6 and 7, codes that only the result
// with later runs carries (the mask over every run's due date, issue #55),
// and of those, the ones whose cut-off is after neither today's run's due
// date nor the shown one, so that only a joined later run's own due date
// can be before it.
type historyChecked struct{ off, onOnly, joinedOnly int }

// checkLaterRunsHistory evaluates in, an input with profile context (a
// history status and history declarations, no suspension and no
// acknowledged declaration: randomProfileInput's base), on e with and
// without the later runs, and checks that the later runs only narrow it
// over layers 6 and 7 (issue #55, owner decision Q131 (a); SAD §5.7 "Later
// runs only narrow the result"): for every disease whose switched-off
// result carries NOT_ENTERED, FORGOT_CHILDHOOD or DECLARED_UNKNOWN, the
// result with later runs carries that code and is ⚪; and
// historyIncompletePending with later runs holds every disease it holds
// without them. Every birth precision. checkLaterRuns' clauses assume no
// profile context (a masked ⚪ has no next dose), so this is a separate
// clause.
func checkLaterRunsHistory(t testing.TB, name string, e *engine.Engine, s *ruleset.Snapshot, in engine.Input) (seen historyChecked) {
	t.Helper()
	out, _ := evaluate(t, e, s, in)
	off, err := engine.EvaluateWithoutLaterRuns(e, in)
	if err != nil {
		t.Fatalf("EvaluateWithoutLaterRuns(%+v): %v", in, err)
	}
	plain := cloneProfileInput(in)
	plain.Profile.HistoryStatus, plain.Profile.HistoryStatusAt, plain.Declarations = nil, engine.Date{}, nil
	views, err := engine.ResultViews(e, plain)
	if err != nil {
		t.Fatal(err)
	}
	for i, a := range out.Assessments {
		o := off.Assessments[i]
		checkAssessmentShape(t, name, a)
		for _, c := range historyCodes {
			switch {
			case hasCode(o, c):
				seen.off++
				if !hasCode(a, c) || a.Bucket != engine.BucketUnknown {
					t.Fatalf("%s %s: the switched-off result carries %s, the result with later runs does not or is not ⚪\nwith later runs %+v\nwithout         %+v\ninput %+v",
						name, a.Disease, c, a, o, in)
				}
			case hasCode(a, c):
				seen.onOnly++
				cut, shown := historyCutOff(in, a.Disease, c), views[a.Disease].Next
				if o.NextDose != nil && !o.NextDose.Due.Before(cut) && shown != nil && !shown.Due.Before(cut) {
					seen.joinedOnly++
				}
			}
		}
	}
	for _, d := range off.HistoryIncompletePending {
		if !slices.Contains(out.HistoryIncompletePending, d) {
			t.Fatalf("%s: %s is pending without later runs (%v) but not with them (%v)\ninput %+v",
				name, d, off.HistoryIncompletePending, out.HistoryIncompletePending, in)
		}
	}
	return seen
}

// historyCutOff is the cut-off that layers 6 and 7 compare a due date
// with for code c of disease: historyStatusAt for NOT_ENTERED and
// FORGOT_CHILDHOOD, the createdAt of the disease's unknown declaration for
// DECLARED_UNKNOWN.
func historyCutOff(in engine.Input, disease string, c engine.ReasonCode) engine.Date {
	if c != engine.ReasonDeclaredUnknown {
		return in.Profile.HistoryStatusAt
	}
	for _, d := range in.Declarations {
		if d.Disease == disease && d.Kind == engine.DeclaredUnknown {
			return d.CreatedAt
		}
	}
	return engine.Date{}
}

// TestPropertyLaterRunsKeepHistoryMasks runs checkLaterRunsHistory on
// randomProfileInput's base inputs of the windowed fixtures (issue #55).
// Their windows lie in 1995–2035, so later runs are rare here;
// TestPropertyLaterRunsKeepHistoryMasksNearToday draws them near today.
func TestPropertyLaterRunsKeepHistoryMasks(t *testing.T) {
	t.Parallel()
	var seen historyChecked
	for _, fx := range fixtures(t) {
		if !windowed(fx.snap) {
			continue
		}
		rng := rand.New(rand.NewPCG(55, uint64(len(fx.name))))
		for range propertyRuns {
			_, base := randomProfileInput(t, rng, fx)
			got := checkLaterRunsHistory(t, fx.name, fx.engine, fx.snap, base)
			seen.off += got.off
			seen.onOnly += got.onOnly
		}
	}
	t.Logf("%d switched-off results with a code of layers 6 and 7, %d codes only with later runs", seen.off, seen.onOnly)
}

// TestPropertyLaterRunsKeepHistoryMasksNearToday is
// TestPropertyLaterRunsKeepHistoryMasks on near-today windowed variants of
// every windowless fixture, as TestPropertyLaterRunsNearToday draws them
// (bounds in (today, today + 300d]). The cut-offs are as randomProfileInput
// draws them, or one draw in three each:
//   - moved: historyStatusAt and every createdAt moved to today − U[0, 14]
//     days, so that a due date just before the cut-off with an overdue date
//     past a boundary occurs;
//   - targeted (targetHistoryCutOff): the cut-off of one disease with a
//     later run drawn near its due dates, so that the milestone of today's
//     run or of a later run is before it while the shown one is not (#55).
//
// Counters (each must be reached): a switched-off result that carries a
// code of layers 6 and 7; a targeted cut-off after today's run's due date
// and not after the shown one (the #55 shape: the switched-off result is
// masked, so the result with later runs must be too); a code that only the
// result with later runs carries (the any-run mask: a joined later run's own
// due date or the shown, capped one is before the cut-off while today's is
// not); and of those, one whose cut-off is after neither today's run's due
// date nor the shown one, so that only a joined later run's own due date
// masks.
func TestPropertyLaterRunsKeepHistoryMasksNearToday(t *testing.T) {
	t.Parallel()
	var seen historyChecked
	between := 0
	for _, fx := range fixtures(t) {
		if windowed(fx.snap) {
			continue
		}
		rng := rand.New(rand.NewPCG(55, uint64(len(fx.name))))
		for range propertyRuns {
			_, base := randomProfileInput(t, rng, fx)
			var v *ruleset.Snapshot
			for ok := false; !ok; {
				v, ok = windowedVariant(rng, fx.snap, base.Today.AddDays(1), base.Today.AddDays(2+rng.IntN(299)))
			}
			e, err := engine.New(v)
			if err != nil {
				t.Fatal(err)
			}
			switch rng.IntN(3) {
			case 1:
				if base.Profile.HistoryStatus != nil {
					base.Profile.HistoryStatusAt = base.Today.AddDays(-rng.IntN(15))
				}
				for i := range base.Declarations {
					base.Declarations[i].CreatedAt = base.Today.AddDays(-rng.IntN(15))
				}
			case 2:
				if targetHistoryCutOff(t, rng, e, v, &base) {
					between++
				}
			}
			got := checkLaterRunsHistory(t, fx.name+"~near", e, v, base)
			seen.off += got.off
			seen.onOnly += got.onOnly
			seen.joinedOnly += got.joinedOnly
		}
	}
	counts := map[string]int{
		"off result carries a layer-6/7 code":                          seen.off,
		"targeted cut-off between the due dates":                       between,
		"a layer-6/7 code only the result with later runs carries":     seen.onOnly,
		"only a joined later run's own due date is before the cut-off": seen.joinedOnly,
	}
	requireCounters(t, counts, "off result carries a layer-6/7 code", "targeted cut-off between the due dates",
		"a layer-6/7 code only the result with later runs carries",
		"only a joined later run's own due date is before the cut-off")
}

// targetHistoryCutOff is TestPropertyLaterRunsKeepHistoryMasksNearToday's
// targeted draw. On in without its history status and declarations, it
// picks a disease that has a later run (engine.ResultViews' Later) and a
// next dose with and without the later runs, with due dates Du_on and
// Du_off, and draws the cut-off X in [Du_off − 29d, Du_on] (a later run's
// own due date can lie below Du_off, and Du_on can lie below Du_off when a
// later run caps it). X becomes historyStatusAt, with status notFinished
// unless in has notFinished or forgotChildhood, and the createdAt of the
// disease's declaration if it has one. It reports whether Du_off < X ≤
// Du_on: today's run's milestone is before X and the shown one is not. It
// leaves in as it was when no disease qualifies.
func targetHistoryCutOff(t testing.TB, rng *rand.Rand, e *engine.Engine, s *ruleset.Snapshot, in *engine.Input) bool {
	t.Helper()
	plain := cloneProfileInput(*in)
	plain.Profile.HistoryStatus, plain.Profile.HistoryStatusAt, plain.Declarations = nil, engine.Date{}, nil
	on, _ := evaluate(t, e, s, plain)
	off, err := engine.EvaluateWithoutLaterRuns(e, plain)
	if err != nil {
		t.Fatalf("EvaluateWithoutLaterRuns(%+v): %v", plain, err)
	}
	views, err := engine.ResultViews(e, plain)
	if err != nil {
		t.Fatal(err)
	}
	var picks []int
	for i, a := range on.Assessments {
		if a.NextDose != nil && off.Assessments[i].NextDose != nil && len(views[a.Disease].Later) > 0 {
			picks = append(picks, i)
		}
	}
	if len(picks) == 0 {
		return false
	}
	i := picks[rng.IntN(len(picks))]
	disease, dOn, dOff := on.Assessments[i].Disease, on.Assessments[i].NextDose.Due, off.Assessments[i].NextDose.Due
	x := randomDay(rng, dOff.AddDays(-29), dOn)
	if s := in.Profile.HistoryStatus; s == nil || *s != engine.HistoryNotFinished && *s != engine.HistoryForgotChildhood {
		nf := engine.HistoryNotFinished
		in.Profile.HistoryStatus = &nf
	}
	in.Profile.HistoryStatusAt = x
	for j := range in.Declarations {
		if in.Declarations[j].Disease == disease {
			in.Declarations[j].CreatedAt = x
		}
	}
	return dOff.Before(x) && !dOn.Before(x)
}
