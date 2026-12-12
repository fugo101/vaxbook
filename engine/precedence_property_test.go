package engine_test

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/fugo101/vaxbook/engine"
	"github.com/fugo101/vaxbook/ruleset"
)

// Property tests of the precedence over the profile context (SAD §5.3 steps
// 10 and 11, EQ21, EQ23; issues #16 and #17), added in S8 (issue #19 In
// scope 4.1–4.4).

// unknownSuspensionID is an ID that no fixture has: a suspension that names
// it matches nothing (F11.5, issue #16 In scope 2).
const unknownSuspensionID = "zz-no-such-id"

// declarationKinds are the six declaration kinds (issue #16).
var declarationKinds = []engine.DeclarationKind{
	engine.DeclaredUnknown, engine.DeclaredConfirmedNotVaccinated, engine.DeclaredImmune,
	engine.DeclaredDoctorAdvisedAgainst, engine.DeclaredPostponedUntil, engine.DeclaredDeclined,
}

// historyStatuses are the four history statuses (issue #16).
var historyStatuses = []engine.HistoryStatus{
	engine.HistoryNotFinished, engine.HistoryForgotChildhood, engine.HistoryNotVaccinated, engine.HistoryFinished,
}

// acknowledgedKind reports whether k is an acknowledged declaration kind
// (layer 2), not a history declaration (unknown, confirmedNotVaccinated).
func acknowledgedKind(k engine.DeclarationKind) bool {
	switch k {
	case engine.DeclaredImmune, engine.DeclaredDoctorAdvisedAgainst, engine.DeclaredPostponedUntil, engine.DeclaredDeclined:
		return true
	}
	return false
}

// hasRuleKind reports whether s has a rule of kind k, on disease when it is
// not "", whatever the rule's validity window.
func hasRuleKind(s *ruleset.Snapshot, k ruleset.RuleKind, disease string) bool {
	return slices.ContainsFunc(s.Rules, func(r ruleset.Rule) bool { return r.Kind == k && (disease == "" || r.Disease == disease) })
}

// randomDay draws a day uniformly in [lo, hi]; lo when hi is before lo.
func randomDay(rng *rand.Rand, lo, hi engine.Date) engine.Date {
	if hi.Before(lo) {
		return lo
	}
	return lo.AddDays(rng.IntN(daysBetween(lo, hi) + 1))
}

// cloneProfileInput deep-clones in: cloneInput's doses, and the
// declarations, suspensions, history status and pregnancy flag.
func cloneProfileInput(in engine.Input) engine.Input {
	out := cloneInput(in)
	out.Declarations = slices.Clone(in.Declarations)
	out.Suspensions = slices.Clone(in.Suspensions)
	if s := in.Profile.HistoryStatus; s != nil {
		v := *s
		out.Profile.HistoryStatus = &v
	}
	if p := in.Profile.Pregnancy; p != nil {
		v := *p
		out.Profile.Pregnancy = &v
	}
	return out
}

// randomProfileInput is the S5 input generator (issue #19 In scope 4.1). It
// starts from randomInput and adds:
//   - a history status: none 40%, otherwise one of the four, uniformly, with
//     historyStatusAt a day in [max(birth, today − 20y), today], or in
//     [today − 20y, today] with no birth date; birth is the earlier end of
//     the birth range for a month- or year-precise birth date;
//   - for each disease, with probability 1/4, one declaration of a random
//     kind out of all six, never immune for a disease with a booster rule
//     (Validate rejects it, issue #17 In scope 3), createdAt in
//     [today − 2y, today], and for postponedUntil an until in
//     [today − 30d, today + 30d], so that both active and expired ones occur;
//   - 0–2 suspensions of kind disease or series, the ID drawn from the
//     snapshot, or 1 time in 10 an ID it does not have. Rule suspensions
//     are drawn only by TestPropertyRuleSuspensionScope and, on top of this
//     generator, by TestPropertyDeterministic (issue #40, E17, which compares
//     output bytes only), so that layer 3's applied rules never decide here;
//   - planning on 1 draw in 3 on a fixture with a prePregnancy rule,
//     otherwise no pregnancy flag. Pregnant inputs belong to
//     TestPropertyNoLiveProductWhilePregnant.
//
// base is full without its acknowledged declarations (immune,
// doctorAdvisedAgainst, postponedUntil, declined) and without its
// suspensions; the history status, the history declarations (unknown,
// confirmedNotVaccinated) and the pregnancy flag stay in both. A full with
// a ScopeInput problem is a generator bug.
func randomProfileInput(t testing.TB, rng *rand.Rand, fx fixture) (full, base engine.Input) {
	t.Helper()
	full = randomInput(t, rng, fx.snap)
	today := full.Today
	if rng.IntN(100) >= 40 {
		s := historyStatuses[rng.IntN(len(historyStatuses))]
		lo := today.AddMonths(-20 * 12)
		if b, _, ok := testPeriod(full.Profile.Birth, today); ok && b.After(lo) {
			lo = b
		}
		full.Profile.HistoryStatus = &s
		full.Profile.HistoryStatusAt = randomDay(rng, lo, today)
	}
	for _, d := range fx.snap.Diseases {
		if rng.IntN(4) != 0 {
			continue
		}
		kinds := declarationKinds
		if hasRuleKind(fx.snap, ruleset.RuleBooster, d.ID) {
			kinds = slices.DeleteFunc(slices.Clone(kinds), func(k engine.DeclarationKind) bool { return k == engine.DeclaredImmune })
		}
		decl := engine.Declaration{
			Disease:   d.ID,
			Kind:      kinds[rng.IntN(len(kinds))],
			CreatedAt: randomDay(rng, today.AddMonths(-24), today),
		}
		if decl.Kind == engine.DeclaredPostponedUntil {
			decl.Until = randomDay(rng, today.AddDays(-30), today.AddDays(30))
		}
		full.Declarations = append(full.Declarations, decl)
	}
	for range rng.IntN(3) {
		s := engine.Suspension{Kind: engine.SuspendDisease}
		if rng.IntN(2) == 0 {
			s.Kind = engine.SuspendSeries
		}
		switch {
		case rng.IntN(10) == 0:
			s.ID = unknownSuspensionID
		case s.Kind == engine.SuspendDisease:
			s.ID = fx.snap.Diseases[rng.IntN(len(fx.snap.Diseases))].ID
		default:
			s.ID = fx.snap.Series[rng.IntN(len(fx.snap.Series))].ID
		}
		full.Suspensions = append(full.Suspensions, s)
	}
	if hasRuleKind(fx.snap, ruleset.RulePrePregnancy, "") && rng.IntN(3) == 0 {
		full.Profile.Pregnancy = &engine.Pregnancy{Status: engine.PregnancyPlanning}
	}
	for _, p := range fx.engine.Validate(full) {
		if p.Scope == engine.ScopeInput {
			t.Fatalf("%s: generator drew an input with the problem %+v (input %+v)", fx.name, p, full)
		}
	}
	base = cloneProfileInput(full)
	base.Declarations = slices.DeleteFunc(base.Declarations, func(d engine.Declaration) bool { return acknowledgedKind(d.Kind) })
	if len(base.Declarations) == 0 {
		base.Declarations = nil
	}
	base.Suspensions = nil
	return full, base
}

