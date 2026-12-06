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
	// after the estimated delivery date (spec:382), so the engine decides it
	// from today.
	statePregnant
	// statePostpartum: status pregnant and dueDate < today ≤ dueDate +
	// postpartumMonths.
	statePostpartum
	// statePlanning: status planning, which never expires (spec:383).
	statePlanning
)

// pregnancyContext is the pregnancy flag of a validated input as the engine
// reads it: the state at today, and the flag's dates (zero unless the
// status is pregnant).
type pregnancyContext struct {
	state          pregnancyState
	dueDate, setAt Date
}

// pregnancyOf decides the pregnancy state of the flag p at today (issue #18
// In scope 4). Validate requires dueDate and setAt with status pregnant.
func pregnancyOf(p *Pregnancy, today Date) pregnancyContext {
	if p == nil {
		return pregnancyContext{}
	}
	switch p.Status {
	case PregnancyPlanning:
		return pregnancyContext{state: statePlanning}
	case PregnancyPregnant:
		pg := pregnancyContext{dueDate: p.DueDate, setAt: p.SetAt}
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

// liveLookBackMonths is how long before setAt a live dose is in the window
// of LIVE_VACCINE_BEFORE_PREGNANCY: [setAt − 3 months, setAt] (spec F05.7,
// SAD §5.1 display constants). It is an engine constant next to
// postpartumMonths, not a rule field (issue #18 In scope 6).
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
//   - LIVE_VACCINE_BEFORE_PREGNANCY, once: the profile is pregnant at today
//     and some record with no step-1 problem is possibly live and possibly
//     in the window [setAt − liveLookBackMonths, setAt]. Possibly live: its
//     product is a live catalog product (any disease, retired included), or
//     it has no catalog product (none, or a freeProduct) while some catalog
//     product that lists the disease is live. Possibly in the window: its
//     date range overlaps it, or it is a level-4 record. An unknown product
//     or date is never read as safer than a known one (P1).
//   - PRE_PREGNANCY, once: the profile is planning, a prePregnancy rule of
//     the disease is in effect today, and a has a next dose.
func (dz diseaseModel) pregnancyNotes(a Assessment, doses []givenDose, pc profileContext, applied []string) (Assessment, []string) {
	switch pc.preg.state {
	case statePregnant:
		window := Range{Lo: pc.preg.setAt.AddMonths(-liveLookBackMonths), Hi: pc.preg.setAt}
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
