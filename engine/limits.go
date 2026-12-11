package engine

import "slices"

// The maximum-age limits of the next dose (SAD §5.3 steps 3, 4 and 7,
// F05.4a, F05.4b, EQ15; issue #28). Every limit is a last allowed day: one
// day before the exclusive limit date of S4a's checks.
//
// At an evaluated birth date b, for a candidate series c needing dose k:
//
//	L_c       = b_old + maxAgeComplete − 1 day
//	S_c       = min(b_old + maxAgeStart, b_s + the group's last bracket max) − 1 day
//	Limit_c,k = L_c, and min(L_c, S_c, X_c) when k = 1
//	C_c,k     = the latest day for dose k from which doses k+1…n, each on its
//	            earliest date, still end by L_c (lastAllowed)
//	L_c,k     = min(C_c,k, S_c and X_c when k = 1)
//
// X_c is the limit of the brackets above c (issue #46, Q146). After the
// last bracket X is absent. For each later bracket u in reverse order,
// X(u) = max(entry(u) − 1, min(own(u), X(next))), with entry(u) =
// b_s + floor(u) and own(u) the corresponding dose-1 limit of u before
// its X term. Skip u when b_late + max(u) ≤ F_c. Like S_c, X_c is a lower
// bound of the last valid day.
//
// b_old and b_late are the ends of the whole birth range and b_s the older
// end of the evaluated sub-range (Q65, Q73; birthEnd). The same values
// with b in place of those dates (Limit^b, L^b) are used for certainty
// with F_c^lo from the earliest possible dose dates (ownFLo). Limit^b
// also identifies no-dose candidates removed only by the birth range's
// limits (Q108). For k = 1, a certain out-of-age conclusion also needs
// every later bracket closed (acceptsAbove, issue #84, Q197).

// boundKind is the state of a limit: absent (no limit), impossible (no day
// works) or a date.
type boundKind uint8

const (
	boundAbsent boundKind = iota
	boundImpossible
	boundDate
)

// bound is a last allowed day with an explicit state, since a zero Date
// cannot tell "no limit" from "no day works". The zero value is absent.
type bound struct {
	kind boundKind
	day  Date // set for boundDate
}

func dateBound(d Date) bound { return bound{kind: boundDate, day: d} }

// present reports whether the bound limits anything.
func (x bound) present() bool { return x.kind != boundAbsent }

// min is the stricter of two bounds: impossible wins, absent is the
// identity, otherwise the earlier day.
func (x bound) min(y bound) bound {
	switch {
	case x.kind == boundImpossible || y.kind == boundAbsent:
		return x
	case y.kind == boundImpossible || x.kind == boundAbsent:
		return y
	case y.day.Before(x.day):
		return y
	}
	return x
}

// atLeast raises a present bound to d if it is earlier or impossible.
func (x bound) atLeast(d Date) bound {
	switch x.kind {
	case boundImpossible:
		return dateBound(d)
	case boundDate:
		return dateBound(maxDate(x.day, d))
	}
	return x
}

// exceededBy reports whether a dose on d is past the bound.
func (x bound) exceededBy(d Date) bool {
	switch x.kind {
	case boundImpossible:
		return true
	case boundDate:
		return d.After(x.day)
	}
	return false
}

// limits are the maximum-age limits of a candidate at its next dose k
// (issue #28 In scope 9: kept in endResult.cands for later slices).
type limits struct {
	lc, lcOwn    bound // L_c from b_old, and at b (EQ11)
	lim, limOwn  bound // Limit_c,k from b_old and b_s, and at b (including X at b for dose 1)
	lk           bound // L_c,k; absent when step 7 stops
	laterAccepts bool  // a later bracket may still take dose 1 at b (Q197)
}

// completeBound is L_c for a person born on bo: absent without
// maxAgeComplete.
func (s seriesModel) completeBound(bo Date) bound {
	if !s.maxComplete.ok {
		return bound{}
	}
	return dateBound(bo.AddSpan(s.maxComplete.span).AddDays(-1))
}

// startBound is S_c: dose 1's start limit with maxAgeStart counted from
// ageBirth and the group's last bracket max from bracketBirth, less one day.
func (s seriesModel) startBound(ageBirth, bracketBirth Date) bound {
	lim, ok := s.startLimitAt(ageBirth, bracketBirth)
	if !ok {
		return bound{}
	}
	return dateBound(lim.AddDays(-1))
}

