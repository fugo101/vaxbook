package engine_test

import (
	"bytes"
	"fmt"
	"maps"
	"math/bits"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/fugo101/vaxbook/engine"
	"github.com/fugo101/vaxbook/ruleset"
)

// propertyRuns is the number of random inputs per fixture rule set. The
// generator is seeded, so every run (native and WASM) sees the same inputs.
const propertyRuns = 400

type fixture struct {
	name   string
	snap   *ruleset.Snapshot
	engine *engine.Engine
}

// fixtureWindows draws a windowed variant with bounds in 1995–2035, where
// the random inputs' dates lie, so that their histories meet several
// segments.
func fixtureWindows(t *testing.T) func(*rand.Rand, *ruleset.Snapshot) (*ruleset.Snapshot, bool) {
	t.Helper()
	lo, hi := mustDate(t, "1995-01-01"), mustDate(t, "2035-01-01")
	return func(rng *rand.Rand, s *ruleset.Snapshot) (*ruleset.Snapshot, bool) {
		return windowedVariant(rng, s, lo, hi)
	}
}

// fixtures returns every fixture rule set, then seeded S4c variants (issue
// #29: the generators gain catch-up ages, tolerances and validity
// windows), so that every property also runs where the cap meets catch-up,
// where tolerances lower the minimums and where histories meet several
// segments: seeded catch-up, tolerance and windowed variants of four
// fixtures. minimal-start-age-groups~windows joined in S4d (issue #36 In
// scope 4): a bracketed group can have no bracket open today. Each variant
// uses seed 29 and is named after its fixture with a "~" suffix. Catch-up
// meets the cap seldom on illustrative-max-age, whose limits lie a few
// weeks past the due dates, and often on minimal-max-age-complete
// (TestPropertyCapP1 checks that it is reached).
func fixtures(t *testing.T) []fixture {
	t.Helper()
	var out []fixture
	for _, path := range fixtureFiles(t) {
		name := fixtureName(path)
		out = append(out, fixture{name: name, snap: loadSnapshot(t, name), engine: loadEngine(t, name)})
	}
	for _, v := range []struct {
		base, suffix string
		make         func(*rand.Rand, *ruleset.Snapshot) (*ruleset.Snapshot, bool)
	}{
		{"illustrative-max-age", "~catch-up", catchUpVariant},
		{"minimal-max-age-complete", "~catch-up", catchUpVariant},
		{"illustrative-vn", "~tolerance", toleranceVariant},
		{"illustrative-vn", "~windows", fixtureWindows(t)},
		{"illustrative-max-age", "~windows", fixtureWindows(t)},
		{"minimal-start-age-groups", "~windows", fixtureWindows(t)},
	} {
		out = append(out, seededVariant(t, v.base, v.suffix, v.make, 29))
	}
	return out
}

// seededVariant retries the generator on one seeded random stream until
// it accepts a variant. The fixture name stays the same for every seed so
// that the properties draw their inputs from the same seeds.
func seededVariant(t *testing.T, base, suffix string, make func(*rand.Rand, *ruleset.Snapshot) (*ruleset.Snapshot, bool), seed uint64) fixture {
	t.Helper()
	rng := rand.New(rand.NewPCG(seed, uint64(len(base))))
	for {
		snap, ok := make(rng, loadSnapshot(t, base))
		if !ok {
			continue
		}
		e, err := engine.New(snap)
		if err != nil {
			t.Fatal(err)
		}
		return fixture{name: base + suffix, snap: snap, engine: e}
	}
}

