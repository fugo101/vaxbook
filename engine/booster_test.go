package engine_test

import (
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/fugo101/vaxbook/engine"
	"github.com/fugo101/vaxbook/ruleset"
)

// Engine tests of the disease-level rules outside the goldens (issue #17,
// S6; SAD §5.3 steps 2, 5 and 8, step 10 layer 3). The fixtures are
// illustrative-switch and illustrative-boosters, or in-test variants of
// them; the derivation notation is the golden README's "S6 derivations".
// Several tests start from a golden's input:
//   - g1: f13-hepb-birth-dose-6in1-complete (birth 2026-01-01, m1 hepb-mono
//     01-01, h1–h3 hexa 03-01, 04-01, 05-01, today 2026-07-01);
//   - g2: f13-rotarix-rotateq-switched-product (r1 rotarix 03-01, r2
//     rotateq 05-01, today 2026-06-01);
//   - g4: booster-every-n-overdue (birth 2000-01-01, tetanus t1–t3
//     2000-03-01, 04-01, 05-01, t4 2015-06-01, today 2026-06-01);
//   - g5: booster-treat-as-due-level-4 (t1, t2 dated, t3 level 4);
//   - g6: booster-treat-as-due-adult-not-entered (birth 1981-06-15, no
//     dose, notFinished at today 2026-06-15).
//
// Every assessment also passes checkAssessmentShape (historyOutput). Each
// test's doc names the logic it pins: removing that logic makes it fail.

var (
	completeR  = engine.Reason{Code: engine.ReasonComplete}
	boosterDue = engine.Reason{Code: engine.ReasonBoosterDue}
	switched   = engine.Reason{Code: engine.ReasonSwitchedProduct}
	rotaSafest = safest("rotarix", "rota-rotarix", "rotateq", "rota-rotateq")
	rotaBoth   = []string{"rota-rotarix", "rota-rotateq"}
	hexaUsed   = []string{"hepb-hexa"}
	tetUsed    = []string{"tetanus-primary"}
	fluUsed    = []string{"flu-primary"}
)

// goldenInput decodes the input of the golden file name.
func goldenInput(t testing.TB, name string) engine.Input {
	t.Helper()
	g := readGolden(t, filepath.Join("testdata", "golden", name+".json"))
	in, err := engine.DecodeInput(g.Input)
	if err != nil {
		t.Fatal(err)
	}
	return in
}

// ruleVariant loads the fixture, changes it with mutate, checks that the
// variant is still a valid rule set whose Validate Warns have exactly the
// codes warns, in order, as newEngine does, and returns its engine.
func ruleVariant(t testing.TB, fixture string, mutate func(*ruleset.Snapshot), warns ...ruleset.ProblemCode) *engine.Engine {
	t.Helper()
	s := loadSnapshot(t, fixture)
	mutate(s)
	var got []ruleset.ProblemCode
	for _, p := range ruleset.Validate(s) {
		if p.Severity == ruleset.Reject {
			t.Fatalf("variant of %s rejected: %v", fixture, p)
		}
		got = append(got, p.Code)
	}
	if !slices.Equal(got, warns) {
		t.Fatalf("variant of %s: Validate gives %v, want %v", fixture, got, warns)
	}
	e, err := engine.New(s)
	if err != nil {
		t.Fatalf("engine.New(variant of %s): %v", fixture, err)
	}
	return e
}

// ruleIn returns the rule id of s.
func ruleIn(t testing.TB, s *ruleset.Snapshot, id string) *ruleset.Rule {
	t.Helper()
	i := slices.IndexFunc(s.Rules, func(r ruleset.Rule) bool { return r.ID == id })
	if i < 0 {
		t.Fatalf("no rule %s", id)
	}
	return &s.Rules[i]
}

func rulesetDate(t testing.TB, s string) *ruleset.Date {
	t.Helper()
	d, err := ruleset.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return &d
}

func at(t testing.TB, disease string, b engine.Bucket, nd *engine.NextDose, series []string, est bool, reasons ...engine.Reason) engine.Assessment {
	t.Helper()
	return engine.Assessment{Disease: disease, Bucket: b, NextDose: nd, SeriesUsed: series, Estimated: est, Reasons: reasons}
}

// suspendRule returns in with one rule suspension.
func suspendRule(in engine.Input, id string) engine.Input {
	in.Suspensions = []engine.Suspension{{Kind: engine.SuspendRule, ID: id}}
	return in
}

// TestStoredImmuneOnBoosterDiseaseIgnored (#62, Q133 (a); F13.2 "Đã có miễn
// dịch" ("Already immune") for tetanus): a stored immune declaration on a
// disease with a booster rule, whatever the rule's window, is ignored, so
// the engine advises: Validate reports nothing and the output is the output
// without the declaration. That F13.2 row's non-selectability is a
// write-side rule. On a disease with no booster rule an immune declaration
// is the S5 acknowledged result. The ended rule's rule set gets only the
// RULE_VALIDITY_BOUNDED Warn (issue #63).
func TestStoredImmuneOnBoosterDiseaseIgnored(t *testing.T) {
	t.Parallel()
	base := goldenInput(t, "booster-every-n-overdue")
	immune := func(disease string) engine.Input {
		in := goldenInput(t, "booster-every-n-overdue")
		in.Declarations = []engine.Declaration{declaration(t, disease, engine.DeclaredImmune, "2026-06-01", "")}
		return in
	}
	ended := ruleVariant(t, "illustrative-boosters", func(s *ruleset.Snapshot) {
		ruleIn(t, s, "tetanus-booster").ValidTo = rulesetDate(t, "2020-01-01")
	}, ruleset.RuleValidityBounded)
	for _, c := range []struct {
		name    string
		e       *engine.Engine
		disease string
	}{
		{"tetanus (every N)", loadEngine(t, "illustrative-boosters"), "tetanus"},
		{"flu (seasonal)", loadEngine(t, "illustrative-boosters"), "flu"},
		{"tetanus, rule window ended", ended, "tetanus"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			in := immune(c.disease)
			if got := c.e.Validate(in); got != nil {
				t.Errorf("Validate = %v, want no problem", got)
			}
			got, want := historyOutput(t, c.e, in), historyOutput(t, c.e, base)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("output\n  %+v\nwant the output without the declaration\n  %+v", got, want)
			}
			a, w := pick(t, got, c.disease), pick(t, want, c.disease)
			if a.Block == engine.BlockAcknowledged {
				t.Errorf("%s is acknowledged: %+v", c.disease, a)
			}
			boosterDue := func(r engine.Reason) bool { return r.Code == engine.ReasonBoosterDue }
			if slices.ContainsFunc(w.Reasons, boosterDue) && !slices.ContainsFunc(a.Reasons, boosterDue) {
				t.Errorf("%s lost BOOSTER_DUE: %+v", c.disease, a)
			}
		})
	}
	// The ignored declaration still has its other members checked (#62 A1
	// Default): createdAt, and one declaration per disease.
	for _, c := range []struct {
		name string
		ds   []engine.Declaration
		want engine.Problem
	}{
		{"createdAt out of range", []engine.Declaration{declaration(t, "tetanus", engine.DeclaredImmune, "2200-01-01", "")},
			engine.Problem{Code: engine.OutOfRange, Path: "/declarations/0/createdAt", Scope: engine.ScopeInput}},
		{"no createdAt", []engine.Declaration{{Disease: "tetanus", Kind: engine.DeclaredImmune}},
			engine.Problem{Code: engine.Required, Path: "/declarations/0/createdAt", Scope: engine.ScopeInput}},
		{"second declaration of the disease", []engine.Declaration{declaration(t, "tetanus", engine.DeclaredImmune, "2026-06-01", ""),
			declaration(t, "tetanus", engine.DeclaredDeclined, "2026-06-01", "")},
			engine.Problem{Code: engine.DuplicateValue, Path: "/declarations/1/disease", Params: engine.ProblemParams{Disease: "tetanus"}, Scope: engine.ScopeInput}},
	} {
		t.Run("still checked: "+c.name, func(t *testing.T) {
			t.Parallel()
			in := goldenInput(t, "booster-every-n-overdue")
			in.Declarations = c.ds
			if got, want := loadEngine(t, "illustrative-boosters").Validate(in), []engine.Problem{c.want}; !reflect.DeepEqual(got, want) {
				t.Errorf("Validate =\n  %v\nwant\n  %v", got, want)
			}
		})
	}
	// hepb has no booster rule. g1 without m1: h1–h3 complete the series,
	// then layer 2 acknowledges it (S5).
	t.Run("hepb, no booster rule", func(t *testing.T) {
		t.Parallel()
		e := loadEngine(t, "illustrative-switch")
		in := goldenInput(t, "f13-hepb-birth-dose-6in1-complete")
		in.Doses = in.Doses[1:]
		in.Declarations = []engine.Declaration{declaration(t, "hepb", engine.DeclaredImmune, "2026-07-01", "")}
		if got := e.Validate(in); got != nil {
			t.Errorf("Validate = %v, want no problem", got)
		}
		checkAssessment(t, pick(t, historyOutput(t, e, in), "hepb"),
			acknowledgedAt("hepb", hexaUsed, false, completeR, engine.Reason{Code: engine.ReasonDeclaredImmune}))
	})
}

