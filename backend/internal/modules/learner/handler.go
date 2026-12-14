package learner

import (
	"context"

	"github.com/mahtifarahani/hanichishi/backend/internal/api"
	"github.com/mahtifarahani/hanichishi/backend/internal/modules/auth"
)

type LearnerHandler struct{ svc *Service }

func NewHandler(svc *Service) *LearnerHandler { return &LearnerHandler{svc: svc} }

var (
	unauthorized  = api.UnauthorizedJSONResponse{Code: "unauthorized", Message: "ابتدا وارد شوید."}
	notFound      = api.NotFoundJSONResponse{Code: errMissing.code, Message: errMissing.message}
	badRequest    = api.BadRequestJSONResponse{Code: errInvalid.code, Message: errInvalid.message}
	quotaExceeded = api.QuotaExceededJSONResponse{Code: errQuota.code, Message: errQuota.message}
)

func (h *LearnerHandler) GetLearnerMemory(ctx context.Context, req api.GetLearnerMemoryRequestObject) (api.GetLearnerMemoryResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetLearnerMemory401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Memory(ctx, u.ID)
	switch err {
	case nil:
		return api.GetLearnerMemory200JSONResponse(out), nil
	default:
		return nil, err
	}
}

func (h *LearnerHandler) RefreshLearnerMemory(ctx context.Context, req api.RefreshLearnerMemoryRequestObject) (api.RefreshLearnerMemoryResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.RefreshLearnerMemory401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Refresh(ctx, u.ID)
	switch err {
	case nil:
		return api.RefreshLearnerMemory202JSONResponse(out), nil
	case errQuota:
		return api.RefreshLearnerMemory429JSONResponse{QuotaExceededJSONResponse: quotaExceeded}, nil
	case errUpdating, errAI:
		p := err.(*problem)
		return api.RefreshLearnerMemory409JSONResponse{Code: p.code, Message: p.message}, nil
	default:
		return nil, err
	}
}

func (h *LearnerHandler) CreateMemoryItem(ctx context.Context, req api.CreateMemoryItemRequestObject) (api.CreateMemoryItemResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.CreateMemoryItem401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil {
		return api.CreateMemoryItem400JSONResponse{BadRequestJSONResponse: badRequest}, nil
	}
	out, err := h.svc.AddMemoryItem(ctx, u.ID, *req.Body)
	switch err {
	case nil:
		return api.CreateMemoryItem201JSONResponse(out), nil
	case errInvalid:
		return api.CreateMemoryItem400JSONResponse{BadRequestJSONResponse: badRequest}, nil
	case errMissing:
		return api.CreateMemoryItem404JSONResponse{NotFoundJSONResponse: notFound}, nil
	default:
		return nil, err
	}
}

func (h *LearnerHandler) UpdateMemoryItem(ctx context.Context, req api.UpdateMemoryItemRequestObject) (api.UpdateMemoryItemResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.UpdateMemoryItem401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil {
		return api.UpdateMemoryItem400JSONResponse{BadRequestJSONResponse: badRequest}, nil
	}
	out, err := h.svc.EditMemoryItem(ctx, u.ID, req.ItemId, *req.Body)
	switch err {
	case nil:
		return api.UpdateMemoryItem200JSONResponse(out), nil
	case errInvalid:
		return api.UpdateMemoryItem400JSONResponse{BadRequestJSONResponse: badRequest}, nil
	case errMissing:
		return api.UpdateMemoryItem404JSONResponse{NotFoundJSONResponse: notFound}, nil
	default:
		return nil, err
	}
}

func (h *LearnerHandler) DeleteMemoryItem(ctx context.Context, req api.DeleteMemoryItemRequestObject) (api.DeleteMemoryItemResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.DeleteMemoryItem401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	err := h.svc.ForgetMemoryItem(ctx, u.ID, req.ItemId)
	switch err {
	case nil:
		return api.DeleteMemoryItem204Response{}, nil
	case errMissing:
		return api.DeleteMemoryItem404JSONResponse{NotFoundJSONResponse: notFound}, nil
	default:
		return nil, err
	}
}

func (h *LearnerHandler) ListReflections(ctx context.Context, req api.ListReflectionsRequestObject) (api.ListReflectionsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListReflections401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Reflections(ctx, u.ID, req.Params)
	switch err {
	case nil:
		return api.ListReflections200JSONResponse(out), nil
	default:
		return nil, err
	}
}

func (h *LearnerHandler) SaveReflection(ctx context.Context, req api.SaveReflectionRequestObject) (api.SaveReflectionResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.SaveReflection401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil {
		return api.SaveReflection400JSONResponse{BadRequestJSONResponse: badRequest}, nil
	}
	out, err := h.svc.SaveReflection(ctx, u.ID, *req.Body)
	switch err {
	case nil:
		return api.SaveReflection200JSONResponse(out), nil
	case errInvalid:
		return api.SaveReflection400JSONResponse{BadRequestJSONResponse: badRequest}, nil
	case errMissing:
		return api.SaveReflection404JSONResponse{NotFoundJSONResponse: notFound}, nil
	default:
		return nil, err
	}
}

