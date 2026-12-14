package plan

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/auth"
)

type manualPositionKey struct{}

// ManualStepPosition preserves the distinction between an omitted position and an
// explicit null, which the generated PATCH request represents with the same pointer.
func ManualStepPosition(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || !strings.HasPrefix(r.URL.Path, "/api/steps/") {
			next.ServeHTTP(w, r)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "خواندن درخواست ممکن نبود.", http.StatusBadRequest)
			return
		}
		_ = r.Body.Close()
		r.Body = io.NopCloser(bytes.NewReader(body))
		var fields map[string]json.RawMessage
		if json.Unmarshal(body, &fields) == nil {
			if _, ok := fields["afterStepId"]; ok {
				r = r.WithContext(context.WithValue(r.Context(), manualPositionKey{}, true))
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (h *PlanHandler) AddPlanStep(ctx context.Context, req api.AddPlanStepRequestObject) (api.AddPlanStepResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.AddPlanStep401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil {
		return api.AddPlanStep400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{Code: "invalid_request", Message: "بدنه‌ی درخواست لازم است."}}, nil
	}
	out, err := h.svc.AddStep(ctx, u.ID, req.ProjectId, *req.Body)
	if body, ok := errorBody(err, errManualFields, errManualAnchor); ok {
		return api.AddPlanStep400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse(body)}, nil
	}
	if body, ok := errorBody(err, errProject, errPlan); ok {
		return api.AddPlanStep404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
	}
	if body, ok := errorBody(err, errManualNotReady); ok {
		return api.AddPlanStep409JSONResponse(body), nil
	}
	return api.AddPlanStep201JSONResponse(out), err
}

func (h *PlanHandler) UpdatePlanStep(ctx context.Context, req api.UpdatePlanStepRequestObject) (api.UpdatePlanStepResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.UpdatePlanStep401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil {
		return api.UpdatePlanStep400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{Code: "invalid_request", Message: "بدنه‌ی درخواست لازم است."}}, nil
	}
	move, _ := ctx.Value(manualPositionKey{}).(bool)
	out, err := h.svc.UpdateStep(ctx, u.ID, req.StepId, *req.Body, move)
	if body, ok := errorBody(err, errManualFields, errManualAnchor); ok {
		return api.UpdatePlanStep400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse(body)}, nil
	}
	if body, ok := errorBody(err, errStep, errPlan); ok {
		return api.UpdatePlanStep404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
	}
	if body, ok := errorBody(err, errStepDone, errManualNotReady); ok {
		return api.UpdatePlanStep409JSONResponse(body), nil
	}
	return api.UpdatePlanStep200JSONResponse(out), err
}

func (h *PlanHandler) DeletePlanStep(ctx context.Context, req api.DeletePlanStepRequestObject) (api.DeletePlanStepResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.DeletePlanStep401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.DeleteStep(ctx, u.ID, req.StepId)
	if body, ok := errorBody(err, errStep, errPlan); ok {
		return api.DeletePlanStep404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
	}
	if body, ok := errorBody(err, errStepDone, errManualNotReady); ok {
		return api.DeletePlanStep409JSONResponse(body), nil
	}
	return api.DeletePlanStep200JSONResponse(out), err
}
