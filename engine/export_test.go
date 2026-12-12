package engine

import (
	"errors"
	"slices"
	"testing"

	"github.com/fugo101/vaxbook/ruleset"
)

// NewUnchecked prepares an Engine for s as New does, without
// ruleset.Validate. It is test-only: a few tests pin the engine's choice
// on a shape that Validate rejects since issue #95
// (FIRST_DOSE_MIN_AGE_ABOVE_REACH), because no accepted snapshot reaches
// that engine path with exact dates.
func NewUnchecked(s *ruleset.Snapshot) (*Engine, error) {
	if s == nil {
		return nil, errors.New("engine: nil rule set snapshot")
	}
	return build(s)
}

// DisagreeingRecords returns, for each disease of e, the records whose
// DOSE_AFTER_MAX_AGE a maximum-age disagreement dropped (issue #15 In scope
// 5, Q52), by ID. It is test-only: the narrowing property limits its Q52/Q62
// exception to these records. A disease with none is absent.
func DisagreeingRecords(e *Engine, in Input) (map[string][]string, error) {
	birth, byDisease, err := e.prepare(in)
	if err != nil {
		return nil, err
	}
	out := map[string][]string{}
	pc := e.profileOf(in, birth)
	for i := range e.diseases {
		tl := &e.diseases[i]
		if _, res := tl.at(in.Today).assess(birth, in.Today, byDisease[tl.id], pc, &laterCfg{tl: tl}); len(res.disagreeing) > 0 {
			out[tl.id] = res.disagreeing
		}
	}
	return out, nil
}

// InfluencingSeries returns, for each disease of e, the sorted IDs of the
// series that layer 3 tests a series suspension against (issue #53, owner
// decision Q131 (a)): seriesUsed, and when it is not empty the later
// segments' series the shown dates were checked against (every joined later
// run's with its A3 doubt series, every Q109 twin of a skipped boundary and
// every series of a run a booster agreed with; issue #82) and, when step
// 4's results agree, those of every evaluated birth date, including A3's
// doubt series at each agreeing date, and the removed reading's set when
// two readings agree (issue #81, Q164, Q168, Q181). It is test-only and
// serves the series-suspension properties. A disease with none is absent.
// It reads the builder layer 3 itself reads (diseaseModel.influencing).
func InfluencingSeries(e *Engine, in Input) (map[string][]string, error) {
	birth, byDisease, err := e.prepare(in)
	if err != nil {
		return nil, err
	}
	out := map[string][]string{}
	pc := e.profileOf(in, birth)
	for i := range e.diseases {
		tl := &e.diseases[i]
		dz := tl.at(in.Today)
		a, res := dz.assess(birth, in.Today, byDisease[tl.id], pc, &laterCfg{tl: tl})
		if ids := dz.influencing(a, res); len(ids) > 0 {
			out[tl.id] = ids
		}
	}
	return out, nil
}

// LatestEndSeries returns, for each disease of e with a seriesUsed, the
// sorted IDs of seriesUsed and of the candidate series of every later run
// that the shown result (the latest evaluated birth date's) joined. It is
// test-only: TestPropertyLayersOnlyAppend subtracts it from
// InfluencingSeries to find series that another agreeing evaluated birth
// date or its later runs contribute, A3's doubt series of an agreeing
// date, and series an agreeing removed reading contributes (issue #53,
// Q131 (a), issue #81). Since issue #82 the subtraction also finds the
// skipped twins, the series of a booster check's runs and the later runs'
// doubt series, which this does not hold.
func LatestEndSeries(e *Engine, in Input) (map[string][]string, error) {
	birth, byDisease, err := e.prepare(in)
	if err != nil {
		return nil, err
	}
	out := map[string][]string{}
	pc := e.profileOf(in, birth)
	for i := range e.diseases {
		tl := &e.diseases[i]
		a, res := tl.at(in.Today).assess(birth, in.Today, byDisease[tl.id], pc, &laterCfg{tl: tl})
		if len(a.SeriesUsed) == 0 {
			continue
		}
		ids := slices.Clone(a.SeriesUsed)
		for _, lr := range res.later {
			for _, c := range lr.r.series {
				ids = append(ids, lr.dz.series[c].id)
			}
		}
		slices.Sort(ids)
		out[tl.id] = slices.Compact(ids)
	}
	return out, nil
}

// CandidateView is one candidate series of the final result of steps 4–9
// for a disease, as the S4b properties read it (issue #28): complete or
// not, its next dose number, the per-plan earliest dates of that dose
// (none when step 7 stopped), whether step 7 stopped on
// PREVIOUS_DOSE_DATE_UNKNOWN, and whether position 1 holds a dated record
// (else dose 1 is undated or implied, and step 7 may use the EQ20c
// stand-in). Counted maps each record the walk counts in the series to its
// position (issue #29: the tolerance property compares walks that count the
// same records at the same positions).
type CandidateView struct {
	Series           string
	Complete         bool
	K                int
	Earliest         []Date
	StoppedOnUnknown bool
	FirstDated       bool
	Counted          map[string]int
}

// ResultView is the final result of steps 4–9 of one disease: its
// candidates as walked, and the counted view (the same walks when no record
// is questioned). For compared results it is the latest evaluated date's.
// Next is the result's next dose, shown or masked (nil when it has none),
// after S4d's merge across later runs: the catch-up property reads a ⚪'s
// masked earliest date (issue #29). Later lists the later runs of that
// evaluated date in date order (issue #36): the properties read the
// candidates at k of the run whose segment holds F (catch-up) and of every
// run (the cap).
type ResultView struct {
	Walked, Counted []CandidateView
	Next            *NextDose
	Later           []LaterView
}

