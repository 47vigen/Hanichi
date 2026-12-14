package chat

import (
	"context"
	"errors"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/auth"
)

type ChatHandler struct{ svc *Service }

func NewHandler(svc *Service) *ChatHandler { return &ChatHandler{svc: svc} }

var (
	unauthorized = api.UnauthorizedJSONResponse{Code: "unauthorized", Message: "ابتدا وارد شوید."}
	invalidBody  = api.BadRequestJSONResponse{Code: "invalid_request", Message: "بدنه‌ی درخواست لازم است."}
)

func responseError(err error) (int, api.Error) {
	var e *chatError
	if errors.As(err, &e) {
		return e.status, api.Error{Code: e.code, Message: e.message}
	}
	return 0, api.Error{}
}

func (h *ChatHandler) ListConversations(ctx context.Context, _ api.ListConversationsRequestObject) (api.ListConversationsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListConversations401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.ListConversations(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	return api.ListConversations200JSONResponse(out), nil
}

func (h *ChatHandler) ListChatContacts(ctx context.Context, _ api.ListChatContactsRequestObject) (api.ListChatContactsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListChatContacts401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Contacts(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	return api.ListChatContacts200JSONResponse(out), nil
}

func (h *ChatHandler) OpenDirectConversation(ctx context.Context, req api.OpenDirectConversationRequestObject) (api.OpenDirectConversationResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.OpenDirectConversation401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil {
		return api.OpenDirectConversation400JSONResponse{BadRequestJSONResponse: invalidBody}, nil
	}
	out, err := h.svc.OpenDirect(ctx, u.ID, req.Body.UserId)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case 400:
			return api.OpenDirectConversation400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse(body)}, nil
		case 403:
			return api.OpenDirectConversation403JSONResponse{ForbiddenJSONResponse: api.ForbiddenJSONResponse(body)}, nil
		case 404:
			return api.OpenDirectConversation404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.OpenDirectConversation200JSONResponse(out), nil
}

func (h *ChatHandler) GetConversation(ctx context.Context, req api.GetConversationRequestObject) (api.GetConversationResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetConversation401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.GetConversation(ctx, u.ID, req.ConversationId)
	if err != nil {
		if status, body := responseError(err); status == 404 {
			return api.GetConversation404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.GetConversation200JSONResponse(out), nil
}

func (h *ChatHandler) ListChatMessages(ctx context.Context, req api.ListChatMessagesRequestObject) (api.ListChatMessagesResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListChatMessages401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Messages(ctx, u.ID, req.ConversationId, req.Params.Before, req.Params.Limit)
	if err != nil {
		if status, body := responseError(err); status == 404 {
			return api.ListChatMessages404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.ListChatMessages200JSONResponse(out), nil
}

func (h *ChatHandler) SendChatMessage(ctx context.Context, req api.SendChatMessageRequestObject) (api.SendChatMessageResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.SendChatMessage401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil {
		return api.SendChatMessage400JSONResponse{BadRequestJSONResponse: invalidBody}, nil
	}
	out, err := h.svc.Send(ctx, u.ID, req.ConversationId, *req.Body)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case 400:
			return api.SendChatMessage400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse(body)}, nil
		case 403:
			return api.SendChatMessage403JSONResponse{ForbiddenJSONResponse: api.ForbiddenJSONResponse(body)}, nil
		case 404:
			return api.SendChatMessage404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		case 429:
			return api.SendChatMessage429JSONResponse{QuotaExceededJSONResponse: api.QuotaExceededJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.SendChatMessage201JSONResponse(out), nil
}

func (h *ChatHandler) MarkConversationRead(ctx context.Context, req api.MarkConversationReadRequestObject) (api.MarkConversationReadResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.MarkConversationRead401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if err := h.svc.MarkRead(ctx, u.ID, req.ConversationId); err != nil {
		if status, body := responseError(err); status == 404 {
			return api.MarkConversationRead404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.MarkConversationRead204Response{}, nil
}

func (h *ChatHandler) DeleteChatMessage(ctx context.Context, req api.DeleteChatMessageRequestObject) (api.DeleteChatMessageResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.DeleteChatMessage401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if err := h.svc.DeleteMessage(ctx, u.ID, req.MessageId); err != nil {
		status, body := responseError(err)
		switch status {
		case 403:
			return api.DeleteChatMessage403JSONResponse{ForbiddenJSONResponse: api.ForbiddenJSONResponse(body)}, nil
		case 404:
			return api.DeleteChatMessage404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.DeleteChatMessage204Response{}, nil
}
