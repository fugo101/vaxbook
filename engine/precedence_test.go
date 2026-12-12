package engine_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/fugo101/vaxbook/engine"
	"github.com/fugo101/vaxbook/ruleset"
)

// Engine tests of the profile context and its precedence outside the
// goldens (issue #16, S5; SAD §5.3 steps 10 and 11). The fixture is
// illustrative-history unless a test says otherwise; its derivation notation
// is the golden README's "S5 derivations". Every assessment also passes
// checkAssessmentShape. The shared base input b0 is birth 2026-01-01 (day),
// no dose, today 2026-07-01, with these results on its own:
//   - pertussis: E = b + 6w = 02-12, Du = b + 2m = 03-01, O = 03-08 → 🔴;
//   - hepb: E = b + 4w = 01-29, Du = b + 1m = 02-01, O = 02-08 → 🔴;
//   - rota: past b + 15w = 04-16 with no dose → outOfAge;
//   - rabies: infoOnly.

var (
	pertussisUsed = []string{"pertussis-primary"}
	hepbUsed      = []string{"hepb-primary"}
	notEntered    = engine.Reason{Code: engine.ReasonNotEntered}
	notEnteredV   = engine.Reason{Code: engine.ReasonNotEntered, Params: engine.ReasonParams{Variant: engine.VariantEverVaccinated}}
	forgot        = engine.Reason{Code: engine.ReasonForgotChildhood}
	suspended     = engine.Reason{Code: engine.ReasonSuspended}
	declined      = engine.Reason{Code: engine.ReasonDeclaredDeclined}
	declUnknown   = engine.Reason{Code: engine.ReasonDeclaredUnknown}
	infoOnly      = engine.Reason{Code: engine.ReasonInfoOnly}
	outOfAge      = engine.Reason{Code: engine.ReasonOutOfAge}
)

// b0 is the shared base input of these tests.
func b0(t testing.TB) engine.Input {
	t.Helper()
	return engine.Input{Today: mustDate(t, "2026-07-01"), Profile: engine.Profile{Birth: dayDate("2026-01-01")}, Doses: []engine.DoseRecord{}}
}

// withStatus sets the history status and its day.
func withStatus(t testing.TB, in engine.Input, s engine.HistoryStatus, at string) engine.Input {
	t.Helper()
	in.Profile.HistoryStatus = &s
	in.Profile.HistoryStatusAt = mustDate(t, at)
	return in
}

// declaration is a declaration of disease; until "" leaves it out.
func declaration(t testing.TB, disease string, kind engine.DeclarationKind, createdAt, until string) engine.Declaration {
	t.Helper()
	d := engine.Declaration{Disease: disease, Kind: kind, CreatedAt: mustDate(t, createdAt)}
	if until != "" {
		d.Until = mustDate(t, until)
	}
	return d
}

// historyOutput evaluates in on e and checks the shape of every assessment.
func historyOutput(t testing.TB, e *engine.Engine, in engine.Input) engine.Output {
	t.Helper()
	out, _ := evaluate(t, e, nil, in)
	for _, a := range out.Assessments {
		checkAssessmentShape(t, "in-test", a)
	}
	return out
}

// pick returns the assessment of disease in out.
func pick(t testing.TB, out engine.Output, disease string) engine.Assessment {
	t.Helper()
	for _, a := range out.Assessments {
		if a.Disease == disease {
			return a
		}
	}
	t.Fatalf("no %s assessment in %+v", disease, out)
	return engine.Assessment{}
}

// checkPending compares historyIncompletePending with want (nil: absent).
func checkPending(t *testing.T, out engine.Output, want ...string) {
	t.Helper()
	if !slices.Equal(out.HistoryIncompletePending, want) {
		t.Errorf("historyIncompletePending %v, want %v", out.HistoryIncompletePending, want)
	}
}

func unknownAt(disease string, series []string, est bool, reasons ...engine.Reason) engine.Assessment {
	return engine.Assessment{Disease: disease, Bucket: engine.BucketUnknown, SeriesUsed: series, Estimated: est, Reasons: reasons}
}

func acknowledgedAt(disease string, series []string, est bool, reasons ...engine.Reason) engine.Assessment {
	return engine.Assessment{Disease: disease, Block: engine.BlockAcknowledged, SeriesUsed: series, Estimated: est, Reasons: reasons}
}

func infoOnlyAt(est bool, reasons ...engine.Reason) engine.Assessment {
	return engine.Assessment{Disease: "rabies", Block: engine.BlockInfoOnly, Estimated: est, Reasons: reasons}
}

func overdueAt(t testing.TB, disease string, series []string, n int, earliest, due, overdue string) engine.Assessment {
	t.Helper()
	return engine.Assessment{Disease: disease, Bucket: engine.BucketOverdue, NextDose: nextDose(t, n, earliest, due, overdue), SeriesUsed: series}
}

// TestLayerLadder (In scope 3, 5, 6, 9): b0 with notFinished at today.
// Each higher layer appends its code after the ones below; a suspension
// neither keeps nor releases pending, an acknowledged declaration releases
// it.
func TestLayerLadder(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-history")
	in := withStatus(t, b0(t), engine.HistoryNotFinished, "2026-07-01")

	out := historyOutput(t, e, in)
	checkAssessment(t, pick(t, out, "pertussis"), unknownAt("pertussis", pertussisUsed, false, notEntered))
	checkPending(t, out, "pertussis", "hepb")

	in.Suspensions = []engine.Suspension{{Kind: engine.SuspendDisease, ID: "pertussis"}}
	out = historyOutput(t, e, in)
	checkAssessment(t, pick(t, out, "pertussis"), unknownAt("pertussis", pertussisUsed, false, notEntered, suspended))
	checkPending(t, out, "pertussis", "hepb")

	in.Declarations = []engine.Declaration{declaration(t, "pertussis", engine.DeclaredDeclined, "2026-07-01", "")}
	out = historyOutput(t, e, in)
	checkAssessment(t, pick(t, out, "pertussis"), acknowledgedAt("pertussis", pertussisUsed, false, notEntered, suspended, declined))
	checkPending(t, out, "hepb")
}

// TestPostponeExpiry (In scope 5, F04.6): postponedUntil is active iff today
// < until; on until the computed 🔴 returns.
func TestPostponeExpiry(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-history")
	in := b0(t)
	in.Declarations = []engine.Declaration{declaration(t, "pertussis", engine.DeclaredPostponedUntil, "2026-06-01", "2026-07-02")}
	checkAssessment(t, pick(t, historyOutput(t, e, in), "pertussis"),
		acknowledgedAt("pertussis", pertussisUsed, false, engine.Reason{Code: engine.ReasonDeclaredPostponedUntil}))
	in.Declarations = []engine.Declaration{declaration(t, "pertussis", engine.DeclaredPostponedUntil, "2026-06-01", "2026-07-01")}
	checkAssessment(t, pick(t, historyOutput(t, e, in), "pertussis"),
		overdueAt(t, "pertussis", pertussisUsed, 1, "2026-02-12", "2026-03-01", "2026-03-08"))
}

// TestDoctorAdvisedAgainst (In scope 5): layer 2 wins over a computed 🔴
// and over layer 5's outOfAge, which stays as a masked reason; rota has no
// seriesUsed (no dose given).
func TestDoctorAdvisedAgainst(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-history")
	advised := engine.Reason{Code: engine.ReasonDeclaredDoctorAdvisedAgainst}
	in := b0(t)
	in.Declarations = []engine.Declaration{declaration(t, "pertussis", engine.DeclaredDoctorAdvisedAgainst, "2026-06-01", "")}
	checkAssessment(t, pick(t, historyOutput(t, e, in), "pertussis"), acknowledgedAt("pertussis", pertussisUsed, false, advised))
	in.Declarations = []engine.Declaration{declaration(t, "rota", engine.DeclaredDoctorAdvisedAgainst, "2026-06-01", "")}
	checkAssessment(t, pick(t, historyOutput(t, e, in), "rota"), acknowledgedAt("rota", nil, false, outOfAge, advised))
}

