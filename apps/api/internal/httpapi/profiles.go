package httpapi

import (
	"context"
	"errors"
	"net/http"

	"github.com/fugo101/vaxbook/apps/api/internal/consent"
	"github.com/fugo101/vaxbook/apps/api/internal/profiles"
)

// The profile and dose record operations (issue #106). Each takes the rule
// set apiHeaders read for the request, so the engine that checks a write is
// the one X-RuleSet-Version names (Q288).

// notFoundDetail is the detail of every 404 of a profile or dose record: one
// that is not the caller's gets the answer of a missing one (SAD §9).
const notFoundDetail = "not found"

// profileProblem is the status and problem of an error of package profiles
// that the caller caused, or 0 for any other error (a server error).
func profileProblem(err error) (int, Problem) {
	var invalid *profiles.ProblemError
	detail := ""
	status := http.StatusBadRequest
	switch {
	case errors.As(err, &invalid):
		detail = invalid.Error()
	case errors.Is(err, profiles.ErrInvalidID):
		detail = "invalid field /id"
	case errors.Is(err, profiles.ErrAdultConsentMissing):
		detail = "missing field /text_version"
	case errors.Is(err, consent.ErrNotCurrentVersion):
		detail = "text_version is not the current version"
	case errors.Is(err, profiles.ErrNoConsent):
		status, detail = http.StatusForbidden, "the storeHealthData consent is not granted"
	case errors.Is(err, profiles.ErrNotFound):
		status, detail = http.StatusNotFound, notFoundDetail
	case errors.Is(err, profiles.ErrIDExists):
		status, detail = http.StatusConflict, "the id already exists"
	case errors.Is(err, profiles.ErrSelfExists):
		status, detail = http.StatusConflict, "the account already has a self profile"
	default:
		return 0, Problem{}
	}
	return status, toProblem(status, detail)
}

func (s *server) ListProfiles(ctx context.Context, _ ListProfilesRequestObject) (ListProfilesResponseObject, error) {
	ps, err := s.profiles.List(ctx, authFrom(ctx).session.Account.ID)
	if err != nil {
		return nil, err
	}
	out := make(ListProfiles200JSONResponse, 0, len(ps))
	for _, p := range ps {
		out = append(out, toProfile(p))
	}
	return out, nil
}

func (s *server) CreateProfile(ctx context.Context, req CreateProfileRequestObject) (CreateProfileResponseObject, error) {
	b := req.Body
	in := profiles.ProfileInput{Nickname: b.Nickname, Birth: b.Birth, Sex: b.Sex, HistoryStatus: b.HistoryStatus, AdultConsentVersion: deref(b.TextVersion)}
	p, err := s.profiles.Create(ctx, ruleSetFrom(ctx).Engine, authFrom(ctx).session.Account.ID, b.Id, deref(b.IsSelf), in)
	if err != nil {
		switch status, pr := profileProblem(err); status {
		case http.StatusBadRequest:
			return CreateProfile400ApplicationProblemPlusJSONResponse{BadRequestApplicationProblemPlusJSONResponse: BadRequestApplicationProblemPlusJSONResponse(pr)}, nil
		case http.StatusForbidden:
			return CreateProfile403ApplicationProblemPlusJSONResponse{ForbiddenApplicationProblemPlusJSONResponse: ForbiddenApplicationProblemPlusJSONResponse(pr)}, nil
		case http.StatusConflict:
			return CreateProfile409ApplicationProblemPlusJSONResponse{ConflictApplicationProblemPlusJSONResponse: ConflictApplicationProblemPlusJSONResponse(pr)}, nil
		}
		return nil, err
	}
	return CreateProfile201JSONResponse(toProfile(p)), nil
}

func (s *server) GetProfile(ctx context.Context, req GetProfileRequestObject) (GetProfileResponseObject, error) {
	p, err := s.profiles.Get(ctx, authFrom(ctx).session.Account.ID, req.ProfileId)
	if err != nil {
		if status, pr := profileProblem(err); status == http.StatusNotFound {
			return GetProfile404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: NotFoundApplicationProblemPlusJSONResponse(pr)}, nil
		}
		return nil, err
	}
	return GetProfile200JSONResponse(toProfile(p)), nil
}

