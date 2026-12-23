package httpapi

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/fugo101/vaxbook/apps/api/internal/consent"
	"github.com/fugo101/vaxbook/apps/api/internal/platform/problem"
)

func TestNULDetailStopsAtSchema(t *testing.T) {
	spec, err := GetSwagger()
	if err != nil {
		t.Fatal(err)
	}
	rb := spec.Paths.Find("/profiles/{profileId}/doses").Post.RequestBody.Value
	const depth = 9990
	const maxDetailBytes = 1024
	for _, c := range []struct{ name, body, detail string }{
		{"known item", `{"diseases":["pertussis","x\u0000y"]}`, "invalid field /diseases/1"},
		{"deeply nested item", `{"diseases":` + strings.Repeat("[", depth) + `"x\u0000y"` + strings.Repeat("]", depth) + `}`, "invalid field /diseases/0"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(c.body))
			r.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			if ok := checkBody(w, r, rb); ok || w.Code != http.StatusBadRequest {
				t.Fatalf("checkBody returned %t with status %d, want false with status 400", ok, w.Code)
			}
			var got problem.Problem
			if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
				t.Fatal(err)
			}
			if len(got.Detail) >= maxDetailBytes {
				t.Fatalf("detail length = %d bytes, want less than %d", len(got.Detail), maxDetailBytes)
			}
			if got.Detail != c.detail {
				t.Errorf("detail %q, want %q", got.Detail, c.detail)
			}
		})
	}
}

// TestDeepBodyIsRefusedCheaply: kin-openapi must not print a failing value in
// its error message. The message grows with the square of the nesting, so 20 KB
// allocated 2.8 GB (issue #129). It bounds the bytes allocated, not the time.
// It is not parallel: TotalAlloc counts the whole process.
func TestDeepBodyIsRefusedCheaply(t *testing.T) {
	spec, err := GetSwagger()
	if err != nil {
		t.Fatal(err)
	}
	ops, err := indexOperations(spec, BaseURL)
	if err != nil {
		t.Fatal(err)
	}
	h := operationMiddleware(ops, nil, slog.New(slog.DiscardHandler))(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("the body passed validation")
	}))
	const depth = 9990 // json.Valid refuses more than 10,000 levels
	const maxAllocated = 32 << 20
	nested := strings.Repeat("[", depth) + strings.Repeat("]", depth)
	for _, c := range []struct{ name, body, detail string }{
		{"unknown member", `{"email":"a@example.com","x":` + nested + `}`, "unknown field in request body"},
		{"known member", `{"email":` + nested + `}`, "invalid field /email"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, BaseURL+"/auth/otp", strings.NewReader(c.body))
			r.Pattern = "POST " + BaseURL + "/auth/otp"
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("X-VaxBook-CSRF", "1")
			w := httptest.NewRecorder()

			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			h.ServeHTTP(w, r)
			runtime.ReadMemStats(&after)

			if got := after.TotalAlloc - before.TotalAlloc; got > maxAllocated {
				t.Errorf("a %d-byte body allocated %d bytes, want at most %d", len(c.body), got, maxAllocated)
			}
			var got problem.Problem
			if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
				t.Fatal(err)
			}
			if w.Code != http.StatusBadRequest || got.Detail != c.detail {
				t.Errorf("status %d, detail %q, want 400, %q", w.Code, got.Detail, c.detail)
			}
		})
	}
}

// TestEveryStatusARouteCanReturnIsDeclared: generated clients learn the
// responses of an operation from contracts/openapi.yaml only, so every status
// the server can answer for an operation is declared there (issue #9). The
// statuses a handler returns are declared by construction: the strict server's
// response types are generated from the spec. The ones below come from the
// shared middleware and error hooks in NewHandler, for every operation they
// wrap.
func TestEveryStatusARouteCanReturnIsDeclared(t *testing.T) {
	spec, err := GetSwagger()
	if err != nil {
		t.Fatal(err)
	}
	ops, err := indexOperations(spec, BaseURL)
	if err != nil {
		t.Fatal(err)
	}
	for pattern, op := range ops {
		want := map[string]string{
			"500": "a panic (Recover) or a handler error",
		}
		if op.secured {
			want["401"] = "no live session (operationMiddleware)"
		}
		switch op.route.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
		default:
			want["403"] = "no CSRF header (middleware.CSRF)"
		}
		if len(op.route.Operation.Parameters) > 0 {
			want["400"] = "a parameter that does not bind or validate"
		}
		if op.route.Operation.RequestBody != nil {
			want["400"] = "a body that does not decode or validate"
			want["413"] = "a body above MaxBodyBytes (middleware.MaxBody)"
			want["415"] = "a body whose Content-Type the operation does not declare (checkBody)"
		}
		for code, why := range want {
			if op.route.Operation.Responses.Value(code) == nil {
				t.Errorf("%s: status %s (%s) is not declared in contracts/openapi.yaml", pattern, code, why)
			}
		}
	}
}

