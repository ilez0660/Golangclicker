package counter_transport_http

import (
	"net/http"

	core_errors "github.com/ilez0660/Golangclicker/Server/internal/core/errors"
	core_logger "github.com/ilez0660/Golangclicker/Server/internal/core/logger"
	core_http_request "github.com/ilez0660/Golangclicker/Server/internal/core/transport/http/request"
	core_http_response "github.com/ilez0660/Golangclicker/Server/internal/core/transport/http/response"
)

type SetCounterRequest struct {
	Click int64 `json:"click" validate:"gte=0"`
}

func (h *CounterHTTPHandler) SetCounter(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(logger, rw)

	cookie, err := r.Cookie("session_id")
	if err != nil {
		responseHandler.ErrorResponse(core_errors.ErrUnauthorized, "get session cookie")
		return
	}

	user, err := h.usersService.GetUserBySession(ctx, cookie.Value)
	if err != nil {
		responseHandler.ErrorResponse(err, "get user by session")
		return
	}

	var request SetCounterRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "decode and validate request")
		return
	}

	if err := h.counterService.SetCounter(ctx, user.ID, request.Click); err != nil {
		responseHandler.ErrorResponse(err, "set counter")
		return
	}

	rw.WriteHeader(http.StatusNoContent)
}