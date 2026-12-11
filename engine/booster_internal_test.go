package engine

import (
	"reflect"
	"testing"
)

// TestBoosterDueIsBucketReason pins BOOSTER_DUE's membership in
// bucketReason (issue #17 acceptance criterion 4): when step 4's ends agree
// and the latest end is not ⚪, an earlier end's BOOSTER_DUE describes that
// end's bucket and is not added to the result. It is hard to reach through
// Evaluate: with doses given both ends share the candidate series, so both
// complete ends carry BOOSTER_DUE or neither does. So the ends are stubs:
// both ✅ complete at number 4, the earlier one with a booster more than 6
// months away (BOOSTER_DUE) and the latest one without (its candidate
// series would not include afterSeries) → the latest end's [COMPLETE].
func TestBoosterDueIsBucketReason(t *testing.T) {
	t.Parallel()
	later := endResult{bucket: BucketComplete, complete: true, k: 4, reasons: []Reason{{Code: ReasonComplete}}}
	earlier := later
	earlier.reasons = []Reason{{Code: ReasonComplete}, {Code: ReasonBoosterDue}}
	got := compareResults([]endResult{earlier, later}, HintFullBirthDate, Date{}, nil)
	if want := []Reason{{Code: ReasonComplete}}; got.bucket != BucketComplete || !reflect.DeepEqual(got.reasons, want) {
		t.Errorf("compareResults = %s %v, want %s %v", got.bucket, got.reasons, BucketComplete, want)
	}
}
