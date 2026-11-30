package core_http_response

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	core_errors "github.com/ilez0660/Golangclicker/Server/internal/core/errors"
	core_logger "github.com/ilez0660/Golangclicker/Server/internal/core/logger"
	"go.uber.org/zap"
)

type HTTPResponseHandler struct {
	log *core_logger.Logger
	rw  http.ResponseWriter
}

func NewHTTPResponseHandler(
	log *core_logger.Logger,
	rw http.ResponseWriter,
) *HTTPResponseHandler {
	return &HTTPResponseHandler{
		log: log,
		rw:  rw,
	}
}

func (h *HTTPResponseHandler) JSONResponse(
	responseBody any,
	statusCode int,
) {
	h.rw.WriteHeader(statusCode)

	if err := json.NewEncoder(h.rw).Encode(responseBody); err != nil {
		h.log.Error("write HTTP response", zap.Error(err))
	}
}

func (h *HTTPResponseHandler) ErrorResponse(err error, msg string) {
	statusCode, logFunc := h.classify(err)

	if logFunc != nil {
		logFunc(msg, zap.Error(err))
	}

	h.errorResponse(statusCode, err, msg)
}

func (h *HTTPResponseHandler) classify(err error) (int, func(string, ...zap.Field)) {
	switch {
	case errors.Is(err, core_errors.ErrUnauthorized):
		return http.StatusUnauthorized, nil
	case errors.Is(err, core_errors.ErrNotFound):
		return http.StatusNotFound, h.log.Debug
	case errors.Is(err, core_errors.ErrInvalidArgument):
		return http.StatusBadRequest, h.log.Warn
	case errors.Is(err, core_errors.ErrConflict):
		return http.StatusConflict, h.log.Warn
	default:
		return http.StatusInternalServerError, h.log.Error
	}
}

func (h *HTTPResponseHandler) PanicResponse(p any, msg string) {
	statusCode := http.StatusInternalServerError
	err := fmt.Errorf("unexpected panic: %v", p)

	h.log.Error(msg, zap.Error(err))
	h.errorResponse(
		statusCode,
		err,
		msg,
	)
}

func (h *HTTPResponseHandler) errorResponse(
	statusCode int,
	err error,
	msg string,
) {

	response := map[string]string{
		"message": msg,
		"error":   err.Error(),
	}

	h.JSONResponse(
		response,
		statusCode,
	)

}