// TestLevelFiveCutOff (In scope 7, EQ23): an "unknown" history declaration
// of hepb (Du 02-01) masks a milestone due strictly before createdAt; a
// dose record wins over the declaration. With hepb r1 02-01 (≥ E 01-29,
// counted): dose 2 E = r1 + 4w = 03-01, Du = max(E, b + 2m = 03-01) =
// 03-01, O = 03-08 → 🔴. The createdAt 06-01 run discriminates: without the
// record rule, Du 03-01 < 06-01 would give DECLARED_UNKNOWN.
func TestLevelFiveCutOff(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-history")
	in := b0(t)
	in.Declarations = []engine.Declaration{declaration(t, "hepb", engine.DeclaredUnknown, "2026-02-02", "")}
	checkAssessment(t, pick(t, historyOutput(t, e, in), "hepb"), unknownAt("hepb", hepbUsed, false, declUnknown))
	in.Declarations = []engine.Declaration{declaration(t, "hepb", engine.DeclaredUnknown, "2026-02-01", "")}
	checkAssessment(t, pick(t, historyOutput(t, e, in), "hepb"), overdueAt(t, "hepb", hepbUsed, 1, "2026-01-29", "2026-02-01", "2026-02-08"))
	in.Doses = []engine.DoseRecord{doseOf("hepb", "r1", dayDate("2026-02-01"), "")}
	for _, created := range []string{"2026-02-02", "2026-06-01"} {
		in.Declarations = []engine.Declaration{declaration(t, "hepb", engine.DeclaredUnknown, created, "")}
		checkAssessment(t, pick(t, historyOutput(t, e, in), "hepb"), overdueAt(t, "hepb", hepbUsed, 2, "2026-03-01", "2026-03-01", "2026-03-08"))
	}
}

// TestHistoryDeclarationOverStatus (In scope 7, SAD §5.3 step 10 "History
// declarations"): a history declaration switches layer 6 off for its
// disease, so it is not pending.
func TestHistoryDeclarationOverStatus(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-history")
	in := withStatus(t, b0(t), engine.HistoryNotFinished, "2026-07-01")
	in.Declarations = []engine.Declaration{declaration(t, "hepb", engine.DeclaredConfirmedNotVaccinated, "2026-07-01", "")}
	out := historyOutput(t, e, in)
	checkAssessment(t, pick(t, out, "hepb"), overdueAt(t, "hepb", hepbUsed, 1, "2026-01-29", "2026-02-01", "2026-02-08"))
	checkPending(t, out, "pertussis")
	in.Declarations = []engine.Declaration{declaration(t, "hepb", engine.DeclaredUnknown, "2026-07-01", "")}
	out = historyOutput(t, e, in)
	checkAssessment(t, pick(t, out, "hepb"), unknownAt("hepb", hepbUsed, false, declUnknown))
	checkPending(t, out, "pertussis")
}

// TestOptionTwoYieldsToRecords (In scope 7, F04.5): forgotChildhood skips a
// disease with a dose record. Pertussis r1 03-01: dose 2 E = 03-29, Du =
// max(E, b + 3m = 04-01) = 04-01, O = 04-08 → 🔴; hepb has no record.
func TestOptionTwoYieldsToRecords(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-history")
	in := withStatus(t, b0(t), engine.HistoryForgotChildhood, "2026-07-01")
	in.Doses = []engine.DoseRecord{doseOf("pertussis", "r1", dayDate("2026-03-01"), "")}
	out := historyOutput(t, e, in)
	checkAssessment(t, pick(t, out, "pertussis"), overdueAt(t, "pertussis", pertussisUsed, 2, "2026-03-29", "2026-04-01", "2026-04-08"))
	checkAssessment(t, pick(t, out, "hepb"), unknownAt("hepb", hepbUsed, false, forgot))
	checkPending(t, out)
}

// TestOptionTwoAdultStage (In scope 7, EQ13, SAD §5.3 step 10 layer 6):
// forgotChildhood masks only milestones of childhood-stage series. One
// generic series late-1, one dose with min age 9y at 9y; birth 2015-01-01,
// today 2026-01-01: E = Du = 2024-01-01, O = 2024-01-08 → 🔴. Aged 11, so no
// variant.
func TestOptionTwoAdultStage(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		stage ruleset.Stage
		want  func(t testing.TB) engine.Assessment
	}{
		{ruleset.Adult, func(t testing.TB) engine.Assessment {
			return overdueAt(t, "late", []string{"late-1"}, 1, "2024-01-01", "2024-01-01", "2024-01-08")
		}},
		{ruleset.Childhood, func(testing.TB) engine.Assessment {
			return unknownAt("late", []string{"late-1"}, false, forgot)
		}},
	} {
		t.Run(string(c.stage), func(t *testing.T) {
			t.Parallel()
			s := &ruleset.Snapshot{Version: "in-test", Illustrative: true, Diseases: []ruleset.Disease{{ID: "late", Name: "Late"}},
				Series: []ruleset.Series{{ID: "late-1", Disease: "late", Stage: c.stage, Plans: []ruleset.Plan{{ID: "main",
					Doses: []ruleset.DoseRule{rule(t, "P9Y", "", "", ruleset.FromBirth, "P9Y")}}}}}}
			e := newEngine(t, s)
			in := withStatus(t, engine.Input{Today: mustDate(t, "2026-01-01"), Profile: engine.Profile{Birth: dayDate("2015-01-01")},
				Doses: []engine.DoseRecord{}}, engine.HistoryForgotChildhood, "2026-01-01")
			checkAssessment(t, pick(t, historyOutput(t, e, in), "late"), c.want(t))
		})
	}
}

// TestStrictBefore (In scope 7): a milestone due on historyStatusAt is
// after the moment and computed normally. Birth 2026-01-01, today 03-10,
// notFinished at 03-01: pertussis Du 03-01 is not before it, hepb Du 02-01
// is.
func TestStrictBefore(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-history")
	in := b0(t)
	in.Today = mustDate(t, "2026-03-10")
	out := historyOutput(t, e, withStatus(t, in, engine.HistoryNotFinished, "2026-03-01"))
	checkAssessment(t, pick(t, out, "pertussis"), overdueAt(t, "pertussis", pertussisUsed, 1, "2026-02-12", "2026-03-01", "2026-03-08"))
	checkAssessment(t, pick(t, out, "hepb"), unknownAt("hepb", hepbUsed, false, notEntered))
	checkPending(t, out, "hepb")
}

// TestVariantAtEighteen (In scope 7): NOT_ENTERED carries everVaccinated
// iff b_hi + 18y ≤ today and the disease has no dose record. notFinished at
// today 2026-06-15, no dose unless stated.
//   - birth 2008-06-15: + 18y = 2026-06-15 ≤ today → variant;
//   - birth 2008-06-16: + 18y = 2026-06-16 > today → none;
//   - birth year 2008: b_hi 2008-12-31 + 18y = 2026-12-31 > today → none;
//     both ends are ⚪ NOT_ENTERED with the same key, so they agree (est);
//   - birth 1981-06-15 with pertussis r1 1981-08-15 (≥ E 07-27, counted):
//     dose 2 E = 09-12, Du = max(E, b + 3m = 09-15) = 09-15 → NOT_ENTERED
//     with no variant; hepb has no record → variant.
func TestVariantAtEighteen(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-history")
	cases := []struct {
		name           string
		birth          engine.RecalledDate
		doses          []engine.DoseRecord
		est            bool
		pertussis, hep engine.Reason
	}{
		{"18 today", dayDate("2008-06-15"), nil, false, notEnteredV, notEnteredV},
		{"18 tomorrow", dayDate("2008-06-16"), nil, false, notEntered, notEntered},
		{"year birth", engine.RecalledDate{Value: "2008", Precision: engine.Year}, nil, true, notEntered, notEntered},
		{"adult with a pertussis record", dayDate("1981-06-15"),
			[]engine.DoseRecord{doseOf("pertussis", "r1", dayDate("1981-08-15"), "")}, false, notEntered, notEnteredV},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			in := engine.Input{Today: mustDate(t, "2026-06-15"), Profile: engine.Profile{Birth: c.birth}, Doses: c.doses}
			if in.Doses == nil {
				in.Doses = []engine.DoseRecord{}
			}
			out := historyOutput(t, e, withStatus(t, in, engine.HistoryNotFinished, "2026-06-15"))
			checkAssessment(t, pick(t, out, "pertussis"), unknownAt("pertussis", pertussisUsed, c.est, c.pertussis))
			checkAssessment(t, pick(t, out, "hepb"), unknownAt("hepb", hepbUsed, c.est, c.hep))
			checkPending(t, out, "pertussis", "hepb")
		})
	}
}

