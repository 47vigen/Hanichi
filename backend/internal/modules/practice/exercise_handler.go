package practice

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/auth"
	"github.com/mahtifarahani/hanichi/backend/internal/practice"
)

func exerciseBadRequest(invalid practice.InvalidInput) api.BadRequestJSONResponse {
	return api.BadRequestJSONResponse{Code: "invalid_request", Message: invalid.Error()}
}

func (h *PracticeHandler) GetTaskExercise(ctx context.Context, req api.GetTaskExerciseRequestObject) (api.GetTaskExerciseResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetTaskExercise401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.TaskExercise(ctx, u.ID, req.TaskId)
	switch {
	case errors.Is(err, pgx.ErrNoRows) || errors.Is(err, wrongTaskKind):
		return api.GetTaskExercise404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case err != nil:
		return nil, err
	default:
		return api.GetTaskExercise200JSONResponse(out), nil
	}
}

func (h *PracticeHandler) GenerateTaskExercise(ctx context.Context, req api.GenerateTaskExerciseRequestObject) (api.GenerateTaskExerciseResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GenerateTaskExercise401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.GenerateTaskExercise(ctx, u.ID, req.TaskId)
	var invalid practice.InvalidInput
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return api.GenerateTaskExercise404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case errors.As(err, &invalid):
		return api.GenerateTaskExercise400JSONResponse{BadRequestJSONResponse: exerciseBadRequest(invalid)}, nil
	case errors.Is(err, ai.ErrNotConfigured):
		return api.GenerateTaskExercise409JSONResponse(notConfigured), nil
	case errors.Is(err, errGroupPending):
		return api.GenerateTaskExercise409JSONResponse(api.Error{Code: "group_content_pending", Message: "این تمرین را سازندهٔ گروه هنوز نساخته است."}), nil
	case errors.Is(err, ai.ErrQuotaExceeded):
		return api.GenerateTaskExercise429JSONResponse{QuotaExceededJSONResponse: quotaExceeded}, nil
	case err != nil:
		return nil, err
	default:
		return api.GenerateTaskExercise202JSONResponse(out), nil
	}
}

func (h *PracticeHandler) ListExercises(ctx context.Context, req api.ListExercisesRequestObject) (api.ListExercisesResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListExercises401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.ListExercises(ctx, u.ID, req.ProjectId)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return api.ListExercises404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case err != nil:
		return nil, err
	default:
		return api.ListExercises200JSONResponse(out), nil
	}
}

func (h *PracticeHandler) CreateExercise(ctx context.Context, req api.CreateExerciseRequestObject) (api.CreateExerciseResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.CreateExercise401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.CreateExercise(ctx, u.ID, req.ProjectId, *req.Body)
	var invalid practice.InvalidInput
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return api.CreateExercise404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case errors.As(err, &invalid):
		return api.CreateExercise400JSONResponse{BadRequestJSONResponse: exerciseBadRequest(invalid)}, nil
	case errors.Is(err, ai.ErrNotConfigured):
		return api.CreateExercise409JSONResponse(notConfigured), nil
	case errors.Is(err, ai.ErrQuotaExceeded):
		return api.CreateExercise429JSONResponse{QuotaExceededJSONResponse: quotaExceeded}, nil
	case err != nil:
		return nil, err
	default:
		return api.CreateExercise202JSONResponse(out), nil
	}
}

func (h *PracticeHandler) GetExercise(ctx context.Context, req api.GetExerciseRequestObject) (api.GetExerciseResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetExercise401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Exercise(ctx, u.ID, req.ExerciseId)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return api.GetExercise404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case err != nil:
		return nil, err
	default:
		return api.GetExercise200JSONResponse(out), nil
	}
}

func (h *PracticeHandler) DeleteExercise(ctx context.Context, req api.DeleteExerciseRequestObject) (api.DeleteExerciseResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.DeleteExercise401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	err := h.svc.DeleteExercise(ctx, u.ID, req.ExerciseId)
	var invalid practice.InvalidInput
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return api.DeleteExercise404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case errors.As(err, &invalid):
		return api.DeleteExercise400JSONResponse{BadRequestJSONResponse: exerciseBadRequest(invalid)}, nil
	case err != nil:
		return nil, err
	default:
		return api.DeleteExercise204Response{}, nil
	}
}

func (h *PracticeHandler) RevealSolution(ctx context.Context, req api.RevealSolutionRequestObject) (api.RevealSolutionResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.RevealSolution401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.RevealSolution(ctx, u.ID, req.ExerciseId)
	var invalid practice.InvalidInput
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return api.RevealSolution404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case errors.As(err, &invalid):
		return api.RevealSolution400JSONResponse{BadRequestJSONResponse: exerciseBadRequest(invalid)}, nil
	case err != nil:
		return nil, err
	default:
		return api.RevealSolution200JSONResponse(out), nil
	}
}

func (h *PracticeHandler) ListSubmissions(ctx context.Context, req api.ListSubmissionsRequestObject) (api.ListSubmissionsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListSubmissions401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.ListSubmissions(ctx, u.ID, req.ExerciseId)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return api.ListSubmissions404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case err != nil:
		return nil, err
	default:
		return api.ListSubmissions200JSONResponse(out), nil
	}
}

func (h *PracticeHandler) SubmitCode(ctx context.Context, req api.SubmitCodeRequestObject) (api.SubmitCodeResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.SubmitCode401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.SubmitCode(ctx, u.ID, req.ExerciseId, *req.Body)
	var invalid practice.InvalidInput
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return api.SubmitCode404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case errors.As(err, &invalid):
		return api.SubmitCode400JSONResponse{BadRequestJSONResponse: exerciseBadRequest(invalid)}, nil
	case errors.Is(err, ai.ErrNotConfigured):
		return api.SubmitCode409JSONResponse(notConfigured), nil
	case errors.Is(err, ai.ErrQuotaExceeded):
		return api.SubmitCode429JSONResponse{QuotaExceededJSONResponse: quotaExceeded}, nil
	case err != nil:
		return nil, err
	default:
		return api.SubmitCode202JSONResponse(out), nil
	}
}

func (h *PracticeHandler) GetSubmission(ctx context.Context, req api.GetSubmissionRequestObject) (api.GetSubmissionResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetSubmission401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Submission(ctx, u.ID, req.SubmissionId)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return api.GetSubmission404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case err != nil:
		return nil, err
	default:
		return api.GetSubmission200JSONResponse(out), nil
	}
}
