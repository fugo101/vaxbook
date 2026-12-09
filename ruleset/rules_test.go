package ruleset

import (
	"errors"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/fugo101/vaxbook/ruleset/contractjson"
)

// rulesCase is a well-formed snapshot with one rule of each kind (issue
// #17), which the cases below break. Its product p is live, so a
// prePregnancy rule of d gets no PRE_PREGNANCY_NO_LIVE_PRODUCT Warn (issue
// #63).
const rulesCase = `{
  "version": "v1",
  "diseases": [{"id": "d", "name": "D"}],
  "products": [{"id": "p", "name": "P", "diseases": ["d"], "live": true}],
  "series": [{
    "id": "s", "disease": "d", "stage": "childhood",
    "plans": [{"id": "main", "doses": [{"minAge": "P6W", "recommended": {"from": "birth", "offset": "P2M"}}]}]
  }],
  "rules": [
    {"id": "b", "kind": "booster", "disease": "d", "afterSeries": "s", "every": "P10Y", "minInterval": "P5Y"},
    {"id": "x", "kind": "extraDose", "disease": "d", "products": ["p"], "maxAgeAtDose": "P1M"},
    {"id": "q", "kind": "sameProduct", "disease": "d"}
  ]
}`

// TestValidateRules: the rule checks of issue #17 In scope 2 (and the
// prePregnancy leadTime of issue #18 In scope 2) that only a Go-built
// snapshot can reach (Decode rejects a zero or invalid Date, Span
// or MonthDay), and the booster windows that may follow each other.
func TestValidateRules(t *testing.T) {
	t.Parallel()
	required := func(path string) Problem { return Problem{Code: Required, Severity: Reject, Path: path} }
	invalid := func(path, value string) Problem {
		return Problem{Code: InvalidValue, Severity: Reject, Path: path, Params: ProblemParams{Value: value}}
	}
	date := func(s string) *Date {
		d, err := ParseDate(s)
		if err != nil {
			t.Fatal(err)
		}
		return &d
	}
	successor := func(validFrom string) Rule {
		return Rule{ID: "b2", Kind: RuleBooster, Disease: "d", AfterSeries: "s", Every: &Span{N: 5, Unit: Years},
			MinInterval: &Span{N: 5, Unit: Years}, ValidFrom: date(validFrom)}
	}
	cases := []struct {
		name   string
		mutate func(r []Rule) []Rule
		want   []Problem
	}{
		{"well-formed", func(r []Rule) []Rule { return r }, nil},
		{"zero validFrom", func(r []Rule) []Rule { r[2].ValidFrom = &Date{}; return r },
			[]Problem{required("/rules/2/validFrom")}},
		{"invalid validTo", func(r []Rule) []Rule { r[2].ValidTo = &Date{2025, 2, 30}; return r },
			[]Problem{invalid("/rules/2/validTo", Date{2025, 2, 30}.String())}},
		{"zero every", func(r []Rule) []Rule { r[0].Every = &Span{}; return r },
			[]Problem{required("/rules/0/every")}},
		{"invalid every", func(r []Rule) []Rule { r[0].Every = &Span{N: 1000, Unit: Years}; return r },
			[]Problem{invalid("/rules/0/every", Span{N: 1000, Unit: Years}.String())}},
		// A valid zero span in any unit never advances a booster (issue #63);
		// the Go zero Span{} above stays REQUIRED.
		{"every P0W", func(r []Rule) []Rule { r[0].Every = &Span{N: 0, Unit: Weeks}; return r },
			[]Problem{invalid("/rules/0/every", "P0W")}},
		{"every P0M", func(r []Rule) []Rule { r[0].Every = &Span{N: 0, Unit: Months}; return r },
			[]Problem{invalid("/rules/0/every", "P0M")}},
		{"every P0Y", func(r []Rule) []Rule { r[0].Every = &Span{N: 0, Unit: Years}; return r },
			[]Problem{invalid("/rules/0/every", "P0Y")}},
		{"zero minInterval", func(r []Rule) []Rule { r[0].MinInterval = &Span{}; return r },
			[]Problem{required("/rules/0/minInterval")}},
		{"invalid minInterval", func(r []Rule) []Rule { r[0].MinInterval = &Span{N: -1, Unit: Weeks}; return r },
			[]Problem{invalid("/rules/0/minInterval", Span{N: -1, Unit: Weeks}.String())}},
		// A zero buffer is INVALID_VALUE, as DoseRule.buffer (Q89).
		{"zero buffer", func(r []Rule) []Rule { r[0].Buffer = &Span{}; return r },
			[]Problem{invalid("/rules/0/buffer", Span{}.String())}},
		{"invalid buffer", func(r []Rule) []Rule { r[0].Buffer = &Span{N: 14, Unit: 'x'}; return r },
			[]Problem{invalid("/rules/0/buffer", Span{N: 14, Unit: 'x'}.String())}},
		{"empty onLastDoseUnknown", func(r []Rule) []Rule { o := OnLastDoseUnknown(""); r[0].OnLastDoseUnknown = &o; return r },
			[]Problem{invalid("/rules/0/onLastDoseUnknown", "")}},
		{"empty kind", func(r []Rule) []Rule { r[2].Kind = ""; return r },
			[]Problem{invalid("/rules/2/kind", "")}},
		{"zero season bounds", func(r []Rule) []Rule {
			r[0].Every, r[0].SeasonWindow = nil, &SeasonWindow{}
			return r
		}, []Problem{required("/rules/0/seasonWindow/from"), required("/rules/0/seasonWindow/to")}},
		{"invalid season bounds", func(r []Rule) []Rule {
			r[0].Every, r[0].SeasonWindow = nil, &SeasonWindow{From: MonthDay{13, 1}, To: MonthDay{2, 29}}
			return r
		}, []Problem{
			invalid("/rules/0/seasonWindow/from", MonthDay{13, 1}.String()),
			invalid("/rules/0/seasonWindow/to", MonthDay{2, 29}.String()),
		}},
		{"season window wrapping the year end", func(r []Rule) []Rule {
			r[0].Every, r[0].SeasonWindow = nil, &SeasonWindow{From: MonthDay{10, 1}, To: MonthDay{4, 1}}
			return r
		}, nil},
		{"zero maxAgeAtDose", func(r []Rule) []Rule { r[1].MaxAgeAtDose = &Span{}; return r },
			[]Problem{required("/rules/1/maxAgeAtDose")}},
		{"invalid maxAgeAtDose", func(r []Rule) []Rule { r[1].MaxAgeAtDose = &Span{N: 1000, Unit: Days}; return r },
			[]Problem{invalid("/rules/1/maxAgeAtDose", Span{N: 1000, Unit: Days}.String())}},
		{"empty extraDose product", func(r []Rule) []Rule { r[1].Products = []string{""}; return r },
			[]Problem{required("/rules/1/products/0")}},
		// Disjoint windows may follow each other (In scope 2 Default).
		// A booster with a finite validTo also gets the RULE_VALIDITY_BOUNDED
		// Warn (issue #63).
		{"booster successor", func(r []Rule) []Rule {
			r[0].ValidTo = date("2026-01-01")
			return append(r, successor("2026-01-01"))
		}, []Problem{{Code: RuleValidityBounded, Severity: Warn, Path: "/rules/0/validTo"}}},
		{"booster windows sharing one day", func(r []Rule) []Rule {
			r[0].ValidTo = date("2026-01-02")
			return append(r, successor("2026-01-01"))
		}, []Problem{
			{Code: RuleValidityBounded, Severity: Warn, Path: "/rules/0/validTo"},
			{Code: DuplicateValue, Severity: Reject, Path: "/rules/3/disease", Params: ProblemParams{Disease: "d"}},
		}},
		// A prePregnancy rule's leadTime (issue #18 In scope 2): the zero and
		// the invalid Span reach Validate only from Go; the missing one is
		// testdata/validate/reject-rule-pre-pregnancy-lead-time.json.
		{"zero leadTime", func(r []Rule) []Rule {
			return append(r, Rule{ID: "pp", Kind: RulePrePregnancy, Disease: "d", LeadTime: &Span{}})
		}, []Problem{required("/rules/3/leadTime")}},
		{"invalid leadTime", func(r []Rule) []Rule {
			return append(r, Rule{ID: "pp", Kind: RulePrePregnancy, Disease: "d", LeadTime: &Span{N: 1000, Unit: Years}})
		}, []Problem{invalid("/rules/3/leadTime", Span{N: 1000, Unit: Years}.String())}},
		// A prePregnancy rule of an unknown or missing disease keeps only
		// its Reject: the PRE_PREGNANCY_NO_LIVE_PRODUCT Warn needs a known
		// disease (issue #63).
		{"prePregnancy of an unknown disease", func(r []Rule) []Rule {
			return append(r, Rule{ID: "pp", Kind: RulePrePregnancy, Disease: "zz", LeadTime: &Span{N: 3, Unit: Months}})
		}, []Problem{{Code: UnknownReference, Severity: Reject, Path: "/rules/3/disease", Params: ProblemParams{Disease: "zz"}}}},
		{"prePregnancy without a disease", func(r []Rule) []Rule {
			return append(r, Rule{ID: "pp", Kind: RulePrePregnancy, LeadTime: &Span{N: 3, Unit: Months}})
		}, []Problem{required("/rules/3/disease")}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := mustDecode(t, rulesCase)
			s.Rules = tc.mutate(s.Rules)
			if got := Validate(s); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Validate =\n  %v\nwant\n  %v", got, tc.want)
			}
		})
	}
}