// TestTwoBirthEnds (In scope 7, step 4): birth month 2026-01, today 03-10,
// notFinished at 02-15. hepb has no bracket and no maximum age: two
// evaluated dates. b_lo 01-01: Du 02-01 < 02-15 → NOT_ENTERED. b_hi 01-31:
// E = 02-28, Du = 01-31 + 1m = 02-28 (clamped), O = 03-07 ≤ today → 🔴,
// and Du ≥ 02-15 → computed. The ends differ in blocking reasons → ⚪
// BIRTH_DATE_IMPRECISE{fullBirthDate} (month birth), then the later end's
// reasons (none), then NOT_ENTERED; one end is enough to be pending.
func TestTwoBirthEnds(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-history")
	in := engine.Input{Today: mustDate(t, "2026-03-10"), Profile: engine.Profile{Birth: monthDate("2026-01")}, Doses: []engine.DoseRecord{}}
	out := historyOutput(t, e, withStatus(t, in, engine.HistoryNotFinished, "2026-02-15"))
	imprecise := engine.Reason{Code: engine.ReasonBirthDateImprecise, Params: engine.ReasonParams{Hint: engine.HintFullBirthDate}}
	checkAssessment(t, pick(t, out, "hepb"), unknownAt("hepb", hepbUsed, true, imprecise, notEntered))
	if !slices.Contains(out.HistoryIncompletePending, "hepb") {
		t.Errorf("historyIncompletePending %v, want hepb in it", out.HistoryIncompletePending)
	}
}

// TestNoDueDate (In scope 7): with no birth date and no dose there is no due
// date, so layer 6 does not apply and nothing is pending.
func TestNoDueDate(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-history")
	in := b0(t)
	in.Profile.Birth = engine.RecalledDate{Precision: engine.None}
	out := historyOutput(t, e, withStatus(t, in, engine.HistoryNotFinished, "2026-07-01"))
	noBirth := engine.Reason{Code: engine.ReasonNoBirthDate}
	for _, d := range []string{"pertussis", "hepb", "rota"} {
		checkAssessment(t, pick(t, out, d), unknownAt(d, nil, true, noBirth))
	}
	checkAssessment(t, pick(t, out, "rabies"), infoOnlyAt(true, infoOnly))
	checkPending(t, out)
}

// layeredGolden is a golden input re-run with S5 members added, and the
// expected assessment of each disease.
type layeredGolden struct {
	golden  string
	declare bool // a declined declaration on every disease; else a disease suspension on every disease
	want    []engine.Assessment
}

// TestLayersOverDataUnknowns (In scope 3, 4, 8): layers 1–3 win over every
// layer-7 data ⚪ (NO_SERIES_IN_EFFECT, NO_BIRTH_DATE, CATCH_UP_ASK_DOCTOR,
// RULE_CHANGE_PENDING) and over the step-1 early return with layer 5's
// outOfAge, keeping those reasons as masked reasons before the S5 codes.
// Each golden input is re-run with a declined declaration (createdAt =
// today) on every disease of its fixture, and with a disease suspension on
// every disease. rabies (infoOnly) appends the layer-2 or layer-3 code
// before INFO_ONLY.
func TestLayersOverDataUnknowns(t *testing.T) {
	t.Parallel()
	noSeries := engine.Reason{Code: engine.ReasonNoSeriesInEffect}
	noBirth := engine.Reason{Code: engine.ReasonNoBirthDate}
	catchUp := engine.Reason{Code: engine.ReasonCatchUpAskDoctor}
	pending := engine.Reason{Code: engine.ReasonRuleChangePending}
	future := engine.Reason{Code: engine.ReasonDateInFuture, Params: engine.ReasonParams{Dose: "r1"}}
	cases := []layeredGolden{
		{"no-series-before-no-birth-date", true, []engine.Assessment{
			acknowledgedAt("ed", nil, true, noBirth, declined),
			acknowledgedAt("gone", nil, true, noSeries, declined),
			acknowledgedAt("bare", nil, true, noSeries, declined),
		}},
		{"no-series-before-no-birth-date", false, []engine.Assessment{
			unknownAt("ed", nil, true, noBirth, suspended),
			unknownAt("gone", nil, true, noSeries, suspended),
			unknownAt("bare", nil, true, noSeries, suspended),
		}},
		{"catch-up-ask-doctor", true, []engine.Assessment{acknowledgedAt("cu", []string{"cu-1"}, false, catchUp, declined)}},
		{"catch-up-ask-doctor", false, []engine.Assessment{unknownAt("cu", []string{"cu-1"}, false, catchUp, suspended)}},
		{"rule-change-pending", true, []engine.Assessment{
			acknowledgedAt("ed", []string{"ed-2025"}, false, declined),
			acknowledgedAt("gone", []string{"gone-1"}, false, pending, declined),
			acknowledgedAt("bare", nil, false, noSeries, declined),
		}},
		{"rule-change-pending", false, []engine.Assessment{
			unknownAt("ed", []string{"ed-2025"}, false, suspended),
			unknownAt("gone", []string{"gone-1"}, false, pending, suspended),
			unknownAt("bare", nil, false, noSeries, suspended),
		}},
		{"layer-5-over-record-scoped", true, []engine.Assessment{
			acknowledgedAt("pertussis", pertussisUsed, false, declined),
			acknowledgedAt("hepb", hepbUsed, false, declined),
			acknowledgedAt("rota", nil, false, future, outOfAge, declined),
			infoOnlyAt(false, declined, infoOnly),
		}},
		{"layer-5-over-record-scoped", false, []engine.Assessment{
			unknownAt("pertussis", pertussisUsed, false, suspended),
			unknownAt("hepb", hepbUsed, false, suspended),
			unknownAt("rota", nil, false, future, outOfAge, suspended),
			infoOnlyAt(false, suspended, infoOnly),
		}},
	}
	for _, c := range cases {
		name := c.golden + map[bool]string{true: " declined", false: " suspended"}[c.declare]
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := readGolden(t, "testdata/golden/"+c.golden+".json")
			s := loadSnapshot(t, g.RuleSet)
			in, err := engine.DecodeInput(g.Input)
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range s.Diseases {
				if c.declare {
					in.Declarations = append(in.Declarations, engine.Declaration{Disease: d.ID, Kind: engine.DeclaredDeclined, CreatedAt: in.Today})
				} else {
					in.Suspensions = append(in.Suspensions, engine.Suspension{Kind: engine.SuspendDisease, ID: d.ID})
				}
			}
			out := historyOutput(t, loadEngine(t, g.RuleSet), in)
			if !reflect.DeepEqual(out.Assessments, c.want) {
				t.Errorf("assessments\n  %+v\nwant\n  %+v", out.Assessments, c.want)
			}
			checkPending(t, out)
		})
	}
	// Layer 6 over a data ⚪ (In scope 7): catch-up-ask-doctor (birth
	// 2023-01-10, today 2026-02-10) with notFinished at today. The masked
	// Du = b + 12m = 2024-01-10 < 02-10 → NOT_ENTERED after
	// CATCH_UP_ASK_DOCTOR, and cu is pending. RULE_CHANGE_PENDING keeps
	// hasNext the same way and takes the same path.
	t.Run("catch-up-ask-doctor not entered", func(t *testing.T) {
		t.Parallel()
		g := readGolden(t, "testdata/golden/catch-up-ask-doctor.json")
		in, err := engine.DecodeInput(g.Input)
		if err != nil {
			t.Fatal(err)
		}
		out := historyOutput(t, loadEngine(t, g.RuleSet), withStatus(t, in, engine.HistoryNotFinished, "2026-02-10"))
		checkAssessment(t, pick(t, out, "cu"), unknownAt("cu", []string{"cu-1"}, false, catchUp, notEntered))
		checkPending(t, out, "cu")
	})
}

// TestLayerOneOverStepOne (In scope 4): an information-only disease stops
// after steps 1–2: a rabies record after today keeps its DATE_IN_FUTURE as
// a masked reason before INFO_ONLY; a valid record is accepted (F04.1).
func TestLayerOneOverStepOne(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-history")
	in := b0(t)
	in.Doses = []engine.DoseRecord{doseOf("rabies", "r1", dayDate("2026-07-02"), "")}
	future := engine.Reason{Code: engine.ReasonDateInFuture, Params: engine.ReasonParams{Dose: "r1"}}
	checkAssessment(t, pick(t, historyOutput(t, e, in), "rabies"), infoOnlyAt(false, future, infoOnly))
	in.Doses = []engine.DoseRecord{doseOf("rabies", "r1", dayDate("2026-06-01"), "")}
	checkAssessment(t, pick(t, historyOutput(t, e, in), "rabies"), infoOnlyAt(false, infoOnly))
}

