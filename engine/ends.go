package engine

import (
	"fmt"
	"slices"
)

// endResult is steps 5–9 at one birth date, before step 4 compares the
// results across the birth-date range.
type endResult struct {
	bucket   Bucket
	block    Block
	next     NextDose
	hasNext  bool // next holds the dates; set even when bucket is ⚪ (masked)
	k        int
	complete bool // COMPLETE
	reasons  []Reason
	products []string          // the products for next; set with hasNext
	cands    []candidateResult // per candidate series, for later merges (S4)
	series   []int             // the end's candidate series, in rule-set order (seriesUsed from used)
	// dropped marks, parallel to series, the live candidates that the next
	// dose skips while pregnant (liveDrop, issue #64 part 2); nil when none
	// is. used then leaves them out of seriesUsed and layer 3.
	dropped []bool
	// disagreeing are the records whose DOSE_AFTER_MAX_AGE a maximum-age
	// disagreement dropped (issue #15 In scope 5), by ID; for compared
	// results, those of every result. This is narrower than S4b's
	// questioned records (issue #28: any record that some candidate gives
	// DOSE_INVALID or DOSE_AFTER_MAX_AGE), which its counted view counts;
	// an agreed DOSE_AFTER_MAX_AGE or a DOSE_INVALID is not listed here.
	disagreeing []string
	// counted are the candidate results of the counted view (issue #28 In
	// scope 9, Q85), nil when no record is questioned (the view is cands).
	counted []candidateResult
	// atK are the indexes into cands of the candidates at k (asWalked), and
	// doubt the evaluation's no-dose candidates removed only from b_old's
	// limits (Q108). The later runs' merge reads both (issue #36), and step
	// 4's agreement passes the doubt series into subSeries for layer 3
	// (issue #81, Q168).
	atK   []int
	doubt []removed
	// caught marks the ⚪ that catchUp makes (issue #36 Q110 (a)), and
	// uncaught is the result before catchUp marked it, set only when
	// caught: the later runs run on it (PR #45 Q125 (a)).
	caught   bool
	uncaught *endResult
	// later are the later runs of this evaluated date that joined the merge
	// (laterRuns), in date order, and ranAt the boundaries of every run it
	// made, which step 4's split at B reads. ranKey encodes every run it made,
	// each boundary with the candidate series of the run there (runKey), for
	// step 4's agreement key (Q123 (a)).
	later  []laterRun
	ranAt  []Date
	ranKey string
	// laterSeries are the IDs of the series of later segments that the
	// shown dates were checked against, each on its segment's model: the
	// candidate and A3 doubt series of every later run that joined the
	// merge, the Q109 twins that take over at a boundary the series later
	// runs skip, and the series of the runs a booster was checked against
	// and agreed with (laterRuns, laterBooster, historyBoosterHolds; issue
	// #82, Q165, Q166, Q183, Q184, Q190). subSeries are the candidate and
	// doubt series of every evaluated birth date when step 4's results
	// agree (indexes into today's model's series). Layer 3 reads them all
	// (issues #53, #54, Q131 (a) and #81, Q168). Both are sorted without
	// repeats and nil when empty. For agreeing results laterSeries combines
	// those of every evaluated date.
	laterSeries []string
	subSeries   []int
	// removedReading is, when two readings agree (twoReadings), the series
	// layer 3 reads for the removed reading R's own result (influencing of
	// R): a series only R used produced the item too, so layer 3 reads them
	// besides C's (issue #81, Q164, Q181). nil otherwise.
	removedReading []string
	// earliestDue is the earliest due date before the later-runs merge:
	// over today's run before its catch-up, every joined later run's own
	// due date and the shown one (laterRuns). It is set only when it is
	// before next.Due, else zero. Layers 6 and 7 read it, so a milestone
	// due before the cut-off under any run's rules is masked (issue #55,
	// Q131 (a)).
	earliestDue Date
	// booster is the ID of the booster rule that step 8 applied to this
	// result (withBooster), "" for none; layer 3 reads it (issue #17 In
	// scope 9). laterBoosters are the IDs of the booster rules of the later
	// segments a booster's dates were checked against and agreed with
	// (laterBooster, historyBoosterHolds), sorted without repeats; layer 3
	// reads them as applied too (issue #82, Q166, Q184). Step 4 takes both
	// from the latest result (Q186).
	booster       string
	laterBoosters []string
	// estimated marks a result that step 8 built from the history with no
	// dated dose (boosterOverHistory), which assessBase reports as
	// estimated (issue #17 In scope 8).
	estimated bool
	// item is, while pregnant, whether this evaluated date's result is a
	// live item, which step 4 compares (compareResults, issue #64 part 2
	// D8). assessBase sets it on each evaluated date only while pregnant;
	// its zero value means not pregnant.
	item pregnantItem
	// liveDue is, while pregnant with a birth-date range, the earliest due
	// date over the compared results that are live items (zero when none
	// is): the F05.7 month test reads it per birth date (afterLayerEight,
	// issue #64 part 2 D5). assessBase sets it after step 4.
	liveDue Date
}

