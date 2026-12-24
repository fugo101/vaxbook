package httpapi_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/fugo101/vaxbook/apps/api/internal/httpapi"
)

// The tests in this file pin the API surface outside the operations themselves
// (issue #9): wrong methods, non-canonical paths, validation details and
// caching.

func TestWrongMethodGets405WithAllow(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	cases := []struct {
		r     req
		allow string
	}{
		{req{method: http.MethodPost, path: "/api/v1/me"}, "DELETE, GET, HEAD"},
		{req{method: http.MethodPut, path: "/api/v1/me"}, "DELETE, GET, HEAD"},
		{req{method: http.MethodOptions, path: "/api/v1/me"}, "DELETE, GET, HEAD"},
		{req{method: http.MethodDelete, path: "/api/v1/ruleset/current"}, "GET, HEAD"},
		{req{method: http.MethodGet, path: "/api/v1/auth/logout"}, "POST"},
		{req{method: http.MethodPut, path: "/api/v1/auth/otp"}, "POST"},
		{req{method: http.MethodGet, path: "/api/v1/consents"}, "POST"},
		{req{method: http.MethodPost, path: "/api/v1/export"}, "GET, HEAD"},
		{req{method: http.MethodGet, path: "/api/v1/disclaimer-acceptances"}, "POST"},
		{req{method: http.MethodDelete, path: "/api/v1/profiles"}, "GET, HEAD, POST"},
		{req{method: http.MethodPatch, path: "/api/v1/profiles/" + uuid.Nil.String()}, "DELETE, GET, HEAD, PUT"},
		{req{method: http.MethodPost, path: "/api/v1/profiles/" + uuid.Nil.String() + "/bundle"}, "GET, HEAD"},
		{req{method: http.MethodPut, path: "/api/v1/profiles/" + uuid.Nil.String() + "/doses"}, "GET, HEAD, POST"},
		{req{method: http.MethodGet, path: "/api/v1/profiles/" + uuid.Nil.String() + "/doses/" + uuid.Nil.String()}, "DELETE, PUT"},
		{req{method: http.MethodPost, path: "/healthz"}, "GET, HEAD"},
		{req{method: http.MethodPost, path: "/healthz", host: "other.test"}, "GET, HEAD"},
	}
	for _, c := range cases {
		t.Run(c.r.method+" "+c.r.host+c.r.path, func(t *testing.T) {
			rec := h.do(c.r)
			p := requireProblem(t, rec, http.StatusMethodNotAllowed)
			if got := rec.Header().Get("Allow"); got != c.allow {
				t.Errorf("Allow = %q, want %q", got, c.allow)
			}
			if p.Title != "Method Not Allowed" || p.Detail != "" {
				t.Errorf("problem = %+v", p)
			}
		})
	}

	// A path no route has, whatever the method, is still 404 without Allow.
	for _, m := range []string{http.MethodGet, http.MethodPost} {
		rec := h.do(req{method: m, path: "/api/v1/nope"})
		requireProblem(t, rec, http.StatusNotFound)
		if got := rec.Header().Get("Allow"); got != "" {
			t.Errorf("%s /api/v1/nope: Allow = %q, want none", m, got)
		}
	}
}

func TestNonCanonicalPathsGet404NotARedirect(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, _ := h.signIn("a@example.com")
	cases := []req{
		{method: http.MethodGet, path: "/api/v1//me", cookie: token},
		{method: http.MethodGet, path: "/api/v1/./me", cookie: token},
		{method: http.MethodGet, path: "/api/v1/x/../me", cookie: token},
		{method: http.MethodGet, path: "/api/v1/me/.", cookie: token},
		{method: http.MethodPost, path: "/api/v1//auth/otp", body: `{"email":"b@example.com"}`},
		{method: http.MethodGet, path: "//healthz"},
		{method: http.MethodGet, path: "/api/v1//me", host: "other.test"},
	}
	for _, r := range cases {
		t.Run(r.method+" "+r.host+r.path, func(t *testing.T) {
			rec := h.do(r)
			requireProblem(t, rec, http.StatusNotFound)
			if loc := rec.Header().Get("Location"); loc != "" {
				t.Errorf("Location = %q, want none", loc)
			}
		})
	}
	if h.mailer.sent != 1 {
		t.Fatalf("sent %d codes, want only the sign-in's", h.mailer.sent)
	}
}