// ruleDate parses a Date for a Go-built rule or series ("" for an absent
// bound).
func ruleDate(t *testing.T, s string) *Date {
	t.Helper()
	if s == "" {
		return nil
	}
	d, err := ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return &d
}

// TestValidateAfterSeriesInEffect: AFTER_SERIES_NOT_IN_EFFECT (issue #63,
// Q137). rulesCase's booster b follows series s; its window [rF, rT) must
// lie inside s's window [sF, sT), an absent bound being unbounded. The
// check is skipped when afterSeries has another problem or either window
// is empty. A finite validTo also gets the RULE_VALIDITY_BOUNDED Warn.
func TestValidateAfterSeriesInEffect(t *testing.T) {
	t.Parallel()
	notInEffect := Problem{Code: AfterSeriesNotInEffect, Severity: Reject, Path: "/rules/0/afterSeries", Params: ProblemParams{ID: "s"}}
	bounded := Problem{Code: RuleValidityBounded, Severity: Warn, Path: "/rules/0/validTo"}
	cases := []struct {
		name                   string
		rFrom, rTo, sFrom, sTo string
		afterSeries            string
		want                   []Problem
	}{
		{"neither windowed", "", "", "", "", "s", nil},
		{"same window", "2025-01-01", "2030-01-01", "2025-01-01", "2030-01-01", "s", []Problem{bounded}},
		{"inside with a day to spare", "2025-01-02", "2029-12-31", "2025-01-01", "2030-01-01", "s", []Problem{bounded}},
		{"rule starts a day early", "2024-12-31", "2030-01-01", "2025-01-01", "2030-01-01", "s", []Problem{bounded, notInEffect}},
		{"rule with no validFrom", "", "2030-01-01", "2025-01-01", "2030-01-01", "s", []Problem{bounded, notInEffect}},
		{"rule ends a day late", "2025-01-01", "2030-01-02", "2025-01-01", "2030-01-01", "s", []Problem{bounded, notInEffect}},
		{"rule with no validTo", "2025-01-01", "", "2025-01-01", "2030-01-01", "s", []Problem{notInEffect}},
		{"unwindowed rule after a series with only validTo", "", "", "", "2025-01-01", "s", []Problem{notInEffect}},
		{"rule window empty", "2026-01-01", "2026-01-01", "2025-01-01", "2030-01-01", "s",
			[]Problem{{Code: ValidityEmpty, Severity: Reject, Path: "/rules/0"}}},
		// An empty rule window outside the series window: only the skip
		// keeps AFTER_SERIES_NOT_IN_EFFECT off.
		{"rule window empty outside the series window", "2024-01-01", "2024-01-01", "2025-01-01", "2030-01-01", "s",
			[]Problem{{Code: ValidityEmpty, Severity: Reject, Path: "/rules/0"}}},
		{"series window empty", "", "", "2026-01-01", "2026-01-01", "s",
			[]Problem{{Code: ValidityEmpty, Severity: Reject, Path: "/series/0"}}},
		{"afterSeries unknown", "", "", "2025-01-01", "2030-01-01", "zz",
			[]Problem{{Code: UnknownReference, Severity: Reject, Path: "/rules/0/afterSeries", Params: ProblemParams{ID: "zz"}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := mustDecode(t, rulesCase)
			s.Series[0].ValidFrom, s.Series[0].ValidTo = ruleDate(t, tc.sFrom), ruleDate(t, tc.sTo)
			s.Rules[0].ValidFrom, s.Rules[0].ValidTo = ruleDate(t, tc.rFrom), ruleDate(t, tc.rTo)
			s.Rules[0].AfterSeries = tc.afterSeries
			if got := Validate(s); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Validate =\n  %v\nwant\n  %v", got, tc.want)
			}
		})
	}
}

