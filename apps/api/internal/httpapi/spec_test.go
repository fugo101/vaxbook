package httpapi

import (
	"net/http"
	"slices"
	"testing"

	"github.com/fugo101/vaxbook/apps/api/internal/consent"
)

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
// lists are the account-level kinds of package consent, in its order (issue
// #105). The request body repeats ConsentKind's values inline, so it is
// checked too.
func TestConsentKindsAgree(t *testing.T) {
	spec, err := GetSwagger()
	if err != nil {
		t.Fatal(err)
	}
	var want []any
	for _, k := range consent.Kinds() {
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