func TestValidationDetailNamesTheFieldOnly(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, _ := h.signIn("a@example.com")
	cases := []struct {
		name   string
		r      req
		detail string
	}{
		{"pattern", req{method: http.MethodPost, path: "/api/v1/auth/otp/verify", body: `{"email":"a@example.com","code":"12ab56"}`}, "invalid field /code"},
		{"type", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `{"email":42}`}, "invalid field /email"},
		{"maxLength", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `{"email":"` + strings.Repeat("a", 250) + `@example.com"}`}, "invalid field /email"},
		{"required", req{method: http.MethodPost, path: "/api/v1/auth/otp/verify", body: `{"email":"a@example.com"}`}, "missing field /code"},
		{"additionalProperties", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `{"email":"a@example.com","admin":true}`}, "unknown field in request body"},
		{"additionalProperties, key not echoed", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `{"email":"a@example.com","secret.person@example.com":1}`}, "unknown field in request body"},
		{"not an object", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `["a@example.com"]`}, "invalid request body"},
		{"malformed", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `{"email":`}, "malformed request body"},
		{"trailing data", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `{"email":"a@example.com"}x`}, "malformed request body"},
		{"two JSON values", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `{"email":"a@example.com"}{"email":"b@example.com"}`}, "malformed request body"},
		{"trailing data, verify", req{method: http.MethodPost, path: "/api/v1/auth/otp/verify", body: `{"email":"a@example.com","code":"123456"}x`}, "malformed request body"},
		{"trailing data, repeated parameter", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `{"email":"a@example.com"}x`, contentType: "application/json; charset=utf-8; charset=latin1"}, "malformed request body"},
		{"no body", req{method: http.MethodPost, path: "/api/v1/auth/otp"}, "missing request body"},
		{"required, consent", req{method: http.MethodPost, path: "/api/v1/consents", cookie: token, body: `{"kind":"storeHealthData"}`}, "missing field /action"},
		{"additionalProperties, consent", req{method: http.MethodPost, path: "/api/v1/consents", cookie: token, body: `{"kind":"storeHealthData","action":"withdraw","admin":true}`}, "unknown field in request body"},
		{"enum, consent", req{method: http.MethodPost, path: "/api/v1/consents", cookie: token, body: `{"kind":"marketing","action":"grant","text_version":"1"}`}, "invalid field /kind"},
		{"two CSRF headers", req{method: http.MethodPost, path: "/api/v1/auth/logout", cookie: token, header: http.Header{"X-Vaxbook-Csrf": {"1"}}}, "invalid parameter X-VaxBook-CSRF"},
		// Profiles and dose records (issue #106): the request schemas hold no
		// $ref, so nested members get the details of top-level ones.
		{"required, nested", req{method: http.MethodPost, path: "/api/v1/profiles", cookie: token, body: `{"nickname":"A","birth":{},"historyStatus":"finished"}`}, "missing field /birth/precision"},
		{"enum, nested", req{method: http.MethodPost, path: "/api/v1/profiles", cookie: token, body: `{"nickname":"A","birth":{"precision":"unknown"},"historyStatus":"finished"}`}, "invalid field /birth/precision"},
		{"additionalProperties, nested", req{method: http.MethodPost, path: "/api/v1/profiles", cookie: token, body: `{"nickname":"A","birth":{"precision":"none","secret":1},"historyStatus":"finished"}`}, "unknown field in /birth"},
		{"minLength, nickname", req{method: http.MethodPost, path: "/api/v1/profiles", cookie: token, body: `{"nickname":"","birth":{"precision":"none"},"historyStatus":"finished"}`}, "invalid field /nickname"},
		{"historyStatusAt is the server's", req{method: http.MethodPost, path: "/api/v1/profiles", cookie: token, body: `{"nickname":"A","birth":{"precision":"none"},"historyStatus":"finished","historyStatusAt":"2026-01-01"}`}, "unknown field in request body"},
		{"type, diseases", req{method: http.MethodPost, path: "/api/v1/profiles/" + uuid.Nil.String() + "/doses", cookie: token, body: `{"diseases":"pertussis","date":{"precision":"unknown"}}`}, "invalid field /diseases"},
		{"dose number not an integer, key not echoed", req{method: http.MethodPost, path: "/api/v1/profiles/" + uuid.Nil.String() + "/doses", cookie: token, body: `{"diseases":["pertussis"],"date":{"precision":"unknown"},"doseNumbers":{"secret":1.5}}`}, "malformed request body"},
		{"dose number a string", req{method: http.MethodPost, path: "/api/v1/profiles/" + uuid.Nil.String() + "/doses", cookie: token, body: `{"diseases":["pertussis"],"date":{"precision":"unknown"},"doseNumbers":{"secret":"1"}}`}, "malformed request body"},
		{"path ID", req{method: http.MethodGet, path: "/api/v1/profiles/123", cookie: token}, "invalid parameter profileId"},
		{"path ID, dose", req{method: http.MethodDelete, path: "/api/v1/profiles/" + uuid.Nil.String() + "/doses/x", cookie: token}, "invalid parameter doseId"},
		// kin-openapi does not check format uuid; the decoder refuses it.
		{"profile_id not a UUID", req{method: http.MethodPost, path: "/api/v1/consents", cookie: token, body: `{"kind":"adultProfile","action":"withdraw","profile_id":"x"}`}, "malformed request body"},
		{"id not a UUID", req{method: http.MethodPost, path: "/api/v1/profiles", cookie: token, body: `{"id":"x","nickname":"A","birth":{"precision":"none"},"historyStatus":"finished"}`}, "malformed request body"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := requireProblem(t, h.do(c.r), http.StatusBadRequest)
			if p.Detail != c.detail {
				t.Errorf("detail = %q, want %q", p.Detail, c.detail)
			}
		})
	}
	if h.mailer.sent != 1 {
		t.Fatalf("invalid requests sent %d codes", h.mailer.sent-1)
	}
	// The rejected logout kept the session.
	if rec := h.do(req{method: http.MethodGet, path: "/api/v1/me", cookie: token}); rec.Code != http.StatusOK {
		t.Fatalf("/me after the rejected logout: %d", rec.Code)
	}
}

