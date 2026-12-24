package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

// The tests in this file pin the data file (issue #131, SAD §6.3, §8; F01.7).
// TestReadsAreConsistent and TestLogsHoldNoProfileText cover the export's
// snapshot and its logs.

func (h *harness) export(token string) *httptest.ResponseRecorder {
	h.t.Helper()
	return h.do(req{method: http.MethodGet, path: "/api/v1/export", cookie: token})
}

// read is the answer of a GET that must succeed.
func (h *harness) read(token, path string) *httptest.ResponseRecorder {
	h.t.Helper()
	rec := h.send(token, http.MethodGet, path, nil)
	if rec.Code != http.StatusOK {
		h.t.Fatalf("GET %s: %d %s", path, rec.Code, rec.Body)
	}
	return rec
}

// seedDataFile gives the account profiles that use every optional member of
// the data file, and returns their IDs in ID order. It creates profiles, dose
// records and declarations out of their file order. The current rule set must
// be illustrative-products.
func (h *harness) seedDataFile(token string) []string {
	h.t.Helper()
	ids := func(n int) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = newV7(h.t)
		}
		slices.Sort(out)
		return out
	}
	day := func(v string) obj { return obj{"value": v, "precision": "day"} }
	p := ids(3)
	// No sex, no birth date and nothing under it.
	h.createProfile(token, obj{"id": p[2], "nickname": "marker-bare", "birth": obj{"precision": "none"}, "historyStatus": "notVaccinated", "text_version": "1"})
	h.createProfile(token, with(child("marker-child"), "id", p[1], "is_self", true, "sex", "female"))
	h.createProfile(token, obj{"id": p[0], "nickname": "marker-adult", "birth": obj{"value": "1990-03", "precision": "month"}, "sex": "female", "historyStatus": "finished", "text_version": "1"})

	d := ids(4)
	for _, body := range []obj{
		{"id": d[3], "diseases": []string{"rota"}, "product": "rotarix", "date": day("2020-07-01"), "doseNumbers": obj{"rota": 1}, "place": "marker-place", "lot": "marker-lot", "note": "marker-note"},
		{"id": d[2], "diseases": []string{"pertussis"}, "freeProduct": "marker-free-product", "date": obj{"value": "2021-03", "precision": "month"}},
		{"id": d[1], "diseases": []string{"rota", "pertussis"}, "date": obj{"value": "2022", "precision": "year"}},
		{"id": d[0], "diseases": []string{"pertussis"}, "date": obj{"precision": "unknown"}},
	} {
		h.createDose(token, p[1], body)
	}
	h.createDose(token, p[0], dose("2021-01-15"))

	h.seedDeclaration(p[1], "removed-disease")
	for _, put := range []struct {
		profile, resource string
		body              obj
	}{
		{p[1], "declarations/rota", obj{"kind": "declined"}},
		{p[1], "declarations/pertussis", obj{"kind": "postponedUntil", "until": "2026-12-01"}},
		{p[0], "pregnancy", obj{"status": "pregnant", "dueDate": "2027-05-01"}},
	} {
		if rec := h.send(token, http.MethodPut, "/api/v1/profiles/"+put.profile+"/"+put.resource, put.body); rec.Code != http.StatusCreated {
			h.t.Fatalf("put %s: %d %s", put.resource, rec.Code, rec.Body)
		}
	}
	return p
}

// profilesAsRead is what the data file's profiles must be, put together from
// the API's own reads. A member a profile read gains fails the comparison
// until the file holds it or this function drops it.
func (h *harness) profilesAsRead(token string) []obj {
	h.t.Helper()
	list := decode[[]obj](h.t, h.read(token, "/api/v1/profiles"))
	for _, p := range list {
		// A reminder setting and a consent state (SAD §6.3).
		delete(p, "notify_enabled")
		delete(p, "adult_profile_consent")
		path := "/api/v1/profiles/" + p["id"].(string)
		p["doses"] = decode[[]any](h.t, h.read(token, path+"/doses"))
		bundle := decode[struct {
			Profile      obj   `json:"profile"`
			Declarations []any `json:"declarations"`
		}](h.t, h.read(token, path+"/bundle"))
		p["declarations"] = bundle.Declarations
		if pregnancy, ok := bundle.Profile["pregnancy"]; ok {
			p["pregnancy"] = pregnancy
		}
	}
	return list
}

