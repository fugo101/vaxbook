package engine_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/fugo101/vaxbook/engine"
	"github.com/fugo101/vaxbook/ruleset/contractjson"
)

// Coverage tests of the golden corpus (SAD §5.7, the "golden cases for
// every reason code" bullet; issue #19 In scope 3).

// TestGoldenCoversReasonCatalog enforces "at least one golden file per
// code" (SAD §5.7) against reasonParams as the reason catalog: every key of
// reasonParams appears in the reasons of some golden output. It also holds
// reasonParams to the codes of the Reason branches in
// contracts/ruleset.schema.json, read as a file, so a new code with no
// reasonParams row and no golden cannot pass
// (TestSchemaEnumsMatchConstants holds those codes to the constants).
func TestGoldenCoversReasonCatalog(t *testing.T) {
	t.Parallel()
	seen := map[engine.ReasonCode]bool{}
	for _, path := range goldenFiles(t) {
		g := readGolden(t, path)
		var out engine.Output
		if err := contractjson.Unmarshal(g.Output, &out); err != nil {
			t.Fatalf("decode %s output: %v", path, err)
		}
		for _, a := range out.Assessments {
			for _, r := range a.Reasons {
				seen[r.Code] = true
			}
		}
	}
	var catalog, missing []string
	for code := range reasonParams {
		catalog = append(catalog, string(code))
		if !seen[code] {
			missing = append(missing, string(code))
		}
	}
	slices.Sort(catalog)
	slices.Sort(missing)
	if len(missing) > 0 {
		t.Errorf("reason codes with no golden file: %v", missing)
	}
	for code := range seen {
		if _, ok := reasonParams[code]; !ok {
			t.Errorf("golden reason code %s has no row in reasonParams", code)
		}
	}

	var enum []string
	for _, br := range schemaReasonBranches(t) {
		for _, code := range br.Properties.Code.Enum {
			enum = append(enum, string(code))
		}
	}
	slices.Sort(enum)
	if onlyCatalog, onlyEnum := setDiff(catalog, enum), setDiff(enum, catalog); len(onlyCatalog)+len(onlyEnum) > 0 {
		t.Errorf("reasonParams keys differ from the schema's reason codes: only in reasonParams %v, only in the schema %v",
			onlyCatalog, onlyEnum)
	}
	t.Logf("%d of %d reason codes have a golden file; the schema has %d codes",
		len(catalog)-len(missing), len(catalog), len(enum))
}

// reasonBranch is one oneOf branch of $defs.Reason in the schema: the codes
// that share one shape of params. Params is false for codes without any.
type reasonBranch struct {
	AdditionalProperties any      `json:"additionalProperties"`
	Required             []string `json:"required"`
	Properties           struct {
		Code struct {
			Enum []engine.ReasonCode `json:"enum"`
		} `json:"code"`
		Params jsontext.Value `json:"params"`
	} `json:"properties"`
}