// TestJSONBodyMayHaveWhitespaceAroundItsValue: only data after the one JSON
// value is rejected (issue #101); whitespace around it, such as the newline a
// file upload ends with, is part of a valid body.
func TestJSONBodyMayHaveWhitespaceAroundItsValue(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	if rec := h.do(req{method: http.MethodPost, path: "/api/v1/auth/otp", body: " \n{\"email\":\"a@example.com\"} \r\n\t"}); rec.Code != http.StatusAccepted {
		t.Fatalf("status %d, want 202; body %s", rec.Code, rec.Body)
	}
}

// TestUndeclaredContentTypeGets415: a body whose Content-Type the operation
// does not declare, or that has none, gets 415 naming the declared type (issue
// #101). Media type parameters and case do not matter.
func TestUndeclaredContentTypeGets415(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	otp := func(r req) req {
		r.method, r.path = http.MethodPost, "/api/v1/auth/otp"
		if r.body == "" {
			r.body = `{"email":"a@example.com"}`
		}
		return r
	}
	cases := []struct {
		name string
		r    req
	}{
		{"text/plain", otp(req{contentType: "text/plain"})},
		{"form", otp(req{contentType: "application/x-www-form-urlencoded", body: "email=a%40example.com"})},
		{"another JSON type", otp(req{contentType: "application/merge-patch+json"})},
		{"no Content-Type", otp(req{noContentType: true})},
		{"verify", req{method: http.MethodPost, path: "/api/v1/auth/otp/verify", body: `{"email":"a@example.com","code":"123456"}`, contentType: "text/plain"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := requireProblem(t, h.do(c.r), http.StatusUnsupportedMediaType)
			if p.Detail != "content type must be application/json" {
				t.Errorf("detail = %q", p.Detail)
			}
		})
	}
	if h.mailer.sent != 0 {
		t.Fatalf("rejected requests sent %d codes", h.mailer.sent)
	}
	// A missing body is still 400, whatever the Content-Type.
	p := requireProblem(t, h.do(req{method: http.MethodPost, path: "/api/v1/auth/otp", contentType: "text/plain"}), http.StatusBadRequest)
	if p.Detail != "missing request body" {
		t.Errorf("no body: detail = %q", p.Detail)
	}
	for i, ct := range []string{"application/json; charset=utf-8", "Application/JSON"} {
		email := fmt.Sprintf("ok%d@example.com", i)
		if rec := h.do(otp(req{contentType: ct, body: jsonBody(map[string]string{"email": email})})); rec.Code != http.StatusAccepted {
			t.Errorf("%s: status %d, want 202; body %s", ct, rec.Code, rec.Body)
		}
	}
}

