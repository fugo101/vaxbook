package ruleset

import (
	"fmt"
	"strconv"
	"strings"
)

// Severity says whether a Problem rejects the snapshot or only warns.
type Severity string

// Severities.
const (
	Reject Severity = "reject"
	Warn   Severity = "warn"
)

// ProblemCode is a code from the closed catalog of rule set problems.
type ProblemCode string

// The rule set problem catalog (S4c; S6 and S7 add rule cases to existing
// codes; #63 adds four codes).
// Renaming a code is a contract change.
const (
	// PlanDoseCountMismatch: a plan has a different number of doses from
	// plan 0 of its series (EQ5). Path: the plan.
	PlanDoseCountMismatch ProblemCode = "PLAN_DOSE_COUNT_MISMATCH"
	// DoseRuleNoMinimum: a dose rule has neither a minimum age nor a minimum
	// interval (minInterval or minIntervalFromFirst), or dose 1 has no minimum
	// age (A7). Path: the dose rule.
	DoseRuleNoMinimum ProblemCode = "DOSE_RULE_NO_MINIMUM"
	// FirstDoseHasInterval: dose 1 has a minimum interval or a
	// minIntervalFromFirst, but there is no earlier dose to measure it from.
	// Path: the interval member.
	FirstDoseHasInterval ProblemCode = "FIRST_DOSE_HAS_INTERVAL"
	// FirstDoseAnchorNotBirth: dose 1's milestone counts from a dose.
	FirstDoseAnchorNotBirth ProblemCode = "FIRST_DOSE_ANCHOR_NOT_BIRTH"
	// Required: a required member is empty, or a member its rule kind
	// requires is missing (S6), such as a prePregnancy rule's leadTime
	// (S7).
	Required ProblemCode = "REQUIRED"
	// InvalidValue: a value is outside its enum or pattern, such as an
	// invalid span of a rule (since S6; a prePregnancy rule's leadTime since
	// S7). Params: value. Since S6 also on a booster rule's seasonWindow
	// when every is present too, with no params. Since #63 also on a
	// booster rule's every that is a valid zero span ("P0D", "P0Y"), with
	// params value; and, with no params, on a rule's or series' disease
	// that is infoOnly or pregnancyInfoOnly, and on pregnancyConsider of
	// a pregnancyInfoOnly disease (Q141).
	InvalidValue ProblemCode = "INVALID_VALUE"
	// DuplicateID: an ID is used twice in its scope (diseases, products,
	// series, the plans of a series, and since S6 rules). Params: id.
	DuplicateID ProblemCode = "DUPLICATE_ID"
	// UnknownReference: a series, product or rule names a disease, a series
	// or an extraDose rule names a product, or a booster rule's afterSeries
	// is not a series of its disease (S6), that does not exist. Params:
	// disease, product, or id for afterSeries.
	UnknownReference ProblemCode = "UNKNOWN_REFERENCE"
	// Empty: a snapshot has no diseases, a series has no plans, a plan has
	// no doses, a product has no diseases, or an extraDose rule has no
	// products (S6).
	Empty ProblemCode = "EMPTY"
	// DuplicateValue: a product lists a disease twice, or (since S6) a
	// booster rule's window shares a day with an earlier booster rule's of
	// the same disease: path the later rule's disease. Since #63 the same
	// for two prePregnancy rules of one disease. Params: disease. Added in
	// S3a.
	DuplicateValue ProblemCode = "DUPLICATE_VALUE"
	// ProductDiseaseMismatch: a series names a product that does not list
	// the series' disease. Path: the series' product. Since #63 also an
	// extraDose rule's product that does not list the rule's disease; path
	// /rules/i/products/j. Params: disease, product. Added in S3a.
	ProductDiseaseMismatch ProblemCode = "PRODUCT_DISEASE_MISMATCH"
	// StartAgeEmpty: a start-age bracket's max is not certainly after its
	// min (SAD §5.2 span comparison), so the bracket may hold no age. Path:
	// the series' startAge. Added in S3b.
	StartAgeEmpty ProblemCode = "START_AGE_EMPTY"
	// StartAgeRequired: a product group (the series of one disease with
	// the same product, or its generic series) has more than one series,
	// and this one has no startAge (EQ26). Since S4c only the series whose
	// validity windows overlap count (windowsOverlap). Path: the series.
	// Params: disease, product (absent for the generic group). Added in
	// S3b.
	StartAgeRequired ProblemCode = "START_AGE_REQUIRED"
	// StartAgeOverlap: two start-age brackets of one product group, of
	// series whose validity windows overlap (since S4c), may overlap for
	// some month length (EQ26). Path: the later series'
	// startAge. Params: id (the earlier series), one problem per earlier
	// series it overlaps, in rule-set order. Added in S3b.
	StartAgeOverlap ProblemCode = "START_AGE_OVERLAP"
	// FirstDoseMinAgeAboveStartAge: Warn. Dose 1's minimum age may be
	// greater than the series' startAge.min, so the youngest ages of the
	// bracket cannot start the series (SAD §5.2). Path: dose 1's minAge in
	// the plan. Added in S3b.
	FirstDoseMinAgeAboveStartAge ProblemCode = "FIRST_DOSE_MIN_AGE_ABOVE_START_AGE"
	// FirstDoseMinAgeDiffers: Warn. In a product group of more than one
	// series, a plan's dose-1 minimum age differs from that of plan 0 of an
	// earlier series of the group, or of its own series (issue #23, Q43).
	// Since S4c only series whose validity windows overlap are compared,
	// pairwise: plan 0 of every earlier overlapping series in rule-set
	// order, then the series' own plan 0, and the first that differs is
	// named. Spans are equal within one unit family (P1Y = P12M, P1W =
	// P7D); spans of different families differ, except zero. Path: dose 1's
	// minAge in the plan. Params: id (the series it differs from). Added in
	// S3b.
	FirstDoseMinAgeDiffers ProblemCode = "FIRST_DOSE_MIN_AGE_DIFFERS"
	// MaxAgeNotAfterMinAge: maxAgeStart or maxAgeComplete is certainly at
	// or before the dose-1 minAge of some plan, or maxAgeStart is certainly
	// at or before startAge.min, for every month length (SAD §5.2 span
	// comparison): the series can never start. Path: the member. Added in
	// S4a.
	MaxAgeNotAfterMinAge ProblemCode = "MAX_AGE_NOT_AFTER_MIN_AGE"
	// MaxAgeMayNotBeAfterMinAge: Warn. The same pairs as
	// MAX_AGE_NOT_AFTER_MIN_AGE are neither certainly after nor certainly
	// at or before each other, so the series cannot start for some birth
	// dates. Path: the member. Added in S4a.
	MaxAgeMayNotBeAfterMinAge ProblemCode = "MAX_AGE_MAY_NOT_BE_AFTER_MIN_AGE"
	// MaxAgeStartAfterComplete: Warn. maxAgeStart may be after
	// maxAgeComplete. Path: the series' maxAgeStart. Added in S4a.
	MaxAgeStartAfterComplete ProblemCode = "MAX_AGE_START_AFTER_COMPLETE"
	// SeriesCannotComplete: Warn. For some plan, maxAgeComplete is
	// certainly at or before a lower bound of the age at the last dose (the
	// minimum ages and intervals added as numbers), for every month length:
	// the series can never be completed in time. Path: the series'
	// maxAgeComplete. Params: id (the plan), one problem per such plan, in
	// plan order. Added in S4a.
	SeriesCannotComplete ProblemCode = "SERIES_CANNOT_COMPLETE"
	// ToleranceUnit: a dose rule's tolerance is not in days or weeks (Q80).
	// Path: the tolerance. Params: value. Added in S4c.
	ToleranceUnit ProblemCode = "TOLERANCE_UNIT"
	// ValidityEmpty: a series' or (since S6) a rule's validFrom is not
	// before its validTo, so it is never in effect; path the series or the
	// rule. Since S6 also a booster rule's seasonWindow whose from equals
	// its to; path the seasonWindow. No params. Added in S4c.
	ValidityEmpty ProblemCode = "VALIDITY_EMPTY"
	// CatchUpAfterMaxAge: Warn. catchUpAfterAge may be at or after
	// maxAgeComplete (SAD §5.2 span comparison), so it may never apply.
	// Path: the series' catchUpAfterAge. Added in S4c.
	CatchUpAfterMaxAge ProblemCode = "CATCH_UP_AFTER_MAX_AGE"
	// ToleranceNotBelowMinimum: Warn. A dose rule's tolerance may be at or
	// above its minAge, minInterval or minIntervalFromFirst, so the check it
	// lowers becomes vacuous (two doses on one day count). Path: the
	// tolerance. Added in S4c.
	ToleranceNotBelowMinimum ProblemCode = "TOLERANCE_NOT_BELOW_MINIMUM"
	// AfterSeriesNotInEffect: a booster rule's validity window holds a day
	// on which the series its afterSeries names is not in effect, an absent
	// bound being unbounded; the engine never applies the rule on such a
	// day. Skipped when afterSeries has another problem or either window is
	// empty. Path: the rule's afterSeries. Params: id (the series). Added in
	// #63.
	AfterSeriesNotInEffect ProblemCode = "AFTER_SERIES_NOT_IN_EFFECT"
	// RuleValidityBounded: Warn. A booster, extraDose or sameProduct rule
	// has a finite validTo and a non-empty window. Path: the rule's validTo.
	// No params. Added in #63 and kept after #61 as an authoring hint (Q154).
	RuleValidityBounded ProblemCode = "RULE_VALIDITY_BOUNDED"
	// DuePastBracketMax: Warn. A start-age bracket's dose-1 due or overdue
	// date (from the later of birth + minAge and birth + offset, #85) can
	// lie at or past its max, and a bracket certainly above it in
	// the same product group, of a series whose validity window overlaps,
	// has its own maxAgeStart or maxAgeComplete (#46). Path: the series'
	// startAge max. Params: id (the first such series above, in rule-set
	// order). Not reported on an empty bracket (START_AGE_EMPTY, #85).
	// Added in #63.
	DuePastBracketMax ProblemCode = "DUE_PAST_BRACKET_MAX"
	// PrePregnancyNoLiveProduct: Warn. A prePregnancy rule's known disease
	// is listed by no live product of the catalog, retired ones included.
	// Path: the rule's disease. Params: disease. Added in #63.
	PrePregnancyNoLiveProduct ProblemCode = "PRE_PREGNANCY_NO_LIVE_PRODUCT"
	// ExtraDoseProductOfferedBeforeMaxAge: a series whose validity window
	// overlaps an extraDose rule's can offer one of the rule's products
	// for a dose at an age not certainly at or after the rule's
	// maxAgeAtDose, so a dose of a shown product on a shown date could be
	// set aside (P1, Q177). Path: the rule's product. Params: id (the
	// series), product; one problem per such series, in rule-set order.
	// Added in #85.
	ExtraDoseProductOfferedBeforeMaxAge ProblemCode = "EXTRA_DOSE_PRODUCT_OFFERED_BEFORE_MAX_AGE"
	// FirstDoseMinAgeAboveReach: a series whose start-age bracket has a
	// lower bracket in its product group, in any window, has a plan whose
	// dose-1 minimum age is not certainly at or before its startAge.min,
	// or not certainly at or before the max of a bracket below it whose
	// window overlaps its own, unless one bracket below it with a max
	// certainly at or after that minimum age is in effect on every day the
	// two windows share (SAD §5.2 span comparison): a dose 1 on a date
	// shown under a lower bracket could fall in this bracket's reach before
	// its minimum age (P1, Q235, Q239). Path: the series. Params: id (the
	// first such lower series, in rule-set order). Added in #95.
	FirstDoseMinAgeAboveReach ProblemCode = "FIRST_DOSE_MIN_AGE_ABOVE_REACH"
)

