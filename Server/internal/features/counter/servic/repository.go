package counter_servic

import (
	"context"

	"github.com/ilez0660/Golangclicker/Server/internal/core/domain"
)

type CounterRepository interface {
	GetCounterByUserID(ctx context.Context, userID int) (domain.Counter, error)
	SetCounter(ctx context.Context, userID int, click int64) error
}