package notifications

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/auth"
)

type NotificationsHandler struct{ svc *Service }

func NewHandler(svc *Service) *NotificationsHandler { return &NotificationsHandler{svc: svc} }

var unauthorized = api.UnauthorizedJSONResponse{Code: "unauthorized", Message: "ابتدا وارد شوید."}

func (h *NotificationsHandler) ListNotifications(ctx context.Context, req api.ListNotificationsRequestObject) (api.ListNotificationsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListNotifications401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	page, err := h.svc.List(ctx, u.ID, req.Params)
	if err != nil {
		if e, ok := asError(err); ok {
			return listNotificationsBadRequest(api.Error{Code: e.code, Message: e.message}), nil
		}
		return nil, err
	}
	return api.ListNotifications200JSONResponse(page), nil
}

func (h *NotificationsHandler) GetUnreadCounts(ctx context.Context, _ api.GetUnreadCountsRequestObject) (api.GetUnreadCountsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetUnreadCounts401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	counts, err := h.svc.Counts(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	return api.GetUnreadCounts200JSONResponse(counts), nil
}

func (h *NotificationsHandler) MarkNotificationsRead(ctx context.Context, req api.MarkNotificationsReadRequestObject) (api.MarkNotificationsReadResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.MarkNotificationsRead401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil {
		return api.MarkNotificationsRead400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse(api.Error{Code: "invalid_request", Message: "بدنه‌ی درخواست لازم است."})}, nil
	}
	if err := h.svc.MarkRead(ctx, u.ID, *req.Body); err != nil {
		if e, ok := asError(err); ok {
			return api.MarkNotificationsRead400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse(api.Error{Code: e.code, Message: e.message})}, nil
		}
		return nil, err
	}
	return api.MarkNotificationsRead204Response{}, nil
}

// The generated list response has no 400 variant; an invalid cursor needs one.
type listNotificationsBadRequest api.Error

func (r listNotificationsBadRequest) VisitListNotificationsResponse(w http.ResponseWriter) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	return json.NewEncoder(w).Encode(api.Error(r))
}
