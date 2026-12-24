package httpapi_test

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/fugo101/vaxbook/apps/api/internal/consent"
	"github.com/fugo101/vaxbook/apps/api/internal/httpapi"
	"github.com/fugo101/vaxbook/apps/api/internal/platform/config"
	"github.com/fugo101/vaxbook/apps/api/internal/profiles"
	"github.com/fugo101/vaxbook/apps/api/internal/rulesource"
	"github.com/fugo101/vaxbook/apps/api/internal/store/storetest"
	"github.com/fugo101/vaxbook/engine"
)

// The tests in this file pin profiles, dose records and the bundle (issue
// #106, SAD §4, §6.1, §8; F01.4, F01.5, F03, F04).

type profileBody struct {
	ID                  string              `json:"id"`
	Nickname            string              `json:"nickname"`
	IsSelf              bool                `json:"is_self"`
	NotifyEnabled       bool                `json:"notify_enabled"`
	Birth               engine.RecalledDate `json:"birth"`
	HistoryStatus       string              `json:"historyStatus"`
	HistoryStatusAt     string              `json:"historyStatusAt"`
	AdultProfileConsent consentState        `json:"adult_profile_consent"`
}

type doseBody struct {
	ID       string   `json:"id"`
	Diseases []string `json:"diseases"`
}

// obj is a JSON object to send.
type obj = map[string]any

// child is a profile body for a certain child: born 2020-05-01, so no
// adultProfile consent (F03.5).
func child(nickname string) obj {
	return obj{"nickname": nickname, "birth": obj{"value": "2020-05-01", "precision": "day"}, "historyStatus": "notFinished"}
}

// dose is a dose body of one disease of the embedded rule set.
func dose(date string) obj {
	return obj{"diseases": []string{"pertussis"}, "date": obj{"value": date, "precision": "day"}}
}

func with(o obj, kv ...any) obj {
	out := obj{}
	for k, v := range o {
		out[k] = v
	}
	for i := 0; i < len(kv); i += 2 {
		out[kv[i].(string)] = kv[i+1]
	}
	return out
}

func (h *harness) grantStore(token string) {
	h.t.Helper()
	if rec := h.postConsent(token, map[string]string{"kind": "storeHealthData", "action": "grant", "text_version": "1"}); rec.Code != http.StatusOK {
		h.t.Fatalf("grant storeHealthData: %d %s", rec.Code, rec.Body)
	}
}

// account signs in and grants storeHealthData.
func (h *harness) account(email string) (string, me) {
	h.t.Helper()
	token, acc := h.signIn(email)
	h.grantStore(token)
	return token, acc
}

func (h *harness) send(token, method, path string, body obj) *httptest.ResponseRecorder {
	h.t.Helper()
	r := req{method: method, path: path, cookie: token}
	if body != nil {
		r.body = jsonBody(body)
	}
	return h.do(r)
}

func (h *harness) createProfile(token string, body obj) profileBody {
	h.t.Helper()
	rec := h.send(token, http.MethodPost, "/api/v1/profiles", body)
	if rec.Code != http.StatusCreated {
		h.t.Fatalf("create profile: %d %s", rec.Code, rec.Body)
	}
	return decode[profileBody](h.t, rec)
}

func (h *harness) createDose(token, profileID string, body obj) doseBody {
	h.t.Helper()
	rec := h.send(token, http.MethodPost, "/api/v1/profiles/"+profileID+"/doses", body)
	if rec.Code != http.StatusCreated {
		h.t.Fatalf("create dose: %d %s", rec.Code, rec.Body)
	}
	return decode[doseBody](h.t, rec)
}

// count is the number of rows of table that match where.
func (h *harness) count(table, where string, args ...any) int {
	h.t.Helper()
	var n int
	if err := h.db.QueryRowContext(h.t.Context(), "SELECT count(*) FROM "+table+" WHERE "+where, args...).Scan(&n); err != nil {
		h.t.Fatal(err)
	}
	return n
}

// counts is the number of rows of each profile table.
func (h *harness) counts() [6]int {
	h.t.Helper()
	return [6]int{
		h.count("profiles", "true"),
		h.count("profile_memberships", "true"),
		h.count("dose_records", "true"),
		h.count("dose_record_diseases", "true"),
		h.count("disease_declarations", "true"),
		h.count("pregnancy_statuses", "true"),
	}
}

// adultRows are the adultProfile records of a profile, oldest first.
func (h *harness) adultRows(profileID string) []string {
	h.t.Helper()
	return h.rows(`SELECT action || ' ' || text_version FROM consent_records
		WHERE kind = 'adultProfile' AND profile_id = $1 ORDER BY at, id`, profileID)
}

func newV7(t *testing.T) string {
	t.Helper()
	return uuid.Must(uuid.NewV7()).String()
}

