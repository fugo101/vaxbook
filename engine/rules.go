package engine

import (
	"slices"

	"github.com/fugo101/vaxbook/ruleset"
)

// The disease-level rules (SAD §5.2 Rule, §5.6 table C, issue #17).
// Each segment holds the booster and prePregnancy rules in effect on its
// first day, and every extraDose and sameProduct rule with its window so
// they can judge records on the dose date or today (issue #61, Q152).

// boosterRule is a booster rule as the engine uses it (SAD §5.3 step 8).
// Validate allows at most one in effect on any day per disease.
type boosterRule struct {
	id          string
	afterSeries string
	// every is the time from the last dose to the due date of an every-N
	// booster; season the yearly window of a seasonal one. Exactly one is
	// set.
	every       optSpan
	season      *ruleset.SeasonWindow
	minInterval ruleset.Span
	buffer      optSpan
	treatAsDue  bool // onLastDoseUnknown is treatAsDue
}

// extraRule is an extraDose rule (SAD §5.3 step 2).
type extraRule struct {
	id       string
	products map[string]bool
	maxAge   ruleset.Span // exclusive
	w        window
}

// datedRule is a sameProduct rule with its validity window.
type datedRule struct {
	id string
	w  window
}

// compileRules keeps dated rules for the whole disease (Q152) and the
// other rules in effect on this segment's first day. inEffect and windows
// are indexed by rule-set order.
func (dz *diseaseModel) compileRules(s *ruleset.Snapshot, inEffect func(int) bool, windows []window) {
	for j, r := range s.Rules {
		if r.Disease != dz.id {
			continue
		}
		switch r.Kind {
		case ruleset.RuleExtraDose:
			x := extraRule{id: r.ID, products: make(map[string]bool, len(r.Products)), w: windows[j]}
			for _, p := range r.Products {
				x.products[p] = true
			}
			if r.MaxAgeAtDose != nil {
				x.maxAge = *r.MaxAgeAtDose
			}
			dz.extra = append(dz.extra, x)
			continue
		case ruleset.RuleSameProduct:
			dz.sameProduct = append(dz.sameProduct, datedRule{id: r.ID, w: windows[j]})
			continue
		}
		if !inEffect(j) {
			continue
		}
		switch r.Kind {
		case ruleset.RuleBooster:
			b := &boosterRule{id: r.ID, afterSeries: r.AfterSeries, every: optional(r.Every), buffer: optional(r.Buffer),
				treatAsDue: r.OnLastDoseUnknown != nil && *r.OnLastDoseUnknown == ruleset.TreatAsDue}
			if r.MinInterval != nil {
				b.minInterval = *r.MinInterval
			}
			if r.SeasonWindow != nil {
				sw := *r.SeasonWindow
				b.season = &sw
			}
			dz.booster = b
		case ruleset.RulePrePregnancy:
			dz.prePregnancy = append(dz.prePregnancy, r.ID)
		}
	}
	dz.extra, dz.sameProduct, dz.prePregnancy = slices.Clip(dz.extra), slices.Clip(dz.sameProduct), slices.Clip(dz.prePregnancy)
}

