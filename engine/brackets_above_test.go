package engine_test

import (
	"testing"

	"github.com/fugo101/vaxbook/engine"
	"github.com/fugo101/vaxbook/ruleset"
)

// Engine tests of dose 1's limits from brackets above (issue #46, Q146).

// TestNoDoseCappedByBracketAbove (SAD §5.3 steps 3 and 7, Q146): a is
// chosen on 2003-01-23. E = birth + 9y = 2009-05-27 and Du = birth + 16y =
// 2016-05-27. b2's entry is birth + 15y = 2015-05-27 and its last day is
// birth + 186m − 1 = 2015-11-26. X takes the later of entry − 1 and that
// last day, so Du and O are capped at 2015-11-26. On entry, b2 is chosen
// and gives the same dates, now upcoming. The day after the cap is out of
// age because F = today is past b2's limit.
func TestNoDoseCappedByBracketAbove(t *testing.T) {
	t.Parallel()
	doses := []ruleset.DoseRule{rule(t, "P9Y", "", "", ruleset.FromBirth, "P16Y")}
	s := oneDiseaseSnapshot(nil,
		ws(t, qSeries(t, "a", "", "", "", doses), "", "", "P9Y", "P15Y"),
		ws(t, qSeries(t, "b2", "", "P186M", "", doses), "", "", "P15Y", ""),
	)
	e := newEngine(t, s, ruleset.DuePastBracketMax)
	birth := dayDate("2000-05-27")
	checkAssessment(t, assessmentOf(t, e, "q", "2003-01-23", birth), engine.Assessment{
		Disease: "q", Block: engine.BlockNotYetScheduled, SeriesUsed: []string{"a"},
		NextDose: nextDose(t, 1, "2009-05-27", "2015-11-26", "2015-11-26"),
		Reasons:  []engine.Reason{capped("2015-11-26")},
	})
	checkAssessment(t, assessmentOf(t, e, "q", "2015-05-27", birth), engine.Assessment{
		Disease: "q", Bucket: engine.BucketUpcoming, SeriesUsed: []string{"b2"},
		NextDose: nextDose(t, 1, "2009-05-27", "2015-11-26", "2015-11-26"),
		Reasons:  []engine.Reason{capped("2015-11-26")},
	})
	checkAssessment(t, assessmentOf(t, e, "q", "2015-11-27", birth), engine.Assessment{
		Disease: "q", Block: engine.BlockOutOfAge, Reasons: []engine.Reason{{Code: engine.ReasonOutOfAge}},
	})
}

// TestNoDoseLaterRunCappedByBracketAbove (SAD §5.3 step 7, Q104 (a), Q146):
// today's segment has only b, with E = birth + 9y = 2009-05-27, Du = birth
// + 16y = 2016-05-27 and O = Du + 7d = 2016-06-03. The run at B =
// 2003-02-01 chooses a at age 2y8m. Its X is b2's last day, birth + 186m
// − 1 = 2015-11-26, later than entry − 1 = 2015-05-26. The earliest L_k*
// caps Du and O there, while the merge keeps today's series b.
func TestNoDoseLaterRunCappedByBracketAbove(t *testing.T) {
	t.Parallel()
	doses := []ruleset.DoseRule{rule(t, "P9Y", "", "", ruleset.FromBirth, "P16Y")}
	s := oneDiseaseSnapshot(nil,
		ws(t, qSeries(t, "b", "", "", "", doses), "", "2003-02-01", "P15Y", ""),
		ws(t, qSeries(t, "a", "", "", "", doses), "2003-02-01", "", "P9Y", "P15Y"),
		ws(t, qSeries(t, "b2", "", "P186M", "", doses), "2003-02-01", "", "P15Y", ""),
	)
	e := newEngine(t, s, ruleset.DuePastBracketMax)
	birth := dayDate("2000-05-27")
	checkAssessment(t, assessmentOf(t, e, "q", "2003-01-23", birth), engine.Assessment{
		Disease: "q", Block: engine.BlockNotYetScheduled, SeriesUsed: []string{"b"},
		NextDose: nextDose(t, 1, "2009-05-27", "2015-11-26", "2015-11-26"),
		Reasons:  []engine.Reason{capped("2015-11-26")},
	})
	checkAssessment(t, assessmentWithout(t, e, "q", "2003-01-23", birth), engine.Assessment{
		Disease: "q", Block: engine.BlockNotYetScheduled, SeriesUsed: []string{"b"},
		NextDose: nextDose(t, 1, "2009-05-27", "2016-05-27", "2016-06-03"),
	})
}