// used returns the result's candidate series without the dropped ones
// (endResult.dropped): the series seriesUsed lists and layer 3 reads.
func (r endResult) used() []int {
	if r.dropped == nil {
		return r.series
	}
	var out []int
	for i, c := range r.series {
		if !r.dropped[i] {
			out = append(out, c)
		}
	}
	return out
}

// class is the result as the user sees it: ⚪ whenever a reason blocks, and
// ✅ complete told apart from ✅ ON_TRACK.
func (r endResult) class() string {
	switch {
	case r.bucket == BucketUnknown:
		return string(BucketUnknown)
	case r.block != "":
		return string(r.block)
	case r.bucket == BucketComplete && !r.complete:
		return "onTrack"
	}
	return string(r.bucket)
}

// distanceOnly reports whether a class differs from the others in its set
// only by how far away the next dose is (SAD §5.3 step 4, F05.5).
func distanceOnly(class string) bool {
	return class == string(BlockNotYetScheduled) || class == string(BucketUpcoming) || class == "onTrack"
}

// compareResults combines the results that step 4 computes across the
// birth-date range, in ascending birth order: the older and the later end,
// or with no dose given both ends of every sub-range where the start-age
// choice is fixed (SAD §5.3 step 4, F05.5, EQ17, A8; noDosePoints).
//
// Two results agree when they have the same next dose number, the same
// blocking reasons, the same cap reason (DUE_CAPPED_BY_MAX_AGE or
// SERIES_MAY_NOT_COMPLETE, with its lastDay; issue #28 Q68), the same
// later runs when the results show dates (each boundary run and the
// candidate series the run there used, endResult.ranKey; issue #36 Q123
// (a)), and either the same class or two classes in {notYetScheduled, 🟡,
// ✅ ON_TRACK}. The later-run key is skipped when the latest result is ⚪:
// a ⚪ agrees with no other class, so then neither result shows dates, and
// two ⚪ with the same blocking reasons agree whatever runs they made
// (issue #47, Q130 (a)). While pregnant, two results that are not ⚪ also
// agree only when both are live items or neither is (endResult.item; issue
// #64 part 2 D8): one end can keep a non-live product while another is
// left with live ones only, and showing the latter's dates would hide a
// dose the former can be given now (P1). Two outOfAge results agree on
// the block alone: their masked reasons are not compared, and the merged
// reasons are put in the reason order (reasonRank), which keeps the per-dose
// group latest-first. Dates alone never make results differ: the dates
// driven by a minimum age or interval come from the latest birth date, and
// the capped dates from the older end of the whole range at every date. The
// last day itself is compared, since with no dose given the sub-ranges can
// have different candidates and start-limit terms (b_s): an agreeing later
// result would otherwise show a last day past an earlier birth date's (P1).
// For the same reason a later result showing dates also disagrees with an
// earlier one whose own last day, in some product group of the later one's
// candidates, is strictly earlier than the later one's in that group and
// before the shown overdue date (endsBefore, issue #84 PR78:3, Q196): an
// uncapped later sub-range could otherwise show a date past the group max
// of an older birth day.
// With doses given the ends share their limits, so only the code can differ.
// Agreement is an equivalence, so the results all agree when each agrees
// with the latest one. Then the latest result is used, with its series
// (seriesUsed, without the live candidates dropped while pregnant: used)
// and products (issue #23 Q40, amended in PR #27), and it also
// carries the candidate and doubt series of every result and the later
// segments' series of every result (subSeries, laterSeries). Its booster
// rules (booster, laterBoosters) are the latest result's alone: booster
// dates read only the records and today, so agreeing results that are not
// ⚪ checked the same boundaries against the same rules, and a failing
// check is ⚪ and agrees with no other class (issue #82, Q186).
// Layer 3 can then suspend an item produced by an agreeing sub-range
// (issue #54, Q131 (a)) or by a series A3 kept for some possible birth
// dates (issue #81, Q168). A ⚪ result keeps the other results' reasons
// that it lacks; any other result keeps only those that are not bucket
// reasons (bucketReason), which describe the latest result's bucket. They
// are added from the latest birth date down.
//
// Otherwise the result is ⚪ BIRTH_DATE_IMPRECISE{hint} with no dates,
// followed by every result's reasons, from the latest birth date down,
// without repeats. It keeps the latest result's candidate series
// (seriesUsed, Q40) but not its products. Layer 3 then reads only the
// latest result's series, since the result has no next dose either way
// (issue #81, Q173). When any result has an age-limit reason (ageLimit),
// or while pregnant two results that are not
// ⚪ differ in being live items, the hint is fullBirthDate whatever the
// birth precision (SAD §5.3 step 4: an end hits an age limit; issue #15
// Q58; the live-item difference comes from A3 or a start-age bracket). On
// S3b's inputs this is "some result is outOfAge and another is not": two
// outOfAge results agree. Later runs that differ give the hint as usual.
func compareResults(rs []endResult, hint Hint, today Date, groupOf []int) endResult {
	later := rs[len(rs)-1]
	agree, limit := true, ageLimit(later.reasons)
	outOfAge := later.block == BlockOutOfAge
	for _, r := range rs[:len(rs)-1] {
		co, cl := r.class(), later.class()
		bothOut := r.block == BlockOutOfAge && outOfAge
		outOfAge = bothOut
		otherItem := r.bucket != BucketUnknown && later.bucket != BucketUnknown && r.item != later.item
		pastLast := later.bucket != BucketUnknown && later.hasNext && r.endsBefore(later, today, groupOf)
		agree = agree && (bothOut || r.k == later.k &&
			slices.EqualFunc(blockingOnly(r.reasons), blockingOnly(later.reasons), sameReason) &&
			capKey(r.reasons) == capKey(later.reasons) &&
			(later.bucket == BucketUnknown || r.ranKey == later.ranKey) &&
			!otherItem && !pastLast &&
			(co == cl || distanceOnly(co) && distanceOnly(cl)))
		limit = limit || ageLimit(r.reasons) || otherItem || pastLast
	}
	// listed holds the reasons already in res.reasons, so that removing
	// duplicates stays linear in the number of reasons (one DOSE_INVALID
	// per record at each end).
	listed := map[string]bool{}
	add := func(res *endResult, r Reason) {
		if k := reasonKey(r); !listed[k] {
			listed[k] = true
			res.reasons = append(res.reasons, r)
		}
	}
	var disagreeing []string
	for _, r := range rs {
		disagreeing = append(disagreeing, r.disagreeing...)
	}
	slices.Sort(disagreeing)
	disagreeing = slices.Compact(disagreeing)
	if agree {
		res := later
		res.disagreeing = disagreeing
		var sub []int
		var ls []string
		for _, r := range rs {
			sub = append(sub, r.used()...)
			sub = append(sub, r.subSeries...)
			for _, d := range r.doubt {
				sub = append(sub, d.series)
			}
			ls = append(ls, r.laterSeries...)
		}
		slices.Sort(sub)
		slices.Sort(ls)
		res.subSeries, res.laterSeries = slices.Compact(sub), slices.Compact(ls)
		res.reasons = slices.Clone(later.reasons)
		for _, r := range later.reasons {
			listed[reasonKey(r)] = true
		}
		for i := len(rs) - 2; i >= 0; i-- {
			for _, r := range rs[i].reasons {
				if later.bucket == BucketUnknown || !bucketReason(r.Code) {
					add(&res, r)
				}
			}
		}
		if outOfAge {
			slices.SortStableFunc(res.reasons, func(x, y Reason) int { return reasonRank(x.Code) - reasonRank(y.Code) })
		}
		return res
	}
	if limit {
		hint = HintFullBirthDate
	}
	res := endResult{bucket: BucketUnknown, k: later.k, series: later.series, dropped: later.dropped, disagreeing: disagreeing}
	add(&res, Reason{Code: ReasonBirthDateImprecise, Params: ReasonParams{Hint: hint}})
	for i := len(rs) - 1; i >= 0; i-- {
		for _, r := range rs[i].reasons {
			add(&res, r)
		}
	}
	return res
}

