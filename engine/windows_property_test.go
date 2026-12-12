package engine_test

import (
	"bytes"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/fugo101/vaxbook/engine"
	"github.com/fugo101/vaxbook/ruleset"
)

// Window helpers of the property tests (issue #29 In scope 2–3, S4c). The
// oracles written before S4c read every series of the snapshot. With
// validity windows the engine uses the series in effect today, and a dose
// can meet the rule in effect on its date (versions) or, for a trailing
// undated slot, the series of the segments from its predecessor on (the
// Q105 envelope). The oracles do not re-implement either: they read the
// snapshot as of today, and an input is checked for a disease only when
// every date from birth (or from the earliest dose with no birth date) to
// today lies in today's segment, where versions cannot arise.

// windowOf converts a series' validity bounds; ok is false for an absent
// bound.
func windowOf(sr ruleset.Series) (from, to engine.Date, hasFrom, hasTo bool) {
	conv := func(d *ruleset.Date) (engine.Date, bool) {
		if d == nil {
			return engine.Date{}, false
		}
		v, err := engine.NewDate(d.Year, d.Month, d.Day)
		if err != nil {
			panic(err)
		}
		return v, true
	}
	from, hasFrom = conv(sr.ValidFrom)
	to, hasTo = conv(sr.ValidTo)
	return from, to, hasFrom, hasTo
}

// inEffect reports whether series sr is in effect on day.
func inEffect(sr ruleset.Series, day engine.Date) bool {
	from, to, hasFrom, hasTo := windowOf(sr)
	return (!hasFrom || !day.Before(from)) && (!hasTo || day.Before(to))
}

// windowed reports whether some series of s has a validity window.
func windowed(s *ruleset.Snapshot) bool {
	return slices.ContainsFunc(s.Series, func(sr ruleset.Series) bool { return sr.ValidFrom != nil || sr.ValidTo != nil })
}

// boundaries returns the disease's series and rule bounds, ascending.
// Rule bounds have cut segments since S6 and can start a booster check
// or an extraDose run since issue #61.
func boundaries(s *ruleset.Snapshot, disease string) []engine.Date {
	var out []engine.Date
	add := func(fromBound, toBound *ruleset.Date) {
		from, to, hasFrom, hasTo := windowOf(ruleset.Series{ValidFrom: fromBound, ValidTo: toBound})
		if hasFrom {
			out = append(out, from)
		}
		if hasTo {
			out = append(out, to)
		}
	}
	for _, sr := range s.Series {
		if sr.Disease == disease {
			add(sr.ValidFrom, sr.ValidTo)
		}
	}
	for _, r := range s.Rules {
		if r.Disease == disease {
			add(r.ValidFrom, r.ValidTo)
		}
	}
	slices.SortFunc(out, engine.Date.Compare)
	return slices.Compact(out)
}

// snapshotOn returns s with only the series in effect on day, their windows
// removed: the snapshot a window-blind oracle reads. A windowless s is
// returned as it is.
func snapshotOn(s *ruleset.Snapshot, day engine.Date) *ruleset.Snapshot {
	if !windowed(s) {
		return s
	}
	out := *s
	out.Series = nil
	for _, sr := range s.Series {
		if inEffect(sr, day) {
			sr.ValidFrom, sr.ValidTo = nil, nil
			out.Series = append(out.Series, sr)
		}
	}
	return &out
}

// historyInToday reports whether every date of in's history for disease,
// from the birth date's earliest day (or the earliest dose date with no
// birth date, or no lower bound with no birth date and an undated record)
// to today, lies in today's validity segment: no boundary b of the disease
// with lower < b ≤ today.
func historyInToday(s *ruleset.Snapshot, disease string, in engine.Input) bool {
	bs := boundaries(s, disease)
	if len(bs) == 0 {
		return true
	}
	lower, bounded := in.Today, true
	if lo, _, ok := testPeriod(in.Profile.Birth, in.Today); ok {
		lower = lo
	} else {
		for _, r := range in.Doses {
			if !slices.Contains(r.Diseases, disease) {
				continue
			}
			if lo, _, ok := testPeriod(r.Date, in.Today); ok {
				if lo.Before(lower) {
					lower = lo
				}
			} else if r.Date.Precision == engine.Unknown {
				bounded = false
			}
		}
	}
	return !slices.ContainsFunc(bs, func(b engine.Date) bool { return (!bounded || lower.Before(b)) && !b.After(in.Today) })
}

