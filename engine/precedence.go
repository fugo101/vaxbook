package engine

import (
	"slices"

	"github.com/fugo101/vaxbook/ruleset"
)

// The precedence over the profile context (SAD §5.3 steps 10 and 11, EQ21,
// EQ23; issues #16 and #18). Layers are applied lowest first, and the
// highest layer that applies decides the bucket or block. The reason order
// is that of SAD §5.3 step 10 "Layer order and masked reasons" and SAD §5.4:
//
//   - At each evaluated birth date, reasons[] is the walk's reasons, layer
//     5's OUT_OF_AGE included, then the codes of layers 7 (DECLARED_UNKNOWN)
//     and 6 (NOT_ENTERED, FORGOT_CHILDHOOD). historyLayers appends them
//     before step 4's comparison, so a ⚪ from that comparison can list an
//     earlier date's reasons after a later date's layer 6 or 7 code.
//   - DOSE_POSSIBLY_EXTRA (issue #56) is not a layer code: it follows every
//     reason of the counted reading, its layer 7 and 6 codes included, and
//     the removed reading's NOT_ENTERED when step 2 adds it (issue #81,
//     Q179).
//   - After step 4, once: the S7 notes decided before layers 1–4
//     (LIVE_VACCINE_BEFORE_PREGNANCY, PRE_PREGNANCY), the codes of layers 4
//     (IN_PREGNANCY), 3 (SUSPENDED), 2 (DECLARED_*) and 1 (INFO_ONLY), and
//     last the codes of the pregnancy block after layer 8
//     (PREGNANCY_DEFERRED, POSTPARTUM_ASK_DOCTOR; issue #18 Acceptance
//     criterion 8).
//
// So the deciding layer's code comes last when layers 1–4 decide and on
// pregnancyDeferred. On a result decided by layers 5–8 the pregnancy notes
// follow the deciding code (for example [ON_TRACK,
// LIVE_VACCINE_BEFORE_PREGNANCY, POSTPARTUM_ASK_DOCTOR]), and layer 5's
// OUT_OF_AGE may be followed by LIVE_VACCINE_BEFORE_PREGNANCY.
//
//   - Layer 1 (information only) stops assess after steps 1–2, before step
//     3's NO_SERIES_IN_EFFECT; topLayers gives it its block. A
//     pregnancyInfoOnly disease stops there too, and is layer 1 only when
//     the profile is not pregnant (issue #18 In scope 5).
//   - Layers 2, 3 and 4 depend on neither birth end, so topLayers runs them
//     once, on every path of assess, the early returns included.
//   - Layer 4 (pregnancy) is inPregnancy: the profile is pregnant at today
//     and the disease is pregnancyConsider or pregnancyInfoOnly.
//   - Layer 5 is conclude's outOfAge on a walk (candidates.go), and
//     certainlyOutNoWalk over a step-1 or step-2 ⚪.
//   - Layers 6 and 7 of the profile context run per evaluated birth date
//     (historyLayers), so step 4 compares ends that already carry them.

// adultAgeYears is the age from which a person is an adult (spec F03.5,
// "aged 18 or older"): NOT_ENTERED and FORGOT_CHILDHOOD carry the adult
// quick button's variant only from it (issue #16 In scope 7).
const adultAgeYears = 18

// profileContext is the profile context of one input as the layers read it
// (issue #16). Its zero value is a profile with no history status, no
// declaration and no suspension: the behaviour of main before S5.
type profileContext struct {
	status HistoryStatus // "" when absent
	at     Date          // historyStatusAt, read as today when after today
	// adult: the person is at least adultAgeYears old at the latest birth
	// date, so certainly an adult; never with no birth date.
	adult bool
	decls map[string]Declaration // by disease, those Engine.applies reads; Validate allows one each
	// diseases, series and rules are the IDs that a disease, a series or
	// (since S6) a rule suspension names. An ID the snapshot does not have
	// matches nothing.
	diseases, series, rules map[string]bool
	// preg is the pregnancy flag at today (since S7, issue #18 In scope 4).
	preg pregnancyContext
}