// lastDay returns the day merge's EQ15 cap (capSwitch) would use at this
// evaluated date for the candidates at k in groups (selected by series,
// with nil allowing all groups). With F = f, the cap uses L_k, the smallest
// L_c,k, while F is within it, and Lim, the smallest Limit_c,k, otherwise.
// The bound is absent if no candidate has the applicable limit. The limits
// read b_old and the start-age bracket term reads the sub-range's older
// end b_s (Q73), so the day holds throughout that sub-range.
func (r endResult) lastDay(f Date, groups func(int) bool) bound {
	var lk, lim bound
	for _, i := range r.atK {
		if groups == nil || groups(r.series[i]) {
			lk, lim = lk.min(r.cands[i].limits.lk), lim.min(r.cands[i].limits.lim)
		}
	}
	if lk.exceededBy(f) {
		return lim
	}
	return lk
}

// endsBefore reports whether, in any product group of later's candidates
// at k, this result's last day is strictly before later's last day and
// before later's shown overdue date (issue #84 PR78:3, Q196). Both bounds
// use F = max(today, later's earliest date). A later run can narrow the
// shown products (Q124 (a)), so each group is compared on its own to keep
// a dropped product's bound from hiding a difference in another group.
// Equal bounds leave the cap to later's own merge. A group missing from
// later has no product it shows. groupOf maps each series to its product
// group, or is nil to treat all series as one group.
func (r endResult) endsBefore(later endResult, today Date, groupOf []int) bool {
	f := maxDate(today, later.next.Earliest)
	before := func(in func(int) bool) bool {
		rl, ll := r.lastDay(f, in), later.lastDay(f, in)
		return rl != ll && rl.min(ll) == rl && rl.exceededBy(later.next.Overdue)
	}
	if groupOf == nil {
		return before(nil)
	}
	for _, i := range later.atK {
		g := groupOf[later.series[i]]
		if before(func(c int) bool { return groupOf[c] == g }) {
			return true
		}
	}
	return false
}

