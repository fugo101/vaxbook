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
		}
	}
	dz.extra, dz.sameProduct = slices.Clip(dz.extra), slices.Clip(dz.sameProduct)
}