// limitsAt computes the limits of series s for next dose k at birth date b.
// first is the first-dose anchor step 7 used (nil if none); stopped is set
// when step 7 stopped, so C_c,k is not needed. For k = 1 the limits also
// read the brackets above, using the candidate's own F_c (f) to skip
// brackets whose reach has ended (#46, Q146, Q148). today is the date F_c
// is taken against and decides whether a later bracket can still accept
// dose 1 (acceptsAbove).
func (s seriesModel) limitsAt(k int, b birthEnd, first *Range, stopped bool, f, today Date) limits {
	if !b.known || !s.hasMaxAges() && (k != 1 || !s.limitedAbove()) {
		return limits{}
	}
	l := limits{lc: s.completeBound(b.older()), lcOwn: s.completeBound(b.date)}
	l.lim, l.limOwn = l.lc, l.lcOwn
	var sc, xk bound
	if k == 1 {
		old, sub := b.older(), b.subStart()
		sc = s.startBound(old, sub)
		xl := s.aboveLimit(sub, b.later(), f, func(u seriesModel) bound {
			return u.completeBound(old).min(u.startBound(old, sub))
		})
		ownAtB := func(u seriesModel) bound {
			return u.completeBound(b.date).min(u.startBound(b.date, b.date))
		}
		xb := s.aboveLimit(b.date, b.date, f, ownAtB)
		l.lim = l.lc.min(sc).min(xl)
		l.limOwn = l.lcOwn.min(s.startBound(b.date, b.date)).min(xb)
		l.laterAccepts = s.acceptsAbove(b.date, today, ownAtB)
		if !stopped {
			xk = s.aboveLimit(sub, b.later(), f, func(u seriesModel) bound {
				return u.lastAllowed(1, b, nil, u.completeBound(old)).min(u.startBound(old, sub))
			})
		}
	}
	if !stopped {
		l.lk = s.lastAllowed(k, b, first, l.lc).min(sc).min(xk)
	}
	return l
}

// limitedAbove reports whether a later bracket has a maximum age of its
// own. The group's last bracket max already applies to s.
func (s seriesModel) limitedAbove() bool {
	for _, u := range s.above {
		if u.maxStart.ok || u.maxComplete.ok {
			return true
		}
	}
	return false
}

// aboveLimit folds the later brackets' own limits into X_c, skipping any
// bracket whose reach has ended by f for every birth date considered.
func (s seriesModel) aboveLimit(bracketBirth, reachBirth, f Date, own func(seriesModel) bound) bound {
	var x bound
	for i := len(s.above) - 1; i >= 0; i-- {
		u := s.above[i]
		if u.start.max.ok && !reachBirth.AddSpan(u.start.max.span).After(f) {
			continue
		}
		x = own(u).min(x).atLeast(bracketBirth.AddSpan(u.start.floor.span).AddDays(-1))
	}
	return x
}

// acceptsAbove reports whether a later bracket of s's product group may
// still accept dose 1 at birth date b. It checks every later bracket's own
// limit at b, min(L_u, S_u) with b for b_old and b_s, against the later of
// today and its entry at b + the floor of its reach. An absent limit or a
// last day on or after that date prevents a certain out-of-age conclusion
// (issue #84 PR78:2, Q197). The lower bound X_c can end before such a
// bracket and still supplies the limits for removal, the cap and Q108.
func (s seriesModel) acceptsAbove(b, today Date, own func(seriesModel) bound) bool {
	for _, u := range s.above {
		if !own(u).exceededBy(maxDate(today, b.AddSpan(u.start.floor.span))) {
			return true
		}
	}
	return false
}

// lastAllowed is C_c,k (Q70): the latest day d for dose k such that doses
// k+1…n, each on max(previous + minInterval, dose 1 + minIntervalFromFirst,
// b_late + minAge) under the most lenient plan for that dose (chain, as in
// step 5, A7), end on or before L_c. Dose 1 is d when k = 1, else first,
// step 7's first-dose anchor at its R.Hi. It is absent when L_c is, and L_c
// when k is the last dose.
//
// The chain is the tolerance-free one (EQ27: a tolerance never moves a
// next-dose date or limit; issue #29 In scope 6, Q90).
//
// The chain end never decreases as d grows (AddSpan is monotone, month-end
// clamping included), so d is found by bisection over [b_old, L_c]. When
// even b_old fails, C_c,k is impossible: any day before b_old is before
// today, so it compares with F like impossible does.
func (s seriesModel) lastAllowed(k int, b birthEnd, first *Range, lc bound) bound {
	if lc.kind != boundDate || k >= s.length {
		return lc
	}
	late := birthEnd{date: b.later(), known: true}
	run := make([]item, 0, s.length-k)
	for j := k + 1; j <= s.length; j++ {
		run = append(run, item{pos: j})
	}
	var anchor *Range
	if first != nil {
		anchor = &Range{Lo: first.Hi, Hi: first.Hi}
	}
	fits := func(d Date) bool {
		dk := Range{Lo: d, Hi: d}
		f := anchor
		if k == 1 {
			f = &dk
		}
		best, _, bounded := s.chain(late, &dk, run, f, false)
		return !bounded || !best.After(lc.day)
	}
	lo, hi := b.older(), lc.day
	switch {
	case !fits(lo):
		return bound{kind: boundImpossible}
	case fits(hi):
		return lc
	}
	for lo.AddDays(1).Before(hi) {
		mid := lo.AddDays(int(hi.days-lo.days) / 2)
		if fits(mid) {
			lo = mid
		} else {
			hi = mid
		}
	}
	return dateBound(lo)
}