// TestProfileRoutesCheckMembership: every profile route answers the owner,
// and answers 404 for a profile or dose record of another account and for a
// missing ID, the same answer (SAD §9); with no session the answer is 401.
func TestProfileRoutesCheckMembership(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, _ := h.account("a@example.com")
	other, _ := h.account("b@example.com")
	mine := h.createProfile(token, child("A"))
	myDose := h.createDose(token, mine.ID, dose("2021-01-15"))
	theirs := h.createProfile(other, child("B"))
	theirDose := h.createDose(other, theirs.ID, dose("2021-01-15"))
	h.seedDeclaration(theirs.ID, "pertussis")
	h.seedPlanning(theirs.ID)
	missing := newV7(t)

	type route struct {
		name, method, path string // path has {p} and {d}
		body               obj
		ok                 int
	}
	// Deletes come last, since they remove what the others read.
	routes := []route{
		{"get profile", http.MethodGet, "/api/v1/profiles/{p}", nil, http.StatusOK},
		{"update profile", http.MethodPut, "/api/v1/profiles/{p}", child("A2"), http.StatusOK},
		{"bundle", http.MethodGet, "/api/v1/profiles/{p}/bundle", nil, http.StatusOK},
		{"list doses", http.MethodGet, "/api/v1/profiles/{p}/doses", nil, http.StatusOK},
		{"create dose", http.MethodPost, "/api/v1/profiles/{p}/doses", dose("2022-01-15"), http.StatusCreated},
		{"update dose", http.MethodPut, "/api/v1/profiles/{p}/doses/{d}", dose("2021-02-15"), http.StatusOK},
		{"put pregnancy", http.MethodPut, "/api/v1/profiles/{p}/pregnancy", obj{"status": "planning"}, http.StatusCreated},
		{"put declaration", http.MethodPut, "/api/v1/profiles/{p}/declarations/pertussis", obj{"kind": "unknown"}, http.StatusCreated},
		{"delete pregnancy", http.MethodDelete, "/api/v1/profiles/{p}/pregnancy", nil, http.StatusNoContent},
		{"delete declaration", http.MethodDelete, "/api/v1/profiles/{p}/declarations/pertussis", nil, http.StatusNoContent},
		{"delete dose", http.MethodDelete, "/api/v1/profiles/{p}/doses/{d}", nil, http.StatusNoContent},
		{"delete profile", http.MethodDelete, "/api/v1/profiles/{p}", nil, http.StatusNoContent},
	}
	path := func(r route, p, d string) string {
		return strings.NewReplacer("{p}", p, "{d}", d).Replace(r.path)
	}
	for _, r := range routes {
		cases := []struct {
			name, p, d string
		}{
			{"another account's profile", theirs.ID, theirDose.ID},
			{"a missing profile", missing, myDose.ID},
		}
		if strings.Contains(r.path, "{d}") {
			cases = append(cases,
				struct{ name, p, d string }{"another account's dose under my profile", mine.ID, theirDose.ID},
				struct{ name, p, d string }{"a missing dose", mine.ID, missing})
		}
		for _, c := range cases {
			rec := h.send(token, r.method, path(r, c.p, c.d), r.body)
			if rec.Code != http.StatusNotFound {
				t.Errorf("%s, %s: status %d, want 404; body %s", r.name, c.name, rec.Code, rec.Body)
				continue
			}
			if p := requireProblem(t, rec, http.StatusNotFound); p.Detail != "not found" {
				t.Errorf("%s, %s: detail %q, want %q", r.name, c.name, p.Detail, "not found")
			}
		}
		if rec := h.send("", r.method, path(r, mine.ID, myDose.ID), r.body); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s, no session: status %d, want 401", r.name, rec.Code)
		}
		if rec := h.send(token, r.method, path(r, mine.ID, myDose.ID), r.body); rec.Code != r.ok {
			t.Errorf("%s, owner: status %d, want %d; body %s", r.name, rec.Code, r.ok, rec.Body)
		}
	}
	// The other account's data is untouched.
	if rec := h.send(other, http.MethodGet, "/api/v1/profiles/"+theirs.ID+"/doses", nil); rec.Code != http.StatusOK || len(decode[[]doseBody](t, rec)) != 1 {
		t.Errorf("the other account's doses: %d %s", rec.Code, rec.Body)
	}
	if got := decode[[]profileBody](t, h.send(token, http.MethodGet, "/api/v1/profiles", nil)); len(got) != 0 {
		t.Errorf("list after delete: %d profiles, want 0", len(got))
	}
	if got := decode[[]profileBody](t, h.send(other, http.MethodGet, "/api/v1/profiles", nil)); len(got) != 1 || got[0].ID != theirs.ID {
		t.Errorf("the other account lists %+v, want only its profile", got)
	}

	// POST /consents names a profile too (F03.5).
	rec := h.send(token, http.MethodPost, "/api/v1/consents", obj{"kind": "adultProfile", "action": "grant", "text_version": "1", "profile_id": theirs.ID})
	if p := requireProblem(t, rec, http.StatusNotFound); p.Detail != "not found" {
		t.Errorf("adultProfile consent for another account's profile: detail %q", p.Detail)
	}

	// A path ID that is not a UUID is refused before the session is read.
	rec = h.send("", http.MethodGet, "/api/v1/profiles/not-a-uuid", nil)
	if p := requireProblem(t, rec, http.StatusBadRequest); p.Detail != "invalid parameter profileId" {
		t.Errorf("malformed path ID: detail %q, want %q", p.Detail, "invalid parameter profileId")
	}

	pathWithBadDisease := "/api/v1/profiles/" + theirs.ID + "/declarations/Not-a-disease-ID"
	for _, r := range []route{
		{method: http.MethodPut, body: obj{"kind": "unknown"}},
		{method: http.MethodDelete},
	} {
		if p := requireProblem(t, h.send(other, r.method, pathWithBadDisease, r.body), http.StatusBadRequest); p.Detail != "invalid parameter diseaseId" {
			t.Errorf("%s malformed disease ID: detail %q, want invalid parameter diseaseId", r.method, p.Detail)
		}
	}
}

// TestSecondSelfProfileGets409: an account has at most one "Me" profile
// (F03.2).
func TestSecondSelfProfileGets409(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, _ := h.account("a@example.com")
	other, _ := h.account("b@example.com")
	h.createProfile(token, with(child("Me"), "is_self", true))
	before := h.counts()
	rec := h.send(token, http.MethodPost, "/api/v1/profiles", with(child("Me again"), "is_self", true))
	if p := requireProblem(t, rec, http.StatusConflict); p.Detail != "the account already has a self profile" {
		t.Errorf("detail %q", p.Detail)
	}
	if got := h.counts(); got != before {
		t.Errorf("rows %v, want %v", got, before)
	}
	h.createProfile(token, child("Not me"))
	h.createProfile(other, with(child("Me"), "is_self", true))
}

// TestConcurrentSelfProfilesCreateOne: two "Me" creates that reach the
// membership insert together leave one profile (the partial unique index).
func TestConcurrentSelfProfilesCreateOne(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, _ := h.account("a@example.com")
	lock, err := h.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lock.Rollback() }()
	if _, err := lock.ExecContext(t.Context(), "LOCK TABLE profile_memberships IN SHARE MODE"); err != nil {
		t.Fatal(err)
	}
	recs := make([]*httptest.ResponseRecorder, 2)
	var wg sync.WaitGroup
	for i := range recs {
		wg.Go(func() {
			recs[i] = h.send(token, http.MethodPost, "/api/v1/profiles", with(child("Me"), "is_self", true))
		})
	}
	storetest.WaitForLockWaiters(t, h.db, "profile_memberships", len(recs))
	if err := lock.Commit(); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	slices.SortFunc(recs, func(a, b *httptest.ResponseRecorder) int { return a.Code - b.Code })
	if recs[0].Code != http.StatusCreated {
		t.Fatalf("statuses %d and %d, want 201 and 409; bodies %s %s", recs[0].Code, recs[1].Code, recs[0].Body, recs[1].Body)
	}
	requireProblem(t, recs[1], http.StatusConflict)
	if got := h.counts(); got != [6]int{1, 1, 0, 0, 0, 0} {
		t.Errorf("rows %v, want one profile and one membership", got)
	}
}

// TestClientGeneratedIDs: a create may carry the client's UUIDv7; an ID that
// exists gets 409, whoever has it.
func TestClientGeneratedIDs(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, _ := h.account("a@example.com")
	other, _ := h.account("b@example.com")
	pid := newV7(t)
	if got := h.createProfile(token, with(child("A"), "id", pid)); got.ID != pid {
		t.Fatalf("profile id %s, want %s", got.ID, pid)
	}
	did := newV7(t)
	if got := h.createDose(token, pid, with(dose("2021-01-15"), "id", did)); got.ID != did {
		t.Fatalf("dose id %s, want %s", got.ID, did)
	}
	theirs := h.createProfile(other, child("B"))
	v4 := uuid.New().String()
	before := h.counts()
	for _, c := range []struct {
		name, token, path string
		body              obj
		status            int
		detail            string
	}{
		{"profile id of another account", other, "/api/v1/profiles", with(child("B2"), "id", pid), http.StatusConflict, "the id already exists"},
		{"profile id again", token, "/api/v1/profiles", with(child("A2"), "id", pid), http.StatusConflict, "the id already exists"},
		{"profile id not v7", token, "/api/v1/profiles", with(child("A3"), "id", v4), http.StatusBadRequest, "invalid field /id"},
		{"dose id of another account", other, "/api/v1/profiles/" + theirs.ID + "/doses", with(dose("2021-01-15"), "id", did), http.StatusConflict, "the id already exists"},
		{"dose id again", token, "/api/v1/profiles/" + pid + "/doses", with(dose("2021-01-15"), "id", did), http.StatusConflict, "the id already exists"},
		{"dose id not v7", token, "/api/v1/profiles/" + pid + "/doses", with(dose("2021-01-15"), "id", v4), http.StatusBadRequest, "invalid field /id"},
	} {
		p := requireProblem(t, h.send(c.token, http.MethodPost, c.path, c.body), c.status)
		if p.Detail != c.detail {
			t.Errorf("%s: detail %q, want %q", c.name, p.Detail, c.detail)
		}
	}
	if got := h.counts(); got != before {
		t.Errorf("rows %v, want %v", got, before)
	}
}

