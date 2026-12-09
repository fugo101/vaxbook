package engine_test

import (
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/fugo101/vaxbook/engine"
	"github.com/fugo101/vaxbook/ruleset"
	"github.com/fugo101/vaxbook/ruleset/contractjson"
)

// Engine tests of the pregnancy part of the engine outside the goldens
// (issue #18, S7; SAD §5.3 step 10 layers 1, 3 and 4 and the pregnancy
// block after layer 8). The fixture is illustrative-pregnancy, or an
// in-test variant of it; the derivation notation is the golden README's
// "S7 derivations". Birth 1996-03-10 (day) and today 2026-06-01 throughout.
// Several tests start from a golden's input:
//   - g1: f13-pregnant-live-vaccine-deferred (no record; pregnant, dueDate
//     2026-11-20, setAt 2026-04-15);
//   - g2: pregnant-live-dose-before-flag-on-track (m1 mmr [measles]
//     2026-03-01; pregnant, dueDate 2027-01-20, setAt 2026-05-15, so the
//     look-back window is [2026-02-15, 2026-05-15]);
//   - g3: pregnancy-postpartum-note (no record; dueDate 2026-05-10, so
//     postpartum at today);
//   - g4: planning-pre-pregnancy-note (no record; planning).
//
// With no record, main gives each scheduled disease 🔴 {1, 2014-03-10,
// 2014-03-10, 2014-03-17} with its one series and products, and rsv
// infoOnly. Every assessment also passes checkAssessmentShape
// (historyOutput). Each test's doc names the logic it pins: removing that
// logic makes it fail, except where the doc says the test guards against
// over-applying a rule.

const (
	g1Name = "f13-pregnant-live-vaccine-deferred"
	g2Name = "pregnant-live-dose-before-flag-on-track"
	g3Name = "pregnancy-postpartum-note"
	g4Name = "planning-pre-pregnancy-note"
)

var (
	measlesUsed   = []string{"measles-adult"}
	jeUsed        = []string{"je-adult"}
	pertUsed      = []string{"pertussis-adult"}
	inPregnancyR  = engine.Reason{Code: engine.ReasonInPregnancy}
	liveBefore    = engine.Reason{Code: engine.ReasonLiveVaccineBeforePregnancy}
	prePregnancyR = engine.Reason{Code: engine.ReasonPrePregnancy}
	postpartum    = engine.Reason{Code: engine.ReasonPostpartumAskDoctor}
	onTrack       = engine.Reason{Code: engine.ReasonOnTrack}
)

// goldenOutput decodes the expected output of the golden file name.
func goldenOutput(t testing.TB, name string) engine.Output {
	t.Helper()
	g := readGolden(t, filepath.Join("testdata", "golden", name+".json"))
	var out engine.Output
	if err := contractjson.Unmarshal(g.Output, &out); err != nil {
		t.Fatalf("decode %s output: %v", name, err)
	}
	return out
}

// checkOutput compares the assessments and historyIncompletePending of got
// with want, one assessment at a time.
func checkOutput(t *testing.T, got, want engine.Output) {
	t.Helper()
	if len(got.Assessments) != len(want.Assessments) {
		t.Fatalf("%d assessments, want %d:\n  %+v\nwant\n  %+v", len(got.Assessments), len(want.Assessments), got.Assessments, want.Assessments)
	}
	for i := range want.Assessments {
		checkAssessment(t, got.Assessments[i], want.Assessments[i])
	}
	checkPending(t, got, want.HistoryIncompletePending...)
}

// noLiveListed fails when an assessment of out lists a product that s marks
// live (Acceptance criterion 6). Call it only on a profile pregnant at
// today.
func noLiveListed(t *testing.T, s *ruleset.Snapshot, out engine.Output) {
	t.Helper()
	for _, a := range out.Assessments {
		for _, id := range a.Products {
			if slices.ContainsFunc(s.Products, func(p ruleset.Product) bool { return p.ID == id && p.Live }) {
				t.Errorf("%s lists the live product %s while the profile is pregnant: %+v", a.Disease, id, a)
			}
		}
	}
}

