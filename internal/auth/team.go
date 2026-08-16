package auth

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// UpdateTeamName renames the team identified by teamID.
func UpdateTeamName(ctx context.Context, pool *pgxpool.Pool, teamID, newName string) error {
	_, err := pool.Exec(ctx, `UPDATE teams SET name = $1 WHERE id = $2`, newName, teamID)
	if err != nil {
		return fmt.Errorf("failed to update team name: %w", err)
	}
	return nil
}