// TestRuleSuspension (In scope 9, F11.8): a rule suspension appends
// SUSPENDED (⚪) only to an assessment the rule produced. Pins the
// applied-rule tracking of each kind (rows 1–3: the extraDose removal, the
// SWITCHED_PRODUCT emission, the booster end) and its restriction to rules
// that applied (rows 4–6).
func TestRuleSuspension(t *testing.T) {
	t.Parallel()
	sw, bo := loadEngine(t, "illustrative-switch"), loadEngine(t, "illustrative-boosters")
	g1, g2 := goldenInput(t, "f13-hepb-birth-dose-6in1-complete"), goldenInput(t, "f13-rotarix-rotateq-switched-product")
	g4 := goldenInput(t, "booster-every-n-overdue")

	// 1. hepb-birth-dose removed m1 (In scope 5) → ✅ [COMPLETE] suspended.
	checkAssessment(t, pick(t, historyOutput(t, sw, suspendRule(g1, "hepb-birth-dose")), "hepb"),
		unknownAt("hepb", hexaUsed, false, completeR, suspended))
	// 2. rota-same-product emitted SWITCHED_PRODUCT → ⚪, no nextDose or
	// products.
	checkAssessment(t, pick(t, historyOutput(t, sw, suspendRule(g2, "rota-same-product")), "rota"),
		unknownAt("rota", rotaBoth, false, rotaSafest, switched, suspended))
	// 3. tetanus-booster produced the 🔴 booster → ⚪, no nextDose.
	checkAssessment(t, pick(t, historyOutput(t, bo, suspendRule(g4, "tetanus-booster")), "tetanus"),
		unknownAt("tetanus", tetUsed, false, completeR, boosterDue, suspended))
	// 4. hepb-same-product fired no warning on g1 → unchanged ✅.
	checkAssessment(t, pick(t, historyOutput(t, sw, suspendRule(g1, "hepb-same-product")), "hepb"),
		at(t, "hepb", engine.BucketComplete, nil, hexaUsed, false, completeR))
	// 5. An incomplete series has no booster: t1 only → dose 2 E = t1 + 4w =
	// 2000-03-29, Du = max(E, b + 3m = 2000-04-01), O = 04-08 → 🔴, unchanged.
	t1 := g4
	t1.Doses = g4.Doses[:1]
	checkAssessment(t, pick(t, historyOutput(t, bo, suspendRule(t1, "tetanus-booster")), "tetanus"),
		overdueAt(t, "tetanus", tetUsed, 2, "2000-03-29", "2000-04-01", "2000-04-08"))
	// 6. An unknown rule id: no problem and no change (SAD §5.3 step 10
	// layer 3, F11.5).
	unknown := suspendRule(g4, "no-such-rule")
	if got := bo.Validate(unknown); got != nil {
		t.Errorf("Validate = %v, want no problem", got)
	}
	if got, want := historyOutput(t, bo, unknown), historyOutput(t, bo, g4); !reflect.DeepEqual(got, want) {
		t.Errorf("output\n  %+v\nwant g4's\n  %+v", got, want)
	}
}

// TestRuleWindows covers booster and sameProduct windows (SAD §5.3 steps
// 5 and 8, issue #61, Q152). Rows 1 and 3 keep main's output. Row 2
// applies the rule because r1 and r2 are dated in its window. Row 3's
// sameProduct bound is still skipped by the series later runs (same[i]
// ignores it), and a run never compares SWITCHED_PRODUCT.
func TestRuleWindows(t *testing.T) {
	t.Parallel()
	g2, g4 := goldenInput(t, "f13-rotarix-rotateq-switched-product"), goldenInput(t, "booster-every-n-overdue")
	mainRota := at(t, "rota", engine.BucketDue, nextDose(t, 3, "2026-05-29", "2026-07-01", "2026-07-08"), rotaBoth, false, rotaSafest)
	mainRota.Products = []string{"rotateq"}

	e := ruleVariant(t, "illustrative-boosters", func(s *ruleset.Snapshot) {
		ruleIn(t, s, "tetanus-booster").ValidFrom = rulesetDate(t, "2026-07-01")
	})
	checkAssessment(t, pick(t, historyOutput(t, e, g4), "tetanus"),
		at(t, "tetanus", engine.BucketComplete, nil, tetUsed, false, completeR))

	withSwitch := mainRota
	withSwitch.Reasons = []engine.Reason{rotaSafest, switched}
	for _, c := range []struct {
		name     string
		validity func(*ruleset.Rule)
		warns    []ruleset.ProblemCode // a finite validTo is the issue #63 Warn
		want     engine.Assessment
	}{
		{"validTo today", func(r *ruleset.Rule) { r.ValidTo = rulesetDate(t, "2026-06-01") }, []ruleset.ProblemCode{ruleset.RuleValidityBounded}, withSwitch},
		{"validFrom after today, before overdue", func(r *ruleset.Rule) { r.ValidFrom = rulesetDate(t, "2026-06-15") }, nil, mainRota},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := ruleVariant(t, "illustrative-switch", func(s *ruleset.Snapshot) { c.validity(ruleIn(t, s, "rota-same-product")) }, c.warns...)
			checkAssessment(t, pick(t, historyOutput(t, e, g2), "rota"), c.want)
		})
	}
}

