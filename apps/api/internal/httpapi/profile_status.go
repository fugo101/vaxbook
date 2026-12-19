package httpapi

import (
	"context"
	"net/http"
)

func (s *server) PutPregnancy(ctx context.Context, req PutPregnancyRequestObject) (PutPregnancyResponseObject, error) {
	out, created, err := s.profiles.PutPregnancy(ctx, ruleSetFrom(ctx).Engine, authFrom(ctx).session.Account.ID, req.ProfileId, req.Body.Status, req.Body.DueDate)
	if err != nil {
		switch status, pr := profileProblem(err); status {
		case http.StatusBadRequest:
			return PutPregnancy400ApplicationProblemPlusJSONResponse{BadRequestApplicationProblemPlusJSONResponse: BadRequestApplicationProblemPlusJSONResponse(pr)}, nil
		case http.StatusForbidden:
			return PutPregnancy403ApplicationProblemPlusJSONResponse{ForbiddenApplicationProblemPlusJSONResponse: ForbiddenApplicationProblemPlusJSONResponse(pr)}, nil
		case http.StatusNotFound:
			return PutPregnancy404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: NotFoundApplicationProblemPlusJSONResponse(pr)}, nil
		}
		return nil, err
	}
	if created {
		return PutPregnancy201JSONResponse(out), nil
	}
	return PutPregnancy200JSONResponse(out), nil
}

func (s *server) DeletePregnancy(ctx context.Context, req DeletePregnancyRequestObject) (DeletePregnancyResponseObject, error) {
	if err := s.profiles.DeletePregnancy(ctx, authFrom(ctx).session.Account.ID, req.ProfileId); err != nil {
		switch status, pr := profileProblem(err); status {
		case http.StatusForbidden:
			return DeletePregnancy403ApplicationProblemPlusJSONResponse{ForbiddenApplicationProblemPlusJSONResponse: ForbiddenApplicationProblemPlusJSONResponse(pr)}, nil
		case http.StatusNotFound:
			return DeletePregnancy404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: NotFoundApplicationProblemPlusJSONResponse(pr)}, nil
		}
		return nil, err
	}
	return DeletePregnancy204Response{}, nil
}

func (s *server) PutDeclaration(ctx context.Context, req PutDeclarationRequestObject) (PutDeclarationResponseObject, error) {
	out, created, err := s.profiles.PutDeclaration(ctx, ruleSetFrom(ctx).Engine, authFrom(ctx).session.Account.ID, req.ProfileId, req.DiseaseId, req.Body.Kind, req.Body.Until)
	if err != nil {
		switch status, pr := profileProblem(err); status {
		case http.StatusBadRequest:
			return PutDeclaration400ApplicationProblemPlusJSONResponse{BadRequestApplicationProblemPlusJSONResponse: BadRequestApplicationProblemPlusJSONResponse(pr)}, nil
		case http.StatusForbidden:
			return PutDeclaration403ApplicationProblemPlusJSONResponse{ForbiddenApplicationProblemPlusJSONResponse: ForbiddenApplicationProblemPlusJSONResponse(pr)}, nil
		case http.StatusNotFound:
			return PutDeclaration404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: NotFoundApplicationProblemPlusJSONResponse(pr)}, nil
		}
		return nil, err
	}
	if created {
		return PutDeclaration201JSONResponse(out), nil
	}
	return PutDeclaration200JSONResponse(out), nil
}

func (s *server) DeleteDeclaration(ctx context.Context, req DeleteDeclarationRequestObject) (DeleteDeclarationResponseObject, error) {
	if err := s.profiles.DeleteDeclaration(ctx, authFrom(ctx).session.Account.ID, req.ProfileId, req.DiseaseId); err != nil {
		switch status, pr := profileProblem(err); status {
		case http.StatusForbidden:
			return DeleteDeclaration403ApplicationProblemPlusJSONResponse{ForbiddenApplicationProblemPlusJSONResponse: ForbiddenApplicationProblemPlusJSONResponse(pr)}, nil
		case http.StatusNotFound:
			return DeleteDeclaration404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: NotFoundApplicationProblemPlusJSONResponse(pr)}, nil
		}
		return nil, err
	}
	return DeleteDeclaration204Response{}, nil
}
