package engine_test

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"

	"github.com/fugo101/vaxbook/engine"
	"github.com/fugo101/vaxbook/ruleset"
)

// ruleInEffect reports whether a rule's half-open window holds day.
func ruleInEffect(r ruleset.Rule, day engine.Date) bool {
	return inEffect(ruleset.Series{ValidFrom: r.ValidFrom, ValidTo: r.ValidTo}, day)
}

// snapshotRulesOn keeps the series and rules in effect on day with their
// windows removed, so the oracle evaluates them without any later runs.
func snapshotRulesOn(s *ruleset.Snapshot, day engine.Date) *ruleset.Snapshot {
	out := *snapshotOn(s, day)
	out.Rules = nil
	for _, r := range s.Rules {
		if ruleInEffect(r, day) {
			r.ValidFrom, r.ValidTo = nil, nil
			out.Rules = append(out.Rules, r)
		}
	}
	return &out
}

// boosterVariant cuts the tetanus and flu booster timelines near cut.
func boosterVariant(t *testing.T, rng *rand.Rand, base *ruleset.Snapshot) (*ruleset.Snapshot, engine.Date) {
	s := cloneSnapshot(base)
	s.Rules = slices.Clone(base.Rules)
	cut := mustDate(t, "2015-01-01").AddDays(rng.IntN(20 * 365))
	shape := rng.IntN(5)
	tb := ruleIn(t, s, "tetanus-booster")
	tb.ValidTo = rdate(cut)
	succ := *tb
	succ.ID, succ.ValidFrom, succ.ValidTo = "tetanus-booster-2", rdate(cut), nil
	switch shape {
	case 1:
		succ.Every = spanOf(t, []string{"P2Y", "P5Y", "P10Y", "P20Y"}[rng.IntN(4)])
		succ.MinInterval = spanOf(t, []string{"P1Y", "P5Y", "P8Y"}[rng.IntN(3)])
		if rng.IntN(2) == 0 {
			succ.Buffer = spanOf(t, "P30D")
		}
		if rng.IntN(3) == 0 {
			succ.OnLastDoseUnknown = nil
		}
	case 2:
		s.Series[0].ValidTo = rdate(cut)
		cp := s.Series[0]
		cp.ID, cp.ValidFrom, cp.ValidTo = "tetanus-primary-2", rdate(cut), nil
		s.Series = append(s.Series, cp)
		succ.AfterSeries = cp.ID
	case 3:
		s.Series[0].ValidTo = rdate(cut)
	case 4:
		succ.ValidFrom = rdate(cut.AddDays(1 + rng.IntN(400)))
	}
	if shape != 3 {
		s.Rules = append(s.Rules, succ)
	}
	fc := cut.AddDays(rng.IntN(200) - 100)
	fb := ruleIn(t, s, "flu-season")
	fb.ValidTo = rdate(fc)
	fs := *fb
	fs.ID, fs.ValidFrom, fs.ValidTo = "flu-season-2", rdate(fc), nil
	if rng.IntN(2) == 0 {
		fs.SeasonWindow = &ruleset.SeasonWindow{From: ruleset.MonthDay{Month: 10, Day: 1}, To: ruleset.MonthDay{Month: 12, Day: 1}}
	}
	s.Rules = append(s.Rules, fs)
	return s, cut
}

