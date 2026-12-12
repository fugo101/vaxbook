package engine

import (
	"math"
	"slices"
	"strings"
)

// The later runs (SAD §5.3 step 7, EQ26, P1; issue #36, Q97 (b), Q104 (a),
// Q110 (a), Q112 (a)). Steps 3–9 run on the validity segment that contains
// today, but a dose given on a shown date from a later boundary B on falls
// under the series in effect that day. So a clean scheduled next dose is
// checked again against every later segment that starts by its overdue
// date: a run at each such B, with segment B's rules at the evaluation
// date B and the input facts as of today. When every run agrees on the
// next dose number, the result shows the dates that every day's rules
// accept; otherwise it is ⚪ RULE_CHANGE_PENDING. Today's own catch-up ⚪ is
// checked the same way, on its result before catch-up, and decided at the
// merged earliest date (PR #45 Q125 (a), Q128 (c)). Since issue #61 each
// run checks the extra-dose classification at B (Q152), and a booster
// uses its own equality check against the segment's booster rule with
// today's facts and dates (SAD §5.3 step 8, Q155).

// laterCfg turns the later runs on for one assess call: tl is the disease's
// timeline. onClean, when set, sees the overdue date of every evaluated
// birth date with a clean scheduled next dose before catch-up or a booster
// next dose, before any later run, and of the booster step 8 builds from
// the history (boosterOverHistory, issue #82), in both readings of step 2
// (twoReadings, issue #83); it is a test hook. assess sets
// noDose on its own copy when no dose of the disease is given, so the
// merged cap reads only the candidates of the shown products (PR #45 Q124
// (a), Q126 (a)). pregnant is set the same way: the profile is pregnant at
// today, so each run drops the live candidates as today's run does (issue
// #64 part 2, Q134 (a)). A nil *laterCfg runs none. It is a per-call value,
// so that concurrent evaluations share no state.
type laterCfg struct {
	tl       *diseaseTimeline
	onClean  func(Date)
	noDose   bool
	pregnant bool
}

// laterRun is one run of an evaluated birth date: today's (at = today, on
// today's model) or a later run at boundary at, on the model of the
// segment that starts there. r is its result of steps 5–9.
type laterRun struct {
	at Date
	dz diseaseModel
	r  endResult
}

// cleanNext reports whether r is a clean scheduled next dose: a next dose,
// not complete, no outOfAge block and no blocking reason (any bucket).
func cleanNext(r endResult) bool {
	return r.hasNext && !r.complete && r.block != BlockOutOfAge && r.bucket != BucketUnknown && !blocking(r.reasons)
}

// seriesAtK returns the run's candidate series at k, as indexes into its
// model's series, in rule-set order.
func (lr laterRun) seriesAtK() []int {
	out := make([]int, 0, len(lr.r.atK))
	for _, i := range lr.r.atK {
		out = append(out, lr.r.series[i])
	}
	return out
}

// preCap returns the run's next-dose dates before any cap, as merge derives
// them at the run's evaluation date: from each candidate at k's plans not
// past its limit (kept) when some candidate at k has a limit (conclude's
// capped path), with L_k and Lim the earliest over the candidates at k that
// count toward the cap (counts); else the as-walked dates, with no limit.
// Each date is the latest over every candidate at k (F05.3).
func (lr laterRun) preCap(products []string, narrowCap bool) (nd NextDose, lk, lim bound) {
	limited := slices.ContainsFunc(lr.r.atK, func(i int) bool { return lr.r.cands[i].limits.lim.present() })
	for j, i := range lr.r.atK {
		c := lr.r.cands[i]
		d := c.next.next
		if limited {
			d, _ = c.kept(lr.at)
			if lr.counts(i, products, narrowCap) {
				lk, lim = lk.min(c.limits.lk), lim.min(c.limits.lim)
			}
		}
		if j == 0 {
			nd = d
			continue
		}
		nd.Earliest = maxDate(nd.Earliest, d.Earliest)
		nd.Due = maxDate(nd.Due, d.Due)
		nd.Overdue = maxDate(nd.Overdue, d.Overdue)
	}
	return nd, lk, lim
}

