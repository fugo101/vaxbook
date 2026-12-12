package ruleset

import (
	"reflect"
	"strconv"
	"testing"
)

// bracketSeries builds a series of disease d with one dose per plan: plan j
// has dose-1 minimum age minAges[j] ("" for none). product "" is a generic
// series, and min "" leaves out startAge (max "" is open-ended).
func bracketSeries(t *testing.T, id, product, min, max string, minAges ...string) Series {
	t.Helper()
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
	sr := Series{ID: id, Disease: "d", Stage: Childhood}
	if product != "" {
		sr.Product = &product
	}
	if min != "" {
		sr.StartAge = &StartAge{Min: *span(min), Max: span(max)}
	}
	for j, a := range minAges {
		sr.Plans = append(sr.Plans, Plan{ID: "p" + strconv.Itoa(j), Doses: []DoseRule{{
			MinAge:      span(a),
			Recommended: Milestone{From: FromBirth, Offset: Span{N: 1, Unit: Years}},
		}}})
	}
	return sr
}

// TestValidateStartAge covers the S3b checks of start-age brackets (SAD
// §5.2, EQ26, issue #23): START_AGE_EMPTY, START_AGE_REQUIRED,
// START_AGE_OVERLAP and the two dose-1 Warns, with the conservative span
// comparison (a month counts 31 days on the side that must be smaller and
// 28 days on the other, unless both sides are in one unit family).
func TestValidateStartAge(t *testing.T) {
	t.Parallel()
	problem := func(sev Severity, code ProblemCode, path string, params ProblemParams) Problem {
		return Problem{Code: code, Severity: sev, Path: path, Params: params}
	}
	reject := func(code ProblemCode, path string, params ProblemParams) Problem {
		return problem(Reject, code, path, params)
	}
	warn := func(code ProblemCode, path string, params ProblemParams) Problem {
		return problem(Warn, code, path, params)
	}
	type s = []Series
	cases := []struct {
		name   string
		series func(t *testing.T) s
		want   []Problem
	}{
		{"valid product group", func(t *testing.T) s {
			return s{bracketSeries(t, "young", "p", "P9Y", "P15Y", "P9Y"), bracketSeries(t, "old", "p", "P15Y", "", "P9Y")}
		}, nil},
		{"one series without a bracket (C8)", func(t *testing.T) s { return s{bracketSeries(t, "a", "", "", "", "P0D")} }, nil},
		{"product and generic series are two groups", func(t *testing.T) s {
			return s{bracketSeries(t, "a", "p", "", "", "P0D"), bracketSeries(t, "b", "", "", "", "P0D")}
		}, nil},

		{"empty: equal bounds", func(t *testing.T) s { return s{bracketSeries(t, "a", "", "P1Y", "P1Y", "P0D")} },
			[]Problem{reject(StartAgeEmpty, "/series/0/startAge", ProblemParams{})}},
		{"empty: reversed bounds", func(t *testing.T) s { return s{bracketSeries(t, "a", "", "P2Y", "P1Y", "P0D")} },
			[]Problem{reject(StartAgeEmpty, "/series/0/startAge", ProblemParams{})}},
		{"empty: 4 weeks to 1 month (a 28-day month)", func(t *testing.T) s { return s{bracketSeries(t, "a", "", "P4W", "P1M", "P0D")} },
			[]Problem{reject(StartAgeEmpty, "/series/0/startAge", ProblemParams{})}},
		{"not empty: 27 days to 1 month", func(t *testing.T) s { return s{bracketSeries(t, "a", "", "P27D", "P1M", "P0D")} }, nil},
		// An empty bracket with valid spans still takes part in the overlap
		// check.
		{"empty and overlapping", func(t *testing.T) s {
			return s{bracketSeries(t, "a", "", "P0D", "P2Y", "P0D"), bracketSeries(t, "b", "", "P1Y", "P12M", "P0D")}
		}, []Problem{
			reject(StartAgeEmpty, "/series/1/startAge", ProblemParams{}),
			reject(StartAgeOverlap, "/series/1/startAge", ProblemParams{ID: "a"}),
		}},
		{"empty, touching the earlier bracket", func(t *testing.T) s {
			return s{bracketSeries(t, "a", "", "P12M", "P13M", "P0D"), bracketSeries(t, "b", "", "P1Y", "P12M", "P0D")}
		}, []Problem{reject(StartAgeEmpty, "/series/1/startAge", ProblemParams{})}},

		{"required: generic group", func(t *testing.T) s {
			return s{bracketSeries(t, "a", "", "P0D", "P1Y", "P0D"), bracketSeries(t, "b", "", "", "", "P0D")}
		}, []Problem{reject(StartAgeRequired, "/series/1", ProblemParams{Disease: "d"})}},
		{"required: product group, every series", func(t *testing.T) s {
			return s{bracketSeries(t, "a", "p", "", "", "P0D"), bracketSeries(t, "b", "", "", "", "P0D"), bracketSeries(t, "c", "p", "", "", "P0D")}
		}, []Problem{
			reject(StartAgeRequired, "/series/0", ProblemParams{Disease: "d", Product: "p"}),
			reject(StartAgeRequired, "/series/2", ProblemParams{Disease: "d", Product: "p"}),
		}},
		{"required: before the series' own problems", func(t *testing.T) s {
			b := bracketSeries(t, "", "", "", "", "P0D")
			b.Stage = ""
			return s{bracketSeries(t, "a", "", "P0D", "P1Y", "P0D"), b}
		}, []Problem{
			reject(StartAgeRequired, "/series/1", ProblemParams{Disease: "d"}),
			reject(Required, "/series/1/id", ProblemParams{}),
			reject(Required, "/series/1/stage", ProblemParams{}),
		}},

		{"overlap", func(t *testing.T) s {
			return s{bracketSeries(t, "young", "", "P9Y", "P15Y", "P9Y"), bracketSeries(t, "old", "", "P14Y", "", "P9Y")}
		}, []Problem{reject(StartAgeOverlap, "/series/1/startAge", ProblemParams{ID: "young"})}},
		{"overlap: 30 days against 1 month", func(t *testing.T) s {
			return s{bracketSeries(t, "a", "", "P0D", "P30D", "P0D"), bracketSeries(t, "b", "", "P1M", "P2M", "P0D")}
		}, []Problem{reject(StartAgeOverlap, "/series/1/startAge", ProblemParams{ID: "a"})}},
		{"disjoint: 28 days against 1 month", func(t *testing.T) s {
			return s{bracketSeries(t, "a", "", "P0D", "P28D", "P0D"), bracketSeries(t, "b", "", "P1M", "P2M", "P0D")}
		}, nil},
		{"disjoint: later series first", func(t *testing.T) s {
			return s{bracketSeries(t, "old", "", "P5Y", "", "P0D"), bracketSeries(t, "young", "", "P0D", "P5Y", "P0D")}
		}, nil},
		{"overlap: two open-ended brackets", func(t *testing.T) s {
			return s{bracketSeries(t, "a", "", "P1Y", "", "P0D"), bracketSeries(t, "b", "", "P2Y", "", "P0D")}
		}, []Problem{reject(StartAgeOverlap, "/series/1/startAge", ProblemParams{ID: "a"})}},
		{"overlap: two earlier series", func(t *testing.T) s {
			return s{bracketSeries(t, "a", "", "P0D", "P1Y", "P0D"), bracketSeries(t, "b", "", "P1Y", "P2Y", "P0D"),
				bracketSeries(t, "c", "", "P6M", "P18M", "P0D")}
		}, []Problem{
			reject(StartAgeOverlap, "/series/2/startAge", ProblemParams{ID: "a"}),
			reject(StartAgeOverlap, "/series/2/startAge", ProblemParams{ID: "b"}),
		}},
		{"overlap: other groups do not count", func(t *testing.T) s {
			return s{bracketSeries(t, "a", "", "P0D", "P1Y", "P0D"), bracketSeries(t, "b", "p", "P0D", "P1Y", "P0D"),
				bracketSeries(t, "c", "q", "P0D", "P1Y", "P0D")}
		}, nil},

		{"above: 10 years against 9", func(t *testing.T) s { return s{bracketSeries(t, "a", "", "P9Y", "", "P10Y")} },
			[]Problem{warn(FirstDoseMinAgeAboveStartAge, "/series/0/plans/0/doses/0/minAge", ProblemParams{})}},
		{"not above: 4 weeks against 1 month", func(t *testing.T) s { return s{bracketSeries(t, "a", "", "P1M", "", "P4W")} }, nil},
		{"above: 6 weeks against 1 month", func(t *testing.T) s { return s{bracketSeries(t, "a", "", "P1M", "", "P6W")} },
			[]Problem{warn(FirstDoseMinAgeAboveStartAge, "/series/0/plans/0/doses/0/minAge", ProblemParams{})}},
		{"above: in a second plan only", func(t *testing.T) s { return s{bracketSeries(t, "a", "", "P9Y", "", "P9Y", "P108M", "P109M")} },
			[]Problem{warn(FirstDoseMinAgeAboveStartAge, "/series/0/plans/2/doses/0/minAge", ProblemParams{})}},

		{"same: 1 year against 12 months", func(t *testing.T) s {
			return s{bracketSeries(t, "a", "", "P1Y", "P2Y", "P1Y"), bracketSeries(t, "b", "", "P2Y", "", "P12M")}
		}, nil},
		{"differs: 52 weeks against 12 months", func(t *testing.T) s {
			return s{bracketSeries(t, "a", "", "P1Y", "P2Y", "P12M"), bracketSeries(t, "b", "", "P2Y", "", "P52W")}
		}, []Problem{warn(FirstDoseMinAgeDiffers, "/series/1/plans/0/doses/0/minAge", ProblemParams{ID: "a"})}},
		{"same: zero in either family", func(t *testing.T) s {
			return s{bracketSeries(t, "a", "", "P1Y", "P2Y", "P0D"), bracketSeries(t, "b", "", "P2Y", "", "P0M")}
		}, nil},
		{"differs: a second plan of the first series", func(t *testing.T) s {
			return s{bracketSeries(t, "a", "p", "P1Y", "P2Y", "P1Y", "P6M"), bracketSeries(t, "b", "p", "P2Y", "", "P12M")}
		}, []Problem{warn(FirstDoseMinAgeDiffers, "/series/0/plans/1/doses/0/minAge", ProblemParams{ID: "a"})}},
		{"differs: only within a group", func(t *testing.T) s {
			return s{bracketSeries(t, "a", "", "P1Y", "P2Y", "P1Y"), bracketSeries(t, "b", "p", "P1Y", "", "P6M")}
		}, nil},
		{"differs: above too, each once", func(t *testing.T) s {
			return s{bracketSeries(t, "a", "", "P1Y", "P2Y", "P1Y"), bracketSeries(t, "b", "", "P2Y", "", "P3Y")}
		}, []Problem{
			reject(FirstDoseMinAgeAboveReach, "/series/1", ProblemParams{ID: "a"}),
			warn(FirstDoseMinAgeAboveStartAge, "/series/1/plans/0/doses/0/minAge", ProblemParams{}),
			warn(FirstDoseMinAgeDiffers, "/series/1/plans/0/doses/0/minAge", ProblemParams{ID: "a"}),
		}},
		{"differs: series without a bracket still compared", func(t *testing.T) s {
			return s{bracketSeries(t, "a", "", "P1Y", "P2Y", "P1Y"), bracketSeries(t, "b", "", "", "", "P6M")}
		}, []Problem{
			reject(StartAgeRequired, "/series/1", ProblemParams{Disease: "d"}),
			warn(FirstDoseMinAgeDiffers, "/series/1/plans/0/doses/0/minAge", ProblemParams{ID: "a"}),
		}},
		{"differs: no reference without a dose-1 minimum age", func(t *testing.T) s {
			return s{bracketSeries(t, "a", "", "P1Y", "P2Y", ""), bracketSeries(t, "b", "", "P2Y", "", "P6M")}
		}, []Problem{reject(DoseRuleNoMinimum, "/series/0/plans/0/doses/0", ProblemParams{})}},
		// A bracket with an invalid span (Go-built, decode rejects it) gets
		// only the span problem: no START_AGE_EMPTY, overlap or dose-1 Warn
		// for that bracket (issue #23). The other series of its group keep
		// their checks, the comparison with plan 0 of the group's first
		// series included, whose dose-1 minimum age is still valid.
		{"invalid bracket: no overlap with it", func(t *testing.T) s {
			a := bracketSeries(t, "a", "", "P1Y", "P2Y", "P1Y")
			a.StartAge.Max = &Span{N: 1000, Unit: Years}
			return s{a, bracketSeries(t, "b", "", "P2Y", "P3Y", "P1Y")}
		}, []Problem{reject(InvalidValue, "/series/0/startAge/max", ProblemParams{Value: Span{N: 1000, Unit: Years}.String()})}},
		{"invalid bracket: no overlap or dose-1 Warn of its own", func(t *testing.T) s {
			b := bracketSeries(t, "b", "", "P18M", "P2Y", "P3Y")
			b.StartAge.Max = &Span{N: 1000, Unit: Years}
			return s{bracketSeries(t, "a", "", "P1Y", "P2Y", "P1Y"), b}
		}, []Problem{reject(InvalidValue, "/series/1/startAge/max", ProblemParams{Value: Span{N: 1000, Unit: Years}.String()})}},
		{"invalid first bracket: the group is still compared with it", func(t *testing.T) s {
			a := bracketSeries(t, "a", "", "P1Y", "P15Y", "P9Y")
			a.StartAge.Min = Span{N: 1000, Unit: Years}
			return s{a, bracketSeries(t, "b", "", "P15Y", "", "P12Y")}
		}, []Problem{
			reject(InvalidValue, "/series/0/startAge/min", ProblemParams{Value: Span{N: 1000, Unit: Years}.String()}),
			warn(FirstDoseMinAgeDiffers, "/series/1/plans/0/doses/0/minAge", ProblemParams{ID: "a"}),
		}},
		// FIRST_DOSE_MIN_AGE_ABOVE_REACH (issue #95, Q239–Q242): dose 1's
		// minAge in every plan of a bracket above another of its group is
		// at most its min and, on each day, at most where its reach starts.
		{"above reach: the issue's shape (xcn)", func(t *testing.T) s {
			return s{bracketSeries(t, "c", "", "P0D", "P12M", "P12M"), bracketSeries(t, "u", "", "P12M", "", "P18M")}
		}, []Problem{
			warn(FirstDoseMinAgeAboveStartAge, "/series/0/plans/0/doses/0/minAge", ProblemParams{}),
			reject(FirstDoseMinAgeAboveReach, "/series/1", ProblemParams{ID: "c"}),
			warn(FirstDoseMinAgeAboveStartAge, "/series/1/plans/0/doses/0/minAge", ProblemParams{}),
			warn(FirstDoseMinAgeDiffers, "/series/1/plans/0/doses/0/minAge", ProblemParams{ID: "c"}),
		}},
		{"above reach: at the min, no gap", func(t *testing.T) s {
			return s{bracketSeries(t, "c", "", "P0D", "P12M", "P0D"), bracketSeries(t, "u", "", "P12M", "", "P1Y")}
		}, []Problem{warn(FirstDoseMinAgeDiffers, "/series/1/plans/0/doses/0/minAge", ProblemParams{ID: "c"})}},
		{"above reach: at the min, over a gap", func(t *testing.T) s {
			return s{bracketSeries(t, "c", "", "P0D", "P12M", "P0D"), bracketSeries(t, "u", "", "P18M", "", "P18M")}
		}, []Problem{
			reject(FirstDoseMinAgeAboveReach, "/series/1", ProblemParams{ID: "c"}),
			warn(FirstDoseMinAgeDiffers, "/series/1/plans/0/doses/0/minAge", ProblemParams{ID: "c"}),
		}},
		{"above reach: at the floor, over a gap", func(t *testing.T) s {
			return s{bracketSeries(t, "c", "", "P0D", "P12M", "P0D"), bracketSeries(t, "u", "", "P18M", "", "P12M")}
		}, []Problem{warn(FirstDoseMinAgeDiffers, "/series/1/plans/0/doses/0/minAge", ProblemParams{ID: "c"})}},
		{"above reach: weeks against the floor in months is the 28/31-day band", func(t *testing.T) s {
			return s{bracketSeries(t, "c", "", "P0D", "P12M", "P0D"), bracketSeries(t, "u", "", "P18M", "", "P52W")}
		}, []Problem{
			reject(FirstDoseMinAgeAboveReach, "/series/1", ProblemParams{ID: "c"}),
			warn(FirstDoseMinAgeDiffers, "/series/1/plans/0/doses/0/minAge", ProblemParams{ID: "c"}),
		}},
		{"above reach: weeks against the min in months is the 28/31-day band", func(t *testing.T) s {
			c := bracketSeries(t, "c", "", "P0D", "P12M", "P0D")
			c.ValidTo = ruleDate(t, "2025-01-01")
			u := bracketSeries(t, "u", "", "P12M", "", "P52W")
			u.ValidFrom = ruleDate(t, "2025-01-01")
			return s{c, u}
		}, []Problem{
			reject(FirstDoseMinAgeAboveReach, "/series/1", ProblemParams{ID: "c"}),
			warn(FirstDoseMinAgeAboveStartAge, "/series/1/plans/0/doses/0/minAge", ProblemParams{}),
		}},
		{"above reach: a bracket whose min is in the band below is lower", func(t *testing.T) s {
			c := bracketSeries(t, "c", "", "P1M", "", "P0D")
			c.ValidTo = ruleDate(t, "2025-01-01")
			u := bracketSeries(t, "u", "", "P30D", "", "P31D")
			u.ValidFrom = ruleDate(t, "2025-01-01")
			return s{c, u}
		}, []Problem{
			reject(FirstDoseMinAgeAboveReach, "/series/1", ProblemParams{ID: "c"}),
			warn(FirstDoseMinAgeAboveStartAge, "/series/1/plans/0/doses/0/minAge", ProblemParams{}),
		}},
		{"above reach: a gap under a bracket in another window is not a floor", func(t *testing.T) s {
			c := bracketSeries(t, "c", "", "P0D", "P12M", "P0D")
			c.ValidTo = ruleDate(t, "2025-01-01")
			u := bracketSeries(t, "u", "", "P18M", "", "P18M")
			u.ValidFrom = ruleDate(t, "2025-01-01")
			return s{c, u}
		}, nil},
		{"above reach: none for a series with an empty window", func(t *testing.T) s {
			u := bracketSeries(t, "u", "", "P12M", "", "P18M")
			u.ValidFrom, u.ValidTo = ruleDate(t, "2025-01-01"), ruleDate(t, "2025-01-01")
			return s{bracketSeries(t, "c", "", "P0D", "P12M", "P0D"), u}
		}, []Problem{
			reject(ValidityEmpty, "/series/1", ProblemParams{}),
			warn(FirstDoseMinAgeAboveStartAge, "/series/1/plans/0/doses/0/minAge", ProblemParams{}),
		}},
		{"above reach: every plan is checked", func(t *testing.T) s {
			return s{bracketSeries(t, "c", "", "P0D", "P12M", "P0D"), bracketSeries(t, "u", "", "P12M", "", "P0D", "P18M")}
		}, []Problem{
			reject(FirstDoseMinAgeAboveReach, "/series/1", ProblemParams{ID: "c"}),
			warn(FirstDoseMinAgeAboveStartAge, "/series/1/plans/1/doses/0/minAge", ProblemParams{}),
			warn(FirstDoseMinAgeDiffers, "/series/1/plans/1/doses/0/minAge", ProblemParams{ID: "c"}),
		}},
		{"above reach: one Reject per series, id the first lower series", func(t *testing.T) s {
			return s{
				bracketSeries(t, "c", "", "P0D", "P6M", "P0D"), bracketSeries(t, "e", "", "P6M", "P12M", "P6M"),
				bracketSeries(t, "u", "", "P12M", "", "P18M"),
			}
		}, []Problem{
			warn(FirstDoseMinAgeDiffers, "/series/1/plans/0/doses/0/minAge", ProblemParams{ID: "c"}),
			reject(FirstDoseMinAgeAboveReach, "/series/2", ProblemParams{ID: "c"}),
			warn(FirstDoseMinAgeAboveStartAge, "/series/2/plans/0/doses/0/minAge", ProblemParams{}),
			warn(FirstDoseMinAgeDiffers, "/series/2/plans/0/doses/0/minAge", ProblemParams{ID: "c"}),
		}},
		{"above reach: the lowest bracket is not bounded", func(t *testing.T) s {
			return s{bracketSeries(t, "c", "", "P0D", "P12M", "P6M"), bracketSeries(t, "u", "", "P12M", "", "P6M")}
		}, []Problem{warn(FirstDoseMinAgeAboveStartAge, "/series/0/plans/0/doses/0/minAge", ProblemParams{})}},
		{"above reach: only within a group", func(t *testing.T) s {
			return s{bracketSeries(t, "c", "p", "P0D", "P12M", "P0D"), bracketSeries(t, "u", "q", "P12M", "", "P18M")}
		}, []Problem{warn(FirstDoseMinAgeAboveStartAge, "/series/1/plans/0/doses/0/minAge", ProblemParams{})}},
		{"above reach: a lower bracket in another window still bounds by the min", func(t *testing.T) s {
			c := bracketSeries(t, "c", "", "P0D", "P12M", "P0D")
			c.ValidTo = ruleDate(t, "2025-01-01")
			u := bracketSeries(t, "u", "", "P12M", "", "P18M")
			u.ValidFrom = ruleDate(t, "2025-01-01")
			return s{c, u}
		}, []Problem{
			reject(FirstDoseMinAgeAboveReach, "/series/1", ProblemParams{ID: "c"}),
			warn(FirstDoseMinAgeAboveStartAge, "/series/1/plans/0/doses/0/minAge", ProblemParams{}),
		}},
		{"above reach: the bracket below ends, so the reach grows down", func(t *testing.T) s {
			e := bracketSeries(t, "e", "", "P6M", "P12M", "P6M")
			e.ValidTo = ruleDate(t, "2025-01-01")
			return s{bracketSeries(t, "c", "", "P0D", "P6M", "P0D"), e, bracketSeries(t, "u", "", "P12M", "", "P12M")}
		}, []Problem{
			warn(FirstDoseMinAgeDiffers, "/series/1/plans/0/doses/0/minAge", ProblemParams{ID: "c"}),
			reject(FirstDoseMinAgeAboveReach, "/series/2", ProblemParams{ID: "c"}),
			warn(FirstDoseMinAgeDiffers, "/series/2/plans/0/doses/0/minAge", ProblemParams{ID: "c"}),
		}},
		{"above reach: a bracket below that covers the same days", func(t *testing.T) s {
			e := bracketSeries(t, "e", "", "P6M", "P12M", "P6M")
			e.ValidTo = ruleDate(t, "2025-01-01")
			u := bracketSeries(t, "u", "", "P12M", "", "P12M")
			u.ValidTo = ruleDate(t, "2025-01-01")
			return s{bracketSeries(t, "c", "", "P0D", "P6M", "P0D"), e, u}
		}, []Problem{
			warn(FirstDoseMinAgeDiffers, "/series/1/plans/0/doses/0/minAge", ProblemParams{ID: "c"}),
			warn(FirstDoseMinAgeDiffers, "/series/2/plans/0/doses/0/minAge", ProblemParams{ID: "c"}),
		}},
		{"above reach: a lower series with an empty window is ignored", func(t *testing.T) s {
			c := bracketSeries(t, "c", "", "P0D", "P12M", "P0D")
			c.ValidFrom, c.ValidTo = ruleDate(t, "2025-01-01"), ruleDate(t, "2025-01-01")
			return s{c, bracketSeries(t, "u", "", "P12M", "", "P18M")}
		}, []Problem{
			reject(ValidityEmpty, "/series/0", ProblemParams{}),
			warn(FirstDoseMinAgeAboveStartAge, "/series/1/plans/0/doses/0/minAge", ProblemParams{}),
		}},
		{"warns after the earlier series' problems", func(t *testing.T) s {
			a := bracketSeries(t, "a", "", "P1Y", "P2Y", "P1Y")
			a.Stage = "teen"
			return s{a, bracketSeries(t, "b", "", "P2Y", "", "P6M")}
		}, []Problem{
			reject(InvalidValue, "/series/0/stage", ProblemParams{Value: "teen"}),
			warn(FirstDoseMinAgeDiffers, "/series/1/plans/0/doses/0/minAge", ProblemParams{ID: "a"}),
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			snap := &Snapshot{
				Version:  "v1",
				Diseases: []Disease{{ID: "d", Name: "D"}},
				Products: []Product{{ID: "p", Name: "P", Diseases: []string{"d"}}, {ID: "q", Name: "Q", Diseases: []string{"d"}}},
				Series:   tc.series(t),
			}
			if got := Validate(snap); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Validate =\n  %v\nwant\n  %v", got, tc.want)
			}
		})
	}
}

