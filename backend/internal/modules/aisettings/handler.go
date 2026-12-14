// Package aisettings exposes the AI catalog, per-tier model settings, connection tests, and coach personas.
package aisettings

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/auth"
)

const (
	testPrompt    = "Reply with the single word: ok"
	testMaxTokens = 32
	testTimeout   = 20 * time.Second
)

// AISettingsHandler implements the AI operations of api.StrictServerInterface.
type AISettingsHandler struct {
	svc      *ai.Service
	personas *ai.PersonaService
	log      *slog.Logger
}

func NewHandler(svc *ai.Service, personas *ai.PersonaService, log *slog.Logger) *AISettingsHandler {
	return &AISettingsHandler{svc: svc, personas: personas, log: log}
}

var unauthorized = api.UnauthorizedJSONResponse{Code: "unauthorized", Message: "ابتدا وارد شوید."}

func toAPI(e ai.Effective) api.AiTierSetting {
	out := api.AiTierSetting{Tier: api.AiTier(e.Tier), Source: api.AiSettingSource(e.Source), UpdatedAt: e.UpdatedAt}
	if e.Source == ai.SourceNone {
		return out
	}
	provider := api.AiProvider(e.Kind)
	out.Provider, out.Model = &provider, &e.Model
	if e.Source == ai.SourceUser {
		// The server default's endpoint is deployment detail and stays private.
		if e.BaseURL != "" {
			out.BaseUrl = &e.BaseURL
		}
		out.KeyHint = &e.KeyHint
	}
	if e.Quota != nil {
		out.Quota = &api.AiQuota{DailyLimit: e.Quota.Limit, UsedToday: e.Quota.Used}
	}
	return out
}

func (h *AISettingsHandler) GetAiCatalog(ctx context.Context, _ api.GetAiCatalogRequestObject) (api.GetAiCatalogResponseObject, error) {
	if _, ok := auth.CurrentUser(ctx); !ok {
		return api.GetAiCatalog401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out := api.AiCatalog{Providers: make([]api.AiCatalogProvider, 0, len(ai.Catalog))}
	for _, p := range ai.Catalog {
		ap := api.AiCatalogProvider{
			Id: api.AiProvider(p.ID), Name: p.Name, RequiresBaseUrl: p.RequiresBaseURL,
			Models: make([]api.AiCatalogModel, 0, len(p.Models)),
		}
		if p.KeyURL != "" {
			ap.KeyUrl = &p.KeyURL
		}
		for _, m := range p.Models {
			tiers := make([]api.AiTier, len(m.Tiers))
			for i, t := range m.Tiers {
				tiers[i] = api.AiTier(t)
			}
			ap.Models = append(ap.Models, api.AiCatalogModel{Id: m.ID, Label: m.Label, RecommendedTiers: tiers})
		}
		out.Providers = append(out.Providers, ap)
	}
	return api.GetAiCatalog200JSONResponse(out), nil
}

func (h *AISettingsHandler) GetAiSettings(ctx context.Context, _ api.GetAiSettingsRequestObject) (api.GetAiSettingsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetAiSettings401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	effs, err := h.svc.Settings(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	out := api.AiSettings{Tiers: make([]api.AiTierSetting, len(effs))}
	for i, e := range effs {
		out.Tiers[i] = toAPI(e)
	}
	return api.GetAiSettings200JSONResponse(out), nil
}

func (h *AISettingsHandler) PutAiTierSetting(ctx context.Context, req api.PutAiTierSettingRequestObject) (api.PutAiTierSettingResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.PutAiTierSetting401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	eff, err := h.svc.Save(ctx, u.ID, ai.Tier(req.Tier), ai.SaveInput{
		Kind: ai.Kind(req.Body.Provider), Model: req.Body.Model, BaseURL: req.Body.BaseUrl, APIKey: req.Body.ApiKey,
	})
	var ve *ai.ValidationError
	if errors.As(err, &ve) {
		return api.PutAiTierSetting400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{Code: "invalid_ai_setting", Message: ve.Message}}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.PutAiTierSetting200JSONResponse(toAPI(eff)), nil
}

func (h *AISettingsHandler) DeleteAiTierSetting(ctx context.Context, req api.DeleteAiTierSettingRequestObject) (api.DeleteAiTierSettingResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.DeleteAiTierSetting401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if err := h.svc.Delete(ctx, u.ID, ai.Tier(req.Tier)); err != nil {
		return nil, err
	}
	return api.DeleteAiTierSetting204Response{}, nil
}

func (h *AISettingsHandler) TestAiTier(ctx context.Context, req api.TestAiTierRequestObject) (api.TestAiTierResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.TestAiTier401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, testTimeout)
	defer cancel()

	start := time.Now()
	_, err := h.svc.Complete(ctx, u.ID, ai.Tier(req.Tier), ai.Request{Interactive: true, User: testPrompt, MaxTokens: testMaxTokens})
	latency := int(time.Since(start).Milliseconds())

	var failure *ai.Failure
	var awaiting *ai.ErrAwaitingAgent
	switch {
	case errors.As(err, &awaiting):
		return awaitingAgentResponse{}, nil
	case err == nil:
		msg := "اتصال برقرار است."
		return api.TestAiTier200JSONResponse{Ok: true, LatencyMs: latency, Message: &msg}, nil
	case errors.Is(err, ai.ErrNotConfigured):
		msg := "برای این سطح هنوز کلیدی تنظیم نشده است؛ کلید API خودتان را وارد کنید."
		return api.TestAiTier200JSONResponse{Ok: false, LatencyMs: 0, Message: &msg}, nil
	case errors.Is(err, ai.ErrQuotaExceeded):
		return api.TestAiTier429JSONResponse{QuotaExceededJSONResponse: api.QuotaExceededJSONResponse{
			Code: "quota_exceeded", Message: "سهمیه‌ی رایگان امروز برای این سطح تمام شده است؛ کلید API خودتان را وارد کنید یا فردا دوباره تلاش کنید.",
		}}, nil
	case errors.As(err, &failure):
		// Only the coarse cause is logged: provider error text may echo request details.
		h.log.WarnContext(ctx, "ai test failed", "tier", req.Tier, "kind", failure.Kind, "status", failure.Status)
		return api.TestAiTier200JSONResponse{Ok: false, LatencyMs: latency, Message: &failure.Message}, nil
	}
	return nil, err
}

type awaitingAgentResponse struct{}

func (awaitingAgentResponse) VisitTestAiTierResponse(w http.ResponseWriter) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	return json.NewEncoder(w).Encode(api.Error{Code: "awaiting_agent", Message: ai.AwaitingAgentMessage})
}