// activeAcknowledged returns the DECLARED_* code of disease's active
// acknowledged declaration in in, written from SAD §5.3 step 10 layer 2 and
// EQ23 apart from the engine: immune, doctorAdvisedAgainst and declined are
// always active, and postponedUntil is active iff today < until.
func activeAcknowledged(in engine.Input, disease string) (engine.ReasonCode, bool) {
	for _, d := range in.Declarations {
		if d.Disease != disease {
			continue
		}
		switch d.Kind {
		case engine.DeclaredImmune:
			return engine.ReasonDeclaredImmune, true
		case engine.DeclaredDoctorAdvisedAgainst:
			return engine.ReasonDeclaredDoctorAdvisedAgainst, true
		case engine.DeclaredDeclined:
			return engine.ReasonDeclaredDeclined, true
		case engine.DeclaredPostponedUntil:
			if in.Today.Before(d.Until) {
				return engine.ReasonDeclaredPostponedUntil, true
			}
		}
	}
	return "", false
}

// appliedSuspensions returns the kinds of in's suspensions that apply to
// a, the base assessment of its disease: a disease suspension iff its ID is
// the disease, a series suspension iff its ID is in influencing, the series
// that produced a (engine.InfluencingSeries: seriesUsed, and the series of
// every joined later run and of every agreeing evaluated birth date; issue
// #53, Q131 (a)). outside reports that an applied series suspension names a
// series outside a's seriesUsed. An unknown ID never applies.
func appliedSuspensions(in engine.Input, a engine.Assessment, influencing []string) (applied map[engine.SuspensionKind]bool, outside bool) {
	applied = map[engine.SuspensionKind]bool{}
	for _, s := range in.Suspensions {
		switch {
		case s.Kind == engine.SuspendDisease && s.ID == a.Disease:
			applied[s.Kind] = true
		case s.Kind == engine.SuspendSeries && slices.Contains(influencing, s.ID):
			applied[s.Kind] = true
			outside = outside || !slices.Contains(a.SeriesUsed, s.ID)
		}
	}
	return applied, outside
}

// checkInfluencing checks the influencing sets of base's assessments
// (engine.InfluencingSeries) apart from the engine's builder: a disease
// with no seriesUsed has none (an outOfAge with no dose given is not
// touched by a series suspension, SAD §5.3 step 10 layer 3); otherwise its
// set holds every series of seriesUsed and the candidates at k of every
// joined later run (engine.ResultViews' Later). It returns the IDs of the
// sets outside their seriesUsed, sorted, for the targeted suspension draw.
func checkInfluencing(t testing.TB, name string, e *engine.Engine, base engine.Input, outA engine.Output, infl map[string][]string) []string {
	t.Helper()
	views, err := engine.ResultViews(e, base)
	if err != nil {
		t.Fatal(err)
	}
	var pool []string
	for _, a := range outA.Assessments {
		set, ok := infl[a.Disease]
		if len(a.SeriesUsed) == 0 {
			if ok {
				t.Fatalf("%s %s: influencing set %v with no seriesUsed (input %+v)", name, a.Disease, set, base)
			}
			continue
		}
		want := slices.Clone(a.SeriesUsed)
		for _, lv := range views[a.Disease].Later {
			want = append(want, lv.AtK...)
		}
		for _, id := range want {
			if !slices.Contains(set, id) {
				t.Fatalf("%s %s: influencing set %v lacks %s (seriesUsed %v, later runs %+v; input %+v)",
					name, a.Disease, set, id, a.SeriesUsed, views[a.Disease].Later, base)
			}
		}
		if !slices.IsSorted(set) || len(slices.Compact(slices.Clone(set))) != len(set) {
			t.Fatalf("%s %s: influencing set %v is not sorted and de-duplicated", name, a.Disease, set)
		}
		for _, id := range set {
			if !slices.Contains(a.SeriesUsed, id) {
				pool = append(pool, id)
			}
		}
	}
	slices.Sort(pool)
	return slices.Compact(pool)
}