// TestNULInABodyGets400: U+0000 in a string or an object key of a JSON body
// gets 400 before kin-openapi and the handler run, since Postgres text cannot
// store it (issue #112). The detail names the field by JSON pointer, cut at a
// key the caller chose, and quotes nothing the caller sent; nothing is stored
// and nothing reaches the logs. An escaped backslash followed by "u0000" is
// ordinary text.
func TestNULInABodyGets400(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	token, _ := h.account("a@example.com")
	p := h.createProfile(token, child("A"))
	d := h.createDose(token, p.ID, dose("2021-01-15"))
	profilePath := "/api/v1/profiles/" + p.ID
	dosesPath := profilePath + "/doses"
	dosePath := dosesPath + "/" + d.ID
	const marker = "nul-marker"
	nul := marker + "\x00" + marker
	cases := []struct {
		name, method, path string
		body               obj
		detail             string
	}{
		{"nickname, create", http.MethodPost, "/api/v1/profiles", child(nul), "invalid field /nickname"},
		{"nickname, update", http.MethodPut, profilePath, child(nul), "invalid field /nickname"},
		{"place, create", http.MethodPost, dosesPath, with(dose("2021-02-15"), "place", nul), "invalid field /place"},
		{"lot, create", http.MethodPost, dosesPath, with(dose("2021-02-15"), "lot", nul), "invalid field /lot"},
		{"note, create", http.MethodPost, dosesPath, with(dose("2021-02-15"), "note", nul), "invalid field /note"},
		{"freeProduct, create", http.MethodPost, dosesPath, with(dose("2021-02-15"), "freeProduct", nul), "invalid field /freeProduct"},
		{"place, update", http.MethodPut, dosePath, with(dose("2021-02-15"), "place", nul), "invalid field /place"},
		{"lot, update", http.MethodPut, dosePath, with(dose("2021-02-15"), "lot", nul), "invalid field /lot"},
		{"note, update", http.MethodPut, dosePath, with(dose("2021-02-15"), "note", nul), "invalid field /note"},
		{"freeProduct, update", http.MethodPut, dosePath, with(dose("2021-02-15"), "freeProduct", nul), "invalid field /freeProduct"},
		{"doseNumbers key", http.MethodPost, dosesPath, with(dose("2021-02-15"), "doseNumbers", obj{"pertussis" + nul: 1}), "invalid field /doseNumbers"},
		{"diseases item", http.MethodPost, dosesPath, with(dose("2021-02-15"), "diseases", []string{nul}), "invalid field /diseases/0"},
		{"pregnancy status", http.MethodPut, profilePath + "/pregnancy", obj{"status": nul}, "invalid field /status"},
		{"pregnancy due date", http.MethodPut, profilePath + "/pregnancy", obj{"status": "pregnant", "dueDate": nul}, "invalid field /dueDate"},
		{"declaration kind", http.MethodPut, profilePath + "/declarations/pertussis", obj{"kind": nul}, "invalid field /kind"},
		{"declaration until", http.MethodPut, profilePath + "/declarations/pertussis", obj{"kind": "postponedUntil", "until": nul}, "invalid field /until"},
		{"a key the schema does not define", http.MethodPost, "/api/v1/profiles", with(child("B"), nul, 1), "invalid request body"},
		{"a value under a key the schema does not define", http.MethodPost, "/api/v1/profiles", with(child("B"), marker, nul), "invalid request body"},
		{"consent text_version, grant", http.MethodPost, "/api/v1/consents", obj{"kind": "emailReminders", "action": "grant", "text_version": nul}, "invalid field /text_version"},
		// Last: without the check, this withdrawal would succeed and delete
		// the profile the other cases write to.
		{"consent text_version, withdraw", http.MethodPost, "/api/v1/consents", obj{"kind": "storeHealthData", "action": "withdraw", "text_version": nul}, "invalid field /text_version"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rows, consents := h.counts(), h.count("consent_records", "true")
			got := requireProblem(t, h.send(token, c.method, c.path, c.body), http.StatusBadRequest)
			if got.Detail != c.detail {
				t.Errorf("detail %q, want %q", got.Detail, c.detail)
			}
			if now := h.counts(); now != rows {
				t.Errorf("rows %v, want %v", now, rows)
			}
			if now := h.count("consent_records", "true"); now != consents {
				t.Errorf("consent records %d, want %d", now, consents)
			}
		})
	}
	if logs := h.logs.String(); strings.Contains(logs, marker) {
		t.Errorf("logs contain the text sent:\n%s", logs)
	}

	// A backslash, escaped, then "u0000": no U+0000 in the text.
	rec := h.do(req{method: http.MethodPost, path: "/api/v1/profiles", cookie: token, body: `{"nickname":"A\\u0000","birth":{"value":"2020-05-01","precision":"day"},"historyStatus":"notFinished"}`})
	if rec.Code != http.StatusCreated {
		t.Fatalf("escaped backslash: status %d, want 201; body %s", rec.Code, rec.Body)
	}
	if got := decode[profileBody](t, rec).Nickname; got != `A\u0000` {
		t.Errorf("nickname %q, want %q", got, `A\u0000`)
	}
}

