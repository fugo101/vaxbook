// Package httpapi is the HTTP layer of the user API (`/api/v1`). It implements the
// interface generated from contracts/openapi.yaml and only translates between HTTP
// and the domain modules; business rules live in the modules.
package httpapi

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/fugo101/vaxbook/apps/api/internal/consent"
	"github.com/fugo101/vaxbook/apps/api/internal/identity"
	"github.com/fugo101/vaxbook/apps/api/internal/platform/problem"
	"github.com/fugo101/vaxbook/apps/api/internal/profiles"
)

// SessionCookie is the session cookie name. The __Host- prefix forces Secure,
// Path=/ and no Domain, so sibling apps on the same parent domain cannot set or
// overwrite it (ADR-0011).
const SessionCookie = "__Host-session"

// server implements StrictServerInterface.
type server struct {
	identity *identity.Service
	consent  *consent.Service
	profiles *profiles.Service
}

var _ StrictServerInterface = (*server)(nil)

func (s *server) RequestOtp(ctx context.Context, req RequestOtpRequestObject) (RequestOtpResponseObject, error) {
	err := s.identity.RequestOTP(ctx, req.Body.Email)
	var tooSoon *identity.ResendTooSoonError
	switch {
	case err == nil:
		return RequestOtp202Response{}, nil
	case errors.Is(err, identity.ErrInvalidEmail):
		return RequestOtp400ApplicationProblemPlusJSONResponse{
			BadRequestApplicationProblemPlusJSONResponse: BadRequestApplicationProblemPlusJSONResponse(toProblem(http.StatusBadRequest, "invalid email address")),
		}, nil
	case errors.As(err, &tooSoon):
		secs := int(math.Ceil(tooSoon.RetryAfter.Seconds()))
		return RequestOtp429ApplicationProblemPlusJSONResponse{
			TooManyRequestsApplicationProblemPlusJSONResponse: TooManyRequestsApplicationProblemPlusJSONResponse{
				Body:    toProblem(http.StatusTooManyRequests, "a code was sent recently; wait before asking for another"),
				Headers: TooManyRequestsResponseHeaders{RetryAfter: &secs},
			},
		}, nil
	default:
		return nil, err
	}
}

func (s *server) VerifyOtp(ctx context.Context, req VerifyOtpRequestObject) (VerifyOtpResponseObject, error) {
	acc, token, err := s.identity.VerifyOTP(ctx, req.Body.Email, req.Body.Code)
	if errors.Is(err, identity.ErrInvalidCode) {
		return VerifyOtp400ApplicationProblemPlusJSONResponse{
			BadRequestApplicationProblemPlusJSONResponse: BadRequestApplicationProblemPlusJSONResponse(toProblem(http.StatusBadRequest, "the code is wrong or has expired")),
		}, nil
	}
	if err != nil {
		return nil, err
	}
	state, err := s.consent.State(ctx, acc.ID)
	if err != nil {
		return nil, err
	}
	cookie := sessionCookie(token, identity.SessionIdleTTL)
	return VerifyOtp200JSONResponse{
		Body:    toMe(acc, state),
		Headers: VerifyOtp200ResponseHeaders{SetCookie: &cookie},
	}, nil
}

func (s *server) Logout(ctx context.Context, _ LogoutRequestObject) (LogoutResponseObject, error) {
	a := authFrom(ctx)
	if err := s.identity.Logout(ctx, a.token); err != nil {
		return nil, err
	}
	cleared := sessionCookie("", -1)
	return Logout204Response{Headers: Logout204ResponseHeaders{SetCookie: &cleared}}, nil
}

func (s *server) GetRuleSetCurrent(ctx context.Context, _ GetRuleSetCurrentRequestObject) (GetRuleSetCurrentResponseObject, error) {
	rs := ruleSetFrom(ctx)
	// [], never null (SAD §5.8 "Delivery to the browser").
	suspensions := make([]Suspension, 0, len(rs.Suspensions))
	for _, sp := range rs.Suspensions {
		suspensions = append(suspensions, Suspension{Kind: SuspensionKind(sp.Kind), Id: sp.ID})
	}
	return GetRuleSetCurrent200JSONResponse{
		Version:     rs.Version,
		Checksum:    rs.Checksum,
		Url:         rulesPath + ruleFileName(rs.Version),
		Suspensions: suspensions,
	}, nil
}

func (s *server) GetMe(ctx context.Context, _ GetMeRequestObject) (GetMeResponseObject, error) {
	acc := authFrom(ctx).session.Account
	state, err := s.consent.State(ctx, acc.ID)
	if err != nil {
		return nil, err
	}
	return GetMe200JSONResponse(toMe(acc, state)), nil
}

// DeleteMe deletes the account. One another request has deleted since this one
// was authenticated is what the caller asked for, so it is a 204 too.
func (s *server) DeleteMe(ctx context.Context, _ DeleteMeRequestObject) (DeleteMeResponseObject, error) {
	if err := s.identity.DeleteAccount(ctx, authFrom(ctx).session.Account); err != nil && !errors.Is(err, identity.ErrAccountGone) {
		return nil, err
	}
	cleared := sessionCookie("", -1)
	return DeleteMe204Response{Headers: DeleteMe204ResponseHeaders{SetCookie: &cleared}}, nil
}

