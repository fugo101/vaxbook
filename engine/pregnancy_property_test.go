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
// setAt in [dueDate − 14m, min(today, dueDate)], so also before dueDate −
// 10m, where the look-back starts at the latest (issue #117); planning 25%;
// absent 15%.
func randomPregnancy(rng *rand.Rand, today engine.Date) *engine.Pregnancy {
	switch n := rng.IntN(100); {
	case n < 60:
		due := randomDay(rng, today.AddMonths(-4), today.AddMonths(10))
		hi := today
		if due.Before(hi) {
			hi = due
		}
		return &engine.Pregnancy{Status: engine.PregnancyPregnant, DueDate: due, SetAt: randomDay(rng, due.AddMonths(-14), hi)}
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
// 11). It runs on every fixture whose snapshot has a live product, on
// randomInput with a flag of randomPregnancy, base being the same input with
// no flag, and so runs checkAssessmentShape's pregnancy allowances on
// generated inputs (#50).
//
// Companion checks (beyond #18's wording): pregnancyDeferred appears only
// while pregnant, and only where base's assessment is 🔴, 🟠 or 🟡 with
// non-empty products that are all live; and when not pregnant at today
// (postpartum, planning or absent), every assessment's bucket or block,
// nextDose and products equal base's.
//
// After the random draws, one fixed input runs the same clauses on
// liveRetiredTrio, where removing the live candidate makes two SAFEST_SERIES
// equal, so that noLiveCandidates drops the repeat (issue #86).
//
// Counters: a pregnant draw whose base listed a live product (the removal
// ran); a pregnant draw that lists a product where base's seriesUsed names
// a live series (the recompute ran); a pregnant draw whose base
// SAFEST_SERIES, ALTERNATIVE_PLANS or AGE_AT_START_UNCERTAIN names a live
// product or series, one counter per code (the reason filter ran on that
// code; issue #86); a pregnant draw whose base reasons, with the live
// candidates removed as noLiveCandidates removes them (withoutLive), repeat
// a reason (the dedupe ran; the fixed input); pregnancyDeferred,
// inPregnancy, POSTPARTUM_ASK_DOCTOR, LIVE_VACCINE_BEFORE_PREGNANCY and
// PRE_PREGNANCY.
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
	// check runs the clauses on base and its pregnant input in. shuffle
	// draws the record and disease order of the determinism clause.
	check := func(fx fixture, shuffle *rand.Rand, base, in engine.Input) {
		t.Helper()
		live, series := liveProducts(fx.snap), liveSeries(fx.snap)
		isLive := func(id string) bool { return series[id] }
		pregnant := in.Profile.Pregnancy != nil && in.Profile.Pregnancy.Status == engine.PregnancyPregnant &&
			!in.Today.After(in.Profile.Pregnancy.DueDate)
		outBase, _ := evaluate(t, fx.engine, fx.snap, base)
		out, first := evaluate(t, fx.engine, fx.snap, in)
		if pregnant {
			if _, again := evaluate(t, fx.engine, fx.snap, in); !bytes.Equal(first, again) {
				t.Fatalf("%s: two evaluations of a pregnant input differ:\n%s\n%s", fx.name, first, again)
			}
			shuffled := cloneProfileInput(in)
			shuffle.Shuffle(len(shuffled.Doses), func(i, j int) {
				shuffled.Doses[i], shuffled.Doses[j] = shuffled.Doses[j], shuffled.Doses[i]
			})
			for _, r := range shuffled.Doses {
				shuffle.Shuffle(len(r.Diseases), func(i, j int) { r.Diseases[i], r.Diseases[j] = r.Diseases[j], r.Diseases[i] })
			}
			if _, b := evaluate(t, fx.engine, fx.snap, shuffled); !bytes.Equal(first, b) {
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
			if pregnant {
				for _, c := range []engine.ReasonCode{engine.ReasonSafestSeries, engine.ReasonAlternativePlans, engine.ReasonAgeAtStartUncertain} {
					if slices.ContainsFunc(reasonsWith(a, c), func(r engine.Reason) bool {
						return namesLive(engine.Assessment{Reasons: []engine.Reason{r}}, live, series) != ""
					}) {
						counts["pregnant, base "+string(c)+" names a live product or series"]++
					}
				}
				if repeatedReason(engine.Assessment{Reasons: withoutLive(a.Reasons, live, series)}) != nil {
					counts["pregnant, base reasons repeat once the live candidates are removed"]++
				}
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
	for _, fx := range fxs {
		rng := rand.New(rand.NewPCG(19, uint64(len(fx.name))))
		// A separate source for the shuffles keeps rng's draws as they were.
		shuffle := rand.New(rand.NewPCG(23, uint64(len(fx.name))))
		for range propertyRuns {
			base := randomInput(t, rng, fx.snap)
			in := cloneProfileInput(base)
			in.Profile.Pregnancy = randomPregnancy(rng, in.Today)
			check(fx, shuffle, base, in)
		}
	}
	// The dedupe input (issue #86): no record, birth 1996, today
	// 2026-07-01, on liveRetiredTrio. At the older birth end (age 30.5)
	// mmr-old-s's bracket is closed: SAFEST_SERIES {measles-a-s,
	// measles-b-s}; at the later end (29.5) it is open: SAFEST_SERIES
	// {measles-a-s, measles-b-s, mmr-old-s}, the merged due date is birth +
	// 359 months and the ends disagree, so the ⚪ lists both. Every
	// candidate is retired, so none offers a non-live product and the
	// recompute keeps the live one; the live removal turns the second into
	// the first.
	trio := ruleVariant(t, "illustrative-pregnancy", liveRetiredTrio(t))
	trioSnap := loadSnapshot(t, "illustrative-pregnancy")
	liveRetiredTrio(t)(trioSnap)
	base := engine.Input{Today: mustDate(t, "2026-07-01"), Profile: engine.Profile{Birth: engine.RecalledDate{Value: "1996", Precision: engine.Year}}}
	in := cloneProfileInput(base)
	in.Profile.Pregnancy = &engine.Pregnancy{Status: engine.PregnancyPregnant, DueDate: mustDate(t, "2026-12-01"), SetAt: mustDate(t, "2026-05-01")}
	check(fixture{name: "illustrative-pregnancy~live-retired-trio", snap: trioSnap, engine: trio}, rand.New(rand.NewPCG(23, 86)), base, in)
	requireCounters(t, counts,
		"pregnant, base listed a live product",
		"pregnant, products listed, base seriesUsed names a live series",
		"pregnant, base SAFEST_SERIES names a live product or series",
		"pregnant, base ALTERNATIVE_PLANS names a live product or series",
		"pregnant, base AGE_AT_START_UNCERTAIN names a live product or series",
		"pregnant, base reasons repeat once the live candidates are removed",
		"pregnancyDeferred",
		"inPregnancy",
		string(engine.ReasonPostpartumAskDoctor),
		string(engine.ReasonLiveVaccineBeforePregnancy),
		string(engine.ReasonPrePregnancy),
	)
}

// TestPropertyLateFlagKeepsLookBack (issue #117; SAD §5.7 "Late pregnant
// flag"): while pregnant, turning the flag on late never hides a live dose.
// With start = min(dueDate − 10 months, today), the output has the same bytes
// for setAt on start and for any later setAt, days after today included; and a
// setAt earlier than start only adds LIVE_VACCINE_BEFORE_PREGNANCY, everything
// else staying the same. It runs on every fixture whose snapshot has a live
// product, on randomInput with dueDate in [today, today + 11 months], so that
// dueDate − 10 months is sometimes after today.
//
// Counters: a late setAt whose own window (setAt, at most today, − 3 months)
// starts after every record of a disease that has the note, so a look-back from
// setAt alone would lose it; and an earlier setAt that adds the note.
func TestPropertyLateFlagKeepsLookBack(t *testing.T) {
	t.Parallel()
	counts := map[string]int{}
	for _, fx := range fixtures(t) {
		if len(liveProducts(fx.snap)) == 0 {
			continue
		}
		rng := rand.New(rand.NewPCG(117, uint64(len(fx.name))))
		for range propertyRuns {
			in := randomInput(t, rng, fx.snap)
			due := randomDay(rng, in.Today, in.Today.AddMonths(11))
			start := due.AddMonths(-10)
			if start.After(in.Today) {
				start = in.Today
			}
			late, early := randomDay(rng, start, in.Today.AddMonths(2)), randomDay(rng, start.AddMonths(-24), start)
			run := func(setAt engine.Date) (engine.Output, []byte) {
				t.Helper()
				flagged := cloneProfileInput(in)
				flagged.Profile.Pregnancy = &engine.Pregnancy{Status: engine.PregnancyPregnant, DueDate: due, SetAt: setAt}
				return evaluate(t, fx.engine, fx.snap, flagged)
			}
			out, want := run(start)
			if _, got := run(late); !bytes.Equal(got, want) {
				t.Fatalf("%s: dueDate %v: setAt %v and %v differ:\n%s\n%s\n(input %+v)", fx.name, due, start, late, want, got, in)
			}
			outEarly, _ := run(early)
			lateLo := late
			if lateLo.After(in.Today) {
				lateLo = in.Today
			}
			lateLo = lateLo.AddMonths(-3)
			for i, a := range out.Assessments {
				b := outEarly.Assessments[i]
				has, hasEarly := hasCode(a, engine.ReasonLiveVaccineBeforePregnancy), hasCode(b, engine.ReasonLiveVaccineBeforePregnancy)
				rest := func(a engine.Assessment) engine.Assessment {
					a.Reasons = slices.DeleteFunc(slices.Clone(a.Reasons), func(r engine.Reason) bool { return r.Code == engine.ReasonLiveVaccineBeforePregnancy })
					if len(a.Reasons) == 0 {
						a.Reasons = nil
					}
					return a
				}
				if has && !hasEarly || !reflect.DeepEqual(rest(a), rest(b)) {
					t.Fatalf("%s %s: dueDate %v: setAt %v gives\n  %+v\nand the earlier %v gives\n  %+v\n(input %+v)", fx.name, a.Disease, due, start, a, early, b, in)
				}
				if hasEarly && !has {
					counts["an earlier setAt adds the note"]++
				}
				if has && !slices.ContainsFunc(in.Doses, func(d engine.DoseRecord) bool {
					_, hi, dated := testPeriod(d.Date, in.Today)
					return slices.Contains(d.Diseases, a.Disease) && (!dated || !hi.Before(lateLo))
				}) {
					counts["the note needs the look-back from dueDate"]++
				}
			}
		}
	}
	requireCounters(t, counts, "an earlier setAt adds the note", "the note needs the look-back from dueDate")
}

// TestPropertyUnsettledProductKeepsPregnancyNote (issue #162, SAD §5.7
// "Unsettled product in pregnancy") compares one random dose with no product
// against the same dose with a product absent from the snapshot or a non-live
// product that does not list the disease. Both changes preserve the note.
// The absent product stops the walk and gives UNKNOWN_PRODUCT before the note.
func TestPropertyUnsettledProductKeepsPregnancyNote(t *testing.T) {
	t.Parallel()
	counts := map[string]int{}
	missing := unknownProductID
	for _, fx := range fixtures(t) {
		if len(liveProducts(fx.snap)) == 0 {
			continue
		}
		rng := rand.New(rand.NewPCG(162, uint64(len(fx.name))))
		for range propertyRuns {
			in := randomInput(t, rng, fx.snap)
			if len(in.Doses) == 0 {
				continue
			}
			in.Doses = in.Doses[:1]
			in.Doses[0].Product, in.Doses[0].FreeProduct = nil, nil
			due := randomDay(rng, in.Today, in.Today.AddMonths(10))
			in.Profile.Pregnancy = &engine.Pregnancy{
				Status: engine.PregnancyPregnant, DueDate: due, SetAt: randomDay(rng, due.AddMonths(-14), in.Today),
			}
			base, _ := evaluate(t, fx.engine, fx.snap, in)
			in.Doses[0].Product = &missing
			absent, _ := evaluate(t, fx.engine, fx.snap, in)
			for i, a := range base.Assessments {
				if !hasCode(a, engine.ReasonLiveVaccineBeforePregnancy) {
					continue
				}
				b := absent.Assessments[i]
				if !hasCode(b, engine.ReasonLiveVaccineBeforePregnancy) || b.Reasons[0].Code != engine.ReasonUnknownProduct {
					t.Fatalf("%s %s: missing product gave %+v (input %+v)", fx.name, a.Disease, b, in)
				}
				counts["missing catalog product keeps the note"]++
				j := slices.IndexFunc(fx.snap.Products, func(p ruleset.Product) bool {
					return !p.Live && !slices.Contains(p.Diseases, a.Disease)
				})
				if j < 0 {
					continue
				}
				in.Doses[0].Product = &fx.snap.Products[j].ID
				unlisted, _ := evaluate(t, fx.engine, fx.snap, in)
				if b := unlisted.Assessments[i]; !hasCode(b, engine.ReasonLiveVaccineBeforePregnancy) {
					t.Fatalf("%s %s: unlisted product gave %+v (input %+v)", fx.name, a.Disease, b, in)
				}
				counts["unlisted non-live product keeps the note"]++
			}
		}
	}
	requireCounters(t, counts, "missing catalog product keeps the note", "unlisted non-live product keeps the note")
}

// withoutLive returns reasons as noLiveCandidates leaves them before its
// dedupe, read from the test's own live sets: each live candidate of
// SAFEST_SERIES and AGE_AT_START_UNCERTAIN removed, the reason dropped
// when fewer than two are left, and ALTERNATIVE_PLANS of a live series
// dropped.
func withoutLive(reasons []engine.Reason, live, series map[string]bool) []engine.Reason {
	var out []engine.Reason
	for _, r := range reasons {
		switch r.Code {
		case engine.ReasonSafestSeries, engine.ReasonAgeAtStartUncertain:
			r.Params.Candidates = slices.DeleteFunc(slices.Clone(r.Params.Candidates), func(c engine.SeriesRef) bool { return live[c.Product] })
			if len(r.Params.Candidates) < 2 {
				continue
			}
		case engine.ReasonAlternativePlans:
			if series[r.Params.Series] {
				continue
			}
		}
		out = append(out, r)
	}
	return out
}

// liveRetiredTrio gives measles of illustrative-pregnancy three series of
// retired products in place of measles-adult (issue #86): measles-a-s and
// measles-b-s of the non-live measles-a and measles-b, and mmr-old-s of
// the live mmr-old, with start-age bracket [18y, 30y) and dose 1
// recommended at birth + 359 months.
func liveRetiredTrio(t testing.TB) func(*ruleset.Snapshot) {
	return func(s *ruleset.Snapshot) {
		s.Products = append(s.Products,
			ruleset.Product{ID: "measles-a", Name: "measles-a", Diseases: []string{"measles"}, Retired: true},
			ruleset.Product{ID: "measles-b", Name: "measles-b", Diseases: []string{"measles"}, Retired: true},
			ruleset.Product{ID: "mmr-old", Name: "mmr-old", Diseases: []string{"measles"}, Live: true, Retired: true})
		i := slices.IndexFunc(s.Series, func(sr ruleset.Series) bool { return sr.ID == "measles-adult" })
		adult := s.Series[i]
		of := func(id, product string) ruleset.Series {
			sr := adult
			sr.ID, sr.Product = id, &product
			sr.Plans = []ruleset.Plan{{ID: adult.Plans[0].ID, Doses: slices.Clone(adult.Plans[0].Doses)}}
			return sr
		}
		old := of("mmr-old-s", "mmr-old")
		old.StartAge = &ruleset.StartAge{Min: *spanOf(t, "P18Y"), Max: spanOf(t, "P30Y")}
		old.Plans[0].Doses[0].Recommended.Offset = *spanOf(t, "P359M")
		s.Series = append(slices.Delete(slices.Clone(s.Series), i, i+1), of("measles-a-s", "measles-a"), of("measles-b-s", "measles-b"), old)
	}
}
