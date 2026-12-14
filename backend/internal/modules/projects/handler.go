package projects

import (
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/mahtifarahani/hanichishi/backend/internal/api"
	"github.com/mahtifarahani/hanichishi/backend/internal/filestore"
	"github.com/mahtifarahani/hanichishi/backend/internal/modules/auth"
)

// ProjectsHandler implements the project, source and document operations of api.StrictServerInterface.
type ProjectsHandler struct {
	svc *Service
}

func NewHandler(svc *Service) *ProjectsHandler { return &ProjectsHandler{svc: svc} }

// MaxUploadBody bounds the whole multipart request of a PDF upload: the file plus form overhead.
const MaxUploadBody = filestore.MaxPDFBytes + 2<<20

var (
	unauthorized = api.UnauthorizedJSONResponse{Code: "unauthorized", Message: "ابتدا وارد شوید."}
	noProject    = api.NotFoundJSONResponse{Code: "project_not_found", Message: "پروژه پیدا نشد."}
	noSource     = api.NotFoundJSONResponse{Code: "source_not_found", Message: "منبع پیدا نشد."}
	noDocument   = api.NotFoundJSONResponse{Code: "document_not_found", Message: "سند پیدا نشد."}
)

func badRequest(err error) api.BadRequestJSONResponse {
	var ve *ValidationError
	if errors.As(err, &ve) {
		return api.BadRequestJSONResponse{Code: ve.Code, Message: ve.Message}
	}
	return api.BadRequestJSONResponse{Code: "invalid_request", Message: "درخواست معتبر نیست."}
}

func isValidation(err error) bool {
	var ve *ValidationError
	return errors.As(err, &ve)
}