// on returns fx with its snapshot as of in.Today (snapshotOn), and whether
// a window-blind oracle may check disease on in (historyInToday).
func (fx fixture) on(in engine.Input) (fixture, func(disease string) bool) {
	if !windowed(fx.snap) {
		return fx, func(string) bool { return true }
	}
	out := fx
	out.snap = snapshotOn(fx.snap, in.Today)
	return out, func(disease string) bool { return historyInToday(fx.snap, disease, in) }
}

// checkSeriesInEffect checks one assessment of in on snapshot s (issue #29
// In scope 4): NO_SERIES_IN_EFFECT appears iff no series of the disease is
// in effect today, unless a step-1 or step-2 ⚪ wins; it is then the only
// reason, with no seriesUsed, products or next dose. An information-only
// disease never lists it: layer 1 stops before step 3 (issue #16 In scope
// 4). seriesUsed names only series in effect today.
func checkSeriesInEffect(t testing.TB, name string, s *ruleset.Snapshot, in engine.Input, a engine.Assessment) {
	t.Helper()
	none := !slices.ContainsFunc(s.Series, func(sr ruleset.Series) bool { return sr.Disease == a.Disease && inEffect(sr, in.Today) })
	stepOneTwo := hasRecordProblem(a) || hasCode(a, engine.ReasonOverlappingEstimatedDates) || hasCode(a, engine.ReasonNumberingConflict)
	if infoOnlyDisease(s, a.Disease) {
		if hasCode(a, engine.ReasonNoSeriesInEffect) {
			t.Fatalf("%s %s: an information-only disease lists NO_SERIES_IN_EFFECT\nassessment %+v", name, a.Disease, a)
		}
		return
	}
	if got := hasCode(a, engine.ReasonNoSeriesInEffect); !stepOneTwo && got != none {
		t.Fatalf("%s %s: NO_SERIES_IN_EFFECT %v, no series in effect on %s %v\nassessment %+v\ninput %+v", name, a.Disease, got, in.Today, none, a, in)
	}
	if hasCode(a, engine.ReasonNoSeriesInEffect) && (len(a.Reasons) != 1 || a.SeriesUsed != nil || a.Products != nil || a.NextDose != nil || a.Bucket != engine.BucketUnknown) {
		t.Fatalf("%s %s: NO_SERIES_IN_EFFECT is not alone in a ⚪ with no seriesUsed\nassessment %+v", name, a.Disease, a)
	}
	for _, id := range a.SeriesUsed {
		i := slices.IndexFunc(s.Series, func(sr ruleset.Series) bool { return sr.ID == id })
		if i < 0 || !inEffect(s.Series[i], in.Today) {
			t.Fatalf("%s %s: seriesUsed names %s, not in effect on %s\ninput %+v", name, a.Disease, id, in.Today, in)
		}
	}
}

// infoOnlyDisease reports whether disease has scheduling infoOnly or
// pregnancyInfoOnly in s: neither walks, whatever the pregnancy state
// (issue #18 In scope 5).
func infoOnlyDisease(s *ruleset.Snapshot, disease string) bool {
	i := slices.IndexFunc(s.Diseases, func(d ruleset.Disease) bool { return d.ID == disease })
	if i < 0 || s.Diseases[i].Scheduling == nil {
		return false
	}
	sc := *s.Diseases[i].Scheduling
	return sc == ruleset.InfoOnly || sc == ruleset.PregnancyInfoOnly
}

// TestPropertySeriesInEffect runs checkSeriesInEffect on random inputs of
// every fixture.
func TestPropertySeriesInEffect(t *testing.T) {
	t.Parallel()
	noSeries := 0
	for _, fx := range fixtures(t) {
		rng := rand.New(rand.NewPCG(29, uint64(len(fx.name))))
		for range propertyRuns {
			in := randomInput(t, rng, fx.snap)
			out, _ := evaluate(t, fx.engine, fx.snap, in)
			for _, a := range out.Assessments {
				checkAssessmentShape(t, fx.name, a)
				checkSeriesInEffect(t, fx.name, fx.snap, in, a)
				if hasCode(a, engine.ReasonNoSeriesInEffect) {
					noSeries++
				}
			}
		}
	}
	if noSeries == 0 {
		t.Fatal("no random input reached NO_SERIES_IN_EFFECT")
	}
}

