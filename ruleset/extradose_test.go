package ruleset

import (
	"reflect"
	"strconv"
	"testing"
)

// TestValidateExtraDoseProductOffered: the
// EXTRA_DOSE_PRODUCT_OFFERED_BEFORE_MAX_AGE Reject (issue #85, Q177,
// Q203–Q208). Disease d has products x and y; rule e (extraDose of d,
// products [x], maxAgeAtDose P2M unless a row says otherwise) is rule 0.
// A series offers x when it is x's own series, or a generic series on a
// day x has no series of its own, and its window overlaps e's. It offers x
// too early when, for some plan and dose k, the earliest age at which it
// can show dose k is not certainly at or after maxAgeAtDose: dose k's own
// minAge compared exactly, or a chain from the doses its walk can count
// (every plan of its rule versions, less tolerance) plus minInterval_k or
// minIntervalFromFirst_k, a month counting 28 days in the chain and 31 in
// maxAgeAtDose. startAge.min is no bound (Q204).
func TestValidateExtraDoseProductOffered(t *testing.T) {
	t.Parallel()
	span := func(s string) *Span {
		if s == "" {
			return nil
		}
		v, err := ParseSpan(s)
		if err != nil {
			t.Fatal(err)
		}
		return &v
	}
	date := func(s string) *Date {
		if s == "" {
			return nil
		}
		d, err := ParseDate(s)
		if err != nil {
			t.Fatal(err)
		}
		return &d
	}
	// dose is a dose rule: minAge, minInterval, minIntervalFromFirst ("" leaves
	// one out). The due offset is P1M from the previous dose when minAge is
	// empty, and P1M from birth otherwise.
	dose := func(minAge, minInterval, fromFirst string) DoseRule {
		d := DoseRule{MinAge: span(minAge), MinInterval: span(minInterval), MinIntervalFromFirst: span(fromFirst),
			Recommended: Milestone{From: FromBirth, Offset: Span{N: 1, Unit: Months}}}
		if minAge == "" {
			d.Recommended.From = FromPreviousDose
		}
		return d
	}
	tol := func(d DoseRule, t string) DoseRule { d.Tolerance = span(t); return d }
	series := func(id, product string, doses ...DoseRule) Series {
		sr := Series{ID: id, Disease: "d", Stage: Childhood, Plans: []Plan{{ID: "main", Doses: doses}}}
		if product != "" {
			sr.Product = &product
		}
		return sr
	}
	window := func(sr Series, from, to string) Series { sr.ValidFrom, sr.ValidTo = date(from), date(to); return sr }
	offered := func(j int, id, product string) Problem {
		return Problem{Code: ExtraDoseProductOfferedBeforeMaxAge, Severity: Reject, Path: "/rules/0/products/" + strconv.Itoa(j),
			Params: ProblemParams{ID: id, Product: product}}
	}
	type s = []Series
	cases := []struct {
		name   string
		series s
		mutate func(*Snapshot) // optional
		want   []Problem
	}{
		// The PR79:4 repro: x's own series shows dose 1 from birth.
		{"own series dose 1 minAge P0D", s{series("sx", "x", dose("P0D", "", "")), series("sy", "y", dose("P0D", "", ""))}, nil,
			[]Problem{offered(0, "sx", "x")}},
		{"own series dose 1 minAge P2M", s{series("sx", "x", dose("P2M", "", "")), series("sy", "y", dose("P0D", "", ""))}, nil, nil},
		// The lowest bracket shows dose 1 below its min (C8; Q204).
		{"startAge.min P2M is no bound", s{func() Series {
			sr := series("sx", "x", dose("P0D", "", ""))
			sr.StartAge = &StartAge{Min: *span("P2M")}
			return sr
		}(), series("sy", "y", dose("P0D", "", ""))}, nil, []Problem{offered(0, "sx", "x")}},
		// The 31/28 band: birth + P2M is 59 to 62 days after birth, so P8W (56
		// days) can fall before it and P9W (63 days) cannot.
		{"dose 1 minAge P8W, in the 31/28 band", s{series("sx", "x", dose("P8W", "", ""))}, nil,
			[]Problem{offered(0, "sx", "x")}},
		{"dose 1 minAge P9W", s{series("sx", "x", dose("P9W", "", ""))}, nil, nil},
		// Generic series: x has no series of its own.
		{"generic series offers x", s{series("g", "", dose("P0D", "", "")), series("sy", "y", dose("P2M", "", ""))}, nil,
			[]Problem{offered(0, "g", "x")}},
		{"x's own series covers the generic series", s{series("sx", "x", dose("P2M", "", "")), series("g", "", dose("P0D", "", ""))}, nil, nil},
		{"x's own series ends inside the generic series' window", s{window(series("sx", "x", dose("P2M", "", "")), "", "2025-01-01"),
			series("g", "", dose("P0D", "", ""))}, nil, []Problem{offered(0, "g", "x")}},
		{"x's own split series cover the generic series", s{window(series("sx", "x", dose("P2M", "", "")), "", "2025-01-01"),
			window(series("sx2", "x", dose("P2M", "", "")), "2025-01-01", ""), series("g", "", dose("P0D", "", ""))}, nil, nil},
		{"every series that offers x, in rule-set order", s{window(series("sx", "x", dose("P0D", "", "")), "", "2025-01-01"),
			series("g", "", dose("P0D", "", ""))}, nil, []Problem{offered(0, "sx", "x"), offered(0, "g", "x")}},
		// Windows.
		{"windows do not overlap", s{window(series("sx", "x", dose("P0D", "", "")), "", "2025-01-01"),
			window(series("sx2", "x", dose("P2M", "", "")), "2025-01-01", "")},
			func(sn *Snapshot) { sn.Rules[0].ValidFrom = date("2025-01-01") }, nil},
		{"windows overlap by one day", s{window(series("sx", "x", dose("P0D", "", "")), "", "2025-01-02"),
			window(series("sx2", "x", dose("P2M", "", "")), "2025-01-02", "")},
			func(sn *Snapshot) { sn.Rules[0].ValidFrom = date("2025-01-01") }, []Problem{offered(0, "sx", "x")}},
		// Dose k ≥ 2: the earliest age comes from the chain.
		{"dose 2 from minInterval", s{series("sx", "x", dose("P2M", "", ""), dose("", "P4W", ""))}, nil, nil},
		{"dose 2 with no minInterval and minAge P0D", s{series("sx", "x", dose("P2M", "", ""), dose("P0D", "", ""))}, nil,
			[]Problem{offered(0, "sx", "x")}},
		{"dose 3 from minIntervalFromFirst", s{series("sx", "x", dose("P2M", "", ""), dose("P2M", "", ""), dose("", "", "P1D"))}, nil, nil},
		// Tolerance lowers a counted dose: P60D − 7 + 1 < P60D, P60D − 7 + 7 = P60D.
		{"tolerance on dose 1, dose 2 minInterval P1D", s{series("sx", "x", tol(dose("P60D", "", ""), "P7D"), dose("", "P1D", ""))},
			func(sn *Snapshot) { sn.Rules[0].MaxAgeAtDose = span("P60D") }, []Problem{offered(0, "sx", "x")}},
		{"tolerance on dose 1, dose 2 minInterval P7D", s{series("sx", "x", tol(dose("P60D", "", ""), "P7D"), dose("", "P7D", ""))},
			func(sn *Snapshot) { sn.Rules[0].MaxAgeAtDose = span("P60D") }, nil},
		// A chain counts a month as 28 days and maxAgeAtDose's as 31: a dose 1
		// counted under the older version g-v1 at birth + P1M (2025-01-31 →
		// 2025-02-28) puts dose 2 of g-v2 on 2025-03-28, before 2025-03-31.
		{"month chain through an older version", s{window(series("g-v1", "", dose("P1M", "", ""), dose("", "P1M", "")), "", "2025-03-01"),
			window(series("g-v2", "", dose("P2M", "", ""), dose("", "P1M", "")), "2025-03-01", "")},
			func(sn *Snapshot) { sn.Rules[0].ValidFrom = date("2025-03-01") }, []Problem{offered(0, "g-v2", "x")}},
		{"month chain with room", s{window(series("g-v1", "", dose("P1M", "", ""), dose("", "P5W", "")), "", "2025-03-01"),
			window(series("g-v2", "", dose("P2M", "", ""), dose("", "P5W", "")), "2025-03-01", "")},
			func(sn *Snapshot) { sn.Rules[0].ValidFrom = date("2025-03-01") }, nil},
		// Another product's own series is no rule version of x's series.
		{"another product's early series", s{series("sx", "x", dose("P2M", "", ""), dose("", "P4W", "")), series("sy", "y", dose("P0D", "", ""))}, nil, nil},
		{"an older series of x counts early", s{window(series("sx-v1", "x", dose("P0D", "", ""), dose("", "P4W", "")), "", "2020-01-01"),
			window(series("sx-v2", "x", dose("P2M", "", ""), dose("", "P4W", "")), "2020-01-01", "")},
			func(sn *Snapshot) { sn.Rules[0].ValidFrom = date("2020-01-01") }, []Problem{offered(0, "sx-v2", "x")}},
		{"a generic series is no version of x's series", s{window(series("sx", "x", dose("P2M", "", ""), dose("", "P4W", "")), "2020-01-01", ""),
			window(series("g", "", dose("P0D", "", ""), dose("", "P4W", "")), "", "2020-01-01")},
			func(sn *Snapshot) { sn.Rules[0].ValidFrom = date("2020-01-01") }, nil},
		{"an older series of y counts early in the generic series", s{window(series("sy-v1", "y", dose("P0D", "", ""), dose("", "P4W", "")), "", "2020-01-01"),
			window(series("g", "", dose("P2M", "", ""), dose("", "P4W", "")), "2020-01-01", "")},
			func(sn *Snapshot) { sn.Rules[0].ValidFrom = date("2020-01-01") }, []Problem{offered(0, "g", "x")}},
		// Products.
		{"a retired product is never offered", s{series("sx", "x", dose("P0D", "", ""))},
			func(sn *Snapshot) { sn.Products[0].Retired = true }, nil},
		{"each listed product", s{series("sx", "x", dose("P0D", "", "")), series("sy", "y", dose("P0D", "", ""))},
			func(sn *Snapshot) { sn.Rules[0].Products = []string{"x", "y"} }, []Problem{offered(0, "sx", "x"), offered(1, "sy", "y")}},
		{"an invalid maxAgeAtDose gets only its own problem", s{series("sx", "x", dose("P0D", "", ""))},
			func(sn *Snapshot) { sn.Rules[0].MaxAgeAtDose = &Span{N: 1000, Unit: Years} },
			[]Problem{{Code: InvalidValue, Severity: Reject, Path: "/rules/0/maxAgeAtDose", Params: ProblemParams{Value: (&Span{N: 1000, Unit: Years}).String()}}}},
		{"a rule of an infoOnly disease gets only its own problem", s{series("sx", "x", dose("P0D", "", ""))},
			func(sn *Snapshot) {
				sn.Diseases = append(sn.Diseases, Disease{ID: "i", Name: "I", Scheduling: new(InfoOnly)})
				sn.Products[0].Diseases = []string{"d", "i"}
				sn.Series = append(sn.Series, Series{ID: "si", Disease: "i", Product: new("x"), Stage: Childhood,
					Plans: []Plan{{ID: "main", Doses: []DoseRule{dose("P0D", "", "")}}}})
				sn.Rules[0].Disease = "i"
			},
			[]Problem{{Code: InvalidValue, Severity: Reject, Path: "/series/1/disease"}, {Code: InvalidValue, Severity: Reject, Path: "/rules/0/disease"}}},
		{"maxAgeAtDose P0D sets nothing aside", s{series("sx", "x", dose("P0D", "", ""))},
			func(sn *Snapshot) { sn.Rules[0].MaxAgeAtDose = span("P0D") }, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			snap := &Snapshot{
				Version:  "v1",
				Diseases: []Disease{{ID: "d", Name: "D"}},
				Products: []Product{{ID: "x", Name: "X", Diseases: []string{"d"}}, {ID: "y", Name: "Y", Diseases: []string{"d"}}},
				Series:   tc.series,
				Rules:    []Rule{{ID: "e", Kind: RuleExtraDose, Disease: "d", Products: []string{"x"}, MaxAgeAtDose: span("P2M")}},
			}
			if tc.mutate != nil {
				tc.mutate(snap)
			}
			if got := Validate(snap); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Validate =\n  %v\nwant\n  %v", got, tc.want)
			}
		})
	}
}