// TestLayerFiveOverStepOneKeepsUnknown (In scope 8): as the golden
// layer-5-over-record-scoped with a second rota record r2 1981-09-01: n = 2
// is not below rota-primary's 2 doses, so the series could be complete and
// the step-1 ⚪ stays.
func TestLayerFiveOverStepOneKeepsUnknown(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-history")
	in := engine.Input{Today: mustDate(t, "2026-06-15"), Profile: engine.Profile{Birth: dayDate("1981-06-15")},
		Doses: []engine.DoseRecord{rota("r1", dayDate("2026-07-01"), ""), rota("r2", dayDate("1981-09-01"), "")}}
	future := engine.Reason{Code: engine.ReasonDateInFuture, Params: engine.ReasonParams{Dose: "r1"}}
	checkAssessment(t, pick(t, historyOutput(t, e, in), "rota"), unknownAt("rota", nil, false, future))
}

// futureRota is the input of the golden layer-5-over-record-scoped with
// birth date birth: rota r1 dated 2026-07-01, after today 2026-06-15.
func futureRota(t testing.TB, birth engine.RecalledDate) engine.Input {
	t.Helper()
	return engine.Input{Today: mustDate(t, "2026-06-15"), Profile: engine.Profile{Birth: birth},
		Doses: []engine.DoseRecord{rota("r1", dayDate("2026-07-01"), "")}}
}

// TestLayerFiveOverStepTwo (In scope 8): layer 5 wins over a step-2 ⚪ as
// over a step-1 ⚪. In-test disease q with one generic series q-1
// (maxAgeComplete 2y; dose 1 min age 6w at 2m, doses 2 and 3 min interval
// 4w at 3m and 4m). Birth 1981-06-15, today 2026-06-15; q r1 and r2 both
// dated month 1981-08 with no number, so their ranges overlap: step 2 gives
// ⚪ [OVERLAPPING_ESTIMATED_DATES{doses: [r1, r2]}] (time order, then ID),
// est. q-1 is the only series in effect, its last day at the latest birth
// date is 1983-06-14 < today, and n = 2 < 3 → outOfAge with the step-2
// reason masked before OUT_OF_AGE, est, no seriesUsed.
func TestLayerFiveOverStepTwo(t *testing.T) {
	t.Parallel()
	e := newEngine(t, oneDiseaseSnapshot(nil, qSeries(t, "q-1", "", "", "P2Y", []ruleset.DoseRule{
		rule(t, "P6W", "", "", ruleset.FromBirth, "P2M"),
		rule(t, "", "P4W", "", ruleset.FromBirth, "P3M"),
		rule(t, "", "P4W", "", ruleset.FromBirth, "P4M"),
	})))
	aug := engine.RecalledDate{Value: "1981-08", Precision: engine.Month}
	in := engine.Input{Today: mustDate(t, "2026-06-15"), Profile: engine.Profile{Birth: dayDate("1981-06-15")},
		Doses: []engine.DoseRecord{doseOf("q", "r1", aug, ""), doseOf("q", "r2", aug, "")}}
	overlap := engine.Reason{Code: engine.ReasonOverlappingEstimatedDates, Params: engine.ReasonParams{Doses: []string{"r1", "r2"}}}
	checkAssessment(t, pick(t, historyOutput(t, e, in), "q"),
		engine.Assessment{Disease: "q", Block: engine.BlockOutOfAge, Estimated: true, Reasons: []engine.Reason{overlap, outOfAge}})
}

// TestLayerFiveEverySeriesInEffect (In scope 8): every series in effect
// must be certainly out. illustrative-max-age, as futureRota with birth
// 1981-06-15: step 1 gives ⚪ [DATE_IN_FUTURE{dose: r1}]. rota-rotarix
// (maxAgeComplete 24w, 2 doses) and rota-rotateq (32w, 3 doses) are past
// their last days with n = 1, but rota-rotavin has no maxAgeComplete →
// the ⚪ stays.
func TestLayerFiveEverySeriesInEffect(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-max-age")
	future := engine.Reason{Code: engine.ReasonDateInFuture, Params: engine.ReasonParams{Dose: "r1"}}
	checkAssessment(t, pick(t, historyOutput(t, e, futureRota(t, dayDate("1981-06-15"))), "rota"), unknownAt("rota", nil, false, future))
}

// TestLayerFiveCountsDoseNumbers (In scope 8): n is the larger of the
// number of records and their largest dose number. As the golden
// layer-5-over-record-scoped with r1 numbered 2 for rota: one record, but
// n = 2 is not below rota-primary's 2 doses → the ⚪ stays.
func TestLayerFiveCountsDoseNumbers(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-history")
	in := futureRota(t, dayDate("1981-06-15"))
	in.Doses[0].DoseNumbers = map[string]engine.DoseNumber{"rota": 2}
	future := engine.Reason{Code: engine.ReasonDateInFuture, Params: engine.ReasonParams{Dose: "r1"}}
	checkAssessment(t, pick(t, historyOutput(t, e, in), "rota"), unknownAt("rota", nil, false, future))
}

// TestLayerFiveNeedsLatestBirthDate (In scope 8): the birth date must be
// known, and the last day of maxAgeComplete is taken at the latest birth
// date. futureRota on illustrative-history, step 1 ⚪ [DATE_IN_FUTURE{dose:
// r1}], est (birth not day-precise), with n = 1 < 2:
//   - birth none: no birth date → the ⚪ stays;
//   - birth year 2025: rota-primary's last day (b + 8m − 1d) is 2025-08-31
//     at b_lo 2025-01-01, past today, but 2026-08-30 at b_hi 2025-12-31, not
//     past today → the ⚪ stays.
func TestLayerFiveNeedsLatestBirthDate(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-history")
	future := engine.Reason{Code: engine.ReasonDateInFuture, Params: engine.ReasonParams{Dose: "r1"}}
	for _, birth := range []engine.RecalledDate{{Precision: engine.None}, {Value: "2025", Precision: engine.Year}} {
		t.Run(string(birth.Precision), func(t *testing.T) {
			t.Parallel()
			checkAssessment(t, pick(t, historyOutput(t, e, futureRota(t, birth)), "rota"), unknownAt("rota", nil, true, future))
		})
	}
}

// TestHistoryLayersAfterLaterRuns (In scope 7): layer 6 reads the result of
// the later runs. minimal-effective-dating, birth 2025-10-25, no dose,
// today 2025-12-28, notFinished at today. gone: gone-1 is in effect today,
// E = b + 6w = 12-06, Du = b + 2m = 12-25, O = 2026-01-01, a clean next
// dose. B = 2026-01-01 ∈ (today, O]; segment B has no series of gone, so
// the run at B is ⚪ NO_SERIES_IN_EFFECT → ⚪ [RULE_CHANGE_PENDING] with the
// masked Du 12-25 (issue #36 Otherwise, as the golden rule-change-pending).
// Du 12-25 < 12-28 → NOT_ENTERED appended, seriesUsed [gone-1]. ed (Du*
// 12-25) is masked the same way, so pending is [ed, gone].
func TestHistoryLayersAfterLaterRuns(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "minimal-effective-dating")
	in := engine.Input{Today: mustDate(t, "2025-12-28"), Profile: engine.Profile{Birth: dayDate("2025-10-25")}, Doses: []engine.DoseRecord{}}
	out := historyOutput(t, e, withStatus(t, in, engine.HistoryNotFinished, "2025-12-28"))
	checkAssessment(t, pick(t, out, "gone"),
		unknownAt("gone", []string{"gone-1"}, false, engine.Reason{Code: engine.ReasonRuleChangePending}, notEntered))
	checkPending(t, out, "ed", "gone")
}