// TestExtraDoseOnlyWhenCertain (S6 In scope 5; issue #56, owner decision
// Q132 (a)): on g1's input, each record of hepb is certainly extra (a rule
// lists its product, the birth date is known, the record is dated and R.Hi
// < b_lo + maxAgeAtDose: removed), certainly not extra (R.Lo ≥ b_hi +
// maxAgeAtDose under every rule that applies: counted) or possibly extra
// (undated, no birth date, a range across the limit, or a product unknown
// for the disease, to which every rule applies). With a possibly extra
// record the engine runs two readings, C counting every such record and R
// removing every one: when they disagree on completeness or the next dose
// number, the bucket or block, or the next dose's dates, hepb is ⚪ with C's
// reasons and DOSE_POSSIBLY_EXTRA{dose} per such record; when they agree,
// it is C's result. A possibly extra record is never a known product for
// SWITCHED_PRODUCT. rota is main's in every row.
//
// Four of the six rows from S6 keep main's checks of the record (their C
// and R agree, or no record is possibly extra), so for them hepb is also
// the rule-less snapshot's result with SWITCHED_PRODUCT taken out
// (ruleless). In the other two, "off-catalog m1" and "birth 2025-12-15, m1
// in 2026-01", C is ⚪ and R ✅ with the same key, so the readings differ in
// bucket only (owner decision 2026-12-07). The new rows drop h3 unless
// stated, so that removing the record leaves the series incomplete. Pins
// the three classes (R.Hi, not R.Lo, before b_lo + 1m; the earliest birth
// date of a month; a missing birth date; an undated record; an unknown
// product), the comparison of the two readings' keys and buckets, a ⚪ R
// never agreeing with a definite C, a ⚪ C never agreeing with a definite R,
// and SWITCHED_PRODUCT's exclusion of a possibly extra record.
func TestExtraDoseOnlyWhenCertain(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-switch")
	ruleless := ruleVariant(t, "illustrative-switch", func(s *ruleset.Snapshot) { s.Rules = nil })
	m1Invalid := engine.Reason{Code: engine.ReasonDoseInvalid, Params: engine.ReasonParams{Checks: []engine.Check{engine.CheckMinAge}, Dose: "m1", Number: 1}}
	h1Invalid := engine.Reason{Code: engine.ReasonDoseInvalid, Params: engine.ReasonParams{Checks: []engine.Check{engine.CheckMinAge}, Dose: "h1", Number: 1}}
	imprecise := engine.Reason{Code: engine.ReasonBirthDateImprecise, Params: engine.ReasonParams{Hint: engine.HintFullBirthDate}}
	notInCatalog := engine.Reason{Code: engine.ReasonProductNotInCatalog, Params: engine.ReasonParams{Doses: []string{"m1"}}}
	m1Extra := possiblyExtra("m1")
	free := "Engerix"
	twoHexa := func(in *engine.Input) { in.Doses = in.Doses[:3] }
	noBirth := func(in *engine.Input) { in.Profile.Birth = engine.RecalledDate{Precision: engine.None} }
	noBirthLate := func(in *engine.Input, h3 engine.RecalledDate) {
		noBirth(in)
		in.Doses[1].Date, in.Doses[2].Date, in.Doses[3].Date = dayDate("2026-02-01"), dayDate("2026-03-10"), h3
	}
	case2 := overdueAt(t, "hepb", hexaUsed, 3, "2026-04-29", "2026-05-01", "2026-05-08")
	case2.Products = []string{"hexa"}
	cases := []struct {
		name     string
		mutate   func(*engine.Input)
		hepb     engine.Assessment
		ruleless bool
	}{
		// 02-01 < b + 1m = 02-01 is false: certainly not extra, counted, and
		// hepb-mono and hexa are two known products.
		{"m1 on birth + 1m", func(in *engine.Input) { in.Doses[0].Date = dayDate("2026-02-01") },
			unknownAt("hepb", hexaUsed, false, switched, m1Invalid, completeR), true},
		// b + 1m lies in [02-01, 02-28], so m1 on 02-10 is possibly extra. C:
		// at b = 01-01, m1 < 6w = 02-12 is invalid and h1–h3 complete (k 4);
		// at b = 01-31, 6w = 03-14, m1 and h1 are invalid (k 3); step 4 gives
		// ⚪ BIRTH_DATE_IMPRECISE at k 3. R: at b = 01-31 h1 is invalid, h2 →
		// 1, h3 → 2 (k 3); at b = 01-01 complete; step 4 gives ⚪ at k 3. Each
		// reading's own step 4 agrees at k 3 → C, no SWITCHED_PRODUCT.
		{"birth month, m1 02-10", func(in *engine.Input) {
			in.Profile.Birth = monthDate("2026-01")
			in.Doses[0].Date = dayDate("2026-02-10")
		}, unknownAt("hepb", hexaUsed, true, imprecise, m1Invalid, h1Invalid, completeR), true},
		// No birth date: m1 is possibly extra. C: m1, h1, h2 complete; R:
		// h1–h3 complete → agree.
		{"no birth date", noBirth, at(t, "hepb", engine.BucketComplete, nil, hexaUsed, true, completeR), true},
		// A freeProduct is unknown for hepb: every rule applies, and 01-01 <
		// b + 1m, so m1 is possibly extra. C: m1 invalid, h1–h3 complete →
		// ⚪; R: h1–h3 complete → ✅. Same key, but ⚪ ≠ ✅ → ⚪.
		{"off-catalog m1", func(in *engine.Input) { in.Doses[0].Product, in.Doses[0].FreeProduct = nil, &free },
			unknownAt("hepb", hexaUsed, true, m1Invalid, completeR, notInCatalog, m1Extra), false},
		// Undated m1 is possibly extra. C: m1 floats, h1–h3 complete; R: h1–h3
		// complete → agree → C, no SWITCHED_PRODUCT.
		{"m1 undated", func(in *engine.Input) { in.Doses[0].Date = unknownDate },
			at(t, "hepb", engine.BucketComplete, nil, hexaUsed, true, completeR), true},
		// R = [01-01, 01-31] straddles b + 1m = 01-15: possibly extra. C: b +
		// 6w = 01-26 lies in R, so m1 is possibly too young as dose 1 (⚪), h1
		// is dose 2, h2 dose 3 (complete); R: h1–h3 complete → ✅. Same key,
		// but ⚪ ≠ ✅ → ⚪.
		{"birth 2025-12-15, m1 in 2026-01", func(in *engine.Input) {
			in.Profile.Birth = dayDate("2025-12-15")
			in.Doses[0].Date = monthDate("2026-01")
		}, unknownAt("hepb", hexaUsed, true, possiblyInvalid("m1", 1, engine.CheckMinAge), completeR, m1Extra), false},
		// Case 1 (golden possibly-extra-undated-mono): C complete (m1 dose 3),
		// R 🔴 k 3 → ⚪.
		{"two hexa, m1 undated", func(in *engine.Input) { twoHexa(in); in.Doses[0].Date = unknownDate },
			unknownAt("hepb", hexaUsed, true, completeR, m1Extra), false},
		// Case 3 (golden possibly-extra-no-birth-date): C complete, R k 3 → ⚪.
		{"two hexa, no birth date", func(in *engine.Input) { twoHexa(in); noBirth(in) },
			unknownAt("hepb", hexaUsed, true, completeR, m1Extra), false},
		// Case 2 (main): 01-01 < b + 1m → certainly extra, removed; h1 → 1,
		// h2 → 2; dose 3 E = 04-29, Du = 4m@b = 05-01, O = 05-08 → 🔴.
		{"two hexa, m1 dated", twoHexa, case2, false},
		// No product is unknown for hepb (AC 1 Default, owner-confirmed
		// 2026-12-07): undated m1 is possibly extra, as with hepb-mono.
		{"two hexa, m1 undated with no product", func(in *engine.Input) {
			twoHexa(in)
			in.Doses[0].Date, in.Doses[0].Product = unknownDate, nil
		}, unknownAt("hepb", hexaUsed, true, completeR, m1Extra), false},
		// The same with a freeProduct, whose PRODUCT_NOT_IN_CATALOG stays.
		{"two hexa, m1 undated off-catalog", func(in *engine.Input) {
			twoHexa(in)
			in.Doses[0].Date, in.Doses[0].Product, in.Doses[0].FreeProduct = unknownDate, nil, &free
		}, unknownAt("hepb", hexaUsed, true, completeR, notInCatalog, m1Extra), false},
		// C: h1 → 1, m1 floats → 2 and may be the latest dose → ⚪
		// PREVIOUS_DOSE_DATE_UNKNOWN at k 3; R: h1 → 1, 🔴 at k 2 → ⚪.
		{"h1 and m1 undated", func(in *engine.Input) {
			in.Doses = in.Doses[:2]
			in.Doses[0].Date = unknownDate
		}, unknownAt("hepb", hexaUsed, true, engine.Reason{Code: engine.ReasonPreviousDoseDateUnknown, Params: engine.ReasonParams{Dose: "m1"}}, m1Extra), false},
		// C: m1 → 1, 🔴 at k 2; R: no record and no birth date → stops at
		// NO_BIRTH_DATE (not complete, 0) → ⚪ with C's seriesUsed and reasons.
		{"m1 alone, no birth date", func(in *engine.Input) { in.Doses = in.Doses[:1]; noBirth(in) },
			unknownAt("hepb", hexaUsed, true, m1Extra), false},
		// No birth date, h1 02-01, h2 03-10, h3 in 2026-04. C: m1 → 1, h1 → 2
		// (≥ 01-01 + 4w), h2 → 3 (≥ 03-01) → ✅; h3 lies beyond the series.
		// R: h1 → 1, h2 → 2, h3 → 3 needs h2 + 4w = 04-07, which [04-01,
		// 04-30] straddles → ⚪ DOSE_POSSIBLY_INVALID with COMPLETE. R's ⚪
		// still holds an incomplete ending, so it does not support C's ✅
		// (P1) → ⚪.
		{"no birth date, h3 in 2026-04", func(in *engine.Input) { noBirthLate(in, monthDate("2026-04")) },
			unknownAt("hepb", hexaUsed, true, completeR, m1Extra), false},
		// The same with h3 on 04-01: R is DOSE_INVALID{h3} at k 3 → ⚪. The
		// precise date is no less cautious than the month above.
		{"no birth date, h3 04-01", func(in *engine.Input) { noBirthLate(in, dayDate("2026-04-01")) },
			unknownAt("hepb", hexaUsed, true, completeR, m1Extra), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			in := goldenInput(t, "f13-hepb-birth-dose-6in1-complete")
			c.mutate(&in)
			out := historyOutput(t, e, in)
			checkAssessment(t, pick(t, out, "hepb"), c.hepb)
			base := historyOutput(t, ruleless, in)
			checkAssessment(t, pick(t, out, "rota"), pick(t, base, "rota"))
			if !c.ruleless {
				return
			}
			// The same record checks as main: main's hepb with SWITCHED_PRODUCT
			// taken out.
			want := c.hepb
			want.Reasons = slices.DeleteFunc(slices.Clone(want.Reasons), func(r engine.Reason) bool { return r.Code == engine.ReasonSwitchedProduct })
			checkAssessment(t, pick(t, base, "hepb"), want)
		})
	}
}

