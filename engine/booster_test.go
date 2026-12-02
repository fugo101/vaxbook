package engine_test

import (
	"errors"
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
// variant is still a valid rule set and returns its engine.
func ruleVariant(t testing.TB, fixture string, mutate func(*ruleset.Snapshot)) *engine.Engine {
	t.Helper()
	s := loadSnapshot(t, fixture)
	mutate(s)
	if ps := ruleset.Validate(s); len(ps) > 0 {
		t.Fatalf("variant of %s: %v", fixture, ps)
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

// TestAlreadyImmuneNotSelectable (In scope 3, F13.2 spec:578): an immune
// declaration on a disease with a booster rule is INVALID_VALUE at its
// kind, an input error, whatever the rule's window; on a disease with no
// booster rule it is the S5 acknowledged result. Pins the booster-disease
// check in engine.Validate's declarations.
func TestAlreadyImmuneNotSelectable(t *testing.T) {
	t.Parallel()
	immune := func(disease string) engine.Input {
		in := goldenInput(t, "booster-every-n-overdue")
		in.Declarations = []engine.Declaration{declaration(t, disease, engine.DeclaredImmune, "2026-06-01", "")}
		return in
	}
	want := []engine.Problem{{Code: engine.InvalidValue, Path: "/declarations/0/kind", Params: engine.ProblemParams{Value: "immune"}, Scope: engine.ScopeInput}}
	ended := ruleVariant(t, "illustrative-boosters", func(s *ruleset.Snapshot) {
		ruleIn(t, s, "tetanus-booster").ValidTo = rulesetDate(t, "2020-01-01")
	})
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
			if got := c.e.Validate(in); !reflect.DeepEqual(got, want) {
				t.Errorf("Validate =\n  %v\nwant\n  %v", got, want)
			}
			var ie *engine.InputError
			if _, err := c.e.Evaluate(in); !errors.As(err, &ie) {
				t.Errorf("Evaluate error %v, want an *InputError", err)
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

// TestRuleSuspension (In scope 9, F11.8 spec:525): a rule suspension
// appends SUSPENDED (⚪) only to an assessment the rule produced. Pins the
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
	// 6. An unknown rule id: no problem and no change (sad:356, F11.5).
	unknown := suspendRule(g4, "no-such-rule")
	if got := bo.Validate(unknown); got != nil {
		t.Errorf("Validate = %v, want no problem", got)
	}
	if got, want := historyOutput(t, bo, unknown), historyOutput(t, bo, g4); !reflect.DeepEqual(got, want) {
		t.Errorf("output\n  %+v\nwant g4's\n  %+v", got, want)
	}
}

// TestRuleWindows (In scope 4): a rule applies iff its window contains
// today, and a segment cut only by a rule bound adds no later run or rule
// version. Each row expects main's output (no rule applied). Pins the
// window filter of the rules (rows 1–2: a booster or warning from a rule
// not in effect today) and same[i] comparing series only (row 3: the
// boundary 06-15 lies in (today, O = 07-08], so a later run that reacted to
// it would give RULE_CHANGE_PENDING or a SWITCHED_PRODUCT).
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

	for _, c := range []struct {
		name     string
		validity func(*ruleset.Rule)
	}{
		{"validTo today", func(r *ruleset.Rule) { r.ValidTo = rulesetDate(t, "2026-06-01") }},
		{"validFrom after today, before overdue", func(r *ruleset.Rule) { r.ValidFrom = rulesetDate(t, "2026-06-15") }},
	} {
		e := ruleVariant(t, "illustrative-switch", func(s *ruleset.Snapshot) { c.validity(ruleIn(t, s, "rota-same-product")) })
		got := pick(t, historyOutput(t, e, g2), "rota")
		if !reflect.DeepEqual(got, mainRota) {
			t.Errorf("%s: rota\n  %+v\nwant main's\n  %+v", c.name, got, mainRota)
		}
	}
}

// TestExtraDoseOnlyWhenCertain (In scope 5): on g1's input, a record is an
// extra dose only when it is certainly before birth + maxAgeAtDose for
// every possible birth and dose date. Rows 1–3 are counted, so hepb is
// main's output with SWITCHED_PRODUCT in its pre-step-4 slot (hepb-mono
// and hexa are two known products); row 4's off-catalog product is not
// known. rota is main's in every row. Pins the "certainly extra" test
// (dose not before b + 1m; the earliest birth date of a month; a missing
// birth date) and, with SWITCHED_PRODUCT, that a counted record keeps
// feeding step 5.
func TestExtraDoseOnlyWhenCertain(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-switch")
	ruleless := ruleVariant(t, "illustrative-switch", func(s *ruleset.Snapshot) { s.Rules = nil })
	m1Invalid := engine.Reason{Code: engine.ReasonDoseInvalid, Params: engine.ReasonParams{Checks: []engine.Check{engine.CheckMinAge}, Dose: "m1", Number: 1}}
	h1Invalid := engine.Reason{Code: engine.ReasonDoseInvalid, Params: engine.ReasonParams{Checks: []engine.Check{engine.CheckMinAge}, Dose: "h1", Number: 1}}
	imprecise := engine.Reason{Code: engine.ReasonBirthDateImprecise, Params: engine.ReasonParams{Hint: engine.HintFullBirthDate}}
	notInCatalog := engine.Reason{Code: engine.ReasonProductNotInCatalog, Params: engine.ReasonParams{Doses: []string{"m1"}}}
	free := "Engerix"
	cases := []struct {
		name   string
		mutate func(*engine.Input)
		hepb   engine.Assessment
	}{
		// 02-01 < b + 1m = 02-01 is false.
		{"m1 on birth + 1m", func(in *engine.Input) { in.Doses[0].Date = dayDate("2026-02-01") },
			unknownAt("hepb", hexaUsed, false, switched, m1Invalid, completeR)},
		// b_lo + 1m = 02-01 ≤ 02-10, although a birth on 01-31 would make m1
		// extra. At b = 01-01, m1 < 6w = 02-12 is invalid and h1–h3 complete
		// (k 4); at b = 01-31, 6w = 03-14, m1 and h1 are invalid (k 3), so
		// step 4 gives ⚪ BIRTH_DATE_IMPRECISE (main).
		{"birth month, m1 02-10", func(in *engine.Input) {
			in.Profile.Birth = monthDate("2026-01")
			in.Doses[0].Date = dayDate("2026-02-10")
		}, unknownAt("hepb", hexaUsed, true, switched, imprecise, m1Invalid, h1Invalid, completeR)},
		{"no birth date", func(in *engine.Input) { in.Profile.Birth = engine.RecalledDate{Precision: engine.None} },
			at(t, "hepb", engine.BucketComplete, nil, hexaUsed, true, switched, completeR)},
		{"off-catalog m1", func(in *engine.Input) { in.Doses[0].Product, in.Doses[0].FreeProduct = nil, &free },
			unknownAt("hepb", hexaUsed, true, m1Invalid, completeR, notInCatalog)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			in := goldenInput(t, "f13-hepb-birth-dose-6in1-complete")
			c.mutate(&in)
			out := historyOutput(t, e, in)
			checkAssessment(t, pick(t, out, "hepb"), c.hepb)
			// The same record checks as main: main's hepb with SWITCHED_PRODUCT
			// taken out.
			base := historyOutput(t, ruleless, in)
			want := c.hepb
			want.Reasons = slices.DeleteFunc(slices.Clone(want.Reasons), func(r engine.Reason) bool { return r.Code == engine.ReasonSwitchedProduct })
			checkAssessment(t, pick(t, base, "hepb"), want)
			checkAssessment(t, pick(t, out, "rota"), pick(t, base, "rota"))
		})
	}
}

// TestSwitchScope (In scope 6): SWITCHED_PRODUCT needs two distinct known
// products among the records, and step 5 to run. Each row is main's
// output. Pins the known-product set (a freeProduct or a repeated product
// is not a switch) and the step-1 return before step 5.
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
	// No rules: g2's input on illustrative-products is g2's rota without
	// SWITCHED_PRODUCT.
	t.Run("no same-product rule", func(t *testing.T) {
		t.Parallel()
		out := historyOutput(t, loadEngine(t, "illustrative-products"), goldenInput(t, "f13-rotarix-rotateq-switched-product"))
		checkAssessment(t, pick(t, out, "rota"), rotaDue)
	})
}

// TestSeasonWindow (In scope 7, sad:345): the target window is the first
// yearly window that starts after the last dose and ends after
// max(today, E); Du = max(E, its start), O = its end. Pins the target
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

// TestLevelFourUnknown (In scope 8, sad:346): g5's level-4 last dose with
// onLastDoseUnknown absent or unknown gives ⚪ with step 7's
// PREVIOUS_DOSE_DATE_UNKNOWN and no next dose. Pins the unknown-last-dose
// test on a booster and the unknown outcome.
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

// TestBoosterHistoryCases (In scope 8, sad:346, spec:433): a ⚪ from the
// history with no dated dose becomes the treatAsDue booster for a certain
// adult. Rows 1–2 pin the hook after layer 6 (forgotChildhood) and layer 7
// (an unknown declaration, createdAt 06-15 after dose 1's Du 1981-08-15);
// rows 3–4 pin its adult and no-dated-dose conditions (main's output).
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
