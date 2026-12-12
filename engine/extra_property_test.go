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
// maxAgeComplete 5m (possiblyExtraInput), with a pinned seed and today
// 2026-07-01: a birth date
// that is day (50%), month (20%) or none (30%), 0–2 years before today;
// 0–3 hexa records and 1–2 records that are hepb-mono, have no product or
// have a freeProduct; each record day, month or unknown precision, dated on
// or after the latest birth date (often within 45 days of it, around birth
// + maxAgeAtDose), and sometimes with a dose number. A third variant
// anchors hepb-hexa dose 3 on firstDose (recommended firstDose + 4m,
// minIntervalFromFirst P16W; TestPossiblyExtraKey row 4) and draws
// firstDoseInput: a possibly extra m1 near birth, then hexa records, so
// that C' and R' often agree on the next dose number but not its dates.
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
//     listed it names every one, by ID;
//   - (e) a definite result with a possibly extra record has the bucket,
//     block and nextDose (number and dates) of R': the readings agree
//     only when those are equal (agree, owner decision 2026-12-07; issue
//     #86).
//
// Counters (each must be reached): a disagreement ⚪, an agreement with a
// possibly extra record, a pair where exactly one reading is outOfAge, a
// possibly extra record whose dated range straddles birth + maxAgeAtDose,
// a possibly extra record with no product, definite C' and R' with the
// same bucket, block and next dose number but different next-dose dates
// (issue #86), and a ✅ C' with COMPLETE over a ⚪ R' with COMPLETE (issue
// #86).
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
	// firstDose: hepb-hexa's dose 3 is recommended from dose 1 and is at
	// least 16 weeks after it (TestPossiblyExtraKey row 4), so a possibly
	// extra dose 1 moves the next dose's dates but not its number.
	firstDose := func(s *ruleset.Snapshot) {
		i := slices.IndexFunc(s.Series, func(sr ruleset.Series) bool { return sr.ID == "hepb-hexa" })
		d := &s.Series[i].Plans[0].Doses[2]
		d.Recommended.From, d.MinIntervalFromFirst = ruleset.FromFirstDose, spanOf(t, "P16W")
	}
	rng := rand.New(rand.NewPCG(56, 132))
	failures := map[string]int{}
	firstFailure := map[string]string{}
	fail := func(clause, msg string) {
		if failures[clause] == 0 {
			firstFailure[clause] = msg
		}
		failures[clause]++
	}
	var disagree, agreePossible, oneOut, straddle, noProduct, datesDiffer, completeOverUnknown int
	for _, v := range []struct {
		name   string
		mutate func(*ruleset.Snapshot)
		input  func(*rand.Rand, engine.Date) engine.Input
	}{
		{"illustrative-switch", keep, possiblyExtraInput},
		{"maxAgeComplete 5m", p5m, possiblyExtraInput},
		{"firstDose", firstDose, firstDoseInput},
	} {
		s := loadSnapshot(t, "illustrative-switch")
		v.mutate(s)
		e := ruleVariant(t, "illustrative-switch", v.mutate)
		oracle := ruleVariant(t, "illustrative-switch", noExtra(v.mutate))
		for i := range propertyRuns {
			in := v.input(rng, today)
			certain, possible := extraClasses(s, in, "hepb")
			got := assessmentOn(t, e, s, in, "hepb")
			cIn := withoutRecords(in, certain)
			c := assessmentOn(t, oracle, nil, cIn, "hepb")
			r := assessmentOn(t, oracle, nil, withoutRecords(cIn, possible), "hepb")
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
			// (e)
			if definite(got) && len(possible) > 0 &&
				(got.Bucket != r.Bucket || got.Block != r.Block || !reflect.DeepEqual(got.NextDose, r.NextDose)) {
				fail("(e) a definite result with a possibly extra record is R' in bucket, block and next dose", where)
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
			if definite(c) && definite(r) && c.Bucket == r.Bucket && c.Block == r.Block && c.NextDose != nil && r.NextDose != nil &&
				c.NextDose.Number == r.NextDose.Number && *c.NextDose != *r.NextDose {
				datesDiffer++
			}
			if c.Bucket == engine.BucketComplete && hasCode(c, engine.ReasonComplete) && !definite(r) && hasCode(r, engine.ReasonComplete) {
				completeOverUnknown++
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
	if disagree == 0 || agreePossible == 0 || oneOut == 0 || straddle == 0 || noProduct == 0 || datesDiffer == 0 || completeOverUnknown == 0 {
		t.Errorf("disagreement ⚪ %d, agreement with a possibly extra record %d, one reading outOfAge %d, "+
			"straddling dated record %d, possibly extra record with no product %d, definite readings whose next doses differ in dates only %d, "+
			"✅ C' with a ⚪ R' that lists COMPLETE %d: want each > 0",
			disagree, agreePossible, oneOut, straddle, noProduct, datesDiffer, completeOverUnknown)
	}
	t.Logf("disagree %d, agreePossible %d, oneOut %d, straddle %d, noProduct %d, datesDiffer %d, completeOverUnknown %d",
		disagree, agreePossible, oneOut, straddle, noProduct, datesDiffer, completeOverUnknown)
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

// firstDoseInput draws one input of TestPropertyPossiblyExtra's firstDose
// variant (TestPossiblyExtraKey row 4's shape): a birth date that is none
// (40%), month (30%) or day (30%), 60–400 days before today; m1, day-precise
// within 45 days of that date, hepb-mono (50%), with no product (25%) or a
// freeProduct (25%); then up to 3 hexa records, each 28–84 days after the
// one before: 1–3 are drawn and the draw stops at the first that would fall
// after today, so there may be none. The second and third are month-precise
// half the time, and all are numbered from 2 in half the inputs.
func firstDoseInput(rng *rand.Rand, today engine.Date) engine.Input {
	str := func(v string) *string { return &v }
	in := engine.Input{Today: today}
	b := today.AddDays(-60 - rng.IntN(341))
	switch n := rng.IntN(10); {
	case n < 4:
		in.Profile.Birth = engine.RecalledDate{Precision: engine.None}
	case n < 7:
		in.Profile.Birth = monthDate(b.String()[:7])
	default:
		in.Profile.Birth = dayDate(b.String())
	}
	d := b.AddDays(rng.IntN(46))
	m1 := engine.DoseRecord{ID: "m1", Diseases: []string{"hepb"}, Date: dayDate(d.String())}
	switch n := rng.IntN(4); {
	case n < 2:
		m1.Product = str("hepb-mono")
	case n == 2:
		m1.FreeProduct = str("Engerix")
	}
	in.Doses = []engine.DoseRecord{m1}
	numbered := rng.IntN(2) == 0
	for j := range 1 + rng.IntN(3) {
		d = d.AddDays(28 + rng.IntN(57))
		if d.After(today) {
			break
		}
		rd := dayDate(d.String())
		if j > 0 && rng.IntN(2) == 0 {
			rd = monthDate(d.String()[:7])
		}
		rec := doseOf("hepb", "h"+strconv.Itoa(j+1), rd, "hexa")
		if numbered {
			rec.DoseNumbers = map[string]engine.DoseNumber{"hepb": engine.DoseNumber(j + 2)}
		}
		in.Doses = append(in.Doses, rec)
	}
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

// TestEvaluateCertainlyExtraAlone (issue #86, PR67:2, Q171): on the P5M
// variant of illustrative-switch, birth 2024-11-24 and one hepb-mono dose
// on 2024-11-26, today 2026-07-01, the record is certainly extra (before
// birth + 1 month), step 2 sets it aside, and hepb is outOfAge with no
// seriesUsed, as with no record. evaluate's shape rule accepts it, since
// the disease has no dose record other than a certainly extra one.
func TestEvaluateCertainlyExtraAlone(t *testing.T) {
	t.Parallel()
	p5m := func(s *ruleset.Snapshot) {
		i := slices.IndexFunc(s.Series, func(sr ruleset.Series) bool { return sr.ID == "hepb-hexa" })
		s.Series[i].MaxAgeComplete = spanOf(t, "P5M")
	}
	s := loadSnapshot(t, "illustrative-switch")
	p5m(s)
	e := ruleVariant(t, "illustrative-switch", p5m)
	in := engine.Input{Today: mustDate(t, "2026-07-01"), Profile: engine.Profile{Birth: dayDate("2024-11-24")},
		Doses: []engine.DoseRecord{doseOf("hepb", "m1", dayDate("2024-11-26"), "hepb-mono")}}
	if certain, _ := extraClasses(s, in, "hepb"); !certain["m1"] {
		t.Fatalf("m1 is not certainly extra: %v", certain)
	}
	a := assessmentOn(t, e, s, in, "hepb")
	if a.Block != engine.BlockOutOfAge || a.SeriesUsed != nil {
		t.Errorf("hepb is %+v, want outOfAge with no seriesUsed", a)
	}
}

// assessmentOn evaluates in on e, built from s (evaluate, with its outOfAge
// shape rule; nil for a snapshot with no extraDose rule), checks the shape
// of every assessment and returns disease's.
func assessmentOn(t testing.TB, e *engine.Engine, s *ruleset.Snapshot, in engine.Input, disease string) engine.Assessment {
	t.Helper()
	out, _ := evaluate(t, e, s, in)
	for _, a := range out.Assessments {
		checkAssessmentShape(t, disease, a)
	}
	return pick(t, out, disease)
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

// TestPropertySuspensionOverReadings (issue #81, Q164, Q179; SAD §5.7,
// F11.8, P1): a suspension of any series that either reading used leaves
// no next dose, and a NOT_ENTERED milestone in either keeps hepb pending.
// The generator uses illustrative-switch with hepb-mono-3, then the same
// variant with maxAgeComplete P5M on that series. It draws day, month or
// unknown birth precision, m1 near birth or undated, one or two later
// records often numbered from 2, and a notFinished cutoff half the time.
//
// On draws with a possibly extra record (extraClasses), the oracle runs
// the variant without extraDose rules, first without certainly extra
// records (C'), then without possibly extra ones too (R'). Clause (a)
// suspends each series in the union of the C' and R' sets from the test-only
// InfluencingSeries hook and checks there is no next dose. Clause (b)
// requires NOT_ENTERED and historyIncompletePending for hepb when either
// oracle reading lists NOT_ENTERED.
//
// Counters cover draws with two readings, suspensions checked over a next
// dose, those with a series only R' contributes, and R'-only NOT_ENTERED
// for agreeing and disagreeing readings (split by DOSE_POSSIBLY_EXTRA).
func TestPropertySuspensionOverReadings(t *testing.T) {
	t.Parallel()
	today := mustDate(t, "2026-07-01")
	monoThreeP5M := func(s *ruleset.Snapshot) {
		hepbMonoThree(s)
		s.Series[len(s.Series)-1].MaxAgeComplete = spanOf(t, "P5M")
	}
	rng := rand.New(rand.NewPCG(81, 164))
	counts := map[string]int{}
	var suspensionFailures, pendingFailures []string
	for _, v := range []struct {
		name   string
		mutate func(*ruleset.Snapshot)
	}{{"V", hepbMonoThree}, {"V5", monoThreeP5M}} {
		s := loadSnapshot(t, "illustrative-switch")
		v.mutate(s)
		e := ruleVariant(t, "illustrative-switch", v.mutate)
		oracle := ruleVariant(t, "illustrative-switch", func(s *ruleset.Snapshot) {
			v.mutate(s)
			s.Rules = slices.DeleteFunc(s.Rules, func(r ruleset.Rule) bool { return r.Kind == ruleset.RuleExtraDose })
		})
		for i := range propertyRuns {
			in := readingsInput(t, rng, today)
			certain, possible := extraClasses(s, in, "hepb")
			if len(possible) == 0 {
				continue
			}
			counts["two readings"]++
			out, err := e.Evaluate(in)
			if err != nil {
				t.Fatalf("Evaluate(%+v): %v", in, err)
			}
			got := pick(t, out, "hepb")
			checkAssessmentShape(t, v.name, got)
			counted := withoutRecords(in, certain)
			removed := withoutRecords(counted, possible)
			countedSeries, err := engine.InfluencingSeries(oracle, counted)
			if err != nil {
				t.Fatal(err)
			}
			removedSeries, err := engine.InfluencingSeries(oracle, removed)
			if err != nil {
				t.Fatal(err)
			}

			// (a) Series suspensions.
			series := append(slices.Clone(countedSeries["hepb"]), removedSeries["hepb"]...)
			slices.Sort(series)
			for _, id := range slices.Compact(series) {
				a := assessmentOn(t, e, s, suspendSeries(cloneInput(in), id), "hepb")
				if got.NextDose != nil {
					counts["suspension over a next dose"]++
					if !slices.Contains(countedSeries["hepb"], id) {
						counts["R-only series over a next dose"]++
					}
				}
				if a.NextDose != nil && len(suspensionFailures) < 3 {
					suspensionFailures = append(suspensionFailures, fmt.Sprintf("(a) %s run %d: suspending %s keeps a next dose (C' %v, R' %v; input %+v)",
						v.name, i, id, countedSeries["hepb"], removedSeries["hepb"], in))
				}
			}

			// (b) Step 11.
			countedPending := hasCode(assessmentOn(t, oracle, nil, counted, "hepb"), engine.ReasonNotEntered)
			removedPending := hasCode(assessmentOn(t, oracle, nil, removed, "hepb"), engine.ReasonNotEntered)
			if countedPending || removedPending {
				if (!hasCode(got, engine.ReasonNotEntered) || !slices.Contains(out.HistoryIncompletePending, "hepb")) && len(pendingFailures) < 3 {
					pendingFailures = append(pendingFailures, fmt.Sprintf("(b) %s run %d: a reading lists NOT_ENTERED, the result or pending does not (input %+v)",
						v.name, i, in))
				}
				if !countedPending {
					if len(possiblyExtraDoses(got)) > 0 {
						counts["R-only NOT_ENTERED, disagreeing"]++
					} else {
						counts["R-only NOT_ENTERED, agreeing"]++
					}
				}
			}
		}
	}
	for _, failure := range append(suspensionFailures, pendingFailures...) {
		t.Error(failure)
	}
	requireCounters(t, counts, "two readings", "suspension over a next dose", "R-only series over a next dose",
		"R-only NOT_ENTERED, agreeing", "R-only NOT_ENTERED, disagreeing")
}

// readingsInput draws m1 near birth or undated and later records often
// numbered from 2, so removing m1 can leave the same dose number.
func readingsInput(t testing.TB, rng *rand.Rand, today engine.Date) engine.Input {
	t.Helper()
	in := engine.Input{Today: today}
	b := today.AddDays(-rng.IntN(731))
	switch n := rng.IntN(10); {
	case n < 6:
		in.Profile.Birth = dayDate(b.String())
	case n < 8:
		in.Profile.Birth = monthDate(b.String()[:7])
	default:
		in.Profile.Birth = engine.RecalledDate{Precision: engine.None}
	}
	m1 := doseOf("hepb", "m1", unknownDate, "hepb-mono")
	switch n := rng.IntN(10); {
	case n < 5:
	case n < 8:
		m1.Date = monthDate(b.AddDays(rng.IntN(45)).String()[:7])
	default:
		m1.Date = dayDate(b.AddDays(rng.IntN(45)).String())
	}
	in.Doses = []engine.DoseRecord{m1}
	d := b.AddDays(42 + rng.IntN(60))
	for j := range 1 + rng.IntN(2) {
		if d.After(today) {
			break
		}
		var product string
		switch rng.IntN(3) {
		case 0:
			product = "hepb-mono"
		case 1:
			product = "hexa"
		}
		record := doseOf("hepb", "x"+strconv.Itoa(j+1), dayDate(d.String()), product)
		if rng.IntN(10) < 7 {
			record.DoseNumbers = map[string]engine.DoseNumber{"hepb": engine.DoseNumber(j + 2)}
		}
		in.Doses = append(in.Doses, record)
		d = d.AddDays(28 + rng.IntN(60))
	}
	if rng.IntN(2) == 0 {
		in = withStatus(t, in, engine.HistoryNotFinished, today.AddDays(-rng.IntN(400)).String())
	}
	return in
}