// LaterView is one later run of an evaluated date (issue #36 In scope 1):
// its boundary B and the IDs of its candidates at k, resolved on the model
// of the segment that starts at B, in rule-set order.
type LaterView struct {
	B   Date
	AtK []string
}

// EvaluateWithoutLaterRuns is Evaluate with S4d's later runs switched off
// for this call only (issue #36: "Later runs only narrow the result"
// compares the two). It is a per-call switch, not a package variable, so
// that the parallel properties do not race under -race.
func EvaluateWithoutLaterRuns(e *Engine, in Input) (Output, error) {
	birth, byDisease, err := e.prepare(in)
	if err != nil {
		return Output{}, err
	}
	out := Output{RuleSetVersion: e.version, Today: in.Today, Assessments: make([]Assessment, 0, len(e.diseases))}
	pc := e.profileOf(in, birth)
	for _, tl := range e.diseases {
		a, _ := tl.at(in.Today).assess(birth, in.Today, byDisease[tl.id], pc, nil)
		out.Assessments = append(out.Assessments, a)
		if pending(a) {
			out.HistoryIncompletePending = append(out.HistoryIncompletePending, tl.id)
		}
	}
	return out, nil
}

// CleanOverdues returns, for each disease of e, the overdue date of every
// evaluated birth date with a clean scheduled next dose before catch-up
// (PR #45 Q125) or a booster next dose (issue #61, Q155), before any later
// run, and of the booster step 8 builds from the history (issue #82), in
// both readings of SAD §5.3 step 2, since each makes its own later runs
// (issue #83). The windows-covering property uses those dates to bound its
// windows because a step-4 ⚪ hides the dates it compares (issue #36). A
// disease with no such date is absent.
func CleanOverdues(e *Engine, in Input) (map[string][]Date, error) {
	birth, byDisease, err := e.prepare(in)
	if err != nil {
		return nil, err
	}
	out := map[string][]Date{}
	pc := e.profileOf(in, birth)
	for i := range e.diseases {
		tl := &e.diseases[i]
		var ds []Date
		tl.at(in.Today).assess(birth, in.Today, byDisease[tl.id], pc, &laterCfg{tl: tl, onClean: func(o Date) { ds = append(ds, o) }})
		if len(ds) > 0 {
			out[tl.id] = ds
		}
	}
	return out, nil
}

// ResultViews returns the ResultView of each disease of e that reaches
// steps 4–9 (test-only).
func ResultViews(e *Engine, in Input) (map[string]ResultView, error) {
	birth, byDisease, err := e.prepare(in)
	if err != nil {
		return nil, err
	}
	view := func(dz diseaseModel, series []int, rs []candidateResult) []CandidateView {
		var out []CandidateView
		for i, r := range rs {
			v := CandidateView{Series: dz.series[series[i]].id, Complete: r.complete, K: r.walk.k,
				StoppedOnUnknown: r.next.stop && hasReason(r.next.reasons, ReasonPreviousDoseDateUnknown)}
			for _, p := range r.next.plans {
				v.Earliest = append(v.Earliest, p.earliest)
			}
			v.Counted = map[string]int{}
			for _, it := range r.walk.seq {
				if it.pos == 1 {
					v.FirstDated = it.dose.dated
				}
				if it.counted && it.pos <= dz.series[series[i]].length && it.dose.id != "" {
					v.Counted[it.dose.id] = it.pos
				}
			}
			for _, g := range r.walk.floating {
				v.Counted[g.id] = 0
			}
			out = append(out, v)
		}
		return out
	}
	out := map[string]ResultView{}
	pc := e.profileOf(in, birth)
	for i := range e.diseases {
		tl := &e.diseases[i]
		dz := tl.at(in.Today)
		_, res := dz.assess(birth, in.Today, byDisease[dz.id], pc, &laterCfg{tl: tl})
		if res.cands == nil {
			continue
		}
		v := ResultView{Walked: view(dz, res.series, res.cands)}
		for _, lr := range res.later {
			lv := LaterView{B: lr.at}
			for _, c := range lr.seriesAtK() {
				lv.AtK = append(lv.AtK, lr.dz.series[c].id)
			}
			v.Later = append(v.Later, lv)
		}
		if res.hasNext {
			nd := res.next
			v.Next = &nd
		}
		v.Counted = v.Walked
		if res.counted != nil {
			v.Counted = view(dz, res.series, res.counted)
		}
		out[dz.id] = v
	}
	return out, nil
}

// onlySegment returns disease i of e, failing unless the disease has one
// validity segment (a windowless snapshot): the internal tests that read a
// diseaseModel directly run on such snapshots (issue #29 In scope 2).
func onlySegment(t testing.TB, e *Engine, i int) diseaseModel {
	t.Helper()
	return e.diseases[i].only(t)
}

// only returns the timeline's model, failing unless it has one segment.
func (tl diseaseTimeline) only(t testing.TB) diseaseModel {
	t.Helper()
	if len(tl.models) != 1 {
		t.Fatalf("disease %s has %d validity segments, want 1", tl.id, len(tl.models))
	}
	return tl.models[0]
}
