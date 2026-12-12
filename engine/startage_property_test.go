package engine_test

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/fugo101/vaxbook/engine"
	"github.com/fugo101/vaxbook/ruleset"
)

// Property tests of start-age brackets (issue #23).

// TestPropertyStartAgeCertainWithExactDates: AGE_AT_START_UNCERTAIN never
// appears when the birth date and every dose date are day-precise, no dose
// is level 4 or implied (randomDayInput has no dose numbers), and
// ruleset.Validate gives the snapshot no problem, Warn included
// (history-and-model-8, Q43). Every bracket of a group then counts the same
// record as dose 1, and Validate makes the brackets disjoint.
func TestPropertyStartAgeCertainWithExactDates(t *testing.T) {
	t.Parallel()
	for _, fx := range fixtures(t) {
		if len(ruleset.Validate(fx.snap)) > 0 {
			continue
		}
		rng := rand.New(rand.NewPCG(47, uint64(len(fx.name))))
		for range propertyRuns {
			in := randomDayInput(t, rng, fx.snap)
			out, _ := evaluate(t, fx.engine, fx.snap, in)
			for _, a := range out.Assessments {
				if hasCode(a, engine.ReasonAgeAtStartUncertain) {
					t.Fatalf("%s %s: exact dates give AGE_AT_START_UNCERTAIN\nassessment %+v\ninput %+v", fx.name, a.Disease, a, in)
				}
			}
		}
	}
}

// TestPropertyNoDoseBrackets checks the brackets chosen with no dose given
// against an oracle computed from the snapshot with Date.AddSpan alone
// (EQ10, A5, Q24, Q33, Q50 (b)). With a birth date and no dose of the
// disease:
//   - every series in seriesUsed (the later end's list, Q40) can still be
//     started at the later end of the birth-date range (no max, or birth +
//     max after today), and every bracket of its product group before it
//     (by min) cannot: it is the first open bracket of its group;
//   - outOfAge means that at the later end no series of the disease,
//     retired ones included, can be started or is left after A3's removal,
//     certainly (so retiring a product never causes it, Q50 (b), Q72;
//     issue #28 In scope 1, noDoseOracle);
//   - OUT_OF_AGE inside a ⚪ comes from the oldest sub-range of the birth
//     range (SAD §5.3 step 4), which contains the older end, where the same
//     holds, while the later end has some series left or is not certainly
//     out.
//
// Every no-dose assessment also goes through checkCandidates, which checks
// each sub-range's SAFEST_SERIES against noDoseChoice on its days.
//
// Half the inputs have their doses removed and a month- or year-precision
// birth date, so that the two ends often choose different brackets. Half of
// those then move today to just after a bracket's max is reached at the
// older end (birthLo + max + 0–14 days), the window where the older end has
// left that bracket, is due on the next one, and the later end is still in
// it: there a ⚪ whose ends chose different lists arises (the golden
// start-age-groups-ends-differ-disagree pins one date). The
// minimal-start-age-groups fixture then reaches outOfAge at both ends and at
// the older end only, and with ends that chose different lists both
// agreement and a two-end ⚪; the counts guard against a generator change
// making this vacuous.
func TestPropertyNoDoseBrackets(t *testing.T) {
	t.Parallel()
	for _, fx := range fixtures(t) {
		rng := rand.New(rand.NewPCG(53, uint64(len(fx.name))))
		reached := map[string]int{}
		var maxes []ruleset.Span
		for _, sr := range fx.snap.Series {
			if sr.StartAge != nil && sr.StartAge.Max != nil {
				maxes = append(maxes, *sr.StartAge.Max)
			}
		}
		for i := range 2 * propertyRuns {
			in := randomInput(t, rng, fx.snap)
			if i%2 == 1 {
				in.Doses = []engine.DoseRecord{}
				if b, err := engine.ParseDate(in.Profile.Birth.Value); err == nil && in.Profile.Birth.Precision == engine.Day {
					in.Profile.Birth = engine.RecalledDate{Value: b.String()[:7], Precision: engine.Month}
					if rng.IntN(2) == 0 {
						in.Profile.Birth = engine.RecalledDate{Value: b.String()[:4], Precision: engine.Year}
					}
				}
				if lo, _, ok := testPeriod(in.Profile.Birth, in.Today); ok && i%4 == 3 && len(maxes) > 0 {
					in.Today = lo.AddSpan(maxes[rng.IntN(len(maxes))]).AddDays(rng.IntN(15))
				}
			}
			lo, hi, ok := testPeriod(in.Profile.Birth, in.Today)
			if !ok {
				continue
			}
			out, _ := evaluate(t, fx.engine, fx.snap, in)
			fxo, clean := fx.on(in)
			for _, a := range out.Assessments {
				if slices.ContainsFunc(in.Doses, func(r engine.DoseRecord) bool { return slices.Contains(r.Diseases, a.Disease) }) || !clean(a.Disease) {
					continue
				}
				fail := func(format string, args ...any) {
					t.Helper()
					t.Fatalf("%s %s: "+format+"\nassessment %+v\ninput %+v", append(append([]any{fx.name, a.Disease}, args...), a, in)...)
				}
				checkCandidates(t, fxo, in, a)
				var series []ruleset.Series
				for _, sr := range fxo.snap.Series {
					if sr.Disease == a.Disease {
						series = append(series, sr)
					}
				}
				o := noDoseOracle{s: fxo.snap, disease: a.Disease, lo: lo, today: in.Today}
				noneOpen := func(b engine.Date) bool {
					kept, certain := o.choice(b)
					return len(kept) == 0 && certain
				}
				for _, sr := range seriesUsed(t, fxo.snap, a) {
					if !bracketOpen(sr, hi, in.Today) {
						fail("seriesUsed has %s, whose start age is past at the later end %s", sr.ID, hi)
					}
					for _, o := range series {
						if o.ID != sr.ID && productGroup(t, fxo.snap, a.Disease, o.ID) == productGroup(t, fxo.snap, a.Disease, sr.ID) &&
							o.StartAge != nil && o.StartAge.Max != nil && ruleset.SpanAtMost(*o.StartAge.Max, sr.StartAge.Min) &&
							bracketOpen(o, hi, in.Today) {
							fail("seriesUsed has %s, but %s of its group comes before it and is still open at %s", sr.ID, o.ID, hi)
						}
					}
				}
				switch {
				case a.Block == engine.BlockOutOfAge:
					reached["outOfAge"]++
					if !noneOpen(hi) {
						fail("outOfAge, but some series can still be started at the later end %s", hi)
					}
				case hasCode(a, engine.ReasonOutOfAge):
					reached["older end outOfAge"]++
					if a.Bucket != engine.BucketUnknown || !noneOpen(lo) || noneOpen(hi) {
						fail("OUT_OF_AGE outside outOfAge: the older end %s must have no series left and the later end %s some", lo, hi)
					}
				case hasCode(a, engine.ReasonBirthDateImprecise):
					reached["two-end ⚪"]++
				}
				if differ := !slices.Equal(noDoseChoice(fxo.snap, a.Disease, lo, in.Today), noDoseChoice(fxo.snap, a.Disease, hi, in.Today)); differ {
					switch {
					case a.Block == engine.BlockOutOfAge || hasCode(a, engine.ReasonOutOfAge):
					case hasCode(a, engine.ReasonBirthDateImprecise):
						reached["ends differ, ⚪"]++
					default:
						reached["ends differ, agree"]++
					}
				}
			}
		}
		if fx.name == "minimal-start-age-groups" {
			for _, k := range []string{"outOfAge", "older end outOfAge", "two-end ⚪", "ends differ, ⚪", "ends differ, agree"} {
				if reached[k] == 0 {
					t.Errorf("%s: no random input reached %q (%v)", fx.name, k, reached)
				}
			}
		}
	}
}

