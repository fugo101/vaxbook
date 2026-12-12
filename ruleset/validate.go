package ruleset

import (
	"slices"
	"strconv"
)

// Validate checks the engine-semantics invariants of a snapshot (SAD §5.2)
// and the integrity the engine relies on (IDs, references, enums, anchors).
// It returns every problem, in document order of their paths. A nil or
// empty result means the snapshot is accepted.
func Validate(s *Snapshot) []Problem {
	v := &validator{}
	if s.Version == "" {
		v.reject(Required, "/version", ProblemParams{})
	}
	if len(s.Diseases) == 0 {
		v.reject(Empty, "/diseases", ProblemParams{})
	}
	diseases := make(map[string]bool, len(s.Diseases))
	// infoOnly: the diseases whose scheduling is infoOnly or
	// pregnancyInfoOnly; for a repeated ID the first disease wins.
	infoOnly := make(map[string]bool, len(s.Diseases))
	for i, d := range s.Diseases {
		p := "/diseases/" + strconv.Itoa(i)
		if v.id(p+"/id", d.ID) {
			if diseases[d.ID] {
				v.reject(DuplicateID, p+"/id", ProblemParams{ID: d.ID})
			}
			diseases[d.ID] = true
		}
		if d.Name == "" {
			v.reject(Required, p+"/name", ProblemParams{})
		}
		// Absent means Scheduled (R5); a present value outside the enum,
		// the empty string included, is rejected (issues #16, #18).
		if sc := d.Scheduling; sc != nil && *sc != Scheduled && *sc != InfoOnly && *sc != PregnancyInfoOnly {
			v.reject(InvalidValue, p+"/scheduling", ProblemParams{Value: string(*sc)})
		}
		// An information-only disease stops before the walk (§5.3 step 10
		// layers 1 and 4), so a series or a rule of it can never apply
		// (issue #63, Q139 (a)). pregnancyConsider is rejected only on a
		// pregnancyInfoOnly disease, where layer 4 already gives
		// inPregnancy; on an infoOnly disease it still adds IN_PREGNANCY to
		// the infoOnly block (layer 1), so it is valid there (Q141). A
		// scheduling outside the enum counts as scheduled here: it has its
		// own Reject.
		info := informationOnly(d.Scheduling)
		if d.PregnancyConsider && d.Scheduling != nil && *d.Scheduling == PregnancyInfoOnly {
			v.reject(InvalidValue, p+"/pregnancyConsider", ProblemParams{})
		}
		if _, seen := infoOnly[d.ID]; !seen {
			infoOnly[d.ID] = info
		}
	}
	products, live := v.products(s.Products, diseases)
	retired := make(map[string]bool, len(s.Products))
	for _, pr := range s.Products {
		if _, seen := retired[pr.ID]; !seen {
			retired[pr.ID] = pr.Retired
		}
	}
	series := make(map[string]bool, len(s.Series))
	firstSeries := make(map[string]*Series, len(s.Series)) // series ID → its series, first one wins
	f := startAgeFindings(s.Series)
	for i, sr := range s.Series {
		p := "/series/" + strconv.Itoa(i)
		if f.required[i] {
			params := ProblemParams{Disease: sr.Disease}
			if sr.Product != nil {
				params.Product = *sr.Product
			}
			v.reject(StartAgeRequired, p, params)
		}
		if emptyWindow(sr.ValidFrom, sr.ValidTo) {
			v.reject(ValidityEmpty, p, ProblemParams{})
		}
		if id := f.aboveReach[i]; id != "" {
			v.reject(FirstDoseMinAgeAboveReach, p, ProblemParams{ID: id})
		}
		if v.id(p+"/id", sr.ID) {
			if series[sr.ID] {
				v.reject(DuplicateID, p+"/id", ProblemParams{ID: sr.ID})
			}
			series[sr.ID] = true
		}
		if _, ok := firstSeries[sr.ID]; !ok {
			firstSeries[sr.ID] = &s.Series[i]
		}
		switch {
		case sr.Disease == "":
			v.reject(Required, p+"/disease", ProblemParams{})
		case !diseases[sr.Disease]:
			v.reject(UnknownReference, p+"/disease", ProblemParams{Disease: sr.Disease})
		case infoOnly[sr.Disease]:
			v.reject(InvalidValue, p+"/disease", ProblemParams{})
		}
		if sr.Product != nil {
			pp := p + "/product"
			switch id := *sr.Product; {
			case !v.id(pp, id):
			case products[id] == nil:
				v.reject(UnknownReference, pp, ProblemParams{Product: id})
			case diseases[sr.Disease] && !products[id][sr.Disease]:
				v.reject(ProductDiseaseMismatch, pp, ProblemParams{Disease: sr.Disease, Product: id})
			}
		}
		switch sr.Stage {
		case Childhood, Adult:
		case "":
			v.reject(Required, p+"/stage", ProblemParams{})
		default:
			v.reject(InvalidValue, p+"/stage", ProblemParams{Value: string(sr.Stage)})
		}
		if sa := sr.StartAge; sa != nil {
			v.startAge(p+"/startAge", *sa, f.overlaps[i])
			if id := f.duePast[i]; id != "" {
				v.warn(DuePastBracketMax, p+"/startAge/max", ProblemParams{ID: id})
			}
		}
		v.maxAges(p, sr)
		v.catchUp(p, sr)
		v.date(p+"/validFrom", sr.ValidFrom)
		v.date(p+"/validTo", sr.ValidTo)
		v.plans(p, sr.Plans, f.warnings(sr, i))
	}
	v.rules(s.Rules, diseases, infoOnly, live, products, firstSeries, offerings{series: s.Series, retired: retired})
	return v.problems
}