// possiblyExtra is DOSE_POSSIBLY_EXTRA{dose} (issue #56).
func possiblyExtra(dose string) engine.Reason {
	return engine.Reason{Code: engine.ReasonDosePossiblyExtra, Params: engine.ReasonParams{Dose: dose}}
}

// TestPossiblyExtraLayers (issue #56 AC 8; SAD §5.3 step 10): the ⚪ of
// disagreeing readings is a layer-7 data ⚪. Layers 1–4 run after the
// combination and keep DOSE_POSSIBLY_EXTRA as a masked reason, their code
// after it; layers 5–7 run inside each reading. The input is case 1's
// (golden possibly-extra-undated-mono: birth 2026-01-01, h1, h2 hexa, m
// hepb-mono undated; C complete, R 🔴 k 3). Pins the place of the
// combination below layers 1–4, an extraDose rule counted as applied for
// layer 3 when it makes a record possibly extra (AC 8 Default), C's
// applied sameProduct rule reaching layer 3 when the readings agree, step
// 11 reading the combined assessment with R's NOT_ENTERED (issue #81,
// Q179), and layer 5 inside each reading.
func TestPossiblyExtraLayers(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-switch")
	mExtra := possiblyExtra("m")
	case1 := func() engine.Input { return goldenInput(t, "possibly-extra-undated-mono") }

	// Layer 3, disease suspension.
	in := case1()
	in.Suspensions = []engine.Suspension{{Kind: engine.SuspendDisease, ID: "hepb"}}
	checkAssessment(t, pick(t, historyOutput(t, e, in), "hepb"), unknownAt("hepb", hexaUsed, true, completeR, mExtra, suspended))
	// Layer 2, an immune declaration (hepb has no booster rule).
	in = case1()
	in.Declarations = []engine.Declaration{declaration(t, "hepb", engine.DeclaredImmune, "2026-07-01", "")}
	checkAssessment(t, pick(t, historyOutput(t, e, in), "hepb"),
		acknowledgedAt("hepb", hexaUsed, true, completeR, mExtra, engine.Reason{Code: engine.ReasonDeclaredImmune}))
	// Layer 3, the extraDose rule that makes m possibly extra.
	checkAssessment(t, pick(t, historyOutput(t, e, suspendRule(case1(), "hepb-birth-dose")), "hepb"),
		unknownAt("hepb", hexaUsed, true, completeR, mExtra, suspended))
	// Layer 6: notFinished at 06-01. C is complete, with no milestone left,
	// and R's dose 3 (Du 05-01) is before 06-01. The readings disagree, so
	// hepb is ⚪ and R's NOT_ENTERED joins C's reasons before
	// DOSE_POSSIBLY_EXTRA. Step 11 reads it, so hepb is pending (issue #81,
	// Q164, Q179, overruling PR #67's step-11 default). rota (main): no
	// record, Du 03-12 < 06-01 → NOT_ENTERED, pending.
	out := historyOutput(t, e, withStatus(t, case1(), engine.HistoryNotFinished, "2026-06-01"))
	checkAssessment(t, pick(t, out, "hepb"), unknownAt("hepb", hexaUsed, true, completeR, notEntered, mExtra))
	checkPending(t, out, "hepb", "rota")

	// The agreement input: g1 with m1 undated (C and R complete). The
	// extraDose rule still applied (it decided that m1 is no switch), so
	// its suspension masks ✅; hepb-same-product fired no warning.
	g1 := goldenInput(t, "f13-hepb-birth-dose-6in1-complete")
	g1.Doses[0].Date = unknownDate
	checkAssessment(t, pick(t, historyOutput(t, e, suspendRule(g1, "hepb-birth-dose")), "hepb"),
		unknownAt("hepb", hexaUsed, true, completeR, suspended))
	checkAssessment(t, pick(t, historyOutput(t, e, suspendRule(g1, "hepb-same-product")), "hepb"),
		at(t, "hepb", engine.BucketComplete, nil, hexaUsed, true, completeR))
	// An agreement input that emits SWITCHED_PRODUCT: g1 with m1 on 02-01
	// (not before b + 1m: certainly not extra, so hepb-mono and hexa are a
	// switch) and m2, an undated copy of m1 (possibly extra). C: m1 < 6w@b
	// = 02-12 → DOSE_INVALID, h1–h3 complete, m2 floats; R: the same
	// without m2 → agree → C, whose applied sameProduct rule reaches layer
	// 3: suspending it masks C's ⚪.
	g1 = goldenInput(t, "f13-hepb-birth-dose-6in1-complete")
	g1.Doses[0].Date = dayDate("2026-02-01")
	m2 := g1.Doses[0]
	m2.ID, m2.Date = "m2", unknownDate
	g1.Doses = append(g1.Doses, m2)
	m1Invalid := engine.Reason{Code: engine.ReasonDoseInvalid, Params: engine.ReasonParams{Checks: []engine.Check{engine.CheckMinAge}, Dose: "m1", Number: 1}}
	checkAssessment(t, pick(t, historyOutput(t, e, suspendRule(g1, "hepb-same-product")), "hepb"),
		unknownAt("hepb", hexaUsed, true, switched, m1Invalid, completeR, suspended))

	// Layer 5 on a variant with hepb-hexa maxAgeComplete 5m (b + 5m =
	// 06-01 for case 1). Case 1: C is complete; R needs dose 3 before 06-01
	// and today is past it, so R is certainly outOfAge (EQ11); complete ≠
	// out → ⚪ (layer 5: counting the questioned dose would complete the
	// series).
	p5m := ruleVariant(t, "illustrative-switch", func(s *ruleset.Snapshot) {
		i := slices.IndexFunc(s.Series, func(sr ruleset.Series) bool { return sr.ID == "hepb-hexa" })
		s.Series[i].MaxAgeComplete = spanOf(t, "P5M")
	})
	checkAssessment(t, pick(t, historyOutput(t, p5m, case1()), "hepb"), unknownAt("hepb", hexaUsed, true, completeR, mExtra))
	// Both out: birth 2025-12-15, m hepb-mono 2026-01 (straddles b + 1m =
	// 01-15), h1 03-01. C: m possibly too young (DPI) → 1, h1 → 2, k 3;
	// today ≥ b + 5m = 05-15 with n = 2 < 3 → outOfAge over the DPI ⚪. R: h1
	// → 1, k 2, outOfAge. Both outOfAge → agree → C.
	in = goldenInput(t, "possibly-extra-straddling-range")
	in.Doses = in.Doses[:2]
	checkAssessment(t, pick(t, historyOutput(t, p5m, in), "hepb"), engine.Assessment{Disease: "hepb", Block: engine.BlockOutOfAge,
		SeriesUsed: hexaUsed, Estimated: true, Reasons: []engine.Reason{possiblyInvalid("m", 1, engine.CheckMinAge), outOfAge}})
}