// TestBundleRoundTripsThroughTheEngine: the bundle is the engine input without
// today and the suspensions, and historyStatusAt is the day in
// Asia/Ho_Chi_Minh.
func TestBundleRoundTripsThroughTheEngine(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, _ := h.account("a@example.com")
	h.clock.Advance(8*time.Hour + 30*time.Minute) // 17:30 UTC is 00:30 the next day in Vietnam
	const marker = "bundle-marker"
	p := h.createProfile(token, obj{"nickname": marker, "birth": obj{"value": "2020-05-01", "precision": "day"}, "sex": "female", "historyStatus": "notFinished"})
	if p.HistoryStatusAt != "2026-11-22" {
		t.Errorf("profile historyStatusAt %q, want 2026-11-22", p.HistoryStatusAt)
	}
	for _, d := range []obj{
		{"diseases": []string{"pertussis"}, "date": obj{"value": "2020-07-01", "precision": "day"}, "doseNumbers": obj{"pertussis": 1}, "freeProduct": "Tetraxim", "place": marker, "lot": marker, "note": marker},
		{"diseases": []string{"pertussis", "measles"}, "date": obj{"value": "2021-03", "precision": "month"}},
		{"diseases": []string{"measles"}, "date": obj{"value": "2022", "precision": "year"}},
		{"diseases": []string{"hpv"}, "date": obj{"precision": "unknown"}},
	} {
		h.createDose(token, p.ID, d)
	}

	path := "/api/v1/profiles/" + p.ID
	empty := h.send(token, http.MethodGet, path+"/bundle", nil)
	if empty.Code != http.StatusOK || !strings.Contains(empty.Body.String(), `"declarations":[]`) || strings.Contains(empty.Body.String(), `"pregnancy"`) {
		t.Fatalf("bundle before any status writes: %d %s", empty.Code, empty.Body)
	}
	h.seedDeclaration(p.ID, "removed-disease")
	for _, put := range []struct {
		resource string
		body     obj
	}{
		{"pregnancy", obj{"status": "pregnant", "dueDate": "2027-01-01"}},
		{"declarations/pertussis", obj{"kind": "postponedUntil", "until": "2026-12-01"}},
		{"declarations/measles", obj{"kind": "unknown"}},
	} {
		if rec := h.send(token, http.MethodPut, path+"/"+put.resource, put.body); rec.Code != http.StatusCreated {
			t.Fatalf("put %s: %d %s", put.resource, rec.Code, rec.Body)
		}
	}

	rec := h.send(token, http.MethodGet, path+"/bundle", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("bundle: %d %s", rec.Code, rec.Body)
	}
	if got := rec.Header().Get(httpapi.RuleSetVersionHeader); got != h.ruleSet.Version {
		t.Errorf("X-RuleSet-Version = %q, want %q", got, h.ruleSet.Version)
	}
	if strings.Contains(rec.Body.String(), marker) {
		t.Errorf("bundle holds a nickname or a dose detail: %s", rec.Body)
	}
	var bundle map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &bundle); err != nil {
		t.Fatal(err)
	}
	bundle["today"] = json.RawMessage(`"2026-11-22"`)
	bundle["suspensions"] = json.RawMessage(`[]`)
	b, err := json.Marshal(bundle)
	if err != nil {
		t.Fatal(err)
	}
	in, err := engine.DecodeInput(b)
	if err != nil {
		t.Fatalf("DecodeInput: %v\n%s", err, b)
	}
	if got := in.Profile.HistoryStatusAt.String(); got != "2026-11-22" {
		t.Errorf("bundle historyStatusAt %s, want 2026-11-22", got)
	}
	if len(in.Doses) != 4 {
		t.Errorf("bundle has %d doses, want 4", len(in.Doses))
	}
	if got := in.Profile.Pregnancy; got == nil || got.Status != engine.PregnancyPregnant ||
		got.DueDate.String() != "2027-01-01" || got.SetAt.String() != "2026-11-22" {
		t.Errorf("bundle pregnancy %+v", got)
	}
	if got := in.Declarations; len(got) != 3 ||
		got[0].Disease != "measles" || got[1].Disease != "pertussis" || got[2].Disease != "removed-disease" {
		t.Errorf("bundle declarations %+v, want measles, pertussis, removed-disease", got)
	} else if got[1].Kind != engine.DeclaredPostponedUntil || got[1].Until.String() != "2026-12-01" || got[1].CreatedAt.String() != "2026-11-22" {
		t.Errorf("bundle pertussis declaration %+v", got[1])
	}
	if ps := h.ruleSet.Engine.Validate(in); len(ps) != 0 {
		t.Errorf("Validate: %+v", ps)
	}
	if _, err := h.ruleSet.Engine.Evaluate(in); err != nil {
		t.Errorf("Evaluate: %v", err)
	}
}

func TestDoseDiseasesUseByteOrder(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	// These IDs sort differently by byte and under the Postgres image's locale.
	rs, err := rulesource.Load([]byte(`{
		"version": "disease-order",
		"illustrative": true,
		"diseases": [
			{"id": "hepa", "name": "A"},
			{"id": "hep-b", "name": "Hyphenated B"},
			{"id": "hepb", "name": "B"}
		],
		"series": []
	}`), config.EnvDev)
	if err != nil {
		t.Fatal(err)
	}
	h.ruleSet = rs
	token, _ := h.account("a@example.com")
	p := h.createProfile(token, child("A"))
	path := "/api/v1/profiles/" + p.ID

	want := []string{"hep-b", "hepa", "hepb"}
	checkOrder := func(route string, got []string) {
		t.Helper()
		if !slices.Equal(got, want) {
			t.Errorf("%s diseases = %v, want %v", route, got, want)
		}
	}
	created := h.createDose(token, p.ID, with(dose("2021-01-15"), "diseases", []string{"hepb", "hepa", "hep-b"}))
	checkOrder("POST /doses", created.Diseases)

	rec := h.send(token, http.MethodGet, path+"/doses", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list doses: %d %s", rec.Code, rec.Body)
	}
	listed := decode[[]doseBody](t, rec)
	if len(listed) != 1 {
		t.Fatalf("list has %d doses, want 1", len(listed))
	}
	checkOrder("GET /doses", listed[0].Diseases)

	rec = h.send(token, http.MethodGet, path+"/bundle", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("bundle: %d %s", rec.Code, rec.Body)
	}
	bundle := decode[profiles.Bundle](t, rec)
	if len(bundle.Doses) != 1 {
		t.Fatalf("bundle has %d doses, want 1", len(bundle.Doses))
	}
	checkOrder("GET /bundle", bundle.Doses[0].Diseases)
	checkOrder("engine input", bundle.Input(h.profiles.Today(), nil).Doses[0].Diseases)

	rec = h.send(token, http.MethodPut, path+"/doses/"+created.ID, with(dose("2021-01-15"), "diseases", []string{"hepa", "hep-b", "hepb"}))
	if rec.Code != http.StatusOK {
		t.Fatalf("update dose: %d %s", rec.Code, rec.Body)
	}
	checkOrder("PUT /doses/{doseId}", decode[doseBody](t, rec).Diseases)
}

// useProducts makes the current rule set one with products, so that a
// product and a free product name together give MUTUALLY_EXCLUSIVE.
func (h *harness) useProducts() {
	h.t.Helper()
	h.useRuleSet("illustrative-products")
}