// TestPropertyValidatedBracketsDisjoint: for a snapshot that ruleset.Validate
// accepts, at most one bracket of a product group contains any exact age
// (EQ26), with containment computed by calendar arithmetic (birth + min ≤
// dose < birth + max, Date.AddSpan). This checks Validate's month rule
// (SAD §5.2) against month-end clamping; it lives in engine because ruleset
// has no calendar arithmetic. Brackets of two or three series are drawn in
// mixed units around shared boundaries, so that boundaries collide, and
// kept only when Validate gives no Reject; engine.New must accept them.
func TestPropertyValidatedBracketsDisjoint(t *testing.T) {
	t.Parallel()
	rng := rand.New(rand.NewPCG(59, 1))
	inUnit := func(days int) ruleset.Span {
		for {
			switch rng.IntN(4) {
			case 0:
				if days <= 800 {
					return ruleset.Span{N: days, Unit: ruleset.Days}
				}
			case 1:
				if n := (days + rng.IntN(7)) / 7; n <= 120 {
					return ruleset.Span{N: n, Unit: ruleset.Weeks}
				}
			case 2:
				if n := (days*12 + rng.IntN(365)) / 365; n <= 30 {
					return ruleset.Span{N: n, Unit: ruleset.Months}
				}
			case 3:
				if n := (days + rng.IntN(365)) / 365; n <= 3 {
					return ruleset.Span{N: n, Unit: ruleset.Years}
				}
			}
		}
	}
	base := mustDate(t, "2000-01-01")
	accepted := 0
	for i := range 3000 {
		n := 2 + rng.IntN(2)
		// Boundaries in days, ascending, each written in a random unit for
		// every bracket that uses it.
		days := []int{rng.IntN(60)}
		for range n {
			days = append(days, days[len(days)-1]+1+rng.IntN(400))
		}
		s := &ruleset.Snapshot{Version: "v", Diseases: []ruleset.Disease{{ID: "d", Name: "D"}}}
		for k := range n {
			sa := &ruleset.StartAge{Min: inUnit(days[k])}
			if k < n-1 || rng.IntN(3) > 0 {
				m := inUnit(days[k+1])
				sa.Max = &m
			}
			s.Series = append(s.Series, ruleset.Series{
				ID: fmt.Sprintf("s%d", k), Disease: "d", Stage: ruleset.Childhood, StartAge: sa,
				Plans: []ruleset.Plan{{ID: "p", Doses: []ruleset.DoseRule{{
					MinAge: &ruleset.Span{N: 0, Unit: ruleset.Days}, Recommended: ruleset.Milestone{From: ruleset.FromBirth, Offset: ruleset.Span{N: 0, Unit: ruleset.Days}},
				}}}},
			})
		}
		rng.Shuffle(len(s.Series), func(a, b int) { s.Series[a], s.Series[b] = s.Series[b], s.Series[a] })
		if len(ruleset.Rejects(ruleset.Validate(s))) > 0 {
			continue
		}
		accepted++
		if _, err := engine.New(s); err != nil {
			t.Fatalf("snapshot %d: Validate accepts it but New fails: %v", i, err)
		}
		for range 40 {
			birth := randomBirth(rng, base)
			dose := birth.AddDays(rng.IntN(days[n] + 400))
			var in []string
			for _, sr := range s.Series {
				sa := sr.StartAge
				if !dose.Before(birth.AddSpan(sa.Min)) && (sa.Max == nil || dose.Before(birth.AddSpan(*sa.Max))) {
					maxText := "—"
					if sa.Max != nil {
						maxText = sa.Max.String()
					}
					in = append(in, fmt.Sprintf("%s [%s, %s)", sr.ID, sa.Min, maxText))
				}
			}
			if len(in) > 1 {
				t.Fatalf("snapshot %d: birth %s, dose %s lies in %d brackets: %v", i, birth, dose, len(in), in)
			}
		}
	}
	if accepted < 300 {
		t.Fatalf("only %d of 3000 random groups were accepted; the generator no longer exercises Validate", accepted)
	}
}

// randomBirth draws a birth date in the 40 years from base, biased to the
// month ends where AddSpan clamps: day 28–31 half the time, and 29 February
// one time in ten.
func randomBirth(rng *rand.Rand, base engine.Date) engine.Date {
	d := base.AddMonths(rng.IntN(480))
	switch n := rng.IntN(10); {
	case n == 0:
		d = base.AddMonths(12 * 4 * rng.IntN(10)).AddMonths(1).AddDays(28) // 29 February of a leap year from 2000
	case n < 5:
		d = d.AddDays(27 + rng.IntN(4))
	default:
		d = d.AddDays(rng.IntN(28))
	}
	return d
}

