package engine

import (
	"cmp"
	"slices"
	"strings"
)

// candidates returns the tier union of a disease (SAD §5.3 step 3), in
// rule-set order: the candidate series before start-age brackets, which
// byAgeAtDoseOne (doses given) or noDoseAt (no dose, per birth end) then
// choose from within each product group. It depends on the dose products
// only, never on the birth date.
//
// With doses given, each record contributes the tier of its product: a
// non-retired catalog product that lists the disease gives its own series,
// else the generic series, else every series; any other record (a retired
// product, an off-catalog product, no product, or a product that does not
// list the disease) gives every series (A2, EQ14, F11.3, Q36). Implied
// doses are unknown-product doses (Q30). The candidates are the union, so
// one record's specific series never hides another record's fallback.
//
// With no dose given: every series but those of retired products, or every
// series when none is left (Q38).
func (dz diseaseModel) candidates(doses []givenDose, implied bool) []int {
	if len(doses) == 0 {
		return dz.noDose
	}
	if implied {
		return dz.all
	}
	in := make([]bool, len(dz.series))
	for _, g := range doses {
		tier, ok := dz.tier[g.product]
		if !ok {
			return dz.all
		}
		for _, i := range tier {
			in[i] = true
		}
	}
	var out []int
	for i, ok := range in {
		if ok {
			out = append(out, i)
		}
	}
	return out
}

// productsFor returns the non-retired products for a next dose of the
// given candidate series, in snapshot order: a product series offers its
// product unless it is retired, and a generic series every non-retired
// product of the disease with no series of its own. Empty is nil.
func (dz diseaseModel) productsFor(series []int) []string {
	offered := map[string]bool{}
	for _, c := range series {
		switch s := dz.series[c]; {
		case s.product == "":
			for _, p := range dz.genericProducts {
				offered[p] = true
			}
		case !s.retired:
			offered[s.product] = true
		}
	}
	var out []string
	for _, p := range dz.catalog {
		if offered[p] {
			out = append(out, p)
		}
	}
	return out
}

// evaluation is steps 5–9 of one disease over its candidate series, ready to
// run at a birth date. With doses given both birth ends share one
// evaluation; with no dose given each birth date step 4 evaluates has its
// own, since the brackets can differ.
//
// today is the evaluation date: step 7's F, kept, outOf and catch-up, and
// step 9's classify read it. facts is the date the input facts are taken
// at: the walk (run, countedView) reads it. In today's run the two are the
// real today; in a later run at boundary B (laterRuns) today is B and facts
// stays the real today (SAD §5.3 step 7, issue #36 Q104 (a)).
type evaluation struct {
	dz    diseaseModel
	cands []int       // the candidate series, in rule-set order
	pls   []placement // the placement in each candidate
	today Date
	facts Date
	// free are the IDs of the disease's records with an off-catalog
	// product, by ID: PRODUCT_NOT_IN_CATALOG when complete (EQ14).
	free []string
	// safest is SAFEST_SERIES as a bucket reason of each birth date, set
	// when no dose is given and two or more candidates remain.
	safest *Reason
	// doubt are the no-dose candidates removed as out of age only from
	// b_old's limits (filterOutOfAge): catchUp reads their catch-up ages at
	// b_old (Q108), and layer 3 reads the series through step 4's agreement
	// (issue #81, Q168).
	doubt []removed
	// unknownProduct: some dose of the disease, implied doses included, has
	// an unknown product (anyUnknownProduct). It chooses CHECK_PRODUCT_NAME
	// over MIXED_PRODUCTS when the candidates disagree on a maximum age.
	unknownProduct bool
	// pregnant: the profile is pregnant at today, so with doses given the
	// next dose skips the live candidates while a non-live one is left
	// (liveDrop; issue #64 part 2, Q134 (a)).
	pregnant bool
}

// evaluate prepares steps 5–9 over cands: each candidate's placement, and
// with perEndSafest SAFEST_SERIES as a bucket reason when two or more
// candidates remain (no dose given). today is both the facts date and the
// evaluation date.
func (dz diseaseModel) evaluate(arr placement, cands []int, today Date, free []string, perEndSafest bool) evaluation {
	return dz.evaluateAt(arr, cands, today, today, free, perEndSafest)
}

// evaluateAt is evaluate with the facts date and the evaluation date apart
// (evaluation.facts and evaluation.today; issue #36 Q104 (a)).
func (dz diseaseModel) evaluateAt(arr placement, cands []int, facts, today Date, free []string, perEndSafest bool) evaluation {
	ev := evaluation{dz: dz, cands: cands, today: today, facts: facts, free: free}
	for _, c := range cands {
		ev.pls = append(ev.pls, arr.forLength(dz.series[c].length))
	}
	if perEndSafest && len(cands) > 1 {
		ev.safest = &Reason{Code: ReasonSafestSeries, Params: ReasonParams{Candidates: dz.refs(cands)}}
	}
	return ev
}

