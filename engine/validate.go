package engine

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/fugo101/vaxbook/ruleset"
)

// Dates the engine accepts. Spans are capped at 999 units, so computed dates
// keep four-digit years.
var (
	minInputDate = fromCivil(1900, 1, 1)
	maxInputDate = fromCivil(2199, 12, 31)
)

func inInputRange(d Date) bool { return !d.Before(minInputDate) && !d.After(maxInputDate) }

// Validate reports every problem in an input, in traversal order: /today,
// /profile/birth, /profile/sex, /profile/historyStatus,
// /profile/historyStatusAt and /profile/pregnancy, then each dose record, each declaration and each suspension in index order.
// The server and guest import run it before Evaluate, and saving a record
// (F04.4) is blocked by any problem. Evaluate succeeds iff no problem has ScopeInput; a
// ScopeRecord problem makes its record's diseases ⚪ instead. A day after
// today is not a problem for historyStatusAt, a declaration's createdAt or
// until, or the pregnancy setAt and dueDate (issue #62): Evaluate reads
// historyStatusAt and createdAt as today, until and dueDate as given, and setAt
// only for the start of the live-vaccine look-back (issue #117).
func (e *Engine) Validate(in Input) []Problem { return e.validate(in).problems }

// validation is the result of validate: every problem, and the codes of the
// record-scoped problems of each dose record that has some, in path order.
type validation struct {
	problems []Problem
	records  map[int][]ProblemCode // dose record index → its ScopeRecord problems
}

func (e *Engine) validate(in Input) validation {
	v := validation{records: map[int][]ProblemCode{}}
	todayOK := false
	switch {
	case in.Today.IsZero():
		v.add(Required, "/today", ProblemParams{})
	case !inInputRange(in.Today):
		v.add(OutOfRange, "/today", ProblemParams{})
	default:
		todayOK = true
	}
	// The birth date is a range for month and year precision; the dose checks
	// below compare against its older end.
	birth, birthDated, birthOK := v.recalled(-1, "/profile/birth", in.Profile.Birth)
	birthOK = birthOK && birthDated
	if birthOK && todayOK && birth.Lo.After(in.Today) {
		v.add(DateInFuture, "/profile/birth/value", ProblemParams{})
		birthOK = false
	}
	if s := in.Profile.Sex; s != nil && *s != SexMale && *s != SexFemale {
		v.add(InvalidValue, "/profile/sex", ProblemParams{Value: string(*s)})
	}
	v.history(in.Profile)
	v.pregnancy(in.Profile.Pregnancy)
	ids := make(map[string]bool, len(in.Doses))
	for i, r := range in.Doses {
		p := "/doses/" + strconv.Itoa(i)
		switch {
		case r.ID == "":
			v.add(Required, p+"/id", ProblemParams{})
		case ids[r.ID]:
			v.add(DuplicateID, p+"/id", ProblemParams{ID: r.ID})
		}
		ids[r.ID] = true
		if len(r.Diseases) == 0 {
			v.add(Required, p+"/diseases", ProblemParams{})
		}
		seen := make(map[string]bool, len(r.Diseases))
		for j, dz := range r.Diseases {
			dp := p + "/diseases/" + strconv.Itoa(j)
			switch {
			case !e.known[dz]:
				v.add(UnknownDisease, dp, ProblemParams{Disease: dz})
			case seen[dz]:
				v.add(DuplicateValue, dp, ProblemParams{Disease: dz})
			}
			seen[dz] = true
		}
		// The product: a catalog ID (retired ones included) or free text, not
		// both. An ID the rule set does not have is record-scoped: it comes
		// from version skew between a cached client and the rule set (issue
		// #14).
		switch {
		case r.Product == nil:
		case *r.Product == "":
			v.add(Required, p+"/product", ProblemParams{})
		case !e.products[*r.Product]:
			v.record(i, UnknownProduct, p+"/product", ProblemParams{Product: *r.Product})
		}
		if r.FreeProduct != nil && *r.FreeProduct == "" {
			v.add(Required, p+"/freeProduct", ProblemParams{})
		}
		if r.Product != nil && r.FreeProduct != nil {
			v.add(MutuallyExclusive, p+"/freeProduct", ProblemParams{})
		}
		// A dose date is a problem only when its whole period is after today
		// or before the whole birth-date range; a partial overlap is not
		// (issue #13). The engine then caps the period at today.
		period, dated, ok := v.recalled(i, p+"/date", r.Date)
		switch {
		case !ok || !dated:
		case todayOK && period.Lo.After(in.Today):
			v.value(i, DateInFuture, p+"/date/value")
		case birthOK && period.Hi.Before(birth.Lo):
			v.value(i, DateBeforeBirth, p+"/date/value")
		}
		for _, dz := range slices.Sorted(maps.Keys(r.DoseNumbers)) {
			np := p + "/doseNumbers/" + escapePointer(dz)
			switch n := r.DoseNumbers[dz]; {
			case !seen[dz]:
				v.add(UnknownReference, np, ProblemParams{Disease: dz})
			case n < 1 || n > maxDoseNumber:
				v.add(OutOfRange, np, ProblemParams{})
			}
		}
	}
	e.declarations(&v, in.Declarations)
	for i, s := range in.Suspensions {
		// The ID is never checked: one the snapshot does not have matches
		// nothing, so that a rollback never blanks a profile (issue #16 In
		// scope 2, F11.5). The same holds for a rule ID (issue #17 In
		// scope 3).
		switch s.Kind {
		case SuspendDisease, SuspendSeries, SuspendRule:
		default:
			v.add(InvalidValue, "/suspensions/"+strconv.Itoa(i)+"/kind", ProblemParams{Value: string(s.Kind)})
		}
	}
	return v
}