// TestValidateRuleValidityBounded: the RULE_VALIDITY_BOUNDED Warn (issue
// #63, Q135 (a)) on a booster, extraDose or sameProduct rule with a valid,
// finite validTo and a window that is not empty; never on a prePregnancy
// rule. rulesCase's product is made live, so a prePregnancy rule gets no
// PRE_PREGNANCY_NO_LIVE_PRODUCT Warn.
func TestValidateRuleValidityBounded(t *testing.T) {
	t.Parallel()
	bounded := func(i int) Problem {
		return Problem{Code: RuleValidityBounded, Severity: Warn, Path: "/rules/" + strconv.Itoa(i) + "/validTo"}
	}
	cases := []struct {
		name   string
		mutate func(t *testing.T, r []Rule) []Rule
		want   []Problem
	}{
		{"booster", func(t *testing.T, r []Rule) []Rule { r[0].ValidTo = ruleDate(t, "2030-01-01"); return r },
			[]Problem{bounded(0)}},
		{"extraDose", func(t *testing.T, r []Rule) []Rule { r[1].ValidTo = ruleDate(t, "2030-01-01"); return r },
			[]Problem{bounded(1)}},
		{"sameProduct", func(t *testing.T, r []Rule) []Rule { r[2].ValidTo = ruleDate(t, "2030-01-01"); return r },
			[]Problem{bounded(2)}},
		{"all three", func(t *testing.T, r []Rule) []Rule {
			for i := range r {
				r[i].ValidTo = ruleDate(t, "2030-01-01")
			}
			return r
		}, []Problem{bounded(0), bounded(1), bounded(2)}},
		{"prePregnancy", func(t *testing.T, r []Rule) []Rule {
			return append(r, Rule{ID: "pp", Kind: RulePrePregnancy, Disease: "d", ValidTo: ruleDate(t, "2030-01-01"),
				LeadTime: &Span{N: 3, Unit: Months}})
		}, nil},
		{"validFrom only", func(t *testing.T, r []Rule) []Rule { r[2].ValidFrom = ruleDate(t, "2030-01-01"); return r }, nil},
		{"empty window", func(t *testing.T, r []Rule) []Rule {
			r[2].ValidFrom, r[2].ValidTo = ruleDate(t, "2030-01-01"), ruleDate(t, "2030-01-01")
			return r
		}, []Problem{{Code: ValidityEmpty, Severity: Reject, Path: "/rules/2"}}},
		{"invalid validTo", func(_ *testing.T, r []Rule) []Rule { r[0].ValidTo = &Date{2025, 2, 30}; return r },
			[]Problem{{Code: InvalidValue, Severity: Reject, Path: "/rules/0/validTo", Params: ProblemParams{Value: Date{2025, 2, 30}.String()}}}},
		{"zero validTo", func(_ *testing.T, r []Rule) []Rule { r[1].ValidTo = &Date{}; return r },
			[]Problem{{Code: Required, Severity: Reject, Path: "/rules/1/validTo"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := mustDecode(t, rulesCase)
			s.Products[0].Live = true
			s.Rules = tc.mutate(t, s.Rules)
			if got := Validate(s); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Validate =\n  %v\nwant\n  %v", got, tc.want)
			}
		})
	}
}

