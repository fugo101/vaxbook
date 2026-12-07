package engine

import (
	"slices"

	"github.com/fugo101/vaxbook/ruleset"
)

// The disease-level rules (SAD §5.2 Rule, §5.6 table C; issue #17). Each
// segment's model holds the rules of its disease in effect on its first day
// (compileTimeline), so an assessment applies exactly the rules in effect
// today (In scope 4).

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
}

// compileRules sets the rules of dz's disease for which inEffect (an index
// into s.Rules) holds: those in effect on one segment's first day.
func (dz *diseaseModel) compileRules(s *ruleset.Snapshot, inEffect func(int) bool) {
	for j, r := range s.Rules {
		if r.Disease != dz.id || !inEffect(j) {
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
		case ruleset.RuleExtraDose:
			x := extraRule{id: r.ID, products: make(map[string]bool, len(r.Products))}
			for _, p := range r.Products {
				x.products[p] = true
			}
			if r.MaxAgeAtDose != nil {
				x.maxAge = *r.MaxAgeAtDose
			}
			dz.extra = append(dz.extra, x)
		case ruleset.RuleSameProduct:
			dz.sameProduct = append(dz.sameProduct, r.ID)
		case ruleset.RulePrePregnancy:
			dz.prePregnancy = append(dz.prePregnancy, r.ID)
		}
	}
	dz.extra, dz.sameProduct, dz.prePregnancy = slices.Clip(dz.extra), slices.Clip(dz.sameProduct), slices.Clip(dz.prePregnancy)
}

// extraDoses classifies doses against the extraDose rules in effect today
// (SAD §5.3 step 2, spec F04.3; issue #17 In scope 5, issue #56, owner
// decision Q132 (a)). The rules that apply to a record are those that list
// its product, and every rule when its product is unknown for the disease
// (no product, a freeProduct, or a catalog product that does not list the
// disease: the records the candidate tiers give every series), so that
// unknown is never less safe than known (P1). A record is:
//
//   - certainly extra iff a rule lists its product, the birth date is known,
//     the record is dated, and its later end R.Hi is before the earliest
//     birth date + maxAgeAtDose: extra for every possible birth date and
//     dose date. It is dropped from kept.
//   - certainly not extra iff every rule that applies has the birth date
//     known, the record dated, and its earlier end R.Lo at or after the
//     latest (today-capped) birth date + maxAgeAtDose. It is kept, as is a
//     record no rule applies to.
//   - possibly extra otherwise: undated, no birth date, or a range that
//     straddles the limit. It is kept, and also listed in possible, so that
//     the caller evaluates it both counted and removed.
//
// kept and possible keep the order of doses. applied are the IDs of the
// extraDose rules that make at least one record certainly or possibly
// extra, in rule-set order: in both cases the result rests on the rule (it
// removes the record, or decides the ⚪ or the missing SWITCHED_PRODUCT),
// and a record that several rules list marks each of them, the more
// cautious reading for a rule suspension (In scope 9).
func (dz diseaseModel) extraDoses(birth birthRange, doses []givenDose) (kept, possible []givenDose, applied []string) {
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
			switch {
			case listed && birth.known && g.dated && g.date.Hi.Before(birth.r.Lo.AddSpan(x.maxAge)):
				used[i], certain = true, true
			case !birth.known || !g.dated || g.date.Lo.Before(birth.r.Hi.AddSpan(x.maxAge)):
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
