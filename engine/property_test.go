package engine_test

import (
	"bytes"
	"flag"
	"fmt"
	"maps"
	"math/bits"
	"math/rand/v2"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/fugo101/vaxbook/engine"
	"github.com/fugo101/vaxbook/ruleset"
)

// defaultPropertyRuns is propertyRuns without -property-scale.
const defaultPropertyRuns = 400

// propertyRuns is the number of random inputs per fixture rule set:
// defaultPropertyRuns times the -property-scale flag, 1 by default (issue
// #83, Q169, Q191). The scheduled Property suite workflow runs the
// TestProperty* tests at -property-scale=10. The generator is seeded, so
// every run (native and WASM) with the same scale sees the same inputs.
var propertyRuns = defaultPropertyRuns

func init() {
	flag.Func("property-scale", "multiply the property tests' random inputs per fixture rule set by this positive integer (default 1)", func(s string) error {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 {
			return fmt.Errorf("want a positive integer, got %q", s)
		}
		propertyRuns = defaultPropertyRuns * n
		return nil
	})
}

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
// assessment has seriesUsed iff the disease has a dose record other than
// those set aside as certainly extra (step 2; issue #28, Q74; issue #86,
// Q171), except that layer 5 over a step-1 or step-2 ⚪ gives an outOfAge
// with such records and no seriesUsed, since step 3 did not run (issue #16
// In scope 8). s is the snapshot e was built from: the records are classed
// on it as TestPropertyPossiblyExtra classes them (extraClasses). nil
// counts every record, which is exact for a snapshot with no extraDose
// rule. On a snapshot with one, nil is the check as it was before Q171: a
// certainly extra record alone fails it, and seriesUsed over certainly
// extra records alone passes it (Q210).
func evaluate(t testing.TB, e *engine.Engine, s *ruleset.Snapshot, in engine.Input) (engine.Output, []byte) {
	t.Helper()
	out, err := e.Evaluate(in)
	if err != nil {
		t.Fatalf("Evaluate(%+v): %v", in, err)
	}
	for _, a := range out.Assessments {
		if a.Block != engine.BlockOutOfAge {
			continue
		}
		var certain map[string]bool
		if s != nil {
			certain, _ = extraClasses(s, in, a.Disease)
		}
		counted := slices.ContainsFunc(in.Doses, func(r engine.DoseRecord) bool {
			return slices.Contains(r.Diseases, a.Disease) && !certain[r.ID]
		})
		if counted != (a.SeriesUsed != nil) && (!counted || !hasRecordProblem(a)) {
			t.Fatalf("%s: outOfAge with seriesUsed %v, a dose record not certainly extra %v (input %+v)", a.Disease, a.SeriesUsed, counted, in)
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
			out, _ := evaluate(t, fx.engine, fx.snap, in)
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
		out, _ := evaluate(t, fx.engine, fx.snap, in)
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
			out, _ := evaluate(t, fx.engine, fx.snap, in)
			for _, a := range out.Assessments {
				if notInCatalog := len(reasonsWith(a, engine.ReasonProductNotInCatalog)) > 0; a.Estimated != notInCatalog {
					t.Fatalf("%s %s: day-precise input gives estimated %v with reasons %v", fx.name, a.Disease, a.Estimated, a.Reasons)
				}
			}
			in = randomInput(t, rng, fx.snap)
			out, _ = evaluate(t, fx.engine, fx.snap, in)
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
			wide, _ := evaluate(t, fx.engine, fx.snap, in)
			narrow := cloneInput(in)
			narrow.Profile.Birth = engine.RecalledDate{Value: lo.AddDays(rng.IntN(daysBetween(lo, hi) + 1)).String(), Precision: engine.Day}
			got, _ := evaluate(t, fx.engine, fx.snap, narrow)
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
					if out, _ := evaluate(t, fx.engine, fx.snap, latest); calm[visible(out.Assessments[j])] {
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
//
// Since issue #83 (Q193) the validity clause reads a possibly extra record
// as the engine does (SAD §5.3 step 2, issue #56): when the wide run reads a
// record as possibly extra and the narrowed date sets it aside as certainly
// extra (setAside), the wide readings can agree and show C's reasons, that
// record's included, while the narrowed result is R's. The clause then
// compares the narrowed result with the wide input without that record,
// which keeps every check and pins set-aside handling exactly. The fixtures
// seldom reach that case, so seeded illustrative-switch inputs with a
// hepb-mono dose dated by the month that holds birth + P1M
// (settlingInput) feed it, and a counter fails the test when no validity
// check had a record set aside.
func TestPropertyNarrowingDoseDate(t *testing.T) {
	t.Parallel()
	guarded, aside := 0, 0
	for _, fx := range fixtures(t) {
		rng := rand.New(rand.NewPCG(31, uint64(len(fx.name))))
		for range propertyRuns {
			aside += checkNarrowingDoseDate(t, fx, rng, randomInput(t, rng, fx.snap))
		}
		limits := ageLimits(fx.snap)
		for range len(limits) * propertyRuns / 2 {
			in := nearLimitInput(t, rng, fx.snap, limits)
			aside += checkNarrowingDoseDate(t, fx, rng, in)
			guarded += checkNarrowingToEarliest(t, fx, in)
		}
	}
	impreciseNearLimitInputs(t, 37, 2*propertyRuns, func(fx fixture, in engine.Input) {
		guarded += checkNarrowingToEarliest(t, fx, in)
	})
	switchFx := fixture{name: "illustrative-switch", snap: loadSnapshot(t, "illustrative-switch"), engine: loadEngine(t, "illustrative-switch")}
	rng := rand.New(rand.NewPCG(83, 56))
	for range propertyRuns {
		aside += checkNarrowingDoseDate(t, switchFx, rng, settlingInput(t, rng))
	}
	t.Logf("%d wide OUT_OF_AGE_UNCERTAIN results in age at the earliest dates, %d validity checks with a record set aside", guarded, aside)
	if aside == 0 {
		t.Fatal("no validity check had a possibly extra record that the narrowed date sets aside: the #56 clause is vacuous")
	}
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
	wide, _ := evaluate(t, fx.engine, fx.snap, in)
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
		got, _ := evaluate(t, fx.engine, fx.snap, narrow)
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
// day inside it and checks TestPropertyNarrowingDoseDate's clauses
// (checkNarrowedDose), returning its count; 0 when in has no dose to narrow.
func checkNarrowingDoseDate(t *testing.T, fx fixture, rng *rand.Rand, in engine.Input) (aside int) {
	t.Helper()
	if in.Profile.Birth.Precision != engine.Day {
		return 0
	}
	var wideDoses []int
	for i, r := range in.Doses {
		if lo, hi, ok := testPeriod(r.Date, in.Today); ok && lo != hi {
			wideDoses = append(wideDoses, i)
		}
	}
	if len(wideDoses) == 0 {
		return 0
	}
	i := wideDoses[rng.IntN(len(wideDoses))]
	lo, hi, _ := testPeriod(in.Doses[i].Date, in.Today)
	// A day before birth would be a record problem, not a narrower date.
	lo = slices.MaxFunc([]engine.Date{lo, mustDate(t, in.Profile.Birth.Value)}, engine.Date.Compare)
	if lo.After(hi) {
		return 0
	}
	return checkNarrowedDose(t, fx, in, i, lo.AddDays(rng.IntN(daysBetween(lo, hi)+1)))
}

// checkNarrowedDose checks TestPropertyNarrowingDoseDate's clauses for in
// with dose i narrowed to day. It returns how many validity clauses it
// checked with a record set aside (setAside).
func checkNarrowedDose(t *testing.T, fx fixture, in engine.Input, i int, day engine.Date) (aside int) {
	t.Helper()
	wide, _ := evaluate(t, fx.engine, fx.snap, in)
	narrow := cloneInput(in)
	narrow.Doses[i].Date = engine.RecalledDate{Value: day.String(), Precision: engine.Day}
	got, _ := evaluate(t, fx.engine, fx.snap, narrow)
	for j, a := range wide.Assessments {
		b := got.Assessments[j]
		sameSeries := slices.Equal(a.SeriesUsed, b.SeriesUsed)
		if bracketed(snapshotOn(fx.snap, in.Today), a.Disease) && !sameSeries {
			continue // Q44: another bracket
		}
		placed := len(reasonsWith(a, engine.ReasonOverlappingEstimatedDates)) == 0 && len(reasonsWith(a, engine.ReasonNumberingConflict)) == 0 &&
			len(reasonsWith(b, engine.ReasonNumberingConflict)) == 0
		if placed && len(reasonsWith(a, engine.ReasonDosePossiblyInvalid)) == 0 {
			// #56: a record the wide run reads as possibly extra and the
			// narrowed run sets aside is compared as removed: the wide
			// side is the wide input without it (issue #83).
			wideIn, wa := in, a
			if ids := setAside(fx.snap, in, narrow, a.Disease); len(ids) > 0 {
				wideIn = withoutRecords(in, ids)
				w, _ := evaluate(t, fx.engine, fx.snap, wideIn)
				wa = w.Assessments[j]
				aside++
			}
			ia, ib := uncountedKeys(wa, wideIn), uncountedKeys(b, in)
			da, db := len(disagreeingIn(t, fx.engine, a.Disease, wideIn)) > 0, len(disagreeingIn(t, fx.engine, a.Disease, narrow)) > 0
			same := slices.Equal(ia, ib) && da == db
			if !same && da == db {
				// Known exception (Q52 with Q62, reported to the owner;
				// TestNarrowingDisagreeingRecordShape): a record whose
				// DOSE_AFTER_MAX_AGE a disagreement drops shows no reason
				// from the candidate that does not count it, so a possible
				// check hidden there can narrow to a definite one. Only
				// that record's entries may change.
				q := disagreeingIn(t, fx.engine, a.Disease, wideIn, narrow)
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
	return aside
}

// settlingInput draws an input of illustrative-switch whose only imprecise
// record narrowing can settle (issue #83): a birth day in 2020–2025, a
// hepb-mono dose dated by the month that holds birth + P1M (the
// hepb-birth-dose limit, so the record is possibly extra), 0–2 hexa doses
// on days after that month, and today 60–259 days after birth.
func settlingInput(t testing.TB, rng *rand.Rand) engine.Input {
	t.Helper()
	str := func(v string) *string { return &v }
	b := mustDate(t, "2020-01-01").AddDays(rng.IntN(6 * 365))
	today := b.AddDays(60 + rng.IntN(200))
	limit := b.AddSpan(*spanOf(t, "P1M"))
	in := engine.Input{Today: today, Profile: engine.Profile{Birth: dayDate(b.String())}, Doses: []engine.DoseRecord{
		{ID: "m1", Diseases: []string{"hepb"}, Product: str("hepb-mono"), Date: monthDate(limit.String()[:7])},
	}}
	_, monthEnd, _ := testPeriod(in.Doses[0].Date, today)
	for j := range rng.IntN(3) {
		if span := daysBetween(monthEnd, today); span > 0 {
			d := monthEnd.AddDays(1 + rng.IntN(span))
			in.Doses = append(in.Doses, engine.DoseRecord{ID: "h" + strconv.Itoa(j+1), Diseases: []string{"hepb"}, Product: str("hexa"), Date: dayDate(d.String())})
		}
	}
	return in
}

// setAside returns the records of disease that in's run reads as possibly
// extra and narrow's run sets aside as certainly extra (extraClasses; SAD
// §5.3 step 2, issue #56). Narrowing a date can only settle a record's
// class, never unsettle it.
func setAside(s *ruleset.Snapshot, in, narrow engine.Input, disease string) map[string]bool {
	_, possible := extraClasses(s, in, disease)
	certain, _ := extraClasses(s, narrow, disease)
	out := map[string]bool{}
	for id := range possible {
		if certain[id] {
			out[id] = true
		}
	}
	return out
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
			wide, _ := evaluate(t, e, nil, in)
			narrow := cloneInput(in)
			narrow.Doses[0].Date = engine.RecalledDate{Value: c.narrow, Precision: engine.Day}
			got, _ := evaluate(t, e, nil, narrow)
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
			wide, _ := evaluate(t, e, nil, in)
			period, _, err := in.Doses[0].Date.Period()
			if err != nil {
				t.Fatal(err)
			}
			gap := ""
			for d := period.Lo; !d.After(minDateOf(period.Hi, today)) && gap == ""; d = d.AddDays(1) {
				narrow := cloneInput(in)
				narrow.Doses[0].Date = engine.RecalledDate{Value: d.String(), Precision: engine.Day}
				got, _ := evaluate(t, e, nil, narrow)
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
// by which the dose meets its maximum ages (issue #36 Guarantee). Since
// issue #46 (Q146, Q151), the maximum-age clause has no exemption and
// also runs on generated groups with lower brackets' due dates near or
// past their max and upper brackets' own maximum ages near their floor,
// with and without a later segment. A counter requires shown days in
// brackets above with their own maximum ages.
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
// Since issue #61 a booster's dates are checked against later segments
// (step 8, Q155), so the counted clause holds for a booster day past a
// boundary too.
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
	rng := rand.New(rand.NewPCG(46, 46))
	reached, windowedReached := 0, 0
	for cases := 0; cases < propertyRuns; {
		fx, in, ok := bracketAboveCase(t, rng)
		if !ok {
			continue
		}
		cases++
		hasWindow := windowed(fx.snap)
		counts := checkDoseOnEarliestDate(t, fx, in)
		if !hasWindow {
			if counts.reached > 0 {
				t.Errorf("generated case %d: the reached-bracket skip fired without a window (%d times)", cases, counts.reached)
			}
			if counts.groupSkips > 0 {
				t.Errorf("generated case %d: the no-dose skip for a group with no open bracket fired without a window (%d times)", cases, counts.groupSkips)
			}
		}
		out, _ := evaluate(t, fx.engine, fx.snap, in)
		for _, a := range out.Assessments {
			if limitAboveReached(fx, in, a) {
				reached++
				if hasWindow {
					windowedReached++
				}
			}
		}
	}
	t.Logf("bracket above: %d cases, %d reached, %d reached in windowed cases", propertyRuns, reached, windowedReached)
	if reached == 0 {
		t.Fatal("no shown date lay in a bracket above with its own maximum age: the #46 generator is vacuous")
	}

	if total.atMaxAge == 0 {
		t.Fatal("no near-limit input put a dose on the earliest date of a capped next dose or at a maximum age: the property is vacuous there")
	}
}

// bracketAboveCase draws a no-dose input and a group whose lower brackets
// can recommend dates in the reach of an upper bracket with its own limit
// (issue #46, Q151). A rejected snapshot is drawn again by the caller.
func bracketAboveCase(t *testing.T, rng *rand.Rand) (fixture, engine.Input, bool) {
	t.Helper()
	months := func(n int) string { return fmt.Sprintf("P%dM", n) }
	n := 2 + rng.IntN(2)
	floors := []int{0, 6 + rng.IntN(19)}
	if n == 3 {
		floors = append(floors, floors[1]+3+rng.IntN(10))
	}
	series := make([]ruleset.Series, 0, n)
	for i, floor := range floors {
		// Draw the default first, so the seeded cases keep the same draw
		// order for lower brackets.
		due := floor + 1 + rng.IntN(3)
		if i < n-1 {
			due = floors[i+1] - 1 + rng.IntN(7)
		}
		doses := []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, months(due))}
		if rng.IntN(10) < 3 {
			w := fmt.Sprintf("P%dW", 4+rng.IntN(23))
			doses = append(doses, rule(t, "", w, "", ruleset.FromPreviousDose, w))
		}
		minAge, maxAge := months(floor), ""
		if i == 0 {
			minAge = "P0D"
		}
		if i < n-1 {
			maxAge = months(floors[i+1])
		} else if rng.IntN(4) == 0 {
			maxAge = months(floor + 12 + rng.IntN(25))
		}
		var maxStart, maxComplete string
		if i > 0 && rng.IntN(5) != 0 {
			if rng.IntN(2) == 0 {
				maxStart = months(floor + 1 + rng.IntN(6))
			} else {
				maxComplete = months(floor - 2 + rng.IntN(9))
			}
		}
		sr := qSeries(t, fmt.Sprintf("q%d", i), "", maxStart, maxComplete, doses)
		series = append(series, ws(t, sr, "", "", minAge, maxAge))
	}
	today := mustDate(t, "2020-01-01").AddDays(rng.IntN(3650))
	if rng.IntN(2) == 0 {
		cut := today.AddDays(1 + rng.IntN(300))
		y, m, d := cut.YMD()
		boundary := &ruleset.Date{Year: y, Month: m, Day: d}
		before := slices.Clone(series)
		for i := range series {
			before[i].ID += "-old"
			before[i].MaxAgeStart, before[i].MaxAgeComplete = nil, nil
			before[i].ValidTo = boundary
			series[i].ValidFrom = boundary
		}
		series = append(before, series...)
	}
	s := oneDiseaseSnapshot(nil, series...)
	for _, p := range ruleset.Validate(s) {
		if p.Severity == ruleset.Reject {
			return fixture{}, engine.Input{}, false
		}
	}
	e, err := engine.New(s)
	if err != nil {
		t.Fatal(err)
	}
	birth := today.AddDays(-rng.IntN((floors[n-1] + 8) * 31))
	in := engine.Input{Today: today, Profile: engine.Profile{Birth: dayDate(birth.String())}, Doses: []engine.DoseRecord{}}
	return fixture{name: "bracket-above", snap: s, engine: e}, in, true
}

// limitAboveReached reports whether a shown date reaches a bracket with
// its own maximum age outside the assessment's series (issue #46, Q151).
func limitAboveReached(fx fixture, in engine.Input, a engine.Assessment) bool {
	if a.NextDose == nil {
		return false
	}
	b, _, _ := testPeriod(in.Profile.Birth, in.Today)
	for _, day := range []engine.Date{a.NextDose.Earliest, a.NextDose.Due, a.NextDose.Overdue} {
		seg := snapshotOn(fx.snap, maxOf(in.Today, day))
		var group []ruleset.Series
		for _, sr := range seg.Series {
			if sr.Disease == a.Disease {
				group = append(group, sr)
			}
		}
		if len(group) == 0 {
			continue
		}
		sr := reachAt(group, b, day)
		if (sr.MaxAgeStart != nil || sr.MaxAgeComplete != nil) && !slices.Contains(a.SeriesUsed, sr.ID) {
			return true
		}
	}
	return false
}

// earliestCounts counts, over checkDoseOnEarliestDate's shown days and
// products: capped or maximum-age-questioned results (atMaxAge),
// reached-bracket skips (reached), group skips (groupSkips), and checked
// days with a product where the skip with no product would have fired, so
// that the product's A2 tier kept the check (tierKept, issue #86, Q211).
type earliestCounts struct{ atMaxAge, reached, groupSkips, tierKept int }

func (c *earliestCounts) add(other earliestCounts) {
	c.atMaxAge += other.atMaxAge
	c.reached += other.reached
	c.groupSkips += other.groupSkips
	c.tierKept += other.tierKept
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
	out, _ := evaluate(t, fx.engine, fx.snap, in)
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
	var counts earliestCounts
	if p != nil && reachedBracketSkip(fx, in, a.Disease, day, nil) {
		counts.tierKept = 1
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
	after, _ := evaluate(t, fx.engine, fx.snap, next)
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
	for _, r := range reasonsWith(b, engine.ReasonDoseAfterMaxAge) {
		if r.Params.Dose == rec.ID {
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
				fail("may be after a maximum age")
			}
		}
	}
	// Before S4b's cap, E could be at or past a maximum age (issue #15):
	// the new dose was then after it, possibly after it, or questioned by
	// the candidates, so the "no new candidate" and "counted" clauses skip
	// those results. Since S4b a next dose is emitted only when it can
	// still be given (issue #28), so this is a guard.
	if maxAgeQuestioned(b) {
		counts.atMaxAge++
		return counts
	}
	if hasCode(a, engine.ReasonSeriesMayNotComplete) {
		return counts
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
	if !completed && !pending && (b.NextDose == nil || b.NextDose.Number != a.NextDose.Number+1) {
		fail("was not counted")
	}
	if groupSkip {
		counts.groupSkips++
	}
	return counts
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
			_, first := evaluate(t, fx.engine, fx.snap, in)
			_, again := evaluate(t, fx.engine, fx.snap, in)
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
			if _, b := evaluate(t, fx.engine, fx.snap, shuffled); !bytes.Equal(first, b) {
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
			out, _ := evaluate(t, fx.engine, fx.snap, in)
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
			checkUnknownNeverLessSafe(t, fx.name, fx.engine, fx.snap, in, known[rng.IntN(len(known))])
		}
	}
}

// checkUnknownNeverLessSafe is TestPropertyUnknownProductNeverLessSafe's
// check on one input in, with dose i's product removed. It returns both
// outputs.
func checkUnknownNeverLessSafe(t *testing.T, name string, e *engine.Engine, s *ruleset.Snapshot, in engine.Input, i int) (known, unknown engine.Output) {
	t.Helper()
	complete := func(a engine.Assessment) bool {
		return a.Bucket == engine.BucketComplete && hasCode(a, engine.ReasonComplete)
	}
	out, _ := evaluate(t, e, s, in)
	without := cloneInput(in)
	without.Doses[i].Product = nil
	got, _ := evaluate(t, e, s, without)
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
										_, got := checkUnknownNeverLessSafe(t, "versions grid", e, s, in, i)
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
		above, differs, reach := ruleset.FirstDoseMinAgeAboveStartAge, ruleset.FirstDoseMinAgeDiffers, ruleset.FirstDoseMinAgeAboveReach
		pairs := []struct {
			series []ruleset.Series
			warns  []ruleset.ProblemCode
		}{
			{[]ruleset.Series{from(threeDose(t, "s1", "", "P13M", "P4W"), "P6W", "P1Y"), from(s2, "P1Y", "")}, []ruleset.ProblemCode{above, reach, above}},
			{[]ruleset.Series{from(twoDose(t, "s-young", "", "P6W", "P4W"), "P6W", "P1Y"), from(threeDose(t, "s-old", "", "P13M", "P4W"), "P1Y", "")},
				[]ruleset.ProblemCode{reach, above, differs}},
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
					s := oneDiseaseSnapshot([]string{"q", "px"}, series...)
					e := newEngineUnchecked(t, s, pair.warns...)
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
									known, _ := checkUnknownNeverLessSafe(t, "bracketed pair grid", e, s, in, i)
									checked++
									other, p := cloneInput(in), "px"
									if *r.Product == "px" {
										p = "q"
									}
									other.Doses[i].Product = &p
									alt, _ := evaluate(t, e, s, other)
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
		alone := map[string]fixture{}
		single := func(id string) fixture {
			if one, ok := alone[id]; ok {
				return one
			}
			s := cloneSnapshot(fx.snap)
			disease := s.Series[slices.IndexFunc(s.Series, func(sr ruleset.Series) bool { return sr.ID == id })].Disease
			s.Series = slices.DeleteFunc(s.Series, func(sr ruleset.Series) bool { return sr.Disease == disease && sr.ID != id })
			e, err := engine.New(s)
			if err != nil {
				t.Fatalf("%s with %s alone: %v", fx.name, id, err)
			}
			alone[id] = fixture{name: fx.name + " with " + id + " alone", snap: s, engine: e}
			return alone[id]
		}
		rng := rand.New(rand.NewPCG(43, uint64(len(fx.name))))
		for range propertyRuns {
			in := randomInput(t, rng, fx.snap)
			out, _ := evaluate(t, fx.engine, fx.snap, in)
			for j, a := range out.Assessments {
				if len(a.SeriesUsed) < 2 {
					continue
				}
				blocked := slices.ContainsFunc(a.Reasons, func(r engine.Reason) bool { return blockingCodes[r.Code] })
				for _, id := range a.SeriesUsed {
					one := single(id)
					o, _ := evaluate(t, one.engine, one.snap, in)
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