// rules checks the disease-level rules (issue #17 In scope 2; the
// prePregnancy kind, issue #18 In scope 2). The common
// members come first, then the members of the rule's kind; members of
// another kind are not checked. A rule of an unknown kind gets only its
// common checks. A rule of an information-only disease (infoOnly) gets
// INVALID_VALUE on its disease and no overlap check (issue #63). A
// prePregnancy rule of a known disease that no live product lists (live)
// gets the PRE_PREGNANCY_NO_LIVE_PRODUCT Warn on its disease, a Warn
// because live flags are edited apart from rules (issue #63, s7-oos:4c).
func (v *validator) rules(rules []Rule, diseases, infoOnly, live map[string]bool, products map[string]map[string]bool, firstSeries map[string]*Series, o offerings) {
	ids := make(map[string]bool, len(rules))
	for i, r := range rules {
		p := "/rules/" + strconv.Itoa(i)
		if emptyWindow(r.ValidFrom, r.ValidTo) {
			v.reject(ValidityEmpty, p, ProblemParams{})
		}
		if v.id(p+"/id", r.ID) {
			if ids[r.ID] {
				v.reject(DuplicateID, p+"/id", ProblemParams{ID: r.ID})
			}
			ids[r.ID] = true
		}
		switch r.Kind {
		case RuleBooster, RuleExtraDose, RuleSameProduct, RulePrePregnancy:
		default:
			v.reject(InvalidValue, p+"/kind", ProblemParams{Value: string(r.Kind)})
		}
		switch {
		case r.Disease == "":
			v.reject(Required, p+"/disease", ProblemParams{})
		case !diseases[r.Disease]:
			v.reject(UnknownReference, p+"/disease", ProblemParams{Disease: r.Disease})
		case infoOnly[r.Disease]:
			v.reject(InvalidValue, p+"/disease", ProblemParams{})
		case (r.Kind == RuleBooster || r.Kind == RulePrePregnancy) && slices.ContainsFunc(rules[:i], func(e Rule) bool {
			return e.Kind == r.Kind && e.Disease == r.Disease && boundsOverlap(e.ValidFrom, e.ValidTo, r.ValidFrom, r.ValidTo)
		}):
			// At most one booster rule of a disease is in effect on any
			// day: step 8 follows "the rule's" onLastDoseUnknown (SAD §5.3).
			// The same holds for prePregnancy rules since issue #63: step
			// 10 emits PRE_PREGNANCY once per disease, as for boosters.
			// Rules of different kinds never clash.
			v.reject(DuplicateValue, p+"/disease", ProblemParams{Disease: r.Disease})
		}
		if r.Kind == RulePrePregnancy && diseases[r.Disease] && !live[r.Disease] {
			v.warn(PrePregnancyNoLiveProduct, p+"/disease", ProblemParams{Disease: r.Disease})
		}
		v.date(p+"/validFrom", r.ValidFrom)
		v.date(p+"/validTo", r.ValidTo)
		// Kept after #61 as an authoring hint (Q154): a successor that
		// changes booster dates can make an assessment unknown before
		// the bound. An empty window has its own Reject.
		switch r.Kind {
		case RuleBooster, RuleExtraDose, RuleSameProduct:
			if usableDate(r.ValidTo) != nil && !emptyWindow(r.ValidFrom, r.ValidTo) {
				v.warn(RuleValidityBounded, p+"/validTo", ProblemParams{})
			}
		}
		switch r.Kind {
		case RuleBooster:
			v.booster(p, r, firstSeries)
		case RuleExtraDose:
			v.extraDose(p, r, diseases, products, o, diseases[r.Disease] && !infoOnly[r.Disease])
		case RulePrePregnancy:
			v.requiredSpan(p+"/leadTime", r.LeadTime)
		}
	}
}

