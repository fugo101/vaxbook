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
//     are drawn only by TestPropertyRuleSuspensionScope, so that layer 3's
//     applied rules, which the output does not show, never decide here;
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
// acknowledged declaration in in, written from sad:383 and EQ23 apart from
// the engine: immune, doctorAdvisedAgainst and declined are always active,
// and postponedUntil is active iff today < until.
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
// the disease, a series suspension iff its ID is in a's seriesUsed. An
// unknown ID never applies.
func appliedSuspensions(in engine.Input, a engine.Assessment) map[engine.SuspensionKind]bool {
	out := map[engine.SuspensionKind]bool{}
	for _, s := range in.Suspensions {
		if s.Kind == engine.SuspendDisease && s.ID == a.Disease || s.Kind == engine.SuspendSeries && slices.Contains(a.SeriesUsed, s.ID) {
			out[s.Kind] = true
		}
	}
	return out
}

// checkAppended checks that b is a with the codes x appended (SAD §5.3 step
// 10, sad:387): the same seriesUsed and estimated; reasons R + x, plus a
// trailing INFO_ONLY when a is infoOnly, R being a's reasons without that
// INFO_ONLY; b equal to a when x is empty; otherwise no next dose or
// products, and infoOnly if a was, else acknowledged when x holds a
// DECLARED_* code, else ⚪.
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
// "Layers only append", sad:387): layers 2 and 3 only append. On every
// fixture, for each pair of randomProfileInput, with A base's assessment of
// a disease and B full's, B is A with X appended (checkAppended), X being in
// order SUSPENDED iff a disease or series suspension applies
// (appliedSuspensions), then the DECLARED_* code of the disease's active
// acknowledged declaration (activeAcknowledged). Every assessment passes
// checkAssessmentShape.
//
// Counters (each must be reached): an infoOnly A with a non-empty X; an
// acknowledged B per acknowledged kind; an expired postponedUntil; SUSPENDED
// per suspension kind (disease, series); an acknowledged B over an outOfAge
// A; a SUSPENDED ⚪ B over a ⚪ A; and an A carrying NOT_ENTERED,
// FORGOT_CHILDHOOD and DECLARED_UNKNOWN (layers 6 and 7 reached).
func TestPropertyLayersOnlyAppend(t *testing.T) {
	t.Parallel()
	counts := map[string]int{}
	for _, fx := range fixtures(t) {
		rng := rand.New(rand.NewPCG(19, uint64(len(fx.name))))
		for range propertyRuns {
			full, base := randomProfileInput(t, rng, fx)
			outA, _ := evaluate(t, fx.engine, base)
			outB, _ := evaluate(t, fx.engine, full)
			for i, a := range outA.Assessments {
				b := outB.Assessments[i]
				checkAssessmentShape(t, fx.name, a)
				checkAssessmentShape(t, fx.name, b)
				var x []engine.ReasonCode
				applied := appliedSuspensions(full, a)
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
				if len(applied) > 0 && !active && a.Bucket == engine.BucketUnknown && b.Bucket == engine.BucketUnknown {
					counts["SUSPENDED over ⚪"]++
				}
			}
		}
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
		"acknowledged over outOfAge",
		"SUSPENDED over ⚪",
		"A carries "+string(engine.ReasonNotEntered),
		"A carries "+string(engine.ReasonForgotChildhood),
		"A carries "+string(engine.ReasonDeclaredUnknown),
	)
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
// §5.7 "Pending", sad:408, step 11): on the pairs of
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
			outA, _ := evaluate(t, fx.engine, base)
			outB, _ := evaluate(t, fx.engine, full)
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
// §5.7 "Rule suspension scope", F11.8, sad:384): a rule suspension changes
// only results the rule produced. On illustrative-switch,
// illustrative-boosters and illustrative-pregnancy, A is base's assessment
// of a draw of randomProfileInput and B is the assessment of base plus one
// {kind: rule} suspension of a rule of the snapshot, drawn uniformly. base
// has no other suspension and no acknowledged declaration, so any change
// comes from the rule suspension. For each disease:
//   - B equals A, or B is A with SUSPENDED appended (checkAppended), and
//     only on the rule's own disease;
//   - for a sameProduct rule, SUSPENDED iff A carries SWITCHED_PRODUCT;
//   - for a prePregnancy rule, SUSPENDED iff A carries PRE_PREGNANCY;
//   - for a booster rule, SUSPENDED whenever A carries BOOSTER_DUE and not
//     BIRTH_DATE_IMPRECISE: step 4's ⚪ for disagreeing birth-date ends keeps
//     an end's BOOSTER_DUE but is not step 8's result, so it carries no
//     booster rule (engine/engine.go:623–626, engine/ends.go:167, sad:384);
//   - for an extraDose rule, only the disease clause.
//
// The engine's applied set for booster and extraDose rules cannot be read
// from the output, so those kinds are checked in one direction only.
//
// Counters: SUSPENDED from each of the four rule kinds, and a sameProduct
// suspension that did not apply.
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
			suspended := cloneProfileInput(base)
			suspended.Suspensions = []engine.Suspension{{Kind: engine.SuspendRule, ID: r.ID}}
			outA, _ := evaluate(t, fx.engine, base)
			outB, _ := evaluate(t, fx.engine, suspended)
			for i, a := range outA.Assessments {
				b := outB.Assessments[i]
				checkAssessmentShape(t, fx.name, a)
				checkAssessmentShape(t, fx.name, b)
				got := hasCode(b, engine.ReasonSuspended)
				var x []engine.ReasonCode
				if got {
					x = []engine.ReasonCode{engine.ReasonSuspended}
				}
				checkAppended(t, fx.name, suspended, a, b, x)
				if a.Disease != r.Disease {
					if got {
						t.Fatalf("%s: suspending rule %s of %s suspends %s %+v (input %+v)", fx.name, r.ID, r.Disease, a.Disease, b, suspended)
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
					wantSuspended, oneWay = hasCode(a, engine.ReasonBoosterDue) && !hasCode(a, engine.ReasonBirthDateImprecise), true
				default:
					wantSuspended, oneWay = false, true
				}
				if got != wantSuspended && (!oneWay || wantSuspended) {
					t.Fatalf("%s: suspending %s rule %s gives SUSPENDED %v, want %v\n  base %+v\n  got  %+v\n  (input %+v)",
						fx.name, r.Kind, r.ID, got, wantSuspended, a, b, suspended)
				}
				switch {
				case got:
					counts["SUSPENDED by "+string(r.Kind)]++
				case r.Kind == ruleset.RuleSameProduct:
					counts["sameProduct not applied"]++
				}
			}
		}
	}
	requireCounters(t, counts,
		"SUSPENDED by "+string(ruleset.RuleSameProduct),
		"SUSPENDED by "+string(ruleset.RulePrePregnancy),
		"SUSPENDED by "+string(ruleset.RuleBooster),
		"SUSPENDED by "+string(ruleset.RuleExtraDose),
		"sameProduct not applied",
	)
}