// overdueNoDose is main's 🔴 dose 1 of a disease with no record.
func overdueNoDose(t testing.TB, disease string, used, products []string, reasons ...engine.Reason) engine.Assessment {
	t.Helper()
	a := at(t, disease, engine.BucketOverdue, nextDose(t, 1, "2014-03-10", "2014-03-10", "2014-03-17"), used, false, reasons...)
	a.Products = products
	return a
}

// mainNoDose is main's output with no record (the shared results).
func mainNoDose(t testing.TB) engine.Output {
	t.Helper()
	return engine.Output{Assessments: []engine.Assessment{
		overdueNoDose(t, "measles", measlesUsed, []string{"mmr"}),
		overdueNoDose(t, "je", jeUsed, []string{"je-inactivated", "je-live"}),
		overdueNoDose(t, "pertussis", pertUsed, []string{"tdap"}),
		{Disease: "rsv", Block: engine.BlockInfoOnly, Reasons: []engine.Reason{infoOnly}},
	}}
}

func pregnancyBlock(disease string, b engine.Block, used []string, est bool, reasons ...engine.Reason) engine.Assessment {
	return engine.Assessment{Disease: disease, Block: b, SeriesUsed: used, Estimated: est, Reasons: reasons}
}

// withMeasles returns in with its doses replaced by one measles record m1.
func withMeasles(in engine.Input, date engine.RecalledDate, product string) engine.Input {
	in.Doses = []engine.DoseRecord{doseOf("measles", "m1", date, product)}
	return in
}

// TestNoLiveProductWhilePregnant (Acceptance criterion 6): goldens 1 and 2
// are pregnant at today and list no live product. Pins the live-product
// removal after layer 8 (In scope 7).
func TestNoLiveProductWhilePregnant(t *testing.T) {
	t.Parallel()
	s := loadSnapshot(t, "illustrative-pregnancy")
	e := loadEngine(t, "illustrative-pregnancy")
	for _, name := range []string{g1Name, g2Name} {
		noLiveListed(t, s, historyOutput(t, e, goldenInput(t, name)))
	}
}

// TestPregnancyBoundaries (In scope 4) on g1's input: pregnant iff today ≤
// dueDate; postpartum iff dueDate < today ≤ dueDate + 3 months; otherwise
// nothing of S7 applies. setAt is read only with records, so g3's output
// stands for every postpartum row. Pins the pregnancy state at today.
func TestPregnancyBoundaries(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-pregnancy")
	for _, c := range []struct {
		dueDate string
		want    engine.Output
	}{
		{"2026-06-01", goldenOutput(t, g1Name)}, // today = dueDate: still pregnant
		{"2026-05-31", goldenOutput(t, g3Name)}, // the day after dueDate: postpartum
		{"2026-03-01", goldenOutput(t, g3Name)}, // today = dueDate + 3m: still postpartum
		{"2026-02-28", mainNoDose(t)},           // dueDate + 3m = 05-28 < today: none
	} {
		t.Run(c.dueDate, func(t *testing.T) {
			t.Parallel()
			in := goldenInput(t, g1Name)
			in.Profile.Pregnancy.DueDate = mustDate(t, c.dueDate)
			checkOutput(t, historyOutput(t, e, in), c.want)
		})
	}
}