// ageLimit reports whether reasons hold an age-limit reason (issue #15
// Q58): OUT_OF_AGE, DOSE_AFTER_MAX_AGE, CHECK_PRODUCT_NAME, MIXED_PRODUCTS,
// a DOSE_POSSIBLY_INVALID listing a maximum age, and since S4b (issue #28
// In scope 6) DUE_CAPPED_BY_MAX_AGE, SERIES_MAY_NOT_COMPLETE,
// OUT_OF_AGE_UNCERTAIN and BIRTH_DATE_IMPRECISE{fullBirthDate}, and since
// S4c CATCH_UP_ASK_DOCTOR (issue #29 In scope 5: an end at or past the
// catch-up age), and since S4d RULE_CHANGE_PENDING (issue #36: a pending
// end differs from the others only through a birth-anchored date crossing
// a fixed boundary). An end's own reasons hold
// BIRTH_DATE_IMPRECISE only when it is an age-limit ⚪ (not certainly out
// of age at that date), so that result's reason then has the same key as
// the comparison's and is listed once.
func ageLimit(reasons []Reason) bool {
	for _, r := range reasons {
		switch r.Code {
		case ReasonOutOfAge, ReasonDoseAfterMaxAge, ReasonCheckProductName, ReasonMixedProducts,
			ReasonDueCappedByMaxAge, ReasonSeriesMayNotComplete, ReasonOutOfAgeUncertain, ReasonCatchUpAskDoctor,
			ReasonRuleChangePending:
			return true
		case ReasonBirthDateImprecise:
			if r.Params.Hint == HintFullBirthDate {
				return true
			}
		case ReasonDosePossiblyInvalid:
			if slices.Contains(r.Params.Checks, CheckMaxAgeStart) || slices.Contains(r.Params.Checks, CheckMaxAgeComplete) {
				return true
			}
		}
	}
	return false
}