func (h *ProjectsHandler) ListProjects(ctx context.Context, _ api.ListProjectsRequestObject) (api.ListProjectsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListProjects401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.List(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	return api.ListProjects200JSONResponse(out), nil
}

func (h *ProjectsHandler) CreateProject(ctx context.Context, req api.CreateProjectRequestObject) (api.CreateProjectResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.CreateProject401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	p, err := h.svc.Create(ctx, u.ID, req.Body.Goal)
	switch {
	case isValidation(err):
		return api.CreateProject400JSONResponse{BadRequestJSONResponse: badRequest(err)}, nil
	case err != nil:
		return nil, err
	}
	return api.CreateProject201JSONResponse(p), nil
}

func (h *ProjectsHandler) GetProject(ctx context.Context, req api.GetProjectRequestObject) (api.GetProjectResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetProject401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	p, err := h.svc.Get(ctx, u.ID, req.ProjectId)
	switch {
	case errors.Is(err, ErrNotFound):
		return api.GetProject404JSONResponse{NotFoundJSONResponse: noProject}, nil
	case err != nil:
		return nil, err
	}
	return api.GetProject200JSONResponse(p), nil
}

func (h *ProjectsHandler) UpdateProject(ctx context.Context, req api.UpdateProjectRequestObject) (api.UpdateProjectResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.UpdateProject401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	p, err := h.svc.Update(ctx, u.ID, req.ProjectId, req.Body.Title, req.Body.Goal)
	switch {
	case errors.Is(err, ErrNotFound):
		return api.UpdateProject404JSONResponse{NotFoundJSONResponse: noProject}, nil
	case isValidation(err):
		return api.UpdateProject400JSONResponse{BadRequestJSONResponse: badRequest(err)}, nil
	case err != nil:
		return nil, err
	}
	return api.UpdateProject200JSONResponse(p), nil
}

func (h *ProjectsHandler) DeleteProject(ctx context.Context, req api.DeleteProjectRequestObject) (api.DeleteProjectResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.DeleteProject401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	switch err := h.svc.Delete(ctx, u.ID, req.ProjectId); {
	case errors.Is(err, ErrNotFound):
		return api.DeleteProject404JSONResponse{NotFoundJSONResponse: noProject}, nil
	case err != nil:
		return nil, err
	}
	return api.DeleteProject204Response{}, nil
}

func (h *ProjectsHandler) DiscoverSources(ctx context.Context, req api.DiscoverSourcesRequestObject) (api.DiscoverSourcesResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.DiscoverSources401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	in := api.DiscoverSourcesInput{}
	if req.Body != nil {
		in = *req.Body
	}
	result, err := h.svc.DiscoverSources(ctx, u.ID, in)
	switch {
	case isValidation(err):
		return api.DiscoverSources400JSONResponse{BadRequestJSONResponse: badRequest(err)}, nil
	case errors.Is(err, ErrNotFound):
		return api.DiscoverSources404JSONResponse{NotFoundJSONResponse: noProject}, nil
	case err != nil:
		return nil, err
	}
	return api.DiscoverSources200JSONResponse(result), nil
}

func (h *ProjectsHandler) AddSource(ctx context.Context, req api.AddSourceRequestObject) (api.AddSourceResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.AddSource401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	src, err := h.svc.AddSource(ctx, u.ID, req.ProjectId, *req.Body)
	switch {
	case errors.Is(err, ErrNotFound):
		return api.AddSource404JSONResponse{NotFoundJSONResponse: noProject}, nil
	case isValidation(err):
		return api.AddSource400JSONResponse{BadRequestJSONResponse: badRequest(err)}, nil
	case err != nil:
		return nil, err
	}
	return api.AddSource201JSONResponse(src), nil
}

// UploadPdfSource streams the file part to disk. The OpenAPI request validator skips this
// route (see server.go), so nothing here is held in memory beyond small buffers.
func (h *ProjectsHandler) UploadPdfSource(ctx context.Context, req api.UploadPdfSourceRequestObject) (api.UploadPdfSourceResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.UploadPdfSource401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if err := h.svc.ProjectExists(ctx, u.ID, req.ProjectId); errors.Is(err, ErrNotFound) {
		return api.UploadPdfSource404JSONResponse{NotFoundJSONResponse: noProject}, nil
	} else if err != nil {
		return nil, err
	}

	up, err := h.svc.readUpload(u.ID, req.Body)
	var maxBytes *http.MaxBytesError
	switch {
	case errors.Is(err, filestore.ErrTooLarge), errors.As(err, &maxBytes):
		return api.UploadPdfSource413JSONResponse{Code: "file_too_large", Message: "حجم فایل نباید از ۵۰ مگابایت بیشتر باشد."}, nil
	case errors.Is(err, filestore.ErrNotPDF):
		return api.UploadPdfSource400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{Code: "invalid_pdf", Message: "فایل باید PDF باشد."}}, nil
	case errors.Is(err, errNoFile):
		return api.UploadPdfSource400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{Code: "invalid_pdf", Message: "فایل PDF ارسال نشده است."}}, nil
	case errors.Is(err, errBadUpload):
		return api.UploadPdfSource400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{Code: "invalid_request", Message: "درخواست آپلود معتبر نیست."}}, nil
	case err != nil:
		return nil, err
	}

	src, err := h.svc.AddPDF(ctx, u.ID, req.ProjectId, up.title, up.rel)
	if err != nil {
		h.svc.removeFiles([]string{up.rel})
		if errors.Is(err, ErrNotFound) {
			return api.UploadPdfSource404JSONResponse{NotFoundJSONResponse: noProject}, nil
		}
		return nil, err
	}
	return api.UploadPdfSource201JSONResponse(src), nil
}

var (
	errNoFile    = errors.New("projects: upload has no file part")
	errBadUpload = errors.New("projects: malformed upload")
)

type upload struct{ title, rel string }

const maxFormValue = 1 << 10