// TestLayersOverLayerFour (In scope 5) on g1's input: layers 3 and 2 win
// over layer 4 and append their code after IN_PREGNANCY, seriesUsed kept;
// pregnancyInfoOnly is layer 1 infoOnly when not pregnant (g4). Pins
// IN_PREGNANCY's place before SUSPENDED and the declarations, the decision
// order of topLayers, and pregnancyInfoOnly's layer 1 off pregnancy.
func TestLayersOverLayerFour(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-pregnancy")

	in := goldenInput(t, g1Name)
	in.Declarations = []engine.Declaration{declaration(t, "pertussis", engine.DeclaredDeclined, "2026-05-01", "")}
	checkAssessment(t, pick(t, historyOutput(t, e, in), "pertussis"), acknowledgedAt("pertussis", pertUsed, false, inPregnancyR, declined))

	in = goldenInput(t, g1Name)
	in.Suspensions = []engine.Suspension{{Kind: engine.SuspendDisease, ID: "pertussis"}}
	checkAssessment(t, pick(t, historyOutput(t, e, in), "pertussis"), unknownAt("pertussis", pertUsed, false, inPregnancyR, suspended))

	in = goldenInput(t, g1Name)
	in.Suspensions = []engine.Suspension{{Kind: engine.SuspendDisease, ID: "rsv"}}
	checkAssessment(t, pick(t, historyOutput(t, e, in), "rsv"), unknownAt("rsv", nil, false, inPregnancyR, suspended))

	checkAssessment(t, pick(t, historyOutput(t, e, goldenInput(t, g4Name)), "rsv"),
		engine.Assessment{Disease: "rsv", Block: engine.BlockInfoOnly, Reasons: []engine.Reason{infoOnly}})
}

// TestLayerFourOverLayerFive (In scope 5): with pertussis-adult's
// maxAgeStart 20y, a person of 30 with no dose is past the start limit, so
// main gives outOfAge [OUT_OF_AGE] with no seriesUsed; pregnant, layer 4
// wins and keeps OUT_OF_AGE as a masked reason before IN_PREGNANCY. Pins
// layer 4 on the outOfAge path of topLayers.
func TestLayerFourOverLayerFive(t *testing.T) {
	t.Parallel()
	e := ruleVariant(t, "illustrative-pregnancy", func(s *ruleset.Snapshot) {
		i := slices.IndexFunc(s.Series, func(sr ruleset.Series) bool { return sr.ID == "pertussis-adult" })
		s.Series[i].MaxAgeStart = &ruleset.Span{N: 20, Unit: ruleset.Years}
	})
	in := goldenInput(t, g1Name)
	in.Profile.Pregnancy = nil
	checkAssessment(t, pick(t, historyOutput(t, e, in), "pertussis"),
		pregnancyBlock("pertussis", engine.BlockOutOfAge, nil, false, outOfAge))

	checkAssessment(t, pick(t, historyOutput(t, e, goldenInput(t, g1Name)), "pertussis"),
		pregnancyBlock("pertussis", engine.BlockInPregnancy, nil, false, outOfAge, inPregnancyR))
}

// TestPregnancyNothingListed (Acceptance criterion 7, the S3a note): with
// mmr retired, main's measles 🔴 lists no product; pregnant, it is not a
// live item, so it stays the same 🔴 with no PREGNANCY_DEFERRED. It guards
// against deferring an item whose products were already empty (it passes
// with no S7 logic; a deferral that ignores the non-empty condition fails
// it).
func TestPregnancyNothingListed(t *testing.T) {
	t.Parallel()
	e := ruleVariant(t, "illustrative-pregnancy", func(s *ruleset.Snapshot) {
		i := slices.IndexFunc(s.Products, func(p ruleset.Product) bool { return p.ID == "mmr" })
		s.Products[i].Retired = true
	})
	want := overdueNoDose(t, "measles", measlesUsed, nil)
	in := goldenInput(t, g1Name)
	in.Profile.Pregnancy = nil
	checkAssessment(t, pick(t, historyOutput(t, e, in), "measles"), want)
	checkAssessment(t, pick(t, historyOutput(t, e, goldenInput(t, g1Name)), "measles"), want)
}

