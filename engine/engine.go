package engine

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/fugo101/vaxbook/ruleset"
)

// Engine evaluates inputs against one rule set snapshot. New copies what it
// needs from the snapshot, so an Engine is immutable and safe for concurrent
// use.
type Engine struct {
	version  string
	diseases []diseaseTimeline // per validity segment (issue #29)
	known    map[string]bool
	products map[string]bool // every catalog product ID, retired ones included
	// boosters are the diseases with a booster rule in the snapshot,
	// whatever its window: an immune declaration on one is ignored (issue
	// #62); F13.2 makes it not selectable (issue #17 In scope 3).
	boosters map[string]bool
}

// applies reports whether the declaration d is read (issue #62, Q133 (a)):
// its disease is in the snapshot, and it is not immune on a disease with a
// booster rule. Validate accepts the others, so that stored data that no
// longer fits the snapshot never blanks a profile; ignoring one only removes
// a block, so the engine advises.
func (e *Engine) applies(d Declaration) bool {
	return e.known[d.Disease] && (d.Kind != DeclaredImmune || !e.boosters[d.Disease])
}

type diseaseModel struct {
	id string
	// infoOnly: the disease's scheduling is infoOnly, so assess stops after
	// steps 1–2 (layer 1, issue #16 In scope 4). pregnancyInfoOnly: its
	// scheduling is pregnancyInfoOnly, which stops there too, and is layer 1
	// when the profile is not pregnant, layer 4 when it is (recordOnly,
	// issue #18 In scope 5). pregnancyConsider: the disease is considered
	// during pregnancy, so layer 4 applies to it while pregnant.
	infoOnly, pregnancyInfoOnly, pregnancyConsider bool

	series []seriesModel // in rule-set order; candidates index it
	all    []int         // every series
	// tier maps each non-retired catalog product that lists the disease to
	// the candidates of a dose with it (SAD §5.3 step 3, A2): its own
	// series, else the generic series, else every series. A dose with any
	// other product, or none, has every series (EQ14, Q36).
	tier map[string][]int
	// fallsThrough marks the catalog products whose tier is the every-series
	// fall-through (no series of their own and no generic series), which a
	// version of another segment never crosses groups through (issue #29
	// Q94).
	fallsThrough map[string]bool
	// noDose are the candidates when no dose is given: every series but
	// those of retired products, or every series when none is left (Q38).
	noDose []int
	// catalog are the non-retired products that list the disease, and
	// genericProducts those of them with no series of their own, in
	// snapshot order. A generic candidate offers genericProducts.
	catalog, genericProducts []string
	// groups are the product groups of the disease (the series with the
	// same product, or its generic series), in rule-set order of each
	// group's first series; groupOf maps a series to its group. Every
	// candidate list above is a union of whole groups, since a tier is a
	// group or every series and retirement is per product.
	groups  []groupModel
	groupOf []int
	// listing holds every catalog product that lists the disease, retired
	// ones included. It decides only whether a dose's product is named or
	// unknown for CHECK_PRODUCT_NAME and MIXED_PRODUCTS (anyUnknownProduct),
	// and is separate from the candidate tiers (issue #15, Q53).
	listing map[string]bool
	// live holds every catalog product with live: true, retired ones
	// included, whatever diseases it lists; hasLive reports that some
	// catalog product that lists the disease, retired included, is live.
	// The pregnancy notes and the pregnancy block after layer 8 read them
	// (issue #18 In scope 6 and 7).
	live    map[string]bool
	hasLive bool
	// booster and prePregnancy hold the rules in effect on this segment's
	// first day. extra and sameProduct hold every rule of the disease in
	// rule-set order with its window (compileRules, issue #61, Q152).
	booster      *boosterRule
	extra        []extraRule
	sameProduct  []datedRule
	prePregnancy []string
}

// groupModel is one product group. Its series are in bracket order: by
// startAge.min, an open-ended bracket last (ruleset.Validate makes the
// brackets of a group of several series disjoint for every month length,
// so the order is total). A group of one series may have no bracket (C8).
// Each bracket's floor is set from this order (compileDisease).
type groupModel struct {
	series []int
}

type seriesModel struct {
	id      string
	product string // "" for a generic series
	retired bool   // the series' product is retired
	length  int    // doses per plan; every plan has the same count (EQ5)
	// childhood: the series is childhood-stage, whose milestones
	// forgotChildhood masks (historyLayers, issue #16 In scope 7).
	childhood bool
	start     bracket
	plans     []planModel
	// maxStart and maxComplete are the series' maximum ages, absent for no
	// limit (exclusive bounds; SAD §5.2, issue #15). groupMax is the max of
	// the last bracket of the series' product group in bracket order, when
	// it has one: a maximum age to start for dose 1 of every series of the
	// group (A5, Q55). All three are series-level, not per plan.
	maxStart, maxComplete, groupMax optSpan
	// catchUp is catchUpAfterAge, absent for none: a clean next dose whose
	// earliest shown date is at or after birth + catchUp is handed to a
	// doctor (evaluation.catchUp; issue #29 In scope 5).
	catchUp optSpan
	// versions are the series of the disease's other validity segments that
	// may count a dose of this series as the rule in effect on its date
	// (version, issue #29 In scope 3), and cuts their segment bounds,
	// ascending. bare are the same versions with no maximum age, for the
	// walk of the start-age bracket choice (withoutMaxAges): the strict
	// copies, which a dose with no product or another product meets as in
	// step 5 (Q116). lenient are bare's lenient copies, which such a dose
	// meets all of, for that walk's second run (doseOneRanges, Q119); nil
	// when every bare version applies to such a dose already, so the two
	// runs agree. All are nil on a windowless snapshot.
	versions, bare, lenient []version
	cuts                    []Date
	// above holds copies of the following brackets in product-group order, which judge dose 1 past this bracket's max (issue #46, Q146).
	// Only start, plans, length, maxStart, maxComplete and groupMax are read. A copy's own above is nil.
	above []seriesModel
}

