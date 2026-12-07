package engine

import (
	"reflect"
	"testing"
)

// TestLaterRunsOtherNumber pins the guard of laterRuns that turns a clean
// later run at another next dose number into ⚪ RULE_CHANGE_PENDING (issue
// #36 In scope 1 Otherwise: "needs another dose number"; SAD §5.3 step 7).
// It is hard to reach through Evaluate: a record that counts in one
// segment and not in another blocks the run, and a series that the records
// complete gives a complete run (TestLaterRunCompletesSeries). So the run
// at B is a stub. Today's result is a clean 🟡 {2, 2025-12-18,
// 2026-01-15, 2026-01-22}, B = 2026-01-01 lies in (today, O], and the run
// at B is the same result at number 3: the dates of one number cannot be
// shown for a day that schedules another → ⚪ [RULE_CHANGE_PENDING], today's
// dates masked, the boundary run and its step-4 key (the stub has no
// series; Q123 (a)).
func TestLaterRunsOtherNumber(t *testing.T) {
	t.Parallel()
	day := func(s string) Date {
		t.Helper()
		d, err := ParseDate(s)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	today, B := day("2025-12-01"), day("2026-01-01")
	res := endResult{
		bucket:  BucketUpcoming,
		next:    NextDose{Number: 2, Earliest: day("2025-12-18"), Due: day("2026-01-15"), Overdue: day("2026-01-22")},
		hasNext: true,
		k:       2,
	}
	other := res
	other.k, other.next.Number = 3, 3
	cfg := &laterCfg{tl: &diseaseTimeline{id: "q", starts: []Date{{}, B}, models: make([]diseaseModel, 2), same: make([]bool, 2)}}
	got := cfg.laterRuns(diseaseModel{}, today, birthEnd{}, res, func(Date) func(birthEnd) endResult {
		return func(birthEnd) endResult { return other }
	})
	want := res
	want.bucket = BucketUnknown
	want.reasons = []Reason{{Code: ReasonRuleChangePending}}
	want.later, want.ranAt, want.ranKey = []laterRun{}, []Date{B}, "2026-01-01 "
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("laterRuns with a run at another number:\n got  %+v\n want %+v", got, want)
	}
	if !cleanNext(other) {
		t.Fatal("the stub run at B is not clean: the test does not reach the number guard")
	}
}

// TestLaterRunsFailingRunKey pins that the run that fails the merge stays in
// the result's step-4 key and boundaries (issue #50, from PR #45: "leaving
// the failing run out of ranKey"; Q123 (a)). As TestLaterRunsOtherNumber,
// but the stub run at B has a candidate series, s-b on segment B's model:
// the result is ⚪ [RULE_CHANGE_PENDING] with ranAt [B] and ranKey
// "2026-01-01 s-b", the boundary and the candidate series of the run there
// (runKey). Since Q130 (a) step 4 compares ranKey only when the latest
// result shows dates, and a failed result never does, so no output can
// observe this key; it is pinned here.
func TestLaterRunsFailingRunKey(t *testing.T) {
	t.Parallel()
	day := func(s string) Date {
		t.Helper()
		d, err := ParseDate(s)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	today, B := day("2025-12-01"), day("2026-01-01")
	res := endResult{
		bucket:  BucketUpcoming,
		next:    NextDose{Number: 2, Earliest: day("2025-12-18"), Due: day("2026-01-15"), Overdue: day("2026-01-22")},
		hasNext: true,
		k:       2,
	}
	other := res
	other.k, other.next.Number, other.series = 3, 3, []int{0}
	models := []diseaseModel{{}, {series: []seriesModel{{id: "s-b"}}}}
	cfg := &laterCfg{tl: &diseaseTimeline{id: "q", starts: []Date{{}, B}, models: models, same: make([]bool, 2)}}
	got := cfg.laterRuns(diseaseModel{}, today, birthEnd{}, res, func(Date) func(birthEnd) endResult {
		return func(birthEnd) endResult { return other }
	})
	if got.bucket != BucketUnknown || !reflect.DeepEqual(got.reasons, []Reason{{Code: ReasonRuleChangePending}}) {
		t.Fatalf("laterRuns with a failing run: bucket %q, reasons %+v; want ⚪ [RULE_CHANGE_PENDING]", got.bucket, got.reasons)
	}
	if !reflect.DeepEqual(got.ranAt, []Date{B}) || got.ranKey != "2026-01-01 s-b" {
		t.Fatalf("laterRuns with a failing run: ranAt %v, ranKey %q; want [%v] and %q", got.ranAt, got.ranKey, B, "2026-01-01 s-b")
	}
	if len(got.later) != 0 {
		t.Fatalf("the failing run joined the merge: later %+v", got.later)
	}
}
