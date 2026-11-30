package users_transport_http

import (
	"net/http"

	core_errors "github.com/ilez0660/Golangclicker/Server/internal/core/errors"
	core_logger "github.com/ilez0660/Golangclicker/Server/internal/core/logger"
	core_http_response "github.com/ilez0660/Golangclicker/Server/internal/core/transport/http/response"
)

func (h *UsersHTTPHandler) Logout(rw http.ResponseWriter, r *http.Request) {
	logger := core_logger.FromContext(r.Context())
	responseHandler := core_http_response.NewHTTPResponseHandler(logger, rw)

	cookie, err := r.Cookie("session_id")
	if err != nil {
		responseHandler.ErrorResponse(core_errors.ErrUnauthorized, "get session cookie")
		return
	}

	if err := h.usersService.Logout(r.Context(), cookie.Value); err != nil {
		responseHandler.ErrorResponse(err, "logout user")
		return
	}

	http.SetCookie(rw, &http.Cookie{
		Name:     "session_id",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})

	rw.WriteHeader(http.StatusNoContent)
}