// TestHistoryLayersAnyRunDue (issue #55, Q131 (a); the layer-7 twin of the
// golden not-entered-before-later-run, which needs a disease with no dose
// record: a dose record wins over layer 7, SAD §5.3 step 10 layer 7). Layers
// 6 and 7 mask a milestone that is before the cut-off under the rules of any
// run: today's run's due date, a joined later run's or the merged one.
// In-test snapshot of disease q: t-2025 (until 2026-01-01; one dose minAge
// 6w due birth + 2m) and t-2026 (from then; one dose minAge 6w due birth +
// 3m). Birth 2025-10-26, day (6w@b = 12-07, 2m@b = 12-26, 3m@b =
// 2026-01-26), no dose, today 2025-12-31.
//   - Today's run (t-2025): E = 12-07, Du = 12-26, O = 2026-01-02. B =
//     01-01 ∈ (12-31, 01-02] → the run at B (t-2026): E_B = 12-07, Du_B =
//     01-26, O_B = 02-02, clean, k = 1. Merge: Du\* = 01-26, O\* = 02-02;
//     e_B = max(B, 12-07) = B and today's e = 12-07 < B → E\* = 12-07; today
//     ≥ E\*, Du\* ≤ T30 (01-30), today < O\* → computed 🟠 {1, 2025-12-07,
//     2026-01-26, 2026-02-02}, seriesUsed [t-2025].
//   - (a) Declaration {q, unknown, createdAt 2025-12-31}: today's run's Du
//     12-26 < 12-31 → ⚪ [DECLARED_UNKNOWN], seriesUsed [t-2025], not
//     pending. (Main: 🟠 as computed.)
//   - (b) Control, (a) with the later runs switched off: ⚪
//     [DECLARED_UNKNOWN].
//   - (c) Layer 6 on the same input: notFinished at 2025-12-31, no
//     declaration → ⚪ [NOT_ENTERED] (a child), seriesUsed [t-2025],
//     pending [q]. (Main: 🟠, not pending.)
func TestHistoryLayersAnyRunDue(t *testing.T) {
	t.Parallel()
	one := func(id, due string) ruleset.Series {
		return qSeries(t, id, "", "", "", []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, due)})
	}
	snap := oneDiseaseSnapshot(nil, ws(t, one("t-2025", "P2M"), "", "2026-01-01", "", ""), ws(t, one("t-2026", "P3M"), "2026-01-01", "", "", ""))
	e := newEngine(t, snap, warnCodes(snap)...)
	used := []string{"t-2025"}
	in := engine.Input{Today: mustDate(t, "2025-12-31"), Profile: engine.Profile{Birth: dayDate("2025-10-26")}, Doses: []engine.DoseRecord{}}
	out := historyOutput(t, e, in)
	checkAssessment(t, pick(t, out, "q"), engine.Assessment{Disease: "q", Bucket: engine.BucketDue,
		NextDose: nextDose(t, 1, "2025-12-07", "2026-01-26", "2026-02-02"), SeriesUsed: used})

	declared := in
	declared.Declarations = []engine.Declaration{declaration(t, "q", engine.DeclaredUnknown, "2025-12-31", "")}
	out = historyOutput(t, e, declared)
	checkAssessment(t, pick(t, out, "q"), unknownAt("q", used, false, declUnknown))
	checkPending(t, out)
	off, err := engine.EvaluateWithoutLaterRuns(e, declared)
	if err != nil {
		t.Fatal(err)
	}
	checkAssessment(t, pick(t, off, "q"), unknownAt("q", used, false, declUnknown))

	out = historyOutput(t, e, withStatus(t, in, engine.HistoryNotFinished, "2025-12-31"))
	checkAssessment(t, pick(t, out, "q"), unknownAt("q", used, false, notEntered))
	checkPending(t, out, "q")
}

// TestHistoryLayersJoinedRunDue (issue #55, Q131 (a); #53 Fix: "a later run
// can also move the due date earlier"): layers 6 and 7 count a joined later
// run's own due date, even when it is before both today's run's and the
// shown one. TestHistoryLayersAnyRunDue's snapshot with the two due offsets
// swapped: t-2025 (until 2026-01-01; one dose minAge 6w due birth + 3m) and
// t-2026 (from then; one dose minAge 6w due birth + 2m). Birth 2025-10-26,
// day, no dose, today 2025-12-31.
//   - Today's run (t-2025): E = 12-07, Du = 2026-01-26, O = 02-02. B = 01-01
//     ∈ (12-31, 02-02] → the run at B (t-2026): E_B = 12-07, Du_B = 2025-12-26,
//     O_B = 2026-01-02; at B it is 🟠 (B < O_B), clean, k = 1, so it joins.
//     Merge: Du\* = 01-26, O\* = 02-02; e_B = max(B, 12-07) = B and today's e
//     = 12-07 < B → E\* = 12-07; today ≥ E\*, Du\* ≤ T30 (01-30), today < O\*
//     → 🟠 {1, 2025-12-07, 2026-01-26, 2026-02-02}, seriesUsed [t-2025], later
//     runs [{2026-01-01, [t-2026]}].
//   - notFinished at 2025-12-31: min(today's 01-26, the joined run's 12-26,
//     the shown 01-26) = 12-26 < 12-31 → ⚪ [NOT_ENTERED] (a child),
//     seriesUsed [t-2025], pending [q].
//   - {q, unknown, createdAt 2025-12-31} → ⚪ [DECLARED_UNKNOWN], seriesUsed
//     [t-2025], not pending.
//   - Control, notFinished at 2025-12-31 with the later runs switched off:
//     today's run alone, 🟠 {1, 2025-12-07, 2026-01-26, 2026-02-02}, not
//     pending. So only the joined run's own due date masks.
//
// Main gives 🟠 for both masked rows.
func TestHistoryLayersJoinedRunDue(t *testing.T) {
	t.Parallel()
	one := func(id, due string) ruleset.Series {
		return qSeries(t, id, "", "", "", []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, due)})
	}
	snap := oneDiseaseSnapshot(nil, ws(t, one("t-2025", "P3M"), "", "2026-01-01", "", ""), ws(t, one("t-2026", "P2M"), "2026-01-01", "", "", ""))
	e := newEngine(t, snap, warnCodes(snap)...)
	used := []string{"t-2025"}
	birth := dayDate("2025-10-26")
	in := engine.Input{Today: mustDate(t, "2025-12-31"), Profile: engine.Profile{Birth: birth}, Doses: []engine.DoseRecord{}}
	shown := engine.Assessment{Disease: "q", Bucket: engine.BucketDue,
		NextDose: nextDose(t, 1, "2025-12-07", "2026-01-26", "2026-02-02"), SeriesUsed: used}
	checkAssessment(t, pick(t, historyOutput(t, e, in), "q"), shown)
	laterRunsAre(t, e, "2025-12-31", birth, []engine.LaterView{{B: mustDate(t, "2026-01-01"), AtK: []string{"t-2026"}}})

	notFinished := withStatus(t, in, engine.HistoryNotFinished, "2025-12-31")
	out := historyOutput(t, e, notFinished)
	checkAssessment(t, pick(t, out, "q"), unknownAt("q", used, false, notEntered))
	checkPending(t, out, "q")

	declared := in
	declared.Declarations = []engine.Declaration{declaration(t, "q", engine.DeclaredUnknown, "2025-12-31", "")}
	out = historyOutput(t, e, declared)
	checkAssessment(t, pick(t, out, "q"), unknownAt("q", used, false, declUnknown))
	checkPending(t, out)

	off, err := engine.EvaluateWithoutLaterRuns(e, notFinished)
	if err != nil {
		t.Fatal(err)
	}
	checkAssessment(t, pick(t, off, "q"), shown)
	checkPending(t, off)
}

