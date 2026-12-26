package engine_test

import (
	"fmt"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"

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
//   - g2: pregnant-live-dose-before-flag-on-track (m1 mmr [measles] 2026-03-01;
//     pregnant, dueDate 2027-01-20, setAt 2026-05-15, so the look-back window
//     counts from dueDate − 10 months: [2025-12-20, today 2026-06-01]);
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
//
// The tests of issue #64 part 2 (recompute without live candidates while
// pregnant) at the end of the file use illustrative-pregnancy-recompute or
// in-test variants of it, with the notation of the golden README's "#64 part 2
// derivations".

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

// TestNoLiveProductWhilePregnant checks that the pregnant goldens with a live
// next-dose item list no live product, as required by SAD §5.3 step 10.
func TestNoLiveProductWhilePregnant(t *testing.T) {
	t.Parallel()
	s := loadSnapshot(t, "illustrative-pregnancy")
	e := loadEngine(t, "illustrative-pregnancy")
	for _, name := range []string{g1Name, g2Name, "pregnant-live-note-unlisted-product"} {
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
//   - m1 2025-11-01: {2, 2025-11-29, 2026-09-01, 2026-09-08}; due ≤ today +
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
		{"2025-11-01", engine.BucketUpcoming, nextDose(t, 2, "2025-11-29", "2026-09-01", "2026-09-08")},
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

// TestLiveDoseWindow (In scope 6) on g2's input, window [2025-12-20, today
// 2026-06-01] (issues #64 part 2, #117): dueDate 2027-01-20 − 10 months =
// 2026-03-20 is before setAt 2026-05-15, and 3 months before it is 2025-12-20.
// LIVE_VACCINE_BEFORE_PREGNANCY iff pregnant and some record of the disease is
// possibly live and possibly in the window. Each row gives the full measles
// result (main's dates; the S7 parts by In scope 6 and 7). Around the window
// start, dose 2 is due at m1 + 10 months, on or before today + 6 months
// (2026-12-01), so the live item is 🟡 and becomes pregnancyDeferred. A live
// dose after setAt (2026-05-16) and one on today are in the window; their due
// dates, in 2027-03 and 2027-04, are after the month of dueDate, so no
// POSTPARTUM_ASK_DOCTOR. Pins the window bounds, the overlap of an imprecise or
// level-4 date, the record's own live flag (unlisted and retired products
// included), and the pregnant condition. No product, a freeProduct and an
// unlisted product leave the disease's product unknown for the note. A
// missing catalog product gives ⚪ with no seriesUsed and can still match
// using its actual date or level-4 precision. INVALID_DATE keeps any record
// from matching. Pertussis has no live catalog product of its own, so only a
// record that names a live product can give it the note (issue #162).
// A disease suspension of measles gives ⚪
// with the walk's ON_TRACK, then the note, then SUSPENDED (Acceptance criterion
// 8): pins the note's place before the layer 1–4 codes. With mmr retired, the
// record still counts but layer 8 lists no product, so there is no live item
// and no POSTPARTUM_ASK_DOCTOR.
func TestLiveDoseWindow(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-pregnancy")
	complete := func(est bool, earliest, due, overdue string, reasons ...engine.Reason) engine.Assessment {
		return at(t, "measles", engine.BucketComplete, nextDose(t, 2, earliest, due, overdue), measlesUsed, est, reasons...)
	}
	deferred := func(est bool, reasons ...engine.Reason) engine.Assessment {
		return engine.Assessment{Disease: "measles", Block: engine.BlockPregnancyDeferred, SeriesUsed: measlesUsed, Estimated: est, Reasons: reasons}
	}
	pregnancyDeferred := engine.Reason{Code: engine.ReasonPregnancyDeferred}
	withTDAP := func(date string) engine.Input {
		in := withMeasles(goldenInput(t, g2Name), dayDate(date), "tdap")
		in.Doses[0].Diseases = []string{"pertussis", "measles"}
		return in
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
	missingProduct := engine.Reason{Code: engine.ReasonUnknownProduct, Params: engine.ReasonParams{Dose: "m1"}}
	invalidDate := engine.Reason{Code: engine.ReasonInvalidDate, Params: engine.ReasonParams{Dose: "m1"}}
	for _, c := range []struct {
		name string
		in   engine.Input
		want engine.Assessment
	}{
		{"window start", withMeasles(goldenInput(t, g2Name), dayDate("2025-12-20"), "mmr"),
			deferred(false, liveBefore, pregnancyDeferred)},
		{"day before the window", withMeasles(goldenInput(t, g2Name), dayDate("2025-12-19"), "mmr"),
			deferred(false, pregnancyDeferred)},
		{"day after setAt", withMeasles(goldenInput(t, g2Name), dayDate("2026-05-16"), "mmr"),
			complete(false, "2026-06-13", "2027-03-16", "2027-03-23", onTrack, liveBefore)},
		{"on today", withMeasles(goldenInput(t, g2Name), dayDate("2026-06-01"), "mmr"),
			complete(false, "2026-06-29", "2027-04-01", "2027-04-08", onTrack, liveBefore)},
		{"month overlapping the window", withMeasles(goldenInput(t, g2Name), monthDate("2025-12"), "mmr"),
			deferred(true, liveBefore, pregnancyDeferred)},
		{"level 4", withMeasles(goldenInput(t, g2Name), unknownDate, "mmr"),
			unknownAt("measles", measlesUsed, true, engine.Reason{Code: engine.ReasonPreviousDoseDateUnknown, Params: engine.ReasonParams{Dose: "m1"}}, liveBefore)},
		{"freeProduct", free,
			complete(false, "2026-03-29", "2027-01-01", "2027-01-08", onTrack, liveBefore, postpartum)},
		{"no product", withMeasles(goldenInput(t, g2Name), dayDate("2026-03-01"), ""),
			complete(false, "2026-03-29", "2027-01-01", "2027-01-08", onTrack, liveBefore, postpartum)},
		{"unlisted product", withTDAP("2026-03-01"),
			complete(false, "2026-03-29", "2027-01-01", "2027-01-08", onTrack, liveBefore, postpartum)},
		{"unlisted product on window start", withTDAP("2025-12-20"),
			deferred(false, liveBefore, pregnancyDeferred)},
		{"unlisted product before window", withTDAP("2025-12-19"),
			deferred(false, pregnancyDeferred)},
		{"missing catalog product", withMeasles(goldenInput(t, g2Name), dayDate("2026-03-01"), unknownProductID),
			unknownAt("measles", nil, false, missingProduct, liveBefore)},
		{"missing catalog product before window", withMeasles(goldenInput(t, g2Name), dayDate("2025-12-19"), unknownProductID),
			unknownAt("measles", nil, false, missingProduct)},
		{"missing catalog product at level 4", withMeasles(goldenInput(t, g2Name), unknownDate, unknownProductID),
			unknownAt("measles", nil, true, missingProduct, liveBefore)},
		{"missing catalog product with invalid date", withMeasles(goldenInput(t, g2Name), dayDate("2026-3-1"), unknownProductID),
			unknownAt("measles", nil, false, missingProduct, invalidDate)},
		{"step-1 problem", withMeasles(goldenInput(t, g2Name), dayDate("2026-3-1"), "mmr"),
			unknownAt("measles", nil, false, invalidDate)},
		{"disease suspension", suspendMeasles,
			unknownAt("measles", measlesUsed, false, onTrack, liveBefore, suspended)},
		{"planning", planning, planningWant},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			out := historyOutput(t, e, c.in)
			checkAssessment(t, pick(t, out, "measles"), c.want)
			if slices.Contains(c.in.Doses[0].Diseases, "pertussis") {
				checkAssessment(t, pick(t, out, "pertussis"),
					pregnancyBlock("pertussis", engine.BlockInPregnancy, pertUsed, false, completeR, inPregnancyR))
			}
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
	// Pertussis has no live catalog product of its own. A valid dose fills
	// its one-dose series, and layer 4 preserves COMPLETE under the block.
	for _, c := range []struct {
		name, product string
		used          []string
		reasons       []engine.Reason
	}{
		{"pertussis with no product", "", pertUsed, []engine.Reason{completeR, inPregnancyR}},
		{"pertussis with missing catalog product", unknownProductID, nil, []engine.Reason{missingProduct, inPregnancyR}},
		{"pertussis with unlisted non-live product", "je-inactivated", pertUsed, []engine.Reason{completeR, inPregnancyR}},
		{"pertussis with unlisted live product", "mmr", pertUsed, []engine.Reason{completeR, liveBefore, inPregnancyR}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			in := goldenInput(t, g2Name)
			in.Doses = []engine.DoseRecord{doseOf("pertussis", "m1", dayDate("2026-03-01"), c.product)}
			checkAssessment(t, pick(t, historyOutput(t, e, in), "pertussis"),
				pregnancyBlock("pertussis", engine.BlockInPregnancy, c.used, false, c.reasons...))
		})
	}
}

// TestLiveDoseWindowStart (issue #117): the window of
// LIVE_VACCINE_BEFORE_PREGNANCY starts 3 months before the earliest of setAt,
// dueDate − 10 months and today. On g2's input with one mmr record, the note is
// there with the record on the first day of the window and gone with it on the
// day before. Turning the flag on late, or storing a setAt after today, gives
// the window of a flag turned on at dueDate − 10 months. Pins each part of the
// minimum: without setAt the "earlier than" row fails, without dueDate the late,
// after-today and month-end rows, and without today the "more than 10 months
// ahead" row.
func TestLiveDoseWindowStart(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "illustrative-pregnancy")
	for _, c := range []struct {
		name                  string
		dueDate, setAt, start string // today is 2026-06-01
	}{
		// 2026-10-01 − 10m = 2025-12-01, − 3m = 2025-09-01.
		{"setAt on dueDate − 10m", "2026-10-01", "2025-12-01", "2025-09-01"},
		{"late setAt", "2026-10-01", "2026-05-15", "2025-09-01"},
		{"setAt after today", "2026-10-01", "2026-09-01", "2025-09-01"},
		{"setAt after today and dueDate", "2026-10-01", "2026-11-01", "2025-09-01"},
		// 2025-11-15 − 3m.
		{"setAt earlier than dueDate − 10m", "2026-10-01", "2025-11-15", "2025-08-15"},
		// 2027-05-01 − 10m = 2026-07-01 and setAt are after today: today − 3m.
		{"dueDate more than 10 months ahead", "2027-05-01", "2026-09-01", "2026-03-01"},
		// 2026-12-31 − 10m = 2026-02-28 (month end), − 3m = 2025-11-28; one
		// step of 13 months would give 2025-11-30.
		{"month end", "2026-12-31", "2026-05-15", "2025-11-28"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			start := mustDate(t, c.start)
			for _, d := range []struct {
				date engine.Date
				want bool
			}{{start, true}, {start.AddDays(-1), false}} {
				in := withMeasles(goldenInput(t, g2Name), dayDate(d.date.String()), "mmr")
				in.Profile.Pregnancy.DueDate, in.Profile.Pregnancy.SetAt = mustDate(t, c.dueDate), mustDate(t, c.setAt)
				a := pick(t, historyOutput(t, e, in), "measles")
				if got := hasCode(a, engine.ReasonLiveVaccineBeforePregnancy); got != d.want {
					t.Errorf("dose on %v: LIVE_VACCINE_BEFORE_PREGNANCY = %v, want %v (%+v)", d.date, got, d.want, a)
				}
			}
		})
	}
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
		// The dates of a planning flag are not checked (issue #85): a stale
		// date left from a pregnant flag never blanks a profile.
		{"planning with dates 1000-01-01", func(p *engine.Profile) {
			p.Pregnancy = &engine.Pregnancy{Status: engine.PregnancyPlanning, DueDate: mustDate(t, "1000-01-01"), SetAt: mustDate(t, "1000-01-01")}
		}, nil},
		{"planning with dates 9999-12-31", func(p *engine.Profile) {
			p.Pregnancy = &engine.Pregnancy{Status: engine.PregnancyPlanning, DueDate: mustDate(t, "9999-12-31"), SetAt: mustDate(t, "9999-12-31")}
		}, nil},
		// g1's today is 2026-06-01. A setAt after today is no problem, nor is a
		// dueDate before setAt: the look-back starts from the earliest of setAt,
		// dueDate − 10 months and today (#62, #117).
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

// TestNoLiveCandidateWhilePregnant (owner decision 2026-12-06, PR #51; issue
// #64 part 2) on jeVariant and g1's input: while pregnant, with no dose given,
// A3 runs on the non-live candidates (a generic one stays, D1) and keeps them
// all, so the live candidate je-adult-live is dropped before the merge:
// seriesUsed loses it, and SAFEST_SERIES, masked ones included, lists only the
// non-live candidates and is dropped when fewer than two are left. The dates
// and the bucket stay (the series have the same doses); je-live is removed from
// products as before (a mixed item, so not deferred). Not pregnant (no flag, or
// postpartum on g3's input) seriesUsed and SAFEST_SERIES list every candidate.
// A disease suspension of je gives ⚪ with SAFEST_SERIES masked before
// SUSPENDED. A series suspension of je-adult-live (layer 3) suspends the item
// only when not pregnant: while pregnant the dropped live series does not
// produce it (acceptance 9). Pins the candidate filter on every path of assess,
// the no-dose recompute and their pregnant condition.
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
	suspendLive := func(in engine.Input) engine.Input {
		in.Suspensions = []engine.Suspension{{Kind: engine.SuspendSeries, ID: "je-adult-live"}}
		return in
	}
	for _, c := range []struct {
		name               string
		generic            bool
		mainUsed, used     []string
		mainSafest, safest []engine.Reason
	}{
		{"generic, inactivated and live", true, []string{"je-adult", "je-adult-inactivated", "je-adult-live"},
			[]string{"je-adult", "je-adult-inactivated"}, safest(generic, inactivated, live), safest(generic, inactivated)},
		{"inactivated and live", false, []string{"je-adult-inactivated", "je-adult-live"},
			[]string{"je-adult-inactivated"}, safest(inactivated, live), nil},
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
			checkAssessment(t, pick(t, historyOutput(t, e, suspendLive(goldenInput(t, g1Name))), "je"),
				overdueNoDose(t, "je", c.used, []string{"je-inactivated"}, c.safest...))

			for _, in := range notPregnant(t) {
				checkAssessment(t, pick(t, historyOutput(t, e, in), "je"),
					overdueNoDose(t, "je", c.mainUsed, []string{"je-inactivated", "je-live"}, c.mainSafest...))
				checkAssessment(t, pick(t, historyOutput(t, e, suspend(in)), "je"),
					unknownAt("je", c.mainUsed, false, append(slices.Clone(c.mainSafest), suspended)...))
				checkAssessment(t, pick(t, historyOutput(t, e, suspendLive(in)), "je"),
					unknownAt("je", c.mainUsed, false, append(slices.Clone(c.mainSafest), suspended)...))
			}
		})
	}
}

