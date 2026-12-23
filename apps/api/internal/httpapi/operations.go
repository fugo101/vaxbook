package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"

	"github.com/fugo101/vaxbook/apps/api/internal/identity"
	"github.com/fugo101/vaxbook/apps/api/internal/platform/problem"
)

// operation is what the spec says about one route.
type operation struct {
	route   *routers.Route
	secured bool
}

// operations indexes the spec's operations by the ServeMux pattern the generated
// code registers for them ("METHOD /base/path"), so the middleware can find the
// operation from r.Pattern without a second router.
type operations map[string]operation

func indexOperations(spec *openapi3.T, baseURL string) (operations, error) {
	ops := operations{}
	for path, item := range spec.Paths.Map() {
		for method, op := range item.Operations() {
			secured := len(spec.Security) > 0
			if op.Security != nil {
				secured = len(*op.Security) > 0
			}
			ops[method+" "+baseURL+path] = operation{
				route:   &routers.Route{Spec: spec, Path: path, PathItem: item, Method: method, Operation: op},
				secured: secured,
			}
		}
	}
	if len(ops) == 0 {
		return nil, errors.New("httpapi: spec has no operations")
	}
	return ops, nil
}

type authKey struct{}

type auth struct {
	session identity.Session
	token   string
}

// authFrom returns the authentication set by the operation middleware. It panics
// if the operation is not secured in the spec, which is a programming error.
func authFrom(ctx context.Context) auth {
	a, ok := ctx.Value(authKey{}).(auth)
	if !ok {
		panic("httpapi: no authenticated session in context; is the operation missing `security` in openapi.yaml?")
	}
	return a
}