// TestPossiblyExtraKey (issue #56 AC 2): the parts of a reading's key that
// the rows above do not reach. Each row is ⚪ with C's reasons and
// DOSE_POSSIBLY_EXTRA, today 2026-07-01.
//  1. The booster number: illustrative-boosters with product tet-mono
//     [tetanus] and rule tet-extra {extraDose, [tet-mono], P1M}; birth
//     2015-01-01, t1–t3 tetanus with no product on 2015-03-01, 04-01,
//     05-01 (certainly not extra: R.Lo ≥ b + 1m), m tet-mono undated
//     (possibly extra). C: t1–t3 complete, m floats beyond the series, so
//     n = 4 and the booster is dose 5 with its last dose unknown →
//     treatAsDue 🟠; R: n = 3, last dose t3, booster dose 4: E = 2020-05-01,
//     Du = 2025-05-01, O = 05-08 < today → 🔴. Both complete with a
//     booster: n + 1 differs (5 ≠ 4).
//  2. outOfAge against a stop before step 4: the P5M variant, case 1 with
//     h1 and m both numbered 1. C: m repeats h1's number →
//     NUMBERING_CONFLICT{m, 1}, a step-2 ⚪ with no seriesUsed; with 3
//     records n = 3 is not below the length, so layer 5 does not win
//     (not complete, 0). R: h1 → 1, h2 → 2, today ≥ b + 5m = 06-01 →
//     outOfAge. Out ≠ (not complete, 0).
//  3. A blocked C: illustrative-switch with a second hepb series
//     hepb-mono-3, a copy of hepb-hexa for product hepb-mono with
//     maxAgeComplete P5M; birth 2026-01-01, m hepb-mono undated alone. C:
//     m's product picks hepb-mono-3, m floats → 1, k 2, today ≥ b + 5m →
//     outOfAge [OUT_OF_AGE, PREVIOUS_DOSE_DATE_UNKNOWN{m}]; R: no record,
//     hepb-hexa has no limit → 🔴 dose 1. The ⚪ drops C's block.
//  4. Readings that differ in dates only (owner decision 2026-12-07):
//     illustrative-switch with hepb-hexa dose 3 recommended firstDose + 4m
//     and minIntervalFromFirst P16W; no birth date, today 2026-03-20, m1
//     hepb-mono 2026-01-01 (possibly extra: no birth date), h1 hexa
//     2026-02-15 numbered 2. C: m1 → 1, h1 → 2, dose 3 E = max(h1 + 4w =
//     03-15, m1 + 16w = 04-23) = 04-23, Du = m1 + 4m = 05-01, O = 05-08 →
//     🟡. R: h1 → 2 with dose 1 implied, h1 stands in for dose 1, so E =
//     h1 + 16w = 06-07, Du = h1 + 4m = 06-15, O = 06-22 → 🟡. Both 🟡 dose
//     3, but C's earliest date is one the rule rejects if m1 is extra (P1)
//     → ⚪ with no next dose.
//  5. Readings that differ in due and overdue only: row 4's input with
//     dose 3 recommended firstDose + 4m and no minIntervalFromFirst. C: E =
//     h1 + 4w = 03-15, Du = m1 + 4m = 05-01, O = 05-08; R: E = 03-15, Du =
//     h1 + 4m = 06-15, O = 06-22. Both 🟡 dose 3 with the same earliest
//     date → ⚪.
//  6. Readings that differ in earliest only: row 4's input with dose 3
//     recommended previousDose + 5m and minIntervalFromFirst P16W. C: E =
//     max(03-15, m1 + 16w = 04-23) = 04-23, Du = h1 + 5m = 07-15, O = 07-22;
//     R: E = h1 + 16w = 06-07, Du = 07-15, O = 07-22. Both 🟡 dose 3 with
//     the same due and overdue dates → ⚪.
//
// Pins the booster's n + 1 in the key, the outOfAge member of the key, the
// clearing of C's block on disagreement and each of the next dose's dates
// in the comparison.
func TestPossiblyExtraKey(t *testing.T) {
	t.Parallel()
	mExtra := possiblyExtra("m")

	tet := ruleVariant(t, "illustrative-boosters", func(s *ruleset.Snapshot) {
		s.Products = append(s.Products, ruleset.Product{ID: "tet-mono", Name: "tet-mono", Diseases: []string{"tetanus"}})
		s.Rules = append(s.Rules, ruleset.Rule{ID: "tet-extra", Kind: ruleset.RuleExtraDose, Disease: "tetanus", Products: []string{"tet-mono"}, MaxAgeAtDose: spanOf(t, "P1M")})
	})
	in := engine.Input{Today: mustDate(t, "2026-07-01"), Profile: engine.Profile{Birth: dayDate("2015-01-01")}, Doses: []engine.DoseRecord{
		doseOf("tetanus", "t1", dayDate("2015-03-01"), ""), doseOf("tetanus", "t2", dayDate("2015-04-01"), ""),
		doseOf("tetanus", "t3", dayDate("2015-05-01"), ""), doseOf("tetanus", "m", unknownDate, "tet-mono"),
	}}
	checkAssessment(t, pick(t, historyOutput(t, tet, in), "tetanus"), unknownAt("tetanus", tetUsed, true, completeR, boosterDue, mExtra))

	p5m := ruleVariant(t, "illustrative-switch", func(s *ruleset.Snapshot) {
		i := slices.IndexFunc(s.Series, func(sr ruleset.Series) bool { return sr.ID == "hepb-hexa" })
		s.Series[i].MaxAgeComplete = spanOf(t, "P5M")
	})
	in = goldenInput(t, "possibly-extra-undated-mono")
	in.Doses[0].DoseNumbers = map[string]engine.DoseNumber{"hepb": 1}
	in.Doses[2].DoseNumbers = map[string]engine.DoseNumber{"hepb": 1}
	checkAssessment(t, pick(t, historyOutput(t, p5m, in), "hepb"), unknownAt("hepb", nil, true,
		engine.Reason{Code: engine.ReasonNumberingConflict, Params: engine.ReasonParams{Dose: "m", Number: 1}}, mExtra))

	mono := ruleVariant(t, "illustrative-switch", func(s *ruleset.Snapshot) {
		i := slices.IndexFunc(s.Series, func(sr ruleset.Series) bool { return sr.ID == "hepb-hexa" })
		sr := s.Series[i]
		product := "hepb-mono"
		sr.ID, sr.Product, sr.MaxAgeComplete = "hepb-mono-3", &product, spanOf(t, "P5M")
		s.Series = append(s.Series, sr)
	})
	in = goldenInput(t, "possibly-extra-undated-mono")
	in.Doses = in.Doses[2:]
	checkAssessment(t, pick(t, historyOutput(t, mono, in), "hepb"), unknownAt("hepb", []string{"hepb-mono-3"}, true,
		outOfAge, engine.Reason{Code: engine.ReasonPreviousDoseDateUnknown, Params: engine.ReasonParams{Dose: "m"}}, mExtra))

	first := ruleVariant(t, "illustrative-switch", func(s *ruleset.Snapshot) {
		i := slices.IndexFunc(s.Series, func(sr ruleset.Series) bool { return sr.ID == "hepb-hexa" })
		d := &s.Series[i].Plans[0].Doses[2]
		d.Recommended.From, d.MinIntervalFromFirst = ruleset.FromFirstDose, spanOf(t, "P16W")
	})
	in = engine.Input{Today: mustDate(t, "2026-03-20"), Profile: engine.Profile{Birth: engine.RecalledDate{Precision: engine.None}}, Doses: []engine.DoseRecord{
		doseOf("hepb", "m1", dayDate("2026-01-01"), "hepb-mono"), numbered(doseOf("hepb", "h1", dayDate("2026-02-15"), "hexa"), 2),
	}}
	checkAssessment(t, pick(t, historyOutput(t, first, in), "hepb"), unknownAt("hepb", hexaUsed, true, possiblyExtra("m1")))

	dueOnly := ruleVariant(t, "illustrative-switch", func(s *ruleset.Snapshot) {
		i := slices.IndexFunc(s.Series, func(sr ruleset.Series) bool { return sr.ID == "hepb-hexa" })
		s.Series[i].Plans[0].Doses[2].Recommended.From = ruleset.FromFirstDose
	})
	checkAssessment(t, pick(t, historyOutput(t, dueOnly, in), "hepb"), unknownAt("hepb", hexaUsed, true, possiblyExtra("m1")))

	earliestOnly := ruleVariant(t, "illustrative-switch", func(s *ruleset.Snapshot) {
		i := slices.IndexFunc(s.Series, func(sr ruleset.Series) bool { return sr.ID == "hepb-hexa" })
		d := &s.Series[i].Plans[0].Doses[2]
		d.Recommended = ruleset.Milestone{From: ruleset.FromPreviousDose, Offset: *spanOf(t, "P5M")}
		d.MinIntervalFromFirst = spanOf(t, "P16W")
	})
	checkAssessment(t, pick(t, historyOutput(t, earliestOnly, in), "hepb"), unknownAt("hepb", hexaUsed, true, possiblyExtra("m1")))
}