// TestHistoryLayersFailedMergeRun (issue #53 Fix, Q131 (a)): when the merge
// fails (SAD §5.3 step 7 "Otherwise"), a later run that joined before the
// failing one still counts for layer 3 (its series) and layers 6 and 7 (its
// due date). TestLaterRunKeyBothPending's snapshot with s-old due birth +
// 102w: g-2025 (until 2026-01-01; one dose minAge 6w due birth + 2y); from
// 2026-01-01 to 2026-01-05 s-young [6w, 2y) (due birth + 2y) and s-old [2y,
// —) (due birth + 102w); nothing from 2026-01-05. Birth 2024-01-01, day
// (6w@b = 2024-02-12, 102w@b = 2025-12-15), no dose, today 2025-12-16
// (one day after Du_B, so that the cut-offs below are today: issue #62
// reads a cut-off after today as today).
//   - Today's run (g-2025): E = 2024-02-12, Du = 2026-01-01, O = 01-08.
//     The run at 01-01 (age 2y at B → s-old): Du_B = 2025-12-15, clean, k =
//     1, so it joins. The run at 01-05 has no series → the merge fails → ⚪
//     [RULE_CHANGE_PENDING], seriesUsed [g-2025], later runs [{2026-01-01,
//     [s-old]}].
//   - {series s-old} suspension → ⚪ [RULE_CHANGE_PENDING, SUSPENDED]: s-old
//     joined before the failing run.
//   - notFinished at 2025-12-16 (today): the joined run's Du_B 2025-12-15 <
//     12-16 → ⚪ [RULE_CHANGE_PENDING, NOT_ENTERED], pending [q].
//   - {q, unknown, createdAt 2025-12-16 (today)} → ⚪ [RULE_CHANGE_PENDING,
//     DECLARED_UNKNOWN], not pending.
//   - Control, notFinished at 2025-12-16 with the later runs switched off:
//     today's run alone, 🟠 {1, 2024-02-12, 2026-01-01, 2026-01-08}, not
//     pending. So only the joined run's own due date masks.
func TestHistoryLayersFailedMergeRun(t *testing.T) {
	t.Parallel()
	one := func(id, due string) ruleset.Series {
		return qSeries(t, id, "", "", "", []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, due)})
	}
	snap := oneDiseaseSnapshot(nil,
		ws(t, one("g-2025", "P2Y"), "", "2026-01-01", "", ""),
		ws(t, one("s-young", "P2Y"), "2026-01-01", "2026-01-05", "P6W", "P2Y"),
		ws(t, one("s-old", "P102W"), "2026-01-01", "2026-01-05", "P2Y", ""),
	)
	e := newEngine(t, snap, warnCodes(snap)...)
	used, birth := []string{"g-2025"}, dayDate("2024-01-01")
	in := engine.Input{Today: mustDate(t, "2025-12-16"), Profile: engine.Profile{Birth: birth}, Doses: []engine.DoseRecord{}}
	out := historyOutput(t, e, in)
	checkAssessment(t, pick(t, out, "q"), unknownAt("q", used, false, rulePending))
	checkPending(t, out)
	laterRunsAre(t, e, "2025-12-16", birth, []engine.LaterView{{B: mustDate(t, "2026-01-01"), AtK: []string{"s-old"}}})

	suspendOld := in
	suspendOld.Suspensions = []engine.Suspension{{Kind: engine.SuspendSeries, ID: "s-old"}}
	checkAssessment(t, pick(t, historyOutput(t, e, suspendOld), "q"), unknownAt("q", used, false, rulePending, suspended))

	notFinished := withStatus(t, in, engine.HistoryNotFinished, "2025-12-16")
	out = historyOutput(t, e, notFinished)
	checkAssessment(t, pick(t, out, "q"), unknownAt("q", used, false, rulePending, notEntered))
	checkPending(t, out, "q")

	declared := in
	declared.Declarations = []engine.Declaration{declaration(t, "q", engine.DeclaredUnknown, "2025-12-16", "")}
	out = historyOutput(t, e, declared)
	checkAssessment(t, pick(t, out, "q"), unknownAt("q", used, false, rulePending, declUnknown))
	checkPending(t, out)

	off, err := engine.EvaluateWithoutLaterRuns(e, notFinished)
	if err != nil {
		t.Fatal(err)
	}
	checkAssessment(t, pick(t, off, "q"), engine.Assessment{Disease: "q", Bucket: engine.BucketDue,
		NextDose: nextDose(t, 1, "2024-02-12", "2026-01-01", "2026-01-08"), SeriesUsed: used})
	checkPending(t, off)
}

// TestHistoryLayersCappedDue (issue #50, from PR #48; issue #62): layers 6
// and 7 compare the shown, capped due date with the cut-off, strictly
// (SAD §5.3 step 10 layers 6 and 7). A cap only lowers a due date, and a
// lowered due date is never before today, so a cut-off in (capped Du,
// uncapped Du] lies after today. Issue #62 (Q133 (a)) reads a
// historyStatusAt or a createdAt after today as today, so a capped due date
// is never masked: each case pairs a cut-off in (capped Du, uncapped Du],
// which before #62 masked, with its mirror at the boundary, cut-off = capped
// Du, and both now show the result unchanged.
//
// No later runs. Series c of disease q (generic, childhood, maxAgeComplete
// 2y; one dose minAge 1y due birth + 3y). Birth 2024-03-01, day, no dose,
// today 2025-10-01 (T30 10-31, T6m 2026-04-01): E = 2025-03-01, uncapped Du
// = 2027-03-01; L = 2y@b − 1d = 2026-02-28 and F = today ≤ L → Du = O =
// 02-28 with DUE_CAPPED_BY_MAX_AGE{2026-02-28}; Du ∈ (T30, T6m] → 🟡 {1,
// 2025-03-01, 2026-02-28, 2026-02-28}.
//   - notFinished at 2026-03-01, read as today 2025-10-01: 02-28 is not
//     before 10-01 → 🟡 unchanged, not pending; {q, unknown, createdAt
//     2026-03-01} → 🟡 unchanged.
//   - Mirror: notFinished at 2026-02-28, and unknown with createdAt
//     2026-02-28 → 🟡 unchanged, not pending.
//
// A later run's cap: TestLaterRunCap's snapshot and input (birth 2024-05-15,
// r1 2025-11-20, today 2025-12-01): today's run is 🟡 with the uncapped Du
// 2026-01-15; the run at B is capped at 01-14; merged 🟡 {2, 2025-12-18,
// 2026-01-14, 2026-01-14}, [DUE_CAPPED_BY_MAX_AGE{2026-01-14}].
//   - notFinished at 2026-01-15 (merged capped 01-14 < 01-15 ≤ today's
//     uncapped 01-15), read as today 2025-12-01: neither 01-14 nor 01-15 is
//     before 12-01 → 🟡 unchanged, not pending.
//   - Mirror: notFinished at 2026-01-14 → 🟡 unchanged, not pending.
func TestHistoryLayersCappedDue(t *testing.T) {
	t.Parallel()
	t.Run("no later runs", func(t *testing.T) {
		t.Parallel()
		e := newEngine(t, oneDiseaseSnapshot(nil,
			qSeries(t, "c", "", "", "P2Y", []ruleset.DoseRule{rule(t, "P1Y", "", "", ruleset.FromBirth, "P3Y")})))
		used, lastDay := []string{"c"}, capped("2026-02-28")
		in := engine.Input{Today: mustDate(t, "2025-10-01"), Profile: engine.Profile{Birth: dayDate("2024-03-01")}, Doses: []engine.DoseRecord{}}
		shown := upcoming(t, used, false, nextDose(t, 1, "2025-03-01", "2026-02-28", "2026-02-28"), lastDay)
		unknownDecl := func(createdAt string) engine.Input {
			d := in
			d.Declarations = []engine.Declaration{declaration(t, "q", engine.DeclaredUnknown, createdAt, "")}
			return d
		}

		out := historyOutput(t, e, in)
		checkAssessment(t, pick(t, out, "q"), shown)
		out = historyOutput(t, e, withStatus(t, in, engine.HistoryNotFinished, "2026-03-01"))
		checkAssessment(t, pick(t, out, "q"), shown)
		checkPending(t, out)
		out = historyOutput(t, e, unknownDecl("2026-03-01"))
		checkAssessment(t, pick(t, out, "q"), shown)

		out = historyOutput(t, e, withStatus(t, in, engine.HistoryNotFinished, "2026-02-28"))
		checkAssessment(t, pick(t, out, "q"), shown)
		checkPending(t, out)
		out = historyOutput(t, e, unknownDecl("2026-02-28"))
		checkAssessment(t, pick(t, out, "q"), shown)
	})
	t.Run("later run", func(t *testing.T) {
		t.Parallel()
		e := newEngine(t, oneDiseaseSnapshot(nil,
			ws(t, prevTwo(t, "c-2025", "P4W", "P8W", "P2Y"), "", "2026-01-01", "", ""),
			ws(t, prevTwo(t, "c-2026", "P4W", "P8W", "P20M"), "2026-01-01", "", "", ""),
		))
		used, lastDay := []string{"c-2025"}, capped("2026-01-14")
		in := engine.Input{Today: mustDate(t, "2025-12-01"), Profile: engine.Profile{Birth: dayDate("2024-05-15")},
			Doses: []engine.DoseRecord{qDose("r1", "2025-11-20")}}

		shown := upcoming(t, used, false, nextDose(t, 2, "2025-12-18", "2026-01-14", "2026-01-14"), lastDay)

		out := historyOutput(t, e, withStatus(t, in, engine.HistoryNotFinished, "2026-01-15"))
		checkAssessment(t, pick(t, out, "q"), shown)
		checkPending(t, out)

		out = historyOutput(t, e, withStatus(t, in, engine.HistoryNotFinished, "2026-01-14"))
		checkAssessment(t, pick(t, out, "q"), shown)
		checkPending(t, out)
	})
}