// Problem is one finding of Validate. Path is a JSON pointer (RFC 6901)
// into the snapshot.
type Problem struct {
	Code     ProblemCode   `json:"code"`
	Severity Severity      `json:"severity"`
	Path     string        `json:"path"`
	Params   ProblemParams `json:"params,omitzero"`
}

// ProblemParams holds every problem parameter; each code uses the members
// its doc lists. Members are typed (IDs and values are strings), in
// alphabetical JSON-name order and omitzero, and the struct grows
// additively.
type ProblemParams struct {
	Disease string `json:"disease,omitzero"`
	ID      string `json:"id,omitzero"`
	Product string `json:"product,omitzero"`
	Value   string `json:"value,omitzero"`
}

func (p Problem) String() string {
	s := fmt.Sprintf("%s %s at %s", p.Severity, p.Code, p.Path)
	var parts []string
	for _, kv := range [][2]string{{"disease", p.Params.Disease}, {"id", p.Params.ID}, {"product", p.Params.Product}, {"value", p.Params.Value}} {
		if kv[1] != "" {
			parts = append(parts, kv[0]+"="+strconv.Quote(kv[1]))
		}
	}
	if len(parts) > 0 {
		s += " {" + strings.Join(parts, " ") + "}"
	}
	return s
}

// RejectedError reports a snapshot that Validate rejects.
type RejectedError struct {
	Problems []Problem
}

func (e *RejectedError) Error() string {
	parts := make([]string, 0, len(e.Problems))
	for _, p := range e.Problems {
		if p.Severity == Reject {
			parts = append(parts, p.String())
		}
	}
	return "rule set rejected: " + strings.Join(parts, "; ")
}

// Rejects returns the problems with severity Reject.
func Rejects(problems []Problem) []Problem {
	var out []Problem
	for _, p := range problems {
		if p.Severity == Reject {
			out = append(out, p)
		}
	}
	return out
}