// candidateResult is steps 5–7 of one candidate series at one birth end:
// complete or not, k and per-dose validity (walk), and the per-plan dates
// of dose k (next.plans). The merge reads it, and it stays whole in
// endResult for the slices that merge more (S4: the EQ15 cap over the
// candidates at k, issue #14 In scope 6).
type candidateResult struct {
	walk     walkResult
	complete bool       // every dose of the series counted (step 6)
	next     nextResult // step 7, when not complete
	// limits are the maximum-age limits of next dose k, when not complete
	// (issue #28; zero without a maximum age or a birth date).
	limits limits
}

// run runs steps 5–7 of series s at one birth end.
func (s seriesModel) run(b birthEnd, today Date, pl placement) candidateResult {
	w := s.walk(b, today, pl)
	r := candidateResult{walk: w, complete: w.k > s.length}
	if !r.complete {
		r.next = s.next(b, w)
		r.limits = s.limitsAt(w.k, b, r.next.first, r.next.stop, r.ownF(today), today)
	}
	return r
}

// at runs steps 5–9 at one birth end, per candidate series, and merges the
// candidates (SAD §5.3 steps 5–7, EQ6 item 2, F05.3, A1), then draws the
// maximum-age conclusions of the next dose (issue #28, conclude).
//
//   - Dose validity is per candidate, and every candidate's DOSE_INVALID,
//     DOSE_POSSIBLY_INVALID and INTERVAL_UNVERIFIABLE are kept (Q31), and
//     its DOSE_AFTER_MAX_AGE unless the candidates disagree on that record
//     (disagreements): then CHECK_PRODUCT_NAME or MIXED_PRODUCTS replaces
//     them (issue #15 In scope 5). Counting, k and the masked dates stay
//     per candidate.
//   - Every candidate complete → ✅ COMPLETE, with PRODUCT_NOT_IN_CATALOG
//     when a record has an off-catalog product. A complete candidate never
//     makes the result complete on its own.
//   - Otherwise k is the smallest next dose number among the candidates
//     still needing a dose, and only the candidates at k are merged: when
//     any of them cannot date dose k, step 7 stops with their reasons; else
//     earliest, due and overdue each take their latest value over them,
//     each with alternative plans adds ALTERNATIVE_PLANS (Q28), and the
//     bucket is classified once from the merged dates.
//
// With no candidate (no dose given, and past every start-age bracket at b)
// the result is the outOfAge block with OUT_OF_AGE, k 0 and no series
// (issue #23, Q24).
//
// Last, a clean next dose past a candidate's catch-up age becomes ⚪
// CATCH_UP_ASK_DOCTOR (catchUp, issue #29 In scope 5).
//
// While pregnant the live candidates can be dropped from step 7 on
// (liveDrop; SAD §5.3 step 10 "Pregnancy", issue #64 part 2, Q134 (a)):
// the walks, their reasons, completeness and k still read every candidate,
// and the merge, S4b's conclusions and cap, catch-up, the later runs'
// merge, seriesUsed and layer 3 read only the candidates left
// (endResult.dropped).
//
// Reasons of one end, in order: SAFEST_SERIES (no dose given); the walk
// reasons by dose in walk order, then by candidate; CHECK_PRODUCT_NAME or
// MIXED_PRODUCTS; COMPLETE and
// PRODUCT_NOT_IN_CATALOG; or OUT_OF_AGE; or PREVIOUS_DOSE_DATE_UNKNOWN,
// NO_BIRTH_DATE, FIRST_DOSE_DATE_ASSUMED, ALTERNATIVE_PLANS,
// DUE_CAPPED_BY_MAX_AGE or SERIES_MAY_NOT_COMPLETE, CATCH_UP_ASK_DOCTOR,
// RULE_CHANGE_PENDING and ON_TRACK. For a single candidate this is the S2
// result. RULE_CHANGE_PENDING comes from the later runs, a post-step that
// assess runs on this result (laterRuns, issue #36).
func (ev evaluation) at(b birthEnd) endResult {
	if len(ev.cands) == 0 {
		return endResult{block: BlockOutOfAge, reasons: []Reason{{Code: ReasonOutOfAge}}}
	}
	rs := make([]candidateResult, len(ev.cands))
	for i, c := range ev.cands {
		rs[i] = ev.dz.series[c].run(b, ev.facts, ev.pls[i])
	}
	res, step7At, atK := ev.asWalked(rs, nil)
	if res.complete {
		return res
	}
	var counted []candidateResult
	if ev.questioned(rs) {
		counted = ev.countedView(b)
	}
	if dropped := ev.liveDrop(rs, counted, atK); dropped != nil {
		res, step7At, atK = ev.asWalked(rs, dropped)
		res.dropped = dropped
	}
	res.atK, res.doubt, res.counted = atK, ev.doubt, counted
	return ev.catchUp(b, atK, ev.conclude(rs, res, step7At, atK))
}