// TestWritesAreCheckedByEngineValidate: a write is refused for the first
// Validate problem under the part it sets, with the code and the pointer into
// the body in detail, and stores nothing; a problem of stored data elsewhere
// does not block it.
func TestWritesAreCheckedByEngineValidate(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.useProducts()
	token, _ := h.account("a@example.com")
	// Today is 2026-11-21 in Vietnam.
	p := h.createProfile(token, child("A"))
	path := "/api/v1/profiles/" + p.ID
	dosePath := path + "/doses"
	pregnancyPath := path + "/pregnancy"
	declarationPath := path + "/declarations/pertussis"
	h.seedDeclaration(p.ID, "aaa-removed-disease")
	day := func(v string) obj { return obj{"value": v, "precision": "day"} }
	before := h.counts()
	for _, c := range []struct {
		name, method, path string
		body               obj
		detail             string
	}{
		{"birth in the future", http.MethodPost, "/api/v1/profiles", with(child("B"), "birth", day("2026-11-22")), "DATE_IN_FUTURE at /birth/value"},
		{"duplicate disease", http.MethodPost, dosePath, obj{"diseases": []string{"pertussis", "pertussis"}, "date": day("2021-01-15")}, "DUPLICATE_VALUE at /diseases/1"},
		{"unknown disease", http.MethodPost, dosePath, obj{"diseases": []string{"measles"}, "date": day("2021-01-15")}, "UNKNOWN_DISEASE at /diseases/0"},
		{"product and free product", http.MethodPost, dosePath, obj{"diseases": []string{"pertussis"}, "product": "hexaxim", "freeProduct": "x", "date": day("2021-01-15")}, "MUTUALLY_EXCLUSIVE at /freeProduct"},
		{"unknown product", http.MethodPost, dosePath, obj{"diseases": []string{"pertussis"}, "product": "nope", "date": day("2021-01-15")}, "UNKNOWN_PRODUCT at /product"},
		{"day date of tomorrow", http.MethodPost, dosePath, obj{"diseases": []string{"pertussis"}, "date": day("2026-11-22")}, "DATE_IN_FUTURE at /date/value"},
		{"date before birth", http.MethodPost, dosePath, obj{"diseases": []string{"pertussis"}, "date": day("2020-04-30")}, "DATE_BEFORE_BIRTH at /date/value"},
		{"unparseable date", http.MethodPost, dosePath, obj{"diseases": []string{"pertussis"}, "date": day("2021-02-30")}, "INVALID_DATE at /date/value"},
		{"dose number key not a disease of the record", http.MethodPost, dosePath, obj{"diseases": []string{"pertussis"}, "date": day("2021-01-15"), "doseNumbers": obj{"secret/key~x": 1}}, "UNKNOWN_REFERENCE at /doseNumbers"},
		{"pregnant without due date", http.MethodPut, pregnancyPath, obj{"status": "pregnant"}, "REQUIRED at /dueDate"},
		{"pregnant due today", http.MethodPut, pregnancyPath, obj{"status": "pregnant", "dueDate": "2026-11-21"}, "OUT_OF_RANGE at /dueDate"},
		{"pregnant due after window", http.MethodPut, pregnancyPath, obj{"status": "pregnant", "dueDate": "2027-09-22"}, "OUT_OF_RANGE at /dueDate"},
		{"planning with due date", http.MethodPut, pregnancyPath, obj{"status": "planning", "dueDate": "2027-01-01"}, "UNEXPECTED_VALUE at /dueDate"},
		{"postponed without until", http.MethodPut, declarationPath, obj{"kind": "postponedUntil"}, "REQUIRED at /until"},
		{"postponed until today", http.MethodPut, declarationPath, obj{"kind": "postponedUntil", "until": "2026-11-21"}, "OUT_OF_RANGE at /until"},
		{"unknown with until", http.MethodPut, declarationPath, obj{"kind": "unknown", "until": "2026-12-01"}, "UNEXPECTED_VALUE at /until"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := requireProblem(t, h.send(token, c.method, c.path, c.body), http.StatusBadRequest)
			if got.Detail != c.detail {
				t.Errorf("detail %q, want %q", got.Detail, c.detail)
			}
			if strings.Contains(got.Detail, "secret") {
				t.Errorf("detail quotes the caller's key: %q", got.Detail)
			}
			if rows := h.counts(); rows != before {
				t.Errorf("rows %v, want %v", rows, before)
			}
		})
	}
	h.createDose(token, p.ID, obj{"diseases": []string{"pertussis"}, "date": obj{"value": "2026-11", "precision": "month"}})

	// A stored pregnancy outside the engine input range and dose references
	// to a product and a disease absent from the snapshot.
	stale, unknownDisease := newV7(t), newV7(t)
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO pregnancy_statuses (profile_id, status, due_date, set_at) VALUES ($1, 'pregnant', '1899-12-31', $2)`, []any{p.ID, h.clock.Now()}},
		{`INSERT INTO dose_records (id, profile_id, product_id, date_value, date_precision, record_source) VALUES ($1, $2, 'gone', '2021-01-15', 'day', 'self')`, []any{stale, p.ID}},
		{`INSERT INTO dose_record_diseases (id, dose_record_id, disease_id) VALUES ($1, $2, 'pertussis')`, []any{newV7(t), stale}},
		{`INSERT INTO dose_records (id, profile_id, date_value, date_precision, record_source) VALUES ($1, $2, '2021-02-15', 'day', 'self')`, []any{unknownDisease, p.ID}},
		{`INSERT INTO dose_record_diseases (id, dose_record_id, disease_id) VALUES ($1, $2, 'polio')`, []any{newV7(t), unknownDisease}},
	} {
		if _, err := h.db.ExecContext(t.Context(), q.sql, q.args...); err != nil {
			t.Fatal(err)
		}
	}
	if rec := h.send(token, http.MethodPut, "/api/v1/profiles/"+p.ID, child("A renamed")); rec.Code != http.StatusOK {
		t.Errorf("nickname update with stale doses and an out-of-range pregnancy date: %d %s", rec.Code, rec.Body)
	}
	h.createDose(token, p.ID, obj{"diseases": []string{"rota"}, "product": "rotarix", "date": day("2021-03-15")})
	got := requireProblem(t, h.send(token, http.MethodPut, dosePath+"/"+stale, obj{"diseases": []string{"pertussis"}, "product": "gone", "date": day("2021-01-16")}), http.StatusBadRequest)
	if got.Detail != "UNKNOWN_PRODUCT at /product" {
		t.Errorf("update of a stale dose that keeps its product: detail %q", got.Detail)
	}
}

// TestHistoryStatusAtIsWrittenByTheServer: a client cannot send
// historyStatusAt; a status change takes the clock's instant, and an update
// that keeps the status keeps it.
func TestHistoryStatusAtIsWrittenByTheServer(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, _ := h.account("a@example.com")
	requireProblem(t, h.send(token, http.MethodPost, "/api/v1/profiles", with(child("A"), "historyStatusAt", "2020-01-01")), http.StatusBadRequest)
	if got := h.counts(); got != [6]int{} {
		t.Fatalf("rows %v after a refused create", got)
	}
	statusAt := func(id string) string {
		t.Helper()
		return h.rows(`SELECT to_char(history_status_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US') FROM profiles WHERE id = $1`, id)[0]
	}
	instant := func() string { return h.clock.Now().UTC().Format("2006-01-02T15:04:05.000000") }
	created := instant()
	p := h.createProfile(token, child("A"))
	if got := statusAt(p.ID); got != created {
		t.Errorf("after create: %s, want %s", got, created)
	}
	h.clock.Advance(time.Hour)
	if rec := h.send(token, http.MethodPut, "/api/v1/profiles/"+p.ID, child("A renamed")); rec.Code != http.StatusOK {
		t.Fatalf("update: %d %s", rec.Code, rec.Body)
	}
	if got := statusAt(p.ID); got != created {
		t.Errorf("after an update that keeps the status: %s, want %s", got, created)
	}
	requireProblem(t, h.send(token, http.MethodPut, "/api/v1/profiles/"+p.ID, with(child("A"), "historyStatusAt", "2020-01-01")), http.StatusBadRequest)
	h.clock.Advance(time.Hour)
	changed := instant()
	if rec := h.send(token, http.MethodPut, "/api/v1/profiles/"+p.ID, with(child("A"), "historyStatus", "finished")); rec.Code != http.StatusOK {
		t.Fatalf("status change: %d %s", rec.Code, rec.Body)
	}
	if got := statusAt(p.ID); got != changed {
		t.Errorf("after a status change: %s, want %s", got, changed)
	}
}