// hasMaxAges reports whether the series has any maximum age. Without one,
// no S4a check runs and the walk is S3b's.
func (s seriesModel) hasMaxAges() bool {
	return s.maxStart.ok || s.maxComplete.ok || s.groupMax.ok
}

// withoutMaxAges returns s with no maximum age: the walk of the start-age
// bracket choice (issue #15 In scope 2), so that the series chosen and the
// item counted at position 1 stay S3b's. Its versions are the strict bare
// copies; doseOneRanges swaps in the lenient ones for its second walk.
func (s seriesModel) withoutMaxAges() seriesModel {
	s.maxStart, s.maxComplete, s.groupMax = optSpan{}, optSpan{}, optSpan{}
	s.versions = s.bare
	return s
}

// startLimit returns dose 1's start limit for a person born on b: the
// earlier of b + maxAgeStart and b + the group's last bracket max, each when
// present (Q55). Spans of different units are compared as dates at b.
func (s seriesModel) startLimit(b Date) (Date, bool) { return s.startLimitAt(b, b) }

// startLimitAt is startLimit with maxAgeStart counted from ageBirth and the
// bracket max from bracketBirth: the next dose's start limit uses b_old and
// b_s (issue #28, Q65, Q73).
func (s seriesModel) startLimitAt(ageBirth, bracketBirth Date) (Date, bool) {
	var lim Date
	ok := false
	for _, t := range []struct {
		m optSpan
		b Date
	}{{s.maxStart, ageBirth}, {s.groupMax, bracketBirth}} {
		if !t.m.ok {
			continue
		}
		if d := t.b.AddSpan(t.m.span); !ok || d.Before(lim) {
			lim, ok = d, true
		}
	}
	return lim, ok
}

// past checks a dose range x against a maximum age whose limit date is lim.
// Maximum ages are exclusive: the check fails definitely when x.Lo ≥ lim,
// possibly when only x.Hi ≥ lim. It mirrors against for the inclusive
// minimums.
func past(x Range, lim Date) verdict {
	switch {
	case !x.Lo.Before(lim):
		return verdictDefinite
	case !x.Hi.Before(lim):
		return verdictPossible
	}
	return verdictOK
}

// maxAges checks a dose on range x at position pos against the maximum ages
// at birth end b (SAD §5.3 step 5, F05.10, EQ7): the start limit for
// position 1 (CheckMaxAgeStart) and maxAgeComplete for positions 1…length
// (CheckMaxAgeComplete). It returns the checks failed definitely and those
// failed possibly, each in catalog order. With no birth date nothing is
// checked (EQ19, A6). For an undated slot x is the range of its earliest
// chain dates (issue #15 In scope 4).
func (s seriesModel) maxAges(pos int, b birthEnd, x Range) (def, poss []Check) {
	if !b.known || pos < 1 || pos > s.length {
		return nil, nil
	}
	add := func(v verdict, c Check) {
		switch v {
		case verdictDefinite:
			def = append(def, c)
		case verdictPossible:
			poss = append(poss, c)
		}
	}
	if pos == 1 {
		if lim, ok := s.startLimit(b.date); ok {
			add(past(x, lim), CheckMaxAgeStart)
		}
	}
	if s.maxComplete.ok {
		add(past(x, b.date.AddSpan(s.maxComplete.span)), CheckMaxAgeComplete)
	}
	return def, poss
}

// bracket is a series' start-age bracket [min, max) of the age at dose 1
// (SAD §5.2, issue #23). ok is false when the series has no startAge: it
// matches every age (C8).
//
// For choosing, a bracket covers its reach [floor, max): floor is the max of
// the bracket before it in its group's order, absent for the first, whose
// reach starts at birth. Validate puts each max at or below the next min,
// so the reaches of a group tile every age below the last max, and a gap
// between two brackets belongs to the one above it (Q33; PR #27).
type bracket struct {
	ok    bool
	min   ruleset.Span
	max   optSpan // absent: open-ended (Q25)
	floor optSpan // matching lower bound: the previous bracket's max in the group's order; absent for the first
}

// mayContain reports whether the bracket's reach possibly contains the age
// at a dose on range d, for a birth date in birth (today-capped): when floor
// is set, d.Hi ≥ birth.Lo + floor, and when max is set, d.Lo < birth.Hi +
// max (SAD §5.3 step 3, issue #23 In scope 4, Q33). Each test is monotone
// in d, so a wider range only passes more of them.
func (br bracket) mayContain(d, birth Range) bool {
	if !br.ok {
		return true
	}
	return (!br.floor.ok || !d.Hi.Before(birth.Lo.AddSpan(br.floor.span))) && (!br.max.ok || d.Lo.Before(birth.Hi.AddSpan(br.max.span)))
}

// openAt reports whether a person born on b can still start the series
// today: no bracket or no max, or b + max after today (EQ10).
func (br bracket) openAt(b, today Date) bool {
	return !br.ok || !br.max.ok || b.AddSpan(br.max.span).After(today)
}

// before reports whether bracket a comes before bracket b in a validated
// group: a has a max that is at most b's min.
func (br bracket) before(b bracket) bool {
	return br.max.ok && ruleset.SpanAtMost(br.max.span, b.min)
}

type planModel struct {
	id    string
	doses []doseRule
}

type optSpan struct {
	span ruleset.Span
	ok   bool
}

func optional(s *ruleset.Span) optSpan {
	if s == nil {
		return optSpan{}
	}
	return optSpan{span: *s, ok: true}
}