// liveDrop returns, while pregnant, which candidates step 7 on skips (SAD
// §5.3 step 10 "Pregnancy", issue #64 part 2, Q134 (a)): every live
// candidate (liveCand), at k or not and complete or not, when there is one
// and some non-live candidate at k offers a non-live product
// (offersNonLive) and is not out of age in the counted view (counted, or
// rs when no record is questioned). The mask is parallel to
// ev.cands. It is nil when not pregnant, with no live candidate, or with
// no non-live candidate left at k: that date then keeps main's result, and
// the live products are removed after layer 8.
func (ev evaluation) liveDrop(rs, counted []candidateResult, atK []int) []bool {
	if !ev.pregnant {
		return nil
	}
	cv := rs
	if counted != nil {
		cv = counted
	}
	drop := make([]bool, len(ev.cands))
	anyLive := false
	for i, c := range ev.cands {
		drop[i] = ev.dz.liveCand(c)
		anyLive = anyLive || drop[i]
	}
	left := slices.ContainsFunc(atK, func(i int) bool {
		out, _ := cv[i].outOf(ev.today)
		return !drop[i] && !out && ev.dz.offersNonLive(ev.cands[i])
	})
	if !anyLive || !left {
		return nil
	}
	return drop
}

// catchUp hands a clean next dose to a doctor when it is past a catch-up
// age (SAD §5.3 step 7 "Catch-up", F05.2, EQ26; issue #29 In scope 5, Q78,
// Q91, Q92). It is a post-step of conclude, so it sees each of conclude's
// results (the !limited shortcut, which a series with catchUpAfterAge and
// no maximum age always takes, and the capped merge) and the no-dose path,
// but never the as-walked merge, whose step-7 reasons layer 5 appends to an
// outOfAge.
//
// It applies at a known birth date to a clean scheduled next dose: hasNext,
// no outOfAge block (layer 5 wins) and no blocking reason, so S4b's ⚪
// conclusions (which carry no next dose) and an as-walked blocking result
// stay as they are; any bucket, ✅ ON_TRACK or notYetScheduled (Q78). With
// F = max(today, the merged earliest date), merge's F, the earliest date
// the result would show (Q91), the result is caught up at a birth date
// when some candidate at k has a catch-up age and F ≥ that date +
// catchUpAfterAge. Caught up at b, the evaluated birth date, it becomes ⚪
// with its dates kept as masked dates and its step-7 reasons as masked
// reasons, the cap reason included (Q92), and CATCH_UP_ASK_DOCTOR goes
// before a trailing ON_TRACK, else last.
//
// Otherwise, caught up at b_old (Q108), it becomes the same ⚪ with
// BIRTH_DATE_IMPRECISE{fullBirthDate} in place of CATCH_UP_ASK_DOCTOR: the
// dates driven by a minimum age or interval come from the latest birth
// date, so F can lie past the catch-up age of an older birth date of the
// range while this end is clean. Since b_old's own evaluation is never
// guarded, step 4 then finds the ends disagree and gives ⚪
// BIRTH_DATE_IMPRECISE{fullBirthDate} (the reason is an age limit); this
// end's reason has the same key and is listed once. With an exact birth
// date b_old is b, so nothing changes.
//
// The same holds when a no-dose candidate removed only from b_old's limits
// (ev.doubt) has a catch-up age and F, raised to that candidate's latest
// earliest date, is at or past b_old + catchUpAfterAge: for the birth
// dates of the range where it is still a candidate, the result there could
// be caught up. With an exact birth date nothing is removed that way.
//
// The ⚪ it makes is marked (endResult.caught): a later run whose only
// blocking reason is its own catch-up joins the later runs' merge (issue
// #36 Q110 (a)), and it keeps the result before it (endResult.uncaught), on
// which today's later runs run (PR #45 Q125 (a)).
func (ev evaluation) catchUp(b birthEnd, atK []int, res endResult) endResult {
	if !b.known || !res.hasNext || res.block == BlockOutOfAge || blocking(res.reasons) {
		return res
	}
	ask, ok := catchUpAsk(maxDate(ev.today, res.next.Earliest), b, ev.dz, ev.cands, atK, ev.doubt)
	if !ok {
		return res
	}
	pre := res
	res.bucket, res.block, res.caught = BucketUnknown, "", true
	res.reasons = insertBeforeOnTrack(res.reasons, ask)
	res.uncaught = &pre
	return res
}