// infoOnlyCase has a scheduled disease d with a live product and a series,
// and a disease i whose scheduling each case sets, with a non-live product
// q and no series.
const infoOnlyCase = `{
  "version": "v1",
  "diseases": [{"id": "d", "name": "D"}, {"id": "i", "name": "I"}],
  "products": [
    {"id": "p", "name": "P", "diseases": ["d"], "live": true},
    {"id": "q", "name": "Q", "diseases": ["i"], "live": false}
  ],
  "series": [{
    "id": "s", "disease": "d", "stage": "childhood",
    "plans": [{"id": "main", "doses": [{"minAge": "P6W", "recommended": {"from": "birth", "offset": "P2M"}}]}]
  }]
}`

// TestValidateInfoOnly: a rule of any kind and a series on an infoOnly or
// pregnancyInfoOnly disease are rejected with INVALID_VALUE and no params
// (issue #63, Q139 (a)); pregnancyConsider is rejected only on a
// pregnancyInfoOnly disease and is valid on an infoOnly one, where it adds
// IN_PREGNANCY to the infoOnly block (Q141). A scheduling outside
// the enum counts as scheduled here (it has its own Reject), and for a
// repeated disease ID the first disease wins.
func TestValidateInfoOnly(t *testing.T) {
	t.Parallel()
	invalid := func(path string) Problem { return Problem{Code: InvalidValue, Severity: Reject, Path: path} }
	series := Series{ID: "si", Disease: "i", Stage: Childhood, Plans: []Plan{{ID: "main", Doses: []DoseRule{{
		MinAge:      &Span{N: 6, Unit: Weeks},
		Recommended: Milestone{From: FromBirth, Offset: Span{N: 2, Unit: Months}},
	}}}}}
	booster := func(id string) Rule {
		return Rule{ID: id, Kind: RuleBooster, Disease: "i", AfterSeries: "si", Every: &Span{N: 10, Unit: Years},
			MinInterval: &Span{N: 5, Unit: Years}}
	}
	type change struct {
		series bool
		rules  []Rule
		mutate func(s *Snapshot)
	}
	cases := []struct {
		name string
		change
		want []Problem
	}{
		{"booster", change{series: true, rules: []Rule{booster("b")}},
			[]Problem{invalid("/series/1/disease"), invalid("/rules/0/disease")}},
		// Two boosters of an information-only disease that share days get
		// only the INVALID_VALUE, not also DUPLICATE_VALUE.
		{"overlapping boosters", change{series: true, rules: []Rule{booster("b"), booster("b2")}},
			[]Problem{invalid("/series/1/disease"), invalid("/rules/0/disease"), invalid("/rules/1/disease")}},
		{"extraDose", change{rules: []Rule{{ID: "x", Kind: RuleExtraDose, Disease: "i", Products: []string{"q"},
			MaxAgeAtDose: &Span{N: 1, Unit: Months}}}},
			[]Problem{invalid("/rules/0/disease")}},
		{"sameProduct", change{rules: []Rule{{ID: "sp", Kind: RuleSameProduct, Disease: "i"}}},
			[]Problem{invalid("/rules/0/disease")}},
		// The PRE_PREGNANCY_NO_LIVE_PRODUCT Warn is independent of the
		// Reject: i has only the non-live q.
		{"prePregnancy", change{rules: []Rule{{ID: "pp", Kind: RulePrePregnancy, Disease: "i", LeadTime: &Span{N: 3, Unit: Months}}}},
			[]Problem{invalid("/rules/0/disease"),
				{Code: PrePregnancyNoLiveProduct, Severity: Warn, Path: "/rules/0/disease", Params: ProblemParams{Disease: "i"}}}},
		{"series alone", change{series: true}, []Problem{invalid("/series/1/disease")}},
		{"rule on the scheduled disease", change{rules: []Rule{{ID: "sp", Kind: RuleSameProduct, Disease: "d"}}}, nil},
	}
	for _, sc := range []Scheduling{InfoOnly, PregnancyInfoOnly} {
		for _, tc := range cases {
			t.Run(string(sc)+"/"+tc.name, func(t *testing.T) {
				t.Parallel()
				s := mustDecode(t, infoOnlyCase)
				s.Diseases[1].Scheduling = &sc
				if tc.series {
					s.Series = append(s.Series, series)
				}
				s.Rules = append(s.Rules, tc.rules...)
				if tc.mutate != nil {
					tc.mutate(s)
				}
				if got := Validate(s); !reflect.DeepEqual(got, tc.want) {
					t.Errorf("Validate =\n  %v\nwant\n  %v", got, tc.want)
				}
			})
		}
		t.Run(string(sc)+"/pregnancyConsider", func(t *testing.T) {
			t.Parallel()
			s := mustDecode(t, infoOnlyCase)
			s.Diseases[1].Scheduling = &sc
			s.Diseases[1].PregnancyConsider = true
			var want []Problem
			if sc == PregnancyInfoOnly {
				want = []Problem{invalid("/diseases/1/pregnancyConsider")}
			}
			if got := Validate(s); !reflect.DeepEqual(got, want) {
				t.Errorf("Validate =\n  %v\nwant\n  %v", got, want)
			}
		})
	}
	other := []struct {
		name     string
		diseases func(info Scheduling) []Disease
		want     []Problem
	}{
		{"scheduling outside the enum", func(Scheduling) []Disease {
			bad := Scheduling("sometimes")
			return []Disease{{ID: "d", Name: "D"}, {ID: "i", Name: "I", Scheduling: &bad, PregnancyConsider: true}}
		}, []Problem{{Code: InvalidValue, Severity: Reject, Path: "/diseases/1/scheduling", Params: ProblemParams{Value: "sometimes"}}}},
		{"repeated ID, scheduled first", func(info Scheduling) []Disease {
			return []Disease{{ID: "d", Name: "D"}, {ID: "i", Name: "I"}, {ID: "i", Name: "I2", Scheduling: &info}}
		}, []Problem{{Code: DuplicateID, Severity: Reject, Path: "/diseases/2/id", Params: ProblemParams{ID: "i"}}}},
		{"repeated ID, infoOnly first", func(info Scheduling) []Disease {
			return []Disease{{ID: "d", Name: "D"}, {ID: "i", Name: "I", Scheduling: &info}, {ID: "i", Name: "I2"}}
		}, []Problem{
			{Code: DuplicateID, Severity: Reject, Path: "/diseases/2/id", Params: ProblemParams{ID: "i"}},
			invalid("/rules/0/disease"),
		}},
	}
	for _, tc := range other {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := mustDecode(t, infoOnlyCase)
			s.Diseases = tc.diseases(InfoOnly)
			s.Rules = []Rule{{ID: "sp", Kind: RuleSameProduct, Disease: "i"}}
			if got := Validate(s); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Validate =\n  %v\nwant\n  %v", got, tc.want)
			}
		})
	}
}

