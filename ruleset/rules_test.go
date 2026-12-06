package ruleset

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/fugo101/vaxbook/ruleset/contractjson"
)

// rulesCase is a well-formed snapshot with one rule of each kind (issue
// #17), which the cases below break.
const rulesCase = `{
  "version": "v1",
  "diseases": [{"id": "d", "name": "D"}],
  "products": [{"id": "p", "name": "P", "diseases": ["d"], "live": false}],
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
		{"booster successor", func(r []Rule) []Rule {
			r[0].ValidTo = date("2026-01-01")
			return append(r, successor("2026-01-01"))
		}, nil},
		{"booster windows sharing one day", func(r []Rule) []Rule {
			r[0].ValidTo = date("2026-01-02")
			return append(r, successor("2026-01-01"))
		}, []Problem{{Code: DuplicateValue, Severity: Reject, Path: "/rules/3/disease", Params: ProblemParams{Disease: "d"}}}},
		// A prePregnancy rule's leadTime (issue #18 In scope 2): the zero and
		// the invalid Span reach Validate only from Go; the missing one is
		// testdata/validate/reject-rule-pre-pregnancy-lead-time.json.
		{"zero leadTime", func(r []Rule) []Rule {
			return append(r, Rule{ID: "pp", Kind: RulePrePregnancy, Disease: "d", LeadTime: &Span{}})
		}, []Problem{required("/rules/3/leadTime")}},
		{"invalid leadTime", func(r []Rule) []Rule {
			return append(r, Rule{ID: "pp", Kind: RulePrePregnancy, Disease: "d", LeadTime: &Span{N: 1000, Unit: Years}})
		}, []Problem{invalid("/rules/3/leadTime", Span{N: 1000, Unit: Years}.String())}},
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
