package users_service

import (
	"context"

	"github.com/ilez0660/Golangclicker/Server/internal/core/domain"
)

func (s *UsersService) GetUserByEmail(
	ctx context.Context,
	email string,
) (domain.User, error) {
	return s.usersRepository.GetUserByEmail(ctx, email)
}
