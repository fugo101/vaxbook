package engine_test

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/fugo101/vaxbook/engine"
	"github.com/fugo101/vaxbook/ruleset"
)

// liveProducts returns the IDs of the products s marks live.
func liveProducts(s *ruleset.Snapshot) map[string]bool {
	out := map[string]bool{}
	for _, p := range s.Products {
		if p.Live {
			out[p.ID] = true
		}
	}
	return out
}

// liveSeries returns the IDs of the series of s whose product s marks live:
// a series that offers only live products. A generic series (no product)
// is never one, as a generic SAFEST_SERIES candidate stays (PR #51).
func liveSeries(s *ruleset.Snapshot) map[string]bool {
	live := liveProducts(s)
	out := map[string]bool{}
	for _, sr := range s.Series {
		if sr.Product != nil && live[*sr.Product] {
			out[sr.ID] = true
		}
	}
	return out
}

// namesLive returns a description of the first reason of a that names a
// live product or series (issue #64 part 1): a candidate whose product is
// in live (SAFEST_SERIES, AGE_AT_START_UNCERTAIN, or any code with
// candidates), or an ALTERNATIVE_PLANS whose series is in series; "" when
// there is none. Masked reasons count.
func namesLive(a engine.Assessment, live, series map[string]bool) string {
	for _, r := range a.Reasons {
		if slices.ContainsFunc(r.Params.Candidates, func(c engine.SeriesRef) bool { return live[c.Product] }) {
			return fmt.Sprintf("%s names a live candidate: %+v", r.Code, r.Params.Candidates)
		}
		if r.Code == engine.ReasonAlternativePlans && series[r.Params.Series] {
			return fmt.Sprintf("ALTERNATIVE_PLANS names the live series %s", r.Params.Series)
		}
	}
	return ""
}

// repeatedReason returns the first reason of a whose code and params repeat
// an earlier reason of a (pr51:6), or nil.
func repeatedReason(a engine.Assessment) *engine.Reason {
	for i, r := range a.Reasons {
		if slices.ContainsFunc(a.Reasons[:i], func(x engine.Reason) bool { return reflect.DeepEqual(x, r) }) {
			return &a.Reasons[i]
		}
	}
	return nil
}

// randomPregnancy draws the pregnancy flag of TestPropertyNoLiveProductWhilePregnant
// at today: pregnant 60%, with dueDate in [today − 4m, today + 10m] and
// setAt in [dueDate − 10m, min(today, dueDate)]; planning 25%; absent 15%.
func randomPregnancy(rng *rand.Rand, today engine.Date) *engine.Pregnancy {
	switch n := rng.IntN(100); {
	case n < 60:
		due := randomDay(rng, today.AddMonths(-4), today.AddMonths(10))
		hi := today
		if due.Before(hi) {
			hi = due
		}
		return &engine.Pregnancy{Status: engine.PregnancyPregnant, DueDate: due, SetAt: randomDay(rng, due.AddMonths(-10), hi)}
	case n < 85:
		return &engine.Pregnancy{Status: engine.PregnancyPlanning}
	}
	return nil
}