// TestDataFileHoldsWhatTheReadsGive: the file has every profile with what the
// API's reads give for it, stored data the current rule set no longer accepts
// included, and its name has the Vietnam day of exported_at.
func TestDataFileHoldsWhatTheReadsGive(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.clock.Advance(8*time.Hour + 30*time.Minute) // 17:30 UTC is 00:30 the next day in Vietnam
	current := h.ruleSet
	h.useProducts()
	token, _ := h.account("a@example.com")
	ids := h.seedDataFile(token)
	// The product of a stored dose leaves the rule set.
	h.ruleSet = current
	requireProblem(t, h.send(token, http.MethodPost, "/api/v1/profiles/"+ids[1]+"/doses", with(dose("2021-02-15"), "product", "rotarix")), http.StatusBadRequest)

	rec := h.export(token)
	if rec.Code != http.StatusOK {
		t.Fatalf("export: %d %s", rec.Code, rec.Body)
	}
	for name, want := range map[string]string{
		"Content-Type":        "application/json",
		"Content-Disposition": `attachment; filename="vaxbook-2026-11-22.json"`,
	} {
		if got := rec.Header().Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	file := decode[obj](t, rec)
	if len(file) != 3 || file["schemaVersion"] != 1.0 || file["exported_at"] != "2026-11-21T17:30:00.123456Z" {
		t.Errorf("file %s, want schemaVersion 1, exported_at 2026-11-21T17:30:00.123456Z and profiles", rec.Body)
	}
	want := h.profilesAsRead(token)
	if len(want) != 3 {
		t.Fatalf("the account lists %d profiles, want 3", len(want))
	}
	if got, want := jsonBody(file["profiles"]), jsonBody(want); got != want {
		t.Errorf("profiles\n%s\nwant\n%s", got, want)
	}

	// The orders, which the reads share with the file.
	var ordered struct {
		Profiles []struct {
			ID    string     `json:"id"`
			Doses []doseBody `json:"doses"`
			Decls []struct {
				Disease string `json:"disease"`
			} `json:"declarations"`
		} `json:"profiles"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &ordered); err != nil {
		t.Fatal(err)
	}
	var profileIDs, doseIDs, diseases []string
	for _, p := range ordered.Profiles {
		profileIDs = append(profileIDs, p.ID)
		if p.ID != ids[1] {
			continue
		}
		for _, d := range p.Doses {
			doseIDs = append(doseIDs, d.ID)
		}
		for _, d := range p.Decls {
			diseases = append(diseases, d.Disease)
		}
	}
	if !slices.Equal(profileIDs, ids) {
		t.Errorf("profiles %v, want %v", profileIDs, ids)
	}
	if len(doseIDs) != 4 || !slices.IsSorted(doseIDs) {
		t.Errorf("doses %v, want 4 in ID order", doseIDs)
	}
	if want := []string{"pertussis", "removed-disease", "rota"}; !slices.Equal(diseases, want) {
		t.Errorf("declarations %v, want %v", diseases, want)
	}
}

// TestDataFileAccountsForEveryColumn: each column of the tables a profile is
// stored in is in the file, or is left out for the reason given here (SAD
// §6.3). A migration that adds a column fails this test until one of the two
// lists it.
func TestDataFileAccountsForEveryColumn(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.useProducts()
	token, _ := h.account("a@example.com")
	h.seedDataFile(token)

	// The member of a profile in the file that holds the column. A foreign
	// key to the row above is held by the nesting.
	inFile := map[string]string{
		"profiles.id":                         "id",
		"profiles.nickname":                   "nickname",
		"profiles.birth_value":                "birth.value",
		"profiles.birth_precision":            "birth.precision",
		"profiles.sex":                        "sex",
		"profiles.history_status":             "historyStatus",
		"profiles.history_status_at":          "historyStatusAt",
		"profile_memberships.profile_id":      "id",
		"profile_memberships.is_self":         "is_self",
		"dose_records.id":                     "doses.id",
		"dose_records.profile_id":             "doses",
		"dose_records.product_id":             "doses.product",
		"dose_records.free_product_name":      "doses.freeProduct",
		"dose_records.date_value":             "doses.date.value",
		"dose_records.date_precision":         "doses.date.precision",
		"dose_records.place":                  "doses.place",
		"dose_records.lot":                    "doses.lot",
		"dose_records.note":                   "doses.note",
		"dose_record_diseases.dose_record_id": "doses.diseases",
		"dose_record_diseases.disease_id":     "doses.diseases",
		"dose_record_diseases.dose_number":    "doses.doseNumbers",
		"disease_declarations.profile_id":     "declarations",
		"disease_declarations.disease_id":     "declarations.disease",
		"disease_declarations.kind":           "declarations.kind",
		"disease_declarations.created_at":     "declarations.createdAt",
		"disease_declarations.until_date":     "declarations.until",
		"pregnancy_statuses.profile_id":       "pregnancy",
		"pregnancy_statuses.status":           "pregnancy.status",
		"pregnancy_statuses.due_date":         "pregnancy.dueDate",
		"pregnancy_statuses.set_at":           "pregnancy.setAt",
	}
	leftOut := map[string]string{
		"profile_memberships.account_id":     "the file names no account: whoever imports it owns its profiles",
		"profile_memberships.role":           "every membership is the owner's (F01.4)",
		"profile_memberships.notify_enabled": "a reminder setting",
		"dose_records.record_source":         "every write of the API is self, and so is an import",
		"dose_record_diseases.id":            "an internal key: the record and the disease identify the row",
		"disease_declarations.id":            "an internal key: the profile and the disease identify the row",
	}

	members := map[string]bool{}
	var walk func(path string, v any)
	walk = func(path string, v any) {
		switch v := v.(type) {
		case map[string]any:
			for k, e := range v {
				at := strings.TrimPrefix(path+"."+k, ".")
				members[at] = true
				walk(at, e)
			}
		case []any:
			for _, e := range v {
				walk(path, e)
			}
		}
	}
	walk("", decode[obj](t, h.export(token))["profiles"])

	columns := map[string]bool{}
	for _, table := range []string{"profiles", "profile_memberships", "dose_records", "dose_record_diseases", "disease_declarations", "pregnancy_statuses"} {
		names := h.rows(`SELECT column_name::text FROM information_schema.columns
			WHERE table_schema = current_schema() AND table_name = $1 ORDER BY 1`, table)
		if len(names) == 0 {
			t.Fatalf("the database has no table %s", table)
		}
		for _, name := range names {
			column := table + "." + name
			columns[column] = true
			member, held := inFile[column]
			_, left := leftOut[column]
			switch {
			case held == left:
				t.Errorf("column %s: put it in the data file and in inFile, or in leftOut with a reason, and not both", column)
			case held && !members[member]:
				t.Errorf("column %s: the file has no member %s", column, member)
			}
		}
	}
	for _, list := range []map[string]string{inFile, leftOut} {
		for column := range list {
			if !columns[column] {
				t.Errorf("%s is listed, and is no column", column)
			}
		}
	}
}

// TestDataFileIsTheCallersOwn: the file holds nothing of another account, is
// an empty list for an account with no profiles, consent or not, and needs a
// session.
func TestDataFileIsTheCallersOwn(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, _ := h.account("a@example.com")
	other, _ := h.account("b@example.com")
	bare, _ := h.signIn("c@example.com")
	mine := h.createProfile(token, child("marker-mine"))
	theirs := h.createProfile(other, child("marker-theirs"))
	theirDose := h.createDose(other, theirs.ID, with(dose("2021-01-15"), "note", "marker-their-note"))
	h.seedDeclaration(theirs.ID, "their-disease")
	h.seedPlanning(theirs.ID)

	var file struct {
		Profiles []profileBody `json:"profiles"`
	}
	rec := h.export(token)
	if err := json.Unmarshal(rec.Body.Bytes(), &file); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("export: %d %s: %v", rec.Code, rec.Body, err)
	}
	if len(file.Profiles) != 1 || file.Profiles[0].ID != mine.ID {
		t.Errorf("file lists %+v, want only %s", file.Profiles, mine.ID)
	}
	for _, s := range []string{theirs.ID, theirDose.ID, "marker-theirs", "marker-their-note", "their-disease", `"pregnancy"`} {
		if strings.Contains(rec.Body.String(), s) {
			t.Errorf("the file holds %s of another account: %s", s, rec.Body)
		}
	}
	if rec := h.export(bare); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"profiles":[]`) {
		t.Errorf("export without profiles: %d %s, want 200 and an empty list", rec.Code, rec.Body)
	}
	requireProblem(t, h.export(""), http.StatusUnauthorized)
}