// TestValidateExtraDoseProductDisease: an extraDose rule's product lists
// the rule's disease (issue #63, E5). An unknown product keeps only
// UNKNOWN_REFERENCE, and an unknown rule disease gives no mismatch.
func TestValidateExtraDoseProductDisease(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		disease  string
		products []string
		want     []Problem
	}{
		{"product lists the disease", "d", []string{"p"}, nil},
		{"retired product lists the disease", "d", []string{"r"}, nil},
		{"product of another disease", "d", []string{"p", "q"},
			[]Problem{{Code: ProductDiseaseMismatch, Severity: Reject, Path: "/rules/1/products/1", Params: ProblemParams{Disease: "d", Product: "q"}}}},
		{"unknown product", "d", []string{"z"},
			[]Problem{{Code: UnknownReference, Severity: Reject, Path: "/rules/1/products/0", Params: ProblemParams{Product: "z"}}}},
		{"unknown disease", "zz", []string{"p", "q"},
			[]Problem{{Code: UnknownReference, Severity: Reject, Path: "/rules/1/disease", Params: ProblemParams{Disease: "zz"}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := mustDecode(t, rulesCase)
			s.Diseases = append(s.Diseases, Disease{ID: "e", Name: "E"})
			s.Products = append(s.Products,
				Product{ID: "q", Name: "Q", Diseases: []string{"e"}},
				Product{ID: "r", Name: "R", Diseases: []string{"d"}, Retired: true})
			s.Rules[1].Disease, s.Rules[1].Products = tc.disease, tc.products
			if got := Validate(s); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Validate =\n  %v\nwant\n  %v", got, tc.want)
			}
		})
	}
}