// windowedVariant gives a third of s's series a random validity window
// (from only, to only, or both) and splits another third into two
// successive versions at a random date: the series ends there and a copy
// with the same ID and "-v2" starts there, its minimum intervals doubled or
// halved, so that a dose can meet the rule in effect on its date. Half the
// time the copy's dose-1 minimum age is also doubled or halved (in every
// plan alike), and so, each half the time, are its maxAgeComplete and
// maxAgeStart, so that a version's verdict can depend on the birth date
// (Q107). A span of 1 is doubled. Bounds are drawn in [lo, hi]. ok is
// false when Validate rejects the variant. A variant may leave a disease
// with no series in effect on some days.
func windowedVariant(rng *rand.Rand, s *ruleset.Snapshot, lo, hi engine.Date) (*ruleset.Snapshot, bool) {
	out := cloneSnapshot(s)
	span := daysBetween(lo, hi)
	date := func(d engine.Date) *ruleset.Date {
		y, m, dd := d.YMD()
		return &ruleset.Date{Year: y, Month: m, Day: dd}
	}
	n := len(out.Series)
	for i := range n {
		a, b := lo.AddDays(rng.IntN(span)), lo.AddDays(rng.IntN(span))
		if b.Before(a) {
			a, b = b, a
		}
		if a == b {
			b = b.AddDays(1)
		}
		switch rng.IntN(3) {
		case 0:
		case 1:
			switch rng.IntN(3) {
			case 0:
				out.Series[i].ValidFrom = date(a)
			case 1:
				out.Series[i].ValidTo = date(b)
			default:
				out.Series[i].ValidFrom, out.Series[i].ValidTo = date(a), date(b)
			}
		default:
			v2 := out.Series[i]
			v2.ID += "-v2"
			v2.Plans = slices.Clone(v2.Plans)
			for j := range v2.Plans {
				v2.Plans[j].Doses = slices.Clone(v2.Plans[j].Doses)
				for k, d := range v2.Plans[j].Doses {
					if d.MinInterval == nil {
						continue
					}
					m := *d.MinInterval
					if rng.IntN(2) == 0 {
						m.N *= 2
					} else {
						m.N /= 2
					}
					v2.Plans[j].Doses[k].MinInterval = &m
				}
			}
			scale := func(sp *ruleset.Span) *ruleset.Span {
				if sp == nil || rng.IntN(2) == 0 {
					return sp
				}
				m := *sp
				if m.N < 2 || rng.IntN(2) == 0 {
					m.N *= 2
				} else {
					m.N /= 2
				}
				return &m
			}
			if minAge := v2.Plans[0].Doses[0].MinAge; minAge != nil {
				if m := scale(minAge); m != minAge {
					for j := range v2.Plans {
						if v2.Plans[j].Doses[0].MinAge != nil && *v2.Plans[j].Doses[0].MinAge == *minAge {
							v2.Plans[j].Doses[0].MinAge = m
						}
					}
				}
			}
			v2.MaxAgeComplete, v2.MaxAgeStart = scale(v2.MaxAgeComplete), scale(v2.MaxAgeStart)
			out.Series[i].ValidTo, v2.ValidFrom = date(a), date(a)
			out.Series = append(out.Series, v2)
		}
	}
	return out, len(ruleset.Rejects(ruleset.Validate(out))) == 0
}

// rdate converts an engine date to a validity bound.
func rdate(d engine.Date) *ruleset.Date {
	y, m, dd := d.YMD()
	return &ruleset.Date{Year: y, Month: m, Day: dd}
}