// checkAppended checks that b is a with the codes x appended (SAD §5.3 step
// 10 "Layer order and masked reasons"): the same seriesUsed and estimated;
// reasons R + x, plus a trailing INFO_ONLY when a is infoOnly, R being a's
// reasons without that INFO_ONLY; b equal to a when x is empty; otherwise no
// next dose or products, and infoOnly if a was, else acknowledged when x
// holds a DECLARED_* code, else ⚪.
func checkAppended(t testing.TB, name string, in engine.Input, a, b engine.Assessment, x []engine.ReasonCode) {
	t.Helper()
	fail := func(what string) {
		t.Helper()
		t.Fatalf("%s %s: %s, with appended codes %v\n  base %+v\n  got  %+v\n  (input %+v)", name, a.Disease, what, x, a, b, in)
	}
	if len(x) == 0 {
		if !reflect.DeepEqual(a, b) {
			fail("nothing applies but the assessment changed")
		}
		return
	}
	if !slices.Equal(a.SeriesUsed, b.SeriesUsed) || a.Estimated != b.Estimated {
		fail("seriesUsed or estimated changed")
	}
	infoOnly := a.Block == engine.BlockInfoOnly
	r := a.Reasons
	if infoOnly {
		r = r[:len(r)-1]
	}
	want := slices.Clone(r)
	for _, c := range x {
		want = append(want, engine.Reason{Code: c})
	}
	if infoOnly {
		want = append(want, engine.Reason{Code: engine.ReasonInfoOnly})
	}
	if !reflect.DeepEqual(want, b.Reasons) {
		fail("reasons are not the base's with the codes appended")
	}
	if b.NextDose != nil || b.Products != nil {
		fail("a next dose or products survive")
	}
	wantBucket, wantBlock := engine.BucketUnknown, engine.Block("")
	switch {
	case infoOnly:
		wantBucket, wantBlock = "", engine.BlockInfoOnly
	case slices.ContainsFunc(x, func(c engine.ReasonCode) bool { return acknowledgedCodes[c] }):
		wantBucket, wantBlock = "", engine.BlockAcknowledged
	}
	if b.Bucket != wantBucket || b.Block != wantBlock {
		fail("wrong bucket or block")
	}
}