// shownClass is what step 4 compares with no dose given (SAD §5.3 step 4):
// the class as the user sees it (✅ ON_TRACK told apart from ✅ complete)
// and the next dose number, 0 when there is none.
func shownClass(a engine.Assessment) (string, int) {
	k := 0
	if a.NextDose != nil {
		k = a.NextDose.Number
	}
	if hasCode(a, engine.ReasonOnTrack) {
		return "onTrack", k
	}
	return visible(a), k
}

// distanceOnlyClass reports whether a class differs from the others in its
// set only by how far away the next dose is (F05.5).
func distanceOnlyClass(c string) bool {
	return c == string(engine.BlockNotYetScheduled) || c == string(engine.BucketUpcoming) || c == "onTrack"
}

// TestPropertyNoDoseBirthRangeOracle checks the no-dose birth-range split
// (SAD §5.3 step 4; PR #27, issue #23) against every day of the birth
// range evaluated as an exact birth date, month-end clamping included.
// With no dose given and a month- or year-precision birth date:
//   - the result is ⚪ BIRTH_DATE_IMPRECISE iff some day disagrees with the
//     latest day: another next dose number, or another class unless both
//     are distance-only (notYetScheduled, 🟡, ✅ ON_TRACK), or, when the
//     latest day shows a next dose, a day that is not outOfAge has no
//     series of a product group of the latest day's seriesUsed whose
//     product the latest day shows, any of its groups when it shows none
//     (lostGroup; issue #96, Q234, Q246);
//   - otherwise it is the latest day's result: the same class, nextDose,
//     seriesUsed, products and reasons;
//   - a ⚪ has the latest day's seriesUsed, and its hint is fullBirthDate
//     iff the birth date is month-precise, some day is outOfAge while
//     another is not (an end hits an age limit) or some day lacks such a
//     group (Q248), else birthMonth.
//
// With a maximum age (maxAgeStart, maxAgeComplete, or the group's last
// bracket max when the older sub-range end can pull it before a shown
// date), the range can cap dates more strictly than an exact day (issue
// #28, Q55, Q65, Q73). The weak clauses require a range outOfAge to hold
// on every day, range due and overdue to be on or before the latest
// day's when both have the same number, and range seriesUsed to be a
// subset of the latest day's. In both branches, a range showing a next
// dose must keep due and overdue within every exact day's cap and the
// limits of every day's own seriesUsed, whatever its series (issue #84),
// with no outOfAge day (P1).
//
// Half the inputs move today to 0–199 days after a bracket's max is reached
// at the older birth end (noDoseImprecise), where the start-age choice
// changes inside the range. Every fixture with a bracketed disease must
// reach an input whose days choose different seriesUsed. The bracket-term
// guard must never fire on a windowless fixture (issue #40). On a windowed
// fixture this oracle reads only today's snapshot and compares results
// with later runs switched off because Q123 (a)'s agreement key also
// compares the boundaries run and the candidates used by those runs.
func TestPropertyNoDoseBirthRangeOracle(t *testing.T) {
	t.Parallel()
	for _, fx := range fixtures(t) {
		if !slices.ContainsFunc(fx.snap.Series, func(sr ruleset.Series) bool { return sr.StartAge != nil }) {
			continue
		}
		counts := noDoseBirthRangeLoop(t, fx, 150*propertyRuns/defaultPropertyRuns)
		t.Logf("%s: %+v", fx.name, counts)
		if counts.guarded > 0 && !windowed(fx.snap) {
			t.Errorf("%s: the birth-range bracket-term guard fired on a windowless fixture (%d times)", fx.name, counts.guarded)
		}
		if counts.varied == 0 {
			t.Errorf("%s: no input had birth days choosing different seriesUsed", fx.name)
		}
	}
}

// noDoseRangeCounts counts the oracle's assessments that take the strict
// clauses (strict), that take the weak clauses because of the
// bracket-term guard (guarded), strict ones of bracketed diseases whose
// days choose different seriesUsed (varied), and strict ones where an
// earlier day lacks a shown product group of the latest day (lost).
type noDoseRangeCounts struct{ strict, guarded, varied, lost int }

func (c *noDoseRangeCounts) add(other noDoseRangeCounts) {
	c.strict += other.strict
	c.guarded += other.guarded
	c.varied += other.varied
	c.lost += other.lost
}

func noDoseBirthRangeLoop(t *testing.T, fx fixture, runs int) noDoseRangeCounts {
	t.Helper()
	rng := rand.New(rand.NewPCG(71, uint64(len(fx.name))))
	maxes := bracketMaxes(fx.snap)
	var counts noDoseRangeCounts
	for range runs {
		in := noDoseImprecise(rng, randomInput(t, rng, fx.snap), maxes, 200)
		counts.add(checkNoDoseBirthRange(t, fx, in))
	}
	return counts
}

