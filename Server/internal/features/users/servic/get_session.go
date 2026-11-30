package users_service

import (
	"context"
	"errors"
	"fmt"

	"github.com/ilez0660/Golangclicker/Server/internal/core/domain"
	core_errors "github.com/ilez0660/Golangclicker/Server/internal/core/errors"
)

func (s *UsersService) GetUserBySession(
	ctx context.Context,
	UsersSession string,
) (domain.User, error) {
	userID, err := s.sessionRepository.GetUserBySession(ctx, UsersSession)
	if err != nil {
		if errors.Is(err, core_errors.ErrNotFound) {
			return domain.User{}, core_errors.ErrUnauthorized
		}
		return domain.User{}, fmt.Errorf("get user by session: %w", err)
	}

	user, err := s.usersRepository.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, core_errors.ErrNotFound) {
			return domain.User{}, core_errors.ErrUnauthorized
		}
		return domain.User{}, fmt.Errorf("get user by id %d: %w", userID, err)
	}

	return user, nil
}