// TestSpanComparison pins the conservative comparison of two spans that
// Validate uses for brackets (SAD §5.2): exact within one unit family, and
// across families a month counts 31 days on the smaller side and 28 on the
// larger.
func TestSpanComparison(t *testing.T) {
	t.Parallel()
	cases := []struct {
		a, b         string
		atMost, less bool
	}{
		{"P1Y", "P12M", true, false},
		{"P12M", "P1Y", true, false},
		{"P11M", "P1Y", true, true},
		{"P1W", "P7D", true, false},
		{"P6D", "P1W", true, true},
		{"P4W", "P1M", true, false},
		{"P27D", "P1M", true, true},
		{"P29D", "P1M", false, false},
		{"P1M", "P31D", true, false},
		{"P1M", "P32D", true, true},
		{"P1M", "P30D", false, false},
		{"P0D", "P0M", true, false},
		{"P0M", "P1D", true, true},
		{"P0W", "P0Y", true, false},
		{"P47W", "P1Y", true, true},
		{"P48W", "P1Y", true, false},
		{"P52W", "P1Y", false, false},
	}
	for _, c := range cases {
		a, err := ParseSpan(c.a)
		if err != nil {
			t.Fatal(err)
		}
		b, err := ParseSpan(c.b)
		if err != nil {
			t.Fatal(err)
		}
		if got := SpanAtMost(a, b); got != c.atMost {
			t.Errorf("SpanAtMost(%s, %s) = %v, want %v", c.a, c.b, got, c.atMost)
		}
		if got := spanLess(a, b); got != c.less {
			t.Errorf("spanLess(%s, %s) = %v, want %v", c.a, c.b, got, c.less)
		}
	}
}