// TestSeriesSuspensionScope (In scope 6 Default): a series suspension
// covers only results whose seriesUsed names the series. b0 with a
// rota-primary series suspension: rota is outOfAge with no dose given, so
// no seriesUsed → [OUT_OF_AGE] unchanged.
func TestSeriesSuspensionScope(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-history")
	in := b0(t)
	in.Suspensions = []engine.Suspension{{Kind: engine.SuspendSeries, ID: "rota-primary"}}
	checkAssessment(t, pick(t, historyOutput(t, e, in), "rota"),
		engine.Assessment{Disease: "rota", Block: engine.BlockOutOfAge, Reasons: []engine.Reason{outOfAge}})
}

// TestOptionTwoMixedStages (In scope 7): with no dose record, a candidate
// list counts as childhood when any member is. As TestOptionTwoAdultStage
// with two series of that one-dose rule, in two product groups so both
// stay candidates: late-adult (generic, stage adult), then late-child
// (product pl, stage childhood). Both give E = Du = 2024-01-01, O =
// 2024-01-08 → 🔴 with SAFEST_SERIES; Du < 2026-01-01 and late-child is
// childhood-stage → ⚪ [SAFEST_SERIES{…}, FORGOT_CHILDHOOD], no variant.
func TestOptionTwoMixedStages(t *testing.T) {
	t.Parallel()
	dose := []ruleset.DoseRule{rule(t, "P9Y", "", "", ruleset.FromBirth, "P9Y")}
	s := &ruleset.Snapshot{Version: "in-test", Illustrative: true, Diseases: []ruleset.Disease{{ID: "late", Name: "Late"}},
		Products: []ruleset.Product{{ID: "pl", Name: "pl", Diseases: []string{"late"}}},
		Series: []ruleset.Series{
			{ID: "late-adult", Disease: "late", Stage: ruleset.Adult, Plans: []ruleset.Plan{{ID: "main", Doses: dose}}},
			{ID: "late-child", Disease: "late", Stage: ruleset.Childhood, Product: new("pl"), Plans: []ruleset.Plan{{ID: "main", Doses: dose}}},
		}}
	e := newEngine(t, s)
	in := withStatus(t, engine.Input{Today: mustDate(t, "2026-01-01"), Profile: engine.Profile{Birth: dayDate("2015-01-01")},
		Doses: []engine.DoseRecord{}}, engine.HistoryForgotChildhood, "2026-01-01")
	checkAssessment(t, pick(t, historyOutput(t, e, in), "late"),
		unknownAt("late", []string{"late-adult", "late-child"}, false, safest("", "late-adult", "pl", "late-child"), forgot))
}

// TestFutureDayReadAsToday (#62, Q133 (a)): a historyStatusAt, a
// declaration createdAt or a pregnancy setAt after today is read as today.
// The true day is at most today, so this masks at least as much as the
// true day would (P1). Each row's output equals the output of the same
// input with the member set to today, and shows the hand-derived fact that
// reading the future day as given would lose (golden README, #62 goldens).
// The "setAt after dueDate" row is pregnant with dueDate before setAt, both
// after today: setAt is then read as today ≤ dueDate, with no special
// handling.
//
// The "today − 1" rows pin the day read at exactly today, not earlier: a
// milestone or a live dose falls on the one day that only today's reading
// covers, so reading the member as yesterday, which masks less, would
// change the output.
//   - historyStatusAt and createdAt: the two history goldens with birth
//     2025-12-19 (day), today 2026-02-20. pertussis dose 1: E = birth + 6w
//     = 2026-01-30, Du = birth + 2m = 2026-02-19 = today − 1. Read as today,
//     Du < 02-20 → ⚪ [NOT_ENTERED] (pending), and ⚪ [DECLARED_UNKNOWN] for
//     the unknown declaration; read as 02-19, Du is not before it → 🟠.
//   - setAt: the pregnancy golden with m1 given today, 2026-06-01. Read as
//     today, the window [2026-03-01, 2026-06-01] holds m1 →
//     LIVE_VACCINE_BEFORE_PREGNANCY; read as 05-31, the window ends before
//     m1 and the note is lost.
func TestFutureDayReadAsToday(t *testing.T) {
	t.Parallel()
	hist, preg := loadEngine(t, "illustrative-history"), loadEngine(t, "illustrative-pregnancy")
	golden := func(name string) func() engine.Input {
		return func() engine.Input { return goldenInput(t, name) }
	}
	dueBeforeSet := func() engine.Input {
		in := goldenInput(t, "pregnant-future-set-at-read-as-today")
		in.Profile.Pregnancy.DueDate = mustDate(t, "2026-08-01")
		return in
	}
	statusAt := func(in *engine.Input) *engine.Date { return &in.Profile.HistoryStatusAt }
	createdAt := func(i int) func(in *engine.Input) *engine.Date {
		return func(in *engine.Input) *engine.Date { return &in.Declarations[i].CreatedAt }
	}
	dueYesterday := func(name string) func() engine.Input {
		return func() engine.Input {
			in := goldenInput(t, name)
			in.Profile.Birth = dayDate("2025-12-19")
			return in
		}
	}
	liveToday := func() engine.Input {
		in := goldenInput(t, "pregnant-future-set-at-read-as-today")
		in.Doses[0].Date = dayDate("2026-06-01")
		return in
	}
	setAt := func(in *engine.Input) *engine.Date { return &in.Profile.Pregnancy.SetAt }
	due := func(a engine.Assessment) bool { return a.Bucket == engine.BucketDue }
	masked := func(code engine.ReasonCode) func(engine.Assessment) bool {
		return func(a engine.Assessment) bool {
			return a.Bucket == engine.BucketUnknown && len(a.Reasons) > 0 && a.Reasons[len(a.Reasons)-1].Code == code
		}
	}
	liveBefore := func(a engine.Assessment) bool {
		return slices.ContainsFunc(a.Reasons, func(r engine.Reason) bool { return r.Code == engine.ReasonLiveVaccineBeforePregnancy })
	}
	for _, c := range []struct {
		name    string
		e       *engine.Engine
		input   func() engine.Input
		members []func(*engine.Input) *engine.Date
		disease string
		fact    string
		holds   func(engine.Assessment) bool
	}{
		{"historyStatusAt", hist, golden("not-entered-future-status-day-read-as-today"),
			[]func(*engine.Input) *engine.Date{statusAt}, "pertussis", "🟠, not masked by NOT_ENTERED", due},
		{"createdAt", hist, golden("declared-unknown-future-created-at-read-as-today"),
			[]func(*engine.Input) *engine.Date{createdAt(0), createdAt(1)}, "pertussis", "🟠, not masked by DECLARED_UNKNOWN", due},
		{"setAt", preg, golden("pregnant-future-set-at-read-as-today"),
			[]func(*engine.Input) *engine.Date{setAt}, "measles", "LIVE_VACCINE_BEFORE_PREGNANCY", liveBefore},
		{"setAt after dueDate", preg, dueBeforeSet,
			[]func(*engine.Input) *engine.Date{setAt}, "measles", "LIVE_VACCINE_BEFORE_PREGNANCY", liveBefore},
		{"historyStatusAt, due today − 1", hist, dueYesterday("not-entered-future-status-day-read-as-today"),
			[]func(*engine.Input) *engine.Date{statusAt}, "pertussis", "⚪ NOT_ENTERED", masked(engine.ReasonNotEntered)},
		{"createdAt, due today − 1", hist, dueYesterday("declared-unknown-future-created-at-read-as-today"),
			[]func(*engine.Input) *engine.Date{createdAt(0), createdAt(1)}, "pertussis", "⚪ DECLARED_UNKNOWN", masked(engine.ReasonDeclaredUnknown)},
		{"setAt, live dose today", preg, liveToday,
			[]func(*engine.Input) *engine.Date{setAt}, "measles", "LIVE_VACCINE_BEFORE_PREGNANCY", liveBefore},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			in, asToday := c.input(), c.input()
			for _, m := range c.members {
				if !m(&in).After(in.Today) {
					t.Fatalf("the member is %v, want a day after today %v", *m(&in), in.Today)
				}
				*m(&asToday) = asToday.Today
			}
			if got := c.e.Validate(in); got != nil {
				t.Errorf("Validate = %v, want no problem", got)
			}
			got, want := historyOutput(t, c.e, in), historyOutput(t, c.e, asToday)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("output\n  %+v\nwant the output with the member read as today\n  %+v", got, want)
			}
			if a := pick(t, got, c.disease); !c.holds(a) {
				t.Errorf("%s: want %s, got %+v", c.disease, c.fact, a)
			}
		})
	}
}