// booster checks the members of a booster rule (issue #17 In scope 2).
//
// Since issue #63 the rule's validity window must lie within the window of
// the series its afterSeries names (AFTER_SERIES_NOT_IN_EFFECT, Q137): on
// a day that series is not in effect, step 8 never applies the rule (SAD
// §5.3), so a series re-issued under a new ID would silently turn an
// overdue booster into ✅. The check is skipped when afterSeries has
// another problem or either window is empty (each has its own Reject).
func (v *validator) booster(p string, r Rule, firstSeries map[string]*Series) {
	sr, ok := firstSeries[r.AfterSeries]
	switch {
	case r.AfterSeries == "":
		v.reject(Required, p+"/afterSeries", ProblemParams{})
	case !ok || sr.Disease != r.Disease:
		v.reject(UnknownReference, p+"/afterSeries", ProblemParams{ID: r.AfterSeries})
	case !emptyWindow(r.ValidFrom, r.ValidTo) && !emptyWindow(sr.ValidFrom, sr.ValidTo) &&
		!within(r.ValidFrom, r.ValidTo, sr.ValidFrom, sr.ValidTo):
		v.reject(AfterSeriesNotInEffect, p+"/afterSeries", ProblemParams{ID: r.AfterSeries})
	}
	if r.Every == nil && r.SeasonWindow == nil {
		v.reject(Required, p+"/every", ProblemParams{})
	}
	// A zero every would make every dose date the last one again; JSON
	// "P0D" (any unit) decodes to a valid zero span, a Go-built Span{} is
	// REQUIRED as before (issue #63, from PR #49).
	if e, ok := v.maxAgeSpan(p+"/every", r.Every); ok && e.N == 0 {
		v.reject(InvalidValue, p+"/every", ProblemParams{Value: e.String()})
	}
	if sw := r.SeasonWindow; sw != nil {
		if r.Every != nil {
			v.reject(InvalidValue, p+"/seasonWindow", ProblemParams{})
		}
		// An empty window would leave the target window undefined.
		if sw.From.valid() && sw.From == sw.To {
			v.reject(ValidityEmpty, p+"/seasonWindow", ProblemParams{})
		}
		v.monthDay(p+"/seasonWindow/from", sw.From)
		v.monthDay(p+"/seasonWindow/to", sw.To)
	}
	v.requiredSpan(p+"/minInterval", r.MinInterval)
	v.optionalSpan(p+"/buffer", r.Buffer)
	if o := r.OnLastDoseUnknown; o != nil && *o != TreatAsDue && *o != LastDoseUnknown {
		v.reject(InvalidValue, p+"/onLastDoseUnknown", ProblemParams{Value: string(*o)})
	}
}

// extraDose checks the members of an extraDose rule (issue #17 In scope 2).
// Since issue #63 each known product must list the rule's disease, when
// that disease is known, as for a series' product. Since issue #85 (Q177)
// a product with no other problem, of a scheduled disease, gets the
// EXTRA_DOSE_PRODUCT_OFFERED_BEFORE_MAX_AGE Reject once per series that
// can offer it for a dose the rule could set aside (offeredEarly).
func (v *validator) extraDose(p string, r Rule, diseases map[string]bool, products map[string]map[string]bool, o offerings, scheduled bool) {
	// An unusable maxAgeAtDose (its own Reject below) reads as the zero
	// span, at or after which every dose is.
	maxAge, _ := usableMaxAge(r.MaxAgeAtDose)
	switch {
	case r.Products == nil:
		v.reject(Required, p+"/products", ProblemParams{})
	case len(r.Products) == 0:
		v.reject(Empty, p+"/products", ProblemParams{})
	}
	for j, id := range r.Products {
		pp := p + "/products/" + strconv.Itoa(j)
		switch {
		case id == "":
			v.reject(Required, pp, ProblemParams{})
		case products[id] == nil:
			v.reject(UnknownReference, pp, ProblemParams{Product: id})
		case diseases[r.Disease] && !products[id][r.Disease]:
			v.reject(ProductDiseaseMismatch, pp, ProblemParams{Disease: r.Disease, Product: id})
		case scheduled:
			for _, sid := range o.offeredEarly(r, id, maxAge) {
				v.reject(ExtraDoseProductOfferedBeforeMaxAge, pp, ProblemParams{ID: sid, Product: id})
			}
		}
	}
	v.requiredSpan(p+"/maxAgeAtDose", r.MaxAgeAtDose)
}

// startAge checks one start-age bracket: its spans, then START_AGE_EMPTY
// and the START_AGE_OVERLAP problems found by startAgeFindings. A bracket
// with an invalid span gets only the span problem, so no check reasons on a
// span the engine's date arithmetic could not handle.
func (v *validator) startAge(p string, sa StartAge, overlaps []string) {
	if !validBracket(&sa) {
		switch {
		case sa.Min == Span{}:
			v.reject(Required, p+"/min", ProblemParams{})
		case !sa.Min.valid():
			v.reject(InvalidValue, p+"/min", ProblemParams{Value: sa.Min.String()})
		}
		v.optionalSpan(p+"/max", sa.Max)
		return
	}
	if sa.Max != nil && !spanLess(sa.Min, *sa.Max) {
		v.reject(StartAgeEmpty, p, ProblemParams{})
	}
	for _, id := range overlaps {
		v.reject(StartAgeOverlap, p, ProblemParams{ID: id})
	}
}

