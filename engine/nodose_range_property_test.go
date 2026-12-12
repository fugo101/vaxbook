package engine_test

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/fugo101/vaxbook/engine"
	"github.com/fugo101/vaxbook/ruleset"
)

// TestPropertyNoDoseRangeEveryDayAccepts (issue #96, P1, Q234): with no
// dose given and a month- or year-precision birth date, a range that shows
// a next dose shows due and overdue dates that every exact birth day of the
// range accepts. For each day b of the range, each shown product (no
// product when none is shown) and each of the shown due and overdue dates
// d, a dose 1 of that product on d, evaluated for the exact birth date b on
// max(today, d) with later runs on, is never DOSE_AFTER_MAX_AGE,
// DOSE_INVALID or DOSE_POSSIBLY_INVALID: the rule in effect on d accepts it
// for every birth day (SAD §5.3 step 4).
//
// The inputs are noDoseRangeCase's: a product group px of one or two
// start-age brackets beside a generic group or a product group py that
// stays open over the range, drawn in two shapes.
//   - lostGroup: today lies where px's last bracket max is reached inside
//     the range, so the older birth days have no px candidate while the
//     later ones show px (P1-b, cross-group).
//   - narrowed: px's upper bracket has a successor version from a date in
//     (today, today + 1y] whose maximum age is narrower (or, one time in
//     four, wider), so a later run's group max can end before the shown
//     overdue date for an older birth day (P1-c, later segments). One time
//     in three px's brackets move at that date between px's own series and
//     generic ones (moved, Q253).
//
// The counters require at least one input of each shape whose latest
// birth day, as an exact birth date, shows a next dose: for lostGroup,
// with an earlier day that has no candidate of a product group the latest
// day uses and shows; for narrowed, with the successor's start in (today,
// the latest day's overdue date] and its max narrower, and one such input
// whose brackets move.
func TestPropertyNoDoseRangeEveryDayAccepts(t *testing.T) {
	t.Parallel()
	rng := rand.New(rand.NewPCG(96, 96))
	var c noDoseRangeShapeCounts
	for cases := 0; cases < propertyRuns; {
		fx, in, cut, ok := noDoseRangeCase(t, rng, cases%2 == 0)
		if !ok {
			continue
		}
		cases++
		c.add(checkNoDoseRangeEveryDay(t, fx, in, cut))
	}
	t.Logf("%+v", c)
	if c.shown == 0 {
		t.Error("no input showed a next dose")
	}
	if c.lostGroup == 0 {
		t.Error("no input had an earlier birth day without a shown product group of the latest day")
	}
	if c.narrowed == 0 {
		t.Error("no input had a narrower later segment that starts by the latest day's overdue date")
	}
	if c.moved == 0 {
		t.Error("no input had a narrower later segment that moves px to another product group")
	}
}

// noDoseRangeShapeCounts counts TestPropertyNoDoseRangeEveryDayAccepts's
// shown ranges (shown), its checked doses (checked) and the inputs of each
// shape (lostGroup, narrowed, and moved among narrowed).
type noDoseRangeShapeCounts struct{ shown, checked, lostGroup, narrowed, moved int }

func (c *noDoseRangeShapeCounts) add(o noDoseRangeShapeCounts) {
	c.shown += o.shown
	c.checked += o.checked
	c.lostGroup += o.lostGroup
	c.narrowed += o.narrowed
	c.moved += o.moved
}

// narrowCut is the successor version of noDoseRangeCase's narrowed shape:
// the day it takes effect, whether its maximum age is narrower and whether
// px's brackets move to another product group there.
type narrowCut struct {
	from            engine.Date
	narrower, moved bool
}