func (h *LearnerHandler) ListPlanReviews(ctx context.Context, req api.ListPlanReviewsRequestObject) (api.ListPlanReviewsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListPlanReviews401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Reviews(ctx, u.ID, &req.ProjectId)
	switch err {
	case nil:
		return api.ListPlanReviews200JSONResponse(out), nil
	case errMissing:
		return api.ListPlanReviews404JSONResponse{NotFoundJSONResponse: notFound}, nil
	default:
		return nil, err
	}
}

func (h *LearnerHandler) CreatePlanReview(ctx context.Context, req api.CreatePlanReviewRequestObject) (api.CreatePlanReviewResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.CreatePlanReview401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.CreateReview(ctx, u.ID, req.ProjectId, false)
	switch err {
	case nil:
		return api.CreatePlanReview202JSONResponse(out), nil
	case errMissing:
		return api.CreatePlanReview404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case errQuota:
		return api.CreatePlanReview429JSONResponse{QuotaExceededJSONResponse: quotaExceeded}, nil
	case errPlanNotReady, errReviewGenerating, errAI:
		p := err.(*problem)
		return api.CreatePlanReview409JSONResponse{Code: p.code, Message: p.message}, nil
	default:
		return nil, err
	}
}

func (h *LearnerHandler) ListPendingPlanReviews(ctx context.Context, req api.ListPendingPlanReviewsRequestObject) (api.ListPendingPlanReviewsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListPendingPlanReviews401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Reviews(ctx, u.ID, nil)
	switch err {
	case nil:
		return api.ListPendingPlanReviews200JSONResponse(out), nil
	default:
		return nil, err
	}
}

func (h *LearnerHandler) GetPlanReview(ctx context.Context, req api.GetPlanReviewRequestObject) (api.GetPlanReviewResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetPlanReview401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Review(ctx, u.ID, req.ReviewId)
	switch err {
	case nil:
		return api.GetPlanReview200JSONResponse(out), nil
	case errMissing:
		return api.GetPlanReview404JSONResponse{NotFoundJSONResponse: notFound}, nil
	default:
		return nil, err
	}
}

func (h *LearnerHandler) ApplyPlanReview(ctx context.Context, req api.ApplyPlanReviewRequestObject) (api.ApplyPlanReviewResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ApplyPlanReview401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil {
		return api.ApplyPlanReview400JSONResponse{BadRequestJSONResponse: badRequest}, nil
	}
	out, err := h.svc.ApplyReview(ctx, u.ID, req.ReviewId, req.Body.ChangeIds)
	switch err {
	case nil:
		return api.ApplyPlanReview200JSONResponse(out), nil
	case errInvalid:
		return api.ApplyPlanReview400JSONResponse{BadRequestJSONResponse: badRequest}, nil
	case errMissing:
		return api.ApplyPlanReview404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case errPlanChanged, errReviewNotReady:
		p := err.(*problem)
		return api.ApplyPlanReview409JSONResponse{Code: p.code, Message: p.message}, nil
	default:
		return nil, err
	}
}

func (h *LearnerHandler) DismissPlanReview(ctx context.Context, req api.DismissPlanReviewRequestObject) (api.DismissPlanReviewResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.DismissPlanReview401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.DismissReview(ctx, u.ID, req.ReviewId)
	switch err {
	case nil:
		return api.DismissPlanReview200JSONResponse(out), nil
	case errMissing:
		return api.DismissPlanReview404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case errReviewNotReady:
		p := err.(*problem)
		return api.DismissPlanReview409JSONResponse{Code: p.code, Message: p.message}, nil
	default:
		return nil, err
	}
}

func (h *LearnerHandler) GetTaskExamples(ctx context.Context, req api.GetTaskExamplesRequestObject) (api.GetTaskExamplesResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetTaskExamples401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Examples(ctx, u.ID, req.TaskId)
	switch err {
	case nil:
		return api.GetTaskExamples200JSONResponse(out), nil
	case errMissing:
		return api.GetTaskExamples404JSONResponse{NotFoundJSONResponse: notFound}, nil
	default:
		return nil, err
	}
}

func (h *LearnerHandler) FindTaskExamples(ctx context.Context, req api.FindTaskExamplesRequestObject) (api.FindTaskExamplesResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.FindTaskExamples401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	var input api.ExampleFindInput
	if req.Body != nil {
		input = *req.Body
	}
	out, err := h.svc.FindExamples(ctx, u.ID, req.TaskId, input)
	switch err {
	case nil:
		return api.FindTaskExamples202JSONResponse(out), nil
	case errMissing:
		return api.FindTaskExamples404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case errQuota:
		return api.FindTaskExamples429JSONResponse{QuotaExceededJSONResponse: quotaExceeded}, nil
	case errExamplesGenerating, errAI:
		p := err.(*problem)
		return api.FindTaskExamples409JSONResponse{Code: p.code, Message: p.message}, nil
	default:
		return nil, err
	}
}

func (h *LearnerHandler) DeleteExample(ctx context.Context, req api.DeleteExampleRequestObject) (api.DeleteExampleResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.DeleteExample401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	err := h.svc.DeleteExample(ctx, u.ID, req.ExampleId)
	switch err {
	case nil:
		return api.DeleteExample204Response{}, nil
	case errMissing:
		return api.DeleteExample404JSONResponse{NotFoundJSONResponse: notFound}, nil
	default:
		return nil, err
	}
}