// TestWritesNeedStoreHealthDataConsent: every profile resource write needs the
// storeHealthData grant (F02.3); reads do not.
func TestWritesNeedStoreHealthDataConsent(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, acc := h.signIn("a@example.com")
	// Rows the API cannot leave without the grant: a withdrawal deletes them.
	pid, did := newV7(t), newV7(t)
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO profiles (id, nickname, birth_value, birth_precision, history_status, history_status_at) VALUES ($1, 'A', '2020-05-01', 'day', 'notFinished', $2)`, []any{pid, h.clock.Now()}},
		{`INSERT INTO profile_memberships (account_id, profile_id, role, is_self, notify_enabled) VALUES ($1, $2, 'owner', false, true)`, []any{acc.ID, pid}},
		{`INSERT INTO dose_records (id, profile_id, date_value, date_precision, record_source) VALUES ($1, $2, '2021-01-15', 'day', 'self')`, []any{did, pid}},
		{`INSERT INTO dose_record_diseases (id, dose_record_id, disease_id) VALUES ($1, $2, 'pertussis')`, []any{newV7(t), did}},
	} {
		if _, err := h.db.ExecContext(t.Context(), q.sql, q.args...); err != nil {
			t.Fatal(err)
		}
	}
	h.seedDeclaration(pid, "pertussis")
	h.seedPlanning(pid)
	writes := []struct {
		name, method, path string
		body               obj
		ok                 int
	}{
		{"create profile", http.MethodPost, "/api/v1/profiles", child("B"), http.StatusCreated},
		{"update profile", http.MethodPut, "/api/v1/profiles/" + pid, child("A2"), http.StatusOK},
		{"create dose", http.MethodPost, "/api/v1/profiles/" + pid + "/doses", dose("2022-01-15"), http.StatusCreated},
		{"update dose", http.MethodPut, "/api/v1/profiles/" + pid + "/doses/" + did, dose("2021-02-15"), http.StatusOK},
		{"put pregnancy", http.MethodPut, "/api/v1/profiles/" + pid + "/pregnancy", obj{"status": "pregnant", "dueDate": "2027-01-01"}, http.StatusOK},
		{"put declaration", http.MethodPut, "/api/v1/profiles/" + pid + "/declarations/pertussis", obj{"kind": "declined"}, http.StatusOK},
		{"delete pregnancy", http.MethodDelete, "/api/v1/profiles/" + pid + "/pregnancy", nil, http.StatusNoContent},
		{"delete declaration", http.MethodDelete, "/api/v1/profiles/" + pid + "/declarations/pertussis", nil, http.StatusNoContent},
		{"delete dose", http.MethodDelete, "/api/v1/profiles/" + pid + "/doses/" + did, nil, http.StatusNoContent},
		{"delete profile", http.MethodDelete, "/api/v1/profiles/" + pid, nil, http.StatusNoContent},
	}
	before := h.counts()
	for _, w := range writes {
		p := requireProblem(t, h.send(token, w.method, w.path, w.body), http.StatusForbidden)
		if p.Detail != "the storeHealthData consent is not granted" {
			t.Errorf("%s: detail %q", w.name, p.Detail)
		}
	}
	if got := h.counts(); got != before {
		t.Errorf("rows %v, want %v", got, before)
	}
	for _, path := range []string{"/api/v1/profiles", "/api/v1/profiles/" + pid, "/api/v1/profiles/" + pid + "/bundle", "/api/v1/profiles/" + pid + "/doses"} {
		if rec := h.send(token, http.MethodGet, path, nil); rec.Code != http.StatusOK {
			t.Errorf("GET %s without the grant: %d, want 200", path, rec.Code)
		}
	}
	h.grantStore(token)
	for _, w := range writes {
		if rec := h.send(token, w.method, w.path, w.body); rec.Code != w.ok {
			t.Errorf("%s after the grant: %d, want %d; body %s", w.name, rec.Code, w.ok, rec.Body)
		}
	}
}

// waitForLockWait waits until another session of the test database waits for
// a lock of any kind. storetest.WaitForLockWaiters counts only waits on a
// relation, and a wait for a row lock is a wait on a transaction ID.
func (h *harness) waitForLockWait() {
	h.t.Helper()
	h.waitForLockWaits(1)
}

func (h *harness) waitForLockWaits(want int) {
	h.t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		var n int
		if err := h.db.QueryRowContext(h.t.Context(), `SELECT count(*) FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock' AND pid <> pg_backend_pid()`).Scan(&n); err != nil {
			h.t.Fatal(err)
		}
		if n >= want {
			return
		}
		if time.Now().After(deadline) {
			h.t.Fatalf("%d sessions wait for a lock, want at least %d", n, want)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// TestWriteWaitsForAWithdrawInProgress: a write holds the account row in share
// mode before it reads the consent, so a withdrawal in progress, which holds
// the row for update, is waited for and then seen.
func TestWriteWaitsForAWithdrawInProgress(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, acc := h.account("a@example.com")
	p := h.createProfile(token, child("A"))
	path := "/api/v1/profiles/" + p.ID
	h.seedDeclaration(p.ID, "pertussis")
	h.seedPlanning(p.ID)
	before := h.counts()
	tx, err := h.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(t.Context(), `SELECT id FROM accounts WHERE id = $1 FOR UPDATE`, acc.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(t.Context(), `INSERT INTO consent_records (id, account_id, kind, text_version, action, at)
		VALUES ($1, $2, 'storeHealthData', '1', 'withdraw', $3)`, newV7(t), acc.ID, h.clock.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	writes := []struct {
		method, path string
		body         obj
	}{
		{http.MethodPost, "/api/v1/profiles", child("B")},
		{http.MethodPut, path + "/pregnancy", obj{"status": "planning"}},
		{http.MethodDelete, path + "/pregnancy", nil},
		{http.MethodPut, path + "/declarations/pertussis", obj{"kind": "unknown"}},
		{http.MethodDelete, path + "/declarations/pertussis", nil},
	}
	recs := make([]*httptest.ResponseRecorder, len(writes))
	var wg sync.WaitGroup
	for i, w := range writes {
		wg.Go(func() { recs[i] = h.send(token, w.method, w.path, w.body) })
	}
	h.waitForLockWaits(len(writes))
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	for _, rec := range recs {
		requireProblem(t, rec, http.StatusForbidden)
	}
	if got := h.counts(); got != before {
		t.Errorf("rows %v, want %v", got, before)
	}
}

// TestAdultProfileNeedsItsConsent: a profile that is not "Me" and may be 18 or
// older, at the earliest possible birth date or with none, needs the
// adultProfile consent, recorded with it (F03.5).
func TestAdultProfileNeedsItsConsent(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, _ := h.account("a@example.com")
	// Today is 2026-11-21.
	birth := func(v, precision string) obj {
		b := obj{"precision": precision}
		if v != "" {
			b["value"] = v
		}
		return with(child("X"), "birth", b)
	}
	for _, c := range []struct {
		name string
		body obj
	}{
		{"an adult", birth("1990-01-01", "day")},
		{"18 today", birth("2008-11-21", "day")},
		{"a year of birth that may be 18", birth("2008", "year")},
		{"no birth date", birth("", "none")},
	} {
		before := h.counts()
		for _, bad := range []struct {
			version any
			detail  string
		}{{nil, "missing field /text_version"}, {"2", "text_version is not the current version"}} {
			body := c.body
			if bad.version != nil {
				body = with(body, "text_version", bad.version)
			}
			if p := requireProblem(t, h.send(token, http.MethodPost, "/api/v1/profiles", body), http.StatusBadRequest); p.Detail != bad.detail {
				t.Errorf("%s: detail %q, want %q", c.name, p.Detail, bad.detail)
			}
		}
		if got := h.counts(); got != before {
			t.Errorf("%s: rows %v after a refused create, want %v", c.name, got, before)
		}
		p := h.createProfile(token, with(c.body, "text_version", "1"))
		if !p.AdultProfileConsent.Granted || p.AdultProfileConsent.TextVersion != "1" || p.AdultProfileConsent.At != h.at() {
			t.Errorf("%s: adult_profile_consent %+v", c.name, p.AdultProfileConsent)
		}
		if got := h.adultRows(p.ID); !slices.Equal(got, []string{"grant 1"}) {
			t.Errorf("%s: adultProfile rows %q, want one grant", c.name, got)
		}
	}
	for _, c := range []struct {
		name string
		body obj
	}{
		{"Me, an adult", with(birth("1990-01-01", "day"), "is_self", true)},
		{"17 until tomorrow", birth("2008-11-22", "day")},
		{"a year of birth that is a child", birth("2009", "year")},
	} {
		p := h.createProfile(token, c.body)
		if p.AdultProfileConsent.Granted || p.AdultProfileConsent.CurrentTextVersion != "1" {
			t.Errorf("%s: adult_profile_consent %+v", c.name, p.AdultProfileConsent)
		}
		if got := h.adultRows(p.ID); len(got) != 0 {
			t.Errorf("%s: adultProfile rows %q, want none", c.name, got)
		}
	}

	// An update that moves the birth date into the range needs it once.
	p := h.createProfile(token, child("C"))
	path := "/api/v1/profiles/" + p.ID
	if d := requireProblem(t, h.send(token, http.MethodPut, path, birth("2000", "year")), http.StatusBadRequest).Detail; d != "missing field /text_version" {
		t.Errorf("update into the adult range: detail %q", d)
	}
	if rec := h.send(token, http.MethodPut, path, with(birth("2000", "year"), "text_version", "1")); rec.Code != http.StatusOK {
		t.Fatalf("update with the consent: %d %s", rec.Code, rec.Body)
	}
	if rec := h.send(token, http.MethodPut, path, birth("1999", "year")); rec.Code != http.StatusOK {
		t.Errorf("update of a profile with the grant: %d %s", rec.Code, rec.Body)
	}
	if got := h.adultRows(p.ID); !slices.Equal(got, []string{"grant 1"}) {
		t.Errorf("adultProfile rows %q, want one grant", got)
	}
}

// TestDeletingAProfileCascades: a profile delete removes the profile and its
// dependent rows (spec F01.4) and withdraws its adultProfile grant in the
// same transaction (SAD §7.4).
func TestDeletingAProfileCascades(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, _ := h.account("a@example.com")
	gone := h.createProfile(token, child("A"))
	kept := h.createProfile(token, child("B"))
	for _, p := range []profileBody{gone, kept} {
		h.createDose(token, p.ID, obj{"diseases": []string{"pertussis", "measles"}, "date": obj{"value": "2021-01-15", "precision": "day"}, "doseNumbers": obj{"pertussis": 1}})
		h.createDose(token, p.ID, dose("2021-03-15"))
		h.seedDeclaration(p.ID, "pertussis")
		h.seedPlanning(p.ID)
	}
	if rec := h.send(token, http.MethodDelete, "/api/v1/profiles/"+gone.ID, nil); rec.Code != http.StatusNoContent {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body)
	}
	if got := h.counts(); got != [6]int{1, 1, 2, 3, 1, 1} {
		t.Errorf("rows %v, want only the other profile's [1 1 2 3 1 1]", got)
	}
	if n := h.count("dose_records", "profile_id = $1", kept.ID); n != 2 {
		t.Errorf("the other profile has %d doses, want 2", n)
	}
	for _, table := range []string{"disease_declarations", "pregnancy_statuses"} {
		if n := h.count(table, "profile_id = $1", kept.ID); n != 1 {
			t.Errorf("%s: the other profile has %d rows, want 1", table, n)
		}
	}

	adult := newV7(t)
	h.createProfile(token, obj{"id": adult, "nickname": "D", "birth": obj{"value": "1990-01-01", "precision": "day"}, "historyStatus": "finished", "text_version": "1"})
	if rec := h.send(token, http.MethodDelete, "/api/v1/profiles/"+adult, nil); rec.Code != http.StatusNoContent {
		t.Fatalf("delete adult: %d %s", rec.Code, rec.Body)
	}
	if got := h.adultRows(adult); !slices.Equal(got, []string{"grant 1", "withdraw 1"}) {
		t.Errorf("adultProfile rows %q, want a grant then a withdrawal", got)
	}
	rec := h.send(token, http.MethodPost, "/api/v1/profiles", obj{"id": adult, "nickname": "D", "birth": obj{"value": "1990-01-01", "precision": "day"}, "historyStatus": "finished"})
	if p := requireProblem(t, rec, http.StatusBadRequest); p.Detail != "missing field /text_version" {
		t.Errorf("create reusing the ID: detail %q", p.Detail)
	}
}

// TestDeleteWaitsForAProfileWriteInProgress: a profile delete holds the profile
// before it reads the adultProfile grant, so the grant of an update in
// progress, which holds the profile for update, is withdrawn too and not left
// in force for a profile created later with the same ID (SAD §7.4).
func TestDeleteWaitsForAProfileWriteInProgress(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, acc := h.account("a@example.com")
	p := h.createProfile(token, child("C"))
	tx, err := h.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(t.Context(), `SELECT id FROM profiles WHERE id = $1 FOR UPDATE`, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(t.Context(), `INSERT INTO consent_records (id, account_id, profile_id, kind, text_version, action, at)
		VALUES ($1, $2, $3, 'adultProfile', '1', 'grant', $4)`, newV7(t), acc.ID, p.ID, h.clock.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(t.Context(), `INSERT INTO pregnancy_statuses (profile_id, status, set_at)
		VALUES ($1, 'planning', $2)`, p.ID, h.clock.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(t.Context(), `INSERT INTO disease_declarations (id, profile_id, disease_id, kind, created_at)
		VALUES ($1, $2, 'pertussis', 'unknown', $3)`, newV7(t), p.ID, h.clock.Now()); err != nil {
		t.Fatal(err)
	}
	var rec *httptest.ResponseRecorder
	var wg sync.WaitGroup
	wg.Go(func() { rec = h.send(token, http.MethodDelete, "/api/v1/profiles/"+p.ID, nil) })
	h.waitForLockWait()
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body)
	}
	if got := h.adultRows(p.ID); !slices.Equal(got, []string{"grant 1", "withdraw 1"}) {
		t.Errorf("adultProfile rows %q, want the grant and its withdrawal", got)
	}
	if got := h.counts(); got != [6]int{} {
		t.Errorf("rows %v, want none after the waiting delete", got)
	}
}

// TestReadsAreConsistent: each profile read (GET /profiles, the profile, its
// bundle, its dose records, the data file) sees one state of the database, so a
// write that commits while it runs is not seen in part (issue #112): a profile
// deleted under it is no 500, and a bundle never pairs a profile with a dose
// written after a profile update, nor a dose record with diseases it lost. The
// data file reads another profile first, so its snapshot spans them. The read is
// held at a table lock the test takes, the write commits in the test's
// transaction, and the read must answer as it did before the write. A read
// after the commit sees the write: a deleted profile gets 404.
func TestReadsAreConsistent(t *testing.T) {
	t.Parallel()
	exec := func(t *testing.T, tx *sql.Tx, query string, args ...any) {
		t.Helper()
		if _, err := tx.ExecContext(t.Context(), query, args...); err != nil {
			t.Fatal(err)
		}
	}
	deleteProfile := func(t *testing.T, tx *sql.Tx, p, _ string) {
		exec(t, tx, `DELETE FROM profiles WHERE id = $1`, p)
	}
	deleteDose := func(t *testing.T, tx *sql.Tx, _, d string) {
		exec(t, tx, `DELETE FROM dose_records WHERE id = $1`, d)
	}
	deleteDeclaration := func(t *testing.T, tx *sql.Tx, p, _ string) {
		exec(t, tx, `DELETE FROM disease_declarations WHERE profile_id = $1`, p)
	}
	updatePregnancy := func(t *testing.T, tx *sql.Tx, p, _ string) {
		exec(t, tx, `UPDATE pregnancy_statuses SET status = 'pregnant', due_date = '2027-01-01' WHERE profile_id = $1`, p)
	}
	// A birth date moved back, then a dose before the old one: a pair the
	// stored data never held with the old birth date.
	updateThenAddDose := func(t *testing.T, tx *sql.Tx, p, _ string) {
		exec(t, tx, `UPDATE profiles SET birth_value = '2019-01-01' WHERE id = $1`, p)
		id := newV7(t)
		exec(t, tx, `INSERT INTO dose_records (id, profile_id, date_value, date_precision, record_source) VALUES ($1, $2, '2019-06-01', 'day', 'self')`, id, p)
		exec(t, tx, `INSERT INTO dose_record_diseases (id, dose_record_id, disease_id) VALUES ($1, $2, 'pertussis')`, newV7(t), id)
	}
	for _, c := range []struct {
		name  string
		path  string // {p} is the profile ID
		held  string // the table the read waits for
		write func(t *testing.T, tx *sql.Tx, p, d string)
		after int // the status of a read after the write
	}{
		{"profile, deleted", "/api/v1/profiles/{p}", "profiles", deleteProfile, http.StatusNotFound},
		{"list, profile deleted", "/api/v1/profiles", "profiles", deleteProfile, http.StatusOK},
		{"bundle, profile deleted", "/api/v1/profiles/{p}/bundle", "profiles", deleteProfile, http.StatusNotFound},
		{"bundle, profile updated then a dose added", "/api/v1/profiles/{p}/bundle", "dose_records", updateThenAddDose, http.StatusOK},
		{"bundle, dose deleted", "/api/v1/profiles/{p}/bundle", "dose_record_diseases", deleteDose, http.StatusOK},
		{"bundle, declaration deleted", "/api/v1/profiles/{p}/bundle", "disease_declarations", deleteDeclaration, http.StatusOK},
		{"bundle, pregnancy updated", "/api/v1/profiles/{p}/bundle", "pregnancy_statuses", updatePregnancy, http.StatusOK},
		{"doses, profile deleted", "/api/v1/profiles/{p}/doses", "dose_records", deleteProfile, http.StatusNotFound},
		{"doses, dose deleted", "/api/v1/profiles/{p}/doses", "dose_record_diseases", deleteDose, http.StatusOK},
		{"export, profile deleted", "/api/v1/export", "profiles", deleteProfile, http.StatusOK},
		{"export, profile updated then a dose added", "/api/v1/export", "dose_records", updateThenAddDose, http.StatusOK},
		{"export, dose deleted", "/api/v1/export", "dose_record_diseases", deleteDose, http.StatusOK},
		{"export, declaration deleted", "/api/v1/export", "disease_declarations", deleteDeclaration, http.StatusOK},
		{"export, pregnancy updated", "/api/v1/export", "pregnancy_statuses", updatePregnancy, http.StatusOK},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t)
			token, _ := h.account("a@example.com")
			h.createProfile(token, child("B")) // before p in ID order
			p := h.createProfile(token, child("A"))
			d := h.createDose(token, p.ID, dose("2021-01-15"))
			h.seedDeclaration(p.ID, "pertussis")
			h.seedPlanning(p.ID)
			path := strings.ReplaceAll(c.path, "{p}", p.ID)
			before := h.send(token, http.MethodGet, path, nil)
			if before.Code != http.StatusOK {
				t.Fatalf("read before: %d %s", before.Code, before.Body)
			}

			tx, err := h.db.BeginTx(t.Context(), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback() }()
			exec(t, tx, "LOCK TABLE "+c.held+" IN ACCESS EXCLUSIVE MODE")
			var during *httptest.ResponseRecorder
			var wg sync.WaitGroup
			wg.Go(func() { during = h.send(token, http.MethodGet, path, nil) })
			storetest.WaitForLockWaiters(t, h.db, c.held, 1)
			c.write(t, tx, p.ID, d.ID)
			if err := tx.Commit(); err != nil {
				t.Fatal(err)
			}
			wg.Wait()
			if during.Code != http.StatusOK || during.Body.String() != before.Body.String() {
				t.Errorf("read during the write: %d %s\nwant 200 %s", during.Code, during.Body, before.Body)
			}
			after := h.send(token, http.MethodGet, path, nil)
			if after.Code != c.after || after.Body.String() == before.Body.String() {
				t.Errorf("read after the write: %d %s, want %d and the write", after.Code, after.Body, c.after)
			}
		})
	}
}