// extraDoses classifies doses on the dose date or the evaluation date at
// (SAD §5.3 step 2, issues #56 and #61, Q132 (a), Q152). today is the facts
// date and the latest possible day of an undated record. A rule judges a
// record it lists, or any record of unknown product for the disease, when
// its window holds at or may hold the dose date (judges). This lets a rule
// set aside a dose given in its window after the rule ends and keeps
// unknown products at least as safe as known ones (P1).
//
//   - Certainly extra if one judging rule lists its product, the birth
//     date is known, the record's whole date range is judged, and R.Hi is
//     before the earliest birth date + maxAgeAtDose. It is dropped from kept.
//   - Possibly extra if no rule makes it certain and one judging rule
//     finds an unknown birth or dose date, or a judged day before the
//     latest (today-capped) birth date + maxAgeAtDose. This includes a
//     range only partly in the rule's window. The record is kept and also
//     listed in possible so the caller evaluates it counted and removed.
//   - Certainly not extra otherwise. It is kept and counted as usual.
//
// kept and possible keep the order of doses. applied are the IDs of the
// extraDose rules that make at least one record certainly or possibly
// extra, in rule-set order: in both cases the result rests on the rule (it
// removes the record, or decides the ⚪ or the missing SWITCHED_PRODUCT),
// and a record that several rules list marks each of them, the more
// cautious reading for a rule suspension (In scope 9).
func (dz diseaseModel) extraDoses(birth birthRange, today, at Date, doses []givenDose) (kept, possible []givenDose, applied []string) {
	if len(dz.extra) == 0 {
		return doses, nil, nil
	}
	used := make([]bool, len(dz.extra))
	maybe := make([]int, 0, len(dz.extra))
	kept = make([]givenDose, 0, len(doses))
	for _, g := range doses {
		certain := false
		maybe = maybe[:0]
		for i, x := range dz.extra {
			listed := x.products[g.product]
			if !listed && dz.listing[g.product] {
				continue // a known product the rule does not list
			}
			lo, whole, ok := x.judges(g, birth, today, at)
			if !ok {
				continue
			}
			switch {
			case listed && birth.known && g.dated && whole && g.date.Hi.Before(birth.r.Lo.AddSpan(x.maxAge)):
				used[i], certain = true, true
			case !birth.known || !g.dated || lo.Before(birth.r.Hi.AddSpan(x.maxAge)):
				maybe = append(maybe, i)
			}
		}
		if certain {
			continue
		}
		kept = append(kept, g)
		if len(maybe) > 0 {
			possible = append(possible, g)
			for _, i := range maybe {
				used[i] = true
			}
		}
	}
	for i, x := range dz.extra {
		if used[i] {
			applied = append(applied, x.id)
		}
	}
	return kept, possible, applied
}

// judges checks whether x is in effect at the evaluation date at or on
// any day of g's date range (issue #61, Q152). For a dated record lo is the
// first judged day and whole reports whether the entire range is judged.
func (x extraRule) judges(g givenDose, birth birthRange, today, at Date) (lo Date, whole, ok bool) {
	if x.w.contains(at) {
		return g.date.Lo, true, true
	}
	if !g.dated {
		return Date{}, false, x.w.mayHold(g, birth, today)
	}
	lo, hi := g.date.Lo, g.date.Hi
	if x.w.hasFrom && lo.Before(x.w.from) {
		lo = x.w.from
	}
	if x.w.hasTo && !hi.Before(x.w.to) {
		hi = x.w.to.AddDays(-1)
	}
	if hi.Before(lo) {
		return Date{}, false, false
	}
	return lo, lo == g.date.Lo && hi == g.date.Hi, true
}

// mayHold reports whether w may contain g's dose date (issue #61, Q152).
// An undated record can fall between the earliest birth date and today.
func (w window) mayHold(g givenDose, birth birthRange, today Date) bool {
	if !g.dated {
		return (!w.hasFrom || !today.Before(w.from)) && (!birth.known || !w.hasTo || birth.r.Lo.Before(w.to))
	}
	return (!w.hasFrom || !g.date.Hi.Before(w.from)) && (!w.hasTo || g.date.Lo.Before(w.to))
}

// sameProductRules returns the IDs, in rule-set order, of sameProduct
// rules in effect today or on a possible date of a known-product record
// (issue #61, Q152).
func (dz diseaseModel) sameProductRules(birth birthRange, today Date, doses []givenDose) []string {
	var ids []string
	for _, r := range dz.sameProduct {
		if r.w.contains(today) || slices.ContainsFunc(doses, func(g givenDose) bool {
			return dz.listing[g.product] && r.w.mayHold(g, birth, today)
		}) {
			ids = append(ids, r.id)
		}
	}
	return ids
}

// recordIDs returns the records' IDs in order for comparing classifications.
func recordIDs(doses []givenDose) []string {
	ids := make([]string, len(doses))
	for i, g := range doses {
		ids[i] = g.id
	}
	return ids
}

// switched reports whether the records doses, certainly and possibly extra
// doses removed (extraDoses, issue #56), name two or more distinct known
// products of the disease (SAD §5.3 step 5, spec F05.12, EQ27; issue #17 In
// scope 6). A known product is a catalog product that lists the disease,
// retired included (listing, Q36): a freeProduct record, a record with no
// product and an implied dose never count.
func (dz diseaseModel) switched(doses []givenDose) bool {
	first := ""
	for _, g := range doses {
		switch {
		case !dz.listing[g.product]:
		case first == "":
			first = g.product
		case g.product != first:
			return true
		}
	}
	return false
}