// TestPregnancyDeferredBuckets (Acceptance criterion 7) on g2's input
// with m1 mmr outside the look-back window, so no
// LIVE_VACCINE_BEFORE_PREGNANCY. Dose 2 is {2, m1 + 4w, m1 + 10m, due +
// 7d}; with no flag main gives:
//   - m1 2025-08-01: {2, 2025-08-29, 2026-06-01, 2026-06-08}; today ≥
//     earliest and due ≤ today + 30d → 🟠;
//   - m1 2026-01-01: {2, 2026-01-29, 2026-11-01, 2026-11-08}; due ≤ today +
//     6m = 2026-12-01 → 🟡.
//
// Pregnant, both are live items ([mmr]), so each becomes pregnancyDeferred
// [PREGNANCY_DEFERRED] with no next dose and no products. Pins the 🟠 and
// 🟡 arms of the deferral (golden 1 pins 🔴).
func TestPregnancyDeferredBuckets(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-pregnancy")
	for _, c := range []struct {
		m1     string
		bucket engine.Bucket
		nd     *engine.NextDose
	}{
		{"2025-08-01", engine.BucketDue, nextDose(t, 2, "2025-08-29", "2026-06-01", "2026-06-08")},
		{"2026-01-01", engine.BucketUpcoming, nextDose(t, 2, "2026-01-29", "2026-11-01", "2026-11-08")},
	} {
		t.Run(string(c.bucket), func(t *testing.T) {
			t.Parallel()
			in := withMeasles(goldenInput(t, g2Name), dayDate(c.m1), "mmr")
			pregnant := in
			in.Profile.Pregnancy = nil
			main := at(t, "measles", c.bucket, c.nd, measlesUsed, false)
			main.Products = []string{"mmr"}
			checkAssessment(t, pick(t, historyOutput(t, e, in), "measles"), main)
			checkAssessment(t, pick(t, historyOutput(t, e, pregnant), "measles"),
				pregnancyBlock("measles", engine.BlockPregnancyDeferred, measlesUsed, false, engine.Reason{Code: engine.ReasonPregnancyDeferred}))
		})
	}
}

// TestPostpartumNoteConditions ("Note conditions", In scope 7) on g2's
// input: the note needs month(due) ≤ month(dueDate) and a live item.
//   - dueDate 2026-12-31: month 2027-01 > 2026-12 → no note; the live
//     product is still removed (products omitted).
//   - a variant with a non-live measles-inactivated: main lists [mmr,
//     measles-inactivated], mixed, so not a live item: only mmr is removed
//     and no note.
//   - g1's input with birth 2008-12-15 (day): measles dose 1 at 18y is
//     {1, 2026-12-15, 2026-12-15, 2026-12-22}, due > today + 6m =
//     2026-12-01 and no dose counted, so notYetScheduled with [mmr]. With
//     dueDate 2027-01-20, month 2026-12 ≤ 2027-01 → POSTPARTUM_ASK_DOCTOR,
//     mmr removed, still notYetScheduled (not deferred); with g1's dueDate
//     2026-11-20, 2026-12 > 2026-11 → no note.
//
// Pins the month comparison, the live item test, the removal of only the
// live products, and the note on a notYetScheduled live item.
func TestPostpartumNoteConditions(t *testing.T) {
	t.Parallel()
	nd := nextDose(t, 2, "2026-03-29", "2027-01-01", "2027-01-08")

	s := loadSnapshot(t, "illustrative-pregnancy")
	e := loadEngine(t, "illustrative-pregnancy")
	in := goldenInput(t, g2Name)
	in.Profile.Pregnancy.DueDate = mustDate(t, "2026-12-31")
	out := historyOutput(t, e, in)
	noLiveListed(t, s, out)
	checkAssessment(t, pick(t, out, "measles"), at(t, "measles", engine.BucketComplete, nd, measlesUsed, false, onTrack, liveBefore))

	mixed := loadSnapshot(t, "illustrative-pregnancy")
	mixed.Products = append(mixed.Products, ruleset.Product{ID: "measles-inactivated", Name: "Vắc xin sởi bất hoạt minh hoạ", Diseases: []string{"measles"}})
	e = ruleVariant(t, "illustrative-pregnancy", func(s *ruleset.Snapshot) { s.Products = mixed.Products })
	out = historyOutput(t, e, goldenInput(t, g2Name))
	noLiveListed(t, mixed, out)
	want := at(t, "measles", engine.BucketComplete, nd, measlesUsed, false, onTrack, liveBefore)
	want.Products = []string{"measles-inactivated"}
	checkAssessment(t, pick(t, out, "measles"), want)

	e = loadEngine(t, "illustrative-pregnancy")
	notYet := func(reasons ...engine.Reason) engine.Assessment {
		return engine.Assessment{Disease: "measles", Block: engine.BlockNotYetScheduled,
			NextDose: nextDose(t, 1, "2026-12-15", "2026-12-15", "2026-12-22"), SeriesUsed: measlesUsed, Reasons: reasons}
	}
	in = goldenInput(t, g1Name)
	in.Profile.Birth = dayDate("2008-12-15")
	in.Profile.Pregnancy.DueDate = mustDate(t, "2027-01-20")
	checkAssessment(t, pick(t, historyOutput(t, e, in), "measles"), notYet(postpartum))
	in.Profile.Pregnancy.DueDate = mustDate(t, "2026-11-20")
	checkAssessment(t, pick(t, historyOutput(t, e, in), "measles"), notYet())
}

