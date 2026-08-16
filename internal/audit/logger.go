package audit

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sup25/scrubix/internal/webhook"
)

type LogEntry struct {
	ID               string            `json:"id"`
	TeamID           string            `json:"team_id"`
	APIKeyID         string            `json:"api_key_id"`
	Provider         string            `json:"provider"`
	Model            string            `json:"model"`
	Endpoint         string            `json:"endpoint"`
	RequestID        string            `json:"request_id"`
	PIIDetected      bool              `json:"pii_detected"`
	RedactedFields   map[string]int    `json:"redacted_fields"`
	RuleIDs          map[string]string `json:"-"`
	PromptTokens     int               `json:"prompt_tokens"`
	CompletionTokens int               `json:"completion_tokens"`
	TotalTokens      int               `json:"total_tokens"`
	CostUSD          float64           `json:"cost_usd"`
	StatusCode       int               `json:"status_code"`
	LatencyMS        int64             `json:"latency_ms"`
	ErrorMessage     string            `json:"error_message"`
	CreatedAt        string            `json:"created_at"`
}

type Logger struct {
	db         *pgxpool.Pool
	dispatcher *webhook.Dispatcher
}

func NewLogger(db *pgxpool.Pool, dispatcher *webhook.Dispatcher) *Logger {
	return &Logger{db: db, dispatcher: dispatcher}
}

func (l *Logger) Log(ctx context.Context, entry LogEntry) error {
	redactedJSON, err := json.Marshal(entry.RedactedFields)
	if err != nil {
		return err
	}

	// Use a transaction so the audit_logs row and its redaction_events
	// rows either all succeed or all roll back together.
	tx, err := l.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }() // no-op if Commit succeeds

	var auditLogID string
	err = tx.QueryRow(ctx, `
		INSERT INTO audit_logs (
			team_id,
			api_key_id,
			provider,
			model,
			endpoint,
			request_id,
			pii_detected,
			redacted_fields,
			prompt_tokens,
			completion_tokens,
			total_tokens,
			cost_usd,
			status_code,
			latency_ms,
			error_message,
			created_at
		) VALUES (
			$1::uuid, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16
		)
		RETURNING id`,
		entry.TeamID,
		nullableString(entry.APIKeyID),
		entry.Provider,
		entry.Model,
		entry.Endpoint,
		nullableString(entry.RequestID),
		entry.PIIDetected,
		redactedJSON,
		entry.PromptTokens,
		entry.CompletionTokens,
		entry.TotalTokens,
		entry.CostUSD,
		entry.StatusCode,
		entry.LatencyMS,
		nullableString(entry.ErrorMessage),
		time.Now().UTC(),
	).Scan(&auditLogID)
	if err != nil {
		return err
	}

	// One row per field_type, e.g. {"email": 2, "phone": 1} -> 2 rows
	for fieldType, count := range entry.RedactedFields {
		ruleID := entry.RuleIDs[fieldType]
		_, err = tx.Exec(ctx, `
			INSERT INTO redaction_events (
				audit_log_id,
				field_type,
				occurrences,
				rule_id
			) VALUES (
				$1::uuid, $2, $3, $4::uuid
			)`,
			auditLogID,
			fieldType,
			count,
			nullableString(ruleID),
		)
		if err != nil {
			return err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	if entry.PIIDetected && l.dispatcher != nil {
		l.dispatcher.Dispatch(entry.TeamID, webhook.EventPIIDetected, webhook.Payload{
			EventType:      webhook.EventPIIDetected,
			TeamID:         entry.TeamID,
			AuditLogID:     auditLogID,
			Provider:       entry.Provider,
			Model:          entry.Model,
			RedactedFields: entry.RedactedFields,
			OccurredAt:     time.Now().UTC().Format(time.RFC3339),
		})
	}

	return nil
}

// nullableString returns nil if empty so postgres stores NULL not ""
func nullableString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
