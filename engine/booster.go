package engine

import (
	"slices"

	"github.com/fugo101/vaxbook/ruleset"
)

// boosterAt wraps the per-birth-date result at of a segment's run with step 8's
// periodic booster (SAD §5.3 step 8, spec F05.2, EQ24; issue #17 In scope 7
// and 8). doses are the disease's records without the extra doses, and
// full their placement with every gap filled (forLength(math.MaxInt)). The
// dose positions after step 2 are n = those records plus the implied
// doses, and the records that make the last dose unknown are full's
// (undatedLast). The formulas use the facts date today in each segment
// so laterBooster can compare the same dates (issue #61, Q155).
func (dz diseaseModel) boosterAt(today Date, doses []givenDose, full placement, at func(birthEnd) endResult) func(birthEnd) endResult {
	if dz.booster == nil {
		return at
	}
	n, unknown := len(doses)+len(full.implied), full.undatedLast()
	return func(b birthEnd) endResult { return dz.withBooster(today, doses, n, unknown, at(b)) }
}

// undatedLast returns the records that make a booster's last dose unknown,
// by step 7's rule for PREVIOUS_DOSE_DATE_UNKNOWN at the booster position
// k = n + 1 (issue #17 In scope 7), sorted by ID: every floating level-4
// dose, and the record at position n when it is undated. pl is the
// placement with every gap filled (forLength(math.MaxInt)), so a level-4
// record numbered beyond the series holds its number, and position n is
// the highest position taken when no dose floats. A dated record there
// makes the last dose known even when an undated one sits below it.
func (pl placement) undatedLast() []string {
	top, holder := 0, givenDose{}
	for i, g := range pl.dated {
		if pl.steps[i] > top {
			top, holder = pl.steps[i], g
		}
	}
	for q, g := range pl.fixed {
		if q > top {
			top, holder = q, g
		}
	}
	var out []string
	for _, g := range pl.floating {
		out = append(out, g.id)
	}
	if top > 0 && !holder.dated && holder.id != "" {
		out = append(out, holder.id)
	}
	slices.Sort(out)
	return out
}

// withBooster is step 8 on one end result r. It applies when r is step 6's
// complete result with no blocking reason (asWalked's complete return) and
// the booster rule's afterSeries is one of r's candidate series; otherwise
// r stays as it is.
//
//   - Number n + 1: the booster continues the series and every booster
//     already given, which are counted, not checked (SAD §5.3 step 8
//     "Number").
//   - Last dose: the latest dated record at its today-capped R.Hi (step
//     7's convention). It is unknown when unknown is not empty: an undated
//     record may be the latest dose by step 7's rule at k = n + 1
//     (undatedLast).
//   - Every N: E = last + minInterval, Du = max(E, last + every), O =
//     Du + max(buffer, 7 days); it can be 🔴. The max keeps the due date
//     from falling before E when minInterval > every (or every is P0D),
//     where a dose on it would fail the minimum interval (P1).
//   - By season: E = last + minInterval; W is the first yearly window that
//     starts after the last dose and ends after max(today, E)
//     (seasonTarget); Du = max(E, W's start), O = W's end with no grace,
//     and never 🔴.
//   - Last dose unknown: treatAsDue gives E = Du = today, O = today +
//     max(buffer, 7 days), never 🔴; unknown (or absent) gives ⚪ with
//     PREVIOUS_DOSE_DATE_UNKNOWN for each such record and no next dose.
//
// The bucket is step 9's classify with a dose counted, without its
// ON_TRACK: the series is complete, not in progress. BOOSTER_DUE follows the
// step-6 reasons (COMPLETE, PRODUCT_NOT_IN_CATALOG), and the result has no
// products, since a booster rule names none. complete stays set, so the
// series later runs, maximum-age conclusions and catchUpAfterAge do not
// apply. laterRuns checks a booster next dose separately (issue #61,
// Q155). The result records the rule for layer 3 (endResult.booster).
func (dz diseaseModel) withBooster(today Date, doses []givenDose, n int, unknown []string, r endResult) endResult {
	rule := dz.booster
	if !r.complete || blocking(r.reasons) || !slices.ContainsFunc(r.series, func(c int) bool { return dz.series[c].id == rule.afterSeries }) {
		return r
	}
	r.k, r.products, r.booster = n+1, nil, rule.id
	if len(unknown) > 0 {
		if rule.treatAsDue {
			return r.boosterDue(today, NextDose{Number: n + 1, Earliest: today, Due: today, Overdue: rule.overdue(today)}, true)
		}
		r.bucket, r.reasons = BucketUnknown, slices.Clip(r.reasons)
		for _, id := range unknown {
			r.reasons = append(r.reasons, Reason{Code: ReasonPreviousDoseDateUnknown, Params: ReasonParams{Dose: id}})
		}
		return r
	}
	// unknown is empty, so the record at position n is dated.
	var last Date
	dated := false
	for _, g := range doses {
		if g.dated && (!dated || g.date.Hi.After(last)) {
			last, dated = g.date.Hi, true
		}
	}
	earliest := last.AddSpan(rule.minInterval)
	if rule.season == nil {
		due := maxDate(earliest, last.AddSpan(rule.every.span))
		return r.boosterDue(today, NextDose{Number: n + 1, Earliest: earliest, Due: due, Overdue: rule.overdue(due)}, false)
	}
	start, end := seasonTarget(*rule.season, last, maxDate(today, earliest))
	return r.boosterDue(today, NextDose{Number: n + 1, Earliest: earliest, Due: maxDate(earliest, start), Overdue: end}, true)
}