func schemaReasonBranches(t *testing.T) []reasonBranch {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "contracts", "ruleset.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Defs struct {
			Reason struct {
				OneOf []reasonBranch `json:"oneOf"`
			} `json:"Reason"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(b, &schema); err != nil {
		t.Fatalf("decode ruleset.schema.json: %v", err)
	}
	if len(schema.Defs.Reason.OneOf) == 0 {
		t.Fatal("ruleset.schema.json: no $defs.Reason.oneOf")
	}
	return schema.Defs.Reason.OneOf
}

// TestSchemaReasonParams holds the params of every code in the schema to
// reasonParams and optionalParams, in both directions (issue #140). The web
// app's types are generated from the schema, so a wrong branch there would let
// a page read a param that its code never has.
func TestSchemaReasonParams(t *testing.T) {
	t.Parallel()
	// shape is "always a, b; optional c", which compares and prints as one value.
	shape := func(always, optional []string) string {
		slices.Sort(always)
		slices.Sort(optional)
		return fmt.Sprintf("always %v, optional %v", always, optional)
	}
	got := map[engine.ReasonCode]string{}
	for _, br := range schemaReasonBranches(t) {
		codes := br.Properties.Code.Enum
		if br.AdditionalProperties != false {
			t.Errorf("branch %v: the reason allows additional properties", codes)
		}
		var always, optional []string
		if string(br.Properties.Params) != "false" {
			var params struct {
				AdditionalProperties any      `json:"additionalProperties"`
				Required             []string `json:"required"`
				Properties           map[string]struct {
					Ref string `json:"$ref"`
				} `json:"properties"`
			}
			if err := json.Unmarshal(br.Properties.Params, &params); err != nil {
				t.Fatalf("branch %v: decode params: %v", codes, err)
			}
			if params.AdditionalProperties != false {
				t.Errorf("branch %v: params allow additional properties", codes)
			}
			// The engine omits empty params (omitzero).
			if len(params.Required) == 0 {
				t.Errorf("branch %v: params have no required member, so {} is valid", codes)
			}
			for name, m := range params.Properties {
				// The member's type stays in one place, $defs.ReasonParams.
				if want := "#/$defs/ReasonParams/properties/" + name; m.Ref != want {
					t.Errorf("branch %v: param %s has $ref %q, want %q", codes, name, m.Ref, want)
				}
				if slices.Contains(br.Required, "params") && slices.Contains(params.Required, name) {
					always = append(always, name)
				} else {
					optional = append(optional, name)
				}
			}
			for _, name := range params.Required {
				if _, ok := params.Properties[name]; !ok {
					t.Errorf("branch %v: params require %s, which is not one of their properties", codes, name)
				}
			}
		}
		for _, code := range codes {
			if _, ok := got[code]; ok {
				t.Errorf("%s is in two branches of $defs.Reason", code)
			}
			got[code] = shape(always, optional)
		}
	}
	want := map[engine.ReasonCode]string{}
	for code, always := range reasonParams {
		var optional []string
		if m, ok := optionalParams[code]; ok {
			optional = []string{m}
		}
		want[code] = shape(slices.Clone(always), optional)
	}
	codes := maps.Clone(want)
	maps.Copy(codes, got)
	for _, code := range slices.Sorted(maps.Keys(codes)) {
		if got[code] != want[code] {
			t.Errorf("%s: the schema has %q, reasonParams %q", code, got[code], want[code])
		}
	}
}

// setDiff returns the elements of a that are not in b.
func setDiff(a, b []string) []string {
	var d []string
	for _, s := range a {
		if !slices.Contains(b, s) {
			d = append(d, s)
		}
	}
	return d
}

// coverageRow pins one F13.2 row (keyed by its line in
// docs/feature-spec-mvp.md, spec:734–767, because F13.2 rows have no
// numbers of their own) or one table A bug (SAD §5.6 table A) to the
// goldens, a repo-relative fixture path or an engine test that cover it.
type coverageRow struct {
	row      string   // "spec:<line>" or "A<n>"
	what     string   // a spec row's opening words, verbatim; an A row's short label
	goldens  []string // golden names, without .json
	fixture  string   // a repo-relative fixture path
	testFile string   // a repo-relative test file holding testFunc
	testFunc string
}

// coverageManifest is issue #19's Manifest. spec:755 has no golden: a
// rejected rule set produces no Output (#19 In scope 1). spec:749 is a
// write-side rule; the engine ignores a stored "Đã có miễn dịch"
// ("Already immune") declaration on a booster disease (issue #62).
var coverageManifest = []coverageRow{
	{row: "spec:734", what: "Newborn hepatitis B + 6in1 × 3", goldens: []string{"f13-hepb-birth-dose-6in1-complete"}},
	{row: "spec:735", what: "Rota with unknown product", goldens: []string{"f13-rota-unknown-product-safest-series"}},
	{row: "spec:736", what: "Rotarix dose 1 + RotaTeq dose 2 → not completed", goldens: []string{"f13-rotarix-rotateq-switched-product"}},
	{row: "spec:737", what: "7-month-old baby not vaccinated against Rota", goldens: []string{"f13-rota-seven-months-no-dose-out-of-age"}},
	{row: "spec:738", what: "Dose given before the minimum age / before the minimum interval", goldens: []string{"f13-dose-before-min-age", "f13-dose-before-min-interval"}},
	{row: "spec:739", what: "Overlapping estimated vaccination dates", goldens: []string{"f13-overlapping-estimated-dates"}},
	{row: "spec:740", what: "Gardasil 9 started at estimated age 14–15", goldens: []string{"f13-hpv-start-age-uncertain"}},
	{row: "spec:741", what: "Pregnant + live vaccine due", goldens: []string{"f13-pregnant-live-vaccine-deferred"}},
	{row: "spec:742", what: "Profile \"Chưa nhập xong\" (\"Not finished entering\"), 6-month-old baby, 0 records", goldens: []string{"f13-not-entered-six-month-old"}},
	{row: "spec:743", what: "Profile \"Chưa nhập xong\" (\"Not finished entering\"), due milestone **after**", goldens: []string{"f13-not-entered-after-chosen-moment"}},
	{row: "spec:744", what: "5-week-old baby", goldens: []string{"f13-5-week-old-upcoming"}},
	{row: "spec:745", what: "Rollback to a version from before the suspension", goldens: []string{"f13-suspension-current-version", "f13-suspension-survives-rollback"}},
	{row: "spec:746", what: "45-year-old adult, option 1 or 2", goldens: []string{"f13-adult-quick-button-option-1", "f13-adult-quick-button-option-2"}},
	{row: "spec:747", what: "45-year-old adult, option 3", goldens: []string{"f13-adult-option-3-computed-normally"}},
	{row: "spec:748", what: "≥ 1 dose given, next dose more than 6 months away", goldens: []string{"f13-on-track", "f13-no-birth-measles-dose-2"}},
	{row: "spec:749", what: "\"Đã có miễn dịch\" (\"Already immune\") for tetanus", testFile: "engine/booster_test.go", testFunc: "TestStoredImmuneOnBoosterDiseaseIgnored"},
	{row: "spec:750", what: "Buffer 0", goldens: []string{"f13-buffer0-due-on-due-date", "f13-buffer0-overdue-at-due-plus-7"}},
	{row: "spec:751", what: "No dose given, first milestone more than 6 months away", goldens: []string{"f13-no-dose-not-yet-scheduled"}},
	{row: "spec:752", what: "Series with a maximum age to complete and a first-dose-anchored milestone", goldens: []string{"f13-max-age-complete-capped", "f13-max-age-complete-capped-last-day", "f13-max-age-complete-month-birth"}},
	{row: "spec:753", what: "RotaTeq dose 1 at 14 weeks, today 29 weeks", goldens: []string{"f13-rotateq-series-may-not-complete", "f13-rotateq-month-dose-out-of-age-uncertain"}},
	{row: "spec:754", what: "Rotarix dose 1 + RotaTeq dose 2 given after Rotarix's maximum age to complete", goldens: []string{"f13-mixed-products-dose-after-rotarix-max-age", "f13-mixed-products-rotarix-complete-rotateq-out-of-age"}},
	{row: "spec:755", what: "Rule set with alternative plans of different dose counts", fixture: "ruleset/testdata/validate/reject-plans-different-dose-counts.json"},
	{row: "spec:756", what: "Rotarix dose 1 at 16 weeks 4 days", goldens: []string{"f13-rotarix-dose-1-after-max-age-start"}},
	{row: "spec:757", what: "HPV dose 1 dated, dose 2 level 4", goldens: []string{"f13-hpv-level4-dose-2-feasible", "f13-hpv-level4-dose-2-no-feasible-placement"}},
	{row: "spec:758", what: "No date of birth, measles dose 1 given", goldens: []string{"f13-no-birth-measles-dose-2"}},
	{row: "spec:759", what: "Birth year only, straddling the HPV 9–14 / 15–45 years boundary", goldens: []string{"f13-hpv-birth-year-ends-choose-different-brackets"}},
	{row: "spec:760", what: "3-year-old with one Rota dose at level 4", goldens: []string{"f13-rota-level-4-three-year-old-out-of-age"}},
	{row: "spec:761", what: "\"Chưa nhập xong\" (\"Not finished entering\"), 1 of 3 pertussis doses", goldens: []string{"f13-not-entered-pertussis-one-of-three"}},
	{row: "spec:762", what: "\"Không nhớ thời nhỏ\" (\"Don't remember childhood\") chosen for an infant", goldens: []string{"f13-forgot-childhood-later-milestone"}},
	{row: "spec:763", what: "Off-catalog product, series complete", goldens: []string{"f13-off-catalog-complete"}},
	{row: "spec:764", what: "Month-precision date of birth", goldens: []string{"f13-birth-month-upcoming-vs-not-yet-scheduled"}},
	{row: "spec:765", what: "\"Đã có miễn dịch\" (\"Already immune\") for a disease that has dose records", goldens: []string{"f13-immune-with-dose-records-acknowledged"}},
	{row: "spec:766", what: "Seasonal booster window passes", goldens: []string{"f13-seasonal-booster-next-season"}},
	{row: "spec:767", what: "Pregnant, live and non-live products", goldens: []string{"f13-pregnant-live-vaccine-deferred"}},
	{row: "A1", what: "complete candidate treated as out of age", goldens: []string{
		"f13-mixed-products-rotarix-complete-rotateq-out-of-age", "implied-dose-step-7-disagreement",
		"check-product-name-max-age-disagreement", "step-7-candidates-disagree-check-product-name",
	}},
	{row: "A2", what: "one product's series masks another's", goldens: []string{
		"a2-catalog-product-without-series", "a2-generic-plus-specific", "alt-plans-under-unknown-product",
	}},
	{row: "A3", what: "no dose, different start limits", goldens: []string{
		"a3-no-dose-one-product-past-start-limit", "f13-rota-seven-months-no-dose-out-of-age",
	}},
	{row: "A4", what: "positions with level-4 doses or dose numbers", goldens: []string{
		"numbering-duplicate", "numbering-contradicts-time-order", "a4-interval-to-adjacent-dose",
		"level4-numbered-may-be-later-than-dated", "level4-unnumbered-cannot-be-latest",
	}},
	{row: "A5", what: "older than every start-age bracket", goldens: []string{
		"start-age-older-than-every-bracket", "hpv-dose-1-above-every-bracket", "start-age-younger-than-every-bracket",
	}},
	{row: "A6", what: "no birth date, max age to start on dose 1 only", goldens: []string{"no-birth-max-age-start-only"}},
	{row: "A7", what: "alternative plans take the earliest due plan", goldens: []string{
		"a7-earliest-from-earliest-due-plan", "a7-earliest-from-earliest-due-plan-not-min", "alt-plans-due-tie-latest-earliest",
	}, fixture: "ruleset/testdata/validate/reject-dose-rule-without-minimum.json"},
	{row: "A8", what: "reasons of both birth ends kept", goldens: []string{
		"start-age-older-end-out-of-age", "start-age-groups-ends-differ-disagree",
		"birth-month-min-age-later-end-only", "doses-given-two-product-series-ends-differ",
	}},
	{row: "A9", what: "unparseable date", goldens: []string{
		"a9-invalid-date-not-iso", "a9-invalid-date-empty-value",
		"a9-invalid-date-every-disease-of-record", "a9-invalid-date-other-disease-unaffected",
	}},
}

// f13First and f13Last are the lines of the first and the last F13.2 row
// in docs/feature-spec-mvp.md, the range of the manifest's spec:<line>
// keys.
const f13First, f13Last = 734, 767

// TestCoverageManifest checks coverageManifest (SAD §5.7, the "golden cases
// for every reason code" bullet; issue #19 In scope 3): one row per F13.2
// line spec:734–767 and per table A bug A1–A9; every named golden, fixture
// and engine test exists; every f13-* golden is mapped by some row, so a
// new F13.2 golden must be added here; and the spec:<line> keys still name
// the F13.2 rows of the spec (checkF13Block, issue #87).
func TestCoverageManifest(t *testing.T) {
	t.Parallel()
	rows := map[string]bool{}
	mapped := map[string]bool{}
	var spec, table int
	for _, r := range coverageManifest {
		if rows[r.row] {
			t.Errorf("row %s is listed twice", r.row)
		}
		rows[r.row] = true
		switch {
		case strings.HasPrefix(r.row, "spec:"):
			spec++
		case strings.HasPrefix(r.row, "A"):
			table++
		default:
			t.Errorf("row %q is neither spec:<line> nor A<n>", r.row)
		}
		if len(r.goldens) == 0 && r.fixture == "" && r.testFunc == "" {
			t.Errorf("row %s names no golden, fixture or engine test", r.row)
		}
		for _, name := range r.goldens {
			mapped[name] = true
			if _, err := os.Stat(filepath.Join("testdata", "golden", name+".json")); err != nil {
				t.Errorf("row %s: golden %s: %v", r.row, name, err)
			}
		}
		if r.fixture != "" {
			if _, err := os.Stat(filepath.Join("..", filepath.FromSlash(r.fixture))); err != nil {
				t.Errorf("row %s: fixture %s: %v", r.row, r.fixture, err)
			}
		}
		if (r.testFile == "") != (r.testFunc == "") {
			t.Errorf("row %s: an engine test needs both its file and its name", r.row)
		} else if r.testFunc != "" {
			b, err := os.ReadFile(filepath.Join("..", filepath.FromSlash(r.testFile)))
			if err != nil {
				t.Errorf("row %s: test file: %v", r.row, err)
			} else if !regexp.MustCompile(`(?m)^func ` + regexp.QuoteMeta(r.testFunc) + `\(`).Match(b) {
				t.Errorf("row %s: %s declares no func %s(", r.row, r.testFile, r.testFunc)
			}
		}
	}
	if spec != f13Last-f13First+1 || table != 9 {
		t.Errorf("%d F13.2 rows and %d table A rows, want %d and 9", spec, table, f13Last-f13First+1)
	}
	for line := f13First; line <= f13Last; line++ {
		if !rows[fmt.Sprintf("spec:%d", line)] {
			t.Errorf("no row for spec:%d", line)
		}
	}
	for n := 1; n <= 9; n++ {
		if !rows[fmt.Sprintf("A%d", n)] {
			t.Errorf("no row for A%d", n)
		}
	}
	for _, path := range goldenFiles(t) {
		if name := fixtureName(path); strings.HasPrefix(name, "f13-") && !mapped[name] {
			t.Errorf("golden %s is in no row of coverageManifest", name)
		}
	}
	checkF13Block(t, coverageManifest)
}

// checkF13Block holds the spec:<line> keys of rows to the spec itself
// (issue #87): in docs/feature-spec-mvp.md the "**F13.2 " heading is the
// line just above f13First, the block's "- " rows run from f13First to
// f13Last, and the row on each key's line begins with "- " and the key's
// label (what), which no other row of the block begins with. So a line
// inserted or deleted above F13.2, a row added, removed or moved inside the
// block, or a change to a row's opening words fails here. A line inserted
// below the block, or an edit after a row's opening words, moves no key and
// passes.
func checkF13Block(t *testing.T, rows []coverageRow) {
	t.Helper()
	const path = "docs/feature-spec-mvp.md"
	b, err := os.ReadFile(filepath.Join("..", filepath.FromSlash(path)))
	if err != nil {
		t.Errorf("%s: %v", path, err)
		return
	}
	lines := strings.Split(string(b), "\n")
	line := func(n int) string { // the 1-based line n; "" past either end
		if n < 1 || n > len(lines) {
			return ""
		}
		return lines[n-1]
	}
	var headings []int
	for i, l := range lines {
		if strings.HasPrefix(l, "**F13.2 ") {
			headings = append(headings, i+1)
		}
	}
	if len(headings) != 1 || headings[0] != f13First-1 {
		t.Errorf("%s: F13.2 heading on lines %v, want only line %d. A line inserted or deleted above F13.2 moves "+
			"every F13.2 row, so every spec:<line> key of coverageManifest is stale: move the keys, f13First and f13Last "+
			"to the rows' new lines", path, headings, f13First-1)
		return
	}
	last := f13First - 1
	for strings.HasPrefix(line(last+1), "- ") {
		last++
	}
	if last != f13Last {
		t.Errorf("%s: the F13.2 rows run from line %d to %d, want %d to %d: a row was added or removed, so give it a "+
			"key or drop its key, and move the keys after it", path, f13First, last, f13First, f13Last)
	}
	for _, r := range rows {
		key, ok := strings.CutPrefix(r.row, "spec:")
		if !ok {
			continue
		}
		n, err := strconv.Atoi(key)
		if err != nil {
			t.Errorf("row %s: the key is not spec:<line>", r.row)
			continue
		}
		want := "- " + r.what
		if !strings.HasPrefix(line(n), want) {
			t.Errorf("row %s: %s line %d is %.90q, want a row that begins %q", r.row, path, n, line(n), want)
		}
		begins := 0
		for m := f13First; m <= f13Last; m++ {
			if strings.HasPrefix(line(m), want) {
				begins++
			}
		}
		if begins > 1 {
			t.Errorf("row %s: %d F13.2 rows begin %q, want 1: lengthen the label", r.row, begins, want)
		}
	}
}
