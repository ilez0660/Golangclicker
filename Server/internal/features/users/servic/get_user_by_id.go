package users_service

import (
	"context"

	"github.com/ilez0660/Golangclicker/Server/internal/core/domain"
)

func (s *UsersService) GetUserByID(
	ctx context.Context,
	userID int,
) (domain.User, error) {
	return s.usersRepository.GetUserByID(ctx, userID)
}
