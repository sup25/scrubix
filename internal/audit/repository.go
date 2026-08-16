package audit

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	db "github.com/sup25/scrubix/internal/db/generated"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetDashboardStats(ctx context.Context, teamID string) (db.GetDashboardStatsRow, error) {
	// 1. Convert the string teamID to a real UUID structure
	parsedUUID, err := uuid.Parse(teamID)
	if err != nil {
		return db.GetDashboardStatsRow{}, err
	}

	// 2. Wrap it inside a pgtype.UUID structure that sqlc expects
	dbUUID := pgtype.UUID{
		Bytes: parsedUUID,
		Valid: true,
	}

	// 3. Instantiate SQLC's query structure
	q := db.New(r.db)

	// 4. Pass the pgtype.UUID variable instead of parsedUUID
	return q.GetDashboardStats(ctx, dbUUID)
}

func (r *Repository) GetRecentLogs(ctx context.Context, teamID string) ([]db.GetRecentLogsRow, error) {
	parsedUUID, err := uuid.Parse(teamID)
	if err != nil {
		return nil, err
	}

	dbUUID := pgtype.UUID{
		Bytes: parsedUUID,
		Valid: true,
	}

	q := db.New(r.db)
	return q.GetRecentLogs(ctx, dbUUID)
}

// GetLogs returns audit logs for a team, most recent first
func (r *Repository) GetLogs(ctx context.Context, teamID string, limit int) ([]LogEntry, error) {
	rows, err := r.db.Query(ctx, `
		SELECT
			team_id,
			COALESCE(api_key_id::text, ''),
			provider,
			model,
			endpoint,
			COALESCE(request_id, ''),
			pii_detected,
			redacted_fields,
			prompt_tokens,
			completion_tokens,
			total_tokens,
			cost_usd,
			status_code,
			latency_ms,
			COALESCE(error_message, '')
		FROM audit_logs
		WHERE team_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`, teamID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []LogEntry
	for rows.Next() {
		var entry LogEntry
		var redactedJSON []byte

		err := rows.Scan(
			&entry.TeamID,
			&entry.APIKeyID,
			&entry.Provider,
			&entry.Model,
			&entry.Endpoint,
			&entry.RequestID,
			&entry.PIIDetected,
			&redactedJSON,
			&entry.PromptTokens,
			&entry.CompletionTokens,
			&entry.TotalTokens,
			&entry.CostUSD,
			&entry.StatusCode,
			&entry.LatencyMS,
			&entry.ErrorMessage,
		)
		if err != nil {
			return nil, err
		}

		if err := json.Unmarshal(redactedJSON, &entry.RedactedFields); err != nil {
			entry.RedactedFields = make(map[string]int)
		}

		logs = append(logs, entry)
	}

	return logs, rows.Err()
}

func (r *Repository) GetAuditLogs(ctx context.Context, teamID string, limit int) ([]LogEntry, error) {
	rows, err := r.db.Query(ctx, `
        SELECT
            id,                                        
            team_id,                                   
            api_key_id,                               
            COALESCE(provider, ''),                    
            COALESCE(model, ''),                       
            COALESCE(endpoint, ''),                   
            request_id,                                
            pii_detected,                              
            COALESCE(redacted_fields::text, '{}'),     
            COALESCE(prompt_tokens, 0),                
            COALESCE(completion_tokens, 0),            
            COALESCE(total_tokens, 0),                 
            COALESCE(cost_usd, 0)::double precision,   
            COALESCE(status_code, 0),                  
            COALESCE(latency_ms, 0),                   
            COALESCE(error_message, ''),               
            created_at                                 
        FROM audit_logs
    	WHERE team_id = $1::uuid
        ORDER BY created_at DESC
        LIMIT $2
    `, teamID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []LogEntry
	for rows.Next() {
		var entry LogEntry
		var redactedJSON string
		var createdAt time.Time

		// Use pointers for fields that are NULL in database[cite: 1]
		var apiKeyID *string
		var requestID *string

		// 17 variables scanned, mapping 1:1 with the SELECT statement above[cite: 1]
		err := rows.Scan(
			&entry.ID,               // 1. id
			&entry.TeamID,           // 2. team_id[cite: 1]
			&apiKeyID,               // 3. api_key_id (nullable pointer)[cite: 1]
			&entry.Provider,         // 4. provider[cite: 1]
			&entry.Model,            // 5. model[cite: 1]
			&entry.Endpoint,         // 6. endpoint[cite: 1]
			&requestID,              // 7. request_id (nullable pointer)[cite: 1]
			&entry.PIIDetected,      // 8. pii_detected[cite: 1]
			&redactedJSON,           // 9. redacted_fields[cite: 1]
			&entry.PromptTokens,     // 10. prompt_tokens[cite: 1]
			&entry.CompletionTokens, // 11. completion_tokens[cite: 1]
			&entry.TotalTokens,      // 12. total_tokens[cite: 1]
			&entry.CostUSD,          // 13. cost_usd (double precision)[cite: 1]
			&entry.StatusCode,       // 14. status_code[cite: 1]
			&entry.LatencyMS,        // 15. latency_ms[cite: 1]
			&entry.ErrorMessage,     // 16. error_message[cite: 1]
			&createdAt,              // 17. created_at[cite: 1]
		)
		if err != nil {
			return nil, err
		}

		// Safely extract string values from pointer types[cite: 1]
		if apiKeyID != nil {
			entry.APIKeyID = *apiKeyID
		}
		if requestID != nil {
			entry.RequestID = *requestID
		}

		// Parse redacted fields map from database JSON string[cite: 1]
		if err := json.Unmarshal([]byte(redactedJSON), &entry.RedactedFields); err != nil {
			entry.RedactedFields = make(map[string]int)
		}

		entry.CreatedAt = createdAt.Format(time.RFC3339)
		logs = append(logs, entry)
	}

	return logs, rows.Err()
}

type RedactionEvent struct {
	ID          string `json:"id"`
	AuditLogID  string `json:"audit_log_id"`
	FieldType   string `json:"field_type"`
	Occurrences int    `json:"occurrences"`
	Model       string `json:"model"`
	Provider    string `json:"provider"`
	CreatedAt   string `json:"created_at"`
}

func (r *Repository) GetRedactionHistory(ctx context.Context, teamID string, limit int) ([]RedactionEvent, error) {
	rows, err := r.db.Query(ctx, `
		SELECT
			re.id,
			re.audit_log_id,
			re.field_type,
			re.occurrences,
			COALESCE(al.model, ''),
			COALESCE(al.provider, ''),
			re.created_at
		FROM redaction_events re
		JOIN audit_logs al ON al.id = re.audit_log_id
		WHERE al.team_id = $1::uuid
		ORDER BY re.created_at DESC
		LIMIT $2
	`, teamID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []RedactionEvent
	for rows.Next() {
		var e RedactionEvent
		var createdAt time.Time
		err := rows.Scan(
			&e.ID,
			&e.AuditLogID,
			&e.FieldType,
			&e.Occurrences,
			&e.Model,
			&e.Provider,
			&createdAt,
		)
		if err != nil {
			return nil, err
		}
		e.CreatedAt = createdAt.Format(time.RFC3339)
		events = append(events, e)
	}
	return events, rows.Err()
}
