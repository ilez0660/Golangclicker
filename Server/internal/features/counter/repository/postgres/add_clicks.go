package counter_postgres

import (
	"context"
	"fmt"
)

func (r *CounterRepository) SetCounter(
	ctx context.Context,
	userID int,
	click int64,
) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		UPDATE clicker.clicks
		SET click = $2
		WHERE user_id = $1;
	`

	tag, err := r.pool.Exec(ctx, query, userID, click)
	if err != nil {
		return fmt.Errorf("set counter: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("counter not found for user %d", userID)
	}

	return nil
}