// TestSwitchScope (In scope 6): SWITCHED_PRODUCT needs two distinct known
// products among the records, and step 5 to run. Each row is main's
// output. Pins the known-product set (a freeProduct, a repeated product or
// a catalog product that does not list the disease is not a switch) and
// the step-1 return before step 5.
func TestSwitchScope(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-switch")
	rotaDue := at(t, "rota", engine.BucketDue, nextDose(t, 3, "2026-05-29", "2026-07-01", "2026-07-08"), rotaBoth, false, rotaSafest)
	rotaDue.Products = []string{"rotateq"}
	freeRota := "Rota X"
	rotarix := "rotarix"
	for _, c := range []struct {
		name   string
		mutate func(*engine.Input)
		want   engine.Assessment
	}{
		// Candidates widen to every series, as in g2.
		{"rotarix and an off-catalog product", func(in *engine.Input) { in.Doses[1].Product, in.Doses[1].FreeProduct = nil, &freeRota },
			rotaDue},
		{"rotarix twice", func(in *engine.Input) { in.Doses[1].Product = &rotarix },
			at(t, "rota", engine.BucketComplete, nil, []string{"rota-rotarix"}, false, completeR)},
		{"r2 after today", func(in *engine.Input) { in.Doses[1].Date = dayDate("2026-06-10") },
			unknownAt("rota", nil, false, engine.Reason{Code: engine.ReasonDateInFuture, Params: engine.ReasonParams{Dose: "r2"}})},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			in := goldenInput(t, "f13-rotarix-rotateq-switched-product")
			c.mutate(&in)
			checkAssessment(t, pick(t, historyOutput(t, e, in), "rota"), c.want)
		})
	}
	// A known product lists the disease: g1's m1 on 02-01 (invalid, b + 6w =
	// 02-12) naming rotarix, which does not list hepb, next to hexa is one
	// known product → no SWITCHED_PRODUCT.
	t.Run("hepb record naming a product of another disease", func(t *testing.T) {
		t.Parallel()
		in := goldenInput(t, "f13-hepb-birth-dose-6in1-complete")
		in.Doses[0].Product, in.Doses[0].Date = &rotarix, dayDate("2026-02-01")
		m1Invalid := engine.Reason{Code: engine.ReasonDoseInvalid, Params: engine.ReasonParams{Checks: []engine.Check{engine.CheckMinAge}, Dose: "m1", Number: 1}}
		checkAssessment(t, pick(t, historyOutput(t, e, in), "hepb"), unknownAt("hepb", hexaUsed, false, m1Invalid, completeR))
	})
	// No rules: g2's input on illustrative-products is g2's rota without
	// SWITCHED_PRODUCT.
	t.Run("no same-product rule", func(t *testing.T) {
		t.Parallel()
		out := historyOutput(t, loadEngine(t, "illustrative-products"), goldenInput(t, "f13-rotarix-rotateq-switched-product"))
		checkAssessment(t, pick(t, out, "rota"), rotaDue)
	})
}

// TestSeasonWindow (In scope 7, SAD §5.3 step 8 "By season"): the target
// window is the first yearly window that starts after the last dose and ends
// after max(today, E); Du = max(E, its start), O = its end. Pins the target
// window choice, including a window that wraps the year end, and that a
// dose given in a window never makes that window due.
func TestSeasonWindow(t *testing.T) {
	t.Parallel()
	flu := func(date, today string) engine.Input {
		return engine.Input{Today: mustDate(t, today), Profile: engine.Profile{Birth: dayDate("2000-01-01")},
			Doses: []engine.DoseRecord{doseOf("flu", "f1", dayDate(date), "")}}
	}
	// {10-01, 04-01}: E = 11-15 + 4w = 12-13; [2025-10-01, 2026-04-01)
	// starts before f1, so W = [2026-10-01, 2027-04-01); Du > T6m = 08-01 → ✅.
	wrap := ruleVariant(t, "illustrative-boosters", func(s *ruleset.Snapshot) {
		ruleIn(t, s, "flu-season").SeasonWindow = &ruleset.SeasonWindow{From: ruleset.MonthDay{Month: 10, Day: 1}, To: ruleset.MonthDay{Month: 4, Day: 1}}
	})
	checkAssessment(t, pick(t, historyOutput(t, wrap, flu("2025-11-15", "2026-02-01")), "flu"),
		at(t, "flu", engine.BucketComplete, nextDose(t, 2, "2025-12-13", "2026-10-01", "2027-04-01"), fluUsed, false, completeR, boosterDue))
	// Fixture window {09-01, 12-01}: E = 09-10 + 4w = 10-08; f1 was given in
	// [2025-09-01, 2025-12-01), so W = [2026-09-01, 2026-12-01); Du > T6m =
	// 2026-04-01 → ✅.
	checkAssessment(t, pick(t, historyOutput(t, loadEngine(t, "illustrative-boosters"), flu("2025-09-10", "2025-10-01")), "flu"),
		at(t, "flu", engine.BucketComplete, nextDose(t, 2, "2025-10-08", "2026-09-01", "2026-12-01"), fluUsed, false, completeR, boosterDue))
}

// TestLevelFourUnknown (In scope 8, SAD §5.3 step 8 "Last dose unknown"):
// g5's level-4 last dose with onLastDoseUnknown absent or unknown gives ⚪
// with step 7's PREVIOUS_DOSE_DATE_UNKNOWN and no next dose. Pins the
// unknown-last-dose test on a booster and the unknown outcome.
func TestLevelFourUnknown(t *testing.T) {
	t.Parallel()
	unknown := ruleset.LastDoseUnknown
	for _, c := range []struct {
		name string
		o    *ruleset.OnLastDoseUnknown
	}{{"absent", nil}, {"unknown", &unknown}} {
		e := ruleVariant(t, "illustrative-boosters", func(s *ruleset.Snapshot) { ruleIn(t, s, "tetanus-booster").OnLastDoseUnknown = c.o })
		checkAssessment(t, pick(t, historyOutput(t, e, goldenInput(t, "booster-treat-as-due-level-4")), "tetanus"),
			unknownAt("tetanus", tetUsed, true, completeR, engine.Reason{Code: engine.ReasonPreviousDoseDateUnknown, Params: engine.ReasonParams{Dose: "t3"}}))
	}
}

