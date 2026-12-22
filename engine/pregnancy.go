package engine

import "slices"

// The pregnancy part of the engine (SAD §5.3 step 10 layers 1, 3 and 4 and
// the pregnancy block after layer 8; spec F05.6, F05.7, F05.8, F05.11;
// issue #18).

// postpartumMonths is how long after the delivery date the profile is
// postpartum (spec F05.7, SAD §5.1 display constants): the "sau sinh — hỏi
// bác sĩ" ("after delivery — ask a doctor") note's window. It is an engine
// constant, not a rule field (issue #18 In scope 4).
const postpartumMonths = 3

// pregnancyState is the pregnancy state of a profile at today (issue #18
// In scope 4). Its zero value is no pregnancy state: the behaviour of main
// before S7.
type pregnancyState uint8

const (
	_ pregnancyState = iota // the zero value, no pregnancy state
	// statePregnant: status pregnant and today ≤ dueDate. The flag turns off
	// after the estimated delivery date (F05.7 "Pregnant"), so the engine
	// decides it from today.
	statePregnant
	// statePostpartum: status pregnant and dueDate < today ≤ dueDate +
	// postpartumMonths.
	statePostpartum
	// statePlanning: status planning, which never expires (F05.7 "Planning a
	// pregnancy").
	statePlanning
)

// pregnancyContext is the pregnancy flag of a validated input as the engine
// reads it: the state at today, the estimated delivery date, and the day the
// live-vaccine look-back counts from (both zero unless the status is
// pregnant).
type pregnancyContext struct {
	state   pregnancyState
	dueDate Date
	// lookBackFrom is the earliest of setAt, dueDate − pregnancyMonths and
	// today (spec F05.7, issue #117).
	lookBackFrom Date
}

// pregnancyOf decides the pregnancy state of the flag p at today (issue #18 In
// scope 4). Validate requires dueDate and setAt with status pregnant. The
// pregnancy may have begun before the flag was turned on, as early as
// dueDate − pregnancyMonths, so a late setAt never shortens the look-back
// (issue #117). A setAt after today or after dueDate needs no other handling.
func pregnancyOf(p *Pregnancy, today Date) pregnancyContext {
	if p == nil {
		return pregnancyContext{}
	}
	switch p.Status {
	case PregnancyPlanning:
		return pregnancyContext{state: statePlanning}
	case PregnancyPregnant:
		from := minDate(p.SetAt, p.DueDate.AddMonths(-pregnancyMonths))
		pg := pregnancyContext{dueDate: p.DueDate, lookBackFrom: notAfter(from, today)}
		switch {
		case !today.After(p.DueDate):
			pg.state = statePregnant
		case !today.After(p.DueDate.AddMonths(postpartumMonths)):
			pg.state = statePostpartum
		}
		return pg
	}
	return pregnancyContext{}
}

// recordOnly reports whether the disease is information only at today's
// segment, infoOnly or pregnancyInfoOnly: it never walks, so assess stops
// after steps 1–2, before step 3's NO_SERIES_IN_EFFECT, with no seriesUsed
// (issue #16 In scope 4, issue #18 In scope 5). topLayers then gives it
// layer 1's infoOnly, or, for pregnancyInfoOnly while pregnant, layer 4's
// inPregnancy.
func (dz diseaseModel) recordOnly() bool {
	return dz.infoOnly || dz.pregnancyInfoOnly
}

// pregnancyMonths is the longest time from the start of a pregnancy to dueDate
// that the look-back assumes. It equals the spec's entry window for the
// estimated delivery date, "at most 10 calendar months ahead" (F05.7), which
// the API checks on save.
const pregnancyMonths = 10

// liveLookBackMonths is how long before lookBackFrom a live dose is in the
// window of LIVE_VACCINE_BEFORE_PREGNANCY: [lookBackFrom − 3 months, today]
// (spec F05.7, SAD §5.1 display constants; issue #64 part 2). It and
// pregnancyMonths are engine constants next to postpartumMonths, not rule
// fields (issue #18 In scope 6).
const liveLookBackMonths = 3

