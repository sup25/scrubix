package auth

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type LoginInput struct {
	Email    string
	Password string
}

type LoginResult struct {
	UserID   string
	TeamID   string
	TeamName string
	Role     string
	Email    string
}

// AuthenticateUser looks up a user by email and verifies their password.
// Returns a generic error for both "not found" and "wrong password" so we
// never leak which one it was (standard practice — avoids email enumeration).
func AuthenticateUser(ctx context.Context, pool *pgxpool.Pool, input LoginInput) (*LoginResult, error) {
	var userID, teamID, teamName, role, passwordHash string

	err := pool.QueryRow(ctx, `
        SELECT u.id, u.team_id, t.name, u.role, u.password_hash
        FROM users u
        JOIN teams t ON t.id = u.team_id
        WHERE u.email = $1`,
		input.Email,
	).Scan(&userID, &teamID, &teamName, &role, &passwordHash)

	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("invalid email or password")
	}
	if err != nil {
		return nil, fmt.Errorf("login query failed: %w", err)
	}

	if !CheckPassword(input.Password, passwordHash) {
		return nil, fmt.Errorf("invalid email or password")
	}

	return &LoginResult{
		UserID:   userID,
		TeamID:   teamID,
		TeamName: teamName,
		Role:     role,
		Email:    input.Email,
	}, nil
}
