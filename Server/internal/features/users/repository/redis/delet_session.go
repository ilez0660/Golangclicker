package users_repository_redis

import (
	"context"
	"fmt"
)

func (r *SessionRepository) DeleteUserSession(
	ctx context.Context,
	usersSession string,
) error {
	ctx, cancel := context.WithTimeout(ctx, r.client.OpTimeout())
	defer cancel()

	err := r.client.Del(ctx, usersSession).Err()
	if err != nil {
		return fmt.Errorf("delete session %q: %w", usersSession, err)
	}

	return nil
}
