package engine

import (
	"slices"

	"github.com/fugo101/vaxbook/ruleset"
)

// boosterAt wraps the per-birth-date result at of today's run with step 8's
// periodic booster (SAD §5.3 step 8, spec F05.2, EQ24; issue #17 In scope 7
// and 8). doses are the disease's records without the extra doses, and n
// its dose positions after step 2: those records plus the implied doses.
// assessBase installs it before the later runs, so a booster is judged on
// today's segment only (In scope 4).
func (dz diseaseModel) boosterAt(today Date, doses []givenDose, n int, at func(birthEnd) endResult) func(birthEnd) endResult {
	if dz.booster == nil {
		return at
	}
	return func(b birthEnd) endResult { return dz.withBooster(today, doses, n, at(b)) }
}

// withBooster is step 8 on one end result r. It applies when r is step 6's
// complete result with no blocking reason (asWalked's complete return) and
// the booster rule's afterSeries is one of r's candidate series; otherwise
// r stays as it is.
//
//   - Number n + 1: the booster continues the series and every booster
//     already given, which are counted, not checked (sad:299).
//   - Last dose: the latest dated record at its today-capped R.Hi (step
//     7's convention). It is unknown when an undated record may be the
//     latest dose by step 7's rule (undatedLatest) on some candidate.
//   - Every N: E = last + minInterval, Du = last + every, O = Du +
//     max(buffer, 7 days); it can be 🔴.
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
// later runs return at once, and no maximum-age conclusion or
// catchUpAfterAge applies (In scope 7, bypass Default). The result records
// the rule for layer 3 (endResult.booster).
func (dz diseaseModel) withBooster(today Date, doses []givenDose, n int, r endResult) endResult {
	rule := dz.booster
	if !r.complete || blocking(r.reasons) || !slices.ContainsFunc(r.series, func(c int) bool { return dz.series[c].id == rule.afterSeries }) {
		return r
	}
	r.k, r.products, r.booster = n+1, nil, rule.id
	var unknown []string
	for i, c := range r.series {
		unknown = append(unknown, r.cands[i].walk.undatedLatest(dz.series[c].length)...)
	}
	var last Date
	dated := false
	for _, g := range doses {
		if g.dated && (!dated || g.date.Hi.After(last)) {
			last, dated = g.date.Hi, true
		}
	}
	if !dated && len(unknown) == 0 {
		// Step 7's rule found no undated latest dose, yet no record is
		// dated: only level-4 records numbered beyond the series are left
		// (the counted positions are implied), and each may be the latest.
		for _, g := range doses {
			unknown = append(unknown, g.id)
		}
	}
	if len(unknown) > 0 {
		if rule.treatAsDue {
			return r.boosterDue(today, NextDose{Number: n + 1, Earliest: today, Due: today, Overdue: rule.overdue(today)}, true)
		}
		slices.Sort(unknown)
		r.bucket, r.reasons = BucketUnknown, slices.Clip(r.reasons)
		for _, id := range slices.Compact(unknown) {
			r.reasons = append(r.reasons, Reason{Code: ReasonPreviousDoseDateUnknown, Params: ReasonParams{Dose: id}})
		}
		return r
	}
	earliest := last.AddSpan(rule.minInterval)
	if rule.season == nil {
		due := last.AddSpan(rule.every.span)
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
