package engine_test

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"reflect"
	"slices"
	"strconv"
	"testing"

	"github.com/fugo101/vaxbook/engine"
	"github.com/fugo101/vaxbook/ruleset"
)

// TestPropertyPossiblyExtra (issue #56, owner decision Q132 (a); SAD §5.3
// step 2, §5.7): whenever counting and removing the possibly extra records
// disagree on completeness or the next dose number, the result is not a
// definite verdict.
//
// Random inputs on illustrative-switch and on a variant with hepb-hexa
// maxAgeComplete 5m, with a pinned seed and today 2026-07-01: a birth date
// that is day (50%), month (20%) or none (30%), 0–2 years before today;
// 0–3 hexa records and 1–2 records that are hepb-mono, have no product or
// have a freeProduct; each record day, month or unknown precision, dated on
// or after the latest birth date (often within 45 days of it, around birth
// + maxAgeAtDose), and sometimes with a dose number.
//
// The oracle is independent of the engine's step 2. extraClasses computes
// the classes from the rule (certainly extra, possibly extra; the rest is
// certainly not extra). C' is Evaluate, on the snapshot with its extraDose
// rules removed, of the input without the certainly extra records; R' is
// the same of the input without the certainly and the possibly extra
// records. A result or reading is definite when it is not ⚪.
//
// Clauses, on hepb:
//   - (a) when C' and R' are both definite and differ on outOfAge,
//     completeness (✅ with COMPLETE) or nextDose.number, the result is ⚪
//     and lists DOSE_POSSIBLY_EXTRA for exactly the possibly extra records,
//     by ID (the generator adds no layer 1–4 input);
//   - (b) a definite result equals C', SWITCHED_PRODUCT removed from both
//     (estimated aside when a certainly extra record is not day-precise:
//     step 1 still reads it);
//   - (c) SWITCHED_PRODUCT is listed only when the records that are neither
//     certainly nor possibly extra name two or more distinct known products;
//   - (d) DOSE_POSSIBLY_EXTRA names only possibly extra records, and when
//     listed it names every one, by ID.
//
// Counters (each must be reached): a disagreement ⚪, an agreement with a
// possibly extra record, a pair where exactly one reading is outOfAge, a
// possibly extra record whose dated range straddles birth + maxAgeAtDose,
// and a possibly extra record with no product.
func TestPropertyPossiblyExtra(t *testing.T) {
	t.Parallel()
	today := mustDate(t, "2026-07-01")
	p5m := func(s *ruleset.Snapshot) {
		i := slices.IndexFunc(s.Series, func(sr ruleset.Series) bool { return sr.ID == "hepb-hexa" })
		s.Series[i].MaxAgeComplete = spanOf(t, "P5M")
	}
	noExtra := func(mutate func(*ruleset.Snapshot)) func(*ruleset.Snapshot) {
		return func(s *ruleset.Snapshot) {
			mutate(s)
			s.Rules = slices.DeleteFunc(s.Rules, func(r ruleset.Rule) bool { return r.Kind == ruleset.RuleExtraDose })
		}
	}
	keep := func(*ruleset.Snapshot) {}
	rng := rand.New(rand.NewPCG(56, 132))
	failures := map[string]int{}
	firstFailure := map[string]string{}
	fail := func(clause, msg string) {
		if failures[clause] == 0 {
			firstFailure[clause] = msg
		}
		failures[clause]++
	}
	var disagree, agreePossible, oneOut, straddle, noProduct int
	for _, v := range []struct {
		name   string
		mutate func(*ruleset.Snapshot)
	}{{"illustrative-switch", keep}, {"maxAgeComplete 5m", p5m}} {
		s := loadSnapshot(t, "illustrative-switch")
		v.mutate(s)
		e := ruleVariant(t, "illustrative-switch", v.mutate)
		oracle := ruleVariant(t, "illustrative-switch", noExtra(v.mutate))
		for i := range propertyRuns {
			in := possiblyExtraInput(rng, today)
			certain, possible := extraClasses(s, in, "hepb")
			got := hepbOf(t, e, in)
			cIn := withoutRecords(in, certain)
			c := hepbOf(t, oracle, cIn)
			r := hepbOf(t, oracle, withoutRecords(cIn, possible))
			where := fmt.Sprintf("%s run %d: certain %v, possible %v\n  got %+v\n  C' %+v\n  R' %+v\n  input %+v",
				v.name, i, slices.Sorted(maps.Keys(certain)), slices.Sorted(maps.Keys(possible)), got, c, r, in)
			wantExtra := slices.Sorted(maps.Keys(possible))
			gotExtra := possiblyExtraDoses(got)

			// (a)
			if definite(c) && definite(r) && readingsDiffer(c, r) {
				if got.Bucket != engine.BucketUnknown || !slices.Equal(gotExtra, wantExtra) {
					fail("(a) disagreeing readings give no definite verdict", where)
				}
			}
			// (b)
			if definite(got) {
				want, gotNoSwitch := withoutSwitch(c), withoutSwitch(got)
				if impreciseCertain(in, certain) {
					want.Estimated = gotNoSwitch.Estimated
				}
				if !reflect.DeepEqual(gotNoSwitch, want) {
					fail("(b) a definite result is C'", where)
				}
			}
			// (c)
			if hasCode(got, engine.ReasonSwitchedProduct) && len(countedKnownProducts(s, in, "hepb", certain, possible)) < 2 {
				fail("(c) SWITCHED_PRODUCT only from records that are not possibly extra", where)
			}
			// (d)
			if len(gotExtra) > 0 && !slices.Equal(gotExtra, wantExtra) {
				fail("(d) DOSE_POSSIBLY_EXTRA names exactly the possibly extra records", where)
			}

			switch {
			case len(gotExtra) > 0:
				disagree++
			case len(possible) > 0:
				agreePossible++
			}
			if (c.Block == engine.BlockOutOfAge) != (r.Block == engine.BlockOutOfAge) {
				oneOut++
			}
			for _, rec := range in.Doses {
				if !possible[rec.ID] {
					continue
				}
				if straddles(s, in, rec, "hepb") {
					straddle++
				}
				if rec.Product == nil && rec.FreeProduct == nil {
					noProduct++
				}
			}
		}
	}
	for _, clause := range slices.Sorted(maps.Keys(failures)) {
		t.Errorf("%s: %d failures; first: %s", clause, failures[clause], firstFailure[clause])
	}
	if disagree == 0 || agreePossible == 0 || oneOut == 0 || straddle == 0 || noProduct == 0 {
		t.Errorf("disagreement ⚪ %d, agreement with a possibly extra record %d, one reading outOfAge %d, "+
			"straddling dated record %d, possibly extra record with no product %d: want each > 0",
			disagree, agreePossible, oneOut, straddle, noProduct)
	}
}