// TestPropertyLayersOnlyAppend (issue #16, issue #19 In scope 4.2; SAD §5.7
// "Layers only append"; SAD §5.3 step 10 "Layer order and masked reasons"):
// layers 2 and 3 only append. On every fixture, for each pair of
// randomProfileInput, with A base's assessment of a disease and B full's, B
// is A with X appended (checkAppended), X being in order SUSPENDED iff a
// disease suspension or a series suspension of a series that produced A
// applies (appliedSuspensions over engine.InfluencingSeries: seriesUsed and
// the series of every joined later run, of every Q109 twin the series later
// runs read at a boundary they skip, of every later segment's run a booster
// agreed with and of every agreeing evaluated birth date, including A3's
// doubt series, and the set of an agreeing removed reading; issue #53, Q131
// (a), issues #81 and #82), then the DECLARED_* code of the disease's active
// acknowledged declaration (activeAcknowledged). Every assessment passes
// checkAssessmentShape, and the influencing sets pass checkInfluencing. So
// that the series clause bites beyond seriesUsed, one draw in four, from its
// own generator (so randomProfileInput's draws are those of
// TestPropertyPending), adds to full one series suspension drawn from base's
// influencing sets minus their seriesUsed, when any is left.
// checkSubRangeSuspensions adds draws over an imprecise birth date, from the
// series that an agreeing evaluated date, its later runs, A3's doubt list or
// the agreeing removed reading contributes beyond the latest end's series
// and its later runs (since issue #82 also the skipped twins, the booster
// checks' series and the runs' doubt series, which LatestEndSeries does not
// hold).
//
// Counters (each must be reached): an infoOnly A with a non-empty X; an
// acknowledged B per acknowledged kind; an expired postponedUntil; SUSPENDED
// per suspension kind (disease, series); SUSPENDED by a series outside
// seriesUsed; SUSPENDED by a series only another birth date contributes; an
// acknowledged B over an outOfAge A; a SUSPENDED ⚪ B over a
// ⚪ A; and an A carrying NOT_ENTERED, FORGOT_CHILDHOOD and DECLARED_UNKNOWN
// (layers 6 and 7 reached).
func TestPropertyLayersOnlyAppend(t *testing.T) {
	t.Parallel()
	counts := map[string]int{}
	for _, fx := range fixtures(t) {
		rng := rand.New(rand.NewPCG(19, uint64(len(fx.name))))
		target := rand.New(rand.NewPCG(53, uint64(len(fx.name))))
		for range propertyRuns {
			full, base := randomProfileInput(t, rng, fx)
			outA, _ := evaluate(t, fx.engine, fx.snap, base)
			infl, err := engine.InfluencingSeries(fx.engine, base)
			if err != nil {
				t.Fatal(err)
			}
			if pool := checkInfluencing(t, fx.name, fx.engine, base, outA, infl); len(pool) > 0 && target.IntN(4) == 0 {
				full.Suspensions = append(full.Suspensions, engine.Suspension{Kind: engine.SuspendSeries, ID: pool[target.IntN(len(pool))]})
			}
			outB, _ := evaluate(t, fx.engine, fx.snap, full)
			for i, a := range outA.Assessments {
				b := outB.Assessments[i]
				checkAssessmentShape(t, fx.name, a)
				checkAssessmentShape(t, fx.name, b)
				var x []engine.ReasonCode
				applied, outside := appliedSuspensions(full, a, infl[a.Disease])
				if len(applied) > 0 {
					x = append(x, engine.ReasonSuspended)
				}
				ack, active := activeAcknowledged(full, a.Disease)
				if active {
					x = append(x, ack)
				}
				checkAppended(t, fx.name, full, a, b, x)

				for _, d := range full.Declarations {
					if d.Disease == a.Disease && d.Kind == engine.DeclaredPostponedUntil && !full.Today.Before(d.Until) {
						counts["expired postponedUntil"]++
					}
				}
				for _, c := range []engine.ReasonCode{engine.ReasonNotEntered, engine.ReasonForgotChildhood, engine.ReasonDeclaredUnknown} {
					if hasCode(a, c) {
						counts["A carries "+string(c)]++
					}
				}
				if len(x) == 0 {
					continue
				}
				if a.Block == engine.BlockInfoOnly {
					counts["infoOnly with non-empty X"]++
				}
				if active && b.Block == engine.BlockAcknowledged {
					counts["acknowledged "+string(ack)]++
					if a.Block == engine.BlockOutOfAge {
						counts["acknowledged over outOfAge"]++
					}
				}
				for k := range applied {
					counts["SUSPENDED by "+string(k)]++
				}
				if outside {
					counts["SUSPENDED by a series outside seriesUsed"]++
				}
				if len(applied) > 0 && !active && a.Bucket == engine.BucketUnknown && b.Bucket == engine.BucketUnknown {
					counts["SUSPENDED over ⚪"]++
				}
			}
		}
		checkSubRangeSuspensions(t, fx, counts)
	}
	requireCounters(t, counts,
		"infoOnly with non-empty X",
		"acknowledged "+string(engine.ReasonDeclaredImmune),
		"acknowledged "+string(engine.ReasonDeclaredDoctorAdvisedAgainst),
		"acknowledged "+string(engine.ReasonDeclaredPostponedUntil),
		"acknowledged "+string(engine.ReasonDeclaredDeclined),
		"expired postponedUntil",
		"SUSPENDED by "+string(engine.SuspendDisease),
		"SUSPENDED by "+string(engine.SuspendSeries),
		"SUSPENDED by a series outside seriesUsed",
		"SUSPENDED by a series only another birth date contributes",
		"acknowledged over outOfAge",
		"SUSPENDED over ⚪",
		"A carries "+string(engine.ReasonNotEntered),
		"A carries "+string(engine.ReasonForgotChildhood),
		"A carries "+string(engine.ReasonDeclaredUnknown),
	)
}

// checkSubRangeSuspensions is TestPropertyLayersOnlyAppend's draw over
// possible birth-date sub-ranges (issue #53 Acceptance: the series of any
// run or sub-range). Each draw is randomBirthRangeInput's base, with one
// series suspension added to full, drawn from the series that another
// agreeing evaluated birth date or its later runs, A3's doubt list at an
// agreeing date, or an agreeing removed reading contribute
// (engine.InfluencingSeries minus engine.LatestEndSeries), when any; B is A
// with SUSPENDED appended iff the suspension applies (appliedSuspensions).
// It counts "SUSPENDED by a series only another birth date contributes".
func checkSubRangeSuspensions(t *testing.T, fx fixture, counts map[string]int) {
	t.Helper()
	rng := rand.New(rand.NewPCG(5354, uint64(len(fx.name))))
	for range propertyRuns {
		base, _ := randomBirthRangeInput(t, rng, fx.snap)
		outA, _ := evaluate(t, fx.engine, fx.snap, base)
		infl, err := engine.InfluencingSeries(fx.engine, base)
		if err != nil {
			t.Fatal(err)
		}
		checkInfluencing(t, fx.name, fx.engine, base, outA, infl)
		latest, err := engine.LatestEndSeries(fx.engine, base)
		if err != nil {
			t.Fatal(err)
		}
		var pool []string
		for _, a := range outA.Assessments {
			for _, id := range infl[a.Disease] {
				if !slices.Contains(latest[a.Disease], id) {
					pool = append(pool, id)
				}
			}
		}
		if len(pool) == 0 {
			continue
		}
		id := pool[rng.IntN(len(pool))]
		full := base
		full.Suspensions = []engine.Suspension{{Kind: engine.SuspendSeries, ID: id}}
		outB, _ := evaluate(t, fx.engine, fx.snap, full)
		for i, a := range outA.Assessments {
			b := outB.Assessments[i]
			checkAssessmentShape(t, fx.name, b)
			var x []engine.ReasonCode
			if applied, _ := appliedSuspensions(full, a, infl[a.Disease]); len(applied) > 0 {
				x = append(x, engine.ReasonSuspended)
				if !slices.Contains(latest[a.Disease], id) {
					counts["SUSPENDED by a series only another birth date contributes"]++
				}
			}
			checkAppended(t, fx.name, full, a, b, x)
		}
	}
}