// extraVariant splits illustrative-switch's hepb-birth-dose at cut (issue
// #97): the rule gets maxAgeAtDose P1M, P2M, P3M or P6M, ends at cut and,
// half the time, starts 1–60 days before it, so that a record dated before
// that start is judged only on the evaluation date. Its successor
// hepb-birth-dose-2 is identical (shape 0), has its own maxAgeAtDose
// (shape 1), starts 1–60 days after cut (shape 2, a gap), or ends 1–60
// days after cut and is followed by hepb-birth-dose-3, half the time with
// its own maxAgeAtDose (shape 3).
func extraVariant(t *testing.T, rng *rand.Rand, base *ruleset.Snapshot) (*ruleset.Snapshot, engine.Date) {
	s := cloneSnapshot(base)
	s.Rules = slices.Clone(base.Rules)
	ages := []string{"P1M", "P2M", "P3M", "P6M"}
	cut := mustDate(t, "2026-01-01").AddDays(rng.IntN(365))
	r := ruleIn(t, s, "hepb-birth-dose")
	r.MaxAgeAtDose, r.ValidTo = spanOf(t, ages[rng.IntN(len(ages))]), rdate(cut)
	if rng.IntN(2) == 0 {
		r.ValidFrom = rdate(cut.AddDays(-1 - rng.IntN(60)))
	}
	succ := *r
	succ.ID, succ.ValidFrom, succ.ValidTo = "hepb-birth-dose-2", rdate(cut), nil
	var third []ruleset.Rule
	switch rng.IntN(4) {
	case 1:
		succ.MaxAgeAtDose = spanOf(t, ages[rng.IntN(len(ages))])
	case 2:
		succ.ValidFrom = rdate(cut.AddDays(1 + rng.IntN(60)))
	case 3:
		end := cut.AddDays(1 + rng.IntN(60))
		succ.ValidTo = rdate(end)
		x := succ
		x.ID, x.ValidFrom, x.ValidTo = "hepb-birth-dose-3", rdate(end), nil
		if rng.IntN(2) == 0 {
			x.MaxAgeAtDose = spanOf(t, ages[rng.IntN(len(ages))])
		}
		third = append(third, x)
	}
	s.Rules = append(append(s.Rules, succ), third...)
	return s, cut
}

// extraInput draws a hepb history for extraVariant: today 1–60 days before
// cut (one draw in five: 0–59 days on or after it), a birth date 0–149
// days before today, day-precise or (one in four) month-precise; m1
// hepb-mono 0–59 days after birth when that is not after today, undated
// or with no product one draw in eight each; then 0–2 hexa records from
// birth + 6–14w, each 4–9w after the one before, while not after today.
func extraInput(rng *rand.Rand, cut engine.Date) engine.Input {
	today := cut.AddDays(-1 - rng.IntN(60))
	if rng.IntN(5) == 0 {
		today = cut.AddDays(rng.IntN(60))
	}
	birth := today.AddDays(-rng.IntN(150))
	in := engine.Input{Today: today, Profile: engine.Profile{Birth: dayDate(birth.String())}, Doses: []engine.DoseRecord{}}
	if rng.IntN(4) == 0 {
		in.Profile.Birth = monthDate(birth.String()[:7])
	}
	if m := birth.AddDays(rng.IntN(60)); !m.After(today) {
		rec := doseOf("hepb", "m1", dayDate(m.String()), "hepb-mono")
		switch rng.IntN(8) {
		case 0:
			rec.Date = unknownDate
		case 1:
			rec.Product = nil
		}
		in.Doses = append(in.Doses, rec)
	}
	d := birth.AddDays(42 + rng.IntN(60))
	for j := range rng.IntN(3) {
		if d.After(today) {
			break
		}
		in.Doses = append(in.Doses, doseOf("hepb", "h"+strconv.Itoa(j+1), dayDate(d.String()), "hexa"))
		d = d.AddDays(28 + rng.IntN(40))
	}
	return in
}

// boosterInput draws dated, level-4 and history cases around the cut.
func boosterInput(rng *rand.Rand, cut engine.Date) engine.Input {
	today := cut.AddDays(rng.IntN(2*365) - rng.IntN(11*365))
	if rng.IntN(4) == 0 {
		today = cut.AddDays(-1 - rng.IntN(10))
	}
	birth := today.AddDays(-(400 + rng.IntN(60*365)))
	in := engine.Input{Today: today, Profile: engine.Profile{Birth: dayDate(birth.String())}, Doses: []engine.DoseRecord{}}
	if rng.IntN(5) == 0 {
		y, m, _ := birth.YMD()
		in.Profile.Birth = engine.RecalledDate{Value: fmt.Sprintf("%04d-%02d", y, m), Precision: engine.Month}
	}
	add := func(id, disease string, d engine.Date) {
		if !d.After(today) {
			in.Doses = append(in.Doses, doseOf(disease, id, dayDate(d.String()), ""))
		}
	}
	if rng.IntN(10) == 0 && !birth.AddDays(19*366).After(today) {
		ns := engine.HistoryNotFinished
		in.Profile.HistoryStatus, in.Profile.HistoryStatusAt = &ns, today
		return in
	}
	t3 := birth.AddDays(130)
	add("t1", "tetanus", birth.AddDays(70))
	add("t2", "tetanus", birth.AddDays(100))
	add("t3", "tetanus", t3)
	if last := today.AddDays(-rng.IntN(12 * 365)); last.After(t3) {
		if rng.IntN(8) == 0 {
			in.Doses = append(in.Doses, doseOf("tetanus", "t4", unknownDate, ""))
		} else {
			add("t4", "tetanus", last)
		}
	}
	f1 := birth.AddDays(200 + rng.IntN(100))
	add("f1", "flu", f1)
	if f2 := today.AddDays(-rng.IntN(800)); f2.After(f1.AddDays(30)) {
		add("f2", "flu", f2)
	}
	return in
}