// The goldens of issue #64 part 2 on illustrative-pregnancy-recompute whose
// inputs the tests below start from (golden README, "#64 part 2
// derivations"); both are pregnant at today 2026-06-01 (dueDate 2027-01-20,
// setAt 2026-05-15):
//   - e2Name: birth 1998-08-01, no record;
//   - dgName: birth 1990-01-01, z1 [zoster] with no product 2026-01-10, in
//     the look-back window [2025-12-20, 2026-06-01].
const (
	recomputeFixture = "illustrative-pregnancy-recompute"
	e2Name           = "pregnant-recompute-non-live-kept"
	dgName           = "pregnant-recompute-doses-given-dates"
)

// recomputeSeries returns the series id of s.
func recomputeSeries(t testing.TB, s *ruleset.Snapshot, id string) *ruleset.Series {
	t.Helper()
	i := slices.IndexFunc(s.Series, func(sr ruleset.Series) bool { return sr.ID == id })
	if i < 0 {
		t.Fatalf("no series %s", id)
	}
	return &s.Series[i]
}

// withZoster returns in with its doses replaced by zoster records z1, z2,
// … on dates, each with product ("" is none).
func withZoster(in engine.Input, product string, dates ...string) engine.Input {
	in.Doses = nil
	for i, d := range dates {
		in.Doses = append(in.Doses, doseOf("zoster", fmt.Sprintf("z%d", i+1), dayDate(d), product))
	}
	return in
}