// TestPropertyNoLiveProductWhilePregnant (issue #18, issue #19 In scope 4.5;
// SAD §5.7 "No live product while pregnant"): while the profile is pregnant
// at today (pregnant and today ≤ dueDate), no assessment's products holds a
// product the snapshot marks live, and no reason names one (SAD §5.3 step
// 10 "Pregnancy"; issue #64 part 1): no candidate of any reason
// (SAFEST_SERIES, AGE_AT_START_UNCERTAIN) has a live product, no
// ALTERNATIVE_PLANS names a series whose product is live (liveSeries), and
// no reason repeats another (pr51:6). Whenever an assessment lists a
// product, its seriesUsed names no live series (issue #64 part 2, Default
// D6: a listed product shows that the recompute without live candidates
// ran). The pregnant input's output is deterministic: a repeated
// evaluation, and the same input with its records and the diseases within
// each record shuffled, give the same bytes (issue #64 part 2 acceptance
// 11). It runs on every fixture whose snapshot has a live product, on randomInput with a flag of randomPregnancy, base
// being the same input with no flag, and so runs checkAssessmentShape's
// pregnancy allowances on generated inputs (#50).
//
// Companion checks (beyond #18's wording): pregnancyDeferred appears only
// while pregnant, and only where base's assessment is 🔴, 🟠 or 🟡 with
// non-empty products that are all live; and when not pregnant at today
// (postpartum, planning or absent), every assessment's bucket or block,
// nextDose and products equal base's.
//
// Counters: a pregnant draw whose base listed a live product (the removal
// ran), a pregnant draw whose base named a live product or series in a
// reason (the reason filter ran), a pregnant draw that lists a product
// where base's seriesUsed names a live series (the recompute ran), pregnancyDeferred, inPregnancy, POSTPARTUM_ASK_DOCTOR,
// LIVE_VACCINE_BEFORE_PREGNANCY and PRE_PREGNANCY.
func TestPropertyNoLiveProductWhilePregnant(t *testing.T) {
	t.Parallel()
	want := []string{
		"illustrative-max-age", "illustrative-pregnancy", "illustrative-products", "illustrative-switch",
		"minimal-retired-product", "illustrative-max-age~catch-up", "illustrative-max-age~windows",
		"illustrative-pregnancy-candidates", "illustrative-pregnancy-recompute",
	}
	var fxs []fixture
	var names []string
	for _, fx := range fixtures(t) {
		if len(liveProducts(fx.snap)) > 0 {
			fxs = append(fxs, fx)
			names = append(names, fx.name)
		}
	}
	if !slices.Equal(slices.Sorted(slices.Values(names)), slices.Sorted(slices.Values(want))) {
		t.Fatalf("fixtures with a live product %v, want %v", names, want)
	}
	counts := map[string]int{}
	for _, fx := range fxs {
		live, series := liveProducts(fx.snap), liveSeries(fx.snap)
		rng := rand.New(rand.NewPCG(19, uint64(len(fx.name))))
		// A separate source for the shuffles keeps rng's draws as they were.
		shuffle := rand.New(rand.NewPCG(23, uint64(len(fx.name))))
		isLive := func(id string) bool { return series[id] }
		for range propertyRuns {
			base := randomInput(t, rng, fx.snap)
			in := cloneProfileInput(base)
			in.Profile.Pregnancy = randomPregnancy(rng, in.Today)
			pregnant := in.Profile.Pregnancy != nil && in.Profile.Pregnancy.Status == engine.PregnancyPregnant &&
				!in.Today.After(in.Profile.Pregnancy.DueDate)
			outBase, _ := evaluate(t, fx.engine, base)
			out, first := evaluate(t, fx.engine, in)
			if pregnant {
				if _, again := evaluate(t, fx.engine, in); !bytes.Equal(first, again) {
					t.Fatalf("%s: two evaluations of a pregnant input differ:\n%s\n%s", fx.name, first, again)
				}
				shuffled := cloneProfileInput(in)
				shuffle.Shuffle(len(shuffled.Doses), func(i, j int) {
					shuffled.Doses[i], shuffled.Doses[j] = shuffled.Doses[j], shuffled.Doses[i]
				})
				for _, r := range shuffled.Doses {
					shuffle.Shuffle(len(r.Diseases), func(i, j int) { r.Diseases[i], r.Diseases[j] = r.Diseases[j], r.Diseases[i] })
				}
				if _, b := evaluate(t, fx.engine, shuffled); !bytes.Equal(first, b) {
					t.Fatalf("%s: record order changed the output of a pregnant input:\n%s\n%s", fx.name, first, b)
				}
			}
			for i, b := range out.Assessments {
				a := outBase.Assessments[i]
				checkAssessmentShape(t, fx.name, a)
				checkAssessmentShape(t, fx.name, b)
				fail := func(what string) {
					t.Helper()
					t.Fatalf("%s %s: %s\n  base %+v\n  got  %+v\n  (input %+v, pregnancy %+v)", fx.name, b.Disease, what, a, b, in, in.Profile.Pregnancy)
				}
				baseLive := slices.ContainsFunc(a.Products, func(p string) bool { return live[p] })
				allLive := len(a.Products) > 0 && !slices.ContainsFunc(a.Products, func(p string) bool { return !live[p] })
				if pregnant && slices.ContainsFunc(b.Products, func(p string) bool { return live[p] }) {
					fail("a live product is listed while pregnant")
				}
				if what := namesLive(b, live, series); pregnant && what != "" {
					fail(what + " while pregnant")
				}
				if r := repeatedReason(b); pregnant && r != nil {
					fail(fmt.Sprintf("the reason %+v is listed twice while pregnant", *r))
				}
				if pregnant && len(b.Products) > 0 && slices.ContainsFunc(b.SeriesUsed, isLive) {
					fail("seriesUsed names a live series while a product is listed")
				}
				if b.Block == engine.BlockPregnancyDeferred {
					switch {
					case !pregnant:
						fail("pregnancyDeferred while not pregnant")
					case !allLive || a.Bucket != engine.BucketOverdue && a.Bucket != engine.BucketDue && a.Bucket != engine.BucketUpcoming:
						fail("pregnancyDeferred where base is not 🔴, 🟠 or 🟡 with products all live")
					}
				}
				if !pregnant && (a.Bucket != b.Bucket || a.Block != b.Block || !reflect.DeepEqual(a.NextDose, b.NextDose) ||
					!slices.Equal(a.Products, b.Products)) {
					fail("not pregnant at today, but the bucket, block, next dose or products differ from base's")
				}

				if pregnant && baseLive {
					counts["pregnant, base listed a live product"]++
				}
				if pregnant && len(b.Products) > 0 && slices.ContainsFunc(a.SeriesUsed, isLive) {
					counts["pregnant, products listed, base seriesUsed names a live series"]++
				}
				if pregnant && namesLive(a, live, series) != "" {
					counts["pregnant, base named a live product or series in a reason"]++
				}
				switch b.Block {
				case engine.BlockPregnancyDeferred:
					counts["pregnancyDeferred"]++
				case engine.BlockInPregnancy:
					counts["inPregnancy"]++
				}
				for _, c := range []engine.ReasonCode{engine.ReasonPostpartumAskDoctor, engine.ReasonLiveVaccineBeforePregnancy, engine.ReasonPrePregnancy} {
					if hasCode(b, c) {
						counts[string(c)]++
					}
				}
			}
		}
	}
	requireCounters(t, counts,
		"pregnant, base listed a live product",
		"pregnant, products listed, base seriesUsed names a live series",
		"pregnant, base named a live product or series in a reason",
		"pregnancyDeferred",
		"inPregnancy",
		string(engine.ReasonPostpartumAskDoctor),
		string(engine.ReasonLiveVaccineBeforePregnancy),
		string(engine.ReasonPrePregnancy),
	)
}