// counts reports whether the run's candidate i (an index into r.cands)
// counts toward the merged cap, products being the merged products
// (narrow). With narrowCap (no dose of the disease given) it counts when no
// product is shown, when it offers no product at all (a retired product's
// series, or a generic series whose every product has a series of its own;
// Q126 (a)), or when it offers a shown product (Q124 (a)): a dose of a shown
// product falls under its own series or the generic series that offers it,
// never under a candidate whose products were all dropped. With a dose
// given every candidate at k counts, as in issue #36: the next dose may
// follow any of them.
func (lr laterRun) counts(i int, products []string, narrowCap bool) bool {
	if !narrowCap || len(products) == 0 {
		return true
	}
	own := lr.dz.productsFor([]int{lr.r.series[i]})
	return len(own) == 0 || slices.ContainsFunc(own, func(p string) bool { return slices.Contains(products, p) })
}

// runner returns the run at boundary B for each evaluated birth date,
// built once per B and kept for the assess call (issue #36 "The run at
// B"): steps 3 and 5–9 of the segment that starts at B, with B the
// evaluation date and today the facts date (Q104 (a)).
//
//   - If judging all records at B changes the certainly or possibly extra
//     records, the run cannot confirm today's next dose using the same
//     placements (issue #61, Q152). Otherwise the extraDose rules that
//     judged them at B are set on the run's result (endResult.extraRules),
//     so that a run that agrees passes them to layer 3 (issue #97, Q254).
//   - A segment with no series gives ⚪ NO_SERIES_IN_EFFECT, as assess's
//     step-3 test does.
//   - With doses, segment B's bracket choice by the age at dose 1
//     (byAgeAtDoseOne, with its strict and lenient walks for a dose with no
//     product, Q119, Q120) and segment B's evaluation, so its versions and
//     unknownProduct are segment B's (Q116). Its step-3 reasons are not
//     kept. Its booster rule uses the real today so seasonal and
//     treatAsDue dates remain anchored to the facts date (Q155).
//   - With no dose, segment B's noDoseResult at the evaluation date B. Its
//     choice reads the brackets open at B, and its candidates' dose-1
//     limits read segment B's brackets above (issue #46).
func (cfg *laterCfg) runner(arr placement, birth birthRange, today Date, all, doses []givenDose, implied bool, free []string) func(Date) func(birthEnd) endResult {
	memo := map[Date]func(birthEnd) endResult{}
	k0, p0, _ := cfg.tl.at(today).extraDoses(birth, today, today, all)
	keptIDs, possibleIDs := recordIDs(k0), recordIDs(p0)
	return func(B Date) func(birthEnd) endResult {
		if f, ok := memo[B]; ok {
			return f
		}
		dzB := cfg.tl.at(B)
		var f func(birthEnd) endResult
		kB, pB, appliedB := dzB.extraDoses(birth, today, B, all)
		switch {
		case !slices.Equal(recordIDs(kB), keptIDs) || !slices.Equal(recordIDs(pB), possibleIDs):
			f = func(birthEnd) endResult { return endResult{bucket: BucketUnknown} }
		case len(dzB.series) == 0:
			f = func(birthEnd) endResult {
				return endResult{bucket: BucketUnknown, reasons: []Reason{{Code: ReasonNoSeriesInEffect}}}
			}
		case len(doses) > 0:
			cands, _ := dzB.byAgeAtDoseOne(arr, dzB.candidates(doses, implied), birth, today)
			ev := dzB.evaluateAt(arr, cands, today, B, free, false)
			ev.unknownProduct = dzB.anyUnknownProduct(doses, implied)
			ev.pregnant = cfg.pregnant
			f = dzB.boosterAt(today, doses, arr.forLength(math.MaxInt), ev.at)
		default:
			f = func(b birthEnd) endResult { return dzB.noDoseResult(arr, b, today, B, cfg.pregnant) }
		}
		if len(appliedB) > 0 {
			run := f
			f = func(b birthEnd) endResult {
				r := run(b)
				r.extraRules = appliedB
				return r
			}
		}
		memo[B] = f
		return f
	}
}