// catchUpAsk is catchUp's test at F = f on the candidates at k of one run
// (atK, indexes into series, the run's candidate series of model dz) and
// its doubt list: CATCH_UP_ASK_DOCTOR when caught up at b, else
// BIRTH_DATE_IMPRECISE{fullBirthDate} when caught up at b_old or through
// doubt; false when neither. The later runs' merge runs it on the merged
// dates with the run whose segment holds F (laterRuns).
func catchUpAsk(f Date, b birthEnd, dz diseaseModel, series, atK []int, doubt []removed) (Reason, bool) {
	caught := func(at Date) bool {
		return slices.ContainsFunc(atK, func(i int) bool {
			s := dz.series[series[i]]
			return s.catchUp.ok && !f.Before(at.AddSpan(s.catchUp.span))
		})
	}
	doubted := slices.ContainsFunc(doubt, func(r removed) bool {
		s := dz.series[r.series]
		return s.catchUp.ok && !maxDate(f, r.earliest).Before(b.older().AddSpan(s.catchUp.span))
	})
	switch {
	case caught(b.date):
		return Reason{Code: ReasonCatchUpAskDoctor}, true
	case caught(b.older()) || doubted:
		return Reason{Code: ReasonBirthDateImprecise, Params: ReasonParams{Hint: HintFullBirthDate}}, true
	}
	return Reason{}, false
}

// insertBeforeOnTrack returns reasons with x before a trailing ON_TRACK,
// else last, leaving reasons itself unchanged.
func insertBeforeOnTrack(reasons []Reason, x Reason) []Reason {
	reasons = slices.Clip(reasons)
	if n := len(reasons); n > 0 && reasons[n-1].Code == ReasonOnTrack {
		return append(reasons[:n-1:n-1], x, reasons[n-1])
	}
	return append(reasons, x)
}

// asWalked is the S3a/S4a result of the walks (the as-walked view, issue
// #28): the reasons, and the merged and masked dates. step7At is where the
// step-7 reasons start in res.reasons, and atK the indexes into rs of the
// candidates at k (nil when every candidate is complete). k is read from
// every candidate; dropped, when not nil, then removes the candidates it
// marks from atK before step 7 (liveDrop, issue #64 part 2).
func (ev evaluation) asWalked(rs []candidateResult, dropped []bool) (res endResult, step7At int, atK []int) {
	res = endResult{cands: rs, series: ev.cands}
	if ev.safest != nil {
		res.reasons = append(res.reasons, *ev.safest)
	}
	drop := ev.disagreements(rs)
	res.reasons = append(res.reasons, ev.walkReasons(rs, drop)...)
	if len(drop) > 0 {
		for d := range drop {
			res.disagreeing = append(res.disagreeing, d)
		}
		slices.Sort(res.disagreeing)
		res.reasons = append(res.reasons, Reason{Code: ev.productCode()})
	}
	step7At = len(res.reasons)

	// Step 6: complete when every candidate is.
	for i, r := range rs {
		switch {
		case r.complete:
			res.k = max(res.k, r.walk.k)
		case atK == nil || r.walk.k < rs[atK[0]].walk.k:
			atK = []int{i}
		case r.walk.k == rs[atK[0]].walk.k:
			atK = append(atK, i)
		}
	}
	if atK == nil {
		res.complete, res.bucket = true, BucketComplete
		res.reasons = append(res.reasons, Reason{Code: ReasonComplete})
		if len(ev.free) > 0 {
			res.reasons = append(res.reasons, Reason{Code: ReasonProductNotInCatalog, Params: ReasonParams{Doses: ev.free}})
		}
		if blocking(res.reasons) {
			res.bucket = BucketUnknown
		}
		return res, step7At, nil
	}
	res.k = rs[atK[0]].walk.k
	if dropped != nil {
		atK = slices.DeleteFunc(atK, func(i int) bool { return dropped[i] })
	}

	// Step 7: next dose k. A candidate at k that cannot date it stops the
	// merge: a ⚪ assessment does not emit dates (SAD §5.1), and the other
	// candidates' dates alone could be unsafe for it.
	var unknown []string
	noBirth, stop := false, false
	for _, i := range atK {
		n := rs[i].next
		if !n.stop {
			continue
		}
		stop = true
		for _, r := range n.reasons {
			switch r.Code {
			case ReasonPreviousDoseDateUnknown:
				unknown = append(unknown, r.Params.Dose)
			case ReasonNoBirthDate:
				noBirth = true
			}
		}
	}
	if stop {
		slices.Sort(unknown)
		for _, id := range slices.Compact(unknown) {
			res.reasons = append(res.reasons, Reason{Code: ReasonPreviousDoseDateUnknown, Params: ReasonParams{Dose: id}})
		}
		if noBirth {
			res.reasons = append(res.reasons, Reason{Code: ReasonNoBirthDate})
		}
		res.bucket = BucketUnknown
		return res, step7At, atK
	}
	ev.merge(&res, rs, atK, false)
	return res, step7At, atK
}