// profileOf builds the profile context of a validated input with the birth
// range prepare made from it. It keeps only the declarations e reads
// (Engine.applies, issue #62), and reads a historyStatusAt or a declaration
// createdAt after today as today (notAfter, issue #62): layers 6 and 7 mask
// the milestones due before the day, a set that only grows with the day,
// so this masks at least as much as the true day, which is at most today,
// would.
func (e *Engine) profileOf(in Input, birth birthRange) profileContext {
	pc := profileContext{at: notAfter(in.Profile.HistoryStatusAt, in.Today), preg: pregnancyOf(in.Profile.Pregnancy, in.Today)}
	if s := in.Profile.HistoryStatus; s != nil {
		pc.status = *s
	}
	pc.adult = birth.known && !birth.r.Hi.AddSpan(ruleset.Span{N: adultAgeYears, Unit: ruleset.Years}).After(in.Today)
	for _, d := range in.Declarations {
		if !e.applies(d) {
			continue
		}
		if pc.decls == nil {
			pc.decls = make(map[string]Declaration, len(in.Declarations))
		}
		d.CreatedAt = notAfter(d.CreatedAt, in.Today)
		pc.decls[d.Disease] = d
	}
	for _, s := range in.Suspensions {
		var m *map[string]bool
		switch s.Kind {
		case SuspendDisease:
			m = &pc.diseases
		case SuspendSeries:
			m = &pc.series
		case SuspendRule:
			m = &pc.rules
		default:
			continue
		}
		if *m == nil {
			*m = map[string]bool{}
		}
		(*m)[s.ID] = true
	}
	return pc
}

// acknowledged returns the code of disease's active acknowledged
// declaration (layer 2, F04.6, EQ23), or "" when it has none. immune,
// doctorAdvisedAgainst and declined are always active; postponedUntil is
// active iff today < until, so on until the computed result returns.
func (pc profileContext) acknowledged(disease string, today Date) ReasonCode {
	d, ok := pc.decls[disease]
	if !ok {
		return ""
	}
	switch d.Kind {
	case DeclaredImmune:
		return ReasonDeclaredImmune
	case DeclaredDoctorAdvisedAgainst:
		return ReasonDeclaredDoctorAdvisedAgainst
	case DeclaredDeclined:
		return ReasonDeclaredDeclined
	case DeclaredPostponedUntil:
		if today.Before(d.Until) {
			return ReasonDeclaredPostponedUntil
		}
	}
	return ""
}

// historyDeclaration returns disease's history declaration (unknown or
// confirmedNotVaccinated), if it has one.
func (pc profileContext) historyDeclaration(disease string) (Declaration, bool) {
	d, ok := pc.decls[disease]
	return d, ok && (d.Kind == DeclaredUnknown || d.Kind == DeclaredConfirmedNotVaccinated)
}

// topLayers applies layers 4, 3, 2 and 1 to the assessment a of dz, on
// every path of assess (issue #16 In scope 3–6, issue #18 In scope 5). A
// profile pregnant at today appends IN_PREGNANCY for a pregnancyConsider or
// pregnancyInfoOnly disease; a disease suspension of dz, a series
// suspension of a series in influencing, or (since S6) a rule suspension of
// a rule in applied, the rules assess applied to a (with those of the later
// runs that agreed: their booster rules, issue #82, Q166, Q184, and the
// extraDose rules step 2 applied at their boundary, issue #97, Q254),
// appends SUSPENDED (F11.8, SAD §5.3 step 10 layer 3, issue #17 In scope
// 9). influencing is the series that produced the result
// (diseaseModel.influencing):
// a.SeriesUsed, the series of every later run that joined the merge, of
// every Q109 twin the series later runs read at a boundary they skip, of
// every later segment's run a booster agreed with and of every agreeing
// evaluated birth date, each with A3's doubt series, and the removed
// reading's set when the readings agree (issue #53, #54, Q131 (a); issue
// #81, Q164, Q168, Q181; issue #82, Q165, Q166, Q183, Q184, Q190). It is
// empty when a.SeriesUsed is, so an outOfAge with no seriesUsed is not
// touched by a series suspension, and a suspended rule that did not apply
// changes nothing. An active acknowledged declaration appends its DECLARED_*
// code; an information-only disease (infoOnly, or pregnancyInfoOnly when not
// pregnant) appends INFO_ONLY. The highest that applies decides: infoOnly,
// else acknowledged, else ⚪, else inPregnancy. When one decides, the next
// dose and products are dropped, and seriesUsed and estimated stay.
func (dz diseaseModel) topLayers(a Assessment, pc profileContext, today Date, applied, influencing []string) Assessment {
	pregnant := pc.preg.state == statePregnant
	inPregnancy := pregnant && (dz.pregnancyConsider || dz.pregnancyInfoOnly)
	suspended := pc.diseases[dz.id] || slices.ContainsFunc(influencing, func(id string) bool { return pc.series[id] }) ||
		slices.ContainsFunc(applied, func(id string) bool { return pc.rules[id] })
	ack := pc.acknowledged(dz.id, today)
	if inPregnancy {
		a.Reasons = append(a.Reasons, Reason{Code: ReasonInPregnancy})
	}
	if suspended {
		a.Reasons = append(a.Reasons, Reason{Code: ReasonSuspended})
	}
	if ack != "" {
		a.Reasons = append(a.Reasons, Reason{Code: ack})
	}
	switch {
	case dz.infoOnly || dz.pregnancyInfoOnly && !pregnant:
		a.Reasons = append(a.Reasons, Reason{Code: ReasonInfoOnly})
		a.Bucket, a.Block = "", BlockInfoOnly
	case ack != "":
		a.Bucket, a.Block = "", BlockAcknowledged
	case suspended:
		a.Bucket, a.Block = BucketUnknown, ""
	case inPregnancy:
		a.Bucket, a.Block = "", BlockInPregnancy
	default:
		return a
	}
	a.NextDose, a.Products = nil, nil
	return a
}