// TestLiveDoseWindow (In scope 6) on g2's input, window [2026-02-15,
// 2026-05-15]: LIVE_VACCINE_BEFORE_PREGNANCY iff pregnant and some record
// of the disease is possibly live and possibly in the window. Each row
// gives the full measles result (main's dates; the S7 parts by In scope 6
// and 7). Pins the window bounds, the overlap of an imprecise or level-4
// date, a record with no product or a freeProduct read as possibly live,
// a retired live product read as live, a record with a step-1 problem
// (INVALID_DATE: ⚪ with no seriesUsed) never matching, the record's own
// live flag, and the pregnant condition. A disease suspension of measles
// gives ⚪ with the walk's ON_TRACK, then the note, then SUSPENDED
// (Acceptance criterion 8): pins the note's place before the layer 1–4
// codes. With mmr retired, the record still counts but layer 8 lists no
// product, so there is no live item and no POSTPARTUM_ASK_DOCTOR.
func TestLiveDoseWindow(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-pregnancy")
	complete := func(est bool, earliest, due, overdue string, reasons ...engine.Reason) engine.Assessment {
		return at(t, "measles", engine.BucketComplete, nextDose(t, 2, earliest, due, overdue), measlesUsed, est, reasons...)
	}
	free := goldenInput(t, g2Name)
	freeName := "Vắc xin sởi ngoài danh mục"
	free.Doses[0].Product, free.Doses[0].FreeProduct = nil, &freeName
	planning := goldenInput(t, g2Name)
	planning.Profile.Pregnancy.Status = engine.PregnancyPlanning
	planningWant := complete(false, "2026-03-29", "2027-01-01", "2027-01-08", onTrack, prePregnancyR)
	planningWant.Products = []string{"mmr"}
	suspendMeasles := goldenInput(t, g2Name)
	suspendMeasles.Suspensions = []engine.Suspension{{Kind: engine.SuspendDisease, ID: "measles"}}
	for _, c := range []struct {
		name string
		in   engine.Input
		want engine.Assessment
	}{
		{"window start", withMeasles(goldenInput(t, g2Name), dayDate("2026-02-15"), "mmr"),
			complete(false, "2026-03-15", "2026-12-15", "2026-12-22", onTrack, liveBefore, postpartum)},
		{"day before the window", withMeasles(goldenInput(t, g2Name), dayDate("2026-02-14"), "mmr"),
			complete(false, "2026-03-14", "2026-12-14", "2026-12-21", onTrack, postpartum)},
		{"day after setAt", withMeasles(goldenInput(t, g2Name), dayDate("2026-05-16"), "mmr"),
			complete(false, "2026-06-13", "2027-03-16", "2027-03-23", onTrack)},
		{"month overlapping the window", withMeasles(goldenInput(t, g2Name), monthDate("2026-02"), "mmr"),
			complete(true, "2026-03-28", "2026-12-28", "2027-01-04", onTrack, liveBefore, postpartum)},
		{"level 4", withMeasles(goldenInput(t, g2Name), unknownDate, "mmr"),
			unknownAt("measles", measlesUsed, true, engine.Reason{Code: engine.ReasonPreviousDoseDateUnknown, Params: engine.ReasonParams{Dose: "m1"}}, liveBefore)},
		{"freeProduct", free,
			complete(false, "2026-03-29", "2027-01-01", "2027-01-08", onTrack, liveBefore, postpartum)},
		{"no product", withMeasles(goldenInput(t, g2Name), dayDate("2026-03-01"), ""),
			complete(false, "2026-03-29", "2027-01-01", "2027-01-08", onTrack, liveBefore, postpartum)},
		{"step-1 problem", withMeasles(goldenInput(t, g2Name), dayDate("2026-3-1"), "mmr"),
			unknownAt("measles", nil, false, engine.Reason{Code: engine.ReasonInvalidDate, Params: engine.ReasonParams{Dose: "m1"}})},
		{"disease suspension", suspendMeasles,
			unknownAt("measles", measlesUsed, false, onTrack, liveBefore, suspended)},
		{"planning", planning, planningWant},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			checkAssessment(t, pick(t, historyOutput(t, e, c.in), "measles"), c.want)
		})
	}
	t.Run("retired live product", func(t *testing.T) {
		t.Parallel()
		retired := ruleVariant(t, "illustrative-pregnancy", func(s *ruleset.Snapshot) {
			i := slices.IndexFunc(s.Products, func(p ruleset.Product) bool { return p.ID == "mmr" })
			s.Products[i].Retired = true
		})
		checkAssessment(t, pick(t, historyOutput(t, retired, goldenInput(t, g2Name)), "measles"),
			complete(false, "2026-03-29", "2027-01-01", "2027-01-08", onTrack, liveBefore))
	})
	t.Run("non-live je record", func(t *testing.T) {
		t.Parallel()
		in := goldenInput(t, g2Name)
		in.Doses = append(in.Doses, doseOf("je", "j1", dayDate("2026-03-01"), "je-inactivated"))
		out := historyOutput(t, e, in)
		checkAssessment(t, pick(t, out, "je"), at(t, "je", engine.BucketComplete, nil, jeUsed, false, completeR))
		checkAssessment(t, pick(t, out, "measles"), goldenOutput(t, g2Name).Assessments[0])
	})
}