// straddles reports whether r is dated, the birth date is known and r's
// (today-capped) range crosses the limit birth + maxAgeAtDose of some
// extraDose rule for disease in effect today: it starts before the latest
// limit and does not end before the earliest one.
func straddles(s *ruleset.Snapshot, in engine.Input, r engine.DoseRecord, disease string) bool {
	lo, hi, dated := testPeriod(r.Date, in.Today)
	birthLo, birthHi, born := testPeriod(in.Profile.Birth, in.Today)
	if !dated || !born {
		return false
	}
	return slices.ContainsFunc(s.Rules, func(rl ruleset.Rule) bool {
		return rl.Kind == ruleset.RuleExtraDose && rl.Disease == disease && rl.MaxAgeAtDose != nil &&
			inEffect(ruleset.Series{ValidFrom: rl.ValidFrom, ValidTo: rl.ValidTo}, in.Today) &&
			lo.Before(birthHi.AddSpan(*rl.MaxAgeAtDose)) && !hi.Before(birthLo.AddSpan(*rl.MaxAgeAtDose))
	})
}

// possiblyExtraInput draws one input of TestPropertyPossiblyExtra.
func possiblyExtraInput(rng *rand.Rand, today engine.Date) engine.Input {
	str := func(v string) *string { return &v }
	in := engine.Input{Today: today, Doses: []engine.DoseRecord{}}
	b := today.AddDays(-rng.IntN(731))
	var birthHi engine.Date
	switch n := rng.IntN(10); {
	case n < 5:
		in.Profile.Birth, birthHi = dayDate(b.String()), b
	case n < 7:
		in.Profile.Birth = monthDate(b.String()[:7])
		_, birthHi, _ = testPeriod(in.Profile.Birth, today)
	default:
		in.Profile.Birth, birthHi = engine.RecalledDate{Precision: engine.None}, today.AddDays(-730)
	}
	record := func(id, product string, free bool) engine.DoseRecord {
		span := daysBetween(birthHi, today)
		if rng.IntN(10) < 4 {
			span = min(span, 45)
		}
		d := birthHi.AddDays(rng.IntN(span + 1))
		rd := dayDate(d.String())
		switch rng.IntN(4) {
		case 0:
			rd = monthDate(d.String()[:7])
		case 1:
			rd = engine.RecalledDate{Precision: engine.Unknown}
		}
		rec := engine.DoseRecord{ID: id, Diseases: []string{"hepb"}, Date: rd}
		switch {
		case product != "":
			rec.Product = str(product)
		case free:
			rec.FreeProduct = str("Engerix")
		}
		if rng.IntN(10) == 0 {
			rec.DoseNumbers = map[string]engine.DoseNumber{"hepb": engine.DoseNumber(1 + rng.IntN(3))}
		}
		return rec
	}
	for j := range rng.IntN(4) {
		in.Doses = append(in.Doses, record("h"+strconv.Itoa(j+1), "hexa", false))
	}
	for j := range 1 + rng.IntN(2) {
		id := "m" + strconv.Itoa(j+1)
		switch n := rng.IntN(10); {
		case n < 4:
			in.Doses = append(in.Doses, record(id, "hepb-mono", false))
		case n < 7:
			in.Doses = append(in.Doses, record(id, "", false))
		default:
			in.Doses = append(in.Doses, record(id, "", true))
		}
	}
	rng.Shuffle(len(in.Doses), func(i, j int) { in.Doses[i], in.Doses[j] = in.Doses[j], in.Doses[i] })
	return in
}

