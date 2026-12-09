package engine_test

import (
	"encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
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
// reasonParams to the Reason.code enum of contracts/ruleset.schema.json,
// read as a file, so a new code with no reasonParams row and no golden
// cannot pass (TestSchemaEnumsMatchConstants holds the enum to the
// constants).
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

	b, err := os.ReadFile(filepath.Join("..", "contracts", "ruleset.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Defs struct {
			Reason struct {
				Properties struct {
					Code struct {
						Enum []string `json:"enum"`
					} `json:"code"`
				} `json:"properties"`
			} `json:"Reason"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(b, &schema); err != nil {
		t.Fatalf("decode ruleset.schema.json: %v", err)
	}
	enum := slices.Sorted(slices.Values(schema.Defs.Reason.Properties.Code.Enum))
	if len(enum) == 0 {
		t.Fatal("ruleset.schema.json: no $defs.Reason.properties.code.enum")
	}
	if onlyCatalog, onlyEnum := setDiff(catalog, enum), setDiff(enum, catalog); len(onlyCatalog)+len(onlyEnum) > 0 {
		t.Errorf("reasonParams keys differ from the schema's Reason.code enum: only in reasonParams %v, only in the schema %v",
			onlyCatalog, onlyEnum)
	}
	t.Logf("%d of %d reason codes have a golden file; the schema enum has %d codes",
		len(catalog)-len(missing), len(catalog), len(enum))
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

// coverageRow pins one F13.2 line (spec:563–596, docs/feature-spec-mvp.md)
// or one table A bug (SAD §5.6, sad:555–563) to the goldens, a
// repo-relative fixture path or an engine test that cover it.
type coverageRow struct {
	row      string   // "spec:<line>" or "A<n>"
	what     string   // a short label of the case
	goldens  []string // golden names, without .json
	fixture  string   // a repo-relative fixture path
	testFile string   // a repo-relative test file holding testFunc
	testFunc string
}

// coverageManifest is issue #19's Manifest. spec:584 has no golden: a
// rejected rule set produces no Output (#19 In scope 1). spec:578 is a
// write-side rule; the engine ignores a stored one (issue #62).
var coverageManifest = []coverageRow{
	{row: "spec:563", what: "hepatitis B + 6in1 × 3", goldens: []string{"f13-hepb-birth-dose-6in1-complete"}},
	{row: "spec:564", what: "Rota, unknown product", goldens: []string{"f13-rota-unknown-product-safest-series"}},
	{row: "spec:565", what: "Rotarix then RotaTeq", goldens: []string{"f13-rotarix-rotateq-switched-product"}},
	{row: "spec:566", what: "7 months, no Rota", goldens: []string{"f13-rota-seven-months-no-dose-out-of-age"}},
	{row: "spec:567", what: "before min age / interval", goldens: []string{"f13-dose-before-min-age", "f13-dose-before-min-interval"}},
	{row: "spec:568", what: "overlapping estimated dates", goldens: []string{"f13-overlapping-estimated-dates"}},
	{row: "spec:569", what: "Gardasil 9 at estimated 14–15", goldens: []string{"f13-hpv-start-age-uncertain"}},
	{row: "spec:570", what: "pregnant + live vaccine", goldens: []string{"f13-pregnant-live-vaccine-deferred"}},
	{row: "spec:571", what: "\"Chưa nhập xong\" (\"Not finished entering\"), 6 months, 0 records", goldens: []string{"f13-not-entered-six-month-old"}},
	{row: "spec:572", what: "\"Chưa nhập xong\", later milestone", goldens: []string{"f13-not-entered-after-chosen-moment"}},
	{row: "spec:573", what: "5 weeks, upcoming", goldens: []string{"f13-5-week-old-upcoming"}},
	{row: "spec:574", what: "rollback keeps suspension", goldens: []string{"f13-suspension-current-version", "f13-suspension-survives-rollback"}},
	{row: "spec:575", what: "45 years, option 1 or 2", goldens: []string{"f13-adult-quick-button-option-1", "f13-adult-quick-button-option-2"}},
	{row: "spec:576", what: "45 years, option 3", goldens: []string{"f13-adult-option-3-computed-normally"}},
	{row: "spec:577", what: "\"Đang theo phác đồ\" (\"On series\")", goldens: []string{"f13-on-track", "f13-no-birth-measles-dose-2"}},
	{row: "spec:578", what: "\"Đã có miễn dịch\" (\"Already immune\") not selectable for tetanus; a stored one is ignored", testFile: "engine/booster_test.go", testFunc: "TestStoredImmuneOnBoosterDiseaseIgnored"},
	{row: "spec:579", what: "buffer 0", goldens: []string{"f13-buffer0-due-on-due-date", "f13-buffer0-overdue-at-due-plus-7"}},
	{row: "spec:580", what: "first milestone > 6 months", goldens: []string{"f13-no-dose-not-yet-scheduled"}},
	{row: "spec:581", what: "max age to complete caps", goldens: []string{"f13-max-age-complete-capped", "f13-max-age-complete-capped-last-day", "f13-max-age-complete-month-birth"}},
	{row: "spec:582", what: "RotaTeq at 14 weeks, today 29 weeks", goldens: []string{"f13-rotateq-series-may-not-complete", "f13-rotateq-month-dose-out-of-age-uncertain"}},
	{row: "spec:583", what: "Rotarix + RotaTeq after max age", goldens: []string{"f13-mixed-products-dose-after-rotarix-max-age", "f13-mixed-products-rotarix-complete-rotateq-out-of-age"}},
	{row: "spec:584", what: "plans with different dose counts", fixture: "ruleset/testdata/validate/reject-plans-different-dose-counts.json"},
	{row: "spec:585", what: "Rotarix at 16 weeks 4 days", goldens: []string{"f13-rotarix-dose-1-after-max-age-start"}},
	{row: "spec:586", what: "HPV level-4 dose 2", goldens: []string{"f13-hpv-level4-dose-2-feasible", "f13-hpv-level4-dose-2-no-feasible-placement"}},
	{row: "spec:587", what: "no birth date, measles dose 1", goldens: []string{"f13-no-birth-measles-dose-2"}},
	{row: "spec:588", what: "HPV birth year across brackets", goldens: []string{"f13-hpv-birth-year-ends-choose-different-brackets"}},
	{row: "spec:589", what: "3 years, Rota level 4", goldens: []string{"f13-rota-level-4-three-year-old-out-of-age"}},
	{row: "spec:590", what: "\"Chưa nhập xong\", 1 of 3", goldens: []string{"f13-not-entered-pertussis-one-of-three"}},
	{row: "spec:591", what: "\"Không nhớ thời nhỏ\" (\"Don't remember childhood\"), later milestone", goldens: []string{"f13-forgot-childhood-later-milestone"}},
	{row: "spec:592", what: "off-catalog product complete", goldens: []string{"f13-off-catalog-complete"}},
	{row: "spec:593", what: "month birth, upcoming vs not yet scheduled", goldens: []string{"f13-birth-month-upcoming-vs-not-yet-scheduled"}},
	{row: "spec:594", what: "\"Đã có miễn dịch\" with records", goldens: []string{"f13-immune-with-dose-records-acknowledged"}},
	{row: "spec:595", what: "seasonal window passes", goldens: []string{"f13-seasonal-booster-next-season"}},
	{row: "spec:596", what: "pregnant, live and non-live", goldens: []string{"f13-pregnant-live-vaccine-deferred"}},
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

// TestCoverageManifest checks coverageManifest (SAD §5.7, the "golden cases
// for every reason code" bullet; issue #19 In scope 3): one row per F13.2
// line spec:563–596 and per table A bug A1–A9; every named golden, fixture
// and engine test exists; and every f13-* golden is mapped by some row, so
// a new F13.2 golden must be added here.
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
	if spec != 34 || table != 9 {
		t.Errorf("%d F13.2 rows and %d table A rows, want 34 and 9", spec, table)
	}
	for line := 563; line <= 596; line++ {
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
}