// requireCounters logs counts and fails, naming them, when any of names was
// never reached (the property went vacuous on that clause).
func requireCounters(t *testing.T, counts map[string]int, names ...string) {
	t.Helper()
	var zero []string
	for _, n := range names {
		if counts[n] == 0 {
			zero = append(zero, n)
		}
	}
	t.Logf("counters: %v", counts)
	if len(zero) > 0 {
		t.Errorf("counters never reached: %q", zero)
	}
}

// TestPropertyPending (issue #16 In scope 9, issue #19 In scope 4.3; SAD
// §5.7 "Pending", §5.3 step 11): on the pairs of
// TestPropertyLayersOnlyAppend (the same generator and seed), base's
// historyIncompletePending lists, in rule-set order, exactly the diseases
// whose A carries NOT_ENTERED, and full's lists those of them that have no
// active acknowledged declaration in full. So a suspension neither keeps nor
// releases a disease.
//
// Counters: a non-empty pending list, and a disease released by a
// declaration.
func TestPropertyPending(t *testing.T) {
	t.Parallel()
	counts := map[string]int{}
	for _, fx := range fixtures(t) {
		rng := rand.New(rand.NewPCG(19, uint64(len(fx.name))))
		for range propertyRuns {
			full, base := randomProfileInput(t, rng, fx)
			outA, _ := evaluate(t, fx.engine, fx.snap, base)
			outB, _ := evaluate(t, fx.engine, fx.snap, full)
			var wantA, wantB []string
			for i, a := range outA.Assessments {
				checkAssessmentShape(t, fx.name, a)
				checkAssessmentShape(t, fx.name, outB.Assessments[i])
				if !hasCode(a, engine.ReasonNotEntered) {
					continue
				}
				wantA = append(wantA, a.Disease)
				if _, active := activeAcknowledged(full, a.Disease); active {
					counts["released by a declaration"]++
					continue
				}
				wantB = append(wantB, a.Disease)
			}
			if !slices.Equal(outA.HistoryIncompletePending, wantA) || !slices.Equal(outB.HistoryIncompletePending, wantB) {
				t.Fatalf("%s: pending base %v, full %v; want %v and %v (full input %+v)",
					fx.name, outA.HistoryIncompletePending, outB.HistoryIncompletePending, wantA, wantB, full)
			}
			if len(wantA) > 0 {
				counts["non-empty pending"]++
			}
		}
	}
	requireCounters(t, counts, "non-empty pending", "released by a declaration")
}