// informationOnly reports whether a disease's scheduling is infoOnly or
// pregnancyInfoOnly: the engine never walks its series or applies its
// rules (§5.3 step 10 layers 1 and 4).
func informationOnly(sc *Scheduling) bool {
	return sc != nil && (*sc == InfoOnly || *sc == PregnancyInfoOnly)
}

// validBracket reports whether a start-age bracket is present with a
// non-zero valid min and, when present, a valid max.
func validBracket(sa *StartAge) bool {
	return sa != nil && sa.Min != Span{} && sa.Min.valid() && (sa.Max == nil || sa.Max.valid())
}

// startAgeFinding holds the cross-series start-age checks of a snapshot
// (EQ26, issue #23), by series index; Validate reports them in document
// order of their paths. Since S4c every check is between series of one
// product group whose validity windows overlap (windowsOverlap): series that
// are never in effect on the same day never compete for a dose. Intervals
// that overlap pairwise share a day, so the pairwise checks validate the
// group in effect on every day. aboveReach is the exception: it reads the
// lower brackets of a group in every window (issue #95, aboveReachOf).
type startAgeFinding struct {
	// required: the series has no startAge and another series of its
	// product group overlaps its window.
	required []bool
	// overlaps are the IDs of the earlier series of the same group whose
	// windows overlap this one's and whose brackets may overlap, in
	// rule-set order.
	overlaps [][]string
	// refs are, per series, the dose-1 minimum ages every plan of it is
	// compared with (FIRST_DOSE_MIN_AGE_DIFFERS), in order: plan 0 of every
	// earlier series of the group whose window overlaps, then its own plan
	// 0. A series with an absent or invalid plan-0 dose-1 minAge is left
	// out (a Reject is reported then). It is empty when no other series of
	// the group overlaps the window. Brackets do not matter: the
	// comparison never reads one, so an invalid one skips only that
	// series' own Warns (warnings).
	refs [][]minAgeRef
	// duePast is, per series, the ID of the first series of the group
	// (rule-set order) whose window overlaps, whose valid bracket lies
	// certainly above this series' bracket max and that has a usable
	// maxAgeStart or maxAgeComplete, when dose 1 of some plan of this
	// series may be due or overdue at or past its bracket max
	// (DUE_PAST_BRACKET_MAX, issue #63); else "".
	duePast []string
	// aboveReach is, per series, the ID of the lower bracket that the
	// FIRST_DOSE_MIN_AGE_ABOVE_REACH Reject names (issue #95,
	// aboveReachOf); else "".
	aboveReach []string
}

// minAgeRef is a dose-1 minimum age to compare with, and its series' ID.
type minAgeRef struct {
	span Span
	id   string
}

// startAgeFindings groups the series by product group: the series of one
// disease with the same product, or its generic series (issue #14). A
// present empty product forms its own group (it is REQUIRED anyway).
func startAgeFindings(series []Series) startAgeFinding {
	type key struct {
		disease, product string
		generic          bool
	}
	groups := map[key][]int{}
	keys := make([]key, len(series))
	for i, sr := range series {
		k := key{disease: sr.Disease, generic: sr.Product == nil}
		if sr.Product != nil {
			k.product = *sr.Product
		}
		keys[i] = k
		groups[k] = append(groups[k], i)
	}
	n := len(series)
	f := startAgeFinding{required: make([]bool, n), overlaps: make([][]string, n), refs: make([][]minAgeRef, n), duePast: make([]string, n), aboveReach: make([]string, n)}
	for i, sr := range series {
		f.aboveReach[i] = aboveReachOf(series, i, groups[keys[i]])
		var others []int // the other series of the group whose windows overlap i's
		for _, e := range groups[keys[i]] {
			if e != i && windowsOverlap(series[e], sr) {
				others = append(others, e)
			}
		}
		if len(others) == 0 {
			continue
		}
		f.required[i] = sr.StartAge == nil
		for _, e := range others {
			if e > i {
				break
			}
			if a, ok := firstMinAge(series[e]); ok {
				f.refs[i] = append(f.refs[i], minAgeRef{span: a, id: series[e].ID})
			}
		}
		if a, ok := firstMinAge(sr); ok {
			f.refs[i] = append(f.refs[i], minAgeRef{span: a, id: sr.ID})
		}
		if !validBracket(sr.StartAge) {
			continue
		}
		for _, e := range others {
			if e > i {
				break
			}
			if validBracket(series[e].StartAge) && mayOverlap(*series[e].StartAge, *sr.StartAge) {
				f.overlaps[i] = append(f.overlaps[i], series[e].ID)
			}
		}
		f.duePast[i] = duePastMax(series, sr, others)
	}
	return f
}