// notPregnantIn returns in with no pregnancy flag.
func notPregnantIn(in engine.Input) engine.Input {
	in.Profile.Pregnancy = nil
	return in
}

// suspendSeries returns in with one series suspension.
func suspendSeries(in engine.Input, id string) engine.Input {
	in.Suspensions = []engine.Suspension{{Kind: engine.SuspendSeries, ID: id}}
	return in
}

// zosterSafest is SAFEST_SERIES over zoster-rec and zoster-live-s.
var zosterSafest = engine.Reason{Code: engine.ReasonSafestSeries, Params: engine.ReasonParams{Candidates: []engine.SeriesRef{
	{Product: "zoster-recombinant", Series: "zoster-rec"}, {Product: "zoster-live", Series: "zoster-live-s"},
}}}

// TestPregnantUnknownProductKeepsLiveValidation (issue #64 part 2
// acceptance 8, P1; Default D3) on a variant of illustrative-pregnancy-recompute
// whose zoster-live-s dose 2 has minInterval 8w, with dgName's profile and
// z1 2025-10-01, z2 2025-11-12 (six weeks apart): z2 meets zoster-rec's 4w
// (z1 + 4w = 10-29) but not zoster-live-s's 8w (z1 + 8w = 11-26).
//   - No product: both series are candidates and dose validity reads every
//     candidate, so ⚪ [DOSE_INVALID{minInterval, z2, 2}], seriesUsed
//     [zoster-rec, zoster-live-s]; the doses-given SAFEST_SERIES is
//     dropped by part 1's filter (one candidate left).
//   - zoster-live: its own series only, the same ⚪, seriesUsed
//     [zoster-live-s].
//   - zoster-recombinant: its own series only, ✅ [COMPLETE].
//
// So an unknown product is never less safe than a named live one. It
// guards against over-applying the recompute: dropping the live
// candidates before validation would give ✅ COMPLETE with no product. It
// passes on main.
func TestPregnantUnknownProductKeepsLiveValidation(t *testing.T) {
	t.Parallel()
	e := ruleVariant(t, recomputeFixture, func(s *ruleset.Snapshot) {
		recomputeSeries(t, s, "zoster-live-s").Plans[0].Doses[1].MinInterval = spanOf(t, "P8W")
	})
	invalid := engine.Reason{Code: engine.ReasonDoseInvalid, Params: engine.ReasonParams{Checks: []engine.Check{engine.CheckMinInterval}, Dose: "z2", Number: 2}}
	for _, c := range []struct {
		product string
		want    engine.Assessment
	}{
		{"", unknownAt("zoster", []string{"zoster-rec", "zoster-live-s"}, false, invalid)},
		{"zoster-live", unknownAt("zoster", []string{"zoster-live-s"}, false, invalid)},
		{"zoster-recombinant", at(t, "zoster", engine.BucketComplete, nil, []string{"zoster-rec"}, false, completeR)},
	} {
		t.Run("product "+c.product, func(t *testing.T) {
			t.Parallel()
			in := withZoster(goldenInput(t, dgName), c.product, "2025-10-01", "2025-11-12")
			checkAssessment(t, pick(t, historyOutput(t, e, in), "zoster"), c.want)
		})
	}
}

