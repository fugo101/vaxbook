// Package contracts_test checks contracts/ruleset.schema.json against the
// engine's test data and Go structs. It lives outside engine/ so the engine
// keeps zero third-party dependencies.
package contracts_test

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/fugo101/vaxbook/engine"
	"github.com/fugo101/vaxbook/ruleset"
	"github.com/fugo101/vaxbook/ruleset/contractjson"
)

const schemaFile = "ruleset.schema.json"

func readJSON(t *testing.T, path string) any {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	v, err := jsonschema.UnmarshalJSON(bytes.NewReader(b))
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return v
}

// compile returns the schema at #/$defs/<def>, or the root for def "". It
// leaves format assertion off, the draft 2020-12 default, so the tests see
// what a consumer with default settings sees: the schema must not depend on
// "format" to reject anything.
func compile(t *testing.T, def string) *jsonschema.Schema {
	t.Helper()
	abs, err := filepath.Abs(schemaFile)
	if err != nil {
		t.Fatal(err)
	}
	c := jsonschema.NewCompiler()
	c.DefaultDraft(jsonschema.Draft2020)
	if err := c.AddResource(abs, readJSON(t, schemaFile)); err != nil {
		t.Fatal(err)
	}
	loc := abs
	if def != "" {
		loc += "#/$defs/" + def
	}
	s, err := c.Compile(loc)
	if err != nil {
		t.Fatalf("compile %s: %v", loc, err)
	}
	return s
}

func glob(t *testing.T, pattern string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.FromSlash(pattern))
	if err != nil || len(files) == 0 {
		t.Fatalf("no files match %s: %v", pattern, err)
	}
	return files
}