// TestWithdrawingConsentDeletesProfiles: withdrawing storeHealthData deletes
// every profile of the account, and withdrawing a profile's adultProfile
// deletes that profile, each in the withdrawal's transaction (F01.5).
func TestWithdrawingConsentDeletesProfiles(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, _ := h.account("a@example.com")
	other, _ := h.account("b@example.com")
	theirs := h.createProfile(other, child("B"))
	adultBody := obj{"nickname": "D", "birth": obj{"value": "1990-01-01", "precision": "day"}, "historyStatus": "finished", "text_version": "1"}
	kid := h.createProfile(token, child("K"))
	h.createDose(token, kid.ID, dose("2021-01-15"))
	adult := h.createProfile(token, adultBody)
	h.createDose(token, adult.ID, dose("2021-01-15"))
	for _, p := range []profileBody{kid, adult, theirs} {
		h.seedDeclaration(p.ID, "pertussis")
		h.seedPlanning(p.ID)
	}

	withdrawAdult := func(id string) *httptest.ResponseRecorder {
		return h.send(token, http.MethodPost, "/api/v1/consents", obj{"kind": "adultProfile", "action": "withdraw", "profile_id": id})
	}
	rec := withdrawAdult(adult.ID)
	if rec.Code != http.StatusOK {
		t.Fatalf("withdraw adultProfile: %d %s", rec.Code, rec.Body)
	}
	if got := decode[consentState](t, rec); got.Granted || got.Kind != "adultProfile" {
		t.Errorf("answer %+v", got)
	}
	if got := h.counts(); got != [6]int{2, 2, 1, 1, 2, 2} {
		t.Errorf("rows %v, want the kid's and the other account's [2 2 1 1 2 2]", got)
	}
	if n := h.count("profiles", "id = $1", adult.ID); n != 0 {
		t.Error("the adult profile is still stored")
	}
	if got := h.adultRows(adult.ID); !slices.Equal(got, []string{"grant 1", "withdraw 1"}) {
		t.Errorf("adultProfile rows %q", got)
	}
	// The kid has no grant: a withdrawal writes nothing and deletes nothing.
	if rec := withdrawAdult(kid.ID); rec.Code != http.StatusOK {
		t.Errorf("withdraw adultProfile of the kid: %d %s", rec.Code, rec.Body)
	}
	if n := h.count("profiles", "id = $1", kid.ID); n != 1 {
		t.Error("the kid's profile is gone")
	}

	adult2 := h.createProfile(token, adultBody)
	rec = h.postConsent(token, map[string]string{"kind": "storeHealthData", "action": "withdraw"})
	if rec.Code != http.StatusOK {
		t.Fatalf("withdraw storeHealthData: %d %s", rec.Code, rec.Body)
	}
	if got := h.counts(); got != [6]int{1, 1, 0, 0, 1, 1} {
		t.Errorf("rows %v, want only the other account's [1 1 0 0 1 1]", got)
	}
	if got := decode[[]profileBody](t, h.send(other, http.MethodGet, "/api/v1/profiles", nil)); len(got) != 1 || got[0].ID != theirs.ID {
		t.Errorf("the other account lists %+v", got)
	}
	if got := h.adultRows(adult2.ID); !slices.Equal(got, []string{"grant 1", "withdraw 1"}) {
		t.Errorf("adultProfile rows of the second adult %q", got)
	}
}

