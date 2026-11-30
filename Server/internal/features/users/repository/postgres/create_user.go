package users_repository_postgres

import (
	"context"
	"fmt"

	"github.com/ilez0660/Golangclicker/Server/internal/core/domain"
)

func (r *UsersRepository) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.User{}, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	query := `
		INSERT INTO clicker.users (full_name, email)
		VALUES ($1, $2)
		RETURNING id, version, full_name, email;
	`

	var userModel UserModel

	err = tx.QueryRow(ctx, query, user.FullName, user.Email).Scan(
		&userModel.ID,
		&userModel.Version,
		&userModel.FullName,
		&userModel.Email,
	)
	if err != nil {
		return domain.User{}, fmt.Errorf("create user: %w", err)
	}

	query = `
		INSERT INTO clicker.clicks (user_id, click)
		VALUES ($1, 0);
	`

	_, err = tx.Exec(ctx, query, userModel.ID)
	if err != nil {
		return domain.User{}, fmt.Errorf("create user counter: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.User{}, fmt.Errorf("commit transaction: %w", err)
	}

	userDomain := domain.NewUser(
		userModel.ID,
		userModel.Version,
		userModel.FullName,
		userModel.Email,
	)

	return userDomain, nil
}