// TestPregnantLiveSeriesSuspension (issue #64 part 2 acceptance 9, pr51:5)
// on e2Name's input with a series suspension of zoster-live-s. Pregnant,
// the non-live pass keeps zoster-rec, so zoster-live-s is dropped from
// seriesUsed and from layer 3, and the suspension does not suspend the
// item: zoster is e2Name's 🔴 {1, 2016-08-01, 2016-08-01, 2016-08-08}
// [zoster-rec] [zoster-recombinant]. Not pregnant, zoster-live-s is a
// candidate: ⚪ [SAFEST_SERIES{zoster-rec, zoster-live-s}, SUSPENDED],
// seriesUsed [zoster-rec, zoster-live-s], as on main. Pins layer 3 reading
// only the non-live series while pregnant (main gives ⚪ [SUSPENDED]).
func TestPregnantLiveSeriesSuspension(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, recomputeFixture)
	in := suspendSeries(goldenInput(t, e2Name), "zoster-live-s")
	checkAssessment(t, pick(t, historyOutput(t, e, in), "zoster"), pick(t, goldenOutput(t, e2Name), "zoster"))
	checkAssessment(t, pick(t, historyOutput(t, e, notPregnantIn(in)), "zoster"),
		unknownAt("zoster", []string{"zoster-rec", "zoster-live-s"}, false, zosterSafest, suspended))
}

// TestPregnantCompleteLiveCandidateDropped (issue #64 part 2 acceptance 19,
// design audit F2) on a variant of illustrative-pregnancy-recompute whose
// zoster-live-s has dose 1 only, with dgName's input (z1 with no product
// 2026-01-10). z1 counts as dose 1 in both series, so zoster-live-s is
// complete and zoster-rec is at k = 2, not out of age.
//   - Pregnant: the live candidate is dropped although it is not at k, so
//     seriesUsed and layer 3 read zoster-rec alone: 🔴 {2, z1 + 4w =
//     2026-02-07, z1 + 2m = 2026-03-10, 2026-03-17}, seriesUsed
//     [zoster-rec], products [zoster-recombinant],
//     [LIVE_VACCINE_BEFORE_PREGNANCY] (z1 lies in the look-back window); the
//     same with a series suspension of zoster-live-s.
//   - Not pregnant (as on main): the same 🔴 with seriesUsed [zoster-rec,
//     zoster-live-s] and [SAFEST_SERIES{zoster-rec, zoster-live-s}]; with
//     the suspension ⚪ [SAFEST_SERIES, SUSPENDED].
//
// Pins the drop trigger "any live candidate" (main and a trigger on "a live
// candidate at k" keep zoster-live-s in seriesUsed and give ⚪ [SUSPENDED]
// with the suspension).
func TestPregnantCompleteLiveCandidateDropped(t *testing.T) {
	t.Parallel()
	e := ruleVariant(t, recomputeFixture, func(s *ruleset.Snapshot) {
		sr := recomputeSeries(t, s, "zoster-live-s")
		sr.Plans[0].Doses = sr.Plans[0].Doses[:1]
	})
	nd := nextDose(t, 2, "2026-02-07", "2026-03-10", "2026-03-17")
	overdue := func(used []string, reasons ...engine.Reason) engine.Assessment {
		a := at(t, "zoster", engine.BucketOverdue, nd, used, false, reasons...)
		a.Products = []string{"zoster-recombinant"}
		return a
	}
	in := goldenInput(t, dgName)
	for _, c := range []struct {
		name string
		in   engine.Input
		want engine.Assessment
	}{
		{"pregnant", in, overdue([]string{"zoster-rec"}, liveBefore)},
		{"pregnant, live series suspended", suspendSeries(in, "zoster-live-s"), overdue([]string{"zoster-rec"}, liveBefore)},
		{"not pregnant", notPregnantIn(in), overdue([]string{"zoster-rec", "zoster-live-s"}, zosterSafest)},
		{"not pregnant, live series suspended", notPregnantIn(suspendSeries(in, "zoster-live-s")),
			unknownAt("zoster", []string{"zoster-rec", "zoster-live-s"}, false, zosterSafest, suspended)},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			checkAssessment(t, pick(t, historyOutput(t, e, c.in), "zoster"), c.want)
		})
	}
}

