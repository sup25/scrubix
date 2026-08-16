package auth

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RegisterInput struct {
	Email    string
	Password string
	TeamName string // name for the new team being created
}

type RegisterResult struct {
	UserID   string
	TeamID   string
	TeamName string
	Email    string
	Role     string
}

// RegisterUser creates a new team and a new user belonging to it (Option A: one user = one new team)
func RegisterUser(ctx context.Context, pool *pgxpool.Pool, input RegisterInput) (*RegisterResult, error) {
	hash, err := HashPassword(input.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	teamID := uuid.New()
	_, err = tx.Exec(ctx, `INSERT INTO teams (id, name) VALUES ($1, $2)`, teamID, input.TeamName)
	if err != nil {
		return nil, fmt.Errorf("failed to create team: %w", err)
	}

	userID := uuid.New()
	const defaultRole = "admin" // first user of a new team is its admin
	_, err = tx.Exec(ctx, `
		INSERT INTO users (id, team_id, email, role, password_hash)
		VALUES ($1, $2, $3, $4, $5)`,
		userID, teamID, input.Email, defaultRole, hash,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &RegisterResult{
		UserID:   userID.String(),
		TeamID:   teamID.String(),
		TeamName: input.TeamName,
		Email:    input.Email,
		Role:     defaultRole,
	}, nil
}