func (s *server) RecordConsent(ctx context.Context, req RecordConsentRequestObject) (RecordConsentResponseObject, error) {
	accountID := authFrom(ctx).session.Account.ID
	kind := consent.Kind(req.Body.Kind)
	if kind == consent.AdultProfile {
		return s.recordAdultConsent(ctx, accountID, req.Body)
	}
	if req.Body.ProfileId != nil {
		return RecordConsent400ApplicationProblemPlusJSONResponse{
			BadRequestApplicationProblemPlusJSONResponse: BadRequestApplicationProblemPlusJSONResponse(toProblem(http.StatusBadRequest, "profile_id is only for adultProfile")),
		}, nil
	}
	var (
		st  consent.KindState
		err error
	)
	switch req.Body.Action {
	case Grant:
		if req.Body.TextVersion == nil { // absent or null
			return RecordConsent400ApplicationProblemPlusJSONResponse{
				BadRequestApplicationProblemPlusJSONResponse: BadRequestApplicationProblemPlusJSONResponse(toProblem(http.StatusBadRequest, "missing field /text_version")),
			}, nil
		}
		st, err = s.consent.Grant(ctx, accountID, kind, *req.Body.TextVersion)
	case Withdraw:
		// text_version is ignored (SAD §6.1 "User data").
		st, err = s.consent.Withdraw(ctx, accountID, kind)
	default:
		return nil, fmt.Errorf("httpapi: consent action %q", req.Body.Action)
	}
	if errors.Is(err, consent.ErrNotCurrentVersion) {
		return RecordConsent400ApplicationProblemPlusJSONResponse{
			BadRequestApplicationProblemPlusJSONResponse: BadRequestApplicationProblemPlusJSONResponse(toProblem(http.StatusBadRequest, "text_version is not the current version")),
		}, nil
	}
	if err != nil {
		return nil, err
	}
	return RecordConsent200JSONResponse(toConsentState(st)), nil
}

// recordAdultConsent grants or withdraws a profile's adultProfile consent
// (F03.5); a withdrawal deletes the profile (F01.5).
func (s *server) recordAdultConsent(ctx context.Context, accountID uuid.UUID, body *RecordConsentJSONRequestBody) (RecordConsentResponseObject, error) {
	bad := func(detail string) (RecordConsentResponseObject, error) {
		return RecordConsent400ApplicationProblemPlusJSONResponse{
			BadRequestApplicationProblemPlusJSONResponse: BadRequestApplicationProblemPlusJSONResponse(toProblem(http.StatusBadRequest, detail)),
		}, nil
	}
	if body.ProfileId == nil {
		return bad("missing field /profile_id")
	}
	grant := body.Action == Grant
	if grant && body.TextVersion == nil {
		return bad("missing field /text_version")
	}
	var version string
	if grant {
		version = *body.TextVersion
	}
	st, err := s.profiles.RecordAdultConsent(ctx, accountID, *body.ProfileId, grant, version)
	switch {
	case errors.Is(err, consent.ErrNotCurrentVersion):
		return bad("text_version is not the current version")
	case errors.Is(err, profiles.ErrNotFound):
		return RecordConsent404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse: NotFoundApplicationProblemPlusJSONResponse(toProblem(http.StatusNotFound, notFoundDetail)),
		}, nil
	case err != nil:
		return nil, err
	}
	return RecordConsent200JSONResponse(toConsentState(st)), nil
}

func (s *server) AcceptDisclaimer(ctx context.Context, req AcceptDisclaimerRequestObject) (AcceptDisclaimerResponseObject, error) {
	st, err := s.consent.AcceptDisclaimer(ctx, authFrom(ctx).session.Account.ID, req.Body.Version)
	if errors.Is(err, consent.ErrNotCurrentVersion) {
		return AcceptDisclaimer400ApplicationProblemPlusJSONResponse{
			BadRequestApplicationProblemPlusJSONResponse: BadRequestApplicationProblemPlusJSONResponse(toProblem(http.StatusBadRequest, "version is not the current version")),
		}, nil
	}
	if err != nil {
		return nil, err
	}
	return AcceptDisclaimer200JSONResponse(toDisclaimerState(st)), nil
}

// sessionCookie renders the Set-Cookie value. A negative maxAge deletes the cookie.
func sessionCookie(token string, maxAge time.Duration) string {
	c := &http.Cookie{
		Name:     SessionCookie,
		Value:    token,
		Path:     "/",
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
	if maxAge < 0 {
		c.MaxAge = -1
	} else {
		c.MaxAge = int(maxAge.Seconds())
	}
	return c.String()
}

func toMe(a identity.Account, st consent.State) Me {
	consents := make([]ConsentState, 0, len(st.Consents))
	for _, c := range st.Consents {
		consents = append(consents, toConsentState(c))
	}
	return Me{
		Id:         a.ID,
		Email:      openapi_types.Email(a.Email),
		CreatedAt:  a.CreatedAt.UTC(),
		Consents:   consents,
		Disclaimer: toDisclaimerState(st.Disclaimer),
	}
}

func toConsentState(c consent.KindState) ConsentState {
	out := ConsentState{Kind: ConsentKind(c.Kind), Granted: c.Granted, CurrentTextVersion: c.CurrentTextVersion}
	if !c.At.IsZero() {
		at := c.At.UTC()
		out.At = &at
		out.TextVersion = &c.TextVersion
	}
	return out
}

func toDisclaimerState(d consent.DisclaimerState) DisclaimerState {
	out := DisclaimerState{CurrentVersion: d.CurrentVersion}
	if d.AcceptedVersion != "" {
		out.AcceptedVersion = &d.AcceptedVersion
	}
	return out
}

func toProblem(status int, detail string) Problem {
	p := problem.New(status, detail)
	return Problem{Type: p.Type, Title: p.Title, Status: p.Status, Detail: &p.Detail}
}
