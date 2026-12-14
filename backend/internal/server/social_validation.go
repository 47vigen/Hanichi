package server

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/getkin/kin-openapi/routers"
	oapimw "github.com/oapi-codegen/nethttp-middleware"
)

func apiValidationError(_ context.Context, err error, w http.ResponseWriter, _ *http.Request, opts oapimw.ErrorHandlerOpts) {
	status, message := opts.StatusCode, err.Error()
	if errors.Is(err, routers.ErrMethodNotAllowed) {
		status = http.StatusMethodNotAllowed
	}
	if status == http.StatusBadRequest {
		message, _, _ = strings.Cut(message, "\n")
		if opts.MatchedRoute != nil && opts.MatchedRoute.Route.Operation.OperationID == "updateMyPublicProfile" {
			message = "اطلاعات نمایه معتبر نیست."
		}
	}
	writeError(w, status, "invalid_request", message)
}