// history checks the history status and its day (issue #16 In scope 2):
// notFinished and forgotChildhood compare milestones with the day, so they
// need it.
func (v *validation) history(p Profile) {
	if s := p.HistoryStatus; s != nil {
		switch *s {
		case HistoryNotFinished, HistoryForgotChildhood, HistoryNotVaccinated, HistoryFinished:
		default:
			v.add(InvalidValue, "/profile/historyStatus", ProblemParams{Value: string(*s)})
		}
	}
	switch {
	case !p.HistoryStatusAt.IsZero():
		v.day("/profile/historyStatusAt", p.HistoryStatusAt, false)
	case p.HistoryStatus != nil && (*p.HistoryStatus == HistoryNotFinished || *p.HistoryStatus == HistoryForgotChildhood):
		v.add(Required, "/profile/historyStatusAt", ProblemParams{})
	}
}

// pregnancy checks the pregnancy flag (issue #18 In scope 3): a status in the
// enum, and, with pregnant, its days checked like today, both required. Nothing
// else: the entry window of the due date is a write-side check, a pregnant flag
// with sex male is honoured, and the days of a planning flag are not checked,
// so a stale one never blanks the profile (issue #85).
func (v *validation) pregnancy(p *Pregnancy) {
	if p == nil {
		return
	}
	switch p.Status {
	case PregnancyPregnant, PregnancyPlanning:
	default:
		v.add(InvalidValue, "/profile/pregnancy/status", ProblemParams{Value: string(p.Status)})
	}
	if p.Status != PregnancyPregnant {
		return
	}
	v.day("/profile/pregnancy/dueDate", p.DueDate, true)
	v.day("/profile/pregnancy/setAt", p.SetAt, true)
}