// TestBracketAboveCannotCompleteOnEntry (SAD §5.3 steps 3, 5 and 7, Q146):
// E = birth + 9y = 2009-05-27. b2's one-dose completion limit is birth +
// 179m − 1 = 2015-04-26, before entry at birth + 15y = 2015-05-27, so X
// caps a's Du and O at entry − 1 = 2015-05-26. A dose then completes a.
// A dose one day later falls under b2 and fails maxAgeComplete.
func TestBracketAboveCannotCompleteOnEntry(t *testing.T) {
	t.Parallel()
	doses := []ruleset.DoseRule{rule(t, "P9Y", "", "", ruleset.FromBirth, "P16Y")}
	s := oneDiseaseSnapshot(nil,
		ws(t, qSeries(t, "a", "", "", "", doses), "", "", "P9Y", "P15Y"),
		ws(t, qSeries(t, "b2", "", "", "P179M", doses), "", "", "P15Y", ""),
	)
	e := newEngine(t, s, ruleset.DuePastBracketMax)
	birth := dayDate("2000-05-27")
	checkAssessment(t, assessmentOf(t, e, "q", "2003-01-23", birth), engine.Assessment{
		Disease: "q", Block: engine.BlockNotYetScheduled, SeriesUsed: []string{"a"},
		NextDose: nextDose(t, 1, "2009-05-27", "2015-05-26", "2015-05-26"),
		Reasons:  []engine.Reason{capped("2015-05-26")},
	})
	checkAssessment(t, assessmentOf(t, e, "q", "2015-05-26", birth, doseOf("q", "r1", dayDate("2015-05-26"), "")), engine.Assessment{
		Disease: "q", Bucket: engine.BucketComplete, SeriesUsed: []string{"a"},
		Reasons: []engine.Reason{{Code: engine.ReasonComplete}},
	})
	checkAssessment(t, assessmentOf(t, e, "q", "2015-05-27", birth, doseOf("q", "r1", dayDate("2015-05-27"), "")), engine.Assessment{
		Disease: "q", Bucket: engine.BucketUnknown, SeriesUsed: []string{"b2"},
		Reasons: []engine.Reason{afterMaxAge("r1", 1, engine.CheckMaxAgeComplete)},
	})
}

// TestBracketAbovePassedByF (SAD §5.3 steps 3 and 7, Q146): c is chosen in
// March 2024 but its minAge makes F_c = E = birth + 20m = 2025-09-01.
// The reach of c1 ends at birth + 18m = 2025-07-01, so X skips it and
// reads c2, which has no limit. Du = E and O = Du + 7d = 2025-09-08.
// A dose on Du meets c2's minimum of birth + 12m and completes c2.
func TestBracketAbovePassedByF(t *testing.T) {
	t.Parallel()
	first := []ruleset.DoseRule{rule(t, "P20M", "", "", ruleset.FromBirth, "P20M")}
	above := []ruleset.DoseRule{rule(t, "P12M", "", "", ruleset.FromBirth, "P20M")}
	s := oneDiseaseSnapshot(nil,
		ws(t, qSeries(t, "c", "", "", "", first), "", "", "P0D", "P12M"),
		ws(t, qSeries(t, "c1", "", "P13M", "", above), "", "", "P12M", "P18M"),
		ws(t, qSeries(t, "c2", "", "", "", above), "", "", "P18M", ""),
	)
	e := newEngine(t, s, ruleset.DuePastBracketMax, ruleset.FirstDoseMinAgeAboveStartAge,
		ruleset.FirstDoseMinAgeDiffers, ruleset.FirstDoseMinAgeDiffers)
	birth := dayDate("2024-01-01")
	checkAssessment(t, assessmentOf(t, e, "q", "2024-03-01", birth), engine.Assessment{
		Disease: "q", Block: engine.BlockNotYetScheduled, SeriesUsed: []string{"c"},
		NextDose: nextDose(t, 1, "2025-09-01", "2025-09-01", "2025-09-08"),
	})
	checkAssessment(t, assessmentOf(t, e, "q", "2025-09-01", birth, doseOf("q", "r1", dayDate("2025-09-01"), "")), engine.Assessment{
		Disease: "q", Bucket: engine.BucketComplete, SeriesUsed: []string{"c2"},
		Reasons: []engine.Reason{{Code: engine.ReasonComplete}},
	})
}