func TestFixtureRuleSetsMatchSchema(t *testing.T) {
	t.Parallel()
	root := compile(t, "")
	for _, f := range glob(t, "../engine/testdata/rulesets/*.json") {
		if err := root.Validate(readJSON(t, f)); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
}

// The rejected snapshots are shape-valid, so only ruleset.Validate rejects
// them, except those named reject-schema-*: they break a schema keyword that
// Validate mirrors (minLength, uniqueItems, the Id pattern), and the schema
// must reject them too (R1).
func TestRejectedRuleSetsMatchSchema(t *testing.T) {
	t.Parallel()
	snap := compile(t, "Snapshot")
	for _, f := range glob(t, "../ruleset/testdata/validate/*.json") {
		doc, _ := readJSON(t, f).(map[string]any)
		err := snap.Validate(doc["snapshot"])
		switch schemaOnly := strings.HasPrefix(filepath.Base(f), "reject-schema-"); {
		case schemaOnly && err == nil:
			t.Errorf("%s: the schema accepts a snapshot named reject-schema-*", f)
		case !schemaOnly && err != nil:
			t.Errorf("%s: %v", f, err)
		}
	}
}

func TestGoldenFilesMatchSchema(t *testing.T) {
	t.Parallel()
	input, output := compile(t, "Input"), compile(t, "Output")
	for _, f := range glob(t, "../engine/testdata/golden/*.json") {
		doc, _ := readJSON(t, f).(map[string]any)
		if err := input.Validate(doc["input"]); err != nil {
			t.Errorf("%s input: %v", f, err)
		}
		if err := output.Validate(doc["output"]); err != nil {
			t.Errorf("%s output: %v", f, err)
		}
	}
}

func TestSchemaRejects(t *testing.T) {
	t.Parallel()
	cases := map[string]struct{ def, doc string }{
		"bucket and block":          {"Assessment", `{"disease": "a", "bucket": "due", "block": "notYetScheduled"}`},
		"neither bucket nor block":  {"Assessment", `{"disease": "a"}`},
		"unknown with next dose":    {"Assessment", `{"disease": "a", "bucket": "unknown", "nextDose": {"number": 1, "earliest": "2026-01-01", "due": "2026-01-01", "overdue": "2026-01-08"}}`},
		"unknown member":            {"Disease", `{"id": "a", "name": "A", "extra": 1}`},
		"span with leading zero":    {"Span", `"P06W"`},
		"span without unit":         {"Span", `"P6"`},
		"compact S1 span":           {"Span", `"6w"`},
		"compound span":             {"Span", `"P1Y6M"`},
		"impossible date":           {"Date", `"2026-02-30"`},
		"year zero":                 {"Date", `"0000-01-01"`},
		"month thirteen":            {"Date", `"2026-13-01"`},
		"day 31 in a 30-day month":  {"Date", `"2026-04-31"`},
		"leap day, common year":     {"Date", `"2025-02-29"`},
		"leap day, 1900":            {"Date", `"1900-02-29"`},
		"dose number zero":          {"NextDose", `{"number": 0, "earliest": "2026-01-01", "due": "2026-01-01", "overdue": "2026-01-08"}`},
		"unknown reason code":       {"Reason", `{"code": "NOPE"}`},
		"string count param":        {"Reason", `{"code": "DOSE_INVALID", "params": {"checks": ["minAge"], "dose": "r1", "number": "2"}}`},
		"comma-joined checks":       {"Reason", `{"code": "DOSE_INVALID", "params": {"checks": "minAge,minInterval", "dose": "r1", "number": 2}}`},
		"unknown check":             {"ReasonParams", `{"checks": ["maxAge"]}`},
		"repeated check":            {"ReasonParams", `{"checks": ["minAge", "minAge"]}`},
		"no checks":                 {"ReasonParams", `{"checks": []}`},
		"empty params":              {"Reason", `{"code": "COMPLETE", "params": {}}`},
		"unknown param":             {"ReasonParams", `{"disease": "a"}`},
		"param number zero":         {"ReasonParams", `{"number": 0}`},
		"duplicate disease":         {"DoseRecord", `{"id": "r", "diseases": ["a", "a"], "date": {"value": "2026-01-01", "precision": "day"}}`},
		"bad precision":             {"RecalledDate", `{"value": "2026", "precision": "decade"}`},
		"null date value":           {"RecalledDate", `{"value": null, "precision": "day"}`},
		"numeric date value":        {"RecalledDate", `{"value": 20260210, "precision": "day"}`},
		"uppercase id":              {"Id", `"Ab"`},
		"user dose number zero":     {"DoseRecord", `{"id": "r", "diseases": ["a"], "date": {"precision": "unknown"}, "doseNumbers": {"a": 0}}`},
		"dose number fraction":      {"DoseRecord", `{"id": "r", "diseases": ["a"], "date": {"precision": "unknown"}, "doseNumbers": {"a": 1.5}}`},
		"dose number too large":     {"DoseRecord", `{"id": "r", "diseases": ["a"], "date": {"precision": "unknown"}, "doseNumbers": {"a": 1000}}`},
		"dose number string":        {"DoseRecord", `{"id": "r", "diseases": ["a"], "date": {"precision": "unknown"}, "doseNumbers": {"a": "2"}}`},
		"dose numbers bad key":      {"DoseRecord", `{"id": "r", "diseases": ["a"], "date": {"precision": "unknown"}, "doseNumbers": {"Bad Key": 1}}`},
		"dose numbers array":        {"DoseRecord", `{"id": "r", "diseases": ["a"], "date": {"precision": "unknown"}, "doseNumbers": [1]}`},
		"estimated false":           {"Assessment", `{"disease": "a", "bucket": "due", "estimated": false}`},
		"unknown hint":              {"ReasonParams", `{"hint": "fullName"}`},
		"no doses":                  {"ReasonParams", `{"doses": []}`},
		"repeated overlapping dose": {"ReasonParams", `{"doses": ["r1", "r1"]}`},
		"no implied numbers":        {"ReasonParams", `{"numbers": []}`},
		"implied number zero":       {"ReasonParams", `{"numbers": [0]}`},
		"one candidate":             {"ReasonParams", `{"candidates": [{"series": "s"}]}`},
		"candidate without series":  {"ReasonParams", `{"candidates": [{"product": "p"}, {"series": "s"}]}`},
		"repeated candidate":        {"ReasonParams", `{"candidates": [{"series": "s"}, {"series": "s"}]}`},
		"candidate empty product":   {"SeriesRef", `{"product": "", "series": "s"}`},
		"candidates as strings":     {"ReasonParams", `{"candidates": ["p/s", "generic/t"]}`},
		"empty seriesUsed":          {"Assessment", `{"disease": "a", "bucket": "due", "seriesUsed": []}`},
		"repeated seriesUsed":       {"Assessment", `{"disease": "a", "bucket": "due", "seriesUsed": ["s", "s"]}`},
		"empty products":            {"Assessment", `{"disease": "a", "bucket": "due", "products": []}`},
		"empty dose product":        {"DoseRecord", `{"id": "r", "diseases": ["a"], "product": "", "date": {"precision": "unknown"}}`},
		"empty free product":        {"DoseRecord", `{"id": "r", "diseases": ["a"], "freeProduct": "", "date": {"precision": "unknown"}}`},
		"numeric dose product":      {"DoseRecord", `{"id": "r", "diseases": ["a"], "product": 1, "date": {"precision": "unknown"}}`},
		"product without live":      {"Product", `{"id": "p", "name": "P", "diseases": ["a"]}`},
		"product live as a string":  {"Product", `{"id": "p", "name": "P", "diseases": ["a"], "live": "true"}`},
		"product without diseases":  {"Product", `{"id": "p", "name": "P", "diseases": [], "live": false}`},
		"product repeated disease":  {"Product", `{"id": "p", "name": "P", "diseases": ["a", "a"], "live": false}`},
		"product empty name":        {"Product", `{"id": "p", "name": "", "diseases": ["a"], "live": false}`},
		"out of age with next dose": {"Assessment", `{"disease": "a", "block": "outOfAge", "nextDose": {"number": 1, "earliest": "2026-01-01", "due": "2026-01-01", "overdue": "2026-01-08"}}`},
		"start age without min":     {"StartAge", `{"max": "P15Y"}`},
		"start age bad span":        {"StartAge", `{"min": "9y"}`},
		"start age unknown member":  {"StartAge", `{"min": "P9Y", "upTo": "P15Y"}`},
		"series product not an id":  {"Series", `{"id": "s", "disease": "a", "product": "Bad", "stage": "childhood", "plans": [{"id": "p", "doses": [{"minAge": "P6W", "recommended": {"from": "birth", "offset": "P2M"}}]}]}`},
		"month-day leap day":        {"MonthDay", `"02-29"`},
		"month-day month thirteen":  {"MonthDay", `"13-01"`},
		"month-day one-digit month": {"MonthDay", `"9-01"`},
		"rule unknown member":       {"Rule", `{"id": "r", "kind": "sameProduct", "disease": "a", "zz": 1}`},
		"rule without kind":         {"Rule", `{"id": "r", "disease": "a"}`},
		"season window without to":  {"SeasonWindow", `{"from": "09-01"}`},
		// A kind member's enum, minItems and Id pattern apply on a rule of
		// its kind; its type applies on every rule, as in the decoder.
		"booster after series not an id":     {"Rule", `{"id": "r", "kind": "booster", "disease": "a", "afterSeries": "Bad"}`},
		"booster last dose unknown not enum": {"Rule", `{"id": "r", "kind": "booster", "disease": "a", "onLastDoseUnknown": "maybe"}`},
		"extra dose products empty":          {"Rule", `{"id": "r", "kind": "extraDose", "disease": "a", "products": []}`},
		"extra dose product not an id":       {"Rule", `{"id": "r", "kind": "extraDose", "disease": "a", "products": ["Bad"]}`},
		"same product after series number":   {"Rule", `{"id": "r", "kind": "sameProduct", "disease": "a", "afterSeries": 1}`},
		"same product products not array":    {"Rule", `{"id": "r", "kind": "sameProduct", "disease": "a", "products": "p"}`},
		// Neither pregnancy block has a next dose (issue #18 In scope 1).
		"in pregnancy with next dose":       {"Assessment", `{"disease": "a", "block": "inPregnancy", "nextDose": {"number": 1, "earliest": "2026-01-01", "due": "2026-01-01", "overdue": "2026-01-08"}}`},
		"pregnancy deferred with next dose": {"Assessment", `{"disease": "a", "block": "pregnancyDeferred", "nextDose": {"number": 1, "earliest": "2026-01-01", "due": "2026-01-01", "overdue": "2026-01-08"}}`},
		// Each code has only its own params, and those it always has (SAD
		// §5.4; TestSchemaReasonParams in engine holds every code to it).
		"param on a code without any":  {"Reason", `{"code": "COMPLETE", "params": {"dose": "r1"}}`},
		"param of another code added":  {"Reason", `{"code": "INVALID_DATE", "params": {"dose": "r1", "number": 1}}`},
		"param of another code only":   {"Reason", `{"code": "SAFEST_SERIES", "params": {"series": "s"}}`},
		"variant on another code":      {"Reason", `{"code": "SUSPENDED", "params": {"variant": "everVaccinated"}}`},
		"params missing":               {"Reason", `{"code": "INVALID_DATE"}`},
		"one param missing":            {"Reason", `{"code": "DOSE_INVALID", "params": {"checks": ["minAge"], "dose": "r1"}}`},
		"empty params of optional one": {"Reason", `{"code": "NOT_ENTERED", "params": {}}`},
	}
	for name, c := range cases {
		v, err := jsonschema.UnmarshalJSON(strings.NewReader(c.doc))
		if err != nil {
			t.Fatal(err)
		}
		if err := compile(t, c.def).Validate(v); err == nil {
			t.Errorf("%s: %s accepted %s", name, c.def, c.doc)
		}
	}
}

// TestRecalledDateAcceptsAnyString: engine.Validate reports a recalled date
// value that does not parse as INVALID_DATE, and on a dose record Evaluate
// still assesses the profile (⚪, A9). So the schema accepts every string,
// or a client validating against it would reject the record instead.
func TestRecalledDateAcceptsAnyString(t *testing.T) {
	t.Parallel()
	recalled := compile(t, "RecalledDate")
	for _, value := range []string{
		"2026-02-30", "10/02/2026", "2026-1-5", "", " 2026-01-01", "2026-01-01T00:00:00Z",
		"２０２６-０１-０１", "2026-01", "2026", strings.Repeat("9", 200),
	} {
		doc := map[string]any{"value": value, "precision": "day"}
		if err := recalled.Validate(doc); err != nil {
			t.Errorf("RecalledDate rejected value %q: %v", value, err)
		}
	}
}

// TestDoseProductAcceptsAnyString: engine.Validate reports a product ID the
// rule set does not have as UNKNOWN_PRODUCT, record-scoped, and Evaluate still
// assesses the profile (⚪, issue #14). So the schema gives the member no Id
// pattern, or a client validating against it would reject the record instead.
func TestDoseProductAcceptsAnyString(t *testing.T) {
	t.Parallel()
	record := compile(t, "DoseRecord")
	for _, value := range []string{"rotavin", "Rotavin", "vaccine x", "-", "２"} {
		doc := map[string]any{"id": "r", "diseases": []any{"a"}, "product": value, "date": map[string]any{"precision": "unknown"}}
		if err := record.Validate(doc); err != nil {
			t.Errorf("DoseRecord rejected product %q: %v", value, err)
		}
	}
}

// TestDatePatternMatchesParseDate: $defs/Date's pattern alone accepts exactly
// the strings engine.ParseDate accepts, so a validator that treats "format" as
// an annotation agrees with the decoder. Every year is tried on the dates
// where the calendar depends on the year; every month and day pair, valid or
// not, is tried on years at the edges and at the leap-year rule's cases.
func TestDatePatternMatchesParseDate(t *testing.T) {
	t.Parallel()
	pattern, _ := schemaDefs(t)["Date"]["pattern"].(string)
	re, err := regexp.Compile(pattern)
	if err != nil {
		t.Fatalf("$defs/Date pattern %q: %v", pattern, err)
	}
	check := func(s string) {
		_, perr := engine.ParseDate(s)
		if got, want := re.MatchString(s), perr == nil; got != want {
			t.Errorf("%q: pattern match %v, ParseDate ok %v", s, got, want)
		}
	}
	for y := range 10000 {
		for _, md := range []string{"01-01", "02-28", "02-29", "02-30", "12-31"} {
			check(fmt.Sprintf("%04d-%s", y, md))
		}
	}
	for _, y := range []int{0, 1, 4, 100, 400, 1900, 1999, 2000, 2023, 2024, 2100, 9999} {
		for m := range 14 {
			for d := range 33 {
				check(fmt.Sprintf("%04d-%02d-%02d", y, m, d))
			}
		}
	}
}

// TestSpanPatternMatchesParseSpan: $defs/Span's pattern accepts exactly the
// strings ruleset.ParseSpan accepts, over every count up to past the cap,
// every designator letter in both cases, and leading zeros.
func TestSpanPatternMatchesParseSpan(t *testing.T) {
	t.Parallel()
	pattern, _ := schemaDefs(t)["Span"]["pattern"].(string)
	re, err := regexp.Compile(pattern)
	if err != nil {
		t.Fatalf("$defs/Span pattern %q: %v", pattern, err)
	}
	check := func(s string) {
		_, perr := ruleset.ParseSpan(s)
		if got, want := re.MatchString(s), perr == nil; got != want {
			t.Errorf("%q: pattern match %v, ParseSpan ok %v", s, got, want)
		}
	}
	for n := range 1201 {
		for _, u := range "DWMYdwmyHST" {
			for _, form := range []string{"P%d%c", "P0%d%c", "P%03d%c", "p%d%c", "%d%c", "PT%d%c", "P%d%cP"} {
				check(fmt.Sprintf(form, n, u))
			}
		}
	}
	for _, s := range []string{"", "P", "PD", "P-1D", "P1Y6M", "P14W6D", " P1D", "P1D "} {
		check(s)
	}
}

// TestMonthDayPatternMatchesParseMonthDay: $defs/MonthDay's pattern accepts
// exactly the strings ruleset.ParseMonthDay accepts, over every month and day
// pair, valid or not, and malformed forms (issue #17).
func TestMonthDayPatternMatchesParseMonthDay(t *testing.T) {
	t.Parallel()
	pattern, _ := schemaDefs(t)["MonthDay"]["pattern"].(string)
	re, err := regexp.Compile(pattern)
	if err != nil {
		t.Fatalf("$defs/MonthDay pattern %q: %v", pattern, err)
	}
	check := func(s string) {
		_, perr := ruleset.ParseMonthDay(s)
		if got, want := re.MatchString(s), perr == nil; got != want {
			t.Errorf("%q: pattern match %v, ParseMonthDay ok %v", s, got, want)
		}
	}
	for m := range 14 {
		for d := range 33 {
			check(fmt.Sprintf("%02d-%02d", m, d))
		}
	}
	for _, s := range []string{"", "9-01", "09-1", "0901", "09/01", " 09-01", "09-01 ", "2026-09-01", "+9-01", "09-0a", "１２-０１"} {
		check(s)
	}
}

// TestSchemaMatchesStructs: for every object $def, the schema's members are
// the Go struct's JSON members, and its required list is the members the
// decoders require (contractjson.Members: no omitempty or omitzero). A union
// (Reason) has the members of all its branches and requires those that every
// branch requires.
func TestSchemaMatchesStructs(t *testing.T) {
	t.Parallel()
	types := map[string]reflect.Type{
		"Snapshot":     reflect.TypeFor[ruleset.Snapshot](),
		"Disease":      reflect.TypeFor[ruleset.Disease](),
		"Product":      reflect.TypeFor[ruleset.Product](),
		"Series":       reflect.TypeFor[ruleset.Series](),
		"StartAge":     reflect.TypeFor[ruleset.StartAge](),
		"Rule":         reflect.TypeFor[ruleset.Rule](),
		"SeasonWindow": reflect.TypeFor[ruleset.SeasonWindow](),
		"Plan":         reflect.TypeFor[ruleset.Plan](),
		"DoseRule":     reflect.TypeFor[ruleset.DoseRule](),
		"Milestone":    reflect.TypeFor[ruleset.Milestone](),
		"Input":        reflect.TypeFor[engine.Input](),
		"Profile":      reflect.TypeFor[engine.Profile](),
		"Pregnancy":    reflect.TypeFor[engine.Pregnancy](),
		"RecalledDate": reflect.TypeFor[engine.RecalledDate](),
		"DoseRecord":   reflect.TypeFor[engine.DoseRecord](),
		"Declaration":  reflect.TypeFor[engine.Declaration](),
		"Suspension":   reflect.TypeFor[engine.Suspension](),
		"Output":       reflect.TypeFor[engine.Output](),
		"Assessment":   reflect.TypeFor[engine.Assessment](),
		"NextDose":     reflect.TypeFor[engine.NextDose](),
		"Reason":       reflect.TypeFor[engine.Reason](),
		"ReasonParams": reflect.TypeFor[engine.ReasonParams](),
		"SeriesRef":    reflect.TypeFor[engine.SeriesRef](),
	}
	defs := schemaDefs(t)
	for name, def := range defs {
		if def["type"] == "object" {
			if _, ok := types[name]; !ok {
				t.Errorf("$defs/%s has no Go struct in this test", name)
			}
		}
	}
	for name, typ := range types {
		def, ok := defs[name]
		if !ok {
			t.Errorf("no $defs/%s for %s", name, typ)
			continue
		}
		props, _ := def["properties"].(map[string]any)
		var required []string
		for _, r := range asSlice(def["required"]) {
			required = append(required, r.(string))
		}
		closed := def["additionalProperties"] == false
		if branches := unionBranches(def); branches != nil {
			props, required, closed = mergeBranches(branches)
		}
		var members, mandatory []string
		for _, m := range contractjson.Members(typ) {
			members = append(members, m.Name)
			if m.Required {
				mandatory = append(mandatory, m.Name)
			}
		}
		if got, want := slices.Sorted(maps.Keys(props)), slices.Sorted(slices.Values(members)); !slices.Equal(got, want) {
			t.Errorf("$defs/%s properties %v, Go %s members %v", name, got, typ, want)
		}
		slices.Sort(required)
		slices.Sort(mandatory)
		if !slices.Equal(required, mandatory) {
			t.Errorf("$defs/%s required %v, Go %s members without omitempty/omitzero %v", name, required, typ, mandatory)
		}
		if !closed {
			t.Errorf("$defs/%s allows additional properties", name)
		}
	}
}

// unionBranches returns the oneOf branches of a $def that is a union: one with
// no properties of its own, unlike Assessment, whose oneOf only picks between
// bucket and block.
func unionBranches(def map[string]any) []map[string]any {
	if def["properties"] != nil {
		return nil
	}
	var out []map[string]any
	for _, b := range asSlice(def["oneOf"]) {
		m, _ := b.(map[string]any)
		out = append(out, m)
	}
	return out
}

// mergeBranches returns the members of any branch, the required members of
// every branch, and whether every branch is closed.
func mergeBranches(branches []map[string]any) (props map[string]any, required []string, closed bool) {
	props, closed = map[string]any{}, true
	count := map[string]int{}
	for _, b := range branches {
		p, _ := b["properties"].(map[string]any)
		maps.Copy(props, p)
		for _, r := range asSlice(b["required"]) {
			count[r.(string)]++
		}
		closed = closed && b["additionalProperties"] == false
	}
	for name, n := range count {
		if n == len(branches) {
			required = append(required, name)
		}
	}
	return props, required, closed
}

// TestSchemaEnumsMatchConstants: every enum lists exactly the Go constants.
// Problem codes are not here: the schema has no Problem definition (engine
// problems reach clients only through the WASM bridge, and openapi.yaml has
// only the RFC 9457 wrapper). TestProblemCodeStrings in engine and ruleset
// pins their strings instead (issue #14, In scope 12).
func TestSchemaEnumsMatchConstants(t *testing.T) {
	t.Parallel()
	defs := schemaDefs(t)
	// enum reads a member's enum from the def's properties or, for a Rule
	// member of one kind, from the allOf branch of that kind. For a union it
	// lists the enums of all branches, so a value in two of them shows twice.
	enum := func(def, member string) []string {
		props, _ := defs[def]["properties"].(map[string]any)
		m, _ := props[member].(map[string]any)
		for _, b := range asSlice(defs[def]["allOf"]) {
			then, _ := b.(map[string]any)["then"].(map[string]any)
			tprops, _ := then["properties"].(map[string]any)
			if tm, ok := tprops[member].(map[string]any); ok && tm["enum"] != nil {
				m = tm
			}
		}
		if m["type"] == "array" {
			m, _ = m["items"].(map[string]any)
		}
		values := asSlice(m["enum"])
		for _, b := range unionBranches(defs[def]) {
			p, _ := b["properties"].(map[string]any)
			bm, _ := p[member].(map[string]any)
			values = append(values, asSlice(bm["enum"])...)
		}
		var out []string
		for _, v := range values {
			out = append(out, v.(string))
		}
		slices.Sort(out)
		return out
	}
	str := func(vs ...any) []string {
		var out []string
		for _, v := range vs {
			out = append(out, reflect.ValueOf(v).String())
		}
		slices.Sort(out)
		return out
	}
	cases := []struct {
		def, member string
		want        []string
	}{
		{"Series", "stage", str(ruleset.Childhood, ruleset.Adult)},
		{"Milestone", "from", str(ruleset.FromBirth, ruleset.FromFirstDose, ruleset.FromPreviousDose)},
		{"RecalledDate", "precision", str(engine.Day, engine.Month, engine.Year, engine.Unknown, engine.None)},
		{"Assessment", "bucket", str(engine.BucketOverdue, engine.BucketDue, engine.BucketUpcoming, engine.BucketUnknown, engine.BucketComplete)},
		{"Assessment", "block", str(engine.BlockNotYetScheduled, engine.BlockOutOfAge, engine.BlockInfoOnly, engine.BlockAcknowledged,
			engine.BlockInPregnancy, engine.BlockPregnancyDeferred)},
		{"Reason", "code", str(engine.ReasonInvalidDate, engine.ReasonOutOfRange, engine.ReasonDateInFuture, engine.ReasonDateBeforeBirth,
			engine.ReasonUnexpectedValue, engine.ReasonUnknownProduct, engine.ReasonOverlappingEstimatedDates, engine.ReasonNumberingConflict,
			engine.ReasonImpliedEarlierDoses, engine.ReasonSafestSeries, engine.ReasonBirthDateImprecise, engine.ReasonDoseInvalid,
			engine.ReasonDosePossiblyInvalid, engine.ReasonIntervalUnverifiable, engine.ReasonComplete, engine.ReasonProductNotInCatalog,
			engine.ReasonPreviousDoseDateUnknown, engine.ReasonNoBirthDate, engine.ReasonFirstDoseDateAssumed,
			engine.ReasonAlternativePlans, engine.ReasonOnTrack, engine.ReasonAgeAtStartUncertain, engine.ReasonOutOfAge,
			engine.ReasonDoseAfterMaxAge, engine.ReasonCheckProductName, engine.ReasonMixedProducts,
			engine.ReasonDueCappedByMaxAge, engine.ReasonSeriesMayNotComplete, engine.ReasonOutOfAgeUncertain,
			engine.ReasonNoSeriesInEffect, engine.ReasonCatchUpAskDoctor, engine.ReasonRuleChangePending,
			engine.ReasonInfoOnly, engine.ReasonDeclaredImmune, engine.ReasonDeclaredDoctorAdvisedAgainst,
			engine.ReasonDeclaredPostponedUntil, engine.ReasonDeclaredDeclined, engine.ReasonSuspended,
			engine.ReasonNotEntered, engine.ReasonForgotChildhood, engine.ReasonDeclaredUnknown,
			engine.ReasonBoosterDue, engine.ReasonSwitchedProduct,
			engine.ReasonInPregnancy, engine.ReasonLiveVaccineBeforePregnancy, engine.ReasonPrePregnancy,
			engine.ReasonPregnancyDeferred, engine.ReasonPostpartumAskDoctor, engine.ReasonDosePossiblyExtra)},
		{"ReasonParams", "checks", str(engine.CheckMinAge, engine.CheckMinInterval, engine.CheckMinIntervalFromFirst,
			engine.CheckMaxAgeStart, engine.CheckMaxAgeComplete)},
		{"ReasonParams", "hint", str(engine.HintBirthMonth, engine.HintFullBirthDate)},
		{"ReasonParams", "variant", str(engine.VariantEverVaccinated)},
		{"Disease", "scheduling", str(ruleset.Scheduled, ruleset.InfoOnly, ruleset.PregnancyInfoOnly)},
		{"Profile", "sex", str(engine.SexMale, engine.SexFemale)},
		{"Pregnancy", "status", str(engine.PregnancyPregnant, engine.PregnancyPlanning)},
		{"Profile", "historyStatus", str(engine.HistoryNotFinished, engine.HistoryForgotChildhood,
			engine.HistoryNotVaccinated, engine.HistoryFinished)},
		{"Declaration", "kind", str(engine.DeclaredUnknown, engine.DeclaredConfirmedNotVaccinated, engine.DeclaredImmune,
			engine.DeclaredDoctorAdvisedAgainst, engine.DeclaredPostponedUntil, engine.DeclaredDeclined)},
		{"Suspension", "kind", str(engine.SuspendDisease, engine.SuspendSeries, engine.SuspendRule)},
		{"Rule", "kind", str(ruleset.RuleBooster, ruleset.RuleExtraDose, ruleset.RuleSameProduct, ruleset.RulePrePregnancy)},
		{"Rule", "onLastDoseUnknown", str(ruleset.TreatAsDue, ruleset.LastDoseUnknown)},
	}
	for _, c := range cases {
		if got := enum(c.def, c.member); !slices.Equal(got, c.want) {
			t.Errorf("$defs/%s.%s enum %v, Go constants %v", c.def, c.member, got, c.want)
		}
	}
}

// TestSuspensionKindsAgree: GET /api/v1/ruleset/current sends suspensions in
// the engine.Input shape (issue #104), so the Suspension.kind enum of
// openapi.yaml lists exactly the engine's SuspensionKind constants, as the rule
// set schema's does (TestSchemaEnumsMatchConstants).
func TestSuspensionKindsAgree(t *testing.T) {
	t.Parallel()
	doc, err := openapi3.NewLoader().LoadFromFile("openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	ref := doc.Components.Schemas["Suspension"]
	if ref == nil || ref.Value == nil || ref.Value.Properties["kind"] == nil {
		t.Fatal("openapi.yaml has no Suspension.kind")
	}
	var got []string
	for _, v := range ref.Value.Properties["kind"].Value.Enum {
		s, _ := v.(string)
		got = append(got, s)
	}
	slices.Sort(got)
	want := []string{string(engine.SuspendDisease), string(engine.SuspendSeries), string(engine.SuspendRule)}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("openapi.yaml Suspension.kind enum %v, Go constants %v", got, want)
	}
}

func schemaDefs(t *testing.T) map[string]map[string]any {
	t.Helper()
	root, _ := readJSON(t, schemaFile).(map[string]any)
	raw, _ := root["$defs"].(map[string]any)
	defs := make(map[string]map[string]any, len(raw))
	for k, v := range raw {
		defs[k], _ = v.(map[string]any)
	}
	return defs
}

func asSlice(v any) []any {
	s, _ := v.([]any)
	return s
}