// TestDecodeRules: Decode rejects a malformed MonthDay (a decode error, so
// it has no testdata/validate case) and a rule or season window without a
// required member, as the schema does.
func TestDecodeRules(t *testing.T) {
	t.Parallel()
	season := strings.Replace(rulesCase, `"every": "P10Y"`, `"seasonWindow": {"from": "09-01", "to": "12-01"}`, 1)
	if _, err := Decode([]byte(season)); err != nil {
		t.Fatalf("Decode seasonal booster: %v", err)
	}
	for _, md := range []string{"02-29", "13-01", "00-10", "04-31", "9-01", "09-1", "09/01", "2026-09-01", ""} {
		doc := strings.Replace(season, `"from": "09-01"`, `"from": "`+md+`"`, 1)
		if _, err := Decode([]byte(doc)); err == nil {
			t.Errorf("Decode with seasonWindow.from %q succeeded, want an error", md)
		}
	}
	cases := []struct {
		name, doc string
		kind      contractjson.Kind
		pointer   string
	}{
		{"rule without kind", strings.Replace(rulesCase, `"kind": "sameProduct", `, ``, 1), contractjson.KindMissing, "/rules/2/kind"},
		{"rule without id", strings.Replace(rulesCase, `"id": "q", `, ``, 1), contractjson.KindMissing, "/rules/2/id"},
		{"rule without disease", strings.Replace(rulesCase, `, "disease": "d"}`, `}`, 1), contractjson.KindMissing, "/rules/2/disease"},
		{"season window without to", strings.Replace(season, `, "to": "12-01"`, ``, 1), contractjson.KindMissing, "/rules/0/seasonWindow/to"},
		{"null rules", `{"version": "v1", "diseases": [{"id": "d", "name": "D"}], "series": [], "rules": null}`, contractjson.KindNull, "/rules"},
	}
	for _, c := range cases {
		_, err := Decode([]byte(c.doc))
		var se *contractjson.Error
		if !errors.As(err, &se) || se.Kind != c.kind || se.Pointer != c.pointer {
			t.Errorf("%s: Decode error = %v, want %s at %q", c.name, err, c.kind, c.pointer)
		}
	}
}

