package ruleset

// offerings holds what the EXTRA_DOSE_PRODUCT_OFFERED_BEFORE_MAX_AGE check
// reads beyond the rule: every series of the snapshot and the retired flag
// of each product ID (the first product's for a repeated ID).
type offerings struct {
	series  []Series
	retired map[string]bool
}

// offeredEarly returns the IDs, in rule-set order, of the series of r's
// disease that can offer product x for a dose that r could set aside
// (issue #85, Q177). A series can offer x when its window overlaps r's
// (boundsOverlap) and it is x's own series, or it is a generic series and
// x's own series do not cover every day the two windows share (the engine
// gives a generic series every product with no series of its own in
// effect). A retired x is never offered. It can offer x too early when,
// for some plan and dose k, the earliest age the series can show dose k is
// not certainly at or after maxAge (offersAtOrAfter).
func (o offerings) offeredEarly(r Rule, x string, maxAge Span) []string {
	if o.retired[x] {
		return nil
	}
	var ids []string
	for _, sr := range o.series {
		if sr.Disease != r.Disease || !boundsOverlap(sr.ValidFrom, sr.ValidTo, r.ValidFrom, r.ValidTo) {
			continue
		}
		switch {
		case sr.Product != nil && *sr.Product == x:
		case sr.Product == nil && !o.ownCover(r, x, sr):
		default:
			continue
		}
		if !offersAtOrAfter(maxAge, sr, countedLow(o.series, sr, maxAge)) {
			ids = append(ids, sr.ID)
		}
	}
	return ids
}

// ownCover reports whether x's own series of r's disease cover every day
// that generic series g's window and r's window share.
func (o offerings) ownCover(r Rule, x string, g Series) bool {
	from, to := later(g.ValidFrom, r.ValidFrom), earlier(g.ValidTo, r.ValidTo)
	cur := from // nil: unbounded below
	for {
		moved := false
		for _, sr := range o.series {
			if sr.Disease != r.Disease || sr.Product == nil || *sr.Product != x || emptyWindow(sr.ValidFrom, sr.ValidTo) {
				continue
			}
			f, t := usableDate(sr.ValidFrom), usableDate(sr.ValidTo)
			if f != nil && (cur == nil || f.compare(*cur) > 0) {
				continue // starts after cur
			}
			if t == nil {
				return true
			}
			if cur == nil || t.compare(*cur) > 0 {
				cur, moved = t, true
			}
		}
		if to != nil && cur != nil && cur.compare(*to) >= 0 {
			return true
		}
		if !moved {
			return false
		}
	}
}

// later returns the later usable bound, nil (unbounded below) when neither is usable.
func later(a, b *Date) *Date {
	a, b = usableDate(a), usableDate(b)
	if a == nil || b != nil && b.compare(*a) > 0 {
		return b
	}
	return a
}

// earlier returns the earlier usable bound, nil (unbounded above) when neither is usable.
func earlier(a, b *Date) *Date {
	a, b = usableDate(a), usableDate(b)
	if a == nil || b != nil && b.compare(*a) < 0 {
		return b
	}
	return a
}

// countedLow returns, per dose position j (0-based), a lower bound in days
// of (the date of a dose that c's walk counts at position j) − (birth +
// maxAge), for every birth date: over every plan of c's rule versions in
// any window, the best of its terms less the plan's tolerance in days
// (doseMargin). The series are those under which c's walk can count a
// dose (SAD §5.3 step 5 "Rule versions", F05.10): for a product series,
// every series of its product (product group), in any window, since an
// older one can count a dose of a product with no series; for a generic
// series, every series of the disease in any window, since a product with
// no series today counts under its own older series. A plan counts a dose
// that meets its minimums less the tolerance (A7).
func countedLow(series []Series, c Series, maxAge Span) []int {
	reach := func(sr Series) bool {
		return sr.Disease == c.Disease && !emptyWindow(sr.ValidFrom, sr.ValidTo) &&
			(c.Product == nil || sr.Product != nil && *sr.Product == *c.Product)
	}
	n := 0
	for _, sr := range series {
		if reach(sr) {
			for _, pl := range sr.Plans {
				n = max(n, len(pl.Doses))
			}
		}
	}
	low := make([]int, 0, n)
	for j := range n {
		best, set := 0, false
		for _, sr := range series {
			if !reach(sr) {
				continue
			}
			for _, pl := range sr.Plans {
				if len(pl.Doses) <= j {
					continue
				}
				m := doseMargin(pl.Doses[j], j, low, maxAge) - toleranceDays(pl.Doses[j].Tolerance)
				if !set || m < best {
					best, set = m, true
				}
			}
		}
		low = append(low, best)
	}
	return low
}

// doseMargin returns a lower bound in days of (the earliest date of dose
// rule d at position j, 0-based) − (birth + maxAge), for every birth date:
// the best of its terms, which are birth itself, birth + minAge, low_{j−1}
// then minInterval and low_0 then minIntervalFromFirst (each present and
// valid; low as countedLow). A step after a dose adds at least 28 days a
// month: a calendar month is never shorter.
func doseMargin(d DoseRule, j int, low []int, maxAge Span) int {
	best := margin(Span{N: 0, Unit: Days}, maxAge)
	if d.MinAge != nil && d.MinAge.valid() {
		best = max(best, margin(*d.MinAge, maxAge))
	}
	if j > 0 {
		if d.MinInterval != nil && d.MinInterval.valid() {
			best = max(best, low[j-1]+lowDays(*d.MinInterval))
		}
		if d.MinIntervalFromFirst != nil && d.MinIntervalFromFirst.valid() {
			best = max(best, low[0]+lowDays(*d.MinIntervalFromFirst))
		}
	}
	return best
}

// margin returns a lower bound in days of (birth + s) − (birth + maxAge)
// for every birth date. Within one unit family it is exact for months,
// counting the extra months as 28 days each and the missing ones as 31;
// otherwise a month of s counts 28 days and a month of maxAge 31 (SAD §5.2
// span comparison). So margin(s, maxAge) ≥ 0 iff SpanAtMost(maxAge, s).
func margin(s, maxAge Span) int {
	a, x := of(s), of(maxAge)
	switch {
	case x.months == 0:
		return 28*a.months + a.days - x.days
	case a.months >= x.months:
		return 28*(a.months-x.months) + a.days
	}
	return a.days - 31*(x.months-a.months)
}

// lowDays returns s in days with a month counted as 28.
func lowDays(s Span) int {
	m := of(s)
	return 28*m.months + m.days
}

// offersAtOrAfter reports whether every plan of sr shows each dose k
// certainly at or after birth + maxAge: the next-dose earliest date is the
// latest of birth, birth + minAge_k, the latest dose + minInterval_k and
// dose 1 + minIntervalFromFirst_k, each at least a counted dose's date, so
// a non-negative doseMargin is enough. The dose's own terms carry no
// tolerance: it lowers only the check of a given dose (EQ27).
func offersAtOrAfter(maxAge Span, sr Series, low []int) bool {
	for _, pl := range sr.Plans {
		for k, d := range pl.Doses {
			if doseMargin(d, k, low, maxAge) < 0 {
				return false
			}
		}
	}
	return true
}

// toleranceDays returns a valid tolerance in days or weeks in days, else 0.
func toleranceDays(t *Span) int {
	if t == nil || !t.valid() || t.Unit != Days && t.Unit != Weeks {
		return 0
	}
	return of(*t).days
}