// TestPregnantMixedEnds (issue #64 part 2 acceptance 18, Default D8, design
// audit F1) on a variant of illustrative-pregnancy-recompute: je-inact
// maxAgeStart 222m (18y 6m), je-live-s dose 1 min age 18y at 19y. Today
// 2025-11-01 (T30 = 12-01, T6m = 2026-05-01), no record, pregnant
// {dueDate 2026-06-20, setAt 2025-10-15}.
//   - Birth 2008 (year): b_old = 2008-01-01, so je-inact's limit date is
//     2026-07-01 (last day 2026-06-30) at every date; no bracket splits the
//     range, so the dates are 2008-01-01 and 2008-12-31. Older end: the
//     non-live pass keeps je-inact (F = max(today, 18y@b) = 2026-01-01 <
//     2026-07-01): E = Du = 2026-01-01, O = 01-08, nothing capped, Du ∈
//     (T30, T6m] → 🟡 [je-inactivated], not a live item. Later end: F =
//     2026-12-31 ≥ 2026-07-01 removes je-inact, so main's pass: A3 over
//     both keeps je-live-s: E = 2026-12-31, Du = 2027-12-31, O =
//     2028-01-07 → notYetScheduled [je-live], a live item. A live item and
//     one that is not never agree → ⚪ [BIRTH_DATE_IMPRECISE{fullBirthDate}],
//     seriesUsed of the later end [je-live-s], estimated; neither end has a
//     reason to add.
//   - Exact births, pregnant: 2008-01-01 → 🟡 {1, 2026-01-01, 2026-01-01,
//     2026-01-08} [je-inact] [je-inactivated]; 2008-12-31 (its own b_old:
//     limit date 2027-06-30) → notYetScheduled {1, 2026-12-31, 2026-12-31,
//     2027-01-07} [je-inact] [je-inactivated].
//   - Not pregnant, birth 2008 (as on main): ⚪ [BIRTH_DATE_IMPRECISE{fullBirthDate},
//     SAFEST_SERIES{je-inact, je-live-s}, DUE_CAPPED_BY_MAX_AGE{2026-06-30}],
//     seriesUsed [je-live-s], estimated.
//
// So the year birth is never shown later than every exact birth in its
// range (P1). Pins the step-4 live-item rule while pregnant (without it the
// two ends agree as distance only and the later end's notYetScheduled due
// 2027-12-31 is shown).
func TestPregnantMixedEnds(t *testing.T) {
	t.Parallel()
	e := ruleVariant(t, recomputeFixture, func(s *ruleset.Snapshot) {
		recomputeSeries(t, s, "je-inact").MaxAgeStart = spanOf(t, "P222M")
		d := &recomputeSeries(t, s, "je-live-s").Plans[0].Doses[0]
		d.MinAge, d.Recommended.Offset = spanOf(t, "P18Y"), *spanOf(t, "P19Y")
	})
	input := func(birth engine.RecalledDate, pregnant bool) engine.Input {
		in := engine.Input{Today: mustDate(t, "2025-11-01"), Profile: engine.Profile{Birth: birth}}
		if pregnant {
			in.Profile.Pregnancy = &engine.Pregnancy{Status: engine.PregnancyPregnant, DueDate: mustDate(t, "2026-06-20"), SetAt: mustDate(t, "2025-10-15")}
		}
		return in
	}
	year := engine.RecalledDate{Value: "2008", Precision: engine.Year}
	imprecise := engine.Reason{Code: engine.ReasonBirthDateImprecise, Params: engine.ReasonParams{Hint: engine.HintFullBirthDate}}
	upcoming := at(t, "je", engine.BucketUpcoming, nextDose(t, 1, "2026-01-01", "2026-01-01", "2026-01-08"), []string{"je-inact"}, false)
	upcoming.Products = []string{"je-inactivated"}
	notYet := engine.Assessment{Disease: "je", Block: engine.BlockNotYetScheduled, NextDose: nextDose(t, 1, "2026-12-31", "2026-12-31", "2027-01-07"),
		SeriesUsed: []string{"je-inact"}, Products: []string{"je-inactivated"}}
	safest := engine.Reason{Code: engine.ReasonSafestSeries, Params: engine.ReasonParams{Candidates: []engine.SeriesRef{
		{Product: "je-inactivated", Series: "je-inact"}, {Product: "je-live", Series: "je-live-s"},
	}}}
	capped := engine.Reason{Code: engine.ReasonDueCappedByMaxAge, Params: engine.ReasonParams{LastDay: mustDate(t, "2026-06-30")}}
	for _, c := range []struct {
		name string
		in   engine.Input
		want engine.Assessment
	}{
		{"year, pregnant", input(year, true), unknownAt("je", []string{"je-live-s"}, true, imprecise)},
		{"2008-01-01, pregnant", input(dayDate("2008-01-01"), true), upcoming},
		{"2008-12-31, pregnant", input(dayDate("2008-12-31"), true), notYet},
		{"year, not pregnant", input(year, false), unknownAt("je", []string{"je-live-s"}, true, imprecise, safest, capped)},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			checkAssessment(t, pick(t, historyOutput(t, e, c.in), "je"), c.want)
		})
	}
}