func (s *server) UpdateProfile(ctx context.Context, req UpdateProfileRequestObject) (UpdateProfileResponseObject, error) {
	b := req.Body
	in := profiles.ProfileInput{Nickname: b.Nickname, Birth: b.Birth, Sex: b.Sex, HistoryStatus: b.HistoryStatus, AdultConsentVersion: deref(b.TextVersion)}
	p, err := s.profiles.Update(ctx, ruleSetFrom(ctx).Engine, authFrom(ctx).session.Account.ID, req.ProfileId, in)
	if err != nil {
		switch status, pr := profileProblem(err); status {
		case http.StatusBadRequest:
			return UpdateProfile400ApplicationProblemPlusJSONResponse{BadRequestApplicationProblemPlusJSONResponse: BadRequestApplicationProblemPlusJSONResponse(pr)}, nil
		case http.StatusForbidden:
			return UpdateProfile403ApplicationProblemPlusJSONResponse{ForbiddenApplicationProblemPlusJSONResponse: ForbiddenApplicationProblemPlusJSONResponse(pr)}, nil
		case http.StatusNotFound:
			return UpdateProfile404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: NotFoundApplicationProblemPlusJSONResponse(pr)}, nil
		}
		return nil, err
	}
	return UpdateProfile200JSONResponse(toProfile(p)), nil
}

func (s *server) DeleteProfile(ctx context.Context, req DeleteProfileRequestObject) (DeleteProfileResponseObject, error) {
	if err := s.profiles.Delete(ctx, authFrom(ctx).session.Account.ID, req.ProfileId); err != nil {
		switch status, pr := profileProblem(err); status {
		case http.StatusForbidden:
			return DeleteProfile403ApplicationProblemPlusJSONResponse{ForbiddenApplicationProblemPlusJSONResponse: ForbiddenApplicationProblemPlusJSONResponse(pr)}, nil
		case http.StatusNotFound:
			return DeleteProfile404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: NotFoundApplicationProblemPlusJSONResponse(pr)}, nil
		}
		return nil, err
	}
	return DeleteProfile204Response{}, nil
}

func (s *server) GetProfileBundle(ctx context.Context, req GetProfileBundleRequestObject) (GetProfileBundleResponseObject, error) {
	b, err := s.profiles.Bundle(ctx, authFrom(ctx).session.Account.ID, req.ProfileId)
	if err != nil {
		if status, pr := profileProblem(err); status == http.StatusNotFound {
			return GetProfileBundle404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: NotFoundApplicationProblemPlusJSONResponse(pr)}, nil
		}
		return nil, err
	}
	return GetProfileBundle200JSONResponse(b), nil
}

func (s *server) ListDoses(ctx context.Context, req ListDosesRequestObject) (ListDosesResponseObject, error) {
	ds, err := s.profiles.Doses(ctx, authFrom(ctx).session.Account.ID, req.ProfileId)
	if err != nil {
		if status, pr := profileProblem(err); status == http.StatusNotFound {
			return ListDoses404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: NotFoundApplicationProblemPlusJSONResponse(pr)}, nil
		}
		return nil, err
	}
	out := make(ListDoses200JSONResponse, 0, len(ds))
	for _, d := range ds {
		out = append(out, toDose(d))
	}
	return out, nil
}

