package users_service

import (
	"context"
	"fmt"
)

func (s *UsersService) Logout(ctx context.Context, sessionID string) error {
	if err := s.sessionRepository.DeleteUserSession(ctx, sessionID); err != nil {
		return fmt.Errorf("delete user session: %w", err)
	}

	return nil
}