type doseRule struct {
	minAge, minInterval, minFromFirst, buffer optSpan
	// tol is the rule's tolerance in days (weeks × 7; 0 without one): its
	// minimum thresholds are (anchor + span) − tol when a given dose is
	// validated (check, the step-5 chain), never for a next-dose date or
	// limit (F05.10, EQ27; issue #29 In scope 6). Validate allows only days
	// and weeks (Q80).
	tol int
	// minAgeImplied: minAge is absent or implied by dose 1's minimum age and
	// the intervals (ruleset.MinAgeImplied), so it needs no birth date.
	minAgeImplied bool
	from          ruleset.Anchor
	offset        ruleset.Span
	// birthGap is offset_k − offset_{k−1} when both milestones count from
	// birth in the same unit family; without a birth date the due date is
	// dose k−1 + birthGap (EQ19).
	birthGap optSpan
}

// New validates a snapshot and prepares an Engine for it. A snapshot that
// ruleset.Validate rejects gives a *ruleset.RejectedError. Every valid
// snapshot is accepted: since S4c a disease with no series in effect is
// assessed ⚪ NO_SERIES_IN_EFFECT (issue #29, Q81).
func New(s *ruleset.Snapshot) (*Engine, error) {
	if s == nil {
		return nil, errors.New("engine: nil rule set snapshot")
	}
	if rejects := ruleset.Rejects(ruleset.Validate(s)); len(rejects) > 0 {
		return nil, &ruleset.RejectedError{Problems: rejects}
	}
	return build(s)
}

// build prepares an Engine for a snapshot that New has validated.
func build(s *ruleset.Snapshot) (*Engine, error) {
	e := &Engine{version: s.Version, known: make(map[string]bool, len(s.Diseases)), products: make(map[string]bool, len(s.Products))}
	for _, p := range s.Products {
		e.products[p.ID] = true
	}
	for _, r := range s.Rules {
		if r.Kind == ruleset.RuleBooster {
			if e.boosters == nil {
				e.boosters = map[string]bool{}
			}
			e.boosters[r.Disease] = true
		}
	}
	for _, dz := range s.Diseases {
		tl, err := compileTimeline(s, dz.ID)
		if err != nil {
			return nil, err
		}
		e.known[dz.ID] = true
		e.diseases = append(e.diseases, tl)
	}
	return e, nil
}

// compileDisease prepares the series of one disease and its candidate
// tiers (SAD §5.3 step 3), from the series of the snapshot for which
// inEffect (an index into s.Series) holds: those of one validity segment
// (compileTimeline).
func compileDisease(s *ruleset.Snapshot, disease string, inEffect func(int) bool) diseaseModel {
	retired := map[string]bool{}
	for _, p := range s.Products {
		retired[p.ID] = p.Retired
	}
	m := diseaseModel{id: disease, tier: map[string][]int{}, fallsThrough: map[string]bool{}, listing: map[string]bool{}, live: map[string]bool{}}
	if i := slices.IndexFunc(s.Diseases, func(d ruleset.Disease) bool { return d.ID == disease }); i >= 0 {
		sc := s.Diseases[i].Scheduling
		m.infoOnly = sc != nil && *sc == ruleset.InfoOnly
		m.pregnancyInfoOnly = sc != nil && *sc == ruleset.PregnancyInfoOnly
		m.pregnancyConsider = s.Diseases[i].PregnancyConsider
	}
	for _, p := range s.Products {
		lists := slices.Contains(p.Diseases, disease)
		if lists {
			m.listing[p.ID] = true
		}
		if p.Live {
			m.live[p.ID] = true
			m.hasLive = m.hasLive || lists
		}
	}
	own := map[string][]int{} // product → its series for the disease
	var generic []int
	group := map[string]int{} // product ("" generic) → index into m.groups
	for j, sr := range s.Series {
		if sr.Disease != disease || !inEffect(j) {
			continue
		}
		sm := compileSeries(sr)
		sm.retired = retired[sm.product]
		i := len(m.series)
		m.series = append(m.series, sm)
		m.all = append(m.all, i)
		if sm.product == "" {
			generic = append(generic, i)
		} else {
			own[sm.product] = append(own[sm.product], i)
		}
		if !sm.retired {
			m.noDose = append(m.noDose, i)
		}
		g, ok := group[sm.product]
		if !ok {
			g = len(m.groups)
			group[sm.product] = g
			m.groups = append(m.groups, groupModel{})
		}
		m.groups[g].series = append(m.groups[g].series, i)
		m.groupOf = append(m.groupOf, g)
	}
	for _, g := range m.groups {
		slices.SortStableFunc(g.series, func(a, b int) int {
			switch sa, sb := m.series[a].start, m.series[b].start; {
			case sa.before(sb):
				return -1
			case sb.before(sa):
				return 1
			}
			return 0
		})
		for j := 1; j < len(g.series); j++ {
			m.series[g.series[j]].start.floor = m.series[g.series[j-1]].start.max
		}
		// The group's brackets end at its last bracket's max: a maximum age
		// to start for dose 1 of each of its series (A5, Q55). A non-last
		// bracket's max is no limit: a dose 1 past it is in the reach of the
		// bracket above, so dose 1's limits read the brackets above
		// (limitsAt, issue #46). Retirement is per product, so the group is whole.
		if last := m.series[g.series[len(g.series)-1]].start; last.ok && last.max.ok {
			for _, i := range g.series {
				m.series[i].groupMax = last.max
			}
		}
		copies := make([]seriesModel, len(g.series))
		for j, i := range g.series {
			copies[j] = m.series[i]
		}
		for j, i := range g.series {
			m.series[i].above = copies[j+1:]
		}
	}
	if len(m.noDose) == 0 {
		m.noDose = m.all
	}
	for _, p := range s.Products {
		if p.Retired || !slices.Contains(p.Diseases, disease) {
			continue
		}
		m.catalog = append(m.catalog, p.ID)
		switch {
		case len(own[p.ID]) > 0:
			m.tier[p.ID] = own[p.ID]
		case len(generic) > 0:
			m.tier[p.ID] = generic
			m.genericProducts = append(m.genericProducts, p.ID)
		default:
			m.tier[p.ID] = m.all
			m.fallsThrough[p.ID] = true
		}
	}
	return m
}

