package server

import (
	"context"
	"errors"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
)

// TODO(M12): replace stubs with the chat, comments and notifications modules.
var errM12NotImplemented = errors.New("m12: not implemented")

func (handlers) ListConversations(ctx context.Context, request api.ListConversationsRequestObject) (api.ListConversationsResponseObject, error) {
	return nil, errM12NotImplemented
}

func (handlers) ListChatContacts(ctx context.Context, request api.ListChatContactsRequestObject) (api.ListChatContactsResponseObject, error) {
	return nil, errM12NotImplemented
}

func (handlers) OpenDirectConversation(ctx context.Context, request api.OpenDirectConversationRequestObject) (api.OpenDirectConversationResponseObject, error) {
	return nil, errM12NotImplemented
}

func (handlers) GetConversation(ctx context.Context, request api.GetConversationRequestObject) (api.GetConversationResponseObject, error) {
	return nil, errM12NotImplemented
}

func (handlers) ListChatMessages(ctx context.Context, request api.ListChatMessagesRequestObject) (api.ListChatMessagesResponseObject, error) {
	return nil, errM12NotImplemented
}

func (handlers) SendChatMessage(ctx context.Context, request api.SendChatMessageRequestObject) (api.SendChatMessageResponseObject, error) {
	return nil, errM12NotImplemented
}

func (handlers) MarkConversationRead(ctx context.Context, request api.MarkConversationReadRequestObject) (api.MarkConversationReadResponseObject, error) {
	return nil, errM12NotImplemented
}

func (handlers) DeleteChatMessage(ctx context.Context, request api.DeleteChatMessageRequestObject) (api.DeleteChatMessageResponseObject, error) {
	return nil, errM12NotImplemented
}

func (handlers) ListStepComments(ctx context.Context, request api.ListStepCommentsRequestObject) (api.ListStepCommentsResponseObject, error) {
	return nil, errM12NotImplemented
}

func (handlers) CreateStepComment(ctx context.Context, request api.CreateStepCommentRequestObject) (api.CreateStepCommentResponseObject, error) {
	return nil, errM12NotImplemented
}

func (handlers) UpdateStepComment(ctx context.Context, request api.UpdateStepCommentRequestObject) (api.UpdateStepCommentResponseObject, error) {
	return nil, errM12NotImplemented
}

func (handlers) DeleteStepComment(ctx context.Context, request api.DeleteStepCommentRequestObject) (api.DeleteStepCommentResponseObject, error) {
	return nil, errM12NotImplemented
}

func (handlers) ListStepCommentCounts(ctx context.Context, request api.ListStepCommentCountsRequestObject) (api.ListStepCommentCountsResponseObject, error) {
	return nil, errM12NotImplemented
}

func (handlers) ListNotifications(ctx context.Context, request api.ListNotificationsRequestObject) (api.ListNotificationsResponseObject, error) {
	return nil, errM12NotImplemented
}

func (handlers) GetUnreadCounts(ctx context.Context, request api.GetUnreadCountsRequestObject) (api.GetUnreadCountsResponseObject, error) {
	return nil, errM12NotImplemented
}

func (handlers) MarkNotificationsRead(ctx context.Context, request api.MarkNotificationsReadRequestObject) (api.MarkNotificationsReadResponseObject, error) {
	return nil, errM12NotImplemented
}