// duePastMax returns the ID for the DUE_PAST_BRACKET_MAX Warn of series sr
// (issue #63; kept after #46 as an authoring hint, Q147), or "". sr's
// bracket has a max and is not empty (an empty one has the START_AGE_EMPTY
// Reject, issue #85), a series among others (its group, windows overlapping)
// has a valid bracket certainly above that max and a usable maxAgeStart or
// maxAgeComplete, and for some plan dose 1's due or overdue date can lie at
// or past birth + max. The engine caps such a date at the bracket above's
// limit when that limit would reject it (SAD §5.3 step 7 "Brackets above",
// issue #46), so the lower bracket's rejected recommended date is never
// shown. Dose 1's due date is the later of birth + minAge and birth +
// offset (SAD §5.3 step 4), so both terms are tested (issue #85). Testing
// the overdue date, due + max(buffer, 7 days), covers the due date. Dose 1
// anchored elsewhere than birth, or with an invalid or zero offset, is
// skipped: it has its own Reject.
func duePastMax(series []Series, sr Series, others []int) string {
	if !validBracket(sr.StartAge) || sr.StartAge.Max == nil || !spanLess(sr.StartAge.Min, *sr.StartAge.Max) {
		return ""
	}
	bound := *sr.StartAge.Max
	limit := ""
	for _, e := range others {
		above := series[e]
		if !validBracket(above.StartAge) || !SpanAtMost(bound, above.StartAge.Min) {
			continue
		}
		_, start := usableMaxAge(above.MaxAgeStart)
		_, complete := usableMaxAge(above.MaxAgeComplete)
		if start || complete {
			limit = above.ID
			break
		}
	}
	if limit == "" {
		return ""
	}
	grace := Span{N: 7, Unit: Days}
	for _, pl := range sr.Plans {
		if len(pl.Doses) == 0 {
			continue
		}
		d := pl.Doses[0]
		if o := d.Recommended.Offset; d.Recommended.From != FromBirth || o == (Span{}) || !o.valid() {
			continue
		}
		terms := []Span{d.Recommended.Offset}
		if d.MinAge != nil && d.MinAge.valid() {
			terms = append(terms, *d.MinAge)
		}
		for _, t := range terms {
			if !certainlyBefore(t, grace, bound) ||
				d.Buffer != nil && d.Buffer.valid() && !certainlyBefore(t, *d.Buffer, bound) {
				return limit
			}
		}
	}
	return ""
}

// aboveReachOf returns the ID for the FIRST_DOSE_MIN_AGE_ABOVE_REACH Reject
// of series i (issue #95, Q239–Q242), or "". group holds the indexes of
// i's product group, every window. Each series counted has a valid bracket
// and a window that holds a day.
//
// A series e of the group is a lower bracket of u = series[i] when e's
// min may be below u's (not SpanAtMost(u.min, e.min)), in any window, as
// #85's check reads every window. It is a bracket below u when its max is
// certainly at or below u's min (the engine's bracket order). On a day on
// which brackets below u are in effect, u's reach starts at the max of
// the nearest one (SAD §5.3 step 3, Q33): a gap below u is u's. A dose 1
// at an age in u's reach is judged by u, so dose 1's minAge of every plan
// of u must be certainly at or before that day's reach start, or u could
// reject a dose 1 on a date shown under a bracket below it (P1).
//
// For each lower bracket e in rule-set order and each plan's valid dose-1
// minAge m, e is named when
//   - m is not certainly at or before u's min, or
//   - e is below u, e's window shares a day with u's, m is not certainly
//     at or before e's max, and no bracket g below u with m certainly at
//     or before g's max is in effect on every day the windows of e and u
//     share (within). On such a day u's reach starts at or after g's max.
//
// A tolerance only lowers the check of a given dose, so it is not read. An
// absent or invalid minAge has its own Reject.
func aboveReachOf(series []Series, i int, group []int) string {
	u := series[i]
	if !validBracket(u.StartAge) || emptyWindow(u.ValidFrom, u.ValidTo) {
		return ""
	}
	start := u.StartAge.Min
	type lowerBracket struct {
		Series
		below bool // its max is certainly at or before u's min
	}
	var lower []lowerBracket
	for _, j := range group {
		e := series[j]
		if j == i || !validBracket(e.StartAge) || emptyWindow(e.ValidFrom, e.ValidTo) || SpanAtMost(start, e.StartAge.Min) {
			continue
		}
		lower = append(lower, lowerBracket{Series: e, below: e.StartAge.Max != nil && SpanAtMost(*e.StartAge.Max, start)})
	}
	// covered reports whether a bracket g below u, with m certainly at or
	// before its max, is in effect on every day e's and u's windows share.
	covered := func(e lowerBracket, m Span) bool {
		from, to := later(e.ValidFrom, u.ValidFrom), earlier(e.ValidTo, u.ValidTo)
		return slices.ContainsFunc(lower, func(g lowerBracket) bool {
			return g.below && SpanAtMost(m, *g.StartAge.Max) && within(from, to, g.ValidFrom, g.ValidTo)
		})
	}
	for _, e := range lower {
		for _, pl := range u.Plans {
			if len(pl.Doses) == 0 || pl.Doses[0].MinAge == nil || !pl.Doses[0].MinAge.valid() {
				continue
			}
			m := *pl.Doses[0].MinAge
			if !SpanAtMost(m, start) ||
				e.below && windowsOverlap(e.Series, u) && !SpanAtMost(m, *e.StartAge.Max) && !covered(e, m) {
				return e.ID
			}
		}
	}
	return ""
}