// boosterDue gives r the booster next dose nd, classified at today with a
// dose counted and without ON_TRACK, and appends BOOSTER_DUE.
func (r endResult) boosterDue(today Date, nd NextDose, neverRed bool) endResult {
	r.bucket, r.block, _ = classify(today, nd, true, neverRed)
	r.next, r.hasNext = nd, true
	r.reasons = append(slices.Clip(r.reasons), Reason{Code: ReasonBoosterDue})
	return r
}

// overdue returns the overdue date of a booster due on due: due +
// max(buffer, 7 days), buffer absent meaning 0.
func (b *boosterRule) overdue(due Date) Date {
	o := due.AddDays(OverdueGraceDays)
	if b.buffer.ok {
		o = maxDate(o, due.AddSpan(b.buffer.span))
	}
	return o
}

// seasonTarget returns the target window [start, end) of a seasonal booster
// (issue #17 In scope 7): the first yearly window of sw that starts after
// last and ends after after. A window from > to wraps the year end, so it
// ends in the year after it starts. A window starting before last's year
// starts before last, so the search begins in that year; a dose given in a
// window never makes that window due, and once after reaches a window's end
// the next one is chosen, so end > start always.
func seasonTarget(sw ruleset.SeasonWindow, last, after Date) (start, end Date) {
	wraps := sw.To.Month < sw.From.Month || sw.To.Month == sw.From.Month && sw.To.Day < sw.From.Day
	y, _, _ := last.YMD()
	for ; ; y++ {
		start, end = fromCivil(y, sw.From.Month, sw.From.Day), fromCivil(y, sw.To.Month, sw.To.Day)
		if wraps {
			end = fromCivil(y+1, sw.To.Month, sw.To.Day)
		}
		if start.After(last) && end.After(after) {
			return start, end
		}
	}
}

