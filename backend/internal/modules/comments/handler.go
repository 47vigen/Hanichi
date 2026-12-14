package comments

import (
	"context"
	"errors"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/auth"
)

type CommentsHandler struct{ svc *Service }

func NewHandler(svc *Service) *CommentsHandler { return &CommentsHandler{svc: svc} }

var (
	unauthorized = api.UnauthorizedJSONResponse{Code: "unauthorized", Message: "ابتدا وارد شوید."}
	invalidBody  = api.BadRequestJSONResponse{Code: "invalid_request", Message: "بدنه‌ی درخواست لازم است."}
)

func responseError(err error) (int, api.Error) {
	var e *commentError
	if errors.As(err, &e) {
		return e.status, api.Error{Code: e.code, Message: e.message}
	}
	return 0, api.Error{}
}

func (h *CommentsHandler) ListStepComments(ctx context.Context, req api.ListStepCommentsRequestObject) (api.ListStepCommentsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListStepComments401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.List(ctx, u.ID, req.StepId)
	if err != nil {
		if status, body := responseError(err); status == 404 {
			return api.ListStepComments404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.ListStepComments200JSONResponse(out), nil
}

func (h *CommentsHandler) CreateStepComment(ctx context.Context, req api.CreateStepCommentRequestObject) (api.CreateStepCommentResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.CreateStepComment401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil {
		return api.CreateStepComment400JSONResponse{BadRequestJSONResponse: invalidBody}, nil
	}
	out, err := h.svc.Create(ctx, u.ID, req.StepId, *req.Body)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case 400:
			return api.CreateStepComment400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse(body)}, nil
		case 404:
			return api.CreateStepComment404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		case 429:
			return api.CreateStepComment429JSONResponse{QuotaExceededJSONResponse: api.QuotaExceededJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.CreateStepComment201JSONResponse(out), nil
}

func (h *CommentsHandler) UpdateStepComment(ctx context.Context, req api.UpdateStepCommentRequestObject) (api.UpdateStepCommentResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.UpdateStepComment401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil {
		return api.UpdateStepComment400JSONResponse{BadRequestJSONResponse: invalidBody}, nil
	}
	out, err := h.svc.Update(ctx, u.ID, req.CommentId, *req.Body)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case 400:
			return api.UpdateStepComment400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse(body)}, nil
		case 403:
			return api.UpdateStepComment403JSONResponse{ForbiddenJSONResponse: api.ForbiddenJSONResponse(body)}, nil
		case 404:
			return api.UpdateStepComment404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.UpdateStepComment200JSONResponse(out), nil
}

func (h *CommentsHandler) DeleteStepComment(ctx context.Context, req api.DeleteStepCommentRequestObject) (api.DeleteStepCommentResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.DeleteStepComment401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if err := h.svc.Delete(ctx, u.ID, req.CommentId); err != nil {
		status, body := responseError(err)
		switch status {
		case 403:
			return api.DeleteStepComment403JSONResponse{ForbiddenJSONResponse: api.ForbiddenJSONResponse(body)}, nil
		case 404:
			return api.DeleteStepComment404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.DeleteStepComment204Response{}, nil
}

func (h *CommentsHandler) ListStepCommentCounts(ctx context.Context, req api.ListStepCommentCountsRequestObject) (api.ListStepCommentCountsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListStepCommentCounts401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Counts(ctx, u.ID, req.ProjectId)
	if err != nil {
		if status, body := responseError(err); status == 404 {
			return api.ListStepCommentCounts404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.ListStepCommentCounts200JSONResponse(out), nil
}
