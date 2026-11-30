package users_service

import (
	"context"
	"time"

	"github.com/ilez0660/Golangclicker/Server/internal/core/domain"
)

const sessionTTL time.Duration = 24 * time.Hour

type UsersService struct {
	usersRepository   UsersRepository
	sessionRepository SessionRepository
	sessionTTL        time.Duration
}

type UsersRepository interface {
	CreateUser(
		ctx context.Context,
		user domain.User,
	) (domain.User, error)
	GetUserByID(
		ctx context.Context,
		user_id int,
	) (domain.User, error)

	GetUserByEmail(
		ctx context.Context,
		email string,
	) (domain.User, error)
}
type SessionRepository interface {
	GetUserBySession(
		ctx context.Context,
		usersSession string,
	) (int, error)
	SetUserSession(
		ctx context.Context,
		usersSession string,
		userID int,
		ttl time.Duration,
	) (bool, error)
	DeleteUserSession(
		ctx context.Context,
		UsersSession string,
	) error
}

func NewUsersService(
	usersRepository UsersRepository,
	sessionRepository SessionRepository,
	sessionTTL time.Duration,
) *UsersService {
	return &UsersService{
		usersRepository:   usersRepository,
		sessionRepository: sessionRepository,
		sessionTTL:        sessionTTL,
	}
}
