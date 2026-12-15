package auth

import (
	"context"
	"errors"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
)

// AuthHandler implements the auth operations of api.StrictServerInterface.
type AuthHandler struct {
	svc     *Service
	cookies Cookies
}

func NewHandler(svc *Service, cookies Cookies) *AuthHandler {
	return &AuthHandler{svc: svc, cookies: cookies}
}

func toAPI(u User) api.User {
	return api.User{Id: u.ID, Email: openapi_types.Email(u.Email), Name: u.Name, CreatedAt: u.CreatedAt, OnboardedAt: u.OnboardedAt, AvatarKey: u.AvatarKey}
}

func (h *AuthHandler) Register(ctx context.Context, req api.RegisterRequestObject) (api.RegisterResponseObject, error) {
	code := ""
	if req.Body.InviteCode != nil {
		code = *req.Body.InviteCode
	}
	if !inviteCodeOK(code) {
		return api.Register403JSONResponse{Code: "invalid_invite_code", Message: "ثبت‌نام فعلاً فقط با کد دعوت ممکن است و این کد درست نیست."}, nil
	}
	u, token, err := h.svc.Register(ctx, string(req.Body.Email), req.Body.Name, req.Body.Password)
	switch {
	case errors.Is(err, ErrEmailTaken):
		return api.Register409JSONResponse{Code: "email_taken", Message: "این ایمیل قبلاً ثبت شده است."}, nil
	case errors.Is(err, ErrInvalidEmail):
		return api.Register400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{Code: "invalid_email", Message: "ایمیل معتبر نیست."}}, nil
	case err != nil:
		return nil, err
	}
	cookie := h.cookies.set(token)
	return api.Register201JSONResponse{Body: toAPI(u), Headers: api.Register201ResponseHeaders{SetCookie: &cookie}}, nil
}

func (h *AuthHandler) Login(ctx context.Context, req api.LoginRequestObject) (api.LoginResponseObject, error) {
	u, token, err := h.svc.Login(ctx, string(req.Body.Email), req.Body.Password)
	if errors.Is(err, ErrInvalidCredentials) {
		return api.Login401JSONResponse{UnauthorizedJSONResponse: api.UnauthorizedJSONResponse{Code: "invalid_credentials", Message: "ایمیل یا رمز عبور اشتباه است."}}, nil
	}
	if err != nil {
		return nil, err
	}
	cookie := h.cookies.set(token)
	return api.Login200JSONResponse{Body: toAPI(u), Headers: api.Login200ResponseHeaders{SetCookie: &cookie}}, nil
}

func (h *AuthHandler) Logout(ctx context.Context, _ api.LogoutRequestObject) (api.LogoutResponseObject, error) {
	if err := h.svc.Logout(ctx, currentToken(ctx)); err != nil {
		return nil, err
	}
	cookie := h.cookies.clear()
	return api.Logout204Response{Headers: api.Logout204ResponseHeaders{SetCookie: &cookie}}, nil
}

func (h *AuthHandler) GetMe(ctx context.Context, _ api.GetMeRequestObject) (api.GetMeResponseObject, error) {
	u, ok := CurrentUser(ctx)
	if !ok {
		return api.GetMe401JSONResponse{UnauthorizedJSONResponse: api.UnauthorizedJSONResponse{Code: "unauthorized", Message: "ابتدا وارد شوید."}}, nil
	}
	return api.GetMe200JSONResponse(toAPI(u)), nil
}