// checkNoDoseBirthRange compares one undosed range with its exact birth
// days, oldest first. Windowed fixtures use the evaluation with later
// runs switched off to match the oracle's view of today's snapshot. It
// returns the counts of noDoseRangeCounts.
func checkNoDoseBirthRange(t *testing.T, fx fixture, in engine.Input) noDoseRangeCounts {
	t.Helper()
	lo, hi, ok := testPeriod(in.Profile.Birth, in.Today)
	if !ok || lo == hi {
		return noDoseRangeCounts{}
	}
	hasWindows := windowed(fx.snap)
	eval := func(in engine.Input) engine.Output {
		t.Helper()
		if hasWindows {
			out, err := engine.EvaluateWithoutLaterRuns(fx.engine, in)
			if err != nil {
				t.Fatalf("EvaluateWithoutLaterRuns(%+v): %v", in, err)
			}
			return out
		}
		out, _ := evaluate(t, fx.engine, fx.snap, in)
		return out
	}
	wide := eval(in)
	snap := snapshotOn(fx.snap, in.Today)
	days := make([][]engine.Assessment, len(wide.Assessments))
	for b := lo; !b.After(hi); b = b.AddDays(1) {
		exact := cloneInput(in)
		exact.Profile.Birth = engine.RecalledDate{Value: b.String(), Precision: engine.Day}
		for i, d := range eval(exact).Assessments {
			days[i] = append(days[i], d)
		}
	}
	var counts noDoseRangeCounts
	for i, a := range wide.Assessments {
		fail := func(format string, args ...any) {
			t.Helper()
			t.Fatalf("%s %s: "+format+"\nwide  %+v\ninput %+v", append(append([]any{fx.name, a.Disease}, args...), a, in)...)
		}
		dayAssessments := days[i]
		latest := dayAssessments[len(dayAssessments)-1]
		if msg := noDoseRangeP1(snap, lo, a, dayAssessments); msg != "" {
			fail("%s", msg)
		}
		hasMax := slices.ContainsFunc(snap.Series, func(sr ruleset.Series) bool {
			return sr.Disease == a.Disease && (sr.MaxAgeStart != nil || sr.MaxAgeComplete != nil)
		})
		guarded := !hasMax && bracketTermReaches(snap, a.Disease, lo, in.Today, dayAssessments)
		if hasMax || guarded {
			if guarded {
				counts.guarded++
			}
			for _, d := range dayAssessments {
				if a.Block == engine.BlockOutOfAge && d.Block != engine.BlockOutOfAge {
					fail("outOfAge, but a day in the range is not: %+v", d)
				}
			}
			if nd, ld := a.NextDose, latest.NextDose; nd != nil && ld != nil && nd.Number == ld.Number && (nd.Due.After(ld.Due) || nd.Overdue.After(ld.Overdue)) {
				fail("next dose %+v after the latest day's %+v", *nd, *ld)
			}
			if slices.ContainsFunc(a.SeriesUsed, func(id string) bool { return !slices.Contains(latest.SeriesUsed, id) }) {
				fail("seriesUsed %v is not within the latest day's %v", a.SeriesUsed, latest.SeriesUsed)
			}
			continue
		}
		counts.strict++
		lc, lk := shownClass(latest)
		agree, outOfAge, startable, differ, lost := true, false, false, false, false
		var shown map[string]bool
		if latest.NextDose != nil && latest.Bucket != engine.BucketUnknown {
			shown = shownGroups(snap, latest)
		}
		for _, d := range dayAssessments {
			c, k := shownClass(d)
			if sameClass := c == lc || distanceOnlyClass(c) && distanceOnlyClass(lc); k != lk || !sameClass {
				agree = false
			}
			if shown != nil && lostGroup(snap, d, latest, shown) {
				agree, lost = false, true
			}
			outOfAge = outOfAge || d.Block == engine.BlockOutOfAge
			startable = startable || d.Block != engine.BlockOutOfAge
			differ = differ || !slices.Equal(d.SeriesUsed, latest.SeriesUsed)
		}
		if lost {
			counts.lost++
		}
		if differ && bracketed(snap, a.Disease) {
			counts.varied++
		}
		if imprecise := hasCode(a, engine.ReasonBirthDateImprecise); imprecise == agree {
			fail("BIRTH_DATE_IMPRECISE is %v, but every day agreeing with the latest one (%s, %d) is %v", imprecise, lc, lk, agree)
		}
		if agree {
			if c, k := shownClass(a); c != lc || k != lk || !reflect.DeepEqual(a.NextDose, latest.NextDose) ||
				!slices.Equal(a.SeriesUsed, latest.SeriesUsed) || !slices.Equal(a.Products, latest.Products) ||
				!reflect.DeepEqual(a.Reasons, latest.Reasons) {
				fail("the days agree, but the result is not the latest day's %+v", latest)
			}
			continue
		}
		want := engine.HintBirthMonth
		if in.Profile.Birth.Precision == engine.Month || outOfAge && startable || lost {
			want = engine.HintFullBirthDate
		}
		if got := reasonsWith(a, engine.ReasonBirthDateImprecise)[0].Params.Hint; got != want {
			fail("hint %v, want %v", got, want)
		}
		if !slices.Equal(a.SeriesUsed, latest.SeriesUsed) {
			fail("⚪ with seriesUsed %v, want the latest day's %v", a.SeriesUsed, latest.SeriesUsed)
		}
	}
	return counts
}

// bracketTermReaches reports whether the group max of an exact day's
// series, measured from the start of its run of equal no-dose choices,
// can cap a shown date or put today past the limit (Q55, Q65, Q73).
func bracketTermReaches(snap *ruleset.Snapshot, disease string, lo, today engine.Date, days []engine.Assessment) bool {
	var previous []string
	runStart := lo
	for j, d := range days {
		b := lo.AddDays(j)
		chosen := noDoseChoice(snap, disease, b, today)
		if j == 0 || !slices.Equal(chosen, previous) {
			runStart = b
		}
		previous = chosen
		shown := today
		if d.NextDose != nil {
			shown = maxOf(today, d.NextDose.Overdue)
		}
		for _, id := range d.SeriesUsed {
			if m := groupLastMax(snap, seriesByID(snap, id)); spanLimit(runStart, m).exceededBy(shown) {
				return true
			}
		}
	}
	return false
}

// noDoseRangeP1 checks that a range next dose stays within every exact
// day's cap and every day's start and completion limits under that day's
// own series, with no exact day out of age (SAD §5.3 steps 4 and 7, P1,
// Q65; issue #84 includes days in other sub-ranges).
func noDoseRangeP1(snap *ruleset.Snapshot, lo engine.Date, a engine.Assessment, days []engine.Assessment) string {
	nd := a.NextDose
	if nd == nil {
		return ""
	}
	for j, d := range days {
		b := lo.AddDays(j)
		if d.Block == engine.BlockOutOfAge {
			return fmt.Sprintf("next dose %+v, but birth day %s is outOfAge", *nd, b)
		}
		if last, ok := capLastDay(d); ok && (nd.Due.After(last) || nd.Overdue.After(last)) {
			return fmt.Sprintf("next dose %+v is past the last allowed day %s (birth day %s, exact cap)", *nd, last, b)
		}
		for _, id := range d.SeriesUsed {
			sr := seriesByID(snap, id)
			for _, span := range []*ruleset.Span{sr.MaxAgeStart, sr.MaxAgeComplete, groupLastMax(snap, sr)} {
				last := spanLimit(b, span)
				if last.exceededBy(nd.Due) || last.exceededBy(nd.Overdue) {
					return fmt.Sprintf("next dose %+v is past the last allowed day %s (birth day %s, series %s)", *nd, last.day, b, id)
				}
			}
		}
	}
	return ""
}