// readUpload walks the multipart parts once: the "title" field is read (it is tiny), the
// "file" part is streamed to disk through filestore.Store.
func (s *Service) readUpload(userID uuid.UUID, mr *multipart.Reader) (upload, error) {
	if mr == nil {
		return upload{}, errBadUpload
	}
	var up upload
	var title, filename string
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			s.discard(up.rel)
			var maxBytes *http.MaxBytesError
			if errors.As(err, &maxBytes) {
				return upload{}, err
			}
			return upload{}, errBadUpload
		}
		switch part.FormName() {
		case "title":
			b, _ := io.ReadAll(io.LimitReader(part, maxFormValue))
			title = oneLine(string(b))
		case "file":
			if up.rel != "" {
				s.discard(up.rel)
				return upload{}, errBadUpload
			}
			filename = part.FileName()
			if up.rel, err = s.uploads.SavePDF(userID, part); err != nil {
				return upload{}, err
			}
		default:
			_, _ = io.Copy(io.Discard, io.LimitReader(part, maxFormValue))
		}
	}
	if up.rel == "" {
		return upload{}, errNoFile
	}
	up.title = title
	if up.title == "" {
		up.title = PDFSourceTitle(filename)
	}
	return up, nil
}

func (s *Service) discard(rel string) {
	if rel != "" {
		s.removeFiles([]string{rel})
	}
}

func (h *ProjectsHandler) DeleteSource(ctx context.Context, req api.DeleteSourceRequestObject) (api.DeleteSourceResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.DeleteSource401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	switch err := h.svc.DeleteSource(ctx, u.ID, req.ProjectId, req.SourceId); {
	case errors.Is(err, ErrNotFound):
		return api.DeleteSource404JSONResponse{NotFoundJSONResponse: noSource}, nil
	case err != nil:
		return nil, err
	}
	return api.DeleteSource204Response{}, nil
}

func (h *ProjectsHandler) RetrySource(ctx context.Context, req api.RetrySourceRequestObject) (api.RetrySourceResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.RetrySource401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	src, err := h.svc.RetrySource(ctx, u.ID, req.ProjectId, req.SourceId)
	switch {
	case errors.Is(err, ErrNotFound):
		return api.RetrySource404JSONResponse{NotFoundJSONResponse: noSource}, nil
	case errors.Is(err, ErrNotFailed):
		return api.RetrySource409JSONResponse{Code: "source_not_failed", Message: "فقط منبع‌های ناموفق دوباره امتحان می‌شوند."}, nil
	case err != nil:
		return nil, err
	}
	return api.RetrySource200JSONResponse(src), nil
}

func (h *ProjectsHandler) ListDocuments(ctx context.Context, req api.ListDocumentsRequestObject) (api.ListDocumentsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListDocuments401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	docs, err := h.svc.ListDocuments(ctx, u.ID, req.ProjectId)
	switch {
	case errors.Is(err, ErrNotFound):
		return api.ListDocuments404JSONResponse{NotFoundJSONResponse: noProject}, nil
	case err != nil:
		return nil, err
	}
	return api.ListDocuments200JSONResponse(docs), nil
}

func (h *ProjectsHandler) GetDocument(ctx context.Context, req api.GetDocumentRequestObject) (api.GetDocumentResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetDocument401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	doc, err := h.svc.GetDocument(ctx, u.ID, req.DocumentId)
	switch {
	case errors.Is(err, ErrNotFound):
		return api.GetDocument404JSONResponse{NotFoundJSONResponse: noDocument}, nil
	case err != nil:
		return nil, err
	}
	return api.GetDocument200JSONResponse(doc), nil
}

// IsPDFUpload reports whether r is the multipart PDF upload route, which bypasses the
// OpenAPI request validator so the file is never read into memory by it.
func IsPDFUpload(r *http.Request) bool {
	if r.Method != http.MethodPost {
		return false
	}
	p := strings.TrimSuffix(r.URL.Path, "/")
	rest, ok := strings.CutPrefix(p, "/api/projects/")
	if !ok {
		return false
	}
	id, tail, ok := strings.Cut(rest, "/")
	return ok && id != "" && !strings.Contains(id, "/") && tail == "sources/pdf"
}