// TestAdultProfileConsentRequest: POST /consents takes profile_id for
// adultProfile only.
func TestAdultProfileConsentRequest(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, _ := h.account("a@example.com")
	p := h.createProfile(token, child("K"))
	for _, c := range []struct {
		name   string
		body   obj
		detail string
	}{
		{"adultProfile without profile_id", obj{"kind": "adultProfile", "action": "grant", "text_version": "1"}, "missing field /profile_id"},
		{"grant without text_version", obj{"kind": "adultProfile", "action": "grant", "profile_id": p.ID}, "missing field /text_version"},
		{"grant of an old text", obj{"kind": "adultProfile", "action": "grant", "text_version": "0", "profile_id": p.ID}, "text_version is not the current version"},
		{"profile_id with another kind", obj{"kind": "emailReminders", "action": "grant", "text_version": "1", "profile_id": p.ID}, "profile_id is only for adultProfile"},
	} {
		if got := requireProblem(t, h.send(token, http.MethodPost, "/api/v1/consents", c.body), http.StatusBadRequest); got.Detail != c.detail {
			t.Errorf("%s: detail %q, want %q", c.name, got.Detail, c.detail)
		}
	}
	grant := obj{"kind": "adultProfile", "action": "grant", "text_version": "1", "profile_id": p.ID}
	at := h.at()
	for range 2 {
		rec := h.send(token, http.MethodPost, "/api/v1/consents", grant)
		if got := decode[consentState](t, rec); rec.Code != http.StatusOK || !got.Granted || got.At != at {
			t.Errorf("grant: %d %+v", rec.Code, got)
		}
		h.clock.Advance(time.Minute)
	}
	if got := h.adultRows(p.ID); !slices.Equal(got, []string{"grant 1"}) {
		t.Errorf("rows %q, want one grant after repeating the same consent", got)
	}
	if got := decode[profileBody](t, h.send(token, http.MethodGet, "/api/v1/profiles/"+p.ID, nil)).AdultProfileConsent; !got.Granted {
		t.Errorf("profile adult_profile_consent %+v", got)
	}
	if got := h.meState(token).Consents; len(got) != 2 {
		t.Errorf("/me lists %d kinds, want the 2 account-level ones", len(got))
	}
}