// TestCheckNoDoseRangeP1 (issue #86, PR75:5) feeds noDoseRangeP1 a range
// next dose {1, 2026-03-01, 2026-04-01, 2026-04-08} and hand-built exact
// days with no seriesUsed, so that only the clause under test can fire:
//   - (a) a day that is outOfAge gives a message;
//   - (b) a day whose cap reason (DUE_CAPPED_BY_MAX_AGE, then
//     SERIES_MAY_NOT_COMPLETE) has a lastDay before the range's overdue
//     date gives a message;
//   - a day capped on the overdue date itself, and a range with no next
//     dose, give none.
//
// Each message must name its clause, so that turning either clause off
// fails this test.
func TestCheckNoDoseRangeP1(t *testing.T) {
	t.Parallel()
	snap := loadSnapshot(t, "minimal-start-age-groups")
	lo := mustDate(t, "2020-01-01")
	upcoming := engine.Assessment{Disease: "x", Bucket: engine.BucketUpcoming,
		NextDose: &engine.NextDose{Number: 1, Earliest: mustDate(t, "2026-03-01"), Due: mustDate(t, "2026-04-01"), Overdue: mustDate(t, "2026-04-08")}}
	outOfAge := engine.Assessment{Disease: "x", Block: engine.BlockOutOfAge}
	capped := func(code engine.ReasonCode, last string) engine.Assessment {
		a := upcoming
		a.Reasons = []engine.Reason{{Code: code, Params: engine.ReasonParams{LastDay: mustDate(t, last)}}}
		return a
	}
	for _, c := range []struct {
		name string
		wide engine.Assessment
		days []engine.Assessment
		want string // a substring of the message; "" for none
	}{
		{"(a) an exact day is outOfAge", upcoming, []engine.Assessment{upcoming, outOfAge}, "is outOfAge"},
		{"(b) DUE_CAPPED_BY_MAX_AGE ends before overdue", upcoming, []engine.Assessment{capped(engine.ReasonDueCappedByMaxAge, "2026-04-07"), upcoming}, "exact cap"},
		{"(b) SERIES_MAY_NOT_COMPLETE ends before overdue", upcoming, []engine.Assessment{upcoming, capped(engine.ReasonSeriesMayNotComplete, "2026-03-31")}, "exact cap"},
		{"cap on the overdue date", upcoming, []engine.Assessment{capped(engine.ReasonDueCappedByMaxAge, "2026-04-08"), upcoming}, ""},
		{"no next dose", outOfAge, []engine.Assessment{outOfAge, capped(engine.ReasonDueCappedByMaxAge, "2026-01-01")}, ""},
	} {
		got := noDoseRangeP1(snap, lo, c.wide, c.days)
		if c.want == "" && got != "" || c.want != "" && !strings.Contains(got, c.want) {
			t.Errorf("%s: noDoseRangeP1 gives %q, want a message with %q", c.name, got, c.want)
		}
	}
}

// TestPropertyStartAgeGroupsWindowsSeeds runs the two start-age oracles
// against named window variants that exercise the reached-bracket skip
// and the birth-range guard (issue #40), in addition to seed 29 in fixtures.
// Across the seeds it requires a reached-bracket skip, a shown day where the
// new dose's A2 tier kept a check that the skip with no product drops
// (earliestCounts.tierKept; issue #86, PR75:4, Q211), a birth-range
// guard, and a birth range where an earlier day lacks a product group that
// the latest day uses and shows (noDoseRangeCounts.lost, issue #96).
func TestPropertyStartAgeGroupsWindowsSeeds(t *testing.T) {
	t.Parallel()
	var earliest earliestCounts
	var birthRange noDoseRangeCounts
	for _, seed := range []uint64{3, 8, 10, 18, 19, 24, 27, 31, 32, 36, 38, 40, 41, 153} {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			fx := seededVariant(t, "minimal-start-age-groups", "~windows", fixtureWindows(t), seed)
			e := doseOnEarliestDateLoop(t, fx)
			r := noDoseBirthRangeLoop(t, fx, 150)
			t.Logf("earliest %+v, birth range %+v", e, r)
			earliest.add(e)
			birthRange.add(r)
		})
	}
	t.Logf("totals: earliest %+v, birth range %+v", earliest, birthRange)
	if earliest.reached == 0 {
		t.Error("no reached-bracket skip across the named seeds")
	}
	if earliest.tierKept == 0 {
		t.Error("no shown day where the new dose's A2 tier kept a check that the skip with no product drops")
	}
	if birthRange.guarded == 0 {
		t.Error("no birth-range bracket-term guard across the named seeds")
	}
	if birthRange.lost == 0 {
		t.Error("no birth range where an earlier day lacks a product group that the latest day uses and shows (issue #96)")
	}
}

