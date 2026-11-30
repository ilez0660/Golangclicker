package counter_postgres

import (
	"context"
	"fmt"

	"github.com/ilez0660/Golangclicker/Server/internal/core/domain"
)

func (r *CounterRepository) GetCounterByUserID(
	ctx context.Context,
	userID int,
) (domain.Counter, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		SELECT user_id, click
		FROM clicker.clicks
		WHERE user_id = $1;
	`

	var counter domain.Counter

	err := r.pool.QueryRow(ctx, query, userID).Scan(
		&counter.UserID,
		&counter.Click,
	)
	if err != nil {
		return domain.Counter{}, fmt.Errorf("get counter: %w", err)
	}

	return counter, nil
}