// historySpan returns the earliest date of in's history for disease that
// #29's covering windows must contain: the earliest day of its earliest
// dated dose (today with none), or, when the disease has an undated
// record, the earliest day of the birth date, since the trailing slot's
// envelope reads the segments from b_old on (Q105). unbounded is set for an
// undated record with no birth date: the envelope then reads every segment
// up to today.
func historySpan(in engine.Input, disease string) (lower engine.Date, unbounded bool) {
	lower = in.Today
	undated := false
	for _, r := range in.Doses {
		if !slices.Contains(r.Diseases, disease) {
			continue
		}
		if lo, _, ok := testPeriod(r.Date, in.Today); ok && lo.Before(lower) {
			lower = lo
		} else if !ok && r.Date.Precision == engine.Unknown {
			undated = true
		}
	}
	if !undated {
		return lower, false
	}
	lo, _, ok := testPeriod(in.Profile.Birth, in.Today)
	if !ok {
		return lower, true
	}
	if lo.Before(lower) {
		lower = lo
	}
	return lower, false
}

// TestPropertyWindowsCoveringHistoryChangeNothing (issue #29): windows that
// contain every relevant date change nothing. Each random input of each
// windowless fixture is evaluated again on a variant where every series of
// a disease gets its own random window containing every date from the
// history's start (historySpan: the earliest dose date, today with no
// dose; from birth when the disease has an undated record, with no lower
// bound when there is no birth date either) to the latest overdue date the
// windowless output shows (today with none) and, since S4d (issue #36),
// the overdue date of every evaluated birth date whose today's run is a
// clean next dose (engine.CleanOverdues), in both readings of SAD §5.3 step
// 2, since R makes its own later runs (issue #83): a step-4 ⚪ hides the
// dates it compares, and a later boundary before one of them would start a
// later run. Every dose range and every date a run reads then lies in one
// segment, so no version arises, the envelope reads today's series only
// and no later run takes place: the output must be byte-equal to the
// windowless one. A counter fails the test when no window starts after the
// birth date's earliest day, the case a lower bound at birth would miss.
// A booster rule gets the window of the series its afterSeries names: a
// rule window outside it is the issue #63 Reject AFTER_SERIES_NOT_IN_EFFECT,
// and one with a validTo gets the issue #63 Warn RULE_VALIDITY_BOUNDED.
func TestPropertyWindowsCoveringHistoryChangeNothing(t *testing.T) {
	t.Parallel()
	compared, afterBirth := 0, 0
	for _, fx := range fixtures(t) {
		if windowed(fx.snap) {
			continue
		}
		// The RULE_VALIDITY_BOUNDED Warns are appended after the fixture's
		// own Warns, so those must all lie before /rules.
		for _, p := range ruleset.Validate(fx.snap) {
			if strings.HasPrefix(p.Path, "/rules/") {
				t.Fatalf("%s: rule problem %v", fx.name, p)
			}
		}
		rng := rand.New(rand.NewPCG(67, uint64(len(fx.name))))
		for range propertyRuns / 2 {
			in := randomInput(t, rng, fx.snap)
			out, want := evaluate(t, fx.engine, fx.snap, in)
			upper := in.Today
			for _, a := range out.Assessments {
				if a.NextDose != nil && a.NextDose.Overdue.After(upper) {
					upper = a.NextDose.Overdue
				}
			}
			overdues, err := engine.CleanOverdues(fx.engine, in)
			if err != nil {
				t.Fatal(err)
			}
			for _, ds := range overdues {
				for _, d := range ds {
					if d.After(upper) {
						upper = d
					}
				}
			}
			v := cloneSnapshot(fx.snap)
			birth, _, hasBirth := testPeriod(in.Profile.Birth, in.Today)
			for i := range v.Series {
				lower, unbounded := historySpan(in, v.Series[i].Disease)
				if !unbounded && rng.IntN(4) != 0 {
					from := lower.AddDays(-rng.IntN(400))
					v.Series[i].ValidFrom = rdate(from)
					if hasBirth && from.After(birth) {
						afterBirth++
					}
				}
				if rng.IntN(4) != 0 {
					v.Series[i].ValidTo = rdate(upper.AddDays(1 + rng.IntN(400)))
				}
			}
			v.Rules = slices.Clone(fx.snap.Rules)
			warns := warnCodes(fx.snap)
			for j, r := range v.Rules {
				if k := slices.IndexFunc(v.Series, func(sr ruleset.Series) bool { return sr.ID == r.AfterSeries }); r.Kind == ruleset.RuleBooster && k >= 0 {
					v.Rules[j].ValidFrom, v.Rules[j].ValidTo = v.Series[k].ValidFrom, v.Series[k].ValidTo
					if v.Rules[j].ValidTo != nil {
						warns = append(warns, ruleset.RuleValidityBounded)
					}
				}
			}
			e := newEngine(t, v, warns...)
			if _, got := evaluate(t, e, v, in); !bytes.Equal(got, want) {
				t.Fatalf("%s: covering windows changed the output\nwindowless %s\nwindowed   %s\ninput %+v", fx.name, want, got, in)
			}
			compared++
		}
	}
	t.Logf("%d inputs compared, %d windows from after the birth date", compared, afterBirth)
	if compared == 0 || afterBirth == 0 {
		t.Fatalf("nothing compared (%d) or no window starts after the birth date (%d)", compared, afterBirth)
	}
}