// TestPropertyDoseOneWideningAddsBrackets (P1; SAD §5.3 step 3, Q33, Q49):
// with doses given, narrowing a month- or year-precision dose date to a day
// inside its range never matches a start-age bracket that the wide date did
// not. A bracket's reach runs from the previous bracket's max in its group
// (from birth for the first) to its own max, so a dose-1 range that may fall
// in a bracket or in the gap above it matches both (PR #27).
//
// matched(x) is the union of an assessment's AGE_AT_START_UNCERTAIN
// candidates and its seriesUsed: each group's matches, or its kept last
// bracket when nothing matches. The property needs the same records to be
// dose-1 candidates in both inputs, with the narrow ranges inside the wide
// ones, so it runs on snapshots that Validate gives no problem (one dose-1
// minimum age per group, no Warn) and skips an assessment pair when
// either has no seriesUsed, OVERLAPPING_ESTIMATED_DATES,
// NUMBERING_CONFLICT, or a DOSE_INVALID or DOSE_POSSIBLY_INVALID at
// position 1, or the wide one has any DOSE_POSSIBLY_INVALID.
//
// Half the draws move the chosen dose to the month of the older birth end +
// a random bracket max ± 45 days, so that it straddles a reach bound. On
// minimal-start-age-gap some wide input must match gap-a and gap-b and more
// brackets than its narrowed form.
func TestPropertyDoseOneWideningAddsBrackets(t *testing.T) {
	t.Parallel()
	for _, fx := range fixtures(t) {
		if len(ruleset.Validate(fx.snap)) > 0 || !slices.ContainsFunc(fx.snap.Series, func(sr ruleset.Series) bool { return sr.StartAge != nil }) {
			continue
		}
		maxes := bracketMaxes(fx.snap)
		rng := rand.New(rand.NewPCG(79, uint64(len(fx.name))))
		gapPair := 0
		for range 10 * propertyRuns {
			in := randomInput(t, rng, fx.snap)
			var wideDoses []int
			for i, r := range in.Doses {
				if lo, hi, ok := testPeriod(r.Date, in.Today); ok && lo != hi {
					wideDoses = append(wideDoses, i)
				}
			}
			if len(wideDoses) == 0 {
				continue
			}
			i := wideDoses[rng.IntN(len(wideDoses))]
			birthLo, _, birthOK := testPeriod(in.Profile.Birth, in.Today)
			if birthOK && len(maxes) > 0 && rng.IntN(2) == 0 {
				d := birthLo.AddSpan(maxes[rng.IntN(len(maxes))]).AddDays(rng.IntN(91) - 45)
				if !d.After(in.Today) && !d.Before(birthLo) {
					in.Doses[i].Date = engine.RecalledDate{Value: d.String()[:7], Precision: engine.Month}
				}
			}
			lo, hi, ok := testPeriod(in.Doses[i].Date, in.Today)
			if !ok {
				continue
			}
			if birthOK {
				lo = slices.MaxFunc([]engine.Date{lo, birthLo}, engine.Date.Compare)
			}
			if lo.After(hi) {
				continue
			}
			wide, _ := evaluate(t, fx.engine, fx.snap, in)
			narrow := cloneInput(in)
			narrow.Doses[i].Date = engine.RecalledDate{Value: lo.AddDays(rng.IntN(daysBetween(lo, hi) + 1)).String(), Precision: engine.Day}
			got, _ := evaluate(t, fx.engine, fx.snap, narrow)
			for j, a := range wide.Assessments {
				b := got.Assessments[j]
				if !bracketed(snapshotOn(fx.snap, in.Today), a.Disease) || a.SeriesUsed == nil || b.SeriesUsed == nil ||
					unplaced(a) || unplaced(b) || hasCode(a, engine.ReasonDosePossiblyInvalid) {
					continue
				}
				mw, mn := matchedBrackets(a), matchedBrackets(b)
				for id := range mn {
					if !mw[id] {
						t.Fatalf("%s %s: narrowing %s to %s matches %s, which the wide date does not\nwide   %+v\nnarrow %+v\ninput  %+v",
							fx.name, a.Disease, in.Doses[i].Date.Value, narrow.Doses[i].Date.Value, id, a, b, in)
					}
				}
				if len(mw) > len(mn) && mw["gap-a"] && mw["gap-b"] {
					gapPair++
				}
			}
		}
		if fx.name == "minimal-start-age-gap" && gapPair == 0 {
			t.Errorf("%s: no wide dose-1 range matched both brackets around the gap", fx.name)
		}
	}
}

// unplaced reports whether an assessment's dose-1 candidates may differ
// from a narrower or wider input's: the doses are not placed, or a dose at
// position 1 fails a check.
func unplaced(a engine.Assessment) bool {
	if hasCode(a, engine.ReasonOverlappingEstimatedDates) || hasCode(a, engine.ReasonNumberingConflict) {
		return true
	}
	return slices.ContainsFunc(a.Reasons, func(r engine.Reason) bool {
		return (r.Code == engine.ReasonDoseInvalid || r.Code == engine.ReasonDosePossiblyInvalid) && r.Params.Number == 1
	})
}

// matchedBrackets returns the series an assessment's bracket choice
// matched: its AGE_AT_START_UNCERTAIN candidates and its seriesUsed.
func matchedBrackets(a engine.Assessment) map[string]bool {
	m := map[string]bool{}
	for _, r := range reasonsWith(a, engine.ReasonAgeAtStartUncertain) {
		for _, c := range r.Params.Candidates {
			m[c.Series] = true
		}
	}
	for _, id := range a.SeriesUsed {
		m[id] = true
	}
	return m
}

