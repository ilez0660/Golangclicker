package users_transport_http

import (
	"errors"
	"net/http"

	core_errors "github.com/ilez0660/Golangclicker/Server/internal/core/errors"
	core_logger "github.com/ilez0660/Golangclicker/Server/internal/core/logger"

	core_http_request "github.com/ilez0660/Golangclicker/Server/internal/core/transport/http/request"
	core_http_response "github.com/ilez0660/Golangclicker/Server/internal/core/transport/http/response"
)

type LoginRequest struct {
	Email string `json:"email" validate:"required,email"`
}

func (h *UsersHTTPHandler) Login(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	var request LoginRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate HTTP request")
		return
	}

	userDomain, sessionID, err := h.usersService.Login(ctx, request.Email)
	if err != nil {
		if errors.Is(err, core_errors.ErrNotFound) {
			responseHandler.JSONResponse(
				map[string]string{"error": "пользователь не найден"},
				http.StatusUnauthorized,
			)
			return
		}

		responseHandler.ErrorResponse(err, "failed to login")
		return
	}

	http.SetCookie(rw, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	})
	response := dtoFromDomain(userDomain)
	responseHandler.JSONResponse(response, http.StatusOK)
}