// laterRuns is the post-step of res, the result of steps 5–9 at birth date
// b on dz, today's model (SAD §5.3 steps 7 and 8, issues #36 and #61).
// A booster next dose uses laterBooster (Q155). A series run follows
// S4c's catch-up and needs a clean scheduled next dose (cleanNext),
// with or without a birth date, so S4b's ⚪
// conclusions, outOfAge and an as-walked blocking result stay as they are.
// Today's own catch-up ⚪ (endResult.caught) is checked on its result before
// catch-up (endResult.uncaught) when that one is clean, and is then decided
// at F* (PR #45 Q125 (a)); with no boundary run it stays as S4c gave it.
//
// Boundaries. A run is made at each boundary B of the disease with today <
// B ≤ O, O being the overdue date after its cap of today's result before
// catch-up at first and then of the merged one: a run can move O later, so
// the loop repeats until no boundary is left in (today, O]. A run already
// made is kept. The series runs skip boundaries whose series and active
// extraDose rules are the same (diseaseTimeline.same, Q152): the dates do
// not change there, but the Q109 twins at B of the series that hold the
// result before B (today's, a joined run's or an earlier twin's, each with
// its A3 doubt series) produce the shown dates from B on, so they join
// laterSeries (diseaseTimeline.twins; issue #82, Q165, Q183). Booster
// checks use every boundary in (today, O] with today's O (Q155).
// Runs do not recurse.
//
// Merge. Every run must be a clean scheduled next dose, or a later run
// whose only blocking reason is its own catch-up (endResult.caught, Q110
// (a)), with today's next dose number k. Then, from today's result before
// catch-up:
//   - the result keeps today's candidates, seriesUsed and reasons up to its
//     cap reason (FIRST_DOSE_DATE_ASSUMED, ALTERNATIVE_PLANS);
//   - due and overdue are each the latest over the runs before any cap
//     (preCap), and the earliest date E* is the first day of the valid
//     suffix (Q112 (a)): with the runs in date order, e is today's E for
//     today's run and max(B, E_B) for the run at B; E* starts as the last
//     run's e, and while it equals the B of the run it came from and the
//     run before has e < B, it moves to that run's e;
//   - the products are today's that every later run's candidates at k also
//     offer on its segment's model (narrow), narrowed every round;
//   - L_k* and Lim* are the earliest over the runs' candidates at k: with a
//     dose of the disease given, over every one, as in issue #36; with none
//     (laterCfg.noDose), only over those that offer a product left by the
//     narrowing or no product at all (counts; Q124 (a), Q126 (a)). S4b's
//     switch runs on the merged dates with F* = max(today, E*) (capSwitch);
//     today's own cap reason is replaced by the merged one;
//   - the bucket is classify on the merged dates at today, neverRed when
//     the merged cap applies, with its ON_TRACK;
//   - with a birth date, S4c's catch-up test runs at F* on the run whose
//     segment holds F* (today's when F* is before every run's B, else the
//     run at the largest B ≤ F*): ⚪ CATCH_UP_ASK_DOCTOR or
//     BIRTH_DATE_IMPRECISE{fullBirthDate}, the merged dates and reasons
//     kept as masked ones, cap reason included (Q92). This also decides
//     today's own catch-up (Q125 (a)).
//
// Otherwise (a run that is ⚪ other than through its own catch-up, outOfAge,
// complete or at another k; F* past Lim*; no product left of a non-empty
// list; or an empty list today and a later run that offers a product, Q122
// (b)) the result is today's before catch-up, ⚪ with its block cleared,
// its dates masked and its reasons kept, and RULE_CHANGE_PENDING before a
// trailing ON_TRACK, else last. The later runs' own reasons are never
// copied. When today's result was caught and today's own F = max(today, E)
// is before the first boundary run, today's catch-up ⚪ stands instead, as
// S4c gave it (Q128 (c)). The two codes are never listed together.
//
// Every run made, its boundary and the candidate series it used, goes into
// the result's ranKey, which step 4 compares across the evaluated birth
// dates (Q123 (a)); a result whose catch-up ⚪ stands carries it too.
//
// Both the merged result and the Otherwise one carry the candidate series
// of every later run that joined and the series A3 removed in that run only
// because of the oldest birth date's limits (laterRun.seriesIDs; issue #82,
// Q190), and the twins of the skipped boundaries before the failing run
// (endResult.laterSeries; the failing run did not join), which layer 3
// reads besides seriesUsed (issue #53, Q131 (a); issue #82, Q165). A result
// with no run made carries the twins too. seriesUsed stays today's. Both
// also carry the extraDose rules step 2 applied at the B of every later run
// that joined (joinedRules, endResult.laterRules), which layer 3 reads as
// applied; the failing run adds none (issue #97, Q254, Q256). They also
// carry the earliest due date over today's run before catch-up, the
// joined runs and the shown one (endResult.earliestDue), which layers 6 and
// 7 read (issue #55).
//
// Per evaluated date it makes at most one run per boundary in (today, O],
// a constant of the snapshot, and runner builds each B's candidates once.
func (cfg *laterCfg) laterRuns(dz diseaseModel, today Date, b birthEnd, res endResult, runAt func(Date) func(birthEnd) endResult) endResult {
	if res.booster != "" && res.hasNext {
		if cfg.onClean != nil {
			cfg.onClean(res.next.Overdue)
		}
		return cfg.laterBooster(today, b, res, runAt)
	}
	pre := res // today's result before its own catch-up (Q125 (a))
	if res.caught {
		pre = *res.uncaught
	}
	if !cleanNext(pre) {
		return res
	}
	if cfg.onClean != nil {
		cfg.onClean(pre.next.Overdue)
	}
	tl := cfg.tl
	if len(tl.models) < 2 {
		return res
	}
	runs := []laterRun{{at: today, dz: dz, r: pre}}
	var ran []Date
	var keys []string
	// prev holds the IDs of the series that hold the result in the segment
	// before the next boundary (today's run, the last joined run or the
	// last skipped boundary's twins), and twins those of every skipped
	// boundary so far (issue #82, Q165, Q183).
	prev := runs[0].seriesIDs()
	var twins []string
	fail := func() endResult {
		out := res
		// Q128 (c): today's catch-up ⚪ stands when today's own F is before
		// the first boundary run (runs are made in date order), so a dose on
		// it falls under today's segment.
		if !res.caught || !maxDate(today, pre.next.Earliest).Before(ran[0]) {
			out = pre
			out.bucket, out.block = BucketUnknown, ""
			out.reasons = insertBeforeOnTrack(pre.reasons, Reason{Code: ReasonRuleChangePending})
		}
		out.later, out.ranAt, out.ranKey = runs[1:], ran, strings.Join(keys, ";")
		out.laterSeries, out.laterRules = joinedSeries(runs, twins), joinedRules(runs)
		out.earliestDue = earliestDue(out.next.Due, pre.next.Due, runs)
		return out
	}
	done := make([]bool, len(tl.starts))
	merged := pre
	var products []string
	for o := pre.next.Overdue; ; o = merged.next.Overdue {
		added := false
		for i := 1; i < len(tl.starts); i++ {
			B := tl.starts[i]
			if done[i] || !today.Before(B) || o.Before(B) {
				continue
			}
			done[i] = true
			if tl.same[i] {
				prev = tl.twins(i, prev)
				twins = append(twins, prev...)
				continue
			}
			added = true
			ran = append(ran, B)
			dzB := tl.at(B)
			r := runAt(B)(b)
			keys = append(keys, runKey(B, dzB, r.series))
			if !cleanNext(r) && !r.caught || r.k != pre.k {
				return fail()
			}
			// Runs are added in date order: a later round only reaches
			// boundaries past the previous O, which every earlier run is on
			// or before.
			runs = append(runs, laterRun{at: B, dz: dzB, r: r})
			prev = runs[len(runs)-1].seriesIDs()
		}
		if !added {
			break
		}
		// The products are narrowed every round, before the merge: with no
		// dose given they decide which candidates cap the dates, and the cap
		// moves O (Q124 (a)). Both of narrow's triggers only grow with the
		// runs, so failing in an earlier round gives the same result.
		var ok bool
		if products, ok = narrow(pre.products, runs); !ok {
			return fail()
		}
		if merged, ok = mergeRuns(today, pre, runs, products, cfg.noDose); !ok {
			return fail()
		}
	}
	if len(runs) == 1 {
		res.laterSeries = joinedSeries(runs, twins)
		return res
	}
	merged.products = products
	merged.later, merged.ranAt, merged.ranKey = runs[1:], ran, strings.Join(keys, ";")
	merged.laterSeries, merged.laterRules = joinedSeries(runs, twins), joinedRules(runs)
	merged.earliestDue = earliestDue(merged.next.Due, pre.next.Due, runs)
	if !b.known {
		return merged
	}
	f := maxDate(today, merged.next.Earliest)
	holder := runs[0]
	for _, lr := range runs[1:] {
		if !f.Before(lr.at) {
			holder = lr
		}
	}
	if ask, ok := catchUpAsk(f, b, holder.dz, holder.r.series, holder.r.atK, holder.r.doubt); ok {
		merged.bucket, merged.block = BucketUnknown, ""
		merged.reasons = insertBeforeOnTrack(merged.reasons, ask)
	}
	return merged
}