// merge merges next dose k over the candidates at k into res (SAD §5.3 step
// 7, EQ6 merge 2): earliest, due and overdue each take their latest value,
// with FIRST_DOSE_DATE_ASSUMED and ALTERNATIVE_PLANS for each candidate
// with two or more plans; then step 9 classifies the merged dates and step
// 10's blocking mask applies.
//
// With capped set (issue #28 In scope 3, the EQ15 cap) each candidate's
// dates come from its plans not past Limit_c,k (Q88), ALTERNATIVE_PLANS is
// given only for two or more such plans, and the merged dates are capped:
// with F = max(today, merged earliest), L_k the smallest L_c,k and Lim the
// smallest Limit_c,k over the candidates at k,
//   - F ≤ L_k: due and overdue are lowered to L_k where later, with
//     DUE_CAPPED_BY_MAX_AGE{lastDay: L_k} when either is lowered;
//   - L_k < F ≤ Lim: due and overdue are lowered to Lim where later, with
//     SERIES_MAY_NOT_COMPLETE{lastDay: Lim} (Q66).
//
// A capped dose is never 🔴 (step 9, neverRed); the earliest date is never
// changed, and since F is on or before the cap day due stays on or after
// it. The cap reason goes after ALTERNATIVE_PLANS and before ON_TRACK.
func (ev evaluation) merge(res *endResult, rs []candidateResult, atK []int, capped bool) {
	listed := map[string]bool{}
	var merged NextDose
	var series []int
	var alternatives []Reason
	var lk, lim bound
	for j, i := range atK {
		r := rs[i]
		for _, x := range r.next.reasons { // FIRST_DOSE_DATE_ASSUMED
			if key := reasonKey(x); !listed[key] {
				listed[key] = true
				res.reasons = append(res.reasons, x)
			}
		}
		nd, plans := r.next.next, len(ev.dz.series[ev.cands[i]].plans)
		if capped {
			nd, plans = r.kept(ev.today)
			lk, lim = lk.min(r.limits.lk), lim.min(r.limits.lim)
		}
		if j == 0 {
			merged = nd
		} else {
			merged.Earliest = maxDate(merged.Earliest, nd.Earliest)
			merged.Due = maxDate(merged.Due, nd.Due)
			merged.Overdue = maxDate(merged.Overdue, nd.Overdue)
		}
		series = append(series, ev.cands[i])
		if plans > 1 {
			alternatives = append(alternatives, Reason{Code: ReasonAlternativePlans, Params: ReasonParams{Series: ev.dz.series[ev.cands[i]].id}})
		}
	}
	res.reasons = append(res.reasons, alternatives...)
	neverRed := false
	if capped {
		var limit Reason
		merged, limit, _ = capSwitch(maxDate(ev.today, merged.Earliest), merged, lk, lim)
		if limit.Code != "" {
			neverRed = true
			res.reasons = append(res.reasons, limit)
		}
	}

	// Step 9: bucket; step 10: a blocking reason masks it.
	bucket, block, reason := classify(ev.today, merged, res.k > 1, neverRed)
	if reason != "" {
		res.reasons = append(res.reasons, Reason{Code: reason})
	}
	res.next, res.hasNext = merged, true
	res.products = ev.dz.productsFor(series)
	if blocking(res.reasons) {
		res.bucket = BucketUnknown
		return
	}
	res.bucket, res.block = bucket, block
}

// capSwitch is merge's EQ15 switch on next-dose dates nd with F = f, L_k =
// lk and Lim = lim: F ≤ L_k lowers due and overdue to L_k where later, with
// DUE_CAPPED_BY_MAX_AGE{lastDay: L_k} when either is lowered; L_k < F ≤ Lim
// lowers them to Lim, with SERIES_MAY_NOT_COMPLETE{lastDay: Lim}. It
// returns the dates and the cap reason (Code "" for none, when L_k is
// absent or nothing is lowered), and past when F is past Lim, where it
// changes nothing: merge never meets that case (conclude's mergedOut), the
// later runs' merge gives RULE_CHANGE_PENDING (laterRuns).
func capSwitch(f Date, nd NextDose, lk, lim bound) (capped NextDose, limit Reason, past bool) {
	var code ReasonCode
	day := lk
	switch {
	case !lk.present():
		return nd, Reason{}, false
	case !lk.exceededBy(f):
		code = ReasonDueCappedByMaxAge
	case !lim.exceededBy(f):
		code, day = ReasonSeriesMayNotComplete, lim
	default:
		return nd, Reason{}, true
	}
	due, overdue := minDate(nd.Due, day.day), minDate(nd.Overdue, day.day)
	if code == ReasonSeriesMayNotComplete || due != nd.Due || overdue != nd.Overdue {
		nd.Due, nd.Overdue = due, overdue
		return nd, Reason{Code: code, Params: ReasonParams{LastDay: day.day}}, false
	}
	return nd, Reason{}, false
}