// TestConsentStampsMoveForwardWhenTheClockStepsBack: a record is stamped
// after the one it follows even when the wall clock has stepped back, so the
// latest record is the last one written (issue #105 follow-up).
func TestConsentStampsMoveForwardWhenTheClockStepsBack(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, _ := h.signIn("a@example.com")
	granted := h.at()
	h.grantStore(token)
	h.clock.Advance(-time.Minute)
	rec := h.postConsent(token, map[string]string{"kind": "storeHealthData", "action": "withdraw"})
	want := h.clock.Now().Add(time.Minute).UTC().Truncate(time.Microsecond).Add(time.Microsecond).Format(time.RFC3339Nano)
	if got := decode[consentState](t, rec); got.Granted || got.At != want {
		t.Errorf("withdraw answer %+v, want not granted at %s (grant at %s)", got, want, granted)
	}
	if got := h.meState(token).Consents[0]; got.Granted || got.At != want {
		t.Errorf("/me has %+v, want not granted at %s", got, want)
	}

	if rec := h.acceptDisclaimer(token, "1"); rec.Code != http.StatusOK {
		t.Fatalf("accept: %d %s", rec.Code, rec.Body)
	}
	v2 := consent.Current()
	v2.Disclaimer = "2"
	h.useVersions(v2)
	h.clock.Advance(-time.Minute)
	if rec := h.acceptDisclaimer(token, "2"); rec.Code != http.StatusOK {
		t.Fatalf("accept 2: %d %s", rec.Code, rec.Body)
	}
	if got := h.meState(token).Disclaimer.AcceptedVersion; got != "2" {
		t.Errorf("accepted version %q, want 2", got)
	}
}

// TestLogsHoldNoProfileText: no nickname or dose detail reaches the
// logs, from a write or a refused write.
func TestLogsHoldNoProfileText(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, _ := h.account("a@example.com")
	markers := []string{"marker-nickname", "marker-place", "marker-lot", "marker-note", "marker-free-product", "marker-disease"}
	p := h.createProfile(token, child(markers[0]))
	h.createDose(token, p.ID, with(dose("2021-01-15"), "place", markers[1], "lot", markers[2], "note", markers[3], "freeProduct", markers[4]))
	requireProblem(t, h.send(token, http.MethodPost, "/api/v1/profiles/"+p.ID+"/doses", obj{"diseases": []string{markers[5]}, "date": obj{"precision": "unknown"}, "note": markers[3]}), http.StatusBadRequest)
	h.read(token, "/api/v1/export")
	logs := h.logs.String()
	for _, m := range markers {
		if strings.Contains(logs, m) {
			t.Errorf("logs contain %s:\n%s", m, logs)
		}
	}
	for _, route := range []string{"POST /api/v1/profiles/{profileId}/doses", "GET /api/v1/export"} {
		if !strings.Contains(logs, `"route":"`+route+`"`) {
			t.Errorf("access log does not name %s:\n%s", route, logs)
		}
	}
}