// declarations checks the disease declarations (issue #16 In scope 2): at most
// one per disease (SAD §5.2 DiseaseDeclaration), a kind in the enum, and the
// days checked like today, until being required with postponedUntil. Stored
// data that no longer fits the snapshot is ignored, never an input error, so
// that a rollback never blanks a profile (issue #62, F11.5), as an unknown
// suspension ID is: a declaration of a well-formed disease ID the snapshot does
// not have, and an immune declaration on a disease with a booster rule ("Đã có
// miễn dịch" ("Already immune") is not selectable there, spec F04.6, F13.2, a
// write-side rule). Engine.applies decides which declarations are read. A
// disease that is not an ID at all is UNKNOWN_DISEASE (the schema pattern): no
// rule set ever had it. An ignored declaration still has its other members
// checked.
func (e *Engine) declarations(v *validation, ds []Declaration) {
	seen := make(map[string]bool, len(ds))
	for i, d := range ds {
		p := "/declarations/" + strconv.Itoa(i)
		switch {
		case !e.known[d.Disease] && !ruleset.ValidID(d.Disease):
			v.add(UnknownDisease, p+"/disease", ProblemParams{Disease: d.Disease})
		case seen[d.Disease]:
			v.add(DuplicateValue, p+"/disease", ProblemParams{Disease: d.Disease})
		}
		seen[d.Disease] = true
		switch d.Kind {
		case DeclaredImmune, DeclaredUnknown, DeclaredConfirmedNotVaccinated, DeclaredDoctorAdvisedAgainst, DeclaredPostponedUntil, DeclaredDeclined:
		default:
			v.add(InvalidValue, p+"/kind", ProblemParams{Value: string(d.Kind)})
		}
		v.day(p+"/createdAt", d.CreatedAt, true)
		v.day(p+"/until", d.Until, d.Kind == DeclaredPostponedUntil)
	}
}

// day checks a calendar day as /today is checked: REQUIRED when it is the
// zero Date and required, OUT_OF_RANGE outside the input range.
func (v *validation) day(path string, d Date, required bool) {
	switch {
	case d.IsZero():
		if required {
			v.add(Required, path, ProblemParams{})
		}
	case !inInputRange(d):
		v.add(OutOfRange, path, ProblemParams{})
	}
}

// escapePointer escapes one reference token of a JSON pointer (RFC 6901).
func escapePointer(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "~", "~0"), "/", "~1")
}

// add records a problem that stops evaluation.
func (v *validation) add(code ProblemCode, path string, params ProblemParams) {
	v.problems = append(v.problems, Problem{Code: code, Path: path, Params: params, Scope: ScopeInput})
}

// value records a problem with the date value of dose record i, or of the
// birth date for i < 0. On a dose record it is record-scoped (at most one
// per date): Evaluate makes that record's diseases ⚪.
func (v *validation) value(i int, code ProblemCode, path string) {
	if i < 0 {
		v.add(code, path, ProblemParams{})
		return
	}
	v.record(i, code, path, ProblemParams{})
}

// record records a record-scoped problem of dose record i: Evaluate makes
// that record's diseases ⚪ with a reason of the same code.
func (v *validation) record(i int, code ProblemCode, path string, params ProblemParams) {
	v.problems = append(v.problems, Problem{Code: code, Path: path, Params: params, Scope: ScopeRecord})
	v.records[i] = append(v.records[i], code)
}

// recalled checks the RecalledDate at path, of dose record i or of the
// birth date for i < 0. ok reports that it is usable; dated that it names a
// period (day, month or year), which is then returned, not yet capped at
// today. A usable undated date is a level-4 dose (unknown) or no birth date
// (none).
func (v *validation) recalled(i int, path string, r RecalledDate) (period Range, dated, ok bool) {
	birth := i < 0
	switch r.Precision {
	case Day, Month, Year:
	case "":
		v.add(Required, path+"/precision", ProblemParams{})
		return Range{}, false, false
	case Unknown, None:
		// Level 4 differs by field (F03, GLOSSARY "Date precision"): a dose
		// record has "unknown" for an unremembered date, and a birth date
		// has "none" for not entered. The other field's value is invalid.
		if (r.Precision == None) != birth {
			v.add(InvalidValue, path+"/precision", ProblemParams{Value: string(r.Precision)})
			return Range{}, false, false
		}
		if r.Value != "" {
			v.value(i, UnexpectedValue, path+"/value")
			return Range{}, false, false
		}
		return Range{}, false, true
	default:
		v.add(InvalidValue, path+"/precision", ProblemParams{Value: string(r.Precision)})
		return Range{}, false, false
	}
	period, _, err := r.Period()
	if err != nil {
		v.value(i, InvalidDate, path+"/value")
		return Range{}, false, false
	}
	if !inInputRange(period.Lo) || !inInputRange(period.Hi) {
		v.value(i, OutOfRange, path+"/value")
		return Range{}, false, false
	}
	return period, true, true
}