// TestPregnantLaterSegmentRun (issue #64 part 2 acceptance 6: "in every
// later-segment run") on a variant of illustrative-pregnancy-recompute:
// zoster-live-s ends at B = 2026-06-15 (validTo), and zoster-live-s2, the
// same live product, starts there, with dose 1 min age 217m (18y 1m) at
// 218m (18y 2m) and dose 2 at previousDose + P5M. zoster-rec is unchanged.
// Today 2026-06-01 (T30 = 07-01, T6m = 12-01), pregnant {dueDate
// 2027-01-20, setAt 2026-05-15}.
//   - Doses given: birth 1990-01-01, z1 [zoster] with no product
//     2026-05-01. Today's run: k = 2 in both candidates, zoster-live-s is
//     dropped, so zoster-rec's E = 05-01 + 4w = 05-29, Du = 05-01 + 2m =
//     07-01, O = 07-08. B is in (today, O], so the run at B has candidates
//     [zoster-rec, zoster-live-s2] and drops the live one too: the same
//     dates. today ≥ E and Du ≤ T30 → 🟠, [zoster-rec] [zoster-recombinant],
//     with LIVE_VACCINE_BEFORE_PREGNANCY (z1 has no product and lies in
//     [2025-12-20, today]).
//   - No dose: birth 2008-07-01. Today's run: the non-live pass keeps
//     zoster-rec, E = Du = 18y@b = 2026-07-01, O = 07-08. The run at B takes
//     the non-live pass too and keeps zoster-rec: the same dates. today < E,
//     Du ≤ T6m → 🟡, [zoster-rec] [zoster-recombinant].
//   - Not pregnant (as on main): the run at B merges zoster-live-s2, giving
//     {2, 05-29, 2026-11-01, 11-08} 🟡 with both series and products and
//     SAFEST_SERIES for doses given, and {1, 2026-08-01, 2026-09-01,
//     2026-09-08} 🟡 with SAFEST_SERIES for no dose.
//   - Doses given with a series suspension of zoster-live-s2: pregnant, the
//     run at B dropped zoster-live-s2, so layer 3 does not read it (the
//     joined later series, acceptance 9) and the result is the 🟠 above;
//     not pregnant, the run at B joins zoster-live-s2 and the item is ⚪
//     [SAFEST_SERIES, SUSPENDED] (as on main).
//
// Pins the runner hooks: without the pregnant flag in the run at B, the
// later runs' merge takes zoster-live-s2's dates (Du 2026-10-01 with doses
// given, 2026-09-01 with none) although only zoster-recombinant is listed.
// Also pins the joined later series leaving out a dropped live candidate
// (main gives ⚪ [LIVE_VACCINE_BEFORE_PREGNANCY, SUSPENDED] with the
// suspension).
func TestPregnantLaterSegmentRun(t *testing.T) {
	t.Parallel()
	e := ruleVariant(t, recomputeFixture, func(s *ruleset.Snapshot) {
		live := recomputeSeries(t, s, "zoster-live-s")
		next := *live
		next.ID, next.ValidFrom = "zoster-live-s2", rulesetDate(t, "2026-06-15")
		next.Plans = []ruleset.Plan{live.Plans[0]}
		next.Plans[0].Doses = slices.Clone(live.Plans[0].Doses)
		d1, d2 := &next.Plans[0].Doses[0], &next.Plans[0].Doses[1]
		d1.MinAge, d1.Recommended.Offset = spanOf(t, "P217M"), *spanOf(t, "P218M")
		d2.Recommended.Offset = *spanOf(t, "P5M")
		live.ValidTo = rulesetDate(t, "2026-06-15")
		s.Series = append(s.Series, next)
	})
	pregnancy := &engine.Pregnancy{Status: engine.PregnancyPregnant, DueDate: mustDate(t, "2027-01-20"), SetAt: mustDate(t, "2026-05-15")}
	input := func(birth string, doses ...engine.DoseRecord) engine.Input {
		return engine.Input{Today: mustDate(t, "2026-06-01"), Profile: engine.Profile{Birth: dayDate(birth), Pregnancy: pregnancy}, Doses: append([]engine.DoseRecord{}, doses...)}
	}
	given := input("1990-01-01", doseOf("zoster", "z1", dayDate("2026-05-01"), ""))
	none := input("2008-07-01")
	rec := []string{"zoster-recombinant"}
	both := []string{"zoster-rec", "zoster-live-s"}
	with := func(a engine.Assessment, products []string) engine.Assessment {
		a.Products = products
		return a
	}
	safest := engine.Reason{Code: engine.ReasonSafestSeries, Params: engine.ReasonParams{Candidates: []engine.SeriesRef{
		{Product: "zoster-recombinant", Series: "zoster-rec"}, {Product: "zoster-live", Series: "zoster-live-s"},
	}}}
	for _, c := range []struct {
		name string
		in   engine.Input
		want engine.Assessment
	}{
		{"doses given, pregnant", given, with(at(t, "zoster", engine.BucketDue,
			nextDose(t, 2, "2026-05-29", "2026-07-01", "2026-07-08"), []string{"zoster-rec"}, false, liveBefore), rec)},
		{"no dose, pregnant", none, with(at(t, "zoster", engine.BucketUpcoming,
			nextDose(t, 1, "2026-07-01", "2026-07-01", "2026-07-08"), []string{"zoster-rec"}, false), rec)},
		{"doses given, not pregnant", notPregnantIn(given), with(at(t, "zoster", engine.BucketUpcoming,
			nextDose(t, 2, "2026-05-29", "2026-11-01", "2026-11-08"), both, false, safest), []string{"zoster-recombinant", "zoster-live"})},
		{"no dose, not pregnant", notPregnantIn(none), with(at(t, "zoster", engine.BucketUpcoming,
			nextDose(t, 1, "2026-08-01", "2026-09-01", "2026-09-08"), both, false, safest), []string{"zoster-recombinant", "zoster-live"})},
		{"doses given, pregnant, later live series suspended", suspendSeries(given, "zoster-live-s2"), with(at(t, "zoster", engine.BucketDue,
			nextDose(t, 2, "2026-05-29", "2026-07-01", "2026-07-08"), []string{"zoster-rec"}, false, liveBefore), rec)},
		{"doses given, not pregnant, later live series suspended", notPregnantIn(suspendSeries(given, "zoster-live-s2")),
			unknownAt("zoster", both, false, safest, suspended)},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			checkAssessment(t, pick(t, historyOutput(t, e, c.in), "zoster"), c.want)
		})
	}
}