// ownF is the candidate's own F_c (Q86): today, or the earliest date of its
// most lenient plan when later.
func (r candidateResult) ownF(today Date) Date {
	f := today
	for i, p := range r.next.plans {
		if i == 0 || p.earliest.Before(f) {
			f = p.earliest
		}
	}
	return maxDate(today, f)
}

// lastF is today, or the latest earliest date of the candidate's plans when
// later: no merge that keeps the candidate gives an F above it from its
// own dates.
func (r candidateResult) lastF(today Date) Date {
	f := today
	for _, p := range r.next.plans {
		f = maxDate(f, p.earliest)
	}
	return f
}

// ownFLo is the candidate's own F_c^lo (owner 2026-11-24): today, or the
// smallest earliest date of its plans from the earliest possible anchors
// (nextResult.lows) when later. It equals ownF when every dose date
// involved is one day and dose 1 is not the EQ20c stand-in.
func (r candidateResult) ownFLo(today Date) Date {
	f := today
	for i, d := range r.next.lows {
		if i == 0 || d.Before(f) {
			f = d
		}
	}
	return maxDate(today, f)
}

// kept returns next dose k from the candidate's plans whose own F is not
// past Limit_c,k (Q88), with A7's choice made over them, and how many plans
// are kept.
func (r candidateResult) kept(today Date) (NextDose, int) {
	return choosePlans(r.next.next.Number, r.next.plans, func(p planDates) bool {
		return !r.limits.lim.exceededBy(maxDate(today, p.earliest))
	})
}

// outOf reports whether an incomplete candidate is out of age, and
// certainly so at the evaluated date (issue #28 In scope 2): out when its
// step 7 runs and its own F_c is past Limit_c,k (Q86, Q88: every plan is
// dropped), or step 7 stopped on PREVIOUS_DOSE_DATE_UNKNOWN and today is
// past L_c (EQ11; never without maxAgeComplete, Q75). Certain when it is
// out even at the young end and from the earliest possible dose dates:
// F_c^lo past Limit^b_c,k (owner 2026-11-24) and, for k = 1, every
// later bracket closed (Q197). For EQ11 certainty needs today past L^b_c,
// which involves no dose date. A stop on NO_BIRTH_DATE or a missing anchor
// is never out.
func (r candidateResult) outOf(today Date) (out, certain bool) {
	switch {
	case !r.next.stop:
		return r.limits.lim.exceededBy(r.ownF(today)), !r.limits.laterAccepts && r.limits.limOwn.exceededBy(r.ownFLo(today))
	case hasReason(r.next.reasons, ReasonPreviousDoseDateUnknown):
		return r.limits.lc.exceededBy(today), r.limits.lcOwn.exceededBy(today)
	}
	return false, false
}

// uncertainCauses reports, for a candidate that is out but not certainly
// out, what its certainty waits on: the birth date (out from F_c^lo, or not
// out at b from F_c) and the dose dates (out at b from F_c, or not out from
// F_c^lo). With X = Limit^b exceeded by F_c and Y = Limit exceeded by
// F_c^lo, birth = ¬X ∨ Y and dose = X ∨ ¬Y: one alone when only that input
// is imprecise, both when neither alone or each alone would decide. An
// EQ11 stop involves no dose date: birth only.
func (r candidateResult) uncertainCauses(today Date) (birth, dose bool) {
	if r.next.stop {
		return true, false
	}
	x := r.limits.limOwn.exceededBy(r.ownF(today))
	y := r.limits.lim.exceededBy(r.ownFLo(today))
	return !x || y, x || !y
}

// deciding are the positions, ascending, whose exact date could decide
// whether a candidate that is out but not certainly out can still have its
// next dose (OUT_OF_AGE_UNCERTAIN's numbers, owner 2026-11-24). A position
// decides through a plan whose earliest date from the earliest possible
// anchors (F^lo = max(today, nextResult.lows)) is not past Limit^b_c,k, so
// that the plan could still be in age, and whose term from that position's
// latest possible date (planTerms) is above F^lo and past Limit_c,k, so
// that the term alone could put it out: with the other dates at their
// earliest, that position's date then moves the plan across a limit the
// birth range allows. A term that never exceeds the limit, or that the
// other terms dominate, cannot decide, and an exact date never does (its
// term is at most F^lo). Every position that can decide is listed: some
// plan must be in age at one of its dates and out at another.
func (r candidateResult) deciding(today Date) []int {
	var out []int
	for i, lo := range r.next.lows {
		lo = maxDate(today, lo)
		if r.limits.limOwn.exceededBy(lo) {
			continue
		}
		t := r.next.terms[i]
		if t.hasFirst && t.first.After(lo) && r.limits.lim.exceededBy(t.first) {
			out = append(out, 1)
		}
		if t.hasLatest && t.latest.After(lo) && r.limits.lim.exceededBy(t.latest) {
			out = append(out, r.next.latestPos)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// hasReason reports whether reasons hold one with code c.
func hasReason(reasons []Reason, c ReasonCode) bool {
	for _, r := range reasons {
		if r.Code == c {
			return true
		}
	}
	return false
}