// productCode is the reason for candidates that disagree on a maximum age:
// CHECK_PRODUCT_NAME when some dose has an unknown product, else
// MIXED_PRODUCTS (F05.3; issue #15 In scope 6).
func (ev evaluation) productCode() ReasonCode {
	if ev.unknownProduct {
		return ReasonCheckProductName
	}
	return ReasonMixedProducts
}

// conclude draws the maximum-age conclusions of the next dose from res, the
// as-walked result, which is not complete (SAD §5.3 step 7 "Maximum age, no
// next dose possible", step 10 layer 5, F05.10 "Precedence", F05.11, A1,
// EQ11, EQ16, P1; issue #28 In scope 2, Q63, Q64, Q69, Q75, Q85, Q86).
//
// The conclusions come from the counted view: each candidate walked again
// with every record counted (res.counted, countedView), the same walks as
// rs when no record is questioned. Each incomplete candidate is out or
// certainly out (candidateResult.outOf), at its own k. The candidates that
// liveDrop dropped (res.dropped) are skipped, except that a complete one
// still counts as complete (issue #64 part 2); atK holds none of them.
//
//   - Layer 5: no candidate complete and every incomplete one certainly out
//     → outOfAge with OUT_OF_AGE, and every as-walked reason kept as a
//     masked reason: the reasons from steps 5–6 before OUT_OF_AGE, and when
//     the as-walked result is blocking its step-7 reasons after it.
//   - Data ⚪: otherwise a blocking as-walked result stays unchanged, with
//     its masked dates uncapped (a complete candidate in the counted view
//     keeps it too, F05.10).
//   - Clean result (the two views are the same): every incomplete
//     candidate out, none complete, not all certain → ⚪ with
//     BIRTH_DATE_IMPRECISE{fullBirthDate} and OUT_OF_AGE_UNCERTAIN{numbers}
//     as the birth date or the dose dates would decide (uncertain); some
//     out, or merged-out (its step 7 runs and the merged F is past
//     Limit_c,k) → ⚪ CHECK_PRODUCT_NAME or MIXED_PRODUCTS; otherwise the
//     EQ15 cap (merge). These conclusions emit no step-7 reason. Out,
//     merged-out and the cap use F from the latest possible dose dates, so
//     a next dose is never drawn from the earliest ones (P1).
//
// evaluation.at then runs the catch-up post-step on the result (catchUp,
// issue #29 In scope 5). S5's layers 6 and 7 run on this result per
// evaluated birth date (historyLayers), and layers 1–4 once in assess
// (topLayers, issues #16 and #18).
func (ev evaluation) conclude(rs []candidateResult, res endResult, step7At int, atK []int) endResult {
	cv := rs
	if res.counted != nil {
		cv = res.counted
	}
	anyComplete, allOut, allCertain, someOut := false, true, true, false
	for i, r := range cv {
		if r.complete {
			anyComplete = true
			continue
		}
		if res.dropped != nil && res.dropped[i] {
			continue
		}
		out, certain := r.outOf(ev.today)
		allOut, allCertain, someOut = allOut && out, allCertain && certain, someOut || out
	}
	head := slices.Clip(res.reasons[:step7At])
	conclusion := func(r endResult, reasons ...Reason) endResult {
		r.reasons = append(head, reasons...)
		r.next, r.hasNext, r.products = NextDose{}, false, nil
		return r
	}
	if !anyComplete && allOut && allCertain {
		out := conclusion(res, Reason{Code: ReasonOutOfAge})
		out.bucket, out.block, out.k = "", BlockOutOfAge, 0
		if blocking(res.reasons) {
			out.reasons = append(out.reasons, res.reasons[step7At:]...)
		}
		return out
	}
	if blocking(res.reasons) {
		return res
	}
	limited := someOut
	for _, i := range atK {
		limited = limited || rs[i].limits.lim.present()
	}
	if !limited {
		return res
	}
	unknown := res
	unknown.bucket, unknown.block = BucketUnknown, ""
	switch {
	case !anyComplete && allOut:
		return conclusion(unknown, ev.uncertain(cv)...)
	case someOut || ev.mergedOut(rs, atK):
		return conclusion(unknown, Reason{Code: ev.productCode()})
	}
	res.reasons = head
	ev.merge(&res, rs, atK, true)
	return res
}