// influencing returns the IDs of the series that produced the assessment a
// of dz, built from res, the result of steps 4–9 it came from: a.SeriesUsed,
// the later segments' series the shown dates were checked against
// (endResult.laterSeries: every joined later run's, with its A3 doubt
// series, the Q109 twins of the skipped boundaries and the series of the
// runs a booster agreed with; issue #82, Q165, Q166, Q183, Q184, Q190),
// the series of every agreeing evaluated birth date including A3's doubt
// series (endResult.subSeries), and R's set when two readings agree
// (endResult.removedReading; issue #81, Q164, Q168, Q181). The IDs are
// sorted without repeats. Layer 3 applies a suspension of any of these
// series (F11.8, issues #53 and #54, Q131 (a)). It is nil when a.SeriesUsed
// is empty (an outOfAge with no dose given, or a stop before step 3), so
// layer 3 then reads no series.
func (dz diseaseModel) influencing(a Assessment, res endResult) []string {
	if len(a.SeriesUsed) == 0 {
		return nil
	}
	ids := slices.Clone(a.SeriesUsed)
	for _, c := range res.subSeries {
		ids = append(ids, dz.series[c].id)
	}
	ids = append(ids, res.laterSeries...)
	ids = append(ids, res.removedReading...)
	slices.Sort(ids)
	return slices.Compact(ids)
}

// pending reports whether an assessment puts its disease in
// historyIncompletePending (SAD §5.3 step 11, EQ12, EQ22; issue #16 In
// scope 9): its result lists NOT_ENTERED and it has no active acknowledged
// declaration. With two readings the result also lists R's NOT_ENTERED
// (twoReadings, issue #81, Q179). Layers 1–4 only append, so the result's
// NOT_ENTERED is still listed (an inPregnancy over it stays pending, issue
// #18 In scope 8); layer 2 is the only one that gives the acknowledged
// block. A suspension neither keeps nor releases a disease,
// and an outOfAge end never gets NOT_ENTERED.
func pending(a Assessment) bool {
	return a.Block != BlockAcknowledged && hasReason(a.Reasons, ReasonNotEntered)
}

// certainlyOutNoWalk is layer 5 over a step-1 or step-2 ⚪, where no walk
// runs (SAD §5.3 step 10 layer 5, EQ11, A1, P1; issue #16 In scope 8): the
// birth date is known, some series is in effect, and every series in effect
// has maxAgeComplete with today past its last day at the latest birth date,
// and stays incomplete even if every record counts: n < its dose count,
// with n the larger of the number of records and their largest dose
// number. Testing every series in effect, a superset of any candidate
// list, can only claim out of age less often.
func (dz diseaseModel) certainlyOutNoWalk(birth birthRange, today Date, doses []givenDose) bool {
	if !birth.known || len(dz.series) == 0 {
		return false
	}
	n := len(doses)
	for _, g := range doses {
		n = max(n, g.number)
	}
	for _, s := range dz.series {
		if !s.maxComplete.ok || !s.completeBound(birth.r.Hi).exceededBy(today) || n >= s.length {
			return false
		}
	}
	return true
}

