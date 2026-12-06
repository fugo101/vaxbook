package engine_test

import (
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
// product the snapshot marks live. It runs on every fixture whose snapshot
// has a live product, on randomInput with a flag of randomPregnancy, base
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
// ran), pregnancyDeferred, inPregnancy, POSTPARTUM_ASK_DOCTOR,
// LIVE_VACCINE_BEFORE_PREGNANCY and PRE_PREGNANCY.
func TestPropertyNoLiveProductWhilePregnant(t *testing.T) {
	t.Parallel()
	want := []string{
		"illustrative-max-age", "illustrative-pregnancy", "illustrative-products", "illustrative-switch",
		"minimal-retired-product", "illustrative-max-age~catch-up", "illustrative-max-age~windows",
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
		live := liveProducts(fx.snap)
		rng := rand.New(rand.NewPCG(19, uint64(len(fx.name))))
		for range propertyRuns {
			base := randomInput(t, rng, fx.snap)
			in := cloneProfileInput(base)
			in.Profile.Pregnancy = randomPregnancy(rng, in.Today)
			pregnant := in.Profile.Pregnancy != nil && in.Profile.Pregnancy.Status == engine.PregnancyPregnant &&
				!in.Today.After(in.Profile.Pregnancy.DueDate)
			outBase, _ := evaluate(t, fx.engine, base)
			out, _ := evaluate(t, fx.engine, in)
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
		"pregnancyDeferred",
		"inPregnancy",
		string(engine.ReasonPostpartumAskDoctor),
		string(engine.ReasonLiveVaccineBeforePregnancy),
		string(engine.ReasonPrePregnancy),
	)
}