// extraClasses returns the IDs of in's records of disease that are
// certainly extra and possibly extra on s (SAD §5.3 step 2; issue #56 AC 1).
// The extraDose rules of the disease in effect on in.Today apply to a
// record when they list its product; all of them apply to a record whose
// product is unknown for the disease (none, a freeProduct, or a catalog
// product that does not list it). Under a rule x that applies, a record is
// certainly extra iff x lists its product, the birth date is known, the
// record is dated and its today-capped later end is before the earliest
// birth date + maxAgeAtDose; certainly not extra under x iff the birth date
// is known, the record is dated and its earlier end is on or after the
// latest (today-capped) birth date + maxAgeAtDose. A record certainly extra
// under some rule is certainly extra; otherwise it is possibly extra when
// some rule that applies leaves it not certainly not extra. It follows
// extraDoseIDs (property_test.go) for the certain class.
func extraClasses(s *ruleset.Snapshot, in engine.Input, disease string) (certain, possible map[string]bool) {
	certain, possible = map[string]bool{}, map[string]bool{}
	var rules []ruleset.Rule
	for _, rl := range s.Rules {
		if rl.Kind == ruleset.RuleExtraDose && rl.Disease == disease && rl.MaxAgeAtDose != nil &&
			inEffect(ruleset.Series{ValidFrom: rl.ValidFrom, ValidTo: rl.ValidTo}, in.Today) {
			rules = append(rules, rl)
		}
	}
	listing := map[string]bool{}
	for _, p := range s.Products {
		if slices.Contains(p.Diseases, disease) {
			listing[p.ID] = true
		}
	}
	birthLo, birthHi, born := testPeriod(in.Profile.Birth, in.Today)
	for _, r := range in.Doses {
		if !slices.Contains(r.Diseases, disease) {
			continue
		}
		known := r.Product != nil && listing[*r.Product]
		lo, hi, dated := testPeriod(r.Date, in.Today)
		isCertain, isPossible := false, false
		for _, rl := range rules {
			if known && !slices.Contains(rl.Products, *r.Product) {
				continue
			}
			switch {
			case known && born && dated && hi.Before(birthLo.AddSpan(*rl.MaxAgeAtDose)):
				isCertain = true
			case born && dated && !lo.Before(birthHi.AddSpan(*rl.MaxAgeAtDose)):
			default:
				isPossible = true
			}
		}
		switch {
		case isCertain:
			certain[r.ID] = true
		case isPossible:
			possible[r.ID] = true
		}
	}
	return certain, possible
}

