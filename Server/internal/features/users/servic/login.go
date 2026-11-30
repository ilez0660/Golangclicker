package users_service

import (
	"context"
	"fmt"

	"github.com/ilez0660/Golangclicker/Server/internal/core/domain"
	"github.com/ilez0660/Golangclicker/Server/internal/features/users/servic/utils"
)

func (s *UsersService) Login(
	ctx context.Context,
	email string,
) (domain.User, string, error) {
	user, err := s.usersRepository.GetUserByEmail(ctx, email)
	if err != nil {
		return domain.User{}, "", fmt.Errorf("get user by email: %w", err)
	}
	for range maxSessionAttempts {
		sessionID, err := utils.NewSessionID()
		if err != nil {
			return domain.User{}, "", fmt.Errorf("generate session ID: %w", err)
		}

		created, err := s.sessionRepository.SetUserSession(
			ctx,
			sessionID,
			user.ID,
			s.sessionTTL,
		)
		if err != nil {
			return domain.User{}, "", fmt.Errorf("create session: %w", err)
		}
		if created {
			return user, sessionID, nil
		}
	}

	return domain.User{}, "", fmt.Errorf("failed to generate unique session ID")
}