// TestPostpartumEnd (In scope 7) on g3's input (postpartum, dueDate
// 2026-05-10): the note ends when a record of the disease is certainly
// after the delivery date (R.Lo > dueDate); a record on the delivery date
// itself keeps it. Products are kept while postpartum. Pins the end of the
// postpartum note.
func TestPostpartumEnd(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-pregnancy")
	ended := at(t, "measles", engine.BucketComplete, nextDose(t, 2, "2026-06-17", "2027-03-20", "2027-03-27"), measlesUsed, false, onTrack)
	ended.Products = []string{"mmr"}
	checkAssessment(t, pick(t, historyOutput(t, e, withMeasles(goldenInput(t, g3Name), dayDate("2026-05-20"), "mmr")), "measles"), ended)

	kept := at(t, "measles", engine.BucketComplete, nextDose(t, 2, "2026-06-07", "2027-03-10", "2027-03-17"), measlesUsed, false, onTrack, postpartum)
	kept.Products = []string{"mmr"}
	checkAssessment(t, pick(t, historyOutput(t, e, withMeasles(goldenInput(t, g3Name), dayDate("2026-05-10"), "mmr")), "measles"), kept)
}

// TestPrePregnancyScope (In scope 6) on g4's input (planning): PRE_PREGNANCY
// needs the rule in effect today and a next dose; a rule suspension of it
// gives ⚪ with SUSPENDED after it (layer 3); a pregnant profile never gets
// it. Pins the rule window, the applied rule for layer 3, the next-dose
// condition and the planning condition.
func TestPrePregnancyScope(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-pregnancy")

	later := ruleVariant(t, "illustrative-pregnancy", func(s *ruleset.Snapshot) {
		ruleIn(t, s, "measles-pre-pregnancy").ValidFrom = rulesetDate(t, "2026-07-01")
	})
	checkOutput(t, historyOutput(t, later, goldenInput(t, g4Name)), mainNoDose(t))

	checkAssessment(t, pick(t, historyOutput(t, e, suspendRule(goldenInput(t, g4Name), "measles-pre-pregnancy")), "measles"),
		unknownAt("measles", measlesUsed, false, prePregnancyR, suspended))

	in := goldenInput(t, g4Name)
	in.Doses = []engine.DoseRecord{
		doseOf("measles", "m1", dayDate("2025-01-01"), "mmr"),
		doseOf("measles", "m2", dayDate("2025-11-01"), "mmr"),
	}
	checkAssessment(t, pick(t, historyOutput(t, e, in), "measles"), at(t, "measles", engine.BucketComplete, nil, measlesUsed, false, completeR))

	checkOutput(t, historyOutput(t, e, goldenInput(t, g1Name)), goldenOutput(t, g1Name))
}

