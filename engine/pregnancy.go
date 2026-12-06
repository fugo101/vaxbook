package engine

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