// bucketReason reports whether a reason describes one end's bucket: COMPLETE,
// ON_TRACK, ALTERNATIVE_PLANS, PRODUCT_NOT_IN_CATALOG, SAFEST_SERIES,
// OUT_OF_AGE, DUE_CAPPED_BY_MAX_AGE, SERIES_MAY_NOT_COMPLETE and (since S6)
// BOOSTER_DUE. With doses given, SAFEST_SERIES is emitted once before step 4
// and is never in an end's reasons; with no dose given the sub-ranges of the
// birth range can choose different brackets, so each one's SAFEST_SERIES and
// OUT_OF_AGE can differ.
func bucketReason(c ReasonCode) bool {
	switch c {
	case ReasonComplete, ReasonOnTrack, ReasonAlternativePlans, ReasonProductNotInCatalog, ReasonSafestSeries, ReasonOutOfAge,
		ReasonDueCappedByMaxAge, ReasonSeriesMayNotComplete, ReasonBoosterDue:
		return true
	}
	return false
}

// capKey encodes the cap reason of one evaluated date, with its lastDay
// (at most one, Q66), for the agreement key; "" when there is none.
func capKey(reasons []Reason) string {
	for _, r := range reasons {
		if r.Code == ReasonDueCappedByMaxAge || r.Code == ReasonSeriesMayNotComplete {
			return reasonKey(r)
		}
	}
	return ""
}

// reasonRank is a code's place in the reason order of one evaluated date
// (SAD §5.4). The per-dose codes share one rank, so a stable sort keeps
// their walk order. OUT_OF_AGE_UNCERTAIN takes OUT_OF_AGE's place: one
// evaluated date never has both, but step 4's ⚪ for disagreeing dates can
// list both, unsorted (an older end certainly out, a later one not). Only
// two agreeing outOfAge results are sorted, and neither can hold
// OUT_OF_AGE_UNCERTAIN; reasons are otherwise merged by appending.
func reasonRank(c ReasonCode) int {
	switch c {
	case ReasonBirthDateImprecise:
		return 1
	case ReasonSafestSeries:
		return 2
	case ReasonDoseInvalid, ReasonDoseAfterMaxAge, ReasonDosePossiblyInvalid, ReasonIntervalUnverifiable:
		return 3
	case ReasonCheckProductName, ReasonMixedProducts:
		return 4
	case ReasonComplete:
		return 5
	case ReasonProductNotInCatalog:
		return 6
	case ReasonOutOfAge, ReasonOutOfAgeUncertain:
		return 7
	case ReasonPreviousDoseDateUnknown:
		return 8
	case ReasonNoBirthDate:
		return 9
	case ReasonFirstDoseDateAssumed:
		return 10
	case ReasonAlternativePlans:
		return 11
	case ReasonDueCappedByMaxAge, ReasonSeriesMayNotComplete:
		return 12
	case ReasonCatchUpAskDoctor:
		return 13
	case ReasonRuleChangePending:
		return 14
	case ReasonOnTrack:
		return 15
	}
	return 0
}

func blockingOnly(reasons []Reason) []Reason {
	var out []Reason
	for _, r := range reasons {
		if r.Code.blocks() {
			out = append(out, r)
		}
	}
	return out
}

// sameReason reports whether two reasons have the same code and params.
func sameReason(a, b Reason) bool { return reasonKey(a) == reasonKey(b) }

// reasonKey encodes a reason's code and params; two reasons have the same
// key iff they have the same code and params.
func reasonKey(r Reason) string {
	p := r.Params
	return fmt.Sprintf("%q %q %q %d %q %q %q %v %q %d %q", r.Code, p.Dose, p.Hint, p.Number, p.Series, p.Checks, p.Doses, p.Numbers, candidateKey(p.Candidates), p.LastDay.days, p.Variant)
}
