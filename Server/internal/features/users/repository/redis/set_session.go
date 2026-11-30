package users_repository_redis

import (
	"context"
	"fmt"
	"time"
)

func (r *SessionRepository) SetUserSession(
	ctx context.Context,
	usersSession string,
	userID int,
	ttl time.Duration,
) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, r.client.OpTimeout())
	defer cancel()

	created, err := r.client.SetNX(ctx, usersSession, userID, ttl).Result()
	if err != nil {
		return false, fmt.Errorf("set session %q: %w", usersSession, err)
	}

	return created, nil
}
