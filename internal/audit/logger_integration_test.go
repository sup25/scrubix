package audit

import (
	"context"
	"testing"

	"github.com/sup25/scrubix/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// This test exercises Logger.Log against a real Postgres connection. It is
// the test that would have caught the missing-comma syntax error in the
// redaction_events INSERT — a mocked query layer would not have.
func TestLogger_Log_PersistsAuditLogAndRedactionEvents(t *testing.T) {
	pool := testutil.NewTestPool(t)
	teamID := testutil.NewTestTeam(t, pool)

	logger := NewLogger(pool, nil) // nil dispatcher: no webhook side effects in this test

	entry := LogEntry{
		TeamID:      teamID,
		Provider:    "groq",
		Model:       "llama-3.1-8b-instant",
		Endpoint:    "/v1/chat/completions",
		PIIDetected: true,
		RedactedFields: map[string]int{
			"email": 2,
			"phone": 1,
		},
		PromptTokens:     10,
		CompletionTokens: 5,
		TotalTokens:      15,
		StatusCode:       200,
		LatencyMS:        123,
	}

	err := logger.Log(context.Background(), entry)
	require.NoError(t, err, "Log must succeed against a real database")

	var auditLogID string
	err = pool.QueryRow(context.Background(),
		`SELECT id FROM audit_logs WHERE team_id = $1::uuid`, teamID,
	).Scan(&auditLogID)
	require.NoError(t, err, "audit_logs row must have been inserted")

	rows, err := pool.Query(context.Background(),
		`SELECT field_type, occurrences FROM redaction_events WHERE audit_log_id = $1::uuid ORDER BY field_type`,
		auditLogID,
	)
	require.NoError(t, err)
	defer rows.Close()

	got := map[string]int{}
	for rows.Next() {
		var fieldType string
		var occurrences int
		require.NoError(t, rows.Scan(&fieldType, &occurrences))
		got[fieldType] = occurrences
	}
	require.NoError(t, rows.Err())

	assert.Equal(t, map[string]int{"email": 2, "phone": 1}, got)
}

func TestLogger_Log_WithNoRedactions_SkipsRedactionEvents(t *testing.T) {
	pool := testutil.NewTestPool(t)
	teamID := testutil.NewTestTeam(t, pool)

	logger := NewLogger(pool, nil)

	err := logger.Log(context.Background(), LogEntry{
		TeamID:      teamID,
		Provider:    "groq",
		Model:       "llama-3.1-8b-instant",
		Endpoint:    "/v1/chat/completions",
		PIIDetected: false,
		StatusCode:  200,
	})
	require.NoError(t, err)

	var count int
	err = pool.QueryRow(context.Background(),
		`SELECT count(*) FROM redaction_events re
		 JOIN audit_logs al ON al.id = re.audit_log_id
		 WHERE al.team_id = $1::uuid`, teamID,
	).Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 0, count)
}
