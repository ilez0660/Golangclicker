package counter_postgres

import (
	core_postgres_pool "github.com/ilez0660/Golangclicker/Server/internal/core/repository/postgres/pool"
)

type CounterRepository struct {
	pool core_postgres_pool.Pool
}

func NewCounterRepository(pool core_postgres_pool.Pool) *CounterRepository {
	return &CounterRepository{
		pool: pool,
	}
}