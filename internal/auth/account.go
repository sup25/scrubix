package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrIncorrectPassword is returned by ChangePassword when currentPassword
// does not match the user's stored hash.
var ErrIncorrectPassword = errors.New("current password is incorrect")

// ChangePassword verifies the user's current password and, if correct,
// updates their password_hash to a bcrypt hash of newPassword.
func ChangePassword(ctx context.Context, pool *pgxpool.Pool, userID, currentPassword, newPassword string) error {
	var passwordHash string
	err := pool.QueryRow(ctx, `SELECT password_hash FROM users WHERE id = $1`, userID).Scan(&passwordHash)
	if err == pgx.ErrNoRows {
		return fmt.Errorf("user not found")
	}
	if err != nil {
		return fmt.Errorf("failed to look up user: %w", err)
	}

	if !CheckPassword(currentPassword, passwordHash) {
		return ErrIncorrectPassword
	}

	newHash, err := HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("failed to hash new password: %w", err)
	}

	if _, err := pool.Exec(ctx, `UPDATE users SET password_hash = $1 WHERE id = $2`, newHash, userID); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	return nil
}
