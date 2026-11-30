package users_repository_redis

import (
	core_redis_client "github.com/ilez0660/Golangclicker/Server/internal/core/repository/redis"
)

type SessionRepository struct {
	client core_redis_client.Client
}

func NewRedisRepository(client core_redis_client.Client) *SessionRepository {
	return &SessionRepository{
		client: client,
	}

}