// checkNoDoseRangeEveryDay checks TestPropertyNoDoseRangeEveryDayAccepts
// on one no-dose range input and counts its shapes.
func checkNoDoseRangeEveryDay(t *testing.T, fx fixture, in engine.Input, cut *narrowCut) noDoseRangeShapeCounts {
	t.Helper()
	var c noDoseRangeShapeCounts
	lo, hi, ok := testPeriod(in.Profile.Birth, in.Today)
	if !ok || lo == hi {
		return c
	}
	exact := func(b engine.Date, doses ...engine.DoseRecord) engine.Assessment {
		next := cloneInput(in)
		next.Profile.Birth = dayDate(b.String())
		next.Doses = append([]engine.DoseRecord{}, doses...)
		for _, d := range doses {
			next.Today = slices.MaxFunc([]engine.Date{next.Today, mustDate(t, d.Date.Value)}, engine.Date.Compare)
		}
		out, _ := evaluate(t, fx.engine, fx.snap, next)
		return out.Assessments[0]
	}
	latest := exact(hi)
	if latest.NextDose != nil {
		snap := snapshotOn(fx.snap, in.Today)
		shown := shownGroups(snap, latest)
		for b := lo; b.Before(hi); b = b.AddDays(1) {
			if lostGroup(snap, exact(b), latest, shown) {
				c.lostGroup = 1
				break
			}
		}
		if cut != nil && cut.narrower && in.Today.Before(cut.from) && !latest.NextDose.Overdue.Before(cut.from) {
			c.narrowed = 1
			if cut.moved {
				c.moved = 1
			}
		}
	}
	out, _ := evaluate(t, fx.engine, fx.snap, in)
	a := out.Assessments[0]
	if a.NextDose == nil {
		return c
	}
	c.shown++
	products := []*string{nil}
	if len(a.Products) > 0 {
		products = nil
		for j := range a.Products {
			products = append(products, &a.Products[j])
		}
	}
	for b := lo; !b.After(hi); b = b.AddDays(1) {
		for _, d := range []engine.Date{a.NextDose.Due, a.NextDose.Overdue} {
			for _, p := range products {
				rec := engine.DoseRecord{ID: "shown-dose", Diseases: []string{a.Disease}, Date: dayDate(d.String()), Product: p}
				got := exact(b, rec)
				c.checked++
				for _, r := range got.Reasons {
					switch r.Code {
					case engine.ReasonDoseAfterMaxAge, engine.ReasonDoseInvalid, engine.ReasonDosePossiblyInvalid:
						if r.Params.Dose != rec.ID {
							continue
						}
						product := "no product"
						if p != nil {
							product = *p
						}
						t.Fatalf("%s: the range shows %+v %v, but a dose 1 of %s on %s for birth day %s is %s %v\nrange %+v\nday   %+v\ninput %+v\nsnapshot %+v",
							fx.name, *a.NextDose, a.Products, product, d, b, r.Code, r.Params.Checks, a, got, in, fx.snap.Series)
					}
				}
			}
		}
	}
	return c
}

// shownGroups returns the product groups ("" for the generic group) that
// the assessment's shown products fall under on snap: a product's own
// group when it has a series of the disease, else the generic group. Every
// group of its seriesUsed when it shows no product.
func shownGroups(snap *ruleset.Snapshot, a engine.Assessment) map[string]bool {
	groups := map[string]bool{}
	if len(a.Products) == 0 {
		for _, id := range a.SeriesUsed {
			groups[groupKey(seriesByID(snap, id))] = true
		}
		return groups
	}
	for _, p := range a.Products {
		own := slices.ContainsFunc(snap.Series, func(sr ruleset.Series) bool {
			return sr.Disease == a.Disease && sr.Product != nil && *sr.Product == p
		})
		if own {
			groups[p] = true
		} else {
			groups[""] = true
		}
	}
	return groups
}

// lostGroup reports whether day, an earlier exact birth day that is not
// outOfAge, has no series of a product group that latest's seriesUsed has
// and shows (shownGroups).
func lostGroup(snap *ruleset.Snapshot, day, latest engine.Assessment, shown map[string]bool) bool {
	if day.Block == engine.BlockOutOfAge {
		return false
	}
	has := map[string]bool{}
	for _, id := range day.SeriesUsed {
		has[groupKey(seriesByID(snap, id))] = true
	}
	for _, id := range latest.SeriesUsed {
		if g := groupKey(seriesByID(snap, id)); shown[g] && !has[g] {
			return true
		}
	}
	return false
}