func compileSeries(sr ruleset.Series) seriesModel {
	m := seriesModel{id: sr.ID, length: len(sr.Plans[0].Doses), maxStart: optional(sr.MaxAgeStart), maxComplete: optional(sr.MaxAgeComplete),
		catchUp: optional(sr.CatchUpAfterAge), childhood: sr.Stage == ruleset.Childhood}
	if sr.Product != nil {
		m.product = *sr.Product
	}
	if sa := sr.StartAge; sa != nil {
		m.start = bracket{ok: true, min: sa.Min, max: optional(sa.Max)}
	}
	for _, p := range sr.Plans {
		pm := planModel{id: p.ID}
		for k, r := range p.Doses {
			d := doseRule{
				minAge:        optional(r.MinAge),
				minInterval:   optional(r.MinInterval),
				minFromFirst:  optional(r.MinIntervalFromFirst),
				buffer:        optional(r.Buffer),
				tol:           toleranceDays(r.Tolerance),
				minAgeImplied: ruleset.MinAgeImplied(p, k+1),
				from:          r.Recommended.From,
				offset:        r.Recommended.Offset,
			}
			if k > 0 && r.Recommended.From == ruleset.FromBirth && p.Doses[k-1].Recommended.From == ruleset.FromBirth {
				d.birthGap = spanGap(p.Doses[k-1].Recommended.Offset, r.Recommended.Offset)
			}
			pm.doses = append(pm.doses, d)
		}
		m.plans = append(m.plans, pm)
	}
	return m
}

// toleranceDays returns a tolerance in days: n for P<n>D, 7n for P<n>W, 0
// when absent. ruleset.Validate rejects any other unit (TOLERANCE_UNIT).
func toleranceDays(s *ruleset.Span) int {
	switch {
	case s == nil:
		return 0
	case s.Unit == ruleset.Weeks:
		return 7 * s.N
	}
	return s.N
}

// spanGap returns b − a when both spans are in the same unit family (months
// and years, or days and weeks).
func spanGap(a, b ruleset.Span) optSpan {
	months := func(s ruleset.Span) (int, bool) {
		switch s.Unit {
		case ruleset.Months:
			return s.N, true
		case ruleset.Years:
			return 12 * s.N, true
		}
		return 0, false
	}
	days := func(s ruleset.Span) (int, bool) {
		switch s.Unit {
		case ruleset.Days:
			return s.N, true
		case ruleset.Weeks:
			return 7 * s.N, true
		}
		return 0, false
	}
	if ma, ok := months(a); ok {
		if mb, ok := months(b); ok {
			return optSpan{span: ruleset.Span{N: mb - ma, Unit: ruleset.Months}, ok: true}
		}
	}
	if da, ok := days(a); ok {
		if db, ok := days(b); ok {
			return optSpan{span: ruleset.Span{N: db - da, Unit: ruleset.Days}, ok: true}
		}
	}
	return optSpan{}
}

// givenDose is a dose record as one disease sees it.
type givenDose struct {
	id        string
	date      Range // today-capped; zero when not dated
	dated     bool  // precision day, month or year; false for level 4
	imprecise bool  // precision other than day
	number    int   // the user-entered dose number for this disease, 0 if none
	// problems are the codes of the record's record-scoped problems, in
	// path order (step 1).
	problems []ReasonCode
	product  string // the catalog product ID, "" for none or free text
	free     bool   // an off-catalog product (freeProduct)
}

// birthRange is the birth date as the engine uses it (EQ17): its period
// capped at today, or no birth date.
type birthRange struct {
	r         Range
	known     bool
	precision Precision
}

// Evaluate assesses every disease of the rule set for one profile, in the
// rule set's disease order. It is pure: no clock reads, no I/O, and it never
// coerces input values, except that a historyStatusAt, a declaration
// createdAt or a pregnancy setAt after today is read as today (issue #62).
// Stored data that no longer fits the snapshot is ignored, never an input
// error: a declaration Engine.applies does not read, and a suspension ID the
// snapshot does not have.
//
// It returns an *InputError holding the ScopeInput problems of Validate when
// there are any. A ScopeRecord problem (a dose date that is unparseable, out
// of range, after today or before birth, a level-4 dose with a value, or a
// product the rule set does not have) makes every disease of that record ⚪
// with a reason of the same code instead (A9, EQ27, issue #14 Q35).
func (e *Engine) Evaluate(in Input) (Output, error) {
	birth, byDisease, err := e.prepare(in)
	if err != nil {
		return Output{}, err
	}
	out := Output{RuleSetVersion: e.version, Today: in.Today, Assessments: make([]Assessment, 0, len(e.diseases))}
	pc := e.profileOf(in, birth)
	for i := range e.diseases {
		tl := &e.diseases[i]
		a, _ := tl.at(in.Today).assess(birth, in.Today, byDisease[tl.id], pc, &laterCfg{tl: tl})
		out.Assessments = append(out.Assessments, a)
		// Step 11, in rule-set disease order (issue #16 In scope 9).
		if pending(a) {
			out.HistoryIncompletePending = append(out.HistoryIncompletePending, tl.id)
		}
	}
	return out, nil
}