// warnCodes returns the Warn codes Validate gives s, for newEngine.
func warnCodes(s *ruleset.Snapshot) []ruleset.ProblemCode {
	var out []ruleset.ProblemCode
	for _, p := range ruleset.Validate(s) {
		out = append(out, p.Code)
	}
	return out
}

// identicalCopy returns a copy of s where series i ends on cut and an
// identical copy "<id>-copy" starts that day, right after it in rule-set
// order: a series re-issued with identical rules. A booster rule whose
// afterSeries is series i is re-issued with it, the same way ("<id>-copy",
// afterSeries the copy): step 8 matches afterSeries against the end's
// seriesUsed by ID (issue #17 In scope 7), so a re-issue that left the rule
// on the ended series would be another rule set, not an identical one.
func identicalCopy(s *ruleset.Snapshot, i int, cut engine.Date) *ruleset.Snapshot {
	v := cloneSnapshot(s)
	cp := v.Series[i]
	cp.ID += "-copy"
	v.Series[i].ValidTo, cp.ValidFrom = rdate(cut), rdate(cut)
	v.Series = slices.Insert(v.Series, i+1, cp)
	v.Rules = slices.Clone(s.Rules)
	for j := len(v.Rules) - 1; j >= 0; j-- {
		if r := v.Rules[j]; r.Kind == ruleset.RuleBooster && r.AfterSeries == s.Series[i].ID {
			rc := r
			rc.ID += "-copy"
			rc.AfterSeries = cp.ID
			v.Rules[j].ValidTo, rc.ValidFrom = rdate(cut), rdate(cut)
			v.Rules = slices.Insert(v.Rules, j+1, rc)
		}
	}
	return v
}

// readCopyAsOriginal reads series copyID as origID in a's seriesUsed and
// in its reasons' series and candidates.
func readCopyAsOriginal(a *engine.Assessment, copyID, origID string) {
	for k, id := range a.SeriesUsed {
		if id == copyID {
			a.SeriesUsed[k] = origID
		}
	}
	for k := range a.Reasons {
		p := &a.Reasons[k].Params
		if p.Series == copyID {
			p.Series = origID
		}
		for c := range p.Candidates {
			if p.Candidates[c].Series == copyID {
				p.Candidates[c].Series = origID
			}
		}
	}
}