// TestPropertyBracketMinAgeOnShownDates (issue #95, P1, Q235, Q239–Q242):
// for a snapshot that ruleset.Validate accepts, with no dose of a disease
// whose product group has several start-age brackets, a dose 1 of a shown
// product (of no product when none is shown) on the shown due or overdue
// date is never DOSE_INVALID or DOSE_POSSIBLY_INVALID for its minimum age.
// The bracket whose reach holds that date judges the dose; its reach can
// start below its min (a gap is the upper bracket's, Q33), and on a day
// when the bracket just below has ended, at an older bracket's max, so
// FIRST_DOSE_MIN_AGE_ABOVE_REACH bounds dose 1's minAge by each of them.
// The birth date is day-precise. A day before today that lands in the
// reach of a series outside today's choice and fails its minimum age is
// skipped, as in TestPropertyDoseOnEarliestDateCounts (reachedBracketSkip,
// Q113 (a)).
//
// The inputs are randomDayInput's with the doses removed, on every
// fixture with a bracketed disease (minimal-start-age-groups~windows
// included, and its named seeds of TestPropertyStartAgeGroupsWindowsSeeds),
// bracketAboveCase's groups (issue #46: upper brackets with their own
// maximum ages, so a shown date can be capped; dose 1's minAge is P6W in
// every bracket, so none has the shape), and bracketMinAgeCase's groups,
// which draw an upper bracket's dose-1 minAge at, between and above its
// floor and min. Counters fail the test when no draw is rejected with
// FIRST_DOSE_MIN_AGE_ABOVE_REACH (the generator no longer draws the
// shape), or when no checked date lies in another bracket's reach, in a
// gap below a bracket, or in a reach that grew down because the bracket
// below it has ended.
func TestPropertyBracketMinAgeOnShownDates(t *testing.T) {
	t.Parallel()
	var c minAgeShownCounts
	for _, fx := range fixtures(t) {
		if !slices.ContainsFunc(fx.snap.Series, func(sr ruleset.Series) bool { return sr.StartAge != nil }) {
			continue
		}
		rng := rand.New(rand.NewPCG(95, uint64(len(fx.name))))
		for range propertyRuns {
			in := randomDayInput(t, rng, fx.snap)
			in.Doses = []engine.DoseRecord{}
			c.add(checkMinAgeOnShownDates(t, fx, in))
		}
	}
	for _, seed := range []uint64{3, 8, 10, 18, 19, 24, 27, 31, 32, 36, 38, 40, 41, 153} {
		fx := seededVariant(t, "minimal-start-age-groups", "~windows", fixtureWindows(t), seed)
		rng := rand.New(rand.NewPCG(95, seed))
		for range propertyRuns / 4 {
			in := randomDayInput(t, rng, fx.snap)
			in.Doses = []engine.DoseRecord{}
			c.add(checkMinAgeOnShownDates(t, fx, in))
		}
	}
	above := rand.New(rand.NewPCG(95, 46))
	for cases := 0; cases < propertyRuns; {
		fx, in, ok := bracketAboveCase(t, above)
		if !ok {
			continue
		}
		cases++
		c.add(checkMinAgeOnShownDates(t, fx, in))
	}
	rng := rand.New(rand.NewPCG(95, 95))
	shape := 0
	for cases := 0; cases < propertyRuns; {
		fx, in, problems := bracketMinAgeCase(t, rng)
		if len(ruleset.Rejects(problems)) > 0 {
			if slices.ContainsFunc(problems, func(p ruleset.Problem) bool { return p.Code == ruleset.FirstDoseMinAgeAboveReach }) {
				shape++
			}
			continue
		}
		cases++
		c.add(checkMinAgeOnShownDates(t, fx, in))
	}
	t.Logf("%+v, %d generated groups rejected with FIRST_DOSE_MIN_AGE_ABOVE_REACH", c, shape)
	switch {
	case shape == 0:
		t.Error("no generated group was rejected with FIRST_DOSE_MIN_AGE_ABOVE_REACH: bracketMinAgeCase no longer draws the shape")
	case c.other == 0:
		t.Error("no checked date lay in the reach of a bracket other than the shown series")
	case c.gap == 0:
		t.Error("no checked date lay in a gap below a bracket")
	case c.grown == 0:
		t.Error("no checked date lay in a reach that grew down because the bracket just below it had ended")
	}
}

// minAgeShownCounts counts TestPropertyBracketMinAgeOnShownDates's checked
// doses (checked), the days skipped as reachedBracketSkip says (skipped),
// and the checked days that lie in the reach of a series outside the
// assessment's seriesUsed (other), in a gap below that series' bracket
// (gap), and in its reach on a day when a bracket of its group that ended
// would have held them (grown).
type minAgeShownCounts struct{ checked, skipped, other, gap, grown int }

func (c *minAgeShownCounts) add(o minAgeShownCounts) {
	c.checked += o.checked
	c.skipped += o.skipped
	c.other += o.other
	c.gap += o.gap
	c.grown += o.grown
}

// checkMinAgeOnShownDates checks TestPropertyBracketMinAgeOnShownDates on
// one no-dose input with a day-precise birth date.
func checkMinAgeOnShownDates(t *testing.T, fx fixture, in engine.Input) minAgeShownCounts {
	t.Helper()
	var c minAgeShownCounts
	b, _, ok := testPeriod(in.Profile.Birth, in.Today)
	if !ok || in.Profile.Birth.Precision != engine.Day {
		return c
	}
	out, _ := evaluate(t, fx.engine, fx.snap, in)
	for i, a := range out.Assessments {
		if a.NextDose == nil || a.NextDose.Number != 1 || !multiBracket(fx.snap, a.Disease) {
			continue
		}
		products := []*string{nil}
		if len(a.Products) > 0 {
			products = nil
			for j := range a.Products {
				products = append(products, &a.Products[j])
			}
		}
		for _, day := range []engine.Date{a.NextDose.Due, a.NextDose.Overdue} {
			for _, p := range products {
				if reachedBracketSkip(fx, in, a.Disease, day, p) {
					c.skipped++
					continue
				}
				next := cloneInput(in)
				next.Today = slices.MaxFunc([]engine.Date{in.Today, day}, engine.Date.Compare)
				rec := engine.DoseRecord{ID: "shown-dose-one", Diseases: []string{a.Disease}, Date: dayDate(day.String()), Product: p}
				next.Doses = append(next.Doses, rec)
				after, _ := evaluate(t, fx.engine, fx.snap, next)
				got := after.Assessments[i]
				for _, r := range got.Reasons {
					if (r.Code == engine.ReasonDoseInvalid || r.Code == engine.ReasonDosePossiblyInvalid) && r.Params.Dose == rec.ID &&
						slices.Contains(r.Params.Checks, engine.CheckMinAge) {
						product := "no product"
						if p != nil {
							product = *p
						}
						t.Fatalf("%s %s: a dose 1 of %s on the shown day %s (next dose %+v) is %s{minAge}\nbefore %+v\nafter  %+v\ninput %+v",
							fx.name, a.Disease, product, day, *a.NextDose, r.Code, a, got, in)
					}
				}
				c.checked++
				c.add(reachKind(fx.snap, a, b, next.Today, day))
			}
		}
	}
	return c
}

// multiBracket reports whether a product group of the disease has two
// series with a start-age bracket, in any window.
func multiBracket(s *ruleset.Snapshot, disease string) bool {
	groups := map[string]int{}
	for _, sr := range s.Series {
		if sr.Disease != disease || sr.StartAge == nil {
			continue
		}
		g := "\x00"
		if sr.Product != nil {
			g = *sr.Product
		}
		groups[g]++
		if groups[g] > 1 {
			return true
		}
	}
	return false
}