// TestPropertyBoosterDatesUnderRuleInEffect (SAD §5.7, issue #61) checks
// that a booster date shown on day d is accepted by the booster rule in
// effect on d, or the result carries RULE_CHANGE_PENDING. The oracle
// evaluates the same input with only the series and rules in effect on
// max(today, d), their windows removed (snapshotRulesOn). It covers
// identical, changed, re-issued, ended and gapped tetanus successors,
// seasonal successors, and level-4 and history last doses. Each case runs
// checkLaterRuns for both later-run properties and compares encoded output
// on repeat evaluation and with shuffled doses.
func TestPropertyBoosterDatesUnderRuleInEffect(t *testing.T) {
	t.Parallel()
	base := loadSnapshot(t, "illustrative-boosters")
	rng := rand.New(rand.NewPCG(61, 61))
	var cases, checked, crossed, pending, history, rejected int
	for cases < propertyRuns {
		s, cut := boosterVariant(t, rng, base)
		if len(ruleset.Rejects(ruleset.Validate(s))) > 0 {
			rejected++
			continue
		}
		e, err := engine.New(s)
		if err != nil {
			t.Fatal(err)
		}
		cases++
		in := boosterInput(rng, cut)
		checkLaterRuns(t, "illustrative-boosters~61", s, e, in)
		out, b := evaluate(t, e, s, in)
		if _, again := evaluate(t, e, s, in); !bytes.Equal(b, again) {
			t.Fatalf("case %d: repeated evaluation changed output for %+v", cases, in)
		}
		shuffled := in
		shuffled.Doses = slices.Clone(in.Doses)
		rng.Shuffle(len(shuffled.Doses), func(i, j int) { shuffled.Doses[i], shuffled.Doses[j] = shuffled.Doses[j], shuffled.Doses[i] })
		if _, c := evaluate(t, e, s, shuffled); !bytes.Equal(b, c) {
			t.Fatalf("case %d: shuffling doses changed output for %+v", cases, in)
		}
		for _, a := range out.Assessments {
			if hasCode(a, engine.ReasonRuleChangePending) {
				pending++
			}
			if a.NextDose == nil || !hasCode(a, engine.ReasonBoosterDue) {
				continue
			}
			checked++
			if in.Profile.HistoryStatus != nil {
				history++
			}
			if in.Today.Before(cut) && !a.NextDose.Overdue.Before(cut) {
				crossed++
			}
			for _, d := range []engine.Date{a.NextDose.Earliest, a.NextDose.Due, a.NextDose.Overdue} {
				day := d
				if day.Before(in.Today) {
					day = in.Today
				}
				ruleOn := snapshotRulesOn(s, day)
				oe, err := engine.New(ruleOn)
				if err != nil {
					t.Fatal(err)
				}
				oo, _ := evaluate(t, oe, ruleOn, in)
				oa := pick(t, oo, a.Disease)
				if oa.NextDose == nil || *oa.NextDose != *a.NextDose || !hasCode(oa, engine.ReasonBoosterDue) {
					t.Errorf("%s: booster %+v shown, rule in effect on %s gives %+v %v\ninput %+v\nrules %+v", a.Disease, *a.NextDose, day, oa.NextDose, oa.Reasons, in, s.Rules)
				}
			}
		}
	}
	t.Logf("%d cases (%d redrawn), %d boosters checked, %d across a later boundary, %d from the history, %d RULE_CHANGE_PENDING", cases, rejected, checked, crossed, history, pending)
	if checked == 0 || crossed == 0 || pending == 0 || history == 0 {
		t.Fatal("vacuous booster coverage: each of checked, across, history and pending must be positive")
	}
}