// historyLayers wraps the per-birth-date result at with layers 6 and 7 of
// the profile context (SAD §5.3 step 10, EQ13, EQ22, EQ23; issue #16 In
// scope 7). dosed reports that the disease has a dose record. It reads the
// end's due date: the capped one on a clean result, the masked one on a
// data ⚪ (CATCH_UP_ASK_DOCTOR, RULE_CHANGE_PENDING and the other ⚪ that
// keep it). After later runs it reads the earliest due date of any run
// instead when that is earlier (endResult.earliestDue: today's before
// catch-up, a joined run's own, or the merged one; issue #55, Q131 (a)), so
// a milestone due before the cut-off under any segment's rules is masked.
// A milestone is before a day X iff due < X. An outOfAge end
// (layer 5 wins) and an end with no due date are left as they are.
//
//   - A history declaration switches layer 6 off for the disease. With a
//     dose record the record wins and it has no further effect; otherwise
//     unknown masks a milestone before its createdAt with DECLARED_UNKNOWN
//     (layer 7), and confirmedNotVaccinated leaves the result.
//   - notFinished masks a milestone before historyStatusAt with
//     NOT_ENTERED, with dose records too.
//   - forgotChildhood masks a milestone before historyStatusAt with
//     FORGOT_CHILDHOOD when the disease has no dose record and some of the
//     end's series, or of the series of a later run that joined its merge,
//     is childhood-stage (childhood; issue #82, Q167).
//
// Both codes carry variant everVaccinated when the person is certainly an
// adult and the disease has no dose record. A masked end keeps its dates,
// series and later runs, so step 4 and the split at B read it as before.
func (dz diseaseModel) historyLayers(pc profileContext, dosed bool, at func(birthEnd) endResult) func(birthEnd) endResult {
	decl, declared := pc.historyDeclaration(dz.id)
	if !declared && pc.status != HistoryNotFinished && pc.status != HistoryForgotChildhood {
		return at
	}
	var variant Variant
	if pc.adult && !dosed {
		variant = VariantEverVaccinated
	}
	return func(b birthEnd) endResult {
		r := at(b)
		if r.block == BlockOutOfAge || !r.hasNext {
			return r
		}
		due := r.next.Due
		if !r.earliestDue.IsZero() && r.earliestDue.Before(due) {
			due = r.earliestDue
		}
		switch {
		case declared:
			if !dosed && decl.Kind == DeclaredUnknown && due.Before(decl.CreatedAt) {
				return mask(r, Reason{Code: ReasonDeclaredUnknown})
			}
		case !due.Before(pc.at):
		case pc.status == HistoryNotFinished:
			return mask(r, Reason{Code: ReasonNotEntered, Params: ReasonParams{Variant: variant}})
		case !dosed && childhood(dz, r):
			return mask(r, Reason{Code: ReasonForgotChildhood, Params: ReasonParams{Variant: variant}})
		}
		return r
	}
}

// childhood reports whether some candidate series of r on dz, or of a later
// run that joined r's merge on its segment's model (r.later), is
// childhood-stage. Layer 6 already reads a joined run's own due date
// (endResult.earliestDue, #55), so option 2 reads its stage too: a
// milestone checked against a childhood-stage later version is a childhood
// milestone (issue #82, Q167). It reads the candidate series (series), as
// for today's result, not used().
func childhood(dz diseaseModel, r endResult) bool {
	if slices.ContainsFunc(r.series, func(c int) bool { return dz.series[c].childhood }) {
		return true
	}
	return slices.ContainsFunc(r.later, func(lr laterRun) bool {
		return slices.ContainsFunc(lr.r.series, func(c int) bool { return lr.dz.series[c].childhood })
	})
}

// mask makes an end result ⚪ with reason x appended after its reasons. It
// keeps the masked dates, the series and the later runs.
func mask(r endResult, x Reason) endResult {
	r.bucket, r.block = BucketUnknown, ""
	r.reasons = append(slices.Clip(r.reasons), x)
	return r
}