// TestBoosterHistoryCases (In scope 8; boosterOverHistory implements SAD
// §5.3 step 8 and F05.12 (adult condition)): a ⚪ from the history with no
// dated dose becomes the treatAsDue booster for a certain adult. Rows 1–2
// pin the hook after layer 6 (forgotChildhood) and layer 7 (an unknown
// declaration, createdAt 06-15 after dose 1's Du 1981-08-15); rows 3–4 pin
// its adult and no-dated-dose conditions (main's output).
func TestBoosterHistoryCases(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-boosters")
	tetBooster := at(t, "tetanus", engine.BucketDue, nextDose(t, 4, "2026-06-15", "2026-06-15", "2026-06-22"), tetUsed, true, boosterDue)
	forgotV := engine.Reason{Code: engine.ReasonForgotChildhood, Params: engine.ReasonParams{Variant: engine.VariantEverVaccinated}}

	in := withStatus(t, goldenInput(t, "booster-treat-as-due-adult-not-entered"), engine.HistoryForgotChildhood, "2026-06-15")
	out := historyOutput(t, e, in)
	checkAssessment(t, pick(t, out, "tetanus"), tetBooster)
	checkAssessment(t, pick(t, out, "flu"), unknownAt("flu", fluUsed, false, forgotV))
	checkPending(t, out)

	in = goldenInput(t, "booster-treat-as-due-adult-not-entered")
	in.Profile.HistoryStatus, in.Profile.HistoryStatusAt = nil, engine.Date{}
	in.Declarations = []engine.Declaration{declaration(t, "tetanus", engine.DeclaredUnknown, "2026-06-15", "")}
	out = historyOutput(t, e, in)
	checkAssessment(t, pick(t, out, "tetanus"), tetBooster)
	checkAssessment(t, pick(t, out, "flu"), overdueAt(t, "flu", fluUsed, 1, "1981-12-15", "1981-12-15", "1981-12-22"))

	// Not certainly an adult: birth 2026-01-01, notFinished at today
	// 2026-07-01 → tetanus stays ⚪ and pending (In scope 8 Default); flu
	// dose 1 Du = b + 6m = today is not before the status day → 🟠.
	in = withStatus(t, engine.Input{Today: mustDate(t, "2026-07-01"), Profile: engine.Profile{Birth: dayDate("2026-01-01")}, Doses: []engine.DoseRecord{}},
		engine.HistoryNotFinished, "2026-07-01")
	out = historyOutput(t, e, in)
	checkAssessment(t, pick(t, out, "tetanus"), unknownAt("tetanus", tetUsed, false, notEntered))
	checkAssessment(t, pick(t, out, "flu"), at(t, "flu", engine.BucketDue, nextDose(t, 1, "2026-07-01", "2026-07-01", "2026-07-08"), fluUsed, false))
	checkPending(t, out, "tetanus")

	// A dated dose: g6 with tetanus t1 1981-08-15 stays ⚪ (no variant: a
	// dose record).
	in = goldenInput(t, "booster-treat-as-due-adult-not-entered")
	in.Doses = []engine.DoseRecord{doseOf("tetanus", "t1", dayDate("1981-08-15"), "")}
	out = historyOutput(t, e, in)
	checkAssessment(t, pick(t, out, "tetanus"), unknownAt("tetanus", tetUsed, false, notEntered))
	checkAssessment(t, pick(t, out, "flu"), unknownAt("flu", fluUsed, false, notEnteredV))
	checkPending(t, out, "tetanus", "flu")
}

// TestBoosterLastDoseAtBoosterPosition (In scope 7 "Last dose", In scope
// 8): step 7's rule for PREVIOUS_DOSE_DATE_UNKNOWN is applied at the
// booster position k = n + 1, so its previous slot is position n, which a
// record numbered beyond the series can hold. On g4's t1–t3 (2000-03-01,
// 04-01, 05-01; today 2026-06-01):
//  1. t4 level 4 numbered 4: n = 4, position 4 is undated → the last dose
//     is unknown → treatAsDue: E = Du = today, O = today + 7d → 🟠
//     {5, 06-01, 06-01, 06-08}, estimated (level 4);
//  2. the same with onLastDoseUnknown unknown or absent → ⚪ [COMPLETE,
//     PREVIOUS_DOSE_DATE_UNKNOWN{t4}], no next dose;
//  3. t4 dated 2015-06-01 and t5 level 4 numbered 5: n = 5, position 5 is
//     undated → 🟠 {6, 06-01, 06-01, 06-08};
//  4. t3 level 4 numbered 3 and t4 dated 2015-06-01 numbered 4: position
//     4 is dated, so the last dose is t4 although t3 is undated: E = t4 +
//     5y = 2020-06-01, Du = t4 + 10y = 2025-06-01, O = Du + 7d = 06-08 <
//     today → 🔴 {5}; t4 lies beyond the series, so it is not checked and
//     has no INTERVAL_UNVERIFIABLE;
//  5. flu f1 2025-09-10 and f2 level 4 numbered 2 (today 2025-10-01): the
//     seasonal rule has no onLastDoseUnknown → ⚪ [COMPLETE,
//     PREVIOUS_DOSE_DATE_UNKNOWN{f2}].
//
// Pins that the booster's last dose reads the record at position n,
// including one numbered beyond the series length, and not the highest
// position up to the length.
func TestBoosterLastDoseAtBoosterPosition(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-boosters")
	unknown := ruleset.LastDoseUnknown
	g4 := goldenInput(t, "booster-every-n-overdue")
	tet := func(doses ...engine.DoseRecord) engine.Input {
		in := g4
		in.Doses = append(slices.Clone(g4.Doses[:3]), doses...)
		return in
	}
	t4Level4 := numbered(doseOf("tetanus", "t4", unknownDate, ""), 4)
	dueToday := func(n int) engine.Assessment {
		return at(t, "tetanus", engine.BucketDue, nextDose(t, n, "2026-06-01", "2026-06-01", "2026-06-08"), tetUsed, true, completeR, boosterDue)
	}
	prevUnknown := func(id string) engine.Reason {
		return engine.Reason{Code: engine.ReasonPreviousDoseDateUnknown, Params: engine.ReasonParams{Dose: id}}
	}

	checkAssessment(t, pick(t, historyOutput(t, e, tet(t4Level4)), "tetanus"), dueToday(5))
	for _, c := range []struct {
		name string
		o    *ruleset.OnLastDoseUnknown
	}{{"absent", nil}, {"unknown", &unknown}} {
		v := ruleVariant(t, "illustrative-boosters", func(s *ruleset.Snapshot) { ruleIn(t, s, "tetanus-booster").OnLastDoseUnknown = c.o })
		got := pick(t, historyOutput(t, v, tet(t4Level4)), "tetanus")
		if want := unknownAt("tetanus", tetUsed, true, completeR, prevUnknown("t4")); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: tetanus\n  %+v\nwant\n  %+v", c.name, got, want)
		}
	}
	checkAssessment(t, pick(t, historyOutput(t, e, tet(g4.Doses[3], numbered(doseOf("tetanus", "t5", unknownDate, ""), 5))), "tetanus"),
		dueToday(6))

	in := tet(numbered(doseOf("tetanus", "t4", dayDate("2015-06-01"), ""), 4))
	in.Doses[2] = numbered(doseOf("tetanus", "t3", unknownDate, ""), 3)
	checkAssessment(t, pick(t, historyOutput(t, e, in), "tetanus"),
		at(t, "tetanus", engine.BucketOverdue, nextDose(t, 5, "2020-06-01", "2025-06-01", "2025-06-08"), tetUsed, true, completeR, boosterDue))

	flu := engine.Input{Today: mustDate(t, "2025-10-01"), Profile: engine.Profile{Birth: dayDate("2000-01-01")},
		Doses: []engine.DoseRecord{doseOf("flu", "f1", dayDate("2025-09-10"), ""), numbered(doseOf("flu", "f2", unknownDate, ""), 2)}}
	checkAssessment(t, pick(t, historyOutput(t, e, flu), "flu"), unknownAt("flu", fluUsed, true, completeR, prevUnknown("f2")))
}

// TestBoosterBuffer (In scope 7 and 8): O = Du + max(buffer, 7 d) for an
// every-N booster and O = today + max(buffer, 7 d) for treatAsDue. With
// buffer P1M: g4 → 🔴 {5, 2020-06-01, 2025-06-01, 2025-07-01}; g5 → 🟠
// {4, 2026-06-01, 2026-06-01, 2026-07-01}. With buffer P3D, 7 days wins:
// g4 → O = 2025-06-08. Pins the buffer term of the booster's overdue date
// and its max with the 7-day grace.
func TestBoosterBuffer(t *testing.T) {
	t.Parallel()
	buffer := func(s string) *engine.Engine {
		sp, err := ruleset.ParseSpan(s)
		if err != nil {
			t.Fatal(err)
		}
		return ruleVariant(t, "illustrative-boosters", func(s *ruleset.Snapshot) { ruleIn(t, s, "tetanus-booster").Buffer = &sp })
	}
	month, days := buffer("P1M"), buffer("P3D")
	g4, g5 := goldenInput(t, "booster-every-n-overdue"), goldenInput(t, "booster-treat-as-due-level-4")
	checkAssessment(t, pick(t, historyOutput(t, month, g4), "tetanus"),
		at(t, "tetanus", engine.BucketOverdue, nextDose(t, 5, "2020-06-01", "2025-06-01", "2025-07-01"), tetUsed, false, completeR, boosterDue))
	checkAssessment(t, pick(t, historyOutput(t, month, g5), "tetanus"),
		at(t, "tetanus", engine.BucketDue, nextDose(t, 4, "2026-06-01", "2026-06-01", "2026-07-01"), tetUsed, true, completeR, boosterDue))
	checkAssessment(t, pick(t, historyOutput(t, days, g4), "tetanus"),
		at(t, "tetanus", engine.BucketOverdue, nextDose(t, 5, "2020-06-01", "2025-06-01", "2025-06-08"), tetUsed, false, completeR, boosterDue))
}