// TestPropertyRuleSuspensionScope (issue #17, issue #19 In scope 4.4; SAD
// §5.7 "Rule suspension scope", F11.8, §5.3 step 10 layer 3): a rule
// suspension changes only results the rule produced. On illustrative-switch,
// illustrative-boosters and illustrative-pregnancy, A is base's assessment
// of a draw of randomProfileInput and B is the assessment of base plus one
// {kind: rule} suspension of a rule of the snapshot, drawn uniformly. Since
// issue #82 it also draws TestPropertyBoosterDatesUnderRuleInEffect's split
// illustrative-boosters timelines and inputs (boosterVariant, boosterInput,
// own seed; a variant Validate rejects is drawn again), one rule of each
// variant suspended (checkRuleSuspension). base has no other suspension
// and no acknowledged declaration, so any change comes from the rule
// suspension. For each disease:
//   - B equals A, or B is A with SUSPENDED appended (checkAppended), and
//     only on the rule's own disease;
//   - for a sameProduct rule, SUSPENDED iff A carries SWITCHED_PRODUCT;
//   - for a prePregnancy rule, SUSPENDED iff A carries PRE_PREGNANCY;
//   - for a booster rule, SUSPENDED whenever A carries BOOSTER_DUE and not
//     BIRTH_DATE_IMPRECISE, and the rule is in effect today or is a
//     successor whose validFrom lies in (today, O] of A's shown booster
//     (step 8 checked the dates against it; issue #82, Q166, Q184): step 4's
//     ⚪ for disagreeing birth-date ends keeps an end's BOOSTER_DUE but is
//     not step 8's result, so it carries no booster rule
//     (assessBase's doc comment, compareResults in engine/ends.go, SAD §5.3
//     step 10 layer 3). On the fixtures every rule is unbounded, so the
//     successor case is the split variants';
//   - for an extraDose rule, only the disease clause, except on the issue
//     #97 draws below.
//
// The engine's applied set for booster and extraDose rules cannot be read
// from the output, so those kinds are checked in one direction only.
//
// Since issue #97 it also draws extraVariant's split illustrative-switch
// timelines of hepb-birth-dose with extraInput's hepb histories near the
// cut (own seed; a rejected variant is drawn again), each hepb extraDose
// rule of the variant suspended in turn, and checks them with
// checkExtraRuleReach too: a rule the shown next dose rests on, read
// through the variant without it, gives SUSPENDED, and a rule that starts
// after today and after the shown overdue date changes nothing (Q254,
// Q256).
//
// Counters: SUSPENDED from each of the four rule kinds and from a successor
// booster rule not yet in effect, and a sameProduct suspension that did not
// apply. The issue #97 draws keep their own, so they feed none of these: an
// extraDose rule that only a later run can apply deciding SUSPENDED over a
// shown next dose, and an extraDose rule starting after O changing nothing.
func TestPropertyRuleSuspensionScope(t *testing.T) {
	t.Parallel()
	want := []string{"illustrative-boosters", "illustrative-pregnancy", "illustrative-switch"}
	var fxs []fixture
	for _, fx := range fixtures(t) {
		if slices.Contains(want, fx.name) {
			fxs = append(fxs, fx)
		}
	}
	if len(fxs) != len(want) {
		t.Fatalf("found %d of the fixtures %v", len(fxs), want)
	}
	counts := map[string]int{}
	for _, fx := range fxs {
		rng := rand.New(rand.NewPCG(19, uint64(len(fx.name))))
		for range propertyRuns {
			_, base := randomProfileInput(t, rng, fx)
			r := fx.snap.Rules[rng.IntN(len(fx.snap.Rules))]
			checkRuleSuspension(t, fx.name, fx.engine, fx.snap, base, r, counts)
		}
	}
	// Successor booster rules (issue #82, Q166, Q184): boosterVariant's
	// split tetanus and flu booster timelines with boosterInput's dated,
	// level-4 and history cases around the cut, one rule of the variant
	// suspended. A rejected variant is drawn again.
	base := loadSnapshot(t, "illustrative-boosters")
	rng := rand.New(rand.NewPCG(82, 166))
	for cases := 0; cases < propertyRuns; {
		s, cut := boosterVariant(t, rng, base)
		if len(ruleset.Rejects(ruleset.Validate(s))) > 0 {
			continue
		}
		e, err := engine.New(s)
		if err != nil {
			t.Fatal(err)
		}
		cases++
		in := boosterInput(rng, cut)
		checkRuleSuspension(t, "illustrative-boosters~82", e, s, in, s.Rules[rng.IntN(len(s.Rules))], counts)
	}
	// Successor extraDose rules (issue #97, Q254): extraVariant's split
	// hepb-birth-dose timelines with extraInput's hepb histories near the
	// cut, each hepb extraDose rule of the variant suspended in turn. A
	// rejected variant is drawn again. They keep their own counters, so
	// they feed none of the counters above.
	sw := loadSnapshot(t, "illustrative-switch")
	rng = rand.New(rand.NewPCG(97, 254))
	extra := map[string]int{}
	for cases := 0; cases < propertyRuns; {
		s, cut := extraVariant(t, rng, sw)
		if len(ruleset.Rejects(ruleset.Validate(s))) > 0 {
			continue
		}
		e, err := engine.New(s)
		if err != nil {
			t.Fatal(err)
		}
		cases++
		in := extraInput(rng, cut)
		for _, r := range s.Rules {
			if r.Disease == "hepb" && r.Kind == ruleset.RuleExtraDose {
				checkRuleSuspension(t, "illustrative-switch~97", e, s, in, r, extra)
				checkExtraRuleReach(t, e, s, in, r, extra)
			}
		}
	}
	requireCounters(t, counts,
		"SUSPENDED by "+string(ruleset.RuleSameProduct),
		"SUSPENDED by "+string(ruleset.RulePrePregnancy),
		"SUSPENDED by "+string(ruleset.RuleBooster),
		"SUSPENDED by "+string(ruleset.RuleExtraDose),
		"sameProduct not applied",
		"SUSPENDED by a successor booster rule",
	)
	requireCounters(t, extra,
		"a later run's extraDose rule decides SUSPENDED",
		"an extraDose rule starting after O changes nothing",
	)
}