// reachKind classifies a checked day for the counters: the series whose
// reach holds day in the segment in effect on asOf, by group (reachAt),
// outside a's seriesUsed (other); and, before that series' min, day in the
// bracket of a series of that group that is not in effect on asOf (grown),
// else day in a gap below it (gap).
func reachKind(s *ruleset.Snapshot, a engine.Assessment, b, asOf, day engine.Date) minAgeShownCounts {
	var c minAgeShownCounts
	seg := snapshotOn(s, asOf)
	groups := map[string][]ruleset.Series{}
	for _, sr := range seg.Series {
		if sr.Disease == a.Disease && sr.StartAge != nil {
			g := "\x00"
			if sr.Product != nil {
				g = *sr.Product
			}
			groups[g] = append(groups[g], sr)
		}
	}
	for _, group := range groups {
		if len(group) < 2 {
			continue
		}
		sr := reachAt(group, b, day)
		if slices.Contains(a.SeriesUsed, sr.ID) {
			continue
		}
		c.other = 1
		if !day.Before(b.AddSpan(sr.StartAge.Min)) {
			continue
		}
		// Below sr's min: in the bracket of a series of the group that is
		// not in effect on asOf (grown), else in a gap below sr (gap).
		if slices.ContainsFunc(s.Series, func(e ruleset.Series) bool {
			return e.Disease == a.Disease && e.StartAge != nil && e.StartAge.Max != nil && !inEffect(e, asOf) &&
				(e.Product == nil) == (sr.Product == nil) && (e.Product == nil || *e.Product == *sr.Product) &&
				!day.Before(b.AddSpan(e.StartAge.Min)) && day.Before(b.AddSpan(*e.StartAge.Max))
		}) {
			c.grown = 1
		} else {
			c.gap = 1
		}
	}
	return c
}

// bracketMinAgeCase draws a no-dose input and a generic group of two or
// three start-age brackets in months for
// TestPropertyBracketMinAgeOnShownDates (issue #95), with the group's
// Validate problems; the caller checks only the accepted draws.
//   - A gap of 1–6 months lies below the second bracket one time in three.
//   - Each upper bracket's dose-1 minAge is at the lowest bracket's max, at
//     its floor (the max below), in the gap, at its min, or 1–3 months
//     above its min, written in weeks one time in four (the 28/31-day
//     band); the lowest bracket's is at birth or 1–3 months past its min.
//     At the lowest max, the top bracket of three is accepted when the
//     middle one ends, so its reach that grew down is checked.
//   - Dose 1 is due from 1 month before its bracket's max to 3 months
//     past it, with a buffer of 1–6 weeks one time in four, so due and
//     overdue dates fall in the reach above.
//   - One time in two the group is split at a date in [today, today + 1y]
//     into "-old" copies before it (each with its own dose-1 minAge drawn
//     the same way) and the group after it; in a three-bracket group the
//     middle bracket then ends at that date instead one time in two, so
//     that the top bracket's reach grows down to the lowest max.
//
// The birth date makes the age today fall anywhere below the last floor +
// 8 months.
func bracketMinAgeCase(t *testing.T, rng *rand.Rand) (fixture, engine.Input, []ruleset.Problem) {
	t.Helper()
	months := func(n int) string { return fmt.Sprintf("P%dM", n) }
	n := 2 + rng.IntN(2)
	mins, maxes := []int{0}, []int{}
	for k := range n - 1 {
		maxes = append(maxes, mins[k]+6+rng.IntN(19))
		next := maxes[k]
		if k == 0 && rng.IntN(3) == 0 {
			next += 1 + rng.IntN(6)
		}
		mins = append(mins, next)
	}
	group := func(suffix string) []ruleset.Series {
		var series []ruleset.Series
		for k := range n {
			minAge := "P0D"
			switch {
			case k == 0 && rng.IntN(2) == 0:
				minAge = months(1 + rng.IntN(3))
			case k > 0:
				m := []int{maxes[0], maxes[k-1], maxes[k-1] + rng.IntN(mins[k]-maxes[k-1]+1), mins[k], mins[k] + 1 + rng.IntN(3)}[rng.IntN(5)]
				minAge = months(m)
				if rng.IntN(4) == 0 {
					minAge = fmt.Sprintf("P%dW", (m*365/12+rng.IntN(7))/7)
				}
			}
			top := mins[k] + 12
			if k < n-1 {
				top = maxes[k]
			}
			d1 := rule(t, minAge, "", "", ruleset.FromBirth, months(max(1, top-1+rng.IntN(5))))
			if rng.IntN(4) == 0 {
				d1.Buffer = spanOf(t, fmt.Sprintf("P%dW", 1+rng.IntN(6)))
			}
			sr := qSeries(t, fmt.Sprintf("m%d%s", k, suffix), "", "", "", []ruleset.DoseRule{d1})
			maxAge := ""
			if k < n-1 {
				maxAge = months(maxes[k])
			}
			series = append(series, ws(t, sr, "", "", months(mins[k]), maxAge))
		}
		return series
	}
	series := group("")
	today := mustDate(t, "2020-01-01").AddDays(rng.IntN(3650))
	if rng.IntN(2) == 0 {
		y, m, d := today.AddDays(rng.IntN(366)).YMD()
		cut := &ruleset.Date{Year: y, Month: m, Day: d}
		if n == 3 && rng.IntN(2) == 0 {
			series[1].ValidTo = cut
		} else {
			before := group("-old")
			for i := range series {
				before[i].ValidTo = cut
				series[i].ValidFrom = cut
			}
			series = append(before, series...)
		}
	}
	s := oneDiseaseSnapshot(nil, series...)
	problems := ruleset.Validate(s)
	if len(ruleset.Rejects(problems)) > 0 {
		return fixture{}, engine.Input{}, problems
	}
	e, err := engine.New(s)
	if err != nil {
		t.Fatal(err)
	}
	birth := today.AddDays(-rng.IntN((mins[n-1] + 8) * 31))
	in := engine.Input{Today: today, Profile: engine.Profile{Birth: dayDate(birth.String())}, Doses: []engine.DoseRecord{}}
	return fixture{name: "bracket-min-age", snap: s, engine: e}, in, problems
}