// laterBooster checks for the same booster number and dates at every
// boundary in (today, O] (issue #61, Q155). Equality keeps today's dates
// valid across the boundary where the successor takes effect.
//
// Each run that agrees gives layer 3 its booster rule as applied
// (endResult.laterRules), with the extraDose rules step 2 applied at its B
// (endResult.extraRules; issue #97, Q254), and its series
// (laterRun.seriesIDs: the candidates it used and its A3 doubt series, on
// segment B's model) in endResult.laterSeries: the shown dates were
// checked against them as a later version, so a suspension of that rule or
// series covers the booster (issue #82, Q166, Q190). The ⚪ of a failing
// check keeps those of the runs that agreed before it and not the failing
// run's, as the series runs' Otherwise result does (Q185). ranKey and
// earliestDue stay unset: the dates are today's (Q166).
func (cfg *laterCfg) laterBooster(today Date, b birthEnd, res endResult, runAt func(Date) func(birthEnd) endResult) endResult {
	tl := cfg.tl
	var rules, series []string
	for i := 1; i < len(tl.starts); i++ {
		B := tl.starts[i]
		if !today.Before(B) || res.next.Overdue.Before(B) {
			continue
		}
		r := runAt(B)(b)
		if r.booster == "" || !r.hasNext || r.next != res.next {
			res.bucket, res.block = BucketUnknown, ""
			res.reasons = append(slices.Clip(res.reasons), Reason{Code: ReasonRuleChangePending})
			break
		}
		rules = append(rules, r.booster)
		rules = append(rules, r.extraRules...)
		series = append(series, laterRun{at: B, dz: tl.models[i], r: r}.seriesIDs()...)
	}
	res.laterRules, res.laterSeries = sortedIDs(rules), sortedIDs(series)
	return res
}

