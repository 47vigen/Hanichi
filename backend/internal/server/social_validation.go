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
		if opts.MatchedRoute != nil {
			operation := opts.MatchedRoute.Route.Operation
			switch operation.OperationID {
			case "updateMyPublicProfile":
				message = "اطلاعات نمایه معتبر نیست."
			case "createTeam", "updateTeam":
				message = "اطلاعات تیم معتبر نیست."
			default:
				for _, tag := range operation.Tags {
					if tag == "groups" {
						message = "درخواست گروه معتبر نیست."
						break
					}
				}
			}
		}
	}
	writeError(w, status, "invalid_request", message)
}
