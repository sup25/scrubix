// Package testutil provides shared helpers for integration tests that need
// a real Postgres connection.
package testutil

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// NewTestPool connects to TEST_DATABASE_URL and returns a pool for
// integration tests. It skips the calling test cleanly if TEST_DATABASE_URL
// is not set, so `go test ./...` still passes with no infrastructure
// available locally — CI sets the env var and runs against a real Postgres
// service container instead.
func NewTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set, skipping integration test")
	}

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("failed to connect to test database: %v", err)
	}
	if err := pool.Ping(context.Background()); err != nil {
		t.Fatalf("failed to ping test database: %v", err)
	}

	t.Cleanup(pool.Close)
	return pool
}

// NewTestTeam inserts a throwaway team row and returns its ID as a string.
// The row (and anything FK-cascaded from it) is deleted on test cleanup.
func NewTestTeam(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()

	var teamID string
	err := pool.QueryRow(context.Background(),
		`INSERT INTO teams (name) VALUES ($1) RETURNING id`,
		"test-team-"+t.Name(),
	).Scan(&teamID)
	if err != nil {
		t.Fatalf("failed to create test team: %v", err)
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM teams WHERE id = $1`, teamID)
	})

	return teamID
}