// TestPropertyIdenticalCopiesChangeNothing (issue #29 In scope 3, Q106,
// Q109): a series re-issued with identical rules changes nothing. Each
// random input of each windowless fixture is evaluated again on a variant
// where one random series ends on a date inside the input's history and an
// identical copy ("<id>-copy") starts that day (identicalCopy). The output
// must equal the windowless one once the copy's ID is read as the
// original's (readCopyAsOriginal). This is what the better-of dose verdict
// buys: without c's own verdict on the whole range, the parts could turn a
// possible verdict into a definite one. And it is what the twin rule buys
// (Q109): the series of the older segment that have a twin in effect today,
// the copied one and the others of its group alike, are not versions, so
// none can count a dose that today's candidate choice does not.
//
// That needs a cut inside an imprecise dose range that crosses a maximum
// age, which random inputs seldom give. So a fixture with maximum ages
// (ageLimits) also gets len(limits) × propertyRuns / 2 near-limit inputs
// (nearLimitInput), half the cuts fall inside an imprecise dose range of
// the disease, and a counter fails the test when no cut falls inside a
// dose range of a copied series with a maximum age. Any series is copied,
// one of a bracketed group included, and a second counter fails the test
// when no copied series has a start-age bracket.
//
// Since S4d (issue #36) a re-issue that takes effect after today changes
// nothing either: half the cuts outside a dose range lie in (today, today +
// 400d], and within (today, O] when the copied disease has a clean next
// dose whose overdue date O is after today (engine.CleanOverdues), the
// range where a series boundary would get a later run without the
// identical-segment skip. CleanOverdues also gives booster overdue dates
// (issue #61, Q155): step 8 checks a cut by O without an identical-segment
// skip and must agree. The result must have no series later run
// (engine.ResultViews' Later), and a counter requires a cut in (today, O]. A fixture with start-age brackets also gets propertyRuns
// / 2 no-dose inputs whose child is 1 to 40 days below a bracket max today,
// with a series of that bracket's disease copied. The fixtures' brackets
// give such a child no clean overdue date after today, so these draws
// reach no later run (their count is logged, not required); the bracket
// choice by the age at B is pinned by TestLaterRunIdenticalSegments.
func TestPropertyIdenticalCopiesChangeNothing(t *testing.T) {
	t.Parallel()
	compared, inside, bracketed, skipped, belowSkipped := 0, 0, 0, 0, 0
	for _, fx := range fixtures(t) {
		if windowed(fx.snap) {
			continue
		}
		rng := rand.New(rand.NewPCG(71, uint64(len(fx.name))))
		limits := ageLimits(fx.snap)
		var withMax []int // indexes of the series with a bracket max
		for j, sr := range fx.snap.Series {
			if sr.StartAge != nil && sr.StartAge.Max != nil {
				withMax = append(withMax, j)
			}
		}
		nearLimit, below := len(limits)*propertyRuns/2, 0
		if len(withMax) > 0 {
			below = propertyRuns / 2
		}
		for run := range propertyRuns/2 + nearLimit + below {
			var in engine.Input
			i := rng.IntN(len(fx.snap.Series))
			belowMax := false
			switch {
			case run < propertyRuns/2:
				in = randomInput(t, rng, fx.snap)
			case run < propertyRuns/2+nearLimit:
				in = nearLimitInput(t, rng, fx.snap, limits)
			default:
				in = randomDayInput(t, rng, fx.snap)
				in.Doses = []engine.DoseRecord{}
				birth := mustDate(t, in.Profile.Birth.Value)
				br := fx.snap.Series[withMax[rng.IntN(len(withMax))]]
				in.Today = birth.AddSpan(*br.StartAge.Max).AddDays(-1 - rng.IntN(40))
				if in.Today.Before(birth) {
					continue
				}
				belowMax = true
				var same []int
				for j, sr := range fx.snap.Series {
					if sr.Disease == br.Disease {
						same = append(same, j)
					}
				}
				i = same[rng.IntN(len(same))]
			}
			_, want := evaluate(t, fx.engine, fx.snap, in)
			orig := fx.snap.Series[i]
			lower, _ := historySpan(in, orig.Disease)
			cut := lower.AddDays(1 + rng.IntN(daysBetween(lower, in.Today)+1))
			// Half the time the cut falls inside an imprecise dose range of
			// the disease, where c's verdict on the whole range and the
			// parts' can differ.
			var ranges [][2]engine.Date
			for _, r := range in.Doses {
				if lo, hi, ok := testPeriod(r.Date, in.Today); ok && slices.Contains(r.Diseases, orig.Disease) && lo.Before(hi) {
					ranges = append(ranges, [2]engine.Date{lo, hi})
				}
			}
			// A cut after today gets a later run without the skip only up to
			// the overdue date of a clean next dose (engine.CleanOverdues),
			// so such a cut lies in (today, O] when O is after today.
			overdues, err := engine.CleanOverdues(fx.engine, in)
			if err != nil {
				t.Fatalf("CleanOverdues(%+v): %v", in, err)
			}
			span := 400
			for _, o := range overdues[orig.Disease] {
				if o.After(in.Today) {
					span = min(span, max(daysBetween(in.Today, o), 1))
				}
			}
			switch {
			case len(ranges) > 0 && rng.IntN(2) == 0:
				x := ranges[rng.IntN(len(ranges))]
				cut = x[0].AddDays(1 + rng.IntN(daysBetween(x[0], x[1])))
			case rng.IntN(2) == 0:
				cut = in.Today.AddDays(1 + rng.IntN(span))
			}
			if cut.After(in.Today) && slices.ContainsFunc(overdues[orig.Disease], func(o engine.Date) bool { return !o.Before(cut) }) {
				skipped++
				if belowMax {
					belowSkipped++
				}
			}
			if len(ageLimits(&ruleset.Snapshot{Series: []ruleset.Series{orig}})) > 0 &&
				slices.ContainsFunc(ranges, func(x [2]engine.Date) bool { return x[0].Before(cut) && !cut.After(x[1]) }) {
				inside++
			}
			if orig.StartAge != nil {
				bracketed++
			}
			v := identicalCopy(fx.snap, i, cut)
			e := newEngine(t, v, warnCodes(v)...)
			out, _ := evaluate(t, e, v, in)
			for j := range out.Assessments {
				readCopyAsOriginal(&out.Assessments[j], orig.ID+"-copy", orig.ID)
			}
			got, err := engine.EncodeOutput(out)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("%s: an identical copy of %s from %s changed the output\nwindowless %s\nwith copy  %s\ninput %+v", fx.name, orig.ID, cut, want, got, in)
			}
			views, err := engine.ResultViews(e, in)
			if err != nil {
				t.Fatalf("ResultViews(%+v): %v", in, err)
			}
			for disease, v := range views {
				if len(v.Later) > 0 {
					t.Fatalf("%s %s: an identical copy of %s from %s made later runs %+v\ninput %+v", fx.name, disease, orig.ID, cut, v.Later, in)
				}
			}
			compared++
		}
	}
	t.Logf("%d inputs compared, %d cut inside a dose range of a series with a maximum age, %d copies of a bracketed series, %d cuts in (today, O] of a clean next dose, %d of them for a no-dose child below a bracket max",
		compared, inside, bracketed, skipped, belowSkipped)
	if compared == 0 || inside == 0 || bracketed == 0 || skipped == 0 {
		t.Fatalf("nothing compared (%d), no cut inside a dose range of a series with a maximum age (%d), no bracketed series copied (%d) or no cut in (today, O] of a clean next dose (%d)",
			compared, inside, bracketed, skipped)
	}
}