// prepare validates an input and converts it to the birth range and the
// dose records of each disease, as Evaluate uses them.
func (e *Engine) prepare(in Input) (birthRange, map[string][]givenDose, error) {
	v := e.validate(in)
	var fatal []Problem
	for _, p := range v.problems {
		if p.Scope == ScopeInput {
			fatal = append(fatal, p)
		}
	}
	if len(fatal) > 0 {
		return birthRange{}, nil, &InputError{Problems: fatal}
	}
	birth := birthRange{precision: in.Profile.Birth.Precision}
	period, dated, err := in.Profile.Birth.Period()
	if err != nil {
		return birthRange{}, nil, fmt.Errorf("engine: birth date passed validation but has no period: %w", err)
	}
	if dated {
		birth.r, birth.known = period.CapAt(in.Today), true
	}
	byDisease := make(map[string][]givenDose, len(e.diseases))
	for i, r := range in.Doses {
		g := givenDose{id: r.ID, imprecise: r.Date.Precision != Day, free: r.FreeProduct != nil}
		if r.Product != nil {
			g.product = *r.Product
		}
		if codes, ok := v.records[i]; ok {
			for _, c := range codes {
				g.problems = append(g.problems, ReasonCode(c))
			}
		} else {
			period, dated, err := r.Date.Period()
			if err != nil {
				return birthRange{}, nil, fmt.Errorf("engine: dose date passed validation but has no period: %w", err)
			}
			if dated {
				g.date, g.dated = period.CapAt(in.Today), true
			}
		}
		for _, dz := range r.Diseases {
			gd := g
			gd.number = int(r.DoseNumbers[dz])
			byDisease[dz] = append(byDisease[dz], gd)
		}
	}
	return birth, byDisease, nil
}

// assess runs SAD §5.3 for one disease on dz, the model of the segment that
// contains today, with the profile context pc. It also returns the result
// of steps 4–9 the assessment is built from (zero when step 1 or 2 stops,
// or for an information-only disease). later runs the later runs
// (laterRuns) with the disease's timeline; nil runs none. The pregnancy
// notes decided before layers 1–4 (pregnancyNotes, issue #18 In scope 6)
// and layers 1–4 of step 10 run on every path (topLayers, issue #16 In
// scope 3), layer 3 reading the series that produced the result
// (influencing, issue #53), including A3's doubt series and the removed
// reading's set on agreement (issue #81, Q164, Q168) and the later
// segments' series the shown dates were checked against (issue #82), and
// the rules assessBase applied, a booster's later-segment rules (issue #82,
// Q166) and the extraDose rules the agreeing later runs applied at their
// boundary (issue #97, Q254) included, then the pregnancy
// block after layer 8 (afterLayerEight, issue #18 In scope 7; its month
// test reads the step-4 result's liveDue, issue #64 part 2), and last, on
// every path, the removal while pregnant of the live products that SAFEST_SERIES,
// AGE_AT_START_UNCERTAIN and ALTERNATIVE_PLANS name, with any repeat then
// dropped (noLiveCandidates, owner decision 2026-12-06, issue #64 part 1).
func (dz diseaseModel) assess(birth birthRange, today Date, doses []givenDose, pc profileContext, later *laterCfg) (Assessment, endResult) {
	a, res, applied := dz.assessBase(birth, today, doses, pc, later)
	a, applied = dz.pregnancyNotes(a, doses, pc, today, applied)
	return dz.noLiveCandidates(dz.afterLayerEight(dz.topLayers(a, pc, today, applied, dz.influencing(a, res)), doses, pc, res.liveDue), pc), res
}

// assessBase is assess before the pregnancy notes and layers 1–4: steps
// 1–9, step 4's comparison, and layers 5–7 of step 10. It also returns the
// IDs of the rules it applied, which layer 3 reads (issue #17 In scope 9):
// the extraDose rules that make a record certainly or possibly extra
// (extraDoses, issue #56), the sameProduct rules when SWITCHED_PRODUCT is
// emitted, and the booster rule of the final result (endResult.booster)
// with the booster rules of the later segments its dates were checked
// against and agreed with, and the extraDose rules step 2 applied at the B
// of every later run that agreed (endResult.laterRules, issue #82, Q166,
// Q184; issue #97, Q254). Step 4's ⚪ for disagreeing ends is step 4's
// result, not step 8's, so it carries no booster rule. pregnancyNotes adds
// the prePregnancy rules (issue #18 In scope 6).
func (dz diseaseModel) assessBase(birth birthRange, today Date, doses []givenDose, pc profileContext, later *laterCfg) (Assessment, endResult, []string) {
	a := Assessment{Disease: dz.id}

	// Step 1 (EQ20d): estimated when the birth date or a dose date of the
	// disease is not day-precise; step 2 adds implied doses and step 6
	// PRODUCT_NOT_IN_CATALOG.
	a.Estimated = birth.precision != Day || slices.ContainsFunc(doses, func(g givenDose) bool { return g.imprecise })

	// Step 1: a dose record whose date is unparseable, out of range, after
	// today or before birth, a level-4 dose with a value, or a record with a
	// product the rule set does not have, makes the disease ⚪ (A9, EQ27,
	// Q35). Steps 2–9 are skipped. The ⚪ is a data ⚪ (step 10 layer 7)
	// with the record reasons, sorted by record ID and then in path order.
	// Layers 1–4 win over it in assess, and layer 5 here (stepOneTwo), each
	// keeping these reasons as masked reasons (SAD §5.3 steps 1 and 10,
	// issue #16 In scope 3 and 8, issue #18 In scope 5).
	var bad []givenDose
	for _, g := range doses {
		if len(g.problems) > 0 {
			bad = append(bad, g)
		}
	}
	if len(bad) > 0 {
		slices.SortFunc(bad, func(x, y givenDose) int { return strings.Compare(x.id, y.id) })
		a.Bucket = BucketUnknown
		for _, g := range bad {
			for _, c := range g.problems {
				a.Reasons = append(a.Reasons, Reason{Code: c, Params: ReasonParams{Dose: g.id}})
			}
		}
		return dz.stepOneTwo(a, birth, today, doses), endResult{}, nil
	}

	// Step 2, allowed additional doses (issue #17 In scope 5): an extra dose
	// passed step 1's record checks and set estimated above, and stays a
	// dose record for layers 6 and 7 (all). From here on it is removed, so
	// it never feeds positions, implied doses, candidates, SWITCHED_PRODUCT
	// or a booster's last dose, and its dose number is ignored.
	all := doses
	doses, possible, applied := dz.extraDoses(birth, today, today, doses)
	if len(possible) == 0 {
		return dz.walk(a, birth, today, all, doses, doses, pc, later, applied)
	}
	return dz.twoReadings(a, birth, today, all, doses, possible, pc, later, applied)
}

