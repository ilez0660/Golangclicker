package counter_transport_http

import (
	"context"
	"net/http"

	"github.com/ilez0660/Golangclicker/Server/internal/core/domain"
	core_http_server "github.com/ilez0660/Golangclicker/Server/internal/core/transport/http/server"
)

type CounterHTTPHandler struct {
	counterService CounterService
	usersService   UsersService
}

type CounterService interface {
	GetCounterByUserID(ctx context.Context, userID int) (domain.Counter, error)
	SetCounter(ctx context.Context, userID int, click int64) error
}

type UsersService interface {
	GetUserBySession(
		ctx context.Context,
		session string,
	) (domain.User, error)
}

func NewCounterHTTPHandler(
	counterService CounterService,
	usersService UsersService,
) *CounterHTTPHandler {
	return &CounterHTTPHandler{
		counterService: counterService,
		usersService:   usersService,
	}
}

func (h *CounterHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodGet,
			Path:    "/counter",
			Handler: h.GetCounter,
		},
		{
			Method:  http.MethodPost,
			Path:    "/counter",
			Handler: h.SetCounter,
		},
	}
}