// TestPropertySuspensionOverReissuedSeries (issue #82, Q165, Q166, Q183,
// Q184; SAD §5.3 step 10 layer 3, F11.8): a series suspension covers a
// shown next dose whose dates a re-issued copy of one of its series
// produces from the copy's first day, and only such a one. For each random
// input (randomInput) of each windowless fixture, one disease whose
// assessment shows a next dose with an overdue date O after today and a
// seriesUsed is drawn, and one series: from its seriesUsed three times in
// four, else any series of the disease. That series is re-issued as an
// identical copy (identicalCopy: "<id>-copy" from cut, with any booster
// rule that follows it) at a cut in (today, O] half the time, else in
// (O, O + 400]. The input is evaluated on the variant with a {series,
// <id>-copy} suspension added:
//   - cut in (today, O] and the series in seriesUsed: the disease is ⚪ with
//     SUSPENDED and no next dose. The series later runs skip the cut as an
//     identical segment (Q109) and read the copy as the twin that takes
//     over (Q165, Q183); the booster checks run at the cut and read its
//     series (Q166, Q184);
//   - cut in (today, O] with a day-precise birth date: SUSPENDED is added iff
//     suspending the original series on the windowless fixture adds it: the
//     copy produces the dates past the cut that the original would;
//   - cut after O with a day-precise birth date: SUSPENDED is not added,
//     since no run reaches the cut (F11.8: only the items that series
//     produced).
//
// A birth range is left out of the last two: an agreeing earlier birth date
// can run past the shown O, and its sub-range series are read without a
// copy. Counters: a cut in (today, O] that suspends under a series next
// dose and under a booster (BOOSTER_DUE), one that does not suspend (a
// series that did not produce the item), and a cut after O.
func TestPropertySuspensionOverReissuedSeries(t *testing.T) {
	t.Parallel()
	counts := map[string]int{}
	suspend := func(in engine.Input, id string) engine.Input {
		out := cloneProfileInput(in)
		out.Suspensions = append(out.Suspensions, engine.Suspension{Kind: engine.SuspendSeries, ID: id})
		return out
	}
	for _, fx := range fixtures(t) {
		if windowed(fx.snap) {
			continue
		}
		rng := rand.New(rand.NewPCG(82, uint64(len(fx.name))))
		for range propertyRuns {
			in := randomInput(t, rng, fx.snap)
			out, _ := evaluate(t, fx.engine, fx.snap, in)
			var shown []engine.Assessment
			for _, a := range out.Assessments {
				if a.NextDose != nil && a.NextDose.Overdue.After(in.Today) && len(a.SeriesUsed) > 0 {
					shown = append(shown, a)
				}
			}
			if len(shown) == 0 {
				continue
			}
			a := shown[rng.IntN(len(shown))]
			id := a.SeriesUsed[rng.IntN(len(a.SeriesUsed))]
			if rng.IntN(4) == 0 {
				var all []string
				for _, sr := range fx.snap.Series {
					if sr.Disease == a.Disease {
						all = append(all, sr.ID)
					}
				}
				id = all[rng.IntN(len(all))]
			}
			i := slices.IndexFunc(fx.snap.Series, func(sr ruleset.Series) bool { return sr.ID == id })
			o := a.NextDose.Overdue
			inside := rng.IntN(2) == 0
			cut := o.AddDays(1 + rng.IntN(400))
			if inside {
				cut = in.Today.AddDays(1 + rng.IntN(daysBetween(in.Today, o)))
			}
			v := identicalCopy(fx.snap, i, cut)
			e := newEngine(t, v, warnCodes(v)...)
			got, _ := evaluate(t, e, v, suspend(in, id+"-copy"))
			b := pick(t, got, a.Disease)
			checkAssessmentShape(t, fx.name, b)
			exact := in.Profile.Birth.Precision == engine.Day
			switch {
			case inside && slices.Contains(a.SeriesUsed, id):
				if b.Bucket != engine.BucketUnknown || b.NextDose != nil || !hasCode(b, engine.ReasonSuspended) {
					t.Fatalf("%s: a copy of %s from %s, in (today, O], suspended: got %+v, want ⚪ SUSPENDED\n  base %+v\n  input %+v", fx.name, id, cut, b, a, in)
				}
				if hasCode(a, engine.ReasonBoosterDue) {
					counts["copy in (today, O] suspends a booster"]++
				} else {
					counts["copy in (today, O] suspends a series next dose"]++
				}
			case inside && exact:
				w, _ := evaluate(t, fx.engine, fx.snap, suspend(in, id))
				if want := hasCode(pick(t, w, a.Disease), engine.ReasonSuspended); hasCode(b, engine.ReasonSuspended) != want {
					t.Fatalf("%s: a copy of %s from %s, in (today, O], suspended: got %+v, want SUSPENDED %v as for %s on the windowless fixture\n  base %+v\n  input %+v", fx.name, id, cut, b, want, id, a, in)
				}
				if !hasCode(b, engine.ReasonSuspended) {
					counts["copy in (today, O] of a series that did not produce it"]++
				}
			case !inside && exact:
				if hasCode(b, engine.ReasonSuspended) {
					t.Fatalf("%s: a copy of %s from %s, after O, suspended: got %+v\n  base %+v\n  input %+v", fx.name, id, cut, b, a, in)
				}
				counts["copy after O"]++
			}
		}
	}
	requireCounters(t, counts,
		"copy in (today, O] suspends a series next dose",
		"copy in (today, O] suspends a booster",
		"copy in (today, O] of a series that did not produce it",
		"copy after O",
	)
}
