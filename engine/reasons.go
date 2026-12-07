package engine

import "fmt"

// blocks reports whether reason code c is blocking: it makes the assessment
// ⚪ BucketUnknown with no next dose, unless a block of a higher precedence
// layer wins over it (SAD §5.3 step 10, issue #13; since S4b layer 5's
// outOfAge from a maximum age, issue #28). The
// informational codes explain a result without masking it. The split is a
// closed switch, so a new code must be classified here.
func (c ReasonCode) blocks() bool {
	switch c {
	case ReasonInvalidDate, ReasonOutOfRange, ReasonDateInFuture, ReasonDateBeforeBirth, ReasonUnexpectedValue,
		ReasonUnknownProduct, ReasonOverlappingEstimatedDates, ReasonNumberingConflict, ReasonBirthDateImprecise,
		ReasonDoseInvalid, ReasonDosePossiblyInvalid, ReasonPreviousDoseDateUnknown, ReasonNoBirthDate,
		ReasonDoseAfterMaxAge, ReasonCheckProductName, ReasonMixedProducts, ReasonOutOfAgeUncertain,
		ReasonNoSeriesInEffect, ReasonCatchUpAskDoctor, ReasonRuleChangePending,
		ReasonSuspended, ReasonNotEntered, ReasonForgotChildhood, ReasonDeclaredUnknown, ReasonDosePossiblyExtra:
		return true
	case ReasonImpliedEarlierDoses, ReasonSafestSeries, ReasonIntervalUnverifiable, ReasonFirstDoseDateAssumed,
		ReasonAlternativePlans, ReasonComplete, ReasonProductNotInCatalog, ReasonOnTrack, ReasonAgeAtStartUncertain, ReasonOutOfAge,
		ReasonDueCappedByMaxAge, ReasonSeriesMayNotComplete,
		ReasonInfoOnly, ReasonDeclaredImmune, ReasonDeclaredDoctorAdvisedAgainst, ReasonDeclaredPostponedUntil, ReasonDeclaredDeclined,
		ReasonBoosterDue, ReasonSwitchedProduct,
		ReasonInPregnancy, ReasonLiveVaccineBeforePregnancy, ReasonPrePregnancy, ReasonPregnancyDeferred, ReasonPostpartumAskDoctor:
		return false
	}
	panic(fmt.Sprintf("engine: reason code %q is not classified as blocking or informational", string(c)))
}

// blocking reports whether any of reasons is blocking.
func blocking(reasons []Reason) bool {
	for _, r := range reasons {
		if r.Code.blocks() {
			return true
		}
	}
	return false
}