// sortedIDs returns ids sorted in place without repeats, nil when empty, so
// that every ID list layer 3 reads is deterministic (issue #82).
func sortedIDs(ids []string) []string {
	if len(ids) == 0 {
		return nil
	}
	slices.Sort(ids)
	return slices.Clip(slices.Compact(ids))
}

// runKey encodes one later run for step 4's agreement key (Q123 (a)): its
// boundary B and the IDs of its candidate series on dzB, segment B's model.
func runKey(B Date, dzB diseaseModel, series []int) string {
	ids := make([]string, len(series))
	for j, c := range series {
		ids[j] = dzB.series[c].id
	}
	return B.String() + " " + strings.Join(ids, ",")
}

// joinedSeries returns twins, the IDs of the Q109 twins of the skipped
// boundaries (issue #82, Q165, Q183), and the series of the later runs in
// runs[1:] (runs[0] is today's run), each on its segment's model
// (laterRun.seriesIDs, its A3 doubt series included since issue #82,
// Q190), sorted without repeats; nil when there is none. Layer 3 reads
// them (issue #53, Q131 (a)): the shown dates are checked against those
// series, so a suspension of one covers the result. A live candidate a run
// dropped while pregnant is not one (endResult.used, issue #64 part 2).
func joinedSeries(runs []laterRun, twins []string) []string {
	ids := slices.Clone(twins)
	for _, lr := range runs[1:] {
		ids = append(ids, lr.seriesIDs()...)
	}
	return sortedIDs(ids)
}