// groupKey is a series' product group: its product, "" when generic.
func groupKey(sr ruleset.Series) string {
	if sr.Product == nil {
		return ""
	}
	return *sr.Product
}

// noDoseRangeCase draws a no-dose input with a month- or year-precision
// birth date (one time in two each) and an in-test snapshot of disease q
// for TestPropertyNoDoseRangeEveryDayAccepts (issue #96). The snapshot has
// a product group px and, one time in three, a product group py, else a
// generic group, of one series g [P0D, open) or [P0D, 48–96 months), dose
// 1 due from birth at 1–24 months unless the shape says otherwise. Every
// dose 1 has minAge P6W.
//   - lostGroup (lost): px is one bracket [P0D or 3–9 months, M) with M of
//     12–36 months, or two brackets split at 6–12 months, dose 1 due from
//     birth at M − 6 to M + 2 months, and today is the older birth end + M
//     plus 0 to the range's length in days, so px's last max is reached
//     inside the range. One time in three px has a version before a cut
//     1–1000 days before today with a max 6–18 months wider, which has
//     ended.
//   - narrowed: px is x0 [P0D, m0) and x1 [m0, M) with m0 of 3–12 months,
//     and x1 has a successor x1n from a cut with max N = m0 + 1–6 months
//     and M = N + 1–24 months, or, one time in four, with max M + 1–6
//     months (wider). Dose 1 of x0, x1 and x1n is due from birth at N − 1
//     months (N − 1 or N − 2 for a year birth) and g's at 1 month to that.
//     Today is the older birth end + m0 plus the range's length − 1 day
//     less 0–61 days, so the range splits between x1 (older days) and x0
//     and the latest day's overdue date can pass b + N for the oldest days
//     only. The cut lies in (today, the latest day's overdue date + 31
//     days], at most a year after today. One time in three the brackets
//     move there instead (and the other group is then py): px's x0 and x1
//     end at the cut and the generic g0n [P0D, m0) and g1n [m0, x1n's max)
//     take over, or, the other way round, the generic gx0 [P0D, m0) and
//     gx1 [m0, M) offer px until the cut and px's own x0n [P0D, m0) and
//     x1n start there.
//
// It reports false for a draw that Validate rejects; the returned cut is
// nil for lostGroup.
func noDoseRangeCase(t *testing.T, rng *rand.Rand, lost bool) (fixture, engine.Input, *narrowCut, bool) {
	t.Helper()
	months := func(n int) string { return fmt.Sprintf("P%dM", n) }
	dose := func(due int) []ruleset.DoseRule {
		return []ruleset.DoseRule{rule(t, "P6W", "", "", ruleset.FromBirth, months(max(1, due)))}
	}
	year := rng.IntN(2) == 0
	lo := mustDate(t, "2015-01-01").AddSpan(*spanOf(t, months(rng.IntN(150))))
	birth := engine.RecalledDate{Value: lo.String()[:7], Precision: engine.Month}
	length := 31
	if year {
		y, _, _ := lo.YMD()
		lo = mustDate(t, fmt.Sprintf("%04d-01-01", y))
		birth = engine.RecalledDate{Value: lo.String()[:4], Precision: engine.Year}
		length = 365
	}
	var px []ruleset.Series
	var cut *narrowCut
	var today engine.Date
	gDue := 1 + rng.IntN(24)
	if lost {
		m := 12 + rng.IntN(25)
		due := m - 6 + rng.IntN(9)
		lowMin := "P0D"
		if rng.IntN(2) == 0 {
			lowMin = months(3 + rng.IntN(7))
		}
		px = []ruleset.Series{ws(t, qSeries(t, "x0", "px", "", "", dose(due)), "", "", lowMin, months(m))}
		if rng.IntN(2) == 0 {
			m0 := 6 + rng.IntN(min(7, m-6))
			px = []ruleset.Series{
				ws(t, qSeries(t, "x0", "px", "", "", dose(due)), "", "", "P0D", months(m0)),
				ws(t, qSeries(t, "x1", "px", "", "", dose(due)), "", "", months(m0), months(m)),
			}
		}
		today = lo.AddSpan(*spanOf(t, months(m))).AddDays(rng.IntN(length))
		if rng.IntN(3) == 0 {
			old := today.AddDays(-1 - rng.IntN(1000)).String()
			last := &px[len(px)-1]
			ended := *last
			ended.ID += "-old"
			ended = ws(t, ended, "", old, ended.StartAge.Min.String(), months(m+6+rng.IntN(13)))
			*last = ws(t, *last, old, "", last.StartAge.Min.String(), months(m))
			px = append(px, ended)
		}
	} else {
		m0 := 3 + rng.IntN(10)
		narrow := m0 + 1 + rng.IntN(6)
		m := narrow + 1 + rng.IntN(24)
		next := narrow
		if rng.IntN(4) == 0 {
			next = m + 1 + rng.IntN(6)
		}
		due := narrow - 1
		if year {
			due -= rng.IntN(2)
		}
		gDue = 1 + rng.IntN(due)
		today = lo.AddSpan(*spanOf(t, months(m0))).AddDays(length - 1 - rng.IntN(min(length, 62)))
		overdue := lo.AddDays(length - 1).AddSpan(*spanOf(t, months(due))).AddDays(7)
		from := today.AddDays(1 + rng.IntN(max(1, min(366, daysBetween(today, overdue)+31))))
		cut = &narrowCut{from: from, narrower: next < m}
		f := from.String()
		switch rng.IntN(6) {
		case 0:
			cut.moved = true
			px = []ruleset.Series{
				ws(t, qSeries(t, "x0", "px", "", "", dose(due)), "", f, "P0D", months(m0)),
				ws(t, qSeries(t, "x1", "px", "", "", dose(due)), "", f, months(m0), months(m)),
				ws(t, qSeries(t, "g0n", "", "", "", dose(due)), f, "", "P0D", months(m0)),
				ws(t, qSeries(t, "g1n", "", "", "", dose(due)), f, "", months(m0), months(next)),
			}
		case 1:
			cut.moved = true
			px = []ruleset.Series{
				ws(t, qSeries(t, "gx0", "", "", "", dose(due)), "", f, "P0D", months(m0)),
				ws(t, qSeries(t, "gx1", "", "", "", dose(due)), "", f, months(m0), months(m)),
				ws(t, qSeries(t, "x0n", "px", "", "", dose(due)), f, "", "P0D", months(m0)),
				ws(t, qSeries(t, "x1n", "px", "", "", dose(due)), f, "", months(m0), months(next)),
			}
		default:
			px = []ruleset.Series{
				ws(t, qSeries(t, "x0", "px", "", "", dose(due)), "", "", "P0D", months(m0)),
				ws(t, qSeries(t, "x1", "px", "", "", dose(due)), "", f, months(m0), months(m)),
				ws(t, qSeries(t, "x1n", "px", "", "", dose(due)), f, "", months(m0), months(next)),
			}
		}
	}
	other := ""
	products := []string{"px"}
	if rng.IntN(3) == 0 || cut != nil && cut.moved {
		other = "py"
		products = append(products, "py")
	}
	top := ""
	if rng.IntN(2) == 0 {
		top = months(48 + rng.IntN(49))
	}
	series := append(px, ws(t, qSeries(t, "g", other, "", "", dose(gDue)), "", "", "P0D", top))
	s := oneDiseaseSnapshot(products, series...)
	if len(ruleset.Rejects(ruleset.Validate(s))) > 0 {
		return fixture{}, engine.Input{}, nil, false
	}
	e, err := engine.New(s)
	if err != nil {
		t.Fatal(err)
	}
	in := engine.Input{Today: today, Profile: engine.Profile{Birth: birth}, Doses: []engine.DoseRecord{}}
	return fixture{name: "no-dose-range", snap: s, engine: e}, in, cut, true
}