// firstMinAge returns the dose-1 minimum age of plan 0 of a series, when it
// is present and valid.
func firstMinAge(sr Series) (Span, bool) {
	if len(sr.Plans) == 0 || len(sr.Plans[0].Doses) == 0 {
		return Span{}, false
	}
	if a := sr.Plans[0].Doses[0].MinAge; a != nil && a.valid() {
		return *a, true
	}
	return Span{}, false
}

// windowsOverlap reports whether two series' validity windows share a day
// (boundsOverlap).
func windowsOverlap(a, b Series) bool {
	return boundsOverlap(a.ValidFrom, a.ValidTo, b.ValidFrom, b.ValidTo)
}

// boundsOverlap reports whether two validity windows [aFrom, aTo) and
// [bFrom, bTo) share a day: aFrom < bTo and bFrom < aTo, an absent bound
// being unbounded. A zero or invalid bound counts as absent too: it has its
// own Reject, and an unbounded window only adds overlaps. An empty window
// shares no day with any window: it has its own VALIDITY_EMPTY (issue #63).
// Generalized from series windows to rule windows in S6.
func boundsOverlap(aFrom, aTo, bFrom, bTo *Date) bool {
	before := func(from, to *Date) bool {
		f, t := usableDate(from), usableDate(to)
		return f == nil || t == nil || f.compare(*t) < 0
	}
	return !emptyWindow(aFrom, aTo) && !emptyWindow(bFrom, bTo) && before(aFrom, bTo) && before(bFrom, aTo)
}

// emptyWindow reports whether a validity window [from, to) holds no day:
// both bounds are usable and from is not before to (VALIDITY_EMPTY).
func emptyWindow(from, to *Date) bool {
	f, t := usableDate(from), usableDate(to)
	return f != nil && t != nil && f.compare(*t) >= 0
}

// within reports whether the validity window [rFrom, rTo) holds no day
// outside [sFrom, sTo): an absent bound is unbounded, so an absent bound of
// the first window is outside a present one of the second. A zero or
// invalid bound counts as absent: it has its own Reject (issue #63).
func within(rFrom, rTo, sFrom, sTo *Date) bool {
	rf, rt, sf, st := usableDate(rFrom), usableDate(rTo), usableDate(sFrom), usableDate(sTo)
	if sf != nil && (rf == nil || rf.compare(*sf) < 0) {
		return false
	}
	return st == nil || rt != nil && rt.compare(*st) <= 0
}

// usableDate returns d when it is present and a valid date, else nil.
func usableDate(d *Date) *Date {
	if d == nil || !d.valid() {
		return nil
	}
	return d
}

// mayOverlap reports whether two brackets may share an age for some month
// length: they are disjoint only when one's max is at most the other's min
// for every month length. Two open-ended brackets always overlap.
func mayOverlap(a, b StartAge) bool {
	return (a.Max == nil || !SpanAtMost(*a.Max, b.Min)) && (b.Max == nil || !SpanAtMost(*b.Max, a.Min))
}

// firstDoseWarnings are the dose-1 Warns of one series (issue #23), checked
// per plan just before dose 1's own problems: they sit at dose 1's minAge,
// which is present and valid whenever they apply, so no other problem of
// that dose comes before them in document order.
type firstDoseWarnings struct {
	bracket *StartAge   // nil: no valid bracket, no FIRST_DOSE_MIN_AGE_ABOVE_START_AGE
	refs    []minAgeRef // empty: no FIRST_DOSE_MIN_AGE_DIFFERS
}

// warnings returns the dose-1 Warns that apply to series i. A series with
// an invalid bracket gets neither: only its span problem.
func (f startAgeFinding) warnings(sr Series, i int) firstDoseWarnings {
	if sr.StartAge != nil && !validBracket(sr.StartAge) {
		return firstDoseWarnings{}
	}
	return firstDoseWarnings{bracket: sr.StartAge, refs: f.refs[i]}
}