// twoReadings evaluates doses, which hold the possibly extra records
// possible (extraDoses), in two readings (SAD §5.3 step 2; issue #56, owner
// decision Q132 (a)): C counts every possibly extra record and R removes
// every one, as step 2 removes a certainly extra record. That is two runs
// whatever the number of such records, not one per subset. Each reading
// runs steps 2–9, step 4 and layers 5–7 on its own (walk); in R a removed
// record stays a dose record for layers 6 and 7 and step 8 (all). In
// neither reading does a possibly extra record count for SWITCHED_PRODUCT.
//
// When the readings agree (agree) the result is C's, with its seriesUsed
// and ordinary checks (SAD §5.3 step 2 "Readings agree", spec F05.12 for
// boosters). Layer 3 also reads the series it would read for R's own result,
// when C has a seriesUsed (issue #81, Q164, Q181).
// The rules need no union (Q180): one booster rule is in effect per
// segment and equal keys mean both readings carried it or neither did.
// Both judge SWITCHED_PRODUCT on the same records and share step 2's
// extraDose rules, today's and those at each later B, since a later run
// judges every record (all) there; readings that show the same next dose
// ran every boundary up to the same overdue date (issue #97, Q257). Layers
// 6 and 7 already ran with each reading's own earliestDue, so equal
// buckets mean neither masked a definite result.
// A C that stops at step 2 agrees only with an R that also has no next dose.
//
// When the keys, buckets, blocks or next doses differ, C's assessment
// becomes a data ⚪ (layer 7) with no block, next dose or products, and
// layer 3 reads C's set only (Q181). In either branch, R's NOT_ENTERED
// joins C's reasons if absent, so step 11 keeps the disease pending when
// either reading lists it (issue #81, Q179). On disagreement the reasons
// are masked, with one DOSE_POSSIBLY_EXTRA{dose} per possibly extra record,
// by record ID, after them. Each reading makes its own later runs, so both
// report to later's test hook (onClean, issue #83).
func (dz diseaseModel) twoReadings(a Assessment, birth birthRange, today Date, all, doses, possible []givenDose, pc profileContext, later *laterCfg, applied []string) (Assessment, endResult, []string) {
	removed := slices.DeleteFunc(slices.Clone(doses), func(g givenDose) bool {
		return slices.ContainsFunc(possible, func(p givenDose) bool { return p.id == g.id })
	})
	// Clip applied so that neither reading's appends reach the other's.
	applied = slices.Clip(applied)
	aC, resC, apC := dz.walk(a, birth, today, all, doses, removed, pc, later, applied)
	aR, resR, _ := dz.walk(a, birth, today, all, removed, removed, pc, later, applied)
	// Step 11 reads both readings (issue #81, Q164, Q179): R's NOT_ENTERED
	// joins C's reasons when C lacks it, in either branch, after C's reasons
	// and before any DOSE_POSSIBLY_EXTRA, where C's own layer-6 code would be.
	if i := slices.IndexFunc(aR.Reasons, func(r Reason) bool { return r.Code == ReasonNotEntered }); i >= 0 && !hasReason(aC.Reasons, ReasonNotEntered) {
		aC.Reasons = append(slices.Clip(aC.Reasons), aR.Reasons[i])
	}
	if agree(aC, resC, aR, resR) {
		resC.removedReading = dz.influencing(aR, resR)
		return aC, resC, apC
	}
	aC.Bucket, aC.Block, aC.NextDose, aC.Products = BucketUnknown, "", nil, nil
	ids := make([]string, 0, len(possible))
	for _, g := range possible {
		ids = append(ids, g.id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		aC.Reasons = append(aC.Reasons, Reason{Code: ReasonDosePossiblyExtra, Params: ReasonParams{Dose: id}})
	}
	return aC, resC, apC
}

// agree reports whether twoReadings shows C's result: the readings' keys
// are equal (readingKeyOf), and so are their buckets, blocks and next
// doses, dates and presence included (owner decision 2026-12-07). Equal
// buckets mean a ⚪ R never agrees with a definite C: a ⚪ R keeps another
// ending open even when its key matches, say a possibly invalid last dose
// with COMPLETE (P1: a less precise date must not turn R's ⚪ into C's
// verdict). Nor does a ⚪ C agree with a definite R: C's reasons, say
// DOSE_INVALID on the record, may not hold if the record is extra. Equal
// dates keep C from showing an earliest date the rule rejects when the
// record is extra, say one a firstDose anchor moved earlier (P1).
func agree(aC Assessment, resC endResult, aR Assessment, resR endResult) bool {
	return readingKeyOf(aC, resC) == readingKeyOf(aR, resR) &&
		aC.Bucket == aR.Bucket && aC.Block == aR.Block && sameNextDose(aC.NextDose, aR.NextDose)
}

// sameNextDose reports whether x and y are both absent, or both present
// with the same number and dates.
func sameNextDose(x, y *NextDose) bool {
	if x == nil || y == nil {
		return x == y
	}
	return *x == *y
}

// readingKey is what twoReadings compares between its two readings (issue
// #56, Q132 (a)): outOfAge, or completeness and the next dose number.
type readingKey struct {
	out, complete bool
	number        int
}

// readingKeyOf returns the key of a reading's assessment a and step-4
// result res: out when a is outOfAge (layer 5, step 4 or a step-1 or
// step-2 stop); otherwise complete, and the number: k of the step-4 result
// when not complete (masked included), the booster's n + 1 when step 8
// extended a complete series, none for a complete series with no booster.
// A reading that stops before step 4 has a zero res: not complete, 0. Two
// outOfAge readings have equal keys, as do two complete readings with no
// booster: neither shows a next dose number. Equal keys alone do not make
// the readings agree (agree).
func readingKeyOf(a Assessment, res endResult) readingKey {
	if a.Block == BlockOutOfAge {
		return readingKey{out: true}
	}
	k := readingKey{complete: res.complete}
	if !res.complete || res.booster != "" {
		k.number = res.k
	}
	return k
}

// walk is assessBase from step 2's positions on, for one reading: doses
// are the records it counts, switchable those that may name a known
// product for SWITCHED_PRODUCT, and all every dose record that passed step
// 1, for layers 6 and 7 and step 8's dated test. a holds step 1's
// estimated; applied the extraDose rules of step 2, to which walk appends
// the sameProduct and booster rules it applies and the rules of the later
// runs that agreed (endResult.laterRules: their booster and extraDose
// rules; issue #82, Q166, Q184; issue #97, Q254).
func (dz diseaseModel) walk(a Assessment, birth birthRange, today Date, all, doses, switchable []givenDose, pc profileContext, later *laterCfg, applied []string) (Assessment, endResult, []string) {
	// Step 2: positions. The blocking outcomes do not depend on the series,
	// so they are reported once; a step-2 ⚪ skips steps 3–9, like a step-1
	// ⚪.
	arr := arrange(doses)
	if arr.blocked() {
		a.Bucket, a.Reasons = BucketUnknown, arr.reasons
		return dz.stepOneTwo(a, birth, today, doses), endResult{}, applied
	}
	// Layer 1: an information-only disease has no series by design, so it
	// stops here, before step 3's NO_SERIES_IN_EFFECT, and never walks;
	// topLayers gives it its block (issue #16 In scope 4). A
	// pregnancyInfoOnly disease stops here too, pregnant or not, so it never
	// gets NO_SERIES_IN_EFFECT or seriesUsed; topLayers gives it infoOnly or
	// inPregnancy (issue #18 In scope 5). Its dose records are kept in the
	// history (F04.1).
	if dz.recordOnly() {
		return a, endResult{}, applied
	}
	// Step 3, effective dating: with no series in effect today the disease
	// has no rule to judge the history against, even a history complete
	// under a series that has ended (EQ26, issue #29 Q82). It is never
	// dropped: ⚪ NO_SERIES_IN_EFFECT is the only reason of the walk,
	// decided before the no-birth-date stop below, with no candidates, so
	// no seriesUsed, products, next dose or IMPLIED_EARLIER_DOSES. Layers
	// 1–4 still win over it (topLayers).
	if len(dz.series) == 0 {
		a.Bucket, a.Reasons = BucketUnknown, []Reason{{Code: ReasonNoSeriesInEffect}}
		return a, endResult{}, applied
	}
	// With no dose and no birth date, step 7 stops with NO_BIRTH_DATE
	// whatever the series (EQ19), so no candidates are chosen.
	if len(doses) == 0 && !birth.known {
		a.Bucket, a.Reasons = BucketUnknown, []Reason{{Code: ReasonNoBirthDate}}
		return a, endResult{}, applied
	}

	// Step 3: the candidate series. Implied doses are unknown-product doses
	// (Q30); whether there are any is decided from the records alone, with
	// no series length. S3a's tiers give a union of product groups; start-age
	// brackets then choose within each group (Q39).
	var at func(birthEnd) endResult
	implied := len(doses) > 0 && len(arr.forLength(math.MaxInt).implied) > 0
	var free []string
	for _, g := range doses {
		if g.free {
			free = append(free, g.id)
		}
	}
	slices.Sort(free)
	if len(doses) > 0 {
		// Doses given: the brackets are chosen once, from the age at dose 1,
		// so both birth ends share the candidates.
		cands, uncertain := dz.byAgeAtDoseOne(arr, dz.candidates(doses, implied), birth, today)
		// IMPLIED_EARLIER_DOSES once, capped at the longest candidate after
		// the bracket choice (issue #23, Q48 (a)): for one series, the S2
		// output.
		longest := 0
		for _, c := range cands {
			longest = max(longest, dz.series[c].length)
		}
		if numbers := arr.forLength(longest).implied; len(numbers) > 0 {
			a.Estimated = true
			a.Reasons = append(a.Reasons, Reason{Code: ReasonImpliedEarlierDoses, Params: ReasonParams{Numbers: numbers}})
		}
		a.Reasons = append(a.Reasons, uncertain...)
		// SAFEST_SERIES: with doses given the candidates do not depend on
		// the birth end, so it is emitted once, before step 4; with no dose
		// given it is a bucket reason of each birth date (evaluate).
		if len(cands) > 1 {
			a.Reasons = append(a.Reasons, Reason{Code: ReasonSafestSeries, Params: ReasonParams{Candidates: dz.refs(cands)}})
		}
		// SWITCHED_PRODUCT once, right after SAFEST_SERIES, so a pre-step-4
		// reason that step 4 never sorts or merges and that never changes the
		// bucket. The rule can apply on a dose date or today (issue #61, Q152).
		if ids := dz.sameProductRules(birth, today, switchable); len(ids) > 0 && dz.switched(switchable) {
			a.Reasons = append(a.Reasons, Reason{Code: ReasonSwitchedProduct})
			applied = append(applied, ids...)
		}
		ev := dz.evaluate(arr, cands, today, free, false)
		ev.pregnant = pc.preg.state == statePregnant
		// Every implied dose counts as an unknown product (issue #15 In scope
		// 6, Q30), as in the candidate rule above: one numbered above every
		// candidate's length widens the candidates although
		// IMPLIED_EARLIER_DOSES does not list it.
		ev.unknownProduct = dz.anyUnknownProduct(doses, implied)
		// Step 8, periodic boosters, on today's run before the later runs
		// (issue #17 In scope 7): n counts the records left after step 2
		// and the implied doses, and the last dose is read at position n.
		at = dz.boosterAt(today, doses, arr.forLength(math.MaxInt), ev.at)
	} else {
		// No dose given: each birth date chooses its brackets from its own
		// age today (EQ10); a date with none left is outOfAge (Q24). Since
		// S4b the candidates already out of age are removed (A3).
		// While pregnant, A3 runs on the non-live candidates first (issue
		// #64 part 2, Q134 (a)).
		pregnant := pc.preg.state == statePregnant
		at = func(b birthEnd) endResult { return dz.noDoseResult(arr, b, today, today, pregnant) }
	}
	// Steps 7 and 8: each evaluated date's clean series next dose or
	// booster next dose is checked through its overdue date (laterRuns,
	// issues #36 and #61, Q155). runAt is also the history booster's
	// check of the later segments' runs (issue #82, Q187).
	var runAt func(Date) func(birthEnd) endResult
	if later != nil {
		c := *later
		c.noDose, c.pregnant = len(doses) == 0, pc.preg.state == statePregnant
		later = &c
		runAt = later.runner(arr, birth, today, all, doses, implied, free)
		todayRun := at
		at = func(b birthEnd) endResult { return later.laterRuns(dz, today, b, todayRun(b), runAt) }
	}
	// Step 10, layers 6 and 7 of the profile context, per evaluated date
	// after the later runs, so that step 4 compares ends that carry them
	// (historyLayers, issue #16 In scope 7). Step 8 then reads a series ⚪
	// from the history as an unknown last dose (boosterOverHistory, issue
	// #17 In scope 8).
	dated := slices.ContainsFunc(all, func(g givenDose) bool { return g.dated })
	at = dz.boosterOverHistory(pc, today, dated, later, runAt, dz.historyLayers(pc, len(all) > 0, at))

	// Step 4: steps 5–9 at each end of the birth-date range, or once. With
	// no dose given the range is also split where the start-age choice
	// changes, and both ends of every sub-range are evaluated (PR #27).
	// Every evaluated date also carries the whole range's ends, from which
	// the maximum ages of the next dose are computed, and the older end of
	// its sub-range (issue #28, Q65, Q73). With no dose given the range is
	// also split where segment B's choice changes, for each boundary B that
	// some evaluated date ran (splitAtB, issue #36).
	var res endResult
	switch {
	case !birth.known:
		res = at(birthEnd{})
	case birth.r.IsExact():
		res = at(birthEnd{date: birth.r.Lo, known: true})
	default:
		hint := HintFullBirthDate
		if birth.precision == Year {
			hint = HintBirthMonth
		}
		subs := []Range{birth.r}
		if len(doses) == 0 {
			subs = dz.noDoseSubRanges(birth.r, today)
		}
		points := map[Date]endResult{}
		for _, sub := range subs {
			for _, p := range slices.Compact([]Date{sub.Lo, sub.Hi}) {
				points[p] = at(birthEnd{date: p, known: true, old: birth.r.Lo, late: birth.r.Hi, start: sub.Lo})
			}
		}
		if len(doses) == 0 && later != nil {
			later.splitAtB(points, subs, birth.r, at)
		}
		dates := slices.SortedFunc(maps.Keys(points), Date.Compare)
		rs := make([]endResult, 0, len(dates))
		for _, p := range dates {
			r := points[p]
			if pc.preg.state == statePregnant {
				r.item = dz.itemOf(r) // step 4 while pregnant (issue #64 part 2 D8)
			}
			rs = append(rs, r)
		}
		res = compareResults(rs, hint, today, &dz)
		if pc.preg.state == statePregnant {
			for _, r := range rs {
				if r.item == itemLive && (res.liveDue.IsZero() || r.next.Due.Before(res.liveDue)) {
					res.liveDue = r.next.Due
				}
			}
		}
	}
	a.Reasons = append(a.Reasons, res.reasons...)
	a.Bucket, a.Block = res.bucket, res.block
	a.Estimated = a.Estimated || res.estimated
	// seriesUsed is the final result's candidates: the latest birth date's
	// when the results differ (Q40), none for an outOfAge with no dose given
	// (with doses given the doses fixed the candidates, Q74). While pregnant
	// the live candidates the next dose skipped are left out (used, issue
	// #64 part 2).
	if res.block != BlockOutOfAge || len(doses) > 0 {
		for _, c := range res.used() {
			a.SeriesUsed = append(a.SeriesUsed, dz.series[c].id)
		}
	}
	if res.bucket != BucketUnknown && res.hasNext {
		nd := res.next
		a.NextDose = &nd
		a.Products = res.products
	}
	if slices.ContainsFunc(a.Reasons, func(r Reason) bool { return r.Code == ReasonProductNotInCatalog }) {
		a.Estimated = true
	}
	if res.booster != "" {
		applied = append(applied, res.booster)
	}
	applied = append(applied, res.laterRules...)
	return a, res, applied
}

// stepOneTwo finishes the ⚪ a of a step-1 or step-2 stop, which lists only
// those steps' reasons. Layer 5 wins over it when the disease is certainly
// out of age with no walk (certainlyOutNoWalk): outOfAge, with OUT_OF_AGE
// after the masked reasons and no seriesUsed, since step 3 did not run
// (issue #16 In scope 8). An information-only disease (recordOnly) is left
// to topLayers (layer 1 or 4).
func (dz diseaseModel) stepOneTwo(a Assessment, birth birthRange, today Date, doses []givenDose) Assessment {
	if !dz.recordOnly() && dz.certainlyOutNoWalk(birth, today, doses) {
		a.Bucket, a.Block = "", BlockOutOfAge
		a.Reasons = append(a.Reasons, Reason{Code: ReasonOutOfAge})
	}
	return a
}