// TestBoosterEveryNeverDueBeforeEarliest (In scope 7 "Every N", P1): an
// every-N booster's due date is max(E, last + every), so a dose given on
// the shown due date never fails the minimum interval. g4's last dose is
// t4 2015-06-01, so E = last + P5Y = 2020-06-01, and with every < P5Y
// Du = E:
//   - every P2Y (last + every = 2017-06-01), today 2026-06-01 → 🔴 {5,
//     2020-06-01, 2020-06-01, 2020-06-08};
//   - the same rule, today 2020-06-03 → 🟠 with the same dates (E ≤ today
//     < O);
//   - every P1D with buffer P1M (last + every = 2015-06-02), today
//     2026-06-01 → 🔴 {5, 2020-06-01, 2020-06-01, 2020-07-01}: O = Du +
//     max(P1M, 7 d). (It was every P0D before issue #63 made a zero every
//     a Reject.)
//
// Pins the max with E in the every-N due date.
func TestBoosterEveryNeverDueBeforeEarliest(t *testing.T) {
	t.Parallel()
	variant := func(every, buffer string) *engine.Engine {
		return ruleVariant(t, "illustrative-boosters", func(s *ruleset.Snapshot) {
			r := ruleIn(t, s, "tetanus-booster")
			sp, err := ruleset.ParseSpan(every)
			if err != nil {
				t.Fatal(err)
			}
			r.Every = &sp
			if buffer != "" {
				b, err := ruleset.ParseSpan(buffer)
				if err != nil {
					t.Fatal(err)
				}
				r.Buffer = &b
			}
		})
	}
	g4 := goldenInput(t, "booster-every-n-overdue")
	early := g4
	early.Today = mustDate(t, "2020-06-03")
	for _, c := range []struct {
		name string
		e    *engine.Engine
		in   engine.Input
		want engine.Assessment
	}{
		{"every P2Y, today 2026-06-01", variant("P2Y", ""), g4,
			at(t, "tetanus", engine.BucketOverdue, nextDose(t, 5, "2020-06-01", "2020-06-01", "2020-06-08"), tetUsed, false, completeR, boosterDue)},
		{"every P2Y, today 2020-06-03", variant("P2Y", ""), early,
			at(t, "tetanus", engine.BucketDue, nextDose(t, 5, "2020-06-01", "2020-06-01", "2020-06-08"), tetUsed, false, completeR, boosterDue)},
		{"every P1D, buffer P1M", variant("P1D", "P1M"), g4,
			at(t, "tetanus", engine.BucketOverdue, nextDose(t, 5, "2020-06-01", "2020-06-01", "2020-07-01"), tetUsed, false, completeR, boosterDue)},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			checkAssessment(t, pick(t, historyOutput(t, c.e, c.in), "tetanus"), c.want)
		})
	}
}

// TestBoosterNumberCountsImplied (In scope 7 "Number"): n counts the
// implied doses. g4 without t1, with t2 numbered 2 and t3 numbered 3: dose
// 1 is implied (IMPLIED_EARLIER_DOSES{[1]}, estimated), t2's interval is
// waived behind it (INTERVAL_UNVERIFIABLE{t2, 2}), t4 takes position 4, so
// n = 3 records + 1 implied = 4 and the booster is number 5 from t4: E =
// 2020-06-01, Du = 2025-06-01, O = 06-08 → 🔴. Pins the implied-dose term
// of n.
func TestBoosterNumberCountsImplied(t *testing.T) {
	t.Parallel()
	in := goldenInput(t, "booster-every-n-overdue")
	in.Doses = []engine.DoseRecord{numbered(in.Doses[1], 2), numbered(in.Doses[2], 3), in.Doses[3]}
	checkAssessment(t, pick(t, historyOutput(t, loadEngine(t, "illustrative-boosters"), in), "tetanus"),
		at(t, "tetanus", engine.BucketOverdue, nextDose(t, 5, "2020-06-01", "2025-06-01", "2025-06-08"), tetUsed, true,
			engine.Reason{Code: engine.ReasonImpliedEarlierDoses, Params: engine.ReasonParams{Numbers: []int{1}}},
			engine.Reason{Code: engine.ReasonIntervalUnverifiable, Params: engine.ReasonParams{Dose: "t2", Number: 2}},
			completeR, boosterDue))
}

// TestBoosterAfterSeries (In scope 7 "When", In scope 8 hook): the booster
// needs its afterSeries among the end's candidate series. The variant
// splits tetanus into start-age brackets: tetanus-primary for dose 1 from
// 6 weeks (its minimum age) to 18 years and tetanus-adult (the same plan)
// from 18 years.
//   - g4 (dose 1 at 2 months → tetanus-primary): with afterSeries
//     tetanus-adult → ✅ [COMPLETE] as on main; with tetanus-primary → g4's
//     🔴 booster.
//   - g6 (birth 1981-06-15, no dose, notFinished at today 2026-06-15; 45
//     years old today → tetanus-adult, dose 1 Du before the status day):
//     with afterSeries tetanus-primary → S5's ⚪ [NOT_ENTERED
//     {everVaccinated}] (a certain adult with no dose record); with
//     tetanus-adult → 🟠 {adult length 3 + 1 = 4, 06-15, 06-15, 06-22}
//     [BOOSTER_DUE], estimated.
//
// Pins the afterSeries condition of step 8 and of the history hook.
func TestBoosterAfterSeries(t *testing.T) {
	t.Parallel()
	variant := func(after string) *engine.Engine {
		return ruleVariant(t, "illustrative-boosters", func(s *ruleset.Snapshot) {
			i := slices.IndexFunc(s.Series, func(x ruleset.Series) bool { return x.ID == "tetanus-primary" })
			eighteen := ruleset.Span{N: 18, Unit: ruleset.Years}
			adult := s.Series[i]
			adult.ID, adult.Stage, adult.StartAge = "tetanus-adult", ruleset.Adult, &ruleset.StartAge{Min: eighteen}
			s.Series[i].StartAge = &ruleset.StartAge{Min: ruleset.Span{N: 6, Unit: ruleset.Weeks}, Max: &eighteen}
			s.Series = append(s.Series, adult)
			ruleIn(t, s, "tetanus-booster").AfterSeries = after
		})
	}
	primary, adult := variant("tetanus-primary"), variant("tetanus-adult")
	adultUsed := []string{"tetanus-adult"}

	g4 := goldenInput(t, "booster-every-n-overdue")
	checkAssessment(t, pick(t, historyOutput(t, adult, g4), "tetanus"),
		at(t, "tetanus", engine.BucketComplete, nil, tetUsed, false, completeR))
	checkAssessment(t, pick(t, historyOutput(t, primary, g4), "tetanus"),
		at(t, "tetanus", engine.BucketOverdue, nextDose(t, 5, "2020-06-01", "2025-06-01", "2025-06-08"), tetUsed, false, completeR, boosterDue))

	g6 := goldenInput(t, "booster-treat-as-due-adult-not-entered")
	checkAssessment(t, pick(t, historyOutput(t, primary, g6), "tetanus"), unknownAt("tetanus", adultUsed, false, notEnteredV))
	checkAssessment(t, pick(t, historyOutput(t, adult, g6), "tetanus"),
		at(t, "tetanus", engine.BucketDue, nextDose(t, 4, "2026-06-15", "2026-06-15", "2026-06-22"), adultUsed, true, boosterDue))
}