// TestValidatePregnancy (In scope 3): engine.Validate reports exactly one
// problem per broken member of sex and the pregnancy flag, and accepts a
// pregnant flag with sex male, a setAt after today and a dueDate before
// setAt (issue #62). Pins the input checks.
func TestValidatePregnancy(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-pregnancy")
	problem := func(code engine.ProblemCode, path, value string) []engine.Problem {
		return []engine.Problem{{Code: code, Path: path, Params: engine.ProblemParams{Value: value}, Scope: engine.ScopeInput}}
	}
	sex := func(s engine.Sex) func(*engine.Profile) { return func(p *engine.Profile) { p.Sex = &s } }
	for _, c := range []struct {
		name   string
		mutate func(*engine.Profile)
		want   []engine.Problem
	}{
		{"sex other", sex("other"), problem(engine.InvalidValue, "/profile/sex", "other")},
		{"status maybe", func(p *engine.Profile) { p.Pregnancy = &engine.Pregnancy{Status: "maybe"} },
			problem(engine.InvalidValue, "/profile/pregnancy/status", "maybe")},
		{"pregnant without dueDate", func(p *engine.Profile) { p.Pregnancy.DueDate = engine.Date{} },
			problem(engine.Required, "/profile/pregnancy/dueDate", "")},
		{"pregnant without setAt", func(p *engine.Profile) { p.Pregnancy.SetAt = engine.Date{} },
			problem(engine.Required, "/profile/pregnancy/setAt", "")},
		{"dueDate before 1900", func(p *engine.Profile) { p.Pregnancy.DueDate = mustDate(t, "1899-12-31") },
			problem(engine.OutOfRange, "/profile/pregnancy/dueDate", "")},
		{"setAt after 2199", func(p *engine.Profile) { p.Pregnancy.SetAt = mustDate(t, "2200-01-01") },
			problem(engine.OutOfRange, "/profile/pregnancy/setAt", "")},
		{"pregnant with sex male", sex(engine.SexMale), nil},
		// g1's today is 2026-06-01. A setAt after today is read as today,
		// and a dueDate before setAt needs no handling (#62, Q133 (a)).
		{"setAt after today", func(p *engine.Profile) { p.Pregnancy.SetAt = mustDate(t, "2026-07-01") }, nil},
		{"dueDate before setAt", func(p *engine.Profile) {
			p.Pregnancy.DueDate, p.Pregnancy.SetAt = mustDate(t, "2026-07-01"), mustDate(t, "2026-07-31")
		}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			in := goldenInput(t, g1Name)
			c.mutate(&in.Profile)
			if got := e.Validate(in); !reflect.DeepEqual(got, c.want) {
				t.Errorf("Validate =\n  %v\nwant\n  %v", got, c.want)
			}
		})
	}
}