// checkExtraRuleReach is TestPropertyRuleSuspensionScope's check of an
// extraDose rule r of an extraVariant s (issue #97, Q254; F11.8, P1), when
// A, base's hepb assessment, shows a next dose:
//   - when the variant without r gives another hepb assessment, A rests on
//     r, so suspending r gives SUSPENDED;
//   - when r starts after today and after A's overdue date, no run applies
//     r (its records are all on or before today, and illustrative-switch
//     has no maximum age, so no cap moves O before a boundary a run was
//     made at), so suspending r changes nothing.
//
// Counters: a rule that starts after today (so only a later run can apply
// it) decides SUSPENDED, and one that starts after O changes nothing.
func checkExtraRuleReach(t *testing.T, e *engine.Engine, s *ruleset.Snapshot, in engine.Input, r ruleset.Rule, counts map[string]int) {
	t.Helper()
	outA, _ := evaluate(t, e, s, in)
	a := pick(t, outA, "hepb")
	if a.NextDose == nil {
		return
	}
	outB, _ := evaluate(t, e, s, suspendRule(cloneProfileInput(in), r.ID))
	got := hasCode(pick(t, outB, "hepb"), engine.ReasonSuspended)
	without := cloneSnapshot(s)
	without.Rules = slices.DeleteFunc(slices.Clone(s.Rules), func(x ruleset.Rule) bool { return x.ID == r.ID })
	ew, err := engine.New(without)
	if err != nil {
		t.Fatal(err)
	}
	outW, _ := evaluate(t, ew, without, in)
	if w := pick(t, outW, "hepb"); !reflect.DeepEqual(w, a) && !got {
		t.Fatalf("illustrative-switch~97: hepb rests on %s (without it: %+v) but suspending it keeps\n  %+v\n  (input %+v, rules %+v)",
			r.ID, w, a, in, s.Rules)
	}
	from, _, hasFrom, _ := windowOf(ruleset.Series{ValidFrom: r.ValidFrom, ValidTo: r.ValidTo})
	later := hasFrom && in.Today.Before(from)
	if later && a.NextDose.Overdue.Before(from) {
		if got {
			t.Fatalf("illustrative-switch~97: suspending %s, which starts after O, gives SUSPENDED over\n  %+v\n  (input %+v, rules %+v)",
				r.ID, a, in, s.Rules)
		}
		counts["an extraDose rule starting after O changes nothing"]++
	}
	if got && later {
		counts["a later run's extraDose rule decides SUSPENDED"]++
	}
}

// checkRuleSuspension is TestPropertyRuleSuspensionScope's check of one
// base input with no suspension and no acknowledged declaration, and of
// base plus a rule suspension of r.
func checkRuleSuspension(t *testing.T, name string, e *engine.Engine, s *ruleset.Snapshot, base engine.Input, r ruleset.Rule, counts map[string]int) {
	t.Helper()
	suspended := cloneProfileInput(base)
	suspended.Suspensions = []engine.Suspension{{Kind: engine.SuspendRule, ID: r.ID}}
	outA, _ := evaluate(t, e, s, base)
	outB, _ := evaluate(t, e, s, suspended)
	from, _, hasFrom, _ := windowOf(ruleset.Series{ValidFrom: r.ValidFrom, ValidTo: r.ValidTo})
	successor := hasFrom && base.Today.Before(from)
	for i, a := range outA.Assessments {
		b := outB.Assessments[i]
		checkAssessmentShape(t, name, a)
		checkAssessmentShape(t, name, b)
		got := hasCode(b, engine.ReasonSuspended)
		var x []engine.ReasonCode
		if got {
			x = []engine.ReasonCode{engine.ReasonSuspended}
		}
		checkAppended(t, name, suspended, a, b, x)
		if a.Disease != r.Disease {
			if got {
				t.Fatalf("%s: suspending rule %s of %s suspends %s %+v (input %+v)", name, r.ID, r.Disease, a.Disease, b, suspended)
			}
			continue
		}
		var wantSuspended, oneWay bool
		switch r.Kind {
		case ruleset.RuleSameProduct:
			wantSuspended = hasCode(a, engine.ReasonSwitchedProduct)
		case ruleset.RulePrePregnancy:
			wantSuspended = hasCode(a, engine.ReasonPrePregnancy)
		case ruleset.RuleBooster:
			reached := ruleInEffect(r, base.Today) || successor && a.NextDose != nil && !a.NextDose.Overdue.Before(from)
			wantSuspended, oneWay = reached && hasCode(a, engine.ReasonBoosterDue) && !hasCode(a, engine.ReasonBirthDateImprecise), true
		default:
			wantSuspended, oneWay = false, true
		}
		if got != wantSuspended && (!oneWay || wantSuspended) {
			t.Fatalf("%s: suspending %s rule %s gives SUSPENDED %v, want %v\n  base %+v\n  got  %+v\n  (input %+v)",
				name, r.Kind, r.ID, got, wantSuspended, a, b, suspended)
		}
		switch {
		case got && successor && r.Kind == ruleset.RuleBooster:
			counts["SUSPENDED by a successor booster rule"]++
		case got:
			counts["SUSPENDED by "+string(r.Kind)]++
		case r.Kind == ruleset.RuleSameProduct:
			counts["sameProduct not applied"]++
		}
	}
}