// dose1 emits the dose-1 Warns of plan pl at path p (dose 1's minAge).
func (v *validator) dose1(p string, pl Plan, w firstDoseWarnings) {
	if len(pl.Doses) == 0 {
		return
	}
	a := pl.Doses[0].MinAge
	if a == nil || !a.valid() {
		return
	}
	if w.bracket != nil && !SpanAtMost(*a, w.bracket.Min) {
		v.warn(FirstDoseMinAgeAboveStartAge, p, ProblemParams{})
	}
	for _, r := range w.refs {
		if !spanEqual(*a, r.span) {
			v.warn(FirstDoseMinAgeDiffers, p, ProblemParams{ID: r.id})
			break
		}
	}
}

// products checks the product catalog and returns the diseases each usable
// product ID lists, for a repeated ID the first product's, and the
// diseases some product with live: true lists, retired ones included, as
// the engine's hasLive reads them.
func (v *validator) products(products []Product, diseases map[string]bool) (listing map[string]map[string]bool, live map[string]bool) {
	out := make(map[string]map[string]bool, len(products))
	live = make(map[string]bool)
	for i, pr := range products {
		p := "/products/" + strconv.Itoa(i)
		listed := make(map[string]bool, len(pr.Diseases))
		if v.id(p+"/id", pr.ID) {
			if out[pr.ID] != nil {
				v.reject(DuplicateID, p+"/id", ProblemParams{ID: pr.ID})
			} else {
				out[pr.ID] = listed
			}
		}
		if pr.Name == "" {
			v.reject(Required, p+"/name", ProblemParams{})
		}
		if len(pr.Diseases) == 0 {
			v.reject(Empty, p+"/diseases", ProblemParams{})
		}
		for j, d := range pr.Diseases {
			dp := p + "/diseases/" + strconv.Itoa(j)
			switch {
			case d == "":
				v.reject(Required, dp, ProblemParams{})
			case !diseases[d]:
				v.reject(UnknownReference, dp, ProblemParams{Disease: d})
			case listed[d]:
				v.reject(DuplicateValue, dp, ProblemParams{Disease: d})
			}
			listed[d] = true
			if pr.Live {
				live[d] = true
			}
		}
	}
	return out, live
}

type validator struct {
	problems []Problem
}

func (v *validator) reject(code ProblemCode, path string, params ProblemParams) {
	v.problems = append(v.problems, Problem{Code: code, Severity: Reject, Path: path, Params: params})
}

func (v *validator) warn(code ProblemCode, path string, params ProblemParams) {
	v.problems = append(v.problems, Problem{Code: code, Severity: Warn, Path: path, Params: params})
}

// id reports a missing or malformed ID and returns whether it is usable.
func (v *validator) id(path, id string) bool {
	switch {
	case id == "":
		v.reject(Required, path, ProblemParams{})
		return false
	case !ValidID(id):
		v.reject(InvalidValue, path, ProblemParams{Value: id})
		return false
	}
	return true
}

// ValidID reports whether id matches the ID pattern of the contract,
// ^[a-z0-9]+(-[a-z0-9]+)*$.
func ValidID(id string) bool {
	if id == "" || id[0] == '-' || id[len(id)-1] == '-' {
		return false
	}
	for i := range len(id) {
		c := id[i]
		switch {
		case c >= 'a' && c <= 'z', c >= '0' && c <= '9':
		case c == '-' && id[i-1] != '-':
		default:
			return false
		}
	}
	return true
}

func (v *validator) plans(seriesPath string, plans []Plan, w firstDoseWarnings) {
	if len(plans) == 0 {
		v.reject(Empty, seriesPath+"/plans", ProblemParams{})
		return
	}
	ids := make(map[string]bool, len(plans))
	for j, pl := range plans {
		p := seriesPath + "/plans/" + strconv.Itoa(j)
		// EQ5: plan 0 sets the dose count of the series.
		if j > 0 && len(pl.Doses) != len(plans[0].Doses) {
			v.reject(PlanDoseCountMismatch, p, ProblemParams{})
		}
		if v.id(p+"/id", pl.ID) {
			if ids[pl.ID] {
				v.reject(DuplicateID, p+"/id", ProblemParams{ID: pl.ID})
			}
			ids[pl.ID] = true
		}
		if len(pl.Doses) == 0 {
			v.reject(Empty, p+"/doses", ProblemParams{})
		}
		v.dose1(p+"/doses/0/minAge", pl, w)
		for k, d := range pl.Doses {
			v.dose(p+"/doses/"+strconv.Itoa(k), k == 0, d)
		}
	}
}