// operationMiddleware runs after routing, for every generated operation:
//  1. if the spec gives the operation a security requirement, it requires a live
//     session (401 otherwise) and puts it in the context;
//  2. if the operation has a request body, it checks what kin-openapi does not
//     (checkBody: 413, 415, or 400 for trailing data or U+0000);
//  3. it validates the request against the spec (400).
func operationMiddleware(ops operations, ids *identity.Service, logger *slog.Logger) func(http.Handler) http.Handler {
	options := &openapi3filter.Options{
		// Authentication is done below; the cookie scheme is not re-checked by kin-openapi.
		AuthenticationFunc: openapi3filter.NoopAuthenticationFunc,
	}
	// kin-openapi's own message prints the failing value with indentation, which
	// grows with the square of its nesting: 20 KB of JSON allocated 2.8 GB
	// (issue #129). validationDetail does not read the message. An empty string
	// would bring the message back.
	options.WithCustomSchemaErrorFunc(func(*openapi3.SchemaError) string { return "schema error" })
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			op, ok := ops[r.Pattern]
			if !ok {
				// Every generated route is in the spec, so this is a wiring bug.
				logger.ErrorContext(r.Context(), "route not found in spec", slog.String("route", r.Pattern))
				problem.Write(w, http.StatusInternalServerError, "")
				return
			}

			if op.secured {
				a, ok := authenticate(w, r, ids, logger)
				if !ok {
					return
				}
				r = r.WithContext(context.WithValue(r.Context(), authKey{}, a))
			}
			if rb := op.route.Operation.RequestBody; rb != nil && rb.Value != nil {
				if !checkBody(w, r, rb.Value) {
					return
				}
			}

			params := map[string]string{}
			for _, p := range op.route.Operation.Parameters {
				if p.Value != nil && p.Value.In == openapi3.ParameterInPath {
					params[p.Value.Name] = r.PathValue(p.Value.Name)
				}
			}
			err := openapi3filter.ValidateRequest(r.Context(), &openapi3filter.RequestValidationInput{
				Request:    r,
				PathParams: params,
				Route:      op.route,
				Options:    options,
			})
			if err != nil {
				problem.Write(w, http.StatusBadRequest, validationDetail(err))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// checkBody reads the body of an operation that declares one, writes the
// response and returns false if the body is too large (413), has a Content-Type
// the operation does not declare (415), or, for a JSON type, is not exactly one
// JSON value (400 "malformed request body"): kin-openapi and the generated
// decoder each read the first value only, so `{…}x` and `{…}{…}` would pass. A
// JSON body with U+0000 in a string or an object key gets 400 too (nulField).
// It puts the body back for them. An empty body is left to kin-openapi, which
// reports a missing required one.
func checkBody(w http.ResponseWriter, r *http.Request, rb *openapi3.RequestBody) bool {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			problem.Write(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("request body is larger than %d bytes", tooLarge.Limit))
			return false
		}
		problem.Write(w, http.StatusBadRequest, "malformed request body")
		return false
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	if len(body) == 0 {
		return true
	}
	ct := r.Header.Get("Content-Type")
	if rb.Content.Get(ct) == nil { // the lookup kin-openapi itself uses
		problem.Write(w, http.StatusUnsupportedMediaType, "content type must be "+strings.Join(slices.Sorted(maps.Keys(rb.Content)), " or "))
		return false
	}
	// The media type as kin-openapi's decoder reads it: parameters cut off,
	// case folded. mime.ParseMediaType gives "" for some headers kin accepts
	// (a repeated parameter), which would skip this check.
	mt, _, _ := strings.Cut(ct, ";")
	if mt = strings.ToLower(strings.TrimSpace(mt)); mt != "application/json" && !strings.HasSuffix(mt, "+json") {
		return true
	}
	if !json.Valid(body) {
		problem.Write(w, http.StatusBadRequest, "malformed request body")
		return false
	}
	if at, ok := nulField(body, rb.Content.Get(ct).Schema); ok {
		problem.Write(w, http.StatusBadRequest, invalidField(at))
		return false
	}
	return true
}

// nulField reports whether a string or an object key of the JSON body holds
// U+0000, and where. encoding/json and kin-openapi both accept "\u0000", but
// Postgres text cannot store it, so a write would fail with a
// 500. A body that may hold it is decoded, not judged by its bytes, so that
// an escaped backslash followed by "u0000" is the text it is. The place is a
// JSON pointer cut at the first key or array item the schema does not define.
// As in validationDetail, an unknown key is named by the object that holds it.
func nulField(body []byte, schema *openapi3.SchemaRef) ([]string, bool) {
	// In a valid JSON text, U+0000 can only be the escape \u0000 (RFC 8259
	// §7), so a body without it is not decoded.
	if !bytes.Contains(body, []byte(`\u0000`)) {
		return nil, false
	}
	d := json.NewDecoder(bytes.NewReader(body))
	d.UseNumber() // a number is never read, and 1e400 does not fit a float64
	var v any
	if err := d.Decode(&v); err != nil {
		return nil, false // kin-openapi reports it
	}
	return nulIn(v, schema)
}

// nulIn is nulField for a decoded value v of schema s (nil when the schema does
// not describe v).
func nulIn(v any, s *openapi3.SchemaRef) ([]string, bool) {
	switch v := v.(type) {
	case string:
		return nil, strings.ContainsRune(v, 0)
	case []any:
		var items *openapi3.SchemaRef
		if s != nil && s.Value != nil {
			items = s.Value.Items
		}
		for i, e := range v {
			if at, ok := nulIn(e, items); ok {
				if items == nil {
					return nil, true
				}
				return append([]string{strconv.Itoa(i)}, at...), true
			}
		}
	case map[string]any:
		for _, k := range slices.Sorted(maps.Keys(v)) {
			var prop *openapi3.SchemaRef
			if s != nil && s.Value != nil {
				prop = s.Value.Properties[k]
			}
			at, ok := nulIn(v[k], prop)
			if prop == nil && (ok || strings.ContainsRune(k, 0)) {
				return nil, true
			}
			if ok {
				return append([]string{k}, at...), true
			}
		}
	}
	return nil, false
}

// authenticate reads the session cookie and resolves it. On failure it writes the
// response and returns false. A renewed session re-issues the cookie so the
// browser keeps it as long as the server does.
func authenticate(w http.ResponseWriter, r *http.Request, ids *identity.Service, logger *slog.Logger) (auth, bool) {
	c, err := r.Cookie(SessionCookie)
	if err != nil || c.Value == "" {
		problem.Write(w, http.StatusUnauthorized, "sign in required")
		return auth{}, false
	}
	sess, err := ids.Authenticate(r.Context(), c.Value)
	if errors.Is(err, identity.ErrNoSession) {
		sessionEnded(w)
		return auth{}, false
	}
	if err != nil {
		logger.ErrorContext(r.Context(), "authenticate", slog.String("error", err.Error()))
		problem.Write(w, http.StatusInternalServerError, "")
		return auth{}, false
	}
	if sess.Renewed {
		w.Header().Add("Set-Cookie", sessionCookie(c.Value, identity.SessionIdleTTL))
	}
	return auth{session: sess, token: c.Value}, true
}

// sessionEnded answers 401 to a cookie whose session has ended, and clears it.
// It replaces a cookie authenticate re-issued for the same request.
func sessionEnded(w http.ResponseWriter) {
	w.Header().Set("Set-Cookie", sessionCookie("", -1))
	problem.Write(w, http.StatusUnauthorized, "sign in required")
}

// validationDetail turns a kin-openapi error into a short message that names
// the failing field, by JSON pointer (RFC 6901), or the failing parameter, and
// nothing else: kin-openapi's errors can quote the schema and the value. An
// unknown field is named by the object that holds it, never by its key.
func validationDetail(err error) string {
	var reqErr *openapi3filter.RequestError
	if !errors.As(err, &reqErr) {
		return "invalid request"
	}
	if p := reqErr.Parameter; p != nil {
		if errors.Is(reqErr.Err, openapi3filter.ErrInvalidRequired) {
			return "missing parameter " + p.Name
		}
		return "invalid parameter " + p.Name
	}
	if errors.Is(reqErr.Err, openapi3filter.ErrInvalidRequired) {
		return "missing request body"
	}
	se := leafSchemaError(reqErr.Err)
	if se == nil {
		return "malformed request body"
	}
	at := se.JSONPointer()
	switch se.SchemaField {
	case "required":
		if name, ok := missingProperty(se); ok {
			return "missing field " + pointer(append(at, name))
		}
	case "additionalProperties":
		// The unknown key is the caller's own text, of any length (an
		// email, say), so it is reported by the object that holds it,
		// whose pointer is made of names the schema defines.
		if _, ok := unknownProperty(se); ok {
			if len(at) == 0 {
				return "unknown field in request body"
			}
			return "unknown field in " + pointer(at)
		}
	}
	return invalidField(at)
}

// invalidField names a failing value by its JSON pointer, or the body itself.
func invalidField(at []string) string {
	if len(at) == 0 {
		return "invalid request body"
	}
	return "invalid field " + pointer(at)
}

// leafSchemaError is the innermost schema error in err: the one about the
// failing value itself rather than an object or schema that contains it.
func leafSchemaError(err error) *openapi3.SchemaError {
	var se *openapi3.SchemaError
	if !errors.As(err, &se) {
		return nil
	}
	for se.Origin != nil {
		var inner *openapi3.SchemaError
		if !errors.As(se.Origin, &inner) {
			break
		}
		se = inner
	}
	return se
}

// missingProperty is the first property the failing schema requires that the
// failing object lacks.
func missingProperty(se *openapi3.SchemaError) (string, bool) {
	obj, ok := se.Value.(map[string]any)
	if !ok || se.Schema == nil {
		return "", false
	}
	for _, name := range se.Schema.Required {
		if _, ok := obj[name]; !ok {
			return name, true
		}
	}
	return "", false
}

// unknownProperty is the first property, in sorted order, of the failing object
// that the failing schema does not define.
func unknownProperty(se *openapi3.SchemaError) (string, bool) {
	obj, ok := se.Value.(map[string]any)
	if !ok || se.Schema == nil {
		return "", false
	}
	for _, name := range slices.Sorted(maps.Keys(obj)) {
		if _, ok := se.Schema.Properties[name]; !ok {
			return name, true
		}
	}
	return "", false
}

// pointer renders a JSON pointer (RFC 6901) from its unescaped tokens.
func pointer(tokens []string) string {
	var b strings.Builder
	for _, t := range tokens {
		b.WriteByte('/')
		b.WriteString(strings.NewReplacer("~", "~0", "/", "~1").Replace(t))
	}
	return b.String()
}

// paramDetail names the parameter the generated code could not bind, and
// nothing else: the generated messages can quote the value.
func paramDetail(err error) string {
	var (
		required  *RequiredParamError
		header    *RequiredHeaderError
		format    *InvalidParamFormatError
		tooMany   *TooManyValuesForParamError
		unmarshal *UnmarshalingParamError
		cookie    *UnescapedCookieParamError
	)
	switch {
	case errors.As(err, &required):
		return "missing parameter " + required.ParamName
	case errors.As(err, &header):
		return "missing parameter " + header.ParamName
	case errors.As(err, &format):
		return "invalid parameter " + format.ParamName
	case errors.As(err, &tooMany):
		return "invalid parameter " + tooMany.ParamName
	case errors.As(err, &unmarshal):
		return "invalid parameter " + unmarshal.ParamName
	case errors.As(err, &cookie):
		return "invalid parameter " + cookie.ParamName
	}
	return "invalid parameters"
}
