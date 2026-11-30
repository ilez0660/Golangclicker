package users_transport_http

import (
	"context"
	"net/http"
	"time"

	"github.com/ilez0660/Golangclicker/Server/internal/core/domain"
	core_http_server "github.com/ilez0660/Golangclicker/Server/internal/core/transport/http/server"
)

type UsersHTTPHandler struct {
	usersService UsersService
	sessionTTL   time.Duration
}
type UsersService interface {
	CreateUser(
		ctx context.Context,
		user domain.User,
	) (domain.User, string, error)

	GetUserByID(
		ctx context.Context,
		userID int,
	) (domain.User, error)

	GetUserByEmail(
		ctx context.Context,
		email string,
	) (domain.User, error)

	GetUserBySession(
		ctx context.Context,
		session string,
	) (domain.User, error)

	Login(
		ctx context.Context,
		email string,
	) (domain.User, string, error)

	Logout(
		ctx context.Context,
		sessionID string,
	) error
}

func NewUsersHTTPHandler(
	usersService UsersService,
	sessionTTL time.Duration,
) *UsersHTTPHandler {
	return &UsersHTTPHandler{
		usersService: usersService,
		sessionTTL:   sessionTTL,
	}
}

func (h *UsersHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/users",
			Handler: h.CreateUser,
		},
		{
			Method:  http.MethodGet,
			Path:    "/users/me",
			Handler: h.GetUser,
		},
		{
			Method:  http.MethodPost,
			Path:    "/users/login",
			Handler: h.Login,
		},
		{
			Method:  http.MethodPost,
			Path:    "/users/logout",
			Handler: h.Logout,
		},
	}
}