// TestConsentKindsAgree: the kinds a client may send and the kinds the API
// lists are the account-level kinds of package consent, in its order, then
// adultProfile (issues #105, #106). The request body repeats ConsentKind's
// values inline, so it is checked too.
func TestConsentKindsAgree(t *testing.T) {
	spec, err := GetSwagger()
	if err != nil {
		t.Fatal(err)
	}
	var want []any
	for _, k := range append(consent.Kinds(), consent.AdultProfile) {
		want = append(want, string(k))
	}
	schemas := spec.Components.Schemas
	for name, got := range map[string][]any{
		"ConsentKind":         schemas["ConsentKind"].Value.Enum,
		"ConsentRequest.kind": schemas["ConsentRequest"].Value.Properties["kind"].Value.Enum,
	} {
		if !slices.Equal(got, want) {
			t.Errorf("%s enum = %v, want %v", name, got, want)
		}
	}
}

// TestRequestBodiesHoldNoRef: no request body schema holds a nested $ref.
// kin-openapi validates a body whose schema has one with its older
// validator, whose errors validationDetail would misreport ("missing field
// /action/action"; an unknown member as "invalid request body"), and the
// two cannot be told apart (issue #106). So the inline copies of a component
// must equal it.
func TestRequestBodiesHoldNoRef(t *testing.T) {
	spec, err := GetSwagger()
	if err != nil {
		t.Fatal(err)
	}
	var walk func(where string, s *openapi3.SchemaRef)
	walk = func(where string, s *openapi3.SchemaRef) {
		if s == nil {
			return
		}
		if s.Ref != "" {
			t.Errorf("%s is $ref %s", where, s.Ref)
			return
		}
		v := s.Value
		for name, p := range v.Properties {
			walk(where+"/"+name, p)
		}
		walk(where+"/items", v.Items)
		if v.AdditionalProperties.Schema != nil {
			walk(where+"/additionalProperties", v.AdditionalProperties.Schema)
		}
		for i, sub := range slices.Concat(v.AllOf, v.AnyOf, v.OneOf) {
			walk(fmt.Sprintf("%s/of/%d", where, i), sub)
		}
		walk(where+"/not", v.Not)
	}
	for path, item := range spec.Paths.Map() {
		for method, op := range item.Operations() {
			if op.RequestBody == nil {
				continue
			}
			for ct, mt := range op.RequestBody.Value.Content {
				// The body's own schema may be a component: only what it holds counts.
				for name, p := range mt.Schema.Value.Properties {
					walk(fmt.Sprintf("%s %s %s /%s", method, path, ct, name), p)
				}
			}
		}
	}

	schemas := spec.Components.Schemas
	for _, c := range []struct{ body, member, component string }{
		{"ProfileCreate", "birth", "BirthDate"},
		{"ProfileCreate", "sex", "Sex"},
		{"ProfileCreate", "historyStatus", "HistoryStatus"},
		{"ProfileUpdate", "birth", "BirthDate"},
		{"ProfileUpdate", "sex", "Sex"},
		{"ProfileUpdate", "historyStatus", "HistoryStatus"},
		{"DoseCreate", "date", "DoseDate"},
		{"DoseCreate", "doseNumbers", "DoseNumbers"},
		{"DoseUpdate", "date", "DoseDate"},
		{"DoseUpdate", "doseNumbers", "DoseNumbers"},
	} {
		got, err := json.Marshal(schemas[c.body].Value.Properties[c.member].Value)
		if err != nil {
			t.Fatal(err)
		}
		want, err := json.Marshal(schemas[c.component].Value)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(want) {
			t.Errorf("%s.%s is not a copy of %s:\n got %s\nwant %s", c.body, c.member, c.component, got, want)
		}
	}
	for _, c := range []struct{ path, member, response string }{
		{"/profiles/{profileId}/pregnancy", "status", "Pregnancy"},
		{"/profiles/{profileId}/pregnancy", "dueDate", "Pregnancy"},
		{"/profiles/{profileId}/declarations/{diseaseId}", "kind", "Declaration"},
		{"/profiles/{profileId}/declarations/{diseaseId}", "until", "Declaration"},
	} {
		body := spec.Paths.Find(c.path).Put.RequestBody.Value.Content["application/json"].Schema.Value
		got := body.Properties[c.member].Value
		want := schemas[c.response].Value.Properties[c.member].Value
		if !slices.Equal(got.Type.Slice(), want.Type.Slice()) || got.Format != want.Format ||
			got.Pattern != want.Pattern || !slices.Equal(got.Enum, want.Enum) {
			t.Errorf("PUT %s /%s disagrees with %s.%s", c.path, c.member, c.response, c.member)
		}
	}
}
