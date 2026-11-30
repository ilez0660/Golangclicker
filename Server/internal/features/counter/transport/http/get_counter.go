package counter_transport_http

import (
	"net/http"

	core_errors "github.com/ilez0660/Golangclicker/Server/internal/core/errors"
	core_logger "github.com/ilez0660/Golangclicker/Server/internal/core/logger"
	core_http_response "github.com/ilez0660/Golangclicker/Server/internal/core/transport/http/response"
)

type GetCounterResponse struct {
	UserID int   `json:"user_id"`
	Click  int64 `json:"click"`
}

func (h *CounterHTTPHandler) GetCounter(rw http.ResponseWriter, r *http.Request) {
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

	counter, err := h.counterService.GetCounterByUserID(ctx, user.ID)
	if err != nil {
		responseHandler.ErrorResponse(err, "get counter")
		return
	}

	response := GetCounterResponse{
		UserID: counter.UserID,
		Click:  counter.Click,
	}

	responseHandler.JSONResponse(response, http.StatusOK)
}