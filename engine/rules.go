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

// withoutExtra returns doses without the extra doses (SAD §5.3 step 2,
// spec F04.3; issue #17 In scope 5), in their order, and the IDs of the
// extraDose rules that removed at least one record, in rule-set order. A
// record is an extra dose iff an extraDose rule in effect today lists its
// product, the birth date is known, the record is dated, and its later end
// R.Hi is before the earliest birth date + maxAgeAtDose: so it is extra
// for every possible birth date and dose date. "Certainly" is how the
// engine judges ages (P1): a record that is not certainly extra goes
// through the ordinary checks. A record that several rules list marks each
// of them, the more cautious reading for a rule suspension (In scope 9).
func (dz diseaseModel) withoutExtra(birth birthRange, doses []givenDose) (kept []givenDose, applied []string) {
	if len(dz.extra) == 0 || !birth.known {
		return doses, nil
	}
	used := make([]bool, len(dz.extra))
	kept = make([]givenDose, 0, len(doses))
	for _, g := range doses {
		extra := false
		for i, x := range dz.extra {
			if g.dated && x.products[g.product] && g.date.Hi.Before(birth.r.Lo.AddSpan(x.maxAge)) {
				used[i], extra = true, true
			}
		}
		if !extra {
			kept = append(kept, g)
		}
	}
	for i, x := range dz.extra {
		if used[i] {
			applied = append(applied, x.id)
		}
	}
	return kept, applied
}

// switched reports whether the records doses, extra doses removed, name
// two or more distinct known products of the disease (SAD §5.3 step 5,
// spec F05.12, EQ27; issue #17 In scope 6). A known product is a catalog
// product that lists the disease, retired included (listing, Q36): a
// freeProduct record, a record with no product and an implied dose never
// count.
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