// hepbOf evaluates in on e, checks the shape of every assessment and
// returns hepb's. It does not use evaluate's outOfAge seriesUsed check: a
// certainly extra record alone on the maxAgeComplete variant gives an
// outOfAge with a dose record and no seriesUsed, on main too (a #56
// follow-up, not this property's subject).
func hepbOf(t testing.TB, e *engine.Engine, in engine.Input) engine.Assessment {
	t.Helper()
	out, err := e.Evaluate(in)
	if err != nil {
		t.Fatalf("Evaluate(%+v): %v", in, err)
	}
	for _, a := range out.Assessments {
		checkAssessmentShape(t, "possibly extra", a)
	}
	return pick(t, out, "hepb")
}

// withoutRecords returns a copy of in without the records ids names.
func withoutRecords(in engine.Input, ids map[string]bool) engine.Input {
	out := cloneInput(in)
	out.Doses = slices.DeleteFunc(out.Doses, func(r engine.DoseRecord) bool { return ids[r.ID] })
	return out
}

// definite reports whether a is a definite verdict, not ⚪.
func definite(a engine.Assessment) bool { return a.Bucket != engine.BucketUnknown }

// readingsDiffer reports whether two definite results differ on outOfAge,
// completeness (✅ with COMPLETE) or the next dose number.
func readingsDiffer(c, r engine.Assessment) bool {
	out := func(a engine.Assessment) bool { return a.Block == engine.BlockOutOfAge }
	complete := func(a engine.Assessment) bool {
		return a.Bucket == engine.BucketComplete && hasCode(a, engine.ReasonComplete)
	}
	number := func(a engine.Assessment) int {
		if a.NextDose == nil {
			return 0
		}
		return a.NextDose.Number
	}
	return out(c) != out(r) || complete(c) != complete(r) || number(c) != number(r)
}

// possiblyExtraDoses returns the doses DOSE_POSSIBLY_EXTRA names in a, in
// order.
func possiblyExtraDoses(a engine.Assessment) []string {
	var out []string
	for _, r := range reasonsWith(a, engine.ReasonDosePossiblyExtra) {
		out = append(out, r.Params.Dose)
	}
	return out
}

// withoutSwitch returns a with SWITCHED_PRODUCT taken out of its reasons.
func withoutSwitch(a engine.Assessment) engine.Assessment {
	a.Reasons = slices.DeleteFunc(slices.Clone(a.Reasons), func(r engine.Reason) bool { return r.Code == engine.ReasonSwitchedProduct })
	return a
}

// impreciseCertain reports whether a certainly extra record of in is not
// day-precise, so that it sets estimated (step 1) in the engine but not in
// the oracle, which drops it.
func impreciseCertain(in engine.Input, certain map[string]bool) bool {
	return slices.ContainsFunc(in.Doses, func(r engine.DoseRecord) bool { return certain[r.ID] && r.Date.Precision != engine.Day })
}

// countedKnownProducts returns the distinct catalog products listing
// disease that in's records of disease name, leaving out the certainly and
// possibly extra records.
func countedKnownProducts(s *ruleset.Snapshot, in engine.Input, disease string, certain, possible map[string]bool) []string {
	var out []string
	for _, r := range in.Doses {
		if certain[r.ID] || possible[r.ID] || r.Product == nil || !slices.Contains(r.Diseases, disease) {
			continue
		}
		i := slices.IndexFunc(s.Products, func(p ruleset.Product) bool { return p.ID == *r.Product })
		if i >= 0 && slices.Contains(s.Products[i].Diseases, disease) && !slices.Contains(out, *r.Product) {
			out = append(out, *r.Product)
		}
	}
	return out
}