// TestPregnantRecomputeLinear (issue #64 part 2 acceptance 11): the
// recompute without live candidates stays linear in the number of records.
// illustrative-pregnancy-recompute, birth 1960-01-01, today 2026-06-01,
// pregnant (dueDate 2027-01-20, setAt 2026-05-15); n zoster records with no
// product, one a day from 18y@b = 1978-01-01, so the 4n = 8000 records of
// the large run all lie before today. The first is dose 1 in both
// candidates and each later one is DOSE_INVALID{minInterval} against its
// neighbour, so k = 2 for both and the non-live merge runs with the
// counted view: seriesUsed is [zoster-rec].
func TestPregnantRecomputeLinear(t *testing.T) {
	if testing.Short() || runtime.GOOS == "js" {
		t.Skip("timing test")
	}
	e := loadEngine(t, recomputeFixture)
	first := mustDate(t, "1978-01-01")
	pregnancy := &engine.Pregnancy{Status: engine.PregnancyPregnant, DueDate: mustDate(t, "2027-01-20"), SetAt: mustDate(t, "2026-05-15")}
	assertLinear(t, 2000, func(n int) time.Duration {
		doses := make([]engine.DoseRecord, n)
		for i := range doses {
			doses[i] = doseOf("zoster", fmt.Sprintf("z%05d", i), dayDate(first.AddDays(i).String()), "")
		}
		in := engine.Input{Today: mustDate(t, "2026-06-01"), Profile: engine.Profile{Birth: dayDate("1960-01-01"), Pregnancy: pregnancy}, Doses: doses}
		began := time.Now()
		out, err := e.Evaluate(in)
		d := time.Since(began)
		if err != nil {
			t.Fatal(err)
		}
		if a := pick(t, out, "zoster"); !slices.Equal(a.SeriesUsed, []string{"zoster-rec"}) || len(reasonsWith(a, engine.ReasonDoseInvalid)) != n-1 {
			t.Errorf("n = %d: zoster seriesUsed %v with %d DOSE_INVALID, want [zoster-rec] with %d", n, a.SeriesUsed, len(reasonsWith(a, engine.ReasonDoseInvalid)), n-1)
		}
		return d
	})
}

// TestPregnantOutOfAgeAtK (issue #64 part 2 acceptance 6 (b) and (c),
// Default D2) on dgName's input (birth 1990-01-01, z1 [zoster] with no
// product 2026-01-10) and two variants of illustrative-pregnancy-recompute,
// each giving one zoster series maxAgeComplete 436m (36y 4m, so its limit
// date is 2026-05-01, before today 2026-06-01). z1 counts in both series,
// both are at k = 2, and the series with the limit is out of age.
//   - zoster-rec limited: the only non-live candidate at k is out of age,
//     so no non-live candidate is left and the result is main's: the
//     candidates disagree on a maximum age with an unknown product, ⚪
//     [CHECK_PRODUCT_NAME, LIVE_VACCINE_BEFORE_PREGNANCY], seriesUsed
//     [zoster-rec, zoster-live-s] (the doses-given SAFEST_SERIES dropped by
//     part 1; z1 lies in the look-back window).
//   - zoster-live-s limited: zoster-rec is left, so the live candidate is
//     dropped from S4b's conclusions as well as from the merge: criterion
//     7's 🔴 {2, 2026-02-07, 2026-03-10, 2026-03-17} [zoster-rec]
//     [zoster-recombinant] [LIVE_VACCINE_BEFORE_PREGNANCY].
//   - Not pregnant (as on main), both variants: ⚪ [SAFEST_SERIES{zoster-rec,
//     zoster-live-s}, CHECK_PRODUCT_NAME], seriesUsed [zoster-rec,
//     zoster-live-s].
//
// Pins "a non-live candidate at k that is not out of age" in the drop
// trigger (without it the first variant drops zoster-live-s and gives
// outOfAge [OUT_OF_AGE] [zoster-rec]) and S4b's conclusions skipping the
// dropped candidates (without it the second variant gives ⚪
// [CHECK_PRODUCT_NAME]).
func TestPregnantOutOfAgeAtK(t *testing.T) {
	t.Parallel()
	limited := func(id string) *engine.Engine {
		return ruleVariant(t, recomputeFixture, func(s *ruleset.Snapshot) {
			recomputeSeries(t, s, id).MaxAgeComplete = spanOf(t, "P436M")
		})
	}
	recLimited, liveLimited := limited("zoster-rec"), limited("zoster-live-s")
	both := []string{"zoster-rec", "zoster-live-s"}
	cpn := engine.Reason{Code: engine.ReasonCheckProductName}
	overdue := at(t, "zoster", engine.BucketOverdue, nextDose(t, 2, "2026-02-07", "2026-03-10", "2026-03-17"), []string{"zoster-rec"}, false, liveBefore)
	overdue.Products = []string{"zoster-recombinant"}
	in := goldenInput(t, dgName)
	for _, c := range []struct {
		name string
		e    *engine.Engine
		in   engine.Input
		want engine.Assessment
	}{
		{"non-live limited, pregnant", recLimited, in, unknownAt("zoster", both, false, cpn, liveBefore)},
		{"live limited, pregnant", liveLimited, in, overdue},
		{"non-live limited, not pregnant", recLimited, notPregnantIn(in), unknownAt("zoster", both, false, zosterSafest, cpn)},
		{"live limited, not pregnant", liveLimited, notPregnantIn(in), unknownAt("zoster", both, false, zosterSafest, cpn)},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			checkAssessment(t, pick(t, historyOutput(t, c.e, c.in), "zoster"), c.want)
		})
	}
}