// TestEveryAPIResponseIsNoStore: every response under /api/v1, success or
// problem, is no-store (SAD §9) and names the current rule set in
// X-RuleSet-Version (issue #104).
func TestEveryAPIResponseIsNoStore(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	do := func(name string, r req, want int) *httptest.ResponseRecorder {
		t.Helper()
		rec := h.do(r)
		if rec.Code != want {
			t.Errorf("%s: status %d, want %d; body %s", name, rec.Code, want, rec.Body)
		}
		// The headers as written: rec.Header() would also show a header set
		// after the response was written, which a client never receives.
		hdr := rec.Result().Header
		if got := hdr.Get("Cache-Control"); got != "no-store" {
			t.Errorf("%s (%d): Cache-Control = %q, want no-store", name, rec.Code, got)
		}
		if got := hdr.Get(httpapi.RuleSetVersionHeader); got != h.ruleSet.Version {
			t.Errorf("%s (%d): X-RuleSet-Version = %q, want %q", name, rec.Code, got, h.ruleSet.Version)
		}
		return rec
	}
	verify := func(code string) req {
		return req{method: http.MethodPost, path: "/api/v1/auth/otp/verify", body: jsonBody(map[string]string{"email": "a@example.com", "code": code})}
	}

	do("request code", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `{"email":"a@example.com"}`}, http.StatusAccepted)
	do("resend too soon", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `{"email":"a@example.com"}`}, http.StatusTooManyRequests)
	do("invalid email", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `{"email":"not-an-email"}`}, http.StatusBadRequest)
	code := h.mailer.code(t, "a@example.com")
	do("wrong code", verify(wrongCode(code)), http.StatusBadRequest)
	token := sessionCookie(t, do("verify", verify(code), http.StatusOK)).Value
	do("me", req{method: http.MethodGet, path: "/api/v1/me", cookie: token}, http.StatusOK)
	do("grant", req{method: http.MethodPost, path: "/api/v1/consents", cookie: token, body: `{"kind":"emailReminders","action":"grant","text_version":"1"}`}, http.StatusOK)
	do("accept disclaimer", req{method: http.MethodPost, path: "/api/v1/disclaimer-acceptances", cookie: token, body: `{"version":"1"}`}, http.StatusOK)
	do("profile write without consent", req{method: http.MethodPost, path: "/api/v1/profiles", cookie: token, body: `{"nickname":"A","birth":{"precision":"none"},"historyStatus":"finished","is_self":true}`}, http.StatusForbidden)
	do("grant storeHealthData", req{method: http.MethodPost, path: "/api/v1/consents", cookie: token, body: `{"kind":"storeHealthData","action":"grant","text_version":"1"}`}, http.StatusOK)
	profile := decode[profileBody](t, do("create profile", req{method: http.MethodPost, path: "/api/v1/profiles", cookie: token, body: `{"nickname":"A","birth":{"precision":"none"},"historyStatus":"finished","is_self":true}`}, http.StatusCreated))
	do("bundle", req{method: http.MethodGet, path: "/api/v1/profiles/" + profile.ID + "/bundle", cookie: token}, http.StatusOK)
	profilePath := "/api/v1/profiles/" + profile.ID
	do("create pregnancy", req{method: http.MethodPut, path: profilePath + "/pregnancy", cookie: token, body: `{"status":"planning"}`}, http.StatusCreated)
	do("replace pregnancy", req{method: http.MethodPut, path: profilePath + "/pregnancy", cookie: token, body: `{"status":"planning"}`}, http.StatusOK)
	do("delete pregnancy", req{method: http.MethodDelete, path: profilePath + "/pregnancy", cookie: token}, http.StatusNoContent)
	do("missing pregnancy", req{method: http.MethodDelete, path: profilePath + "/pregnancy", cookie: token}, http.StatusNotFound)
	do("create declaration", req{method: http.MethodPut, path: profilePath + "/declarations/pertussis", cookie: token, body: `{"kind":"unknown"}`}, http.StatusCreated)
	do("replace declaration", req{method: http.MethodPut, path: profilePath + "/declarations/pertussis", cookie: token, body: `{"kind":"declined"}`}, http.StatusOK)
	do("delete declaration", req{method: http.MethodDelete, path: profilePath + "/declarations/pertussis", cookie: token}, http.StatusNoContent)
	do("missing declaration", req{method: http.MethodDelete, path: profilePath + "/declarations/pertussis", cookie: token}, http.StatusNotFound)
	do("export", req{method: http.MethodGet, path: "/api/v1/export", cookie: token}, http.StatusOK)
	do("profile not found", req{method: http.MethodGet, path: "/api/v1/profiles/" + uuid.Nil.String(), cookie: token}, http.StatusNotFound)
	do("second self profile", req{method: http.MethodPost, path: "/api/v1/profiles", cookie: token, body: `{"nickname":"A","birth":{"precision":"none"},"historyStatus":"finished","is_self":true}`}, http.StatusConflict)
	do("delete profile", req{method: http.MethodDelete, path: "/api/v1/profiles/" + profile.ID, cookie: token}, http.StatusNoContent)
	do("invalid body", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `{}`}, http.StatusBadRequest)
	do("no session", req{method: http.MethodGet, path: "/api/v1/me"}, http.StatusUnauthorized)
	do("no CSRF header", req{method: http.MethodPost, path: "/api/v1/auth/logout", cookie: token, noCSRF: true}, http.StatusForbidden)
	do("unknown path", req{method: http.MethodGet, path: "/api/v1/nope"}, http.StatusNotFound)
	do("wrong method", req{method: http.MethodPost, path: "/api/v1/me"}, http.StatusMethodNotAllowed)
	do("unsupported content type", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `{"email":"a@example.com"}`, contentType: "text/plain"}, http.StatusUnsupportedMediaType)
	do("body too large", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `{"email":"` + strings.Repeat("a", httpapi.MaxBodyBytes) + `@example.com"}`}, http.StatusRequestEntityTooLarge)
	do("logout", req{method: http.MethodPost, path: "/api/v1/auth/logout", cookie: token}, http.StatusNoContent)
	second, _ := h.signIn("a@example.com")
	do("delete account", req{method: http.MethodDelete, path: "/api/v1/me", cookie: second}, http.StatusNoContent)
	h.mailer.fail = true
	do("server error", req{method: http.MethodPost, path: "/api/v1/auth/otp", body: `{"email":"b@example.com"}`}, http.StatusInternalServerError)
}