func mustDate(t testing.TB, s string) engine.Date {
	t.Helper()
	d, err := engine.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func daysBetween(a, b engine.Date) int {
	n := 0
	for d := a; d.Before(b); d = d.AddDays(1) {
		n++
	}
	return n
}

// randomDayInput draws a birth date, a today on or after it, and 0–6 dose
// records dated in [birth, today] for random non-empty subsets of the
// diseases, every date day-precise and no dose numbers (the S1 shape).
// About one record in 25 has an impossible date (A9), and about one in 25 is
// dated after today or before birth (record-scoped, ⚪). Products are drawn
// as randomProduct says.
func randomDayInput(t testing.TB, rng *rand.Rand, s *ruleset.Snapshot) engine.Input {
	t.Helper()
	return randomInputOf(t, rng, s, false)
}

// randomInput is randomDayInput with S2 dates: the birth date is day
// (70%), month (15%) or year (10%) precise or absent (5%); a dose date is
// day (70%), month (15%) or year (5%) precise, or level 4 (10%); every value
// is cut from a true date, so the true date lies in the stated period.
// About one record in 10 has dose numbers: its true rank among the records
// of the disease, or a random number from 1 to 4.
func randomInput(t testing.TB, rng *rand.Rand, s *ruleset.Snapshot) engine.Input {
	t.Helper()
	return randomInputOf(t, rng, s, true)
}

func randomInputOf(t testing.TB, rng *rand.Rand, s *ruleset.Snapshot, imprecise bool) engine.Input {
	t.Helper()
	base := mustDate(t, "1990-01-01")
	birth := base.AddDays(rng.IntN(41 * 365))
	// Ages up to 20 years, biased toward infancy where most milestones are.
	maxAge := []int{120, 400, 1000, 3700, 7300}[rng.IntN(5)]
	today := birth.AddDays(rng.IntN(maxAge + 1))
	span := daysBetween(birth, today)
	in := engine.Input{
		Today:   today,
		Profile: engine.Profile{Birth: engine.RecalledDate{Value: birth.String(), Precision: engine.Day}},
		Doses:   []engine.DoseRecord{},
	}
	if imprecise {
		switch n := rng.IntN(100); {
		case n < 15:
			in.Profile.Birth = engine.RecalledDate{Value: birth.String()[:7], Precision: engine.Month}
		case n < 25:
			in.Profile.Birth = engine.RecalledDate{Value: birth.String()[:4], Precision: engine.Year}
		case n < 30:
			in.Profile.Birth = engine.RecalledDate{Precision: engine.None}
		}
	}
	trueDates := map[string]engine.Date{}
	for i := range rng.IntN(7) {
		var diseases []string
		for _, d := range s.Diseases {
			if rng.IntN(2) == 0 {
				diseases = append(diseases, d.ID)
			}
		}
		if len(diseases) == 0 {
			diseases = []string{s.Diseases[rng.IntN(len(s.Diseases))].ID}
		}
		date := birth.AddDays(rng.IntN(span + 1))
		value := date.String()
		switch rng.IntN(50) {
		case 0, 1:
			value = value[:8] + "32"
		case 2:
			value = today.AddDays(1 + rng.IntN(30)).String()
		case 3:
			value = birth.AddDays(-1 - rng.IntN(30)).String()
		}
		rec := engine.DoseRecord{
			ID:       fmt.Sprintf("r%d", i),
			Diseases: diseases,
			Date:     engine.RecalledDate{Value: value, Precision: engine.Day},
		}
		if imprecise && value == date.String() {
			switch n := rng.IntN(100); {
			case n < 15:
				rec.Date = engine.RecalledDate{Value: value[:7], Precision: engine.Month}
			case n < 20:
				rec.Date = engine.RecalledDate{Value: value[:4], Precision: engine.Year}
			case n < 30:
				rec.Date = engine.RecalledDate{Precision: engine.Unknown}
			}
		}
		randomProduct(rng, s, &rec)
		trueDates[rec.ID] = date
		in.Doses = append(in.Doses, rec)
	}
	if imprecise {
		for i := range in.Doses {
			r := &in.Doses[i]
			if rng.IntN(10) != 0 {
				continue
			}
			r.DoseNumbers = map[string]engine.DoseNumber{}
			for _, dz := range r.Diseases {
				n := 1 + rng.IntN(4)
				if rng.IntN(2) == 0 {
					n = 1
					for _, o := range in.Doses {
						if o.ID != r.ID && slices.Contains(o.Diseases, dz) && trueDates[o.ID].Before(trueDates[r.ID]) {
							n++
						}
					}
				}
				r.DoseNumbers[dz] = engine.DoseNumber(n)
			}
		}
	}
	return in
}

// unknownProductID is a product ID no fixture has (UNKNOWN_PRODUCT).
const unknownProductID = "zz-unknown"

// randomProduct gives a dose record no product (45%), a random catalog
// product (30%; retired products and products that list none of the
// record's diseases included), a catalog product that lists one of its
// diseases (15%), an off-catalog product (8%) or a product ID the rule set
// does not have (2%, record-scoped ⚪). On a rule set with no products the
// catalog draws give no product.
func randomProduct(rng *rand.Rand, s *ruleset.Snapshot, rec *engine.DoseRecord) {
	str := func(v string) *string { return &v }
	switch n := rng.IntN(100); {
	case n < 45:
	case n < 75:
		if len(s.Products) > 0 {
			rec.Product = str(s.Products[rng.IntN(len(s.Products))].ID)
		}
	case n < 90:
		var listing []string
		for _, p := range s.Products {
			if slices.ContainsFunc(p.Diseases, func(d string) bool { return slices.Contains(rec.Diseases, d) }) {
				listing = append(listing, p.ID)
			}
		}
		if len(listing) > 0 {
			rec.Product = str(listing[rng.IntN(len(listing))])
		}
	case n < 98:
		rec.FreeProduct = str("Vắc xin khác")
	default:
		rec.Product = str(unknownProductID)
	}
}

func cloneInput(in engine.Input) engine.Input {
	out := in
	out.Doses = make([]engine.DoseRecord, len(in.Doses))
	for i, r := range in.Doses {
		r.Diseases = slices.Clone(r.Diseases)
		r.DoseNumbers = maps.Clone(r.DoseNumbers)
		out.Doses[i] = r
	}
	return out
}

// evaluate runs e on in and returns the output and its encoding. It also
// checks the one shape rule that needs the input: an outOfAge
// assessment has seriesUsed iff the disease has a dose record (issue #28,
// Q74), except that layer 5 over a step-1 or step-2 ⚪ gives an outOfAge
// with dose records and no seriesUsed, since step 3 did not run (issue #16
// In scope 8).
func evaluate(t testing.TB, e *engine.Engine, in engine.Input) (engine.Output, []byte) {
	t.Helper()
	out, err := e.Evaluate(in)
	if err != nil {
		t.Fatalf("Evaluate(%+v): %v", in, err)
	}
	for _, a := range out.Assessments {
		dosed := slices.ContainsFunc(in.Doses, func(r engine.DoseRecord) bool { return slices.Contains(r.Diseases, a.Disease) })
		if a.Block == engine.BlockOutOfAge && dosed != (a.SeriesUsed != nil) && (!dosed || !hasRecordProblem(a)) {
			t.Fatalf("%s: outOfAge with seriesUsed %v, doses given %v (input %+v)", a.Disease, a.SeriesUsed, dosed, in)
		}
	}
	b, err := engine.EncodeOutput(out)
	if err != nil {
		t.Fatal(err)
	}
	return out, b
}

// seriesUsed returns the snapshot series an assessment names in seriesUsed,
// in its order.
func seriesUsed(t testing.TB, s *ruleset.Snapshot, a engine.Assessment) []ruleset.Series {
	t.Helper()
	var out []ruleset.Series
	for _, id := range a.SeriesUsed {
		i := slices.IndexFunc(s.Series, func(sr ruleset.Series) bool { return sr.ID == id })
		if i < 0 || s.Series[i].Disease != a.Disease {
			t.Fatalf("%s: seriesUsed names %q, not a series of the disease", a.Disease, id)
		}
		out = append(out, s.Series[i])
	}
	return out
}

// testPeriod returns the dates a recalled date may fall on, capped at today
// (EQ7, EQ17). It is written independently of engine.RecalledDate.Period.
func testPeriod(r engine.RecalledDate, today engine.Date) (lo, hi engine.Date, ok bool) {
	var err1, err2 error
	switch r.Precision {
	case engine.Day:
		lo, err1 = engine.ParseDate(r.Value)
		hi = lo
	case engine.Month:
		lo, err1 = engine.ParseDate(r.Value + "-01")
		hi = lo.AddMonths(1).AddDays(-1)
	case engine.Year:
		lo, err1 = engine.ParseDate(r.Value + "-01-01")
		hi, err2 = engine.ParseDate(r.Value + "-12-31")
	default:
		return engine.Date{}, engine.Date{}, false
	}
	if err1 != nil || err2 != nil || len(r.Value) != map[engine.Precision]int{engine.Day: 10, engine.Month: 7, engine.Year: 4}[r.Precision] {
		return engine.Date{}, engine.Date{}, false
	}
	if hi.After(today) {
		hi = today
	}
	return lo, hi, true
}

// blockingCodes are the reason codes that make an assessment ⚪ (issue #13).
var blockingCodes = map[engine.ReasonCode]bool{
	engine.ReasonInvalidDate: true, engine.ReasonOutOfRange: true, engine.ReasonDateInFuture: true,
	engine.ReasonDateBeforeBirth: true, engine.ReasonUnexpectedValue: true, engine.ReasonUnknownProduct: true,
	engine.ReasonOverlappingEstimatedDates: true,
	engine.ReasonNumberingConflict:         true, engine.ReasonBirthDateImprecise: true, engine.ReasonDoseInvalid: true,
	engine.ReasonDosePossiblyInvalid: true, engine.ReasonPreviousDoseDateUnknown: true, engine.ReasonNoBirthDate: true,
	engine.ReasonDoseAfterMaxAge: true, engine.ReasonCheckProductName: true, engine.ReasonMixedProducts: true,
	engine.ReasonOutOfAgeUncertain: true, engine.ReasonNoSeriesInEffect: true, engine.ReasonCatchUpAskDoctor: true,
	engine.ReasonRuleChangePending: true, engine.ReasonSuspended: true, engine.ReasonNotEntered: true,
	engine.ReasonForgotChildhood: true, engine.ReasonDeclaredUnknown: true, engine.ReasonDosePossiblyExtra: true,
}

// acknowledgedCodes are the reasons of the acknowledged block (layer 2,
// issue #16).
var acknowledgedCodes = map[engine.ReasonCode]bool{
	engine.ReasonDeclaredImmune: true, engine.ReasonDeclaredDoctorAdvisedAgainst: true,
	engine.ReasonDeclaredPostponedUntil: true, engine.ReasonDeclaredDeclined: true,
}

// s5Masked reports whether a has a layer-2, 3, 6 or 7 code of S5, which
// masks a next dose (issue #16 In scope 3).
func s5Masked(a engine.Assessment) bool {
	return slices.ContainsFunc(a.Reasons, func(r engine.Reason) bool {
		switch r.Code {
		case engine.ReasonSuspended, engine.ReasonNotEntered, engine.ReasonForgotChildhood, engine.ReasonDeclaredUnknown:
			return true
		}
		return acknowledgedCodes[r.Code]
	})
}

// onlyStepOneTwoThenOutOfAge reports whether reasons are OUT_OF_AGE alone,
// or step-1 or step-2 reasons followed by OUT_OF_AGE (issue #16 In scope 8),
// either followed by one LIVE_VACCINE_BEFORE_PREGNANCY, which comes after
// the walk's reasons (issue #18 Acceptance criterion 8).
func onlyStepOneTwoThenOutOfAge(reasons []engine.Reason) bool {
	if n := len(reasons); n > 0 && reasons[n-1].Code == engine.ReasonLiveVaccineBeforePregnancy {
		reasons = reasons[:n-1]
	}
	n := len(reasons)
	if n == 0 || reasons[n-1].Code != engine.ReasonOutOfAge {
		return false
	}
	return !slices.ContainsFunc(reasons[:n-1], func(r engine.Reason) bool { return !slices.Contains(recordProblemCodes, r.Code) })
}

func reasonsWith(a engine.Assessment, code engine.ReasonCode) []engine.Reason {
	var out []engine.Reason
	for _, r := range a.Reasons {
		if r.Code == code {
			out = append(out, r)
		}
	}
	return out
}

// checkAssessmentShape checks what every assessment satisfies:
//   - its reasons carry exactly their code's params (variant, the one
//     optional param, only on NOT_ENTERED and FORGOT_CHILDHOOD);
//   - exactly one of bucket and block;
//   - bucket ⚪ only with a blocking reason (informational reasons never
//     make it ⚪ on their own), and a blocking reason makes it ⚪ (SAD §5.3
//     step 10), except under the outOfAge, inPregnancy, acknowledged and
//     infoOnly blocks, which layers 5, 4, 2 and 1 put over masked reasons
//     (issue #28, issue #18, issue #16; notYetScheduled is layer 8 and
//     pregnancyDeferred comes after it);
//   - a next dose unless the series is complete with no booster (COMPLETE
//     without BOOSTER_DUE), the bucket is ⚪ (a ⚪ assessment never carries
//     a next dose, SAD §5.1) or the block is outOfAge, acknowledged,
//     infoOnly, inPregnancy or pregnancyDeferred; so BOOSTER_DUE comes with
//     a next dose unless the result is ⚪ or a block (issue #17);
//   - infoOnly ends with INFO_ONLY and has no seriesUsed, next dose or
//     products; acknowledged ends with an acknowledged DECLARED_* code and
//     has no next dose or products (issue #16); inPregnancy ends with
//     IN_PREGNANCY and pregnancyDeferred with PREGNANCY_DEFERRED, both with
//     no next dose or products (issue #18);
//   - outOfAge has OUT_OF_AGE, no products, and with no seriesUsed (no dose
//     given, Q74; evaluate checks that against the input) only OUT_OF_AGE,
//     or step-1 or step-2 reasons followed by OUT_OF_AGE (layer 5 over a
//     step-1 or step-2 ⚪, issue #16 In scope 8), either followed by one
//     LIVE_VACCINE_BEFORE_PREGNANCY (issue #18 Acceptance criterion 8);
//   - due ≥ earliest, and overdue ≥ due + 7 days, unless a cap reason
//     (DUE_CAPPED_BY_MAX_AGE, SERIES_MAY_NOT_COMPLETE) lowered them: then
//     due ≤ overdue ≤ its lastDay; with BOOSTER_DUE, overdue > due instead
//     (a seasonal booster has no 7-day grace, issue #17);
//   - a cap reason comes with a next dose that is never 🔴 (P3), or in a ⚪
//     from step 4's comparison (with BIRTH_DATE_IMPRECISE), or in the ⚪ of
//     CATCH_UP_ASK_DOCTOR or RULE_CHANGE_PENDING, the two ⚪ of one
//     evaluated date that keep the capped result's reasons as masked
//     reasons (issue #29 Q92, issue #36), or with no next dose when a
//     layer-2, 3, 6 or 7 S5 code masks it (issue #16) or under inPregnancy
//     or pregnancyDeferred (a capped 🟠 or 🟡 whose products are all live
//     is deferred, issue #18); never under outOfAge and never in another ⚪
//     from steps 5–7 alone;
//   - OUT_OF_AGE_UNCERTAIN comes only in a ⚪ or under acknowledged or
//     inPregnancy (so with no next dose), never under outOfAge, only in an
//     estimated assessment (it rests on an imprecise or missing dose date),
//     with its numbers strictly ascending.
func checkAssessmentShape(t testing.TB, name string, a engine.Assessment) {
	t.Helper()
	checkReasonParams(t, a)
	if (a.Bucket == "") == (a.Block == "") {
		t.Fatalf("%s %s: bucket %q, block %q", name, a.Disease, a.Bucket, a.Block)
	}
	outOfAge := a.Block == engine.BlockOutOfAge
	acknowledged, infoOnly := a.Block == engine.BlockAcknowledged, a.Block == engine.BlockInfoOnly
	inPregnancy, deferred := a.Block == engine.BlockInPregnancy, a.Block == engine.BlockPregnancyDeferred
	blocked := slices.ContainsFunc(a.Reasons, func(r engine.Reason) bool { return blockingCodes[r.Code] })
	if a.Bucket == engine.BucketUnknown && !blocked || blocked && a.Bucket != engine.BucketUnknown && !outOfAge && !acknowledged && !infoOnly && !inPregnancy {
		t.Fatalf("%s %s: bucket %q, block %q with reasons %v", name, a.Disease, a.Bucket, a.Block, a.Reasons)
	}
	var last engine.ReasonCode
	if len(a.Reasons) > 0 {
		last = a.Reasons[len(a.Reasons)-1].Code
	}
	if infoOnly && (last != engine.ReasonInfoOnly || a.SeriesUsed != nil || a.NextDose != nil || a.Products != nil) ||
		acknowledged && (!acknowledgedCodes[last] || a.NextDose != nil || a.Products != nil) ||
		inPregnancy && (last != engine.ReasonInPregnancy || a.NextDose != nil || a.Products != nil) ||
		deferred && (last != engine.ReasonPregnancyDeferred || a.NextDose != nil || a.Products != nil) {
		t.Fatalf("%s %s: block %q with seriesUsed %v, nextDose %v, products %v and reasons %v", name, a.Disease, a.Block, a.SeriesUsed, a.NextDose, a.Products, a.Reasons)
	}
	if outOfAge && (!hasCode(a, engine.ReasonOutOfAge) || a.Products != nil ||
		a.SeriesUsed == nil && !onlyStepOneTwoThenOutOfAge(a.Reasons)) {
		t.Fatalf("%s %s: outOfAge with seriesUsed %v, products %v and reasons %v", name, a.Disease, a.SeriesUsed, a.Products, a.Reasons)
	}
	booster := hasCode(a, engine.ReasonBoosterDue)
	noNext := hasCode(a, engine.ReasonComplete) && !booster || a.Bucket == engine.BucketUnknown || outOfAge || acknowledged || infoOnly ||
		inPregnancy || deferred
	if noNext != (a.NextDose == nil) {
		t.Fatalf("%s %s: nextDose %v with bucket %q and reasons %v", name, a.Disease, a.NextDose, a.Bucket, a.Reasons)
	}
	caps := append(reasonsWith(a, engine.ReasonDueCappedByMaxAge), reasonsWith(a, engine.ReasonSeriesMayNotComplete)...)
	switch {
	case len(caps) == 0:
	case outOfAge || a.Bucket == engine.BucketOverdue ||
		a.NextDose == nil && !hasCode(a, engine.ReasonBirthDateImprecise) && !hasCode(a, engine.ReasonCatchUpAskDoctor) &&
			!hasCode(a, engine.ReasonRuleChangePending) && !s5Masked(a) && !inPregnancy && !deferred ||
		a.NextDose != nil && len(caps) > 1:
		t.Fatalf("%s %s: cap reasons %v with bucket %q, block %q, nextDose %v and reasons %v", name, a.Disease, caps, a.Bucket, a.Block, a.NextDose, a.Reasons)
	}
	for _, r := range reasonsWith(a, engine.ReasonOutOfAgeUncertain) {
		if a.Bucket != engine.BucketUnknown && !acknowledged && !inPregnancy || !a.Estimated || !slices.IsSorted(r.Params.Numbers) ||
			len(slices.Compact(slices.Clone(r.Params.Numbers))) != len(r.Params.Numbers) {
			t.Fatalf("%s %s: %v with bucket %q, block %q, estimated %v", name, a.Disease, r, a.Bucket, a.Block, a.Estimated)
		}
	}
	if nd := a.NextDose; nd != nil {
		if nd.Due.Before(nd.Earliest) {
			t.Fatalf("%s %s: due %s before earliest %s", name, a.Disease, nd.Due, nd.Earliest)
		}
		switch {
		case len(caps) > 0:
			if nd.Overdue.Before(nd.Due) || nd.Overdue.After(caps[0].Params.LastDay) {
				t.Fatalf("%s %s: capped due %s and overdue %s, last day %s", name, a.Disease, nd.Due, nd.Overdue, caps[0].Params.LastDay)
			}
		case booster:
			if !nd.Overdue.After(nd.Due) {
				t.Fatalf("%s %s: booster overdue %s not after due %s", name, a.Disease, nd.Overdue, nd.Due)
			}
		case nd.Overdue.Before(nd.Due.AddDays(engine.OverdueGraceDays)):
			t.Fatalf("%s %s: overdue %s before due %s + 7 days", name, a.Disease, nd.Overdue, nd.Due)
		}
	}
}

// TestPropertyNextDoseBounds checks every assessment of random S1 and S2
// inputs (checkAssessmentShape) and P1 for every next dose: for every
// candidate series in seriesUsed with at least k doses, and for some plan of
// it, the earliest allowed date is never before
//   - the minimum age at the later end of the birth-date range, capped at
//     today (SAD §5.7, EQ17), when there is a birth date;
//   - the later (today-capped) end of the latest dose range + the minimum
//     interval, when no record of the disease has a dose number (so the
//     latest dose in walk order is the one with the latest end).
//
// A disease with a validity boundary in (today, earliest] is skipped: its
// earliest date then comes from a later segment, whose minimums can be
// lower than today's (issue #36, Q112 (a)).
func TestPropertyNextDoseBounds(t *testing.T) {
	t.Parallel()
	for _, fx := range fixtures(t) {
		rng := rand.New(rand.NewPCG(11, uint64(len(fx.name))))
		for i := range 2 * propertyRuns {
			in := randomInput(t, rng, fx.snap)
			if i%2 == 0 {
				in = randomDayInput(t, rng, fx.snap)
			}
			out, _ := evaluate(t, fx.engine, in)
			_, birthHi, birthKnown := testPeriod(in.Profile.Birth, in.Today)
			fxo, clean := fx.on(in)
			for _, a := range out.Assessments {
				checkAssessmentShape(t, fx.name, a)
				if a.NextDose == nil || !clean(a.Disease) {
					continue
				}
				nd := *a.NextDose
				if slices.ContainsFunc(boundaries(fx.snap, a.Disease), func(b engine.Date) bool {
					return in.Today.Before(b) && !b.After(nd.Earliest)
				}) {
					continue
				}
				var latest engine.Date
				haveLatest, numbered := false, false
				for _, r := range in.Doses {
					if !slices.Contains(r.Diseases, a.Disease) {
						continue
					}
					numbered = numbered || len(r.DoseNumbers) > 0
					if _, hi, ok := testPeriod(r.Date, in.Today); ok && (!haveLatest || hi.After(latest)) {
						latest, haveLatest = hi, true
					}
				}
				for _, sr := range seriesUsed(t, fxo.snap, a) {
					if len(sr.Plans[0].Doses) < nd.Number {
						continue
					}
					ok := false
					for _, p := range sr.Plans {
						r := p.Doses[nd.Number-1]
						if birthKnown && r.MinAge != nil && nd.Earliest.Before(birthHi.AddSpan(*r.MinAge)) {
							continue
						}
						if !numbered && haveLatest && r.MinInterval != nil && nd.Earliest.Before(latest.AddSpan(*r.MinInterval)) {
							continue
						}
						ok = true
					}
					if !ok {
						t.Fatalf("%s %s: earliest %s violates every plan's minimums of %s for dose %d (input %+v)",
							fx.name, a.Disease, nd.Earliest, sr.ID, nd.Number, in)
					}
				}
			}
		}
	}
}

// TestPropertyNoBirthDateNoAgeCheck (P2): with no birth date, no age-based
// check makes a dose invalid, possibly invalid or after a maximum age (SAD
// §5.7, EQ19, A6; issue #15): no DOSE_AFTER_MAX_AGE, and no reason lists
// minAge, maxAgeStart or maxAgeComplete. Every random input is also
// evaluated with its birth date removed, and so are the near-limit inputs
// of the fixtures with maximum ages.
func TestPropertyNoBirthDateNoAgeCheck(t *testing.T) {
	t.Parallel()
	check := func(fx fixture, in engine.Input) {
		in.Profile.Birth = engine.RecalledDate{Precision: engine.None}
		out, _ := evaluate(t, fx.engine, in)
		for _, a := range out.Assessments {
			checkAssessmentShape(t, fx.name, a)
			if !a.Estimated {
				t.Fatalf("%s %s: no birth date but not estimated", fx.name, a.Disease)
			}
			for _, r := range a.Reasons {
				if r.Code == engine.ReasonDoseAfterMaxAge || slices.ContainsFunc(r.Params.Checks, func(c engine.Check) bool {
					return c == engine.CheckMinAge || c == engine.CheckMaxAgeStart || c == engine.CheckMaxAgeComplete
				}) {
					t.Fatalf("%s %s: no birth date but %s checks an age (input %+v)", fx.name, a.Disease, r.Code, in)
				}
			}
		}
	}
	for _, fx := range fixtures(t) {
		rng := rand.New(rand.NewPCG(19, uint64(len(fx.name))))
		for range propertyRuns {
			check(fx, randomInput(t, rng, fx.snap))
		}
		limits := ageLimits(fx.snap)
		for range len(limits) * propertyRuns / 4 {
			check(fx, nearLimitInput(t, rng, fx.snap, limits))
		}
	}
}

// TestPropertyEstimated: an assessment is estimated iff its result rests on
// an imprecise date, an undated dose or an off-catalog product. Every
// assessment of a day-precise input with no level-4 dose and no dose
// numbers is not estimated unless it has PRODUCT_NOT_IN_CATALOG (EQ14); an
// assessment is estimated when the birth date or a dose record of its
// disease is not day-precise, or when it has implied doses or
// PRODUCT_NOT_IN_CATALOG.
func TestPropertyEstimated(t *testing.T) {
	t.Parallel()
	for _, fx := range fixtures(t) {
		rng := rand.New(rand.NewPCG(23, uint64(len(fx.name))))
		for range propertyRuns {
			in := randomDayInput(t, rng, fx.snap)
			out, _ := evaluate(t, fx.engine, in)
			for _, a := range out.Assessments {
				if notInCatalog := len(reasonsWith(a, engine.ReasonProductNotInCatalog)) > 0; a.Estimated != notInCatalog {
					t.Fatalf("%s %s: day-precise input gives estimated %v with reasons %v", fx.name, a.Disease, a.Estimated, a.Reasons)
				}
			}
			in = randomInput(t, rng, fx.snap)
			out, _ = evaluate(t, fx.engine, in)
			for _, a := range out.Assessments {
				want := in.Profile.Birth.Precision != engine.Day || len(reasonsWith(a, engine.ReasonImpliedEarlierDoses)) > 0 ||
					len(reasonsWith(a, engine.ReasonProductNotInCatalog)) > 0
				for _, r := range in.Doses {
					want = want || (slices.Contains(r.Diseases, a.Disease) && r.Date.Precision != engine.Day)
				}
				if want && !a.Estimated {
					t.Fatalf("%s %s: imprecise input but not estimated (input %+v)", fx.name, a.Disease, in)
				}
			}
		}
	}
}

// invalidDoses lists the dose and position of each DOSE_INVALID and
// DOSE_AFTER_MAX_AGE reason, once each: the doses the result does not count
// (issue #15, "dose and position"). The code and checks are left out: a
// dose that is not counted drops its possible checks (Q62), so narrowing its
// date can turn a hidden possible check into a definite one, adding a check
// or a DOSE_INVALID next to its DOSE_AFTER_MAX_AGE.
func invalidDoses(a engine.Assessment) []string {
	var out []string
	for _, r := range a.Reasons {
		if r.Code == engine.ReasonDoseInvalid || r.Code == engine.ReasonDoseAfterMaxAge {
			if k := fmt.Sprintf("%s#%d", r.Params.Dose, r.Params.Number); !slices.Contains(out, k) {
				out = append(out, k)
			}
		}
	}
	return out
}

// disagreeingIn returns the records of disease whose DOSE_AFTER_MAX_AGE a
// maximum-age disagreement drops in the result of any of the inputs
// (engine.DisagreeingRecords).
func disagreeingIn(t testing.TB, e *engine.Engine, disease string, ins ...engine.Input) map[string]bool {
	t.Helper()
	q := map[string]bool{}
	for _, in := range ins {
		recs, err := engine.DisagreeingRecords(e, in)
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range recs[disease] {
			q[id] = true
		}
	}
	return q
}

// symmetricDifference returns the keys in exactly one of the sorted lists a
// and b.
func symmetricDifference(a, b []string) []string {
	var out []string
	for _, k := range a {
		if !slices.Contains(b, k) {
			out = append(out, k)
		}
	}
	for _, k := range b {
		if !slices.Contains(a, k) {
			out = append(out, k)
		}
	}
	return out
}

// recordOf returns the record ID of an uncountedKeys key.
func recordOf(k string) string {
	id, _, _ := strings.Cut(k, "#")
	return id
}

// uncountedKeys is invalidDoses for the narrowing property: dose and
// position, except that an unnumbered level-4 record is keyed by its ID
// alone. Such a record that fills no gap floats and has no position (SAD
// §5.3 step 5): when no placement fits, the last one by ID is named with the
// number of the position that fails when every floating dose goes after the
// last dated dose (issue #15 In scope 4), and narrowing a dated range can
// change which position that is (a possible failure hidden on the named
// dose, Q62) without changing which records are counted.
func uncountedKeys(a engine.Assessment, in engine.Input) []string {
	floating := map[string]bool{}
	for _, r := range in.Doses {
		if r.Date.Precision == engine.Unknown && r.DoseNumbers[a.Disease] == 0 {
			floating[r.ID] = true
		}
	}
	var out []string
	for _, r := range a.Reasons {
		if r.Code != engine.ReasonDoseInvalid && r.Code != engine.ReasonDoseAfterMaxAge {
			continue
		}
		k := fmt.Sprintf("%s#%d", r.Params.Dose, r.Params.Number)
		if floating[r.Params.Dose] {
			k = r.Params.Dose
		}
		if !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}

// extraDoseIDs returns the IDs of in's records that are extra doses of
// disease on s (SAD §5.3 step 2; issue #17 In scope 5): an extraDose rule of
// the disease in effect on in.Today lists the record's product, the birth
// date is known, the record is dated, and its later, today-capped end is
// before the earliest birth date + maxAgeAtDose. An extra dose does not
// count toward the series, so it is uncounted although no reason names it.
func extraDoseIDs(s *ruleset.Snapshot, in engine.Input, disease string) map[string]bool {
	birthLo, _, ok := testPeriod(in.Profile.Birth, in.Today)
	if !ok {
		return nil
	}
	out := map[string]bool{}
	for _, rl := range s.Rules {
		if rl.Kind != ruleset.RuleExtraDose || rl.Disease != disease || rl.MaxAgeAtDose == nil ||
			!inEffect(ruleset.Series{ValidFrom: rl.ValidFrom, ValidTo: rl.ValidTo}, in.Today) {
			continue
		}
		for _, r := range in.Doses {
			if r.Product == nil || !slices.Contains(r.Diseases, disease) || !slices.Contains(rl.Products, *r.Product) {
				continue
			}
			if _, hi, ok := testPeriod(r.Date, in.Today); ok && hi.Before(birthLo.AddSpan(*rl.MaxAgeAtDose)) {
				out[r.ID] = true
			}
		}
	}
	return out
}

// productDisagreement reports whether a has CHECK_PRODUCT_NAME or
// MIXED_PRODUCTS, which name no dose.
func productDisagreement(a engine.Assessment) bool {
	return hasCode(a, engine.ReasonCheckProductName) || hasCode(a, engine.ReasonMixedProducts)
}

// bracketed reports whether some series of the disease has a start-age
// bracket. Only then can a narrower date choose another series by bracket
// (Q44): without brackets the S3b bracket choice keeps every candidate, so a
// seriesUsed change under narrowing would be a candidate-selection bug.
// The narrowing properties pass today's segment (snapshotOn), the one
// today's candidates come from (issue #36 In scope 4).
func bracketed(s *ruleset.Snapshot, disease string) bool {
	return slices.ContainsFunc(s.Series, func(sr ruleset.Series) bool { return sr.Disease == disease && sr.StartAge != nil })
}

// visible is how an assessment shows: its bucket or block.
func visible(a engine.Assessment) string { return string(a.Bucket) + string(a.Block) }

// TestPropertyNarrowingBirthDate: narrowing a month- or year-precision birth
// date to a day inside its (today-capped) range never turns a ✅, 🟡 or
// notYetScheduled result into 🔴 or 🟠 (issue #13), when the narrowed result
// has the same seriesUsed as the wide one or the disease has no dose (issue
// #23, Q44 and its extension, SAD §5.7).
//   - With doses given, the wide result is computed at both ends of the
//     range under one set of candidates, and for fixed series steps 5–9 are
//     monotone in the birth date between them; a narrower birth date can
//     choose another start-age bracket, with other dates. The skip applies
//     only to diseases with start-age brackets (see bracketed); for the
//     others the clause is checked whatever seriesUsed does, as in S3a.
//   - With no dose given, the birth range is split wherever the start-age
//     choice changes and both ends of every sub-range are compared (SAD
//     §5.3 step 4), so a calm wide result means every day of the range is
//     calm, whichever bracket it chooses: the clause has no skip.
//
// Half the inputs drop every dose and take a month- or year-precision birth
// date; half of those move today to 0–199 days after a bracket's max is
// reached at the older birth end, where the birth range crosses a bracket
// change. On minimal-start-age-gap-late the count of the F1 shape (PR #27:
// the birth ends choose different brackets, the latest birth date is calm,
// the wide result is ⚪ BIRTH_DATE_IMPRECISE and the narrowed day is 🟠 or
// 🔴) guards against the generator no longer reaching it.
//
// Since S4c (issue #29 Q107) a second clause covers the validity of the
// doses given: narrowing the birth date never counts a record that the
// wide result does not count. Every uncountedKeys entry of the wide result
// is in the narrowed one, when the narrowed result has the same seriesUsed
// and the wide result is not outOfAge (two outOfAge ends agree on the
// block alone, whatever their masked reasons), has no
// BIRTH_DATE_IMPRECISE (the ends disagree, so a birth date between may
// count what one end does not) and no DOSE_POSSIBLY_INVALID (a possible
// failure may narrow either way). On a windowed fixture this is what keeps
// a version from making a dose definitely invalid when some birth date of
// the range counts it, and a counter fails the test when no windowed input
// reaches the clause.
//
// Since S6 (issue #17 In scope 5) a narrower birth date can make a record
// certainly an extra dose, which step 2 removes: it is then not counted
// either, though no reason names it, so a wide entry whose record is an
// extra dose of the narrowed input (extraDoseIDs) passes the clause.
func TestPropertyNarrowingBirthDate(t *testing.T) {
	t.Parallel()
	calm := map[string]bool{string(engine.BucketComplete): true, string(engine.BucketUpcoming): true, string(engine.BlockNotYetScheduled): true}
	validity := 0
	for _, fx := range fixtures(t) {
		rng := rand.New(rand.NewPCG(29, uint64(len(fx.name))))
		maxes := bracketMaxes(fx.snap)
		f1 := 0
		for i := range propertyRuns {
			in := randomInput(t, rng, fx.snap)
			if i%2 == 1 {
				in = noDoseImprecise(rng, in, maxes, 200)
			}
			lo, hi, ok := testPeriod(in.Profile.Birth, in.Today)
			if !ok || lo == hi {
				continue
			}
			wide, _ := evaluate(t, fx.engine, in)
			narrow := cloneInput(in)
			narrow.Profile.Birth = engine.RecalledDate{Value: lo.AddDays(rng.IntN(daysBetween(lo, hi) + 1)).String(), Precision: engine.Day}
			got, _ := evaluate(t, fx.engine, narrow)
			for j, a := range wide.Assessments {
				b := got.Assessments[j]
				hasDose := slices.ContainsFunc(in.Doses, func(r engine.DoseRecord) bool { return slices.Contains(r.Diseases, a.Disease) })
				if hasDose && bracketed(snapshotOn(fx.snap, in.Today), a.Disease) && !slices.Equal(a.SeriesUsed, b.SeriesUsed) {
					continue // Q44: another bracket, other dates
				}
				alarming := b.Bucket == engine.BucketOverdue || b.Bucket == engine.BucketDue
				if fx.name == "minimal-start-age-gap-late" && !hasDose && alarming && hasCode(a, engine.ReasonBirthDateImprecise) &&
					!slices.Equal(noDoseChoice(fx.snap, a.Disease, lo, in.Today), noDoseChoice(fx.snap, a.Disease, hi, in.Today)) {
					latest := cloneInput(in)
					latest.Profile.Birth = engine.RecalledDate{Value: hi.String(), Precision: engine.Day}
					if out, _ := evaluate(t, fx.engine, latest); calm[visible(out.Assessments[j])] {
						f1++
					}
				}
				if calm[visible(a)] && alarming {
					t.Fatalf("%s %s: birth %v gives %s, narrowed to %s gives %s\nwide   %+v\nnarrow %+v\ninput  %+v",
						fx.name, a.Disease, in.Profile.Birth, visible(a), narrow.Profile.Birth.Value, visible(b), a, b, in)
				}
				if hasDose && slices.Equal(a.SeriesUsed, b.SeriesUsed) && a.Block != engine.BlockOutOfAge &&
					!hasCode(a, engine.ReasonBirthDateImprecise) && !hasCode(a, engine.ReasonDosePossiblyInvalid) {
					if windowed(fx.snap) {
						validity++
					}
					wideKeys, narrowKeys := uncountedKeys(a, in), uncountedKeys(b, narrow)
					extra := extraDoseIDs(fx.snap, narrow, a.Disease)
					for _, k := range wideKeys {
						if id, _, _ := strings.Cut(k, "#"); !slices.Contains(narrowKeys, k) && !extra[id] {
							t.Fatalf("%s %s: birth %v does not count %s, narrowed to %s counts it\nwide   %+v\nnarrow %+v\ninput  %+v",
								fx.name, a.Disease, in.Profile.Birth, k, narrow.Profile.Birth.Value, a, b, in)
						}
					}
				}
			}
		}
		if fx.name == "minimal-start-age-gap-late" && f1 == 0 {
			t.Errorf("%s: no random input reached the F1 shape", fx.name)
		}
	}
	t.Logf("%d windowed inputs reached the validity clause", validity)
	if validity == 0 {
		t.Fatal("no windowed input reached the validity clause")
	}
}

// bracketMaxes returns the startAge max of every series of s that has one.
func bracketMaxes(s *ruleset.Snapshot) []ruleset.Span {
	var out []ruleset.Span
	for _, sr := range s.Series {
		if sr.StartAge != nil && sr.StartAge.Max != nil {
			out = append(out, *sr.StartAge.Max)
		}
	}
	return out
}

// noDoseImprecise drops every dose of in and cuts a day-precise birth date
// to its month or, half the time, its year. When maxes is not empty, half
// the time it then moves today to the older birth end + a random max + 0 to
// window−1 days: a bracket has just closed at the older end and may still be
// open at the later one, so the birth range crosses a start-age change.
func noDoseImprecise(rng *rand.Rand, in engine.Input, maxes []ruleset.Span, window int) engine.Input {
	in.Doses = []engine.DoseRecord{}
	if b, err := engine.ParseDate(in.Profile.Birth.Value); err == nil && in.Profile.Birth.Precision == engine.Day {
		in.Profile.Birth = engine.RecalledDate{Value: b.String()[:7], Precision: engine.Month}
		if rng.IntN(2) == 0 {
			in.Profile.Birth = engine.RecalledDate{Value: b.String()[:4], Precision: engine.Year}
		}
	}
	if lo, _, ok := testPeriod(in.Profile.Birth, in.Today); ok && len(maxes) > 0 && rng.IntN(2) == 0 {
		in.Today = lo.AddSpan(maxes[rng.IntN(len(maxes))]).AddDays(rng.IntN(window))
	}
	return in
}

// TestPropertyNarrowingDoseDate: narrowing a month- or year-precision dose
// date to a day inside its (today-capped) range, with a day-precise birth
// date. A narrower range can be later than safe for the next dose, since the
// next dose counts from the later end of the wide range (F04.2), so the
// issue's property is checked in the two forms that hold for dose ranges:
//   - validity is monotone: when the wide result has its doses placed (no
//     OVERLAPPING_ESTIMATED_DATES or NUMBERING_CONFLICT, which narrowing can
//     resolve) and no DOSE_POSSIBLY_INVALID, the narrowed result has
//     DOSE_INVALID for the same doses and positions (a check failed at one
//     end only can join its checks) and no DOSE_POSSIBLY_INVALID, unless it is
//     ⚪ NUMBERING_CONFLICT: an overlap resolved by user numbers can turn
//     out to contradict the narrowed time order;
//   - when neither result is ⚪ and the next dose number is the same, the
//     narrowed due and overdue dates are never later than the wide ones,
//     and neither is the earliest date when every candidate series has one
//     plan. (With alternative plans the earliest date comes from the
//     earliest-due plan, A7, and that plan can change.)
//
// Both clauses are checked only when the narrowed result has the same
// seriesUsed as the wide one (issue #23, Q44 and its extension, SAD §5.7): a
// narrower dose range can match fewer start-age brackets, and the
// most-doses rule then selects another series (TestNarrowingChangesBracket
// pins both kinds of change). The skip applies only to diseases with
// start-age brackets (see bracketed). For the others the test keeps S3a's
// stronger check: the candidates do not depend on the birth date, and on
// dose dates only through the placement (issue #14), so the date clause
// fails when seriesUsed differs and the validity clause has no guard.
//
// Since S4a (issue #15) the validity clause also covers maximum ages: the
// doses not counted (DOSE_INVALID and DOSE_AFTER_MAX_AGE, by dose and
// position; uncountedKeys) and the presence of CHECK_PRODUCT_NAME or
// MIXED_PRODUCTS stay the same. A wide result with a DOSE_POSSIBLY_INVALID,
// minimum or maximum, is skipped as before: a possible failure may narrow to
// a definite one. Two readings of #15 are reported to the owner, each pinned
// by a test:
//   - an unnumbered level-4 record has no position of its own, so it is
//     keyed by its ID (TestNarrowingNamedFloatingDoseShape);
//   - a record whose DOSE_AFTER_MAX_AGE a disagreement drops (Q52) can show
//     a new DOSE_INVALID when a possible check hidden on it (Q62) narrows to
//     a definite one, with the same disagreement. Only such a record's
//     entries may change (engine.DisagreeingRecords,
//     TestNarrowingDisagreeingRecordShape).
//
// The near-limit inputs of the fixtures with maximum ages run the same
// check.
//
// Since S4b (issue #28) step 7 also gives CHECK_PRODUCT_NAME and
// MIXED_PRODUCTS when one candidate is out of age and another is not, from
// F, which counts from the latest dose's R.Hi: narrowing that dose can move
// F earlier and end the disagreement (the wide result is the more cautious
// ⚪). So the validity clause compares the step-5 disagreements only
// (engine.DisagreeingRecords). The date clause skips a pair where a result
// has a cap reason and a candidate has a later dose with minIntervalFromFirst:
// C_c,k measures it from dose 1's R.Hi, so narrowing dose 1 can move the
// last allowed day, and the capped dates, later. No fixture has both yet.
//
// Since the owner decision of 2026-11-24 (PR #31), a certain outOfAge is
// judged from the earliest possible dose dates, so a third clause holds: a
// wide outOfAge with doses given stays outOfAge when narrowed, with the
// same seriesUsed and its doses placed. A random day seldom undoes it, and
// the fixtures' near-limit inputs seldom have an imprecise dose near the
// limit, so those inputs and impreciseNearLimitInputs also narrow every
// imprecise dose of the disease to its earliest day at once
// (checkNarrowingToEarliest). A wide ⚪ OUT_OF_AGE_UNCERTAIN that this
// leaves without outOfAge is an input that certainty judged from R.Hi
// called outOfAge, so the clause would fail on it: at least one must be
// reached, or the clause does not guard the rule.
func TestPropertyNarrowingDoseDate(t *testing.T) {
	t.Parallel()
	guarded := 0
	for _, fx := range fixtures(t) {
		rng := rand.New(rand.NewPCG(31, uint64(len(fx.name))))
		for range propertyRuns {
			checkNarrowingDoseDate(t, fx, rng, randomInput(t, rng, fx.snap))
		}
		limits := ageLimits(fx.snap)
		for range len(limits) * propertyRuns / 2 {
			in := nearLimitInput(t, rng, fx.snap, limits)
			checkNarrowingDoseDate(t, fx, rng, in)
			guarded += checkNarrowingToEarliest(t, fx, in)
		}
	}
	impreciseNearLimitInputs(t, 37, 2*propertyRuns, func(fx fixture, in engine.Input) {
		guarded += checkNarrowingToEarliest(t, fx, in)
	})
	t.Logf("%d wide OUT_OF_AGE_UNCERTAIN results in age at the earliest dates", guarded)
	if guarded == 0 {
		t.Fatal("no wide OUT_OF_AGE_UNCERTAIN was in age at the earliest dates: the outOfAge clause does not guard certainty from R.Lo")
	}
}

// checkNarrowingToEarliest narrows, for each disease with doses that is
// outOfAge or ⚪ OUT_OF_AGE_UNCERTAIN, every imprecise dose of that disease
// to its earliest day (R.Lo, not before birth) at once. An outOfAge must
// stay outOfAge when the narrowed result has the same seriesUsed and no
// step-1 or step-2 reason. It returns how many OUT_OF_AGE_UNCERTAIN results
// the narrowing left without outOfAge under the same conditions.
func checkNarrowingToEarliest(t *testing.T, fx fixture, in engine.Input) int {
	t.Helper()
	if in.Profile.Birth.Precision != engine.Day {
		return 0
	}
	birth := mustDate(t, in.Profile.Birth.Value)
	wide, _ := evaluate(t, fx.engine, in)
	guarded := 0
	for j, a := range wide.Assessments {
		uncertain := hasCode(a, engine.ReasonOutOfAgeUncertain)
		if a.SeriesUsed == nil || a.Block != engine.BlockOutOfAge && !uncertain || hasRecordProblem(a) {
			continue
		}
		narrow, moved := cloneInput(in), false
		for i, r := range in.Doses {
			lo, hi, ok := testPeriod(r.Date, in.Today)
			if !ok || lo == hi || !slices.Contains(r.Diseases, a.Disease) {
				continue
			}
			if lo = maxOf(lo, birth); !lo.After(hi) {
				narrow.Doses[i].Date, moved = engine.RecalledDate{Value: lo.String(), Precision: engine.Day}, true
			}
		}
		if !moved {
			continue
		}
		got, _ := evaluate(t, fx.engine, narrow)
		b := got.Assessments[j]
		if !slices.Equal(a.SeriesUsed, b.SeriesUsed) || hasRecordProblem(b) || b.Block == engine.BlockOutOfAge {
			continue
		}
		if !uncertain {
			t.Fatalf("%s %s: narrowing every dose to its earliest day undid outOfAge\nwide   %+v\nnarrow %+v\ninput  %+v", fx.name, a.Disease, a, b, in)
		}
		guarded++
	}
	return guarded
}

// checkNarrowingDoseDate narrows one imprecise dose date of in to a random
// day inside it and checks TestPropertyNarrowingDoseDate's clauses. It
// reports whether in had a dose to narrow.
func checkNarrowingDoseDate(t *testing.T, fx fixture, rng *rand.Rand, in engine.Input) bool {
	t.Helper()
	if in.Profile.Birth.Precision != engine.Day {
		return false
	}
	var wideDoses []int
	for i, r := range in.Doses {
		if lo, hi, ok := testPeriod(r.Date, in.Today); ok && lo != hi {
			wideDoses = append(wideDoses, i)
		}
	}
	if len(wideDoses) == 0 {
		return false
	}
	wide, _ := evaluate(t, fx.engine, in)
	narrow := cloneInput(in)
	i := wideDoses[rng.IntN(len(wideDoses))]
	lo, hi, _ := testPeriod(in.Doses[i].Date, in.Today)
	// A day before birth would be a record problem, not a narrower date.
	lo = slices.MaxFunc([]engine.Date{lo, mustDate(t, in.Profile.Birth.Value)}, engine.Date.Compare)
	if lo.After(hi) {
		return false
	}
	narrow.Doses[i].Date = engine.RecalledDate{Value: lo.AddDays(rng.IntN(daysBetween(lo, hi) + 1)).String(), Precision: engine.Day}
	got, _ := evaluate(t, fx.engine, narrow)
	for j, a := range wide.Assessments {
		b := got.Assessments[j]
		sameSeries := slices.Equal(a.SeriesUsed, b.SeriesUsed)
		if bracketed(snapshotOn(fx.snap, in.Today), a.Disease) && !sameSeries {
			continue // Q44: another bracket
		}
		placed := len(reasonsWith(a, engine.ReasonOverlappingEstimatedDates)) == 0 && len(reasonsWith(a, engine.ReasonNumberingConflict)) == 0 &&
			len(reasonsWith(b, engine.ReasonNumberingConflict)) == 0
		if placed && len(reasonsWith(a, engine.ReasonDosePossiblyInvalid)) == 0 {
			ia, ib := uncountedKeys(a, in), uncountedKeys(b, in)
			da, db := len(disagreeingIn(t, fx.engine, a.Disease, in)) > 0, len(disagreeingIn(t, fx.engine, a.Disease, narrow)) > 0
			same := slices.Equal(ia, ib) && da == db
			if !same && da == db {
				// Known exception (Q52 with Q62, reported to the owner;
				// TestNarrowingDisagreeingRecordShape): a record whose
				// DOSE_AFTER_MAX_AGE a disagreement drops shows no reason
				// from the candidate that does not count it, so a possible
				// check hidden there can narrow to a definite one. Only
				// that record's entries may change.
				q := disagreeingIn(t, fx.engine, a.Disease, in, narrow)
				same = !slices.ContainsFunc(symmetricDifference(ia, ib), func(k string) bool { return !q[recordOf(k)] })
			}
			if !same || len(reasonsWith(b, engine.ReasonDosePossiblyInvalid)) > 0 {
				t.Fatalf("%s %s: narrowing %s to %s changed validity\nwide   %+v\nnarrow %+v\ninput  %+v",
					fx.name, a.Disease, in.Doses[i].Date.Value, narrow.Doses[i].Date.Value, a, b, in)
			}
		}
		// Certain outOfAge is judged from the earliest possible dose dates
		// (owner 2026-11-24), so a narrower date never undoes it.
		if a.Block == engine.BlockOutOfAge && a.SeriesUsed != nil && sameSeries && placed && b.Block != engine.BlockOutOfAge {
			t.Fatalf("%s %s: narrowing %s to %s undid outOfAge\nwide   %+v\nnarrow %+v\ninput  %+v",
				fx.name, a.Disease, in.Doses[i].Date.Value, narrow.Doses[i].Date.Value, a, b, in)
		}
		if a.NextDose == nil || b.NextDose == nil || a.NextDose.Number != b.NextDose.Number {
			continue
		}
		wn, nn := *a.NextDose, *b.NextDose
		if (isCapped(a) || isCapped(b)) && slices.ContainsFunc(seriesUsed(t, fx.snap, a), hasFromFirst) {
			continue
		}
		onePlan := !slices.ContainsFunc(seriesUsed(t, fx.snap, a), func(sr ruleset.Series) bool { return len(sr.Plans) > 1 })
		if !sameSeries || nn.Due.After(wn.Due) || nn.Overdue.After(wn.Overdue) ||
			(onePlan && nn.Earliest.After(wn.Earliest)) {
			t.Fatalf("%s %s: narrowing %s to %s moved a date later or changed seriesUsed\nwide   %+v %v\nnarrow %+v %v",
				fx.name, a.Disease, in.Doses[i].Date.Value, narrow.Doses[i].Date.Value, wn, a.SeriesUsed, nn, b.SeriesUsed)
		}
	}
	return true
}

// TestNarrowingFloatingDoseShapes pins two inputs the narrowing property
// missed at 400 runs: an unnumbered level-4 dose that fits among the dated
// doses only at the late end of an imprecise neighbour's range. The wide
// result must carry DOSE_POSSIBLY_INVALID (⚪, not ✅) whenever some day
// inside that range makes a dose DOSE_INVALID, or the narrowing property
// (SAD §5.7) fails for that day.
func TestNarrowingFloatingDoseShapes(t *testing.T) {
	t.Parallel()
	ptr := func(s string) *string { return &s }
	cases := []struct {
		fixture, disease, today, birth, month, narrow string
		product                                       *string
	}{
		// Rotarix: the level-4 dose fits as dose 1 only when r1 is on or
		// after birth + 6w + 4w = 2022-12-20; r1 + 4w is after today.
		{"illustrative-products", "rota", "2022-12-24", "2022-10-11", "2022-12", "2022-12-11", ptr("rotarix")},
		// The same shape with one series and no products (S2).
		{"illustrative-vn", "measles", "2025-11-24", "2025-01-11", "2025-11", "2025-11-05", nil},
	}
	for _, c := range cases {
		t.Run(c.fixture+"/"+c.disease, func(t *testing.T) {
			t.Parallel()
			e := loadEngine(t, c.fixture)
			in := engine.Input{
				Today:   mustDate(t, c.today),
				Profile: engine.Profile{Birth: engine.RecalledDate{Value: c.birth, Precision: engine.Day}},
				Doses: []engine.DoseRecord{
					{ID: "r1", Diseases: []string{c.disease}, Date: engine.RecalledDate{Value: c.month, Precision: engine.Month}, Product: c.product},
					{ID: "r5", Diseases: []string{c.disease}, Date: engine.RecalledDate{Precision: engine.Unknown}, Product: c.product},
				},
			}
			wide, _ := evaluate(t, e, in)
			narrow := cloneInput(in)
			narrow.Doses[0].Date = engine.RecalledDate{Value: c.narrow, Precision: engine.Day}
			got, _ := evaluate(t, e, narrow)
			a, b := wide.Assessments[0], got.Assessments[0]
			if a.Disease != c.disease {
				a, b = wide.Assessments[1], got.Assessments[1]
			}
			if len(invalidDoses(b)) > 0 && !hasCode(a, engine.ReasonDosePossiblyInvalid) {
				t.Fatalf("narrowing %s to %s made %v DOSE_INVALID, but the wide result has no DOSE_POSSIBLY_INVALID\nwide   %+v\nnarrow %+v",
					c.month, c.narrow, invalidDoses(b), a, b)
			}
			if a.Bucket == engine.BucketComplete {
				t.Fatalf("wide result is ✅ although a day inside %s makes a dose invalid: %+v", c.month, a)
			}
		})
	}
}

// TestFloatingDoseWideMatchesEveryDay checks both directions for one
// unnumbered level-4 dose beside an imprecise dated dose (SAD §5.3 step 5,
// §5.7): the wide result has DOSE_POSSIBLY_INVALID exactly when some day
// inside the range leaves no placement, that is when narrowing the range
// to that day makes a dose DOSE_INVALID. The narrowing property checks
// only that the wide result is not missing the reason; this also checks
// that it is not added when two placements that each fit at one end
// together cover every day.
func TestFloatingDoseWideMatchesEveryDay(t *testing.T) {
	t.Parallel()
	e := loadEngine(t, "minimal-single")
	cases := []struct {
		birth, value string
		precision    engine.Precision
		from, to     string // the todays tried, every third day
	}{
		{"2026-01-01", "2026-03", engine.Month, "2026-03-20", "2026-05-10"},
		{"2025-12-01", "2026", engine.Year, "2026-02-01", "2026-04-30"},
	}
	for _, c := range cases {
		for today := mustDate(t, c.from); !today.After(mustDate(t, c.to)); today = today.AddDays(3) {
			in := engine.Input{
				Today:   today,
				Profile: engine.Profile{Birth: engine.RecalledDate{Value: c.birth, Precision: engine.Day}},
				Doses: []engine.DoseRecord{
					{ID: "r1", Diseases: []string{"single"}, Date: engine.RecalledDate{Value: c.value, Precision: c.precision}},
					{ID: "r5", Diseases: []string{"single"}, Date: engine.RecalledDate{Precision: engine.Unknown}},
				},
			}
			wide, _ := evaluate(t, e, in)
			period, _, err := in.Doses[0].Date.Period()
			if err != nil {
				t.Fatal(err)
			}
			gap := ""
			for d := period.Lo; !d.After(minDateOf(period.Hi, today)) && gap == ""; d = d.AddDays(1) {
				narrow := cloneInput(in)
				narrow.Doses[0].Date = engine.RecalledDate{Value: d.String(), Precision: engine.Day}
				got, _ := evaluate(t, e, narrow)
				if len(invalidDoses(got.Assessments[0])) > 0 {
					gap = d.String()
				}
			}
			a := wide.Assessments[0]
			if possibly := hasCode(a, engine.ReasonDosePossiblyInvalid); possibly != (gap != "") {
				t.Errorf("r1 %s, today %s: DOSE_POSSIBLY_INVALID %v, but the first day leaving no placement is %q\nwide %+v",
					c.value, today, possibly, gap, a)
			}
		}
	}
}

func minDateOf(a, b engine.Date) engine.Date {
	if b.Before(a) {
		return b
	}
	return a
}

// TestPropertyDoseOnEarliestDateCounts: a dose given on a date the result
// shows never fails a minimum check (no new DOSE_INVALID, and no
// DOSE_POSSIBLY_INVALID listing minAge, minInterval or minIntervalFromFirst
// on it), and unless a maximum age questions it (maxAgeQuestioned) it is
// counted (the next dose number rises or the series completes). With no
// dose of the disease, a day before today skips every clause when the dose
// reaches a bracket outside today's no-dose choice and fails its dose-1
// minAge in every plan (reachedBracketSkip, issue #40, Q113 (a)). Since S4b
// the next dose is emitted only when it can still be given (issue #28), so
// a maximum age no longer questions the new dose; the "counted" clause
// skips a next dose with SERIES_MAY_NOT_COMPLETE, after which dose k+1 can
// be past every limit (outOfAge). It uses day-precise inputs: with a
// month-precision dose, a new exact dose can overlap its range and make the
// order unknown.
// Since S4d (issue #36) the shown dates are checked across later validity
// segments: the new dose is given on the earliest, due and overdue dates
// and on each validity boundary of the disease in (earliest, overdue], the
// after-input's today advancing to that day if later, with each product
// the assessment offers in turn (no product when it offers none). This
// limits the candidates because a dose with no product adds every series of the
// disease, and its earliest date can be before the minimums of a series
// that was not a candidate (issue #14). A DOSE_AFTER_MAX_AGE, or a
// DOSE_POSSIBLY_INVALID listing a maximum age, on the new dose fails too: a
// result with a next dose has no blocking reason, so no maximum-age reason
// (maxAgeQuestioned), and a capped result's shown days end at its lastDay,
// by which the dose meets its maximum ages (issue #36 Guarantee). The one
// exemption is the known gap tracked separately (PR #45 Q121; SAD §5.7,
// §17 item 13; knownGapQ121): with no dose of the disease given, a failure
// that only the own maximum age of a later start-age bracket of the group,
// whose floor is after the evaluation date, explains. S4d does not
// guarantee that case, and no property claims it.
// When the disease had no dose, the new dose can select another start-age
// bracket of the same product group (its age at dose 1 is that of the
// day, which can be years before today), so only product groups are
// compared then (issue #23). When a boundary lies in (today, day], the
// "no new candidate" clause is skipped: the after-result's candidates come
// from the later segment, whose tiers can differ by design. It is also
// skipped for a no-dose input that offers no product when today's segment
// holds a non-retired product group with no series in the no-dose choice
// (noDoseChoice): a group with no bracket open at the age today, which a
// dose with no product on an earlier day brings back through A5 (issue #36
// In scope 4). Neither this skip nor the reached-bracket skip may fire on
// a windowless fixture.
// The random inputs rarely reach a maximum age, so the property also runs
// on day-precise near-limit inputs (nearLimitDayInput), and some of their
// next doses must be capped (DUE_CAPPED_BY_MAX_AGE, SERIES_MAY_NOT_COMPLETE)
// or take the maximum-age skip, or the clauses are never tried at a
// maximum age. Since S4c (issue #29) a result with the new dose that is
// caught up (CATCH_UP_ASK_DOCTOR its only blocking reason) counts it, and
// since S4d so does one whose only blocking reason is RULE_CHANGE_PENDING
// (a later segment the new dose's own history crosses).
// Since S6 (issue #17) a booster next dose (BOOSTER_DUE) is judged on
// today's segment only, with no later run (In scope 4 and 7), so the
// "counted" clause skips a booster day with a boundary in (today, day]:
// the after-result comes from the later segment, which may have no series.
func TestPropertyDoseOnEarliestDateCounts(t *testing.T) {
	t.Parallel()
	var total earliestCounts
	for _, fx := range fixtures(t) {
		counts := doseOnEarliestDateLoop(t, fx)
		t.Logf("%s: %+v", fx.name, counts)
		if !windowed(fx.snap) {
			if counts.reached > 0 {
				t.Errorf("%s: the reached-bracket skip fired on a windowless fixture (%d times)", fx.name, counts.reached)
			}
			if counts.groupSkips > 0 {
				t.Errorf("%s: the no-dose skip for a group with no open bracket fired on a windowless fixture (%d times)", fx.name, counts.groupSkips)
			}
		}
		total.add(counts)
	}
	if total.atMaxAge == 0 {
		t.Fatal("no near-limit input put a dose on the earliest date of a capped next dose or at a maximum age: the property is vacuous there")
	}
}

type earliestCounts struct{ atMaxAge, reached, groupSkips int }

func (c *earliestCounts) add(other earliestCounts) {
	c.atMaxAge += other.atMaxAge
	c.reached += other.reached
	c.groupSkips += other.groupSkips
}

func doseOnEarliestDateLoop(t *testing.T, fx fixture) earliestCounts {
	t.Helper()
	var counts earliestCounts
	rng := rand.New(rand.NewPCG(13, uint64(len(fx.name))))
	for range propertyRuns {
		counts.add(checkDoseOnEarliestDate(t, fx, randomDayInput(t, rng, fx.snap)))
	}
	// The maximum-age counter checks coverage from the near-limit inputs.
	counts.atMaxAge = 0
	limits := ageLimits(fx.snap)
	rng = rand.New(rand.NewPCG(53, uint64(len(fx.name))))
	for range len(limits) * propertyRuns {
		counts.add(checkDoseOnEarliestDate(t, fx, nearLimitDayInput(t, rng, fx.snap, limits)))
	}
	return counts
}

// checkDoseOnEarliestDate checks TestPropertyDoseOnEarliestDateCounts's
// clauses on one day-precise input, on every shown day and offered product
// (checkDoseOnShownDay). It counts capped next doses and results questioned
// by a maximum age, and counts both kinds of start-age skips separately.
func checkDoseOnEarliestDate(t *testing.T, fx fixture, in engine.Input) earliestCounts {
	t.Helper()
	var counts earliestCounts
	out, _ := evaluate(t, fx.engine, in)
	for i, a := range out.Assessments {
		if a.NextDose == nil {
			continue
		}
		if isCapped(a) {
			counts.atMaxAge++
		}
		nd := *a.NextDose
		days := []engine.Date{nd.Earliest, nd.Due, nd.Overdue}
		for _, b := range boundaries(fx.snap, a.Disease) {
			if nd.Earliest.Before(b) && !b.After(nd.Overdue) {
				days = append(days, b)
			}
		}
		slices.SortFunc(days, engine.Date.Compare)
		products := []*string{nil}
		if len(a.Products) > 0 {
			products = nil
			for j := range a.Products {
				products = append(products, &a.Products[j])
			}
		}
		for _, day := range slices.Compact(days) {
			for _, p := range products {
				counts.add(checkDoseOnShownDay(t, fx, in, i, a, day, p))
			}
		}
	}
	return counts
}

// checkDoseOnShownDay gives assessment i of in (a, with a next dose) a new
// dose of product p (nil for none) on day and checks the clauses of
// TestPropertyDoseOnEarliestDateCounts on the result. The reached-bracket
// skip is decided before evaluating the new dose. The group skip applies
// only to the candidate clause, and a questioned maximum age is counted
// separately.
func checkDoseOnShownDay(t *testing.T, fx fixture, in engine.Input, i int, a engine.Assessment, day engine.Date, p *string) earliestCounts {
	t.Helper()
	if reachedBracketSkip(fx, in, a.Disease, day, p) {
		return earliestCounts{reached: 1}
	}
	next := cloneInput(in)
	next.Today = slices.MaxFunc([]engine.Date{in.Today, day}, engine.Date.Compare)
	rec := engine.DoseRecord{
		ID:       "zz-on-shown",
		Diseases: []string{a.Disease},
		Date:     engine.RecalledDate{Value: day.String(), Precision: engine.Day},
		Product:  p,
	}
	next.Doses = append(next.Doses, rec)
	after, _ := evaluate(t, fx.engine, next)
	b := after.Assessments[i]
	fail := func(msg string) {
		t.Helper()
		product := "no product"
		if p != nil {
			product = *p
		}
		t.Fatalf("%s %s: a dose of %s on the shown day %s (next dose %+v) %s:\nbefore %+v\nafter  %+v\ninput %+v",
			fx.name, a.Disease, product, day, *a.NextDose, msg, a, b, in)
	}
	if !reflect.DeepEqual(reasonsWith(b, engine.ReasonDoseInvalid), reasonsWith(a, engine.ReasonDoseInvalid)) {
		fail("changed DOSE_INVALID")
	}
	gap := func(c engine.Check) bool { return knownGapQ121(fx, in, b, day, c) }
	for _, r := range reasonsWith(b, engine.ReasonDoseAfterMaxAge) {
		if r.Params.Dose == rec.ID && (len(r.Params.Checks) == 0 || slices.ContainsFunc(r.Params.Checks, func(c engine.Check) bool { return !gap(c) })) {
			fail("is after a maximum age")
		}
	}
	for _, r := range reasonsWith(b, engine.ReasonDosePossiblyInvalid) {
		if r.Params.Dose != rec.ID {
			continue
		}
		for _, c := range r.Params.Checks {
			switch c {
			case engine.CheckMinAge, engine.CheckMinInterval, engine.CheckMinIntervalFromFirst:
				fail("may fail a minimum")
			case engine.CheckMaxAgeStart, engine.CheckMaxAgeComplete:
				if !gap(c) {
					fail("may be after a maximum age")
				}
			}
		}
	}
	// Before S4b's cap, E could be at or past a maximum age (issue #15):
	// the new dose was then after it, possibly after it, or questioned by
	// the candidates, so the "no new candidate" and "counted" clauses skip
	// those results. Since S4b a next dose is emitted only when it can
	// still be given (issue #28), so this is a guard.
	if maxAgeQuestioned(b) {
		return earliestCounts{atMaxAge: 1}
	}
	if hasCode(a, engine.ReasonSeriesMayNotComplete) {
		return earliestCounts{}
	}
	hadDose := slices.ContainsFunc(in.Doses, func(r engine.DoseRecord) bool { return slices.Contains(r.Diseases, a.Disease) })
	key := func(id string) string {
		if hadDose {
			return id
		}
		return productGroup(t, fx.snap, a.Disease, id)
	}
	crosses := slices.ContainsFunc(boundaries(fx.snap, a.Disease), func(bd engine.Date) bool {
		return in.Today.Before(bd) && !bd.After(day)
	})
	groupSkip := !crosses && !hadDose && len(a.Products) == 0 && groupNotChosen(t, fx, in, a.Disease)
	if !crosses && !groupSkip {
		var before []string
		for _, id := range a.SeriesUsed {
			before = append(before, key(id))
		}
		for _, id := range b.SeriesUsed {
			if !slices.Contains(before, key(id)) {
				fail(fmt.Sprintf("added candidate %s", id))
			}
		}
	}
	// A caught-up result has no next dose; the dose counted when its only
	// blocking reason is CATCH_UP_ASK_DOCTOR (S4c, issue #29) or
	// RULE_CHANGE_PENDING (S4d, issue #36).
	pending := (hasCode(b, engine.ReasonCatchUpAskDoctor) || hasCode(b, engine.ReasonRuleChangePending)) &&
		!slices.ContainsFunc(b.Reasons, func(r engine.Reason) bool {
			return blockingCodes[r.Code] && r.Code != engine.ReasonCatchUpAskDoctor && r.Code != engine.ReasonRuleChangePending
		})
	completed := len(reasonsWith(b, engine.ReasonComplete)) > 0
	// A booster next dose is judged on today's segment only: no later run
	// applies to it (issue #17 In scope 4 and 7, bypass Default), so a day
	// past a boundary can lie in a segment with no series in effect.
	booster := crosses && hasCode(a, engine.ReasonBoosterDue)
	if !completed && !pending && !booster && (b.NextDose == nil || b.NextDose.Number != a.NextDose.Number+1) {
		fail("was not counted")
	}
	if groupSkip {
		return earliestCounts{groupSkips: 1}
	}
	return earliestCounts{}
}

// reachedBracketSkip reports whether a first dose before today lands in
// the reach of a series outside today's no-dose choice and fails its
// minimum age in every plan (issue #40, Q113 (a)). A2 chooses the tier
// from the new dose's product, and step 3 chooses the bracket from the
// age on the dose day. The input and today's snapshot decide the skip.
func reachedBracketSkip(fx fixture, in engine.Input, disease string, day engine.Date, p *string) bool {
	if !day.Before(in.Today) || in.Profile.Birth.Precision != engine.Day || slices.ContainsFunc(in.Doses, func(r engine.DoseRecord) bool {
		return slices.Contains(r.Diseases, disease)
	}) {
		return false
	}
	b, _, ok := testPeriod(in.Profile.Birth, in.Today)
	if !ok {
		return false
	}
	seg := snapshotOn(fx.snap, in.Today)
	chosen := noDoseChoice(seg, disease, b, in.Today)
	groups := make(map[string][]ruleset.Series)
	for _, sr := range seg.Series {
		if sr.Disease == disease {
			group := ""
			if sr.Product != nil {
				group = *sr.Product
			}
			groups[group] = append(groups[group], sr)
		}
	}
	if p != nil && !slices.ContainsFunc(seg.Products, func(pr ruleset.Product) bool {
		return pr.ID == *p && pr.Retired
	}) {
		if own := groups[*p]; len(own) > 0 {
			groups = map[string][]ruleset.Series{*p: own}
		} else if generic := groups[""]; len(generic) > 0 {
			groups = map[string][]ruleset.Series{"": generic}
		}
	}
	for _, group := range groups {
		sr := reachAt(group, b, day)
		if !slices.Contains(chosen, sr.ID) && !slices.ContainsFunc(sr.Plans, func(pl ruleset.Plan) bool {
			minAge := pl.Doses[0].MinAge
			return minAge == nil || !b.AddSpan(*minAge).After(day)
		}) {
			return true
		}
	}
	return false
}

// reachAt reads the group's bracket order by min (SAD §5.3 step 3, Q33).
// Each reach starts at the previous max, or at birth for the first
// bracket, so a gap belongs to the bracket above it. A lone unbracketed
// series holds every age, and past all reaches the last bracket is kept.
func reachAt(group []ruleset.Series, b, day engine.Date) ruleset.Series {
	ordered := slices.Clone(group)
	slices.SortStableFunc(ordered, func(a, c ruleset.Series) int {
		if a.StartAge == nil || c.StartAge == nil {
			return 0
		}
		return b.AddSpan(a.StartAge.Min).Compare(b.AddSpan(c.StartAge.Min))
	})
	for _, sr := range ordered {
		if sr.StartAge == nil || sr.StartAge.Max == nil || day.Before(b.AddSpan(*sr.StartAge.Max)) {
			return sr
		}
	}
	return ordered[len(ordered)-1]
}

// knownGapQ121 reports whether check c, a maximum age that the dose added
// on day fails or may fail (b, the result with it), is the known gap tracked
// separately (PR #45 Q121; SAD §17 item 13): with no dose of the disease
// given, the no-dose choice reads the brackets open at the evaluation date
// of the segment that holds day (today, or the latest boundary in (today,
// day], a boundary on day included), so the maximum ages of a bracket of
// the same group whose reach starts after that date are never read, though
// a dose on day falls in its reach.
//
// It holds when the input has no dose of the disease, some series of b is a
// bracket whose own maximum age of c's kind (maxAgeStart or
// maxAgeComplete) a dose on day fails for some birth date in the range (day
// at or past the earlier end + that age; maximum ages are exclusive), and
// every series of b that a dose on day can fail on c is such a bracket with
// its floor (bracketFloor: the previous bracket's max in its group, among
// the series of that segment), from the later end of the birth range, after
// that evaluation date. The reasons name no series, and a dose with no
// product can have candidates in several groups, so any other series that
// can fail c makes the failure a possible cap regression, not the gap.
//
// The group's last bracket max is never exempt: every bracket of the group
// reads it as its start limit, the chosen one included, so a failure of it
// is a real cap regression; for maxAgeStart no series of b may fail it,
// even one whose own max is later. The first bracket of a group has no
// floor and is never exempt either: A5 picks it while no bracket is open
// yet, and a failure of its own maximum ages is a real cap regression. No
// property claims the exempt case.
func knownGapQ121(fx fixture, in engine.Input, b engine.Assessment, day engine.Date, c engine.Check) bool {
	if slices.ContainsFunc(in.Doses, func(r engine.DoseRecord) bool { return slices.Contains(r.Diseases, b.Disease) }) {
		return false
	}
	lo, hi, ok := testPeriod(in.Profile.Birth, in.Today)
	if !ok {
		return false
	}
	eval := in.Today
	for _, bd := range boundaries(fx.snap, b.Disease) {
		if in.Today.Before(bd) && !bd.After(day) && bd.After(eval) {
			eval = bd
		}
	}
	seg := snapshotOn(fx.snap, eval)
	fails := func(m *ruleset.Span) bool { return m != nil && !day.Before(lo.AddSpan(*m)) }
	gap := false
	for _, id := range b.SeriesUsed {
		sr := seriesByID(fx.snap, id)
		own := sr.MaxAgeComplete
		if c == engine.CheckMaxAgeStart {
			if fails(groupLastMax(seg, sr)) {
				return false
			}
			own = sr.MaxAgeStart
		}
		if !fails(own) {
			continue
		}
		if floor, ok := bracketFloor(seg, sr, hi); !ok || !hi.AddSpan(floor).After(eval) {
			return false
		}
		gap = true
	}
	return gap
}

// bracketFloor returns the floor of sr's start-age bracket for birth date
// b: the max of the bracket right below it (the largest min below sr's) in
// its product group ("" generic) among seg's series. ok is false when sr has
// no bracket or is the first bracket of its group.
func bracketFloor(seg *ruleset.Snapshot, sr ruleset.Series, b engine.Date) (floor ruleset.Span, ok bool) {
	if sr.StartAge == nil {
		return ruleset.Span{}, false
	}
	group := func(o ruleset.Series) string {
		if o.Product == nil {
			return ""
		}
		return *o.Product
	}
	var below *ruleset.StartAge
	for _, o := range seg.Series {
		if o.Disease != sr.Disease || group(o) != group(sr) || o.StartAge == nil || o.StartAge.Max == nil ||
			!b.AddSpan(o.StartAge.Min).Before(b.AddSpan(sr.StartAge.Min)) {
			continue
		}
		if below == nil || b.AddSpan(below.Min).Before(b.AddSpan(o.StartAge.Min)) {
			below = o.StartAge
		}
	}
	if below == nil {
		return ruleset.Span{}, false
	}
	return *below.Max, true
}

// TestKnownGapQ121Scope pins knownGapQ121's scope (PR #45 Q121, SAD §5.3
// step 7 "Known gap"): a bracket's own maximum age of the failing kind,
// read against its floor, not its min, at the evaluation date of the
// segment that holds the dose day. Generic brackets of disease q, one dose
// each (minAge P9Y due birth + P9Y), birth 2000-05-27, no dose, unless
// stated.
//
// Fixture own, windowless: a [9y, 15y) with maxAgeStart P14Y and b2 [15y,
// —) with maxAgeStart P186M. Today 2003-01-23, the dose added on 2016-05-27:
//   - b2, maxAgeStart: its floor is a's max, 15y, and 2015-05-27 is after
//     today → exempt. maxAgeComplete: b2 has none of its own → not exempt.
//   - a is the first bracket, with no floor → not exempt, though its min
//     (2009-05-27) is after today: a failure of a's own maximum ages is a
//     real cap regression, not the gap.
//   - b2 with today 2015-05-27: the floor is not after it → not exempt; with
//     today 2015-05-26 → exempt.
//   - b2 with a dose of q given → not exempt.
//
// Fixture group, windowless: a [9y, 15y) and b2 [15y, 20y), neither with a
// maximum age of its own, so the group's last bracket max, 20y, is the only
// one, and today's chosen bracket a reads it (S = 2020-05-26). A dose on
// 2020-05-27 is DOSE_AFTER_MAX_AGE{maxAgeStart} under b2 (C3 picks the
// bracket with the latest max) → not exempt: the failure is the group max,
// a cap today's result already applies.
//
// Fixtures groupown and grouplate, windowless: as group, but b2 has a
// maxAgeStart of its own, P186M (15.5y) and P25Y. Today 2003-01-23:
//   - groupown, dose on 2016-05-27: only b2's own max (2015-11-27) fails,
//     not the group max (2020-05-27) → exempt.
//   - groupown and grouplate, dose on 2020-05-27: the group max fails too,
//     and it is the limit today's chosen bracket a reads → not exempt,
//     though b2 has a maximum age of its own and its floor is after today.
//
// Fixture cross, windowless: a and b2 as in own, and products x and y with
// one series each and no bracket, px with maxAgeStart P15Y and py with
// P20Y. A dose with no product can have candidates in several groups, and
// DOSE_AFTER_MAX_AGE names no series. Today 2003-01-23, dose on
// 2016-05-27, maxAgeStart:
//   - b2 and px: px's own max (2015-05-27) fails too, a real cap regression
//     the gap does not explain → not exempt.
//   - b2 and py: only b2's own max fails → exempt.
//   - a and b2 (own): a, the first bracket, fails its own max → not exempt.
//
// Fixture windowed: a as in own; b2 until 2016-06-01 and b2v (the same
// bracket with maxAgeStart P187M) from then. Today 2015-05-01:
//   - b2v, dose on 2016-06-27: the segment that holds the day starts at
//     2016-06-01, which is not before b2v's floor (2015-05-27), so the run at
//     B chose and read b2v → not exempt. The same with the dose on B itself.
//   - b2, dose on 2016-05-27: today's segment holds the day, its own max
//     (2015-11-27) fails, and the floor is after today → exempt. A dose on
//     2015-05-31 fails no maximum age of b2 → not exempt.
func TestKnownGapQ121Scope(t *testing.T) {
	t.Parallel()
	one := func(id, maxStart string) ruleset.Series {
		return qSeries(t, id, "", maxStart, "", []ruleset.DoseRule{rule(t, "P9Y", "", "", ruleset.FromBirth, "P9Y")})
	}
	scope := map[string]fixture{
		"own": {name: "q121-own", snap: oneDiseaseSnapshot(nil,
			ws(t, one("a", "P14Y"), "", "", "P9Y", "P15Y"),
			ws(t, one("b2", "P186M"), "", "", "P15Y", ""),
		)},
		"group": {name: "q121-group", snap: oneDiseaseSnapshot(nil,
			ws(t, one("a", ""), "", "", "P9Y", "P15Y"),
			ws(t, one("b2", ""), "", "", "P15Y", "P20Y"),
		)},
		"groupown": {name: "q121-groupown", snap: oneDiseaseSnapshot(nil,
			ws(t, one("a", ""), "", "", "P9Y", "P15Y"),
			ws(t, one("b2", "P186M"), "", "", "P15Y", "P20Y"),
		)},
		"grouplate": {name: "q121-grouplate", snap: oneDiseaseSnapshot(nil,
			ws(t, one("a", ""), "", "", "P9Y", "P15Y"),
			ws(t, one("b2", "P25Y"), "", "", "P15Y", "P20Y"),
		)},
		"cross": {name: "q121-cross", snap: oneDiseaseSnapshot([]string{"x", "y"},
			ws(t, one("a", "P14Y"), "", "", "P9Y", "P15Y"),
			ws(t, one("b2", "P186M"), "", "", "P15Y", ""),
			qSeries(t, "px", "x", "P15Y", "", []ruleset.DoseRule{rule(t, "P9Y", "", "", ruleset.FromBirth, "P9Y")}),
			qSeries(t, "py", "y", "P20Y", "", []ruleset.DoseRule{rule(t, "P9Y", "", "", ruleset.FromBirth, "P9Y")}),
		)},
		"windowed": {name: "q121-windowed", snap: oneDiseaseSnapshot(nil,
			ws(t, one("a", "P14Y"), "", "", "P9Y", "P15Y"),
			ws(t, one("b2", "P186M"), "", "2016-06-01", "P15Y", ""),
			ws(t, one("b2v", "P187M"), "2016-06-01", "", "P15Y", ""),
		)},
	}
	start, complete := engine.CheckMaxAgeStart, engine.CheckMaxAgeComplete
	for _, c := range []struct {
		fixture, series, today, day string
		check                       engine.Check
		doses                       []engine.DoseRecord
		want                        bool
	}{
		{"own", "b2", "2003-01-23", "2016-05-27", start, nil, true},
		{"own", "b2", "2003-01-23", "2016-05-27", complete, nil, false},
		{"own", "a", "2003-01-23", "2016-05-27", start, nil, false},
		{"own", "b2", "2015-05-27", "2016-05-27", start, nil, false},
		{"own", "b2", "2015-05-26", "2016-05-27", start, nil, true},
		{"own", "b2", "2003-01-23", "2016-05-27", start, []engine.DoseRecord{qDose("r1", "2002-01-01")}, false},
		{"group", "b2", "2003-01-23", "2020-05-27", start, nil, false},
		{"groupown", "b2", "2003-01-23", "2016-05-27", start, nil, true},
		{"groupown", "b2", "2003-01-23", "2020-05-27", start, nil, false},
		{"grouplate", "b2", "2003-01-23", "2020-05-27", start, nil, false},
		{"cross", "b2 px", "2003-01-23", "2016-05-27", start, nil, false},
		{"cross", "b2 py", "2003-01-23", "2016-05-27", start, nil, true},
		{"own", "a b2", "2003-01-23", "2016-05-27", start, nil, false},
		{"windowed", "b2v", "2015-05-01", "2016-06-27", start, nil, false},
		{"windowed", "b2v", "2015-05-01", "2016-06-01", start, nil, false},
		{"windowed", "b2", "2015-05-01", "2016-05-27", start, nil, true},
		{"windowed", "b2", "2015-05-01", "2015-05-31", start, nil, false},
	} {
		in := engine.Input{Today: mustDate(t, c.today), Profile: engine.Profile{Birth: dayDate("2000-05-27")}, Doses: c.doses}
		b := engine.Assessment{Disease: "q", SeriesUsed: strings.Fields(c.series)}
		if got := knownGapQ121(scope[c.fixture], in, b, mustDate(t, c.day), c.check); got != c.want {
			t.Errorf("knownGapQ121 on %s for %s %s, today %s, dose on %s, doses %v = %v, want %v",
				c.fixture, c.series, c.check, c.today, c.day, c.doses, got, c.want)
		}
	}
}

// groupNotChosen reports whether, with no dose of the disease, today's
// segment holds a non-retired product group ("" generic) with no series in
// the no-dose choice at the birth date on today (issue #36 In scope 4): A5
// dropped it because no bracket of it is open at the age today. The main
// property counts the skip and checks that it never fires on a windowless
// fixture.
func groupNotChosen(t *testing.T, fx fixture, in engine.Input, disease string) bool {
	t.Helper()
	b, _, ok := testPeriod(in.Profile.Birth, in.Today)
	if !ok {
		return false
	}
	on := snapshotOn(fx.snap, in.Today)
	chosen := map[string]bool{}
	for _, id := range noDoseChoice(on, disease, b, in.Today) {
		chosen[productGroup(t, fx.snap, disease, id)] = true
	}
	for _, sr := range on.Series {
		if sr.Disease != disease || chosen[productGroup(t, fx.snap, disease, sr.ID)] ||
			sr.Product != nil && slices.ContainsFunc(on.Products, func(p ruleset.Product) bool { return p.ID == *sr.Product && p.Retired }) {
			continue
		}
		return true
	}
	return false
}

// maxAgeQuestioned reports whether a has a maximum-age reason:
// DOSE_AFTER_MAX_AGE, a DOSE_POSSIBLY_INVALID listing a maximum age,
// CHECK_PRODUCT_NAME or MIXED_PRODUCTS.
func maxAgeQuestioned(a engine.Assessment) bool {
	return slices.ContainsFunc(a.Reasons, func(r engine.Reason) bool {
		switch r.Code {
		case engine.ReasonDoseAfterMaxAge, engine.ReasonCheckProductName, engine.ReasonMixedProducts:
			return true
		case engine.ReasonDosePossiblyInvalid:
			return slices.Contains(r.Params.Checks, engine.CheckMaxAgeStart) || slices.Contains(r.Params.Checks, engine.CheckMaxAgeComplete)
		}
		return false
	})
}

// productGroup names the product group of a series of the disease: its
// product, or "" for a generic series.
func productGroup(t testing.TB, s *ruleset.Snapshot, disease, id string) string {
	t.Helper()
	sr := seriesUsed(t, s, engine.Assessment{Disease: disease, SeriesUsed: []string{id}})[0]
	if sr.Product == nil {
		return ""
	}
	return *sr.Product
}

// TestPropertyDeterministic: the output bytes do not depend on the order of
// dose records, diseases within a record, declarations or suspensions, or
// on a repeated suspension. Repeated evaluation gives the same bytes, and
// neither the input nor the snapshot is modified. randomProfileInput draws
// the profile context, and rule suspensions are added here (issue #40, E17).
func TestPropertyDeterministic(t *testing.T) {
	t.Parallel()
	var multipleDeclarations, repeatedSuspensions, knownRuleSuspensions, pregnancy int
	for _, fx := range fixtures(t) {
		rng := rand.New(rand.NewPCG(17, uint64(len(fx.name))))
		snapBefore := cloneSnapshot(fx.snap)
		for range propertyRuns {
			in, _ := randomProfileInput(t, rng, fx)
			for range rng.IntN(3) {
				id := unknownSuspensionID
				if len(fx.snap.Rules) > 0 && rng.IntN(10) != 0 {
					id = fx.snap.Rules[rng.IntN(len(fx.snap.Rules))].ID
				}
				in.Suspensions = append(in.Suspensions, engine.Suspension{Kind: engine.SuspendRule, ID: id})
			}
			if len(in.Declarations) >= 2 {
				multipleDeclarations++
			}
			for _, s := range in.Suspensions {
				if s.Kind == engine.SuspendRule && slices.ContainsFunc(fx.snap.Rules, func(r ruleset.Rule) bool { return r.ID == s.ID }) {
					knownRuleSuspensions++
				}
			}
			if in.Profile.Pregnancy != nil {
				pregnancy++
			}
			orig := cloneProfileInput(in)
			_, first := evaluate(t, fx.engine, in)
			_, again := evaluate(t, fx.engine, in)
			if !bytes.Equal(first, again) {
				t.Fatalf("%s: two evaluations differ:\n%s\n%s", fx.name, first, again)
			}
			if !reflect.DeepEqual(in, orig) {
				t.Fatalf("%s: Evaluate modified its input", fx.name)
			}
			shuffled := cloneProfileInput(in)
			rng.Shuffle(len(shuffled.Declarations), func(i, j int) {
				shuffled.Declarations[i], shuffled.Declarations[j] = shuffled.Declarations[j], shuffled.Declarations[i]
			})
			if len(shuffled.Suspensions) > 0 {
				shuffled.Suspensions = append(shuffled.Suspensions, shuffled.Suspensions[rng.IntN(len(shuffled.Suspensions))])
			}
			rng.Shuffle(len(shuffled.Suspensions), func(i, j int) {
				shuffled.Suspensions[i], shuffled.Suspensions[j] = shuffled.Suspensions[j], shuffled.Suspensions[i]
			})
			rng.Shuffle(len(shuffled.Doses), func(i, j int) { shuffled.Doses[i], shuffled.Doses[j] = shuffled.Doses[j], shuffled.Doses[i] })
			for _, r := range shuffled.Doses {
				rng.Shuffle(len(r.Diseases), func(i, j int) { r.Diseases[i], r.Diseases[j] = r.Diseases[j], r.Diseases[i] })
			}
			for i, s := range shuffled.Suspensions {
				if slices.Contains(shuffled.Suspensions[:i], s) {
					repeatedSuspensions++
					break
				}
			}
			if _, b := evaluate(t, fx.engine, shuffled); !bytes.Equal(first, b) {
				t.Fatalf("%s: input order or a repeated suspension changed the output:\n%s\n%s", fx.name, first, b)
			}
		}
		if !reflect.DeepEqual(fx.snap, snapBefore) {
			t.Fatalf("%s: the snapshot was modified", fx.name)
		}
	}
	if multipleDeclarations == 0 {
		t.Error("no input had two or more declarations")
	}
	if repeatedSuspensions == 0 {
		t.Error("no shuffled input had a repeated suspension")
	}
	if knownRuleSuspensions == 0 {
		t.Error("no rule suspension named a rule of the snapshot")
	}
	if pregnancy == 0 {
		t.Error("no input had a pregnancy flag")
	}
}

// hasCode reports whether a has a reason with code c.
func hasCode(a engine.Assessment, c engine.ReasonCode) bool { return len(reasonsWith(a, c)) > 0 }

// isCapped reports whether a has a cap reason (issue #28): its due and
// overdue dates may have been lowered to a last allowed day.
func isCapped(a engine.Assessment) bool {
	return hasCode(a, engine.ReasonDueCappedByMaxAge) || hasCode(a, engine.ReasonSeriesMayNotComplete)
}

// hasFromFirst reports whether some dose of sr has minIntervalFromFirst.
func hasFromFirst(sr ruleset.Series) bool {
	return slices.ContainsFunc(sr.Plans, func(p ruleset.Plan) bool {
		return slices.ContainsFunc(p.Doses, func(r ruleset.DoseRule) bool { return r.MinIntervalFromFirst != nil })
	})
}

// checkCandidates checks the S3a members of an assessment (issue #14):
//   - seriesUsed, when present, is not empty and names series of the
//     disease without repeats, in rule-set order;
//   - SAFEST_SERIES appears iff seriesUsed has two or more series, at most
//     once, and its candidates are seriesUsed with each series' product
//     (omitted for a generic series); with no seriesUsed there is neither.
//     With no dose given and a birth date, seriesUsed is the later end's
//     choice after A3's removal (noDoseOracle, Q40; issue #28 In scope 1),
//     and the birth range can cross start-age changes, which split it into
//     sub-ranges with one choice each (issue #23, PR #27). Only in a ⚪
//     BIRTH_DATE_IMPRECISE whose ends chose different lists does each
//     evaluated date keep its own SAFEST_SERIES (A8): one per run of
//     evaluated dates (the sub-range ends) with the same choice of two or
//     more series, from the latest to the oldest, without repeats, so
//     seriesUsed may have one series, or none when the later end has no
//     candidate left, while a SAFEST_SERIES is present. Ends that chose the
//     same list, or agree on a result that is not ⚪, keep the rule above;
//   - with no dose given, outOfAge has neither seriesUsed nor SAFEST_SERIES
//     (with doses given it keeps both, Q74);
//   - products present ⇒ nextDose present, and products are non-retired
//     catalog products that list the disease, in snapshot order without
//     repeats;
//   - with no dose of the disease, seriesUsed holds no series of a retired
//     product unless no series of a non-retired product (or generic) can
//     be started at the later end of the birth-date range, or every one
//     that can is removed by A3 (Q38, Q50 (b), Q72).
func checkCandidates(t testing.TB, fx fixture, in engine.Input, a engine.Assessment) {
	t.Helper()
	s := fx.snap
	fail := func(format string, args ...any) {
		t.Helper()
		t.Fatalf("%s %s: "+format+"\nassessment %+v\ninput %+v", append(append([]any{fx.name, a.Disease}, args...), a, in)...)
	}
	if a.SeriesUsed != nil && len(a.SeriesUsed) == 0 {
		fail("empty seriesUsed")
	}
	used := seriesUsed(t, s, a)
	index := func(sr ruleset.Series) int {
		return slices.IndexFunc(s.Series, func(x ruleset.Series) bool { return x.ID == sr.ID })
	}
	for i := 1; i < len(used); i++ {
		if index(used[i-1]) >= index(used[i]) {
			fail("seriesUsed %v is not in rule-set order without repeats", a.SeriesUsed)
		}
	}
	safest := reasonsWith(a, engine.ReasonSafestSeries)
	hasDose := slices.ContainsFunc(in.Doses, func(r engine.DoseRecord) bool { return slices.Contains(r.Diseases, a.Disease) })
	refs := func(used []ruleset.Series) []engine.SeriesRef {
		var out []engine.SeriesRef
		for _, sr := range used {
			ref := engine.SeriesRef{Series: sr.ID}
			if sr.Product != nil {
				ref.Product = *sr.Product
			}
			out = append(out, ref)
		}
		return out
	}
	differ := false // no dose, and the birth ends chose different lists
	if lo, hi, ok := testPeriod(in.Profile.Birth, in.Today); ok && !hasDose {
		o := noDoseOracle{s: s, disease: a.Disease, lo: lo, today: in.Today}
		loEnd, _ := o.choice(lo)
		hiEnd, _ := o.choice(hi)
		if !slices.Equal(a.SeriesUsed, hiEnd) && (len(a.SeriesUsed) > 0 || len(hiEnd) > 0) {
			fail("no dose: seriesUsed %v, want the later end's choice %v", a.SeriesUsed, hiEnd)
		}
		if differ = !slices.Equal(loEnd, hiEnd); differ && hasCode(a, engine.ReasonBirthDateImprecise) {
			// The evaluated dates are the ends of the sub-ranges where the
			// raw choice is fixed, latest first.
			var points []engine.Date
			for b := hi; !b.Before(lo); b = b.AddDays(-1) {
				switch {
				case b == hi || b == lo:
					points = append(points, b)
				case !slices.Equal(o.raw(b), o.raw(b.AddDays(1))) || !slices.Equal(o.raw(b), o.raw(b.AddDays(-1))):
					points = append(points, b)
				}
			}
			var runs [][]string // each run's choice, latest first
			for _, b := range points {
				if c, _ := o.choice(b); len(runs) == 0 || !slices.Equal(c, runs[len(runs)-1]) {
					runs = append(runs, c)
				}
			}
			var want [][]engine.SeriesRef
			for _, run := range runs {
				ref := refs(seriesUsed(t, s, engine.Assessment{Disease: a.Disease, SeriesUsed: run}))
				if len(run) >= 2 && !slices.ContainsFunc(want, func(w []engine.SeriesRef) bool { return slices.Equal(w, ref) }) {
					want = append(want, ref)
				}
			}
			var got [][]engine.SeriesRef
			for _, r := range safest {
				got = append(got, r.Params.Candidates)
			}
			if !reflect.DeepEqual(got, want) {
				fail("⚪ across start-age changes, the runs chose %v (latest first): SAFEST_SERIES %v, want %v", runs, got, want)
			}
		}
	}
	switch {
	case a.Block == engine.BlockOutOfAge && !hasDose && (a.SeriesUsed != nil || len(safest) > 0):
		fail("outOfAge with seriesUsed %v and %d SAFEST_SERIES", a.SeriesUsed, len(safest))
	case differ && hasCode(a, engine.ReasonBirthDateImprecise):
		// Checked above against each end's choice.
	case len(used) < 2 && len(safest) > 0:
		fail("SAFEST_SERIES with seriesUsed %v", a.SeriesUsed)
	case len(used) >= 2 && len(safest) != 1:
		fail("seriesUsed %v with %d SAFEST_SERIES reasons", a.SeriesUsed, len(safest))
	case len(used) >= 2:
		if want := refs(used); !slices.Equal(safest[0].Params.Candidates, want) {
			fail("SAFEST_SERIES candidates %v, want %v", safest[0].Params.Candidates, want)
		}
	}
	if len(a.Products) > 0 && a.NextDose == nil {
		fail("products %v without nextDose", a.Products)
	}
	last := -1
	for _, id := range a.Products {
		i := slices.IndexFunc(s.Products, func(p ruleset.Product) bool { return p.ID == id })
		if i < 0 || s.Products[i].Retired || !slices.Contains(s.Products[i].Diseases, a.Disease) || i <= last {
			fail("products %v: %q is not a non-retired product of the disease in snapshot order", a.Products, id)
		}
		last = i
	}
	retired := func(sr ruleset.Series) bool {
		return sr.Product != nil && slices.ContainsFunc(s.Products, func(p ruleset.Product) bool { return p.ID == *sr.Product && p.Retired })
	}
	if birthLo, birthHi, ok := testPeriod(in.Profile.Birth, in.Today); ok && !hasDose {
		o := noDoseOracle{s: s, disease: a.Disease, lo: birthLo, today: in.Today}
		var open []string
		for _, sr := range s.Series {
			if sr.Disease == a.Disease && !retired(sr) && bracketOpen(sr, birthHi, in.Today) {
				open = append(open, sr.ID)
			}
		}
		kept, _ := o.filter(o.raw(birthHi), birthHi, o.subStart(birthHi))
		openOther := len(open) > 0 && slices.ContainsFunc(kept, func(id string) bool { return slices.Contains(open, id) })
		if openOther && slices.ContainsFunc(used, retired) {
			fail("no dose, but seriesUsed %v has a retired product's series", a.SeriesUsed)
		}
	}
}

// bracketOpen reports whether a person born on b can still start series sr
// on today: no startAge, no max, or b + max after today (EQ10).
func bracketOpen(sr ruleset.Series, b, today engine.Date) bool {
	return sr.StartAge == nil || sr.StartAge.Max == nil || b.AddSpan(*sr.StartAge.Max).After(today)
}

// noDoseChoice returns the IDs of the series chosen at birth end b on today
// when no dose of the disease is given (issue #23 In scope 5), computed from
// the snapshot with Date.AddSpan alone: from the series of non-retired
// products (every series of the disease when none is left, Q38), each
// product group keeps its first bracket by min that is still open at b
// (bracketOpen: the bracket the age falls in, the next one above a gap, or
// the earliest one, EQ10, A5, Q33). When no group keeps one, the choice is
// redone over every series of the disease (Q50 (b)). In rule-set order; empty
// means outOfAge (Q24).
func noDoseChoice(s *ruleset.Snapshot, disease string, b, today engine.Date) []string {
	retired := func(sr ruleset.Series) bool {
		return sr.Product != nil && slices.ContainsFunc(s.Products, func(p ruleset.Product) bool { return p.ID == *sr.Product && p.Retired })
	}
	choose := func(keep func(ruleset.Series) bool) []string {
		first := map[string]int{} // product group ("" generic) → index of its chosen series
		for i, sr := range s.Series {
			if sr.Disease != disease || !keep(sr) || !bracketOpen(sr, b, today) {
				continue
			}
			g := ""
			if sr.Product != nil {
				g = *sr.Product
			}
			if j, ok := first[g]; !ok || (sr.StartAge != nil && b.AddSpan(sr.StartAge.Min).Before(b.AddSpan(s.Series[j].StartAge.Min))) {
				first[g] = i
			}
		}
		var out []string
		for i, sr := range s.Series {
			if slices.Contains(slices.Collect(maps.Values(first)), i) {
				out = append(out, sr.ID)
			}
		}
		return out
	}
	keep := func(sr ruleset.Series) bool { return !retired(sr) }
	if !slices.ContainsFunc(s.Series, func(sr ruleset.Series) bool { return sr.Disease == disease && keep(sr) }) {
		keep = func(ruleset.Series) bool { return true }
	}
	if c := choose(keep); len(c) > 0 {
		return c
	}
	return choose(func(ruleset.Series) bool { return true })
}

// TestPropertyCandidates runs checkCandidates on random inputs.
func TestPropertyCandidates(t *testing.T) {
	t.Parallel()
	for _, fx := range fixtures(t) {
		rng := rand.New(rand.NewPCG(37, uint64(len(fx.name))))
		for i := range 2 * propertyRuns {
			in := randomInput(t, rng, fx.snap)
			if i%2 == 0 {
				in = randomDayInput(t, rng, fx.snap)
			}
			out, _ := evaluate(t, fx.engine, in)
			fxo, clean := fx.on(in)
			for _, a := range out.Assessments {
				if clean(a.Disease) {
					checkCandidates(t, fxo, in, a)
				}
			}
		}
	}
}

// TestPropertyUnknownProductNeverLessSafe (P1): replacing a dose's catalog
// product with no product never turns a result that is not ✅ COMPLETE into
// ✅ COMPLETE, and when both results have a next dose with the same number
// it never moves earliest earlier, nor due or overdue when neither result
// has a cap reason (issue #14; issue #28: a superset of candidates can lower
// the smallest L).
func TestPropertyUnknownProductNeverLessSafe(t *testing.T) {
	t.Parallel()
	for _, fx := range fixtures(t) {
		if len(fx.snap.Products) == 0 {
			continue
		}
		rng := rand.New(rand.NewPCG(41, uint64(len(fx.name))))
		for range propertyRuns {
			in := randomInput(t, rng, fx.snap)
			var known []int
			for i, r := range in.Doses {
				if r.Product != nil && *r.Product != unknownProductID {
					known = append(known, i)
				}
			}
			if len(known) == 0 {
				continue
			}
			checkUnknownNeverLessSafe(t, fx.name, fx.engine, in, known[rng.IntN(len(known))])
		}
	}
}

// checkUnknownNeverLessSafe is TestPropertyUnknownProductNeverLessSafe's
// check on one input in, with dose i's product removed. It returns both
// outputs.
func checkUnknownNeverLessSafe(t *testing.T, name string, e *engine.Engine, in engine.Input, i int) (known, unknown engine.Output) {
	t.Helper()
	complete := func(a engine.Assessment) bool {
		return a.Bucket == engine.BucketComplete && hasCode(a, engine.ReasonComplete)
	}
	out, _ := evaluate(t, e, in)
	without := cloneInput(in)
	without.Doses[i].Product = nil
	got, _ := evaluate(t, e, without)
	for j, a := range out.Assessments {
		b := got.Assessments[j]
		if !complete(a) && complete(b) {
			t.Fatalf("%s %s: removing product %s of %s made the result complete\nknown   %+v\nunknown %+v\ninput %+v",
				name, a.Disease, *in.Doses[i].Product, in.Doses[i].ID, a, b, in)
		}
		if a.NextDose == nil || b.NextDose == nil || a.NextDose.Number != b.NextDose.Number {
			continue
		}
		uncapped := !isCapped(a) && !isCapped(b)
		if b.NextDose.Earliest.Before(a.NextDose.Earliest) || uncapped && (b.NextDose.Due.Before(a.NextDose.Due) || b.NextDose.Overdue.Before(a.NextDose.Overdue)) {
			t.Fatalf("%s %s: removing product %s of %s moved a date earlier\nknown   %+v\nunknown %+v\ninput %+v",
				name, a.Disease, *in.Doses[i].Product, in.Doses[i].ID, *a.NextDose, *b.NextDose, in)
		}
	}
	return out, got
}

// TestPropertyUnknownProductVersions is TestPropertyUnknownProductNeverLessSafe
// on exhaustive grids of windowed in-test snapshots, so that it does not
// depend on a seed (issue #39, Q94, Q116, Q119). Disease q, products px and
// q, today 2026-03-07, every named dose of every input losing its product
// in turn.
//   - Versions: birth 2016-06-26. A lenient generic gold (dose-1 minAge 6w,
//     interval 4w) ends on 2020-01-01 and a generic gnew starts then; q's
//     qold ends then and px's xa has no window, each absent or present.
//     Every series has n doses (1 or 2), and gnew, qold and xa each have
//     minAge 6w or 12m and, for n = 2, interval 4w or 6m. Dose 1 is at 2, 8
//     or 14 months, dose 2 five weeks or eight months later, each with
//     product px, q or none. A counter fails when no dose with no product
//     is counted through gold (✅ with gnew at 12m and dose 1 under 12
//     months, dose 1 having no product once the product is removed), so
//     the grid still reaches Q94's versions for such a dose.
//   - Bracketed pair: until 2020-01-01 a generic g-old or q's q-old
//     (three doses, 6w then 4w), and px's xa (two doses, 6w then 4w, no
//     window) absent or present; from 2020-01-01 a generic bracketed pair
//     whose dose-1 minAge 13m lies above the younger bracket's floor:
//     s1 [6w, 1y) (three doses) and s2 [1y, —) (two doses, tolerance 8w),
//     or s-young [6w, 1y) (two doses, 6w) and s-old [1y, —) (three doses).
//     Birth 2016-06-26 or 2016-06; two, three or four doses on 2017-02-26,
//     06-10, 07-10 and 08-10 (about 8, 11.5, 12.5 and 13.5 months), each
//     with product px, q or none. A counter fails when the two named
//     readings of a removed dose (px and q) never choose different
//     brackets of the pair, so the grid still reaches inputs where the
//     bracket choice moves with the dose's product, as in
//     TestUnknownProductBracketChoice's routes. The counter does not show
//     that the walk widens for a dose with no product; the P1 check does,
//     as it fails with the strict walk alone (Q119 (c)), with Q94's
//     versions alone (Q119 (b)) and with the hull of the two walks' own
//     ranges (route D).
func TestPropertyUnknownProductVersions(t *testing.T) {
	t.Parallel()
	today := mustDate(t, "2026-03-07")
	// products calls f with every assignment of px, q and none to n doses.
	products := func(n int, f func([]string)) {
		ps := make([]string, n)
		var rec func(k int)
		rec = func(k int) {
			if k == n {
				f(ps)
				return
			}
			for _, p := range []string{"px", "q", ""} {
				ps[k] = p
				rec(k + 1)
			}
		}
		rec(0)
	}
	t.Run("versions", func(t *testing.T) {
		t.Parallel()
		birth := mustDate(t, "2016-06-26")
		type rules struct{ age, interval string }
		var opts []rules
		for _, a := range []string{"P6W", "P12M"} {
			for _, iv := range []string{"P4W", "P6M"} {
				opts = append(opts, rules{a, iv})
			}
		}
		optional := []*rules{nil}
		for i := range opts {
			optional = append(optional, &opts[i])
		}
		checked, viaGold := 0, 0
		for n := 1; n <= 2; n++ {
			series := func(id, product, from, to string, r rules) ruleset.Series {
				doses := []ruleset.DoseRule{rule(t, r.age, "", "", ruleset.FromBirth, "P12M")}
				if n == 2 {
					doses = append(doses, rule(t, "", r.interval, "", ruleset.FromPreviousDose, "P6M"))
				}
				return ws(t, qSeries(t, id, product, "", "", doses), from, to, "", "")
			}
			gaps := []int{0}
			if n == 2 {
				gaps = []int{35, 243}
			}
			for _, gnew := range opts {
				for _, qold := range optional {
					for _, xa := range optional {
						if n == 1 && (gnew.interval != "P4W" || qold != nil && qold.interval != "P4W" || xa != nil && xa.interval != "P4W") {
							continue
						}
						s := oneDiseaseSnapshot([]string{"px", "q"},
							series("gold", "", "", "2020-01-01", rules{"P6W", "P4W"}), series("gnew", "", "2020-01-01", "", gnew))
						if qold != nil {
							s.Series = append(s.Series, series("qold", "q", "", "2020-01-01", *qold))
						}
						if xa != nil {
							s.Series = append(s.Series, series("xa", "px", "", "", *xa))
						}
						e := newEngine(t, s)
						for _, m := range []int{2, 8, 14} {
							d0 := birth.AddMonths(m)
							for _, gap := range gaps {
								products(n, func(ps []string) {
									in := engine.Input{Today: today, Profile: engine.Profile{Birth: dayDate(birth.String())},
										Doses: []engine.DoseRecord{pqDose("r0", d0.String(), ps[0])}}
									if n == 2 {
										in.Doses = append(in.Doses, pqDose("r1", d0.AddDays(gap).String(), ps[1]))
									}
									for i, r := range in.Doses {
										if r.Product == nil {
											continue
										}
										_, got := checkUnknownNeverLessSafe(t, "versions grid", e, in, i)
										checked++
										if (i == 0 || in.Doses[0].Product == nil) && got.Assessments[0].Bucket == engine.BucketComplete && gnew.age == "P12M" && m < 12 {
											viaGold++
										}
									}
								})
							}
						}
					}
				}
			}
		}
		t.Logf("%d inputs checked; a dose with no product counted through gold %d times", checked, viaGold)
		if viaGold == 0 {
			t.Fatal("no dose with no product was counted through a version; the grid no longer reaches Q94")
		}
	})
	t.Run("bracketed pair", func(t *testing.T) {
		t.Parallel()
		from := func(sr ruleset.Series, min, max string) ruleset.Series { return ws(t, sr, "2020-01-01", "", min, max) }
		s2 := twoDose(t, "s2", "", "P13M", "P4W")
		s2.Plans[0].Doses[0] = tolerant(t, s2.Plans[0].Doses[0], "P8W")
		above, differs := ruleset.FirstDoseMinAgeAboveStartAge, ruleset.FirstDoseMinAgeDiffers
		pairs := []struct {
			series []ruleset.Series
			warns  []ruleset.ProblemCode
		}{
			{[]ruleset.Series{from(threeDose(t, "s1", "", "P13M", "P4W"), "P6W", "P1Y"), from(s2, "P1Y", "")}, []ruleset.ProblemCode{above, above}},
			{[]ruleset.Series{from(twoDose(t, "s-young", "", "P6W", "P4W"), "P6W", "P1Y"), from(threeDose(t, "s-old", "", "P13M", "P4W"), "P1Y", "")},
				[]ruleset.ProblemCode{above, differs}},
		}
		gOld := ws(t, threeDose(t, "g-old", "", "P6W", "P4W"), "", "2020-01-01", "", "")
		qOld := ws(t, threeDose(t, "q-old", "q", "P6W", "P4W"), "", "2020-01-01", "", "")
		days := []string{"2017-02-26", "2017-06-10", "2017-07-10", "2017-08-10"}
		// choice is the pair's bracket choice in a: the matches that
		// AGE_AT_START_UNCERTAIN lists, else the pair's series a uses.
		choice := func(a engine.Assessment, pair []ruleset.Series) []string {
			var out []string
			for _, r := range a.Reasons {
				if r.Code == engine.ReasonAgeAtStartUncertain {
					for _, c := range r.Params.Candidates {
						out = append(out, c.Series)
					}
					return out
				}
			}
			for _, sr := range pair {
				if slices.Contains(a.SeriesUsed, sr.ID) {
					out = append(out, sr.ID)
				}
			}
			return out
		}
		checked, moved := 0, 0
		for _, old := range []ruleset.Series{gOld, qOld} {
			for _, xa := range []bool{false, true} {
				for _, pair := range pairs {
					series := slices.Concat([]ruleset.Series{old}, pair.series)
					if xa {
						series = append(series, twoDose(t, "xa", "px", "P6W", "P4W"))
					}
					e := newEngine(t, oneDiseaseSnapshot([]string{"q", "px"}, series...), pair.warns...)
					for _, birth := range []engine.RecalledDate{dayDate("2016-06-26"), monthDate("2016-06")} {
						for mask := range 1 << len(days) {
							n := bits.OnesCount(uint(mask))
							if n < 2 {
								continue
							}
							products(n, func(ps []string) {
								in := engine.Input{Today: today, Profile: engine.Profile{Birth: birth}}
								for k, day := range days {
									if mask&(1<<k) != 0 {
										in.Doses = append(in.Doses, pqDose(fmt.Sprintf("r%d", k), day, ps[len(in.Doses)]))
									}
								}
								for i, r := range in.Doses {
									if r.Product == nil {
										continue
									}
									known, _ := checkUnknownNeverLessSafe(t, "bracketed pair grid", e, in, i)
									checked++
									other, p := cloneInput(in), "px"
									if *r.Product == "px" {
										p = "q"
									}
									other.Doses[i].Product = &p
									alt, _ := evaluate(t, e, other)
									a, b := choice(known.Assessments[0], pair.series), choice(alt.Assessments[0], pair.series)
									if len(a) > 0 && len(b) > 0 && !slices.Equal(a, b) {
										moved++
									}
								}
							})
						}
					}
				}
			}
		}
		t.Logf("%d inputs checked; the two named readings of the removed dose chose different brackets %d times", checked, moved)
		if moved == 0 {
			t.Fatal("the named readings of a removed dose never chose different brackets; the grid no longer reaches the routes' shape")
		}
	})
}

// TestPropertyMergeCoversCandidates compares the merged result with each
// candidate alone: a snapshot that keeps only that series for the disease,
// so that every tier falls back to it (issue #14, EQ6 item 2).
//   - When both have a next dose with the same number, the merged earliest
//     date is on or after the candidate's, and so are due and overdue when
//     the merged result has no cap reason (the smallest L over the
//     candidates can lower them, issue #28).
//   - With a day-precise birth date and no blocking reason, every candidate
//     with a next dose has the merged next dose number: candidates disagree
//     on k only when some candidate has a blocking reason.
func TestPropertyMergeCoversCandidates(t *testing.T) {
	t.Parallel()
	for _, fx := range fixtures(t) {
		alone := map[string]*engine.Engine{}
		single := func(id string) *engine.Engine {
			if e, ok := alone[id]; ok {
				return e
			}
			s := cloneSnapshot(fx.snap)
			disease := s.Series[slices.IndexFunc(s.Series, func(sr ruleset.Series) bool { return sr.ID == id })].Disease
			s.Series = slices.DeleteFunc(s.Series, func(sr ruleset.Series) bool { return sr.Disease == disease && sr.ID != id })
			e, err := engine.New(s)
			if err != nil {
				t.Fatalf("%s with %s alone: %v", fx.name, id, err)
			}
			alone[id] = e
			return e
		}
		rng := rand.New(rand.NewPCG(43, uint64(len(fx.name))))
		for range propertyRuns {
			in := randomInput(t, rng, fx.snap)
			out, _ := evaluate(t, fx.engine, in)
			for j, a := range out.Assessments {
				if len(a.SeriesUsed) < 2 {
					continue
				}
				blocked := slices.ContainsFunc(a.Reasons, func(r engine.Reason) bool { return blockingCodes[r.Code] })
				for _, id := range a.SeriesUsed {
					o, _ := evaluate(t, single(id), in)
					b := o.Assessments[j]
					if a.NextDose != nil && b.NextDose != nil && a.NextDose.Number == b.NextDose.Number &&
						(a.NextDose.Earliest.Before(b.NextDose.Earliest) || !isCapped(a) && (a.NextDose.Due.Before(b.NextDose.Due) || a.NextDose.Overdue.Before(b.NextDose.Overdue))) {
						t.Fatalf("%s %s: merged %+v is before %s alone %+v\ninput %+v", fx.name, a.Disease, *a.NextDose, id, *b.NextDose, in)
					}
					if in.Profile.Birth.Precision == engine.Day && !blocked && b.NextDose != nil &&
						(a.NextDose == nil || a.NextDose.Number != b.NextDose.Number) {
						t.Fatalf("%s %s: no blocking reason, but %s alone needs dose %d\nmerged %+v\nalone  %+v\ninput %+v",
							fx.name, a.Disease, id, b.NextDose.Number, a, b, in)
					}
				}
			}
		}
	}
}