// pregnancyNotes appends the notes decided before layers 1–4 to the
// assessment a of dz (SAD §5.3 step 10, issue #18 In scope 6), on every
// path of assess, so that a higher layer keeps them as masked reasons.
// doses are every record of the disease, extra doses and records with a
// step-1 problem included. It returns a and applied, the rules applied to
// a, with the prePregnancy rules added when PRE_PREGNANCY is emitted, so
// that a rule suspension of one gives ⚪ (layer 3). Neither note changes the
// bucket, the block or the dates.
//
//   - LIVE_VACCINE_BEFORE_PREGNANCY, once: the profile is pregnant at today and
//     some record with no step-1 problem is possibly live and possibly in the
//     window [lookBackFrom − liveLookBackMonths, today]: in the months before
//     the pregnancy may have begun, or since (issues #64 part 2, #117); a
//     record after today is a step-1 problem, so it never counts. Possibly live: its product is a live catalog
//     product (any disease, retired included), or it has no catalog product
//     (none, or a freeProduct) while some catalog product that lists the
//     disease is live. Possibly in the window: its date range overlaps it, or
//     it is a level-4 record. An unknown product or date is never read as safer
//     than a known one (P1).
//   - PRE_PREGNANCY, once: the profile is planning, a prePregnancy rule of
//     the disease is in effect today, and a has a next dose.
func (dz diseaseModel) pregnancyNotes(a Assessment, doses []givenDose, pc profileContext, today Date, applied []string) (Assessment, []string) {
	switch pc.preg.state {
	case statePregnant:
		window := Range{Lo: pc.preg.lookBackFrom.AddMonths(-liveLookBackMonths), Hi: today}
		if slices.ContainsFunc(doses, func(g givenDose) bool {
			live := dz.live[g.product] || g.product == "" && dz.hasLive
			return len(g.problems) == 0 && live && (!g.dated || g.date.Intersects(window))
		}) {
			a.Reasons = append(a.Reasons, Reason{Code: ReasonLiveVaccineBeforePregnancy})
		}
	case statePlanning:
		if len(dz.prePregnancy) > 0 && a.NextDose != nil {
			a.Reasons = append(a.Reasons, Reason{Code: ReasonPrePregnancy})
			applied = append(applied, dz.prePregnancy...)
		}
	}
	return a, applied
}

// afterLayerEight applies the pregnancy block after layer 8 to the assessment a
// of dz (SAD §5.3 step 10; issue #18 In scope 7). It runs only when layer 8
// decided, that is when a still has a next dose: layers 1–5 and every ⚪ have
// none. doses are every record of the disease. A live item is one whose
// products, as layer 8 listed them before any removal, are non-empty and all
// live; an item with no products is never one.
//
//   - Pregnant: the live products are removed, and products is omitted
//     when none is left; the dates, the cap and the bucket stay. A live
//     item in 🔴, 🟠 or 🟡 becomes pregnancyDeferred, with
//     PREGNANCY_DEFERRED last and no next dose; a live item in
//     notYetScheduled, or in ✅ with ON_TRACK, gets POSTPARTUM_ASK_DOCTOR
//     when the month of its due date, or of liveDue when earlier, is on or
//     before the month of dueDate. liveDue is the earliest due date over
//     the birth dates step 4 compared that are live items (zero for none):
//     with an imprecise birth date the month test runs per birth date, so
//     an older date whose dose falls by the delivery month gets the note
//     too (issue #64 part 2 D5, finding 1-4).
//   - Postpartum: a live item gets POSTPARTUM_ASK_DOCTOR, products kept,
//     until the disease has a record certainly after the delivery date
//     (R.Lo > dueDate).
func (dz diseaseModel) afterLayerEight(a Assessment, doses []givenDose, pc profileContext, liveDue Date) Assessment {
	if a.NextDose == nil {
		return a
	}
	liveItem := dz.allLive(a.Products)
	switch pc.preg.state {
	case statePregnant:
		a.Products = slices.DeleteFunc(slices.Clone(a.Products), func(p string) bool { return dz.live[p] })
		if len(a.Products) == 0 {
			a.Products = nil
		}
		switch {
		case !liveItem:
		case a.Bucket == BucketOverdue || a.Bucket == BucketDue || a.Bucket == BucketUpcoming:
			a.Bucket, a.Block = "", BlockPregnancyDeferred
			a.NextDose, a.Products = nil, nil
			a.Reasons = append(a.Reasons, Reason{Code: ReasonPregnancyDeferred})
		case a.Block == BlockNotYetScheduled || a.Bucket == BucketComplete && hasReason(a.Reasons, ReasonOnTrack):
			due := a.NextDose.Due
			if !liveDue.IsZero() {
				due = minDate(due, liveDue)
			}
			if monthIndex(due) <= monthIndex(pc.preg.dueDate) {
				a.Reasons = append(a.Reasons, Reason{Code: ReasonPostpartumAskDoctor})
			}
		}
	case statePostpartum:
		ended := slices.ContainsFunc(doses, func(g givenDose) bool { return g.dated && g.date.Lo.After(pc.preg.dueDate) })
		if liveItem && !ended {
			a.Reasons = append(a.Reasons, Reason{Code: ReasonPostpartumAskDoctor})
		}
	}
	return a
}

