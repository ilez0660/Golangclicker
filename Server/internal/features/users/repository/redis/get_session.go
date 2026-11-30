package users_repository_redis

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	core_errors "github.com/ilez0660/Golangclicker/Server/internal/core/errors"
	"github.com/redis/go-redis/v9"
)

func (r *SessionRepository) GetUserBySession(ctx context.Context, UsersSession string) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, r.client.OpTimeout())
	defer cancel()

	query, err := r.client.Get(ctx, UsersSession).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return 0, core_errors.ErrNotFound
		}
		return 0, fmt.Errorf("get session %q: %w", UsersSession, err)
	}

	id, err := strconv.Atoi(query)
	if err != nil {
		return 0, fmt.Errorf("invalid session value %q: %w", query, err)
	}

	return id, nil
}