func (s *server) CreateDose(ctx context.Context, req CreateDoseRequestObject) (CreateDoseResponseObject, error) {
	b := req.Body
	in := profiles.DoseInput{Diseases: b.Diseases, Product: b.Product, FreeProduct: b.FreeProduct, Date: b.Date, DoseNumbers: deref(b.DoseNumbers), Place: b.Place, Lot: b.Lot, Note: b.Note}
	d, err := s.profiles.CreateDose(ctx, ruleSetFrom(ctx).Engine, authFrom(ctx).session.Account.ID, req.ProfileId, b.Id, in)
	if err != nil {
		switch status, pr := profileProblem(err); status {
		case http.StatusBadRequest:
			return CreateDose400ApplicationProblemPlusJSONResponse{BadRequestApplicationProblemPlusJSONResponse: BadRequestApplicationProblemPlusJSONResponse(pr)}, nil
		case http.StatusForbidden:
			return CreateDose403ApplicationProblemPlusJSONResponse{ForbiddenApplicationProblemPlusJSONResponse: ForbiddenApplicationProblemPlusJSONResponse(pr)}, nil
		case http.StatusNotFound:
			return CreateDose404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: NotFoundApplicationProblemPlusJSONResponse(pr)}, nil
		case http.StatusConflict:
			return CreateDose409ApplicationProblemPlusJSONResponse{ConflictApplicationProblemPlusJSONResponse: ConflictApplicationProblemPlusJSONResponse(pr)}, nil
		}
		return nil, err
	}
	return CreateDose201JSONResponse(toDose(d)), nil
}

func (s *server) UpdateDose(ctx context.Context, req UpdateDoseRequestObject) (UpdateDoseResponseObject, error) {
	b := req.Body
	in := profiles.DoseInput{Diseases: b.Diseases, Product: b.Product, FreeProduct: b.FreeProduct, Date: b.Date, DoseNumbers: deref(b.DoseNumbers), Place: b.Place, Lot: b.Lot, Note: b.Note}
	d, err := s.profiles.UpdateDose(ctx, ruleSetFrom(ctx).Engine, authFrom(ctx).session.Account.ID, req.ProfileId, req.DoseId, in)
	if err != nil {
		switch status, pr := profileProblem(err); status {
		case http.StatusBadRequest:
			return UpdateDose400ApplicationProblemPlusJSONResponse{BadRequestApplicationProblemPlusJSONResponse: BadRequestApplicationProblemPlusJSONResponse(pr)}, nil
		case http.StatusForbidden:
			return UpdateDose403ApplicationProblemPlusJSONResponse{ForbiddenApplicationProblemPlusJSONResponse: ForbiddenApplicationProblemPlusJSONResponse(pr)}, nil
		case http.StatusNotFound:
			return UpdateDose404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: NotFoundApplicationProblemPlusJSONResponse(pr)}, nil
		}
		return nil, err
	}
	return UpdateDose200JSONResponse(toDose(d)), nil
}

func (s *server) DeleteDose(ctx context.Context, req DeleteDoseRequestObject) (DeleteDoseResponseObject, error) {
	if err := s.profiles.DeleteDose(ctx, authFrom(ctx).session.Account.ID, req.ProfileId, req.DoseId); err != nil {
		switch status, pr := profileProblem(err); status {
		case http.StatusForbidden:
			return DeleteDose403ApplicationProblemPlusJSONResponse{ForbiddenApplicationProblemPlusJSONResponse: ForbiddenApplicationProblemPlusJSONResponse(pr)}, nil
		case http.StatusNotFound:
			return DeleteDose404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: NotFoundApplicationProblemPlusJSONResponse(pr)}, nil
		}
		return nil, err
	}
	return DeleteDose204Response{}, nil
}

func toProfile(p profiles.Profile) Profile {
	return Profile{
		Id:                  p.ID,
		Nickname:            p.Nickname,
		IsSelf:              p.IsSelf,
		NotifyEnabled:       p.NotifyEnabled,
		Birth:               p.Birth,
		Sex:                 p.Sex,
		HistoryStatus:       p.HistoryStatus,
		HistoryStatusAt:     p.HistoryStatusAt,
		AdultProfileConsent: toConsentState(p.AdultConsent),
	}
}

func toDose(d profiles.Dose) Dose {
	out := Dose{
		Id:          d.ID,
		Diseases:    d.Diseases,
		Product:     d.Product,
		FreeProduct: d.FreeProduct,
		Date:        d.Date,
		Place:       d.Place,
		Lot:         d.Lot,
		Note:        d.Note,
	}
	if d.DoseNumbers != nil {
		out.DoseNumbers = &d.DoseNumbers
	}
	return out
}

// deref is *p, or the zero value for nil.
func deref[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}