// TestBracketAboveWithoutLimit (SAD §5.3 step 7, Q146): a is chosen and
// b2 has no maximum age, so X is absent. E = birth + 9y = 2009-05-27,
// Du = birth + 16y = 2016-05-27 and O = Du + 7d = 2016-06-03.
func TestBracketAboveWithoutLimit(t *testing.T) {
	t.Parallel()
	doses := []ruleset.DoseRule{rule(t, "P9Y", "", "", ruleset.FromBirth, "P16Y")}
	s := oneDiseaseSnapshot(nil,
		ws(t, qSeries(t, "a", "", "", "", doses), "", "", "P9Y", "P15Y"),
		ws(t, qSeries(t, "b2", "", "", "", doses), "", "", "P15Y", ""),
	)
	e := newEngine(t, s)
	checkAssessment(t, assessmentOf(t, e, "q", "2003-01-23", dayDate("2000-05-27")), engine.Assessment{
		Disease: "q", Block: engine.BlockNotYetScheduled, SeriesUsed: []string{"a"},
		NextDose: nextDose(t, 1, "2009-05-27", "2016-05-27", "2016-06-03"),
	})
}

// TestBracketAboveImpreciseBirth (SAD §5.3 steps 4 and 7, Q65, Q73,
// Q146): a is chosen throughout May 2000, so b_old = b_s = 2000-05-01
// and b_late = 2000-05-31. The later end gives E = b_late + 9y =
// 2009-05-31 and Du = b_late + 16y = 2016-05-31. X takes the later of
// entry − 1 = b_s + 15y − 1 = 2015-04-30 and b_old + 186m − 1 =
// 2015-10-31. Both ends cap Du and O at 2015-10-31 and agree.
func TestBracketAboveImpreciseBirth(t *testing.T) {
	t.Parallel()
	doses := []ruleset.DoseRule{rule(t, "P9Y", "", "", ruleset.FromBirth, "P16Y")}
	s := oneDiseaseSnapshot(nil,
		ws(t, qSeries(t, "a", "", "", "", doses), "", "", "P9Y", "P15Y"),
		ws(t, qSeries(t, "b2", "", "P186M", "", doses), "", "", "P15Y", ""),
	)
	e := newEngine(t, s, ruleset.DuePastBracketMax)
	checkAssessment(t, assessmentOf(t, e, "q", "2003-01-23", monthDate("2000-05")), engine.Assessment{
		Disease: "q", Block: engine.BlockNotYetScheduled, SeriesUsed: []string{"a"}, Estimated: true,
		NextDose: nextDose(t, 1, "2009-05-31", "2015-10-31", "2015-10-31"),
		Reasons:  []engine.Reason{capped("2015-10-31")},
	})
}

// TestTwoBracketsAbove (SAD §5.3 step 7, Q146): z enters at birth + 18y
// = 2018-05-27 and its last day is birth + 222m − 1 = 2018-11-26, so
// X(z) = 2018-11-26. m has no limit and its entry − 1 is 2015-05-26, so
// X(m) carries X(z) to a. E = birth + 9y = 2009-05-27, and Du = birth +
// 19y = 2019-05-27 and O are both capped at 2018-11-26.
func TestTwoBracketsAbove(t *testing.T) {
	t.Parallel()
	doses := []ruleset.DoseRule{rule(t, "P9Y", "", "", ruleset.FromBirth, "P19Y")}
	s := oneDiseaseSnapshot(nil,
		ws(t, qSeries(t, "a", "", "", "", doses), "", "", "P9Y", "P15Y"),
		ws(t, qSeries(t, "m", "", "", "", doses), "", "", "P15Y", "P18Y"),
		ws(t, qSeries(t, "z", "", "P222M", "", doses), "", "", "P18Y", ""),
	)
	e := newEngine(t, s, ruleset.DuePastBracketMax, ruleset.DuePastBracketMax)
	checkAssessment(t, assessmentOf(t, e, "q", "2003-01-23", dayDate("2000-05-27")), engine.Assessment{
		Disease: "q", Block: engine.BlockNotYetScheduled, SeriesUsed: []string{"a"},
		NextDose: nextDose(t, 1, "2009-05-27", "2018-11-26", "2018-11-26"),
		Reasons:  []engine.Reason{capped("2018-11-26")},
	})
}