// TestValidateHistoryInputs (In scope 2): each row is b0 with one fault and
// Validate reports exactly that problem, as an input error; an unknown
// suspension id is never a problem.
func TestValidateHistoryInputs(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-history")
	status := func(s engine.HistoryStatus) func(*engine.Input) {
		return func(in *engine.Input) { in.Profile.HistoryStatus = &s }
	}
	declare := func(ds ...engine.Declaration) func(*engine.Input) {
		return func(in *engine.Input) { in.Declarations = ds }
	}
	problem := func(code engine.ProblemCode, path string, p engine.ProblemParams) []engine.Problem {
		return []engine.Problem{{Code: code, Path: path, Params: p, Scope: engine.ScopeInput}}
	}
	decl := func(disease string, kind engine.DeclarationKind, createdAt, until string) engine.Declaration {
		d := engine.Declaration{Disease: disease, Kind: kind}
		if createdAt != "" {
			d.CreatedAt = mustDate(t, createdAt)
		}
		if until != "" {
			d.Until = mustDate(t, until)
		}
		return d
	}
	cases := []struct {
		name   string
		mutate []func(*engine.Input)
		want   []engine.Problem
	}{
		{"status not in the enum", []func(*engine.Input){status("later")},
			problem(engine.InvalidValue, "/profile/historyStatus", engine.ProblemParams{Value: "later"})},
		{"empty status", []func(*engine.Input){status("")},
			problem(engine.InvalidValue, "/profile/historyStatus", engine.ProblemParams{})},
		{"notFinished without its day", []func(*engine.Input){status(engine.HistoryNotFinished)},
			problem(engine.Required, "/profile/historyStatusAt", engine.ProblemParams{})},
		{"forgotChildhood without its day", []func(*engine.Input){status(engine.HistoryForgotChildhood)},
			problem(engine.Required, "/profile/historyStatusAt", engine.ProblemParams{})},
		{"notVaccinated without a day", []func(*engine.Input){status(engine.HistoryNotVaccinated)}, nil},
		{"finished without a day", []func(*engine.Input){status(engine.HistoryFinished)}, nil},
		{"status day out of range", []func(*engine.Input){status(engine.HistoryNotFinished),
			func(in *engine.Input) { in.Profile.HistoryStatusAt = mustDate(t, "1899-12-31") }},
			problem(engine.OutOfRange, "/profile/historyStatusAt", engine.ProblemParams{})},
		// A well-formed disease ID the snapshot lacks is ignored, as an
		// unknown suspension ID is (#62, Q133 (a), F11.5); one that is not
		// an ID is still UNKNOWN_DISEASE (the schema's Id pattern).
		{"declaration of a disease the snapshot lacks", []func(*engine.Input){declare(decl("nope", engine.DeclaredDeclined, "2026-07-01", ""))}, nil},
		// An ignored declaration still has its other members checked (#62
		// A1 Default): one per disease, createdAt, until with postponedUntil.
		{"second declaration of a disease the snapshot lacks", []func(*engine.Input){declare(decl("nope", engine.DeclaredDeclined, "2026-07-01", ""),
			decl("nope", engine.DeclaredUnknown, "2026-07-01", ""))},
			problem(engine.DuplicateValue, "/declarations/1/disease", engine.ProblemParams{Disease: "nope"})},
		{"ignored declaration without createdAt", []func(*engine.Input){declare(decl("nope", engine.DeclaredDeclined, "", ""))},
			problem(engine.Required, "/declarations/0/createdAt", engine.ProblemParams{})},
		{"ignored declaration with createdAt out of range", []func(*engine.Input){declare(decl("nope", engine.DeclaredDeclined, "2200-01-01", ""))},
			problem(engine.OutOfRange, "/declarations/0/createdAt", engine.ProblemParams{})},
		{"ignored postponedUntil without until", []func(*engine.Input){declare(decl("nope", engine.DeclaredPostponedUntil, "2026-07-01", ""))},
			problem(engine.Required, "/declarations/0/until", engine.ProblemParams{})},
		{"ignored declaration with until out of range", []func(*engine.Input){declare(decl("nope", engine.DeclaredPostponedUntil, "2026-07-01", "1899-12-31"))},
			problem(engine.OutOfRange, "/declarations/0/until", engine.ProblemParams{})},
		{"ignored declaration kind not in the enum", []func(*engine.Input){declare(decl("nope", "maybe", "2026-07-01", ""))},
			problem(engine.InvalidValue, "/declarations/0/kind", engine.ProblemParams{Value: "maybe"})},
		{"declaration of a malformed disease ID", []func(*engine.Input){declare(decl("Nope", engine.DeclaredDeclined, "2026-07-01", ""))},
			problem(engine.UnknownDisease, "/declarations/0/disease", engine.ProblemParams{Disease: "Nope"})},
		// A day after today is read as today, never an input error (#62).
		{"historyStatusAt after today", []func(*engine.Input){status(engine.HistoryNotFinished),
			func(in *engine.Input) { in.Profile.HistoryStatusAt = in.Today.AddDays(30) }}, nil},
		{"createdAt after today", []func(*engine.Input){declare(decl("pertussis", engine.DeclaredDeclined, "2026-07-31", ""))}, nil},
		{"declaration kind not in the enum", []func(*engine.Input){declare(decl("pertussis", "maybe", "2026-07-01", ""))},
			problem(engine.InvalidValue, "/declarations/0/kind", engine.ProblemParams{Value: "maybe"})},
		{"postponedUntil without until", []func(*engine.Input){declare(decl("pertussis", engine.DeclaredPostponedUntil, "2026-07-01", ""))},
			problem(engine.Required, "/declarations/0/until", engine.ProblemParams{})},
		{"second declaration of a disease", []func(*engine.Input){declare(decl("pertussis", engine.DeclaredDeclined, "2026-07-01", ""),
			decl("pertussis", engine.DeclaredImmune, "2026-07-01", ""))},
			problem(engine.DuplicateValue, "/declarations/1/disease", engine.ProblemParams{Disease: "pertussis"})},
		{"declaration without createdAt", []func(*engine.Input){declare(decl("pertussis", engine.DeclaredDeclined, "", ""))},
			problem(engine.Required, "/declarations/0/createdAt", engine.ProblemParams{})},
		{"createdAt out of range", []func(*engine.Input){declare(decl("pertussis", engine.DeclaredDeclined, "2200-01-01", ""))},
			problem(engine.OutOfRange, "/declarations/0/createdAt", engine.ProblemParams{})},
		{"until out of range", []func(*engine.Input){declare(decl("pertussis", engine.DeclaredPostponedUntil, "2026-07-01", "1899-12-31"))},
			problem(engine.OutOfRange, "/declarations/0/until", engine.ProblemParams{})},
		{"suspension kind not in the enum", []func(*engine.Input){func(in *engine.Input) {
			in.Suspensions = []engine.Suspension{{Kind: "product", ID: "pertussis"}}
		}}, problem(engine.InvalidValue, "/suspensions/0/kind", engine.ProblemParams{Value: "product"})},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			in := b0(t)
			for _, m := range c.mutate {
				m(&in)
			}
			if got := e.Validate(in); !reflect.DeepEqual(got, c.want) {
				t.Errorf("Validate =\n  %v\nwant\n  %v", got, c.want)
			}
			_, err := e.Evaluate(in)
			var ie *engine.InputError
			if isErr := errors.As(err, &ie); isErr != (c.want != nil) {
				t.Errorf("Evaluate error %v, want an *InputError: %v", err, c.want != nil)
			}
		})
	}
	// Suspension IDs are never checked (In scope 2 Default, F11.5): an ID
	// the snapshot does not have matches nothing.
	t.Run("unknown suspension ids", func(t *testing.T) {
		t.Parallel()
		in := b0(t)
		in.Suspensions = []engine.Suspension{{Kind: engine.SuspendSeries, ID: "no-such-series"}, {Kind: engine.SuspendDisease, ID: "no-such-disease"}}
		if got := e.Validate(in); got != nil {
			t.Errorf("Validate = %v, want no problem", got)
		}
		if got, want := historyOutput(t, e, in), historyOutput(t, e, b0(t)); !reflect.DeepEqual(got, want) {
			t.Errorf("output\n  %+v\nwant b0's\n  %+v", got, want)
		}
	})
}