// joinedRules returns the extraDose rules the later runs in runs[1:] (runs[0]
// is today's run) applied at their B (endResult.extraRules), sorted without
// repeats; nil when there is none. Layer 3 reads them as applied: a joined
// run confirmed today's next dose with the records those rules removed or
// made possibly extra at B, so the shown dates from B on rest on them
// (issue #97, Q254). A run that did not join decides nothing shown and
// adds none.
func joinedRules(runs []laterRun) []string {
	var ids []string
	for _, lr := range runs[1:] {
		ids = append(ids, lr.r.extraRules...)
	}
	return sortedIDs(ids)
}

// seriesIDs returns the IDs of the series layer 3 reads for the run, on
// its segment's model: its candidates without the live ones dropped while
// pregnant (endResult.used, Q131 (a)), then the series A3 removed there
// only because of the oldest birth date's limits (endResult.doubt), which
// produce the item for some possible birth dates (Q168). Every later run
// gives layer 3 these: a joined run, the run before a skipped twin and a
// booster check's run (issue #82, Q183, Q184, Q190). With a day-precise
// birth date the doubt list is empty.
func (lr laterRun) seriesIDs() []string {
	var ids []string
	for _, c := range lr.r.used() {
		ids = append(ids, lr.dz.series[c].id)
	}
	for _, d := range lr.r.doubt {
		ids = append(ids, lr.dz.series[d.series].id)
	}
	return ids
}

// earliestDue returns the earliest of today's due date before catch-up
// (today), the own due date of every joined later run in runs[1:] and the
// shown due date (shown), or the zero Date when none is before shown
// (endResult.earliestDue; issue #55, Q131 (a)). A later run can move the
// due date earlier as well as later, so this is not always today's.
func earliestDue(shown, today Date, runs []laterRun) Date {
	m := minDate(shown, today)
	for _, lr := range runs[1:] {
		if lr.r.hasNext {
			m = minDate(m, lr.r.next.Due)
		}
	}
	if m.Before(shown) {
		return m
	}
	return Date{}
}

// narrow is the products rule of the merge (laterRuns "Merge"): today's
// products that every later run's candidates at k also offer on its
// segment's model (productsFor), nil when none. It reports false when the
// result is as under Otherwise: today's list was not empty and none is
// left, or it was empty and some later run offers a product (Q122 (b)). A
// dose with no product is judged against every series in effect on its
// day, so a date shown with no product named would go unchecked against the
// series of that run's products.
func narrow(today []string, runs []laterRun) ([]string, bool) {
	products := slices.Clone(today)
	laterOffers := false
	for _, lr := range runs[1:] {
		offered := lr.dz.productsFor(lr.seriesAtK())
		laterOffers = laterOffers || len(offered) > 0
		products = slices.DeleteFunc(products, func(p string) bool { return !slices.Contains(offered, p) })
	}
	switch {
	case len(today) > 0 && len(products) == 0, len(today) == 0 && laterOffers:
		return nil, false
	case len(products) == 0:
		return nil, true
	}
	return products, true
}