// TestValidateDuePastBracketMax: the DUE_PAST_BRACKET_MAX Warn (issue #63;
// kept after #46 as an authoring hint, Q135 (a), Q147). A bracket's dose-1
// due date (birth + offset) or overdue date (+ max(buffer, 7 days)) can lie
// at or past its max, and a bracket certainly above it in the same product group, of a
// series whose window overlaps, has its own maxAgeStart or maxAgeComplete.
// "Certainly before" subtracts the common unit family first: with offset
// and max in one family, k = max − offset must be positive and the grace
// and the buffer each certainly below k; otherwise offset + add is compared
// with max by the 31/28 rule. id is the first such series in rule-set
// order.
func TestValidateDuePastBracketMax(t *testing.T) {
	t.Parallel()
	span := func(t *testing.T, s string) *Span {
		t.Helper()
		if s == "" {
			return nil
		}
		v, err := ParseSpan(s)
		if err != nil {
			t.Fatal(err)
		}
		return &v
	}
	// bracket is a generic series of d with one plan of one dose: minimum
	// age minAge, due at birth + offset, with an optional buffer.
	bracket := func(t *testing.T, id, min, max, minAge, offset, buffer string) Series {
		t.Helper()
		sr := Series{ID: id, Disease: "d", Stage: Childhood, StartAge: &StartAge{Min: *span(t, min), Max: span(t, max)}}
		sr.Plans = []Plan{{ID: "main", Doses: []DoseRule{{
			MinAge:      span(t, minAge),
			Recommended: Milestone{From: FromBirth, Offset: *span(t, offset)},
			Buffer:      span(t, buffer),
		}}}}
		return sr
	}
	limitStart := func(t *testing.T, sr Series, max string) Series { sr.MaxAgeStart = span(t, max); return sr }
	aboveStart := func(i int) Problem {
		return Problem{Code: FirstDoseMinAgeAboveStartAge, Severity: Warn, Path: "/series/" + strconv.Itoa(i) + "/plans/0/doses/0/minAge"}
	}
	due := func(i int, id string) Problem {
		return Problem{Code: DuePastBracketMax, Severity: Warn, Path: "/series/" + strconv.Itoa(i) + "/startAge/max", Params: ProblemParams{ID: id}}
	}
	// lowerUpper is the weekly pair: lower [P10W, P20W) due at offset with
	// buffer, upper [P20W, —) with maxAgeStart P30W.
	lowerUpper := func(t *testing.T, offset, buffer string) []Series {
		return []Series{
			bracket(t, "lo", "P10W", "P20W", "P10W", offset, buffer),
			limitStart(t, bracket(t, "up", "P20W", "", "P10W", "P25W", ""), "P30W"),
		}
	}
	type s = []Series
	cases := []struct {
		name   string
		series func(t *testing.T) s
		want   []Problem
	}{
		// One family (weeks and days): k = P20W − offset.
		{"P13W: 91 + 7 < 140", func(t *testing.T) s { return lowerUpper(t, "P13W", "") }, nil},
		{"P19W: 133 + 7 = 140", func(t *testing.T) s { return lowerUpper(t, "P19W", "") }, []Problem{due(0, "up")}},
		{"P132D: 132 + 7 < 140", func(t *testing.T) s { return lowerUpper(t, "P132D", "") }, nil},
		{"P133D: 133 + 7 = 140", func(t *testing.T) s { return lowerUpper(t, "P133D", "") }, []Problem{due(0, "up")}},
		{"P13W with buffer P6W: 91 + 42 < 140", func(t *testing.T) s { return lowerUpper(t, "P13W", "P6W") }, nil},
		{"P13W with buffer P7W: 91 + 49 = 140", func(t *testing.T) s { return lowerUpper(t, "P13W", "P7W") }, []Problem{due(0, "up")}},
		{"offset past max", func(t *testing.T) s { return lowerUpper(t, "P21W", "") }, []Problem{due(0, "up")}},
		// One family (months and years): k = 1 month is more than 7 days for
		// every month length.
		{"P179M below P15Y", func(t *testing.T) s {
			return s{bracket(t, "lo", "P9Y", "P15Y", "P9Y", "P179M", ""), limitStart(t, bracket(t, "up", "P15Y", "", "P9Y", "P16Y", ""), "P16Y")}
		}, nil},
		{"P180M at P15Y", func(t *testing.T) s {
			return s{bracket(t, "lo", "P9Y", "P15Y", "P9Y", "P180M", ""), limitStart(t, bracket(t, "up", "P15Y", "", "P9Y", "P16Y", ""), "P16Y")}
		}, []Problem{due(0, "up")}},
		// Mixed families: 2 months count 2·31 days on the smaller side.
		{"P2M below P10W: 62 + 7 < 70", func(t *testing.T) s {
			return s{bracket(t, "lo", "P4W", "P10W", "P4W", "P2M", ""), limitStart(t, bracket(t, "up", "P10W", "", "P4W", "P12W", ""), "P20W")}
		}, nil},
		{"P2M below P9W: 62 + 7 ≥ 63", func(t *testing.T) s {
			return s{bracket(t, "lo", "P4W", "P9W", "P4W", "P2M", ""), limitStart(t, bracket(t, "up", "P9W", "", "P4W", "P12W", ""), "P20W")}
		}, []Problem{due(0, "up")}},
		{"maxAgeComplete above", func(t *testing.T) s {
			r := lowerUpper(t, "P19W", "")
			r[1].MaxAgeStart, r[1].MaxAgeComplete = nil, span(t, "P30W")
			return r
		}, []Problem{due(0, "up")}},
		{"no maximum age above", func(t *testing.T) s {
			r := lowerUpper(t, "P19W", "")
			r[1].MaxAgeStart = nil
			return r
		}, nil},
		{"upper in a window that does not overlap", func(t *testing.T) s {
			r := lowerUpper(t, "P19W", "")
			return s{windowed(t, r[0], "2020-01-01", "2025-01-01"), windowed(t, r[1], "2025-01-01", "")}
		}, nil},
		{"upper in a window that overlaps", func(t *testing.T) s {
			r := lowerUpper(t, "P19W", "")
			return s{windowed(t, r[0], "2020-01-01", "2025-01-02"), windowed(t, r[1], "2025-01-01", "")}
		}, []Problem{due(0, "up")}},
		{"upper in another product group", func(t *testing.T) s {
			r := lowerUpper(t, "P19W", "")
			p := "p"
			r[1].Product = &p
			return r
		}, nil},
		// A gap between the brackets: "up" is still certainly above "lo".
		{"upper with a gap", func(t *testing.T) s {
			return s{bracket(t, "lo", "P10W", "P20W", "P10W", "P19W", ""), limitStart(t, bracket(t, "up", "P30W", "", "P10W", "P35W", ""), "P40W")}
		}, []Problem{due(0, "up")}},
		// The highest bracket has no bracket above it, whatever its dates;
		// the one below is due inside its own bracket.
		{"top bracket due past its max", func(t *testing.T) s {
			return s{limitStart(t, bracket(t, "lo", "P1W", "P10W", "P1W", "P5W", ""), "P15W"), bracket(t, "top", "P10W", "P20W", "P1W", "P25W", "")}
		}, nil},
		{"only the second bracket above has a limit", func(t *testing.T) s {
			return s{
				bracket(t, "lo", "P10W", "P20W", "P10W", "P19W", ""),
				bracket(t, "mid", "P20W", "P30W", "P10W", "P21W", ""),
				limitStart(t, bracket(t, "up", "P30W", "", "P10W", "P35W", ""), "P40W"),
			}
		}, []Problem{due(0, "up")}},
		// Rule-set order, not bracket order, picks the id.
		{"two limits above", func(t *testing.T) s {
			return s{
				bracket(t, "lo", "P10W", "P20W", "P10W", "P19W", ""),
				limitStart(t, bracket(t, "up", "P30W", "", "P10W", "P35W", ""), "P40W"),
				limitStart(t, bracket(t, "mid", "P20W", "P30W", "P10W", "P21W", ""), "P35W"),
			}
		}, []Problem{due(0, "up")}},
		// The engine's dose-1 due date is the later of birth + minAge and
		// birth + offset (issue #85, PR73:3).
		{"minAge P15Y at max, offset P10Y", func(t *testing.T) s {
			return s{bracket(t, "lo", "P9Y", "P15Y", "P15Y", "P10Y", ""), limitStart(t, bracket(t, "up", "P15Y", "", "P15Y", "P16Y", ""), "P16Y")}
		}, []Problem{due(0, "up"), aboveStart(0)}},
		{"minAge P14Y below max, offset P10Y", func(t *testing.T) s {
			return s{bracket(t, "lo", "P9Y", "P15Y", "P14Y", "P10Y", ""), limitStart(t, bracket(t, "up", "P15Y", "", "P14Y", "P16Y", ""), "P16Y")}
		}, []Problem{aboveStart(0)}},
		{"minAge P14Y with buffer P1Y", func(t *testing.T) s {
			return s{bracket(t, "lo", "P9Y", "P15Y", "P14Y", "P10Y", "P1Y"), limitStart(t, bracket(t, "up", "P15Y", "", "P14Y", "P16Y", ""), "P16Y")}
		}, []Problem{due(0, "up"), aboveStart(0)}},
		// A bracket with START_AGE_EMPTY gets only that Reject (PR73:4).
		{"empty bracket due past its max", func(t *testing.T) s {
			return s{bracket(t, "lo", "P20W", "P20W", "P10W", "P19W", ""), limitStart(t, bracket(t, "up", "P20W", "", "P10W", "P25W", ""), "P30W")}
		}, []Problem{{Code: StartAgeEmpty, Severity: Reject, Path: "/series/0/startAge"}}},
		{"one plan of two past max", func(t *testing.T) s {
			r := lowerUpper(t, "P13W", "")
			late := r[0].Plans[0]
			late.ID, late.Doses = "late", []DoseRule{late.Doses[0]}
			late.Doses[0].Recommended.Offset = Span{N: 19, Unit: Weeks}
			r[0].Plans = append(r[0].Plans, late)
			return r
		}, []Problem{due(0, "up")}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			snap := &Snapshot{
				Version:  "v1",
				Diseases: []Disease{{ID: "d", Name: "D"}},
				Products: []Product{{ID: "p", Name: "P", Diseases: []string{"d"}}},
				Series:   tc.series(t),
			}
			if got := Validate(snap); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Validate =\n  %v\nwant\n  %v", got, tc.want)
			}
		})
	}
}