// noLiveCandidates removes, while the profile is pregnant at today, every
// live product the reasons of the assessment a of dz name, masked reasons
// included, so that no reason names a live product the profile cannot be
// given now (owner decision 2026-12-06, PR #51; issue #64 part 1; SAD §5.3
// step 10, the pregnancy block after layer 8):
//
//   - SAFEST_SERIES and AGE_AT_START_UNCERTAIN: each candidate whose
//     product is a live catalog product is removed, and the reason is
//     dropped when fewer than two candidates are left. A generic candidate
//     (no product) stays.
//   - ALTERNATIVE_PLANS: dropped when its series' product is live
//     (liveSeries). A generic series stays.
//   - A reason that repeats an earlier one (reasonKey) after the removal is
//     dropped, the first kept (pr51:6).
//
// It runs on every path of assess and changes nothing else: seriesUsed, the
// dates, the cap and the bucket stay as layer 8 and layers 1–4 decided them.
// While pregnant those already leave out the live candidates when a
// non-live one is left (noDoseResult, liveDrop; issue #64 part 2), and this
// removal covers the dates where none is. All three codes are
// informational, so no verdict changes.
func (dz diseaseModel) noLiveCandidates(a Assessment, pc profileContext) Assessment {
	if pc.preg.state != statePregnant || !slices.ContainsFunc(a.Reasons, dz.namesLive) {
		return a
	}
	reasons := make([]Reason, 0, len(a.Reasons))
	listed := map[string]bool{}
	for _, r := range a.Reasons {
		switch r.Code {
		case ReasonSafestSeries, ReasonAgeAtStartUncertain:
			r.Params.Candidates = slices.DeleteFunc(slices.Clone(r.Params.Candidates), func(c SeriesRef) bool { return dz.live[c.Product] })
			if len(r.Params.Candidates) < 2 {
				continue
			}
		case ReasonAlternativePlans:
			if dz.liveSeries(r.Params.Series) {
				continue
			}
		}
		if k := reasonKey(r); !listed[k] {
			listed[k] = true
			reasons = append(reasons, r)
		}
	}
	if len(reasons) == 0 {
		reasons = nil
	}
	a.Reasons = reasons
	return a
}

// namesLive reports whether the reason r names a live product that
// noLiveCandidates removes: a live candidate of SAFEST_SERIES or
// AGE_AT_START_UNCERTAIN, or the live series of ALTERNATIVE_PLANS. A
// repeated reason can only come from such a removal, so this is the whole
// condition for noLiveCandidates to change a.
func (dz diseaseModel) namesLive(r Reason) bool {
	switch r.Code {
	case ReasonSafestSeries, ReasonAgeAtStartUncertain:
		return slices.ContainsFunc(r.Params.Candidates, func(c SeriesRef) bool { return dz.live[c.Product] })
	case ReasonAlternativePlans:
		return dz.liveSeries(r.Params.Series)
	}
	return false
}

// liveSeries reports whether the series of dz with the ID id has a live
// catalog product. A generic series (no product) is never one.
func (dz diseaseModel) liveSeries(id string) bool {
	return slices.ContainsFunc(dz.series, func(s seriesModel) bool { return s.id == id && s.product != "" && dz.live[s.product] })
}

// liveCand reports whether the series c of dz is a live candidate: its own
// product is a live catalog product, retired included (issue #64 part 2,
// as liveSeries). A generic series (no product) is never one.
func (dz diseaseModel) liveCand(c int) bool {
	s := dz.series[c]
	return s.product != "" && dz.live[s.product]
}

// nonLive returns the candidates of cands that are not live candidates
// (liveCand), in order.
func (dz diseaseModel) nonLive(cands []int) []int {
	var out []int
	for _, c := range cands {
		if !dz.liveCand(c) {
			out = append(out, c)
		}
	}
	return out
}

// offersNonLive reports whether the series c of dz offers a product that
// is not live (productsFor): a non-live candidate that can be given while
// pregnant. A generic series with no generic product, or a series whose
// product is retired, offers none, so it is not a non-live candidate left
// (noDoseResult, liveDrop; issue #64 part 2, P1).
func (dz diseaseModel) offersNonLive(c int) bool {
	return slices.ContainsFunc(dz.productsFor([]int{c}), func(p string) bool { return !dz.live[p] })
}

// allLive reports whether products are non-empty and all live: the
// products of a live item (afterLayerEight).
func (dz diseaseModel) allLive(products []string) bool {
	return len(products) > 0 && !slices.ContainsFunc(products, func(p string) bool { return !dz.live[p] })
}

// pregnantItem is what step 4 compares while pregnant besides F05.5's
// rules (compareResults, issue #64 part 2 D8): whether an evaluated date's
// result is a live item. Its zero value is "not pregnant", which step 4
// never reads.
type pregnantItem uint8

const (
	_ pregnantItem = iota // not pregnant: step 4 does not compare items
	// itemNotLive: pregnant, and the result has no next dose or a product
	// that is not live.
	itemNotLive
	// itemLive: pregnant, and the result has a next dose whose products
	// are non-empty and all live.
	itemLive
)

// itemOf returns the pregnantItem of r, the result of one evaluated date
// while pregnant.
func (dz diseaseModel) itemOf(r endResult) pregnantItem {
	if r.hasNext && dz.allLive(r.products) {
		return itemLive
	}
	return itemNotLive
}

// monthIndex is d's calendar month as one number, for comparing months.
func monthIndex(d Date) int {
	y, m, _ := d.YMD()
	return y*12 + m
}