func (v *validator) dose(p string, first bool, d DoseRule) {
	// A7: a minimum age or a minimum interval (to the previous dose or to
	// dose 1); dose 1 has no earlier dose, so only a minimum age counts for it.
	if d.MinAge == nil && (first || (d.MinInterval == nil && d.MinIntervalFromFirst == nil)) {
		v.reject(DoseRuleNoMinimum, p, ProblemParams{})
	}
	if first && d.MinInterval != nil {
		v.reject(FirstDoseHasInterval, p+"/minInterval", ProblemParams{})
	}
	if first && d.MinIntervalFromFirst != nil {
		v.reject(FirstDoseHasInterval, p+"/minIntervalFromFirst", ProblemParams{})
	}
	switch d.Recommended.From {
	case FromBirth:
	case FromFirstDose, FromPreviousDose:
		if first {
			v.reject(FirstDoseAnchorNotBirth, p+"/recommended/from", ProblemParams{})
		}
	case "":
		v.reject(Required, p+"/recommended/from", ProblemParams{})
	default:
		v.reject(InvalidValue, p+"/recommended/from", ProblemParams{Value: string(d.Recommended.From)})
	}
	// Decode enforces span syntax, but a Snapshot built in Go skips it, and
	// the engine's date arithmetic relies on a real unit and 0..MaxSpanN.
	v.optionalSpan(p+"/minAge", d.MinAge)
	v.optionalSpan(p+"/minInterval", d.MinInterval)
	v.optionalSpan(p+"/minIntervalFromFirst", d.MinIntervalFromFirst)
	switch o := d.Recommended.Offset; {
	case o == Span{}:
		v.reject(Required, p+"/recommended/offset", ProblemParams{})
	case !o.valid():
		v.reject(InvalidValue, p+"/recommended/offset", ProblemParams{Value: o.String()})
	}
	v.optionalSpan(p+"/buffer", d.Buffer)
	v.tolerance(p+"/tolerance", d)
}

// tolerance checks a dose rule's tolerance (issue #29, Q80, Q89): a zero
// Span (Go-built only; JSON "P0D" is a valid zero tolerance) or an invalid
// one is INVALID_VALUE, as for buffer, and a valid one in months or years
// is TOLERANCE_UNIT. A usable tolerance that is not certainly below a
// present, valid minAge, minInterval or minIntervalFromFirst of the same
// rule gets one TOLERANCE_NOT_BELOW_MINIMUM Warn: the check it lowers would
// accept two doses on one day.
func (v *validator) tolerance(path string, d DoseRule) {
	t := d.Tolerance
	switch {
	case t == nil:
		return
	case !t.valid():
		v.reject(InvalidValue, path, ProblemParams{Value: t.String()})
		return
	case t.Unit != Days && t.Unit != Weeks:
		v.reject(ToleranceUnit, path, ProblemParams{Value: t.String()})
		return
	}
	for _, m := range []*Span{d.MinAge, d.MinInterval, d.MinIntervalFromFirst} {
		if m != nil && m.valid() && !spanLess(*t, *m) {
			v.warn(ToleranceNotBelowMinimum, path, ProblemParams{})
			return
		}
	}
}

// catchUp checks a series' catchUpAfterAge (issue #29, Q89): a zero Span
// (Go-built only) is REQUIRED and an invalid one INVALID_VALUE, as for
// maxAgeComplete. A usable one that is not certainly before a usable
// maxAgeComplete gets the CATCH_UP_AFTER_MAX_AGE Warn: the series would be
// out of age before the catch-up age is reached.
func (v *validator) catchUp(p string, sr Series) {
	cu, ok := v.maxAgeSpan(p+"/catchUpAfterAge", sr.CatchUpAfterAge)
	if !ok {
		return
	}
	if complete, ok := usableMaxAge(sr.MaxAgeComplete); ok && !spanLess(cu, complete) {
		v.warn(CatchUpAfterMaxAge, p+"/catchUpAfterAge", ProblemParams{})
	}
}

// date reports a zero (Go-built only) or invalid validity bound.
func (v *validator) date(path string, d *Date) {
	switch {
	case d == nil:
	case *d == Date{}:
		v.reject(Required, path, ProblemParams{})
	case !d.valid():
		v.reject(InvalidValue, path, ProblemParams{Value: d.String()})
	}
}

// requiredSpan reports a missing or zero (Go-built only) span as REQUIRED
// and an invalid one as INVALID_VALUE, as maxAgeSpan does for a present
// one.
func (v *validator) requiredSpan(path string, s *Span) {
	if s == nil {
		v.reject(Required, path, ProblemParams{})
		return
	}
	v.maxAgeSpan(path, s)
}

// monthDay reports a zero (Go-built only) or invalid season window bound.
func (v *validator) monthDay(path string, md MonthDay) {
	switch {
	case md == MonthDay{}:
		v.reject(Required, path, ProblemParams{})
	case !md.valid():
		v.reject(InvalidValue, path, ProblemParams{Value: md.String()})
	}
}

// optionalSpan reports a present span that is not valid.
func (v *validator) optionalSpan(path string, s *Span) {
	if s != nil && !s.valid() {
		v.reject(InvalidValue, path, ProblemParams{Value: s.String()})
	}
}