// uncertain returns the reasons of a clean result whose incomplete
// candidates are all out of age in the counted view cv, some not certainly
// (owner 2026-11-24): BIRTH_DATE_IMPRECISE{fullBirthDate} when the birth
// date would decide for some candidate, then OUT_OF_AGE_UNCERTAIN{numbers}
// when its dose dates would, with numbers the union of those candidates'
// positions whose exact date could decide (candidateResult.deciding). A
// dose cause means F_c past Limit^b_c,k or F_c^lo within Limit_c,k while
// F_c is past it, so the plan with the smallest F^lo has a term past that
// limit and above its F^lo: numbers is never empty (the property tests
// check every reason's params). The view is clean, so the positions are
// the as-walked ones the per-dose reasons name.
func (ev evaluation) uncertain(cv []candidateResult) []Reason {
	birth, dose := false, false
	var numbers []int
	for _, r := range cv {
		if r.complete {
			continue
		}
		if _, certain := r.outOf(ev.today); certain {
			continue
		}
		b, d := r.uncertainCauses(ev.today)
		birth = birth || b
		if d {
			dose = true
			numbers = append(numbers, r.deciding(ev.today)...)
		}
	}
	var out []Reason
	if birth {
		out = append(out, Reason{Code: ReasonBirthDateImprecise, Params: ReasonParams{Hint: HintFullBirthDate}})
	}
	if dose {
		slices.Sort(numbers)
		out = append(out, Reason{Code: ReasonOutOfAgeUncertain, Params: ReasonParams{Numbers: slices.Compact(numbers)}})
	}
	return out
}

// mergedOut reports whether a candidate at k is past its Limit_c,k at the
// merged F = max(today, the latest earliest date of the candidates at k,
// each from its plans not past its limit): it could be given only before
// the date the other candidates need (issue #28 In scope 2, Q86).
func (ev evaluation) mergedOut(rs []candidateResult, atK []int) bool {
	f := ev.today
	for _, i := range atK {
		nd, _ := rs[i].kept(ev.today)
		f = maxDate(f, nd.Earliest)
	}
	return slices.ContainsFunc(atK, func(i int) bool { return rs[i].limits.lim.exceededBy(f) })
}

// questioned reports whether some candidate does not count a record: it
// gives it DOSE_INVALID or DOSE_AFTER_MAX_AGE (issue #28, Q64).
func (ev evaluation) questioned(rs []candidateResult) bool {
	return slices.ContainsFunc(rs, func(r candidateResult) bool {
		return slices.ContainsFunc(r.walk.reasons, func(x Reason) bool {
			return x.Code == ReasonDoseInvalid || x.Code == ReasonDoseAfterMaxAge
		})
	})
}

// countedView runs steps 5–7 of each candidate with every record counted,
// at the position it reaches when all records count, and every floating
// dose counted, with no placement search (issue #28, Q85; walk with
// forceAll). It never derives n = 0 or out of age from a dose being not
// counted (SAD §5.3 step 5).
func (ev evaluation) countedView(b birthEnd) []candidateResult {
	cv := make([]candidateResult, len(ev.cands))
	for i, c := range ev.cands {
		pl := ev.pls[i]
		pl.forceAll = true
		cv[i] = ev.dz.series[c].run(b, ev.facts, pl)
	}
	return cv
}

// walkReasons merges the step-5 reasons of the candidates: by dose in walk
// order, then by candidate in rule-set order, then in the candidate's own
// order, without repeats (A8). The dated doses come first, in placement
// order, which every candidate shares. The undated records after them are
// ordered by the position their reason names, which is where the walk puts
// them (a numbered or gap-filling level-4 dose has the same position in
// every candidate that reaches it), and then by ID. A reason on an undated
// record names it only after the last dated dose: the trailing slot that
// cannot lie by today, a level-4 dose beyond the series, or a floating dose.
// One candidate's reasons are already in that order; for one dose under one
// candidate the codes go DOSE_INVALID, DOSE_AFTER_MAX_AGE,
// DOSE_POSSIBLY_INVALID, INTERVAL_UNVERIFIABLE. A DOSE_AFTER_MAX_AGE on a
// record in drop is left out (disagreements).
func (ev evaluation) walkReasons(rs []candidateResult, drop map[string]bool) []Reason {
	dated := ev.pls[0].dated
	rank := make(map[string]int, len(dated))
	for i, g := range dated {
		rank[g.id] = i
	}
	type entry struct {
		rank, pos int
		id        string
		cand, idx int
		r         Reason
	}
	var all []entry
	for c, r := range rs {
		for i, x := range r.walk.reasons {
			if x.Code == ReasonDoseAfterMaxAge && drop[x.Params.Dose] {
				continue
			}
			e := entry{cand: c, idx: i, r: x}
			if rk, ok := rank[x.Params.Dose]; ok {
				e.rank = rk
			} else {
				e.rank, e.pos, e.id = len(dated), x.Params.Number, x.Params.Dose
			}
			all = append(all, e)
		}
	}
	slices.SortFunc(all, func(x, y entry) int {
		return cmp.Or(cmp.Compare(x.rank, y.rank), cmp.Compare(x.pos, y.pos), strings.Compare(x.id, y.id),
			cmp.Compare(x.cand, y.cand), cmp.Compare(doseCodeRank(x.r.Code), doseCodeRank(y.r.Code)), cmp.Compare(x.idx, y.idx))
	})
	var out []Reason
	listed := map[string]bool{}
	for _, e := range all {
		if key := reasonKey(e.r); !listed[key] {
			listed[key] = true
			out = append(out, e.r)
		}
	}
	return out
}