// boosterOverHistory wraps the per-birth-date result at, after layers 6
// and 7 (historyLayers), with step 8's unknown last dose for a series ⚪
// from the history. It implements SAD §5.3 step 8 and F05.12 (adult
// condition; issue #17 In scope 8). It applies to an end that layer 6 or 7
// just masked (its last reason is NOT_ENTERED, FORGOT_CHILDHOOD or
// DECLARED_UNKNOWN) when the disease has no dated dose record (dated; an
// extra dose counts), its booster rule in effect today has treatAsDue with
// afterSeries among the end's series, and the person is certainly an adult
// (pc.adult): the booster follows a complete primary series, and an infant's
// diseases stay in historyIncompletePending (EQ22).
//
// The end then becomes the booster due today: number = afterSeries' dose
// count + 1, E = Du = today, O = today + max(buffer, 7 days), never 🔴, so
// 🟠, estimated, with reasons exactly [BOOSTER_DUE]. The masked reasons and
// the history code are dropped: the history ⚪ is what triggers step 8
// here, and a blocking code on a 🟠 would break "a blocking reason makes
// the result ⚪". The disease then leaves historyIncompletePending. It
// keeps the end's series and later runs. The S5 ⚪ stays when today's
// rule lacks treatAsDue or a segment starting in (today, O] lacks a
// treatAsDue booster with the same number and overdue date (issue #61,
// Q156), read on that segment's run for the birth date (runAt,
// historyBoosterHolds; issue #82, Q187). When the check holds, the rules
// and series of those runs reach layer 3 as laterBooster's do
// (endResult.laterRules, endResult.laterSeries; issue #82, Q184), each
// run's extraDose rules with its booster rule (issue #97, Q254). The
// per-call later switch also controls this check, and its onClean hook
// sees the booster's overdue date (issue #82, PR79:5).
func (dz diseaseModel) boosterOverHistory(pc profileContext, today Date, dated bool, later *laterCfg, runAt func(Date) func(birthEnd) endResult, at func(birthEnd) endResult) func(birthEnd) endResult {
	rule := dz.booster
	if rule == nil || !rule.treatAsDue || dated || !pc.adult {
		return at
	}
	return func(b birthEnd) endResult {
		r := at(b)
		if n := len(r.reasons); r.bucket != BucketUnknown || n == 0 || !historyCode(r.reasons[n-1].Code) {
			return r
		}
		i := slices.IndexFunc(r.series, func(c int) bool { return dz.series[c].id == rule.afterSeries })
		if i < 0 {
			return r
		}
		number := dz.series[r.series[i]].length + 1
		overdue := rule.overdue(today)
		var rules, series []string
		if later != nil {
			if later.onClean != nil {
				later.onClean(overdue)
			}
			var ok bool
			if rules, series, ok = later.tl.historyBoosterHolds(today, number, overdue, b, runAt); !ok {
				return r
			}
		}
		r.k, r.products, r.reasons, r.booster, r.estimated = number, nil, nil, rule.id, true
		r.laterRules, r.laterSeries = rules, sortedIDs(append(slices.Clone(r.laterSeries), series...))
		return r.boosterDue(today, NextDose{Number: number, Earliest: today, Due: today, Overdue: overdue}, true)
	}
}

// historyCode reports whether c is a code that layer 6 or 7 appends.
func historyCode(c ReasonCode) bool {
	return c == ReasonNotEntered || c == ReasonForgotChildhood || c == ReasonDeclaredUnknown
}

// historyBoosterHolds checks that the inferred booster is due today with
// the same number and overdue date in every segment starting in (today,
// o], so an incompatible rule leaves the S5 history result in place
// (issue #61, Q156). In each such segment B, the treatAsDue booster rule
// must have overdue date o, and its afterSeries must be among the series
// of segment B's run for birth date b (runAt(B)(b): with no record its
// no-dose choice at B, with only undated records its candidates), with
// afterSeries' dose count + 1 = number; segment B's whole series list is
// not enough, since the run may choose another series there (issue #82,
// PR79:5, Q187). When every segment holds, it returns their booster rule
// IDs with the extraDose rules step 2 applied at each B (endResult.extraRules,
// issue #97, Q254) and each run's series (laterRun.seriesIDs, A3 doubt
// series included), sorted without repeats, for layer 3 (issue #82, Q184,
// Q190).
func (tl *diseaseTimeline) historyBoosterHolds(today Date, number int, o Date, b birthEnd, runAt func(Date) func(birthEnd) endResult) (rules, series []string, ok bool) {
	for i := 1; i < len(tl.starts); i++ {
		B := tl.starts[i]
		if !today.Before(B) || o.Before(B) {
			continue
		}
		m := tl.models[i]
		rule := m.booster
		if rule == nil || !rule.treatAsDue || rule.overdue(today) != o {
			return nil, nil, false
		}
		r := runAt(B)(b)
		k := slices.IndexFunc(r.series, func(c int) bool { return m.series[c].id == rule.afterSeries })
		if k < 0 || m.series[r.series[k]].length+1 != number {
			return nil, nil, false
		}
		rules = append(rules, rule.id)
		rules = append(rules, r.extraRules...)
		series = append(series, laterRun{at: B, dz: m, r: r}.seriesIDs()...)
	}
	return sortedIDs(rules), sortedIDs(series), true
}