// suspensionDays returns the days of the birth range [lo, hi] that
// TestPropertySuspensionOverBirthRange evaluates as exact birth dates: every
// day for a month-precise birth date; for a year-precise one, every 7th day
// from lo, hi, and the days within 2 of each point where a series of
// disease can change its verdict at an age: ref − span for each age span of
// its series (startAge min and max, maxAgeStart, maxAgeComplete,
// catchUpAfterAge), ref being today or a validity boundary of the disease
// after today (a later run's evaluation date). Month arithmetic clamps, so
// ref − span is only near the day b with b + span = ref, hence the margin.
// Every day of a year range would cost several times as much, and the
// checks also run under -race and on wasm.
func suspensionDays(s *ruleset.Snapshot, disease string, lo, hi, today engine.Date, year bool) []engine.Date {
	var out []engine.Date
	step := 1
	if year {
		step = 7
	}
	for d := lo; !d.After(hi); d = d.AddDays(step) {
		out = append(out, d)
	}
	out = append(out, hi)
	if year {
		refs := []engine.Date{today}
		for _, b := range boundaries(s, disease) {
			if b.After(today) {
				refs = append(refs, b)
			}
		}
		for _, sr := range s.Series {
			if sr.Disease != disease {
				continue
			}
			spans := []*ruleset.Span{sr.MaxAgeStart, sr.MaxAgeComplete, sr.CatchUpAfterAge}
			if sr.StartAge != nil {
				spans = append(spans, &sr.StartAge.Min, sr.StartAge.Max)
			}
			for _, sp := range spans {
				if sp == nil {
					continue
				}
				for _, ref := range refs {
					x := ref.AddSpan(ruleset.Span{N: -sp.N, Unit: sp.Unit})
					for i := -2; i <= 2; i++ {
						if d := x.AddDays(i); !d.Before(lo) && !d.After(hi) {
							out = append(out, d)
						}
					}
				}
			}
		}
	}
	slices.SortFunc(out, engine.Date.Compare)
	return slices.Compact(out)
}

// randomBirthRangeInput is randomDayInput's today and birth date with no
// dose, the birth date cut to its month or, half the time (year), its year:
// an input whose result spans possible birth-date sub-ranges (issue #54).
func randomBirthRangeInput(t testing.TB, rng *rand.Rand, s *ruleset.Snapshot) (in engine.Input, year bool) {
	t.Helper()
	day := randomDayInput(t, rng, s)
	v, year := day.Profile.Birth.Value[:7], rng.IntN(2) == 0
	birth := engine.RecalledDate{Value: v, Precision: engine.Month}
	if year {
		birth = engine.RecalledDate{Value: v[:4], Precision: engine.Year}
	}
	return engine.Input{Today: day.Today, Profile: engine.Profile{Birth: birth}, Doses: []engine.DoseRecord{}}, year
}

// TestPropertySuspensionOverBirthRange (issue #54, owner decision Q131 (a);
// SAD §5.7, F11.8, P1): a suspended item never stays actionable over an
// imprecise birth date. On every fixture, each draw is randomDayInput's
// today and birth date with no dose, the birth date cut to its month or,
// half the time, its year, and one {series} suspension of a series of the
// snapshot, drawn uniformly. Where the range's result for the series'
// disease without the suspension has a next dose, each day of
// suspensionDays is evaluated as an exact birth date with the suspension;
// when some day's result for that disease carries SUSPENDED, the range's
// result with the suspension has no next dose. A range whose result has no
// next dose without the suspension has none with it (layers only append),
// so the other draws are skipped.
//
// Counters (each must be reached): an exact day SUSPENDED; and the fix
// decides: an exact day SUSPENDED whose series is not in the range's
// seriesUsed, so that a series of another evaluated birth date, of a later
// run or from A3's doubt list decides it (issue #81, Q168).
func TestPropertySuspensionOverBirthRange(t *testing.T) {
	t.Parallel()
	counts := map[string]int{}
	for _, fx := range fixtures(t) {
		rng := rand.New(rand.NewPCG(54, uint64(len(fx.name))))
		for range propertyRuns {
			bare, year := randomBirthRangeInput(t, rng, fx.snap)
			birth := bare.Profile.Birth
			sr := fx.snap.Series[rng.IntN(len(fx.snap.Series))]
			in := bare
			in.Suspensions = []engine.Suspension{{Kind: engine.SuspendSeries, ID: sr.ID}}
			outBare, _ := evaluate(t, fx.engine, fx.snap, bare)
			if pick(t, outBare, sr.Disease).NextDose == nil {
				continue
			}
			out, _ := evaluate(t, fx.engine, fx.snap, in)
			a := pick(t, out, sr.Disease)
			lo, hi, ok := testPeriod(birth, in.Today)
			if !ok {
				t.Fatalf("%s: no birth range for %+v", fx.name, birth)
			}
			for _, d := range suspensionDays(fx.snap, sr.Disease, lo, hi, in.Today, year) {
				exact := in
				exact.Profile.Birth = dayDate(d.String())
				e, _ := evaluate(t, fx.engine, fx.snap, exact)
				if !hasCode(pick(t, e, sr.Disease), engine.ReasonSuspended) {
					continue
				}
				counts["an exact day SUSPENDED"]++
				if !slices.Contains(a.SeriesUsed, sr.ID) {
					counts["the fix decides"]++
				}
				if a.NextDose != nil {
					t.Fatalf("%s %s: birth %s is SUSPENDED by %s, but the range %+v keeps its next dose %+v\n  (input %+v)",
						fx.name, sr.Disease, d, sr.ID, birth, a, in)
				}
				break
			}
		}
	}
	requireCounters(t, counts, "an exact day SUSPENDED", "the fix decides")
}