// mergeRuns merges the runs' dates into res, today's result (laterRuns
// "Merge"): due and overdue the latest before any cap, E* by Q112 (a),
// S4b's switch with the earliest L_k and Lim at F* = max(today, E*), and
// the bucket at today. L_k and Lim are read only from the candidates that
// count toward the cap (laterRun.counts) for the merged products, narrowed
// when narrowCap (no dose given; Q124 (a), Q126 (a)). It reports false when
// F* is past Lim*. runs[0] is today's run and the others are in date order.
// res is taken before today's own catch-up (Q125 (a)).
func mergeRuns(today Date, res endResult, runs []laterRun, products []string, narrowCap bool) (endResult, bool) {
	var m NextDose
	var lk, lim bound
	e := make([]Date, len(runs)) // each run's own first day
	for j, lr := range runs {
		nd, l1, l2 := lr.preCap(products, narrowCap)
		lk, lim = lk.min(l1), lim.min(l2)
		e[j] = nd.Earliest
		if j == 0 {
			m = nd
			continue
		}
		e[j] = maxDate(lr.at, nd.Earliest)
		m.Due = maxDate(m.Due, nd.Due)
		m.Overdue = maxDate(m.Overdue, nd.Overdue)
	}
	j := len(runs) - 1
	m.Earliest = e[j]
	for ; j > 0 && m.Earliest == runs[j].at && e[j-1].Before(runs[j].at); j-- {
		m.Earliest = e[j-1]
	}
	m, limit, past := capSwitch(maxDate(today, m.Earliest), m, lk, lim)
	if past {
		return endResult{}, false
	}
	out := res
	out.reasons = nil
	for _, r := range res.reasons {
		switch r.Code {
		case ReasonDueCappedByMaxAge, ReasonSeriesMayNotComplete, ReasonOnTrack:
			continue
		}
		out.reasons = append(out.reasons, r)
	}
	if limit.Code != "" {
		out.reasons = append(out.reasons, limit)
	}
	bucket, block, reason := classify(today, m, res.k > 1, limit.Code != "")
	if reason != "" {
		out.reasons = append(out.reasons, Reason{Code: reason})
	}
	out.next, out.bucket, out.block = m, bucket, block
	return out, true
}

// splitAtB is step 4's split at B, with no dose given and an imprecise
// birth date (issue #36 "The run at B"): points holds the result at each
// evaluated birth date, the ends of today's sub-ranges subs of r. For each
// boundary B that some evaluated date ran (endResult.ranAt), it evaluates
// the ends of segment B's sub-ranges (noDoseSubRanges at the evaluation
// date B) not yet evaluated, repeated until no new B is run. At B the
// choice can change inside one of today's sub-ranges, and the end c − 1 of
// B's older piece can then give a run or a merged cap that neither end of
// today's sub-range gives. An added point carries as b_s the start of
// today's sub-range that holds it, so today's run there is the one S4b
// would give it.
func (cfg *laterCfg) splitAtB(points map[Date]endResult, subs []Range, r Range, at func(birthEnd) endResult) {
	start := func(p Date) Date {
		i, found := slices.BinarySearchFunc(subs, p, func(sub Range, p Date) int { return sub.Lo.Compare(p) })
		if !found {
			i--
		}
		return subs[i].Lo
	}
	split := map[Date]bool{}
	for {
		var bs []Date
		for _, res := range points {
			for _, B := range res.ranAt {
				if !split[B] {
					split[B] = true
					bs = append(bs, B)
				}
			}
		}
		if len(bs) == 0 {
			return
		}
		slices.SortFunc(bs, Date.Compare)
		for _, B := range bs {
			for _, sub := range cfg.tl.at(B).noDoseSubRanges(r, B) {
				for _, p := range []Date{sub.Lo, sub.Hi} {
					if _, ok := points[p]; !ok {
						points[p] = at(birthEnd{date: p, known: true, old: r.Lo, late: r.Hi, start: start(p)})
					}
				}
			}
		}
	}
}