// TestPregnantImpreciseBirthDrop (issue #64 part 2 acceptance 6 (b) "at
// every evaluated birth date" and 9) on illustrative-pregnancy-recompute
// with dgName's profile, pregnant, and an imprecise birth, so step 4
// compares the ends.
//   - Birth 1990 (year), z1 [zoster] with no product 2026-01-10, a series
//     suspension of zoster-live-s: z1 is past 18y at every date, so both
//     ends are criterion 7's 🔴 {2, 2026-02-07, 2026-03-10, 2026-03-17}
//     with zoster-live-s dropped. Layer 3 reads the series of every end
//     without the dropped ones, so the suspension does not suspend the
//     item: 🔴 [zoster-rec] [zoster-recombinant]
//     [LIVE_VACCINE_BEFORE_PREGNANCY], estimated. Not pregnant (as on
//     main): ⚪ [SAFEST_SERIES, SUSPENDED], seriesUsed [zoster-rec,
//     zoster-live-s], estimated.
//   - Birth 2008 (year), z1 with no product 2026-03-01: at 2008-01-01 z1 is
//     past 18y (k = 2), at 2008-12-31 it is before 18y, DOSE_INVALID{minAge}
//     in both series (k = 1), so the ends disagree: ⚪
//     [BIRTH_DATE_IMPRECISE{birthMonth}, DOSE_INVALID{minAge, z1, 1},
//     LIVE_VACCINE_BEFORE_PREGNANCY]. Its seriesUsed is the later end's
//     without the live candidate it dropped (zoster-rec is at k = 1 there
//     and not out of age): [zoster-rec]. Not pregnant (as on main):
//     [SAFEST_SERIES, BIRTH_DATE_IMPRECISE{birthMonth}, DOSE_INVALID],
//     seriesUsed [zoster-rec, zoster-live-s].
//
// Pins step 4 reading the ends' series without the dropped candidates for
// layer 3 (without it the first case gives ⚪ [SUSPENDED]) and the ⚪
// result keeping the later end's drop (without it the second case's
// seriesUsed is [zoster-rec, zoster-live-s]).
func TestPregnantImpreciseBirthDrop(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, recomputeFixture)
	birth := func(in engine.Input, year string) engine.Input {
		in.Profile.Birth = engine.RecalledDate{Value: year, Precision: engine.Year}
		return in
	}
	suspendedIn := birth(suspendSeries(goldenInput(t, dgName), "zoster-live-s"), "1990")
	disagreeIn := birth(withZoster(goldenInput(t, dgName), "", "2026-03-01"), "2008")
	both := []string{"zoster-rec", "zoster-live-s"}
	overdue := at(t, "zoster", engine.BucketOverdue, nextDose(t, 2, "2026-02-07", "2026-03-10", "2026-03-17"), []string{"zoster-rec"}, true, liveBefore)
	overdue.Products = []string{"zoster-recombinant"}
	imprecise := engine.Reason{Code: engine.ReasonBirthDateImprecise, Params: engine.ReasonParams{Hint: engine.HintBirthMonth}}
	invalid := engine.Reason{Code: engine.ReasonDoseInvalid, Params: engine.ReasonParams{Checks: []engine.Check{engine.CheckMinAge}, Dose: "z1", Number: 1}}
	for _, c := range []struct {
		name string
		in   engine.Input
		want engine.Assessment
	}{
		{"live series suspended, pregnant", suspendedIn, overdue},
		{"live series suspended, not pregnant", notPregnantIn(suspendedIn), unknownAt("zoster", both, true, zosterSafest, suspended)},
		{"ends disagree, pregnant", disagreeIn, unknownAt("zoster", []string{"zoster-rec"}, true, imprecise, invalid, liveBefore)},
		{"ends disagree, not pregnant", notPregnantIn(disagreeIn), unknownAt("zoster", both, true, zosterSafest, imprecise, invalid)},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			checkAssessment(t, pick(t, historyOutput(t, e, c.in), "zoster"), c.want)
		})
	}
}

// TestPregnantNonLiveOffersNoProduct (issue #64 part 2 acceptance 6 (c),
// P1) on two variants of illustrative-pregnancy-recompute in which the
// non-live zoster series offers no product, so the only product that can be
// given is zoster-live:
//   - generic: zoster-recombinant is removed and zoster-rec has no product,
//     while zoster-live has its own series, so the generic series offers
//     none (no generic product);
//   - retired: zoster-recombinant is retired, so zoster-rec offers none
//     (a record with no product still has it as a candidate).
//
// A candidate that offers no non-live product is not a non-live candidate
// left (D2), so the live candidates are not dropped and the result is
// main's: zoster-live-s's next dose, a live item, pregnancyDeferred
// [PREGNANCY_DEFERRED], after LIVE_VACCINE_BEFORE_PREGNANCY with doses given
// (z1 lies in the look-back window).
//   - Generic, e2Name's input (no dose) and dgName's input (z1 with no
//     product 2026-01-10): seriesUsed [zoster-rec, zoster-live-s].
//   - Retired, dgName's input: seriesUsed [zoster-rec, zoster-live-s].
//   - Retired, e2Name's input: the no-dose choice holds zoster-live-s only,
//     seriesUsed [zoster-live-s] (a guard: it passes without the rule).
//
// Pins the trigger reading the products a non-live candidate offers in the
// no-dose pass and with doses given (without it each of the first three
// gives a bare 🔴 with seriesUsed [zoster-rec] and no product).
func TestPregnantNonLiveOffersNoProduct(t *testing.T) {
	t.Parallel()
	generic := ruleVariant(t, recomputeFixture, func(s *ruleset.Snapshot) {
		s.Products = slices.DeleteFunc(s.Products, func(p ruleset.Product) bool { return p.ID == "zoster-recombinant" })
		recomputeSeries(t, s, "zoster-rec").Product = nil
	})
	retired := ruleVariant(t, recomputeFixture, func(s *ruleset.Snapshot) {
		i := slices.IndexFunc(s.Products, func(p ruleset.Product) bool { return p.ID == "zoster-recombinant" })
		s.Products[i].Retired = true
	})
	deferred := func(used ...string) engine.Assessment {
		return engine.Assessment{Disease: "zoster", Block: engine.BlockPregnancyDeferred, SeriesUsed: used,
			Reasons: []engine.Reason{{Code: engine.ReasonPregnancyDeferred}}}
	}
	given := deferred("zoster-rec", "zoster-live-s")
	given.Reasons = []engine.Reason{liveBefore, {Code: engine.ReasonPregnancyDeferred}}
	for _, c := range []struct {
		name string
		e    *engine.Engine
		in   engine.Input
		want engine.Assessment
	}{
		{"generic, no dose", generic, goldenInput(t, e2Name), deferred("zoster-rec", "zoster-live-s")},
		{"generic, doses given", generic, goldenInput(t, dgName), given},
		{"retired, doses given", retired, goldenInput(t, dgName), given},
		{"retired, no dose", retired, goldenInput(t, e2Name), deferred("zoster-live-s")},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			checkAssessment(t, pick(t, historyOutput(t, c.e, c.in), "zoster"), c.want)
		})
	}
}
