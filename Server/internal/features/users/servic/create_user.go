package users_service

import (
	"context"
	"fmt"

	"github.com/ilez0660/Golangclicker/Server/internal/core/domain"
	"github.com/ilez0660/Golangclicker/Server/internal/features/users/servic/utils"
)

const maxSessionAttempts = 5

func (s *UsersService) CreateUser(
	ctx context.Context,
	user domain.User,
) (domain.User, string, error) {
	if err := user.Validate(); err != nil {
		return domain.User{}, "", fmt.Errorf("validate user domain: %w", err)
	}

	user, err := s.usersRepository.CreateUser(ctx, user)
	if err != nil {
		return domain.User{}, "", fmt.Errorf("create user: %w", err)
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