// jeVariant is illustrative-pregnancy with je's one series replaced by a
// series of its own for each je product, je-adult-inactivated and
// je-adult-live (the same doses as je-adult), with the generic je-adult
// kept before them when generic is true. With no record main gives je 🔴
// {1, 2014-03-10, 2014-03-10, 2014-03-17} with every series as candidates,
// merged as the safest series: seriesUsed lists them, products [je-inactivated,
// je-live], and SAFEST_SERIES lists each candidate.
func jeVariant(t testing.TB, generic bool) *engine.Engine {
	t.Helper()
	return ruleVariant(t, "illustrative-pregnancy", func(s *ruleset.Snapshot) {
		i := slices.IndexFunc(s.Series, func(sr ruleset.Series) bool { return sr.ID == "je-adult" })
		own := func(id, product string) ruleset.Series {
			sr := s.Series[i]
			sr.ID, sr.Product = id, &product
			return sr
		}
		series := []ruleset.Series{own("je-adult-inactivated", "je-inactivated"), own("je-adult-live", "je-live")}
		if generic {
			series = slices.Insert(series, 0, s.Series[i])
		}
		s.Series = slices.Concat(s.Series[:i], series, s.Series[i+1:])
	})
}

// TestNoLiveCandidateWhilePregnant (owner decision 2026-12-06, PR #51) on
// jeVariant and g1's input: while pregnant, every SAFEST_SERIES reason,
// masked ones included, drops each candidate whose product is a live
// catalog product, a generic candidate (no product) staying, and is dropped
// itself when fewer than two candidates are left. seriesUsed, the dates
// and the bucket stay; je-live is removed from products as before (a mixed
// item, so not deferred). Not pregnant (no flag, or postpartum on g3's
// input) SAFEST_SERIES lists every candidate. A disease suspension of je
// gives ⚪ with SAFEST_SERIES masked before SUSPENDED. Pins the candidate
// filter on every path of assess and its pregnant condition.
func TestNoLiveCandidateWhilePregnant(t *testing.T) {
	t.Parallel()
	generic := engine.SeriesRef{Series: "je-adult"}
	inactivated := engine.SeriesRef{Product: "je-inactivated", Series: "je-adult-inactivated"}
	live := engine.SeriesRef{Product: "je-live", Series: "je-adult-live"}
	safest := func(cands ...engine.SeriesRef) []engine.Reason {
		return []engine.Reason{{Code: engine.ReasonSafestSeries, Params: engine.ReasonParams{Candidates: cands}}}
	}
	notPregnant := func(t *testing.T) []engine.Input {
		in := goldenInput(t, g1Name)
		in.Profile.Pregnancy = nil
		return []engine.Input{in, goldenInput(t, g3Name)}
	}
	for _, c := range []struct {
		name               string
		generic            bool
		used               []string
		mainSafest, safest []engine.Reason
	}{
		{"generic, inactivated and live", true, []string{"je-adult", "je-adult-inactivated", "je-adult-live"},
			safest(generic, inactivated, live), safest(generic, inactivated)},
		{"inactivated and live", false, []string{"je-adult-inactivated", "je-adult-live"},
			safest(inactivated, live), nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s := loadSnapshot(t, "illustrative-pregnancy")
			e := jeVariant(t, c.generic)
			suspend := func(in engine.Input) engine.Input {
				in.Suspensions = []engine.Suspension{{Kind: engine.SuspendDisease, ID: "je"}}
				return in
			}

			out := historyOutput(t, e, goldenInput(t, g1Name))
			noLiveListed(t, s, out)
			checkAssessment(t, pick(t, out, "je"), overdueNoDose(t, "je", c.used, []string{"je-inactivated"}, c.safest...))
			checkAssessment(t, pick(t, historyOutput(t, e, suspend(goldenInput(t, g1Name))), "je"),
				unknownAt("je", c.used, false, append(slices.Clone(c.safest), suspended)...))

			for _, in := range notPregnant(t) {
				checkAssessment(t, pick(t, historyOutput(t, e, in), "je"),
					overdueNoDose(t, "je", c.used, []string{"je-inactivated", "je-live"}, c.mainSafest...))
				checkAssessment(t, pick(t, historyOutput(t, e, suspend(in)), "je"),
					unknownAt("je", c.used, false, append(slices.Clone(c.mainSafest), suspended)...))
			}
		})
	}
}