// doseCodeRank orders the per-dose codes of one dose under one candidate.
func doseCodeRank(c ReasonCode) int {
	switch c {
	case ReasonDoseInvalid:
		return 0
	case ReasonDoseAfterMaxAge:
		return 1
	case ReasonDosePossiblyInvalid:
		return 2
	}
	return 3
}

// disagreements returns the records on which the candidates disagree on a
// maximum age (SAD §5.3 step 5, F05.3, F05.10, EQ16; issue #15 In scope 5,
// Q52): some candidate gives the record DOSE_AFTER_MAX_AGE and another
// accepts it. A single candidate never disagrees. Each candidate's
// acceptances are indexed once (acceptance), so the pass is linear in the
// reasons and records.
func (ev evaluation) disagreements(rs []candidateResult) map[string]bool {
	if len(rs) < 2 {
		return nil
	}
	acc := make([]map[string]bool, len(rs))
	for j := range rs {
		acc[j] = ev.acceptance(rs, j)
	}
	var drop map[string]bool
	for i, r := range rs {
		for _, x := range r.walk.reasons {
			d := x.Params.Dose
			if x.Code != ReasonDoseAfterMaxAge || drop[d] {
				continue
			}
			for j := range rs {
				if j != i && acc[j][d] {
					if drop == nil {
						drop = map[string]bool{}
					}
					drop[d] = true
					break
				}
			}
		}
	}
	return drop
}

// acceptance returns the records candidate j accepts: it counts them (a
// counted item at a position up to the series length, or a floating dose
// that fits; with no reason, INTERVAL_UNVERIFIABLE or DOSE_POSSIBLY_INVALID),
// or it is complete and leaves them unchecked beyond its length (a dated
// dose past the length or a numbered level-4 dose beyond the series). A
// candidate that gives a record DOSE_INVALID or DOSE_AFTER_MAX_AGE, or leaves
// it unchecked while incomplete, does not accept it (Q52). Only accepted
// records are in the map.
func (ev evaluation) acceptance(rs []candidateResult, j int) map[string]bool {
	r, length := rs[j], ev.dz.series[ev.cands[j]].length
	rejected := map[string]bool{}
	for _, x := range r.walk.reasons {
		if x.Code == ReasonDoseInvalid || x.Code == ReasonDoseAfterMaxAge {
			rejected[x.Params.Dose] = true
		}
	}
	acc := map[string]bool{}
	seen := map[string]bool{}
	accept := func(d string, ok bool) {
		if !seen[d] {
			seen[d] = true
			if ok && !rejected[d] {
				acc[d] = true
			}
		}
	}
	for _, g := range r.walk.floating {
		accept(g.id, true)
	}
	for _, it := range r.walk.seq {
		if it.dose.id == "" {
			continue
		}
		if it.pos > length {
			accept(it.dose.id, r.complete)
		} else {
			accept(it.dose.id, it.counted)
		}
	}
	for _, g := range ev.pls[j].beyond {
		accept(g.id, r.complete)
	}
	return acc
}

// anyUnknownProduct reports whether some dose of the disease has an unknown
// product, for the choice between CHECK_PRODUCT_NAME and MIXED_PRODUCTS
// (F05.3; issue #15 In scope 6, Q53, Q54). A dose is named when it has a
// catalog product that lists the disease, retired or not, or an off-catalog
// product (freeProduct); it is unknown with neither, with a catalog product
// that does not list the disease, or when it is implied (Q30). This is not
// S3a's candidate rule: a retired or off-catalog product is named here.
func (dz diseaseModel) anyUnknownProduct(doses []givenDose, implied bool) bool {
	return implied || slices.ContainsFunc(doses, func(g givenDose) bool {
		return !g.free && (g.product == "" || !dz.listing[g.product])
	})
}

// candidateKey encodes candidates for reasonKey.
func candidateKey(cs []SeriesRef) string {
	parts := make([]string, len(cs))
	for i, c := range cs {
		parts[i] = c.Product + "/" + c.Series
	}
	return strings.Join(parts, ",")
}