// TestMonthDay covers ruleset.MonthDay's text form: exactly the schema's
// $defs/MonthDay pattern (a month and day of a non-leap year).
func TestMonthDay(t *testing.T) {
	t.Parallel()
	good := map[string]MonthDay{"01-01": {1, 1}, "02-28": {2, 28}, "09-01": {9, 1}, "12-31": {12, 31}, "04-30": {4, 30}}
	for in, want := range good {
		got, err := ParseMonthDay(in)
		if err != nil || got != want {
			t.Errorf("ParseMonthDay(%q) = %v, %v; want %v", in, got, err, want)
		}
		if b, err := got.MarshalText(); err != nil || string(b) != in {
			t.Errorf("MarshalText(%v) = %q, %v; want %q", got, b, err, in)
		}
	}
	for _, in := range []string{"", "02-29", "02-30", "13-01", "00-01", "01-00", "04-31", "1-01", "01-1", "01/01", "0101", "+1-01", "01-0a", "01-01 "} {
		if md, err := ParseMonthDay(in); err == nil {
			t.Errorf("ParseMonthDay(%q) = %v, want an error", in, md)
		}
	}
	for _, md := range []MonthDay{{}, {2, 29}, {13, 1}} {
		if _, err := md.MarshalText(); err == nil {
			t.Errorf("MarshalText(%s) succeeded, want an error", md)
		}
	}
}
