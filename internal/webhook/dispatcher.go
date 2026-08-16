package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	db "github.com/sup25/scrubix/internal/db/generated"
)

type Dispatcher struct {
	queries *db.Queries
	client  *http.Client
}

func NewDispatcher(pool *pgxpool.Pool) *Dispatcher {
	return &Dispatcher{
		queries: db.New(pool),
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

type Payload struct {
	EventType      string         `json:"event_type"`
	TeamID         string         `json:"team_id"`
	AuditLogID     string         `json:"audit_log_id"`
	Provider       string         `json:"provider"`
	Model          string         `json:"model"`
	RedactedFields map[string]int `json:"redacted_fields"`
	OccurredAt     string         `json:"occurred_at"`
}

var backoffSchedule = []time.Duration{1 * time.Second, 2 * time.Second, 4 * time.Second}

// Dispatch looks up all enabled webhooks for teamID+eventType and delivers
// to each in its own goroutine. Never blocks the caller; never returns an
// error — a webhook failing must never fail the underlying proxy request.
func (d *Dispatcher) Dispatch(teamID, eventType string, payload Payload) {
	go d.fanOut(teamID, eventType, payload)
}

func (d *Dispatcher) fanOut(teamID, eventType string, payload Payload) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var teamUUID pgtype.UUID
	if err := teamUUID.Scan(teamID); err != nil {
		log.Printf("webhook: invalid team_id %s: %v", teamID, err)
		return
	}

	targets, err := d.queries.GetEnabledWebhookAlerts(ctx, db.GetEnabledWebhookAlertsParams{
		TeamID:    teamUUID,
		EventType: eventType,
	})
	if err != nil {
		log.Printf("webhook: failed to look up alerts for team %s: %v", teamID, err)
		return
	}
	if len(targets) == 0 {
		return
	}

	body, err := json.Marshal(payload)
	if err != nil {
		log.Printf("webhook: failed to marshal payload: %v", err)
		return
	}

	var wg sync.WaitGroup
	for _, t := range targets {
		wg.Add(1)
		go func(id, url, secret string) {
			defer wg.Done()
			d.deliverWithRetry(ctx, id, url, secret, eventType, body)
		}(t.ID.String(), t.Url, t.Secret)
	}
	wg.Wait()
}

func (d *Dispatcher) deliverWithRetry(ctx context.Context, alertID, url, secret, eventType string, body []byte) {
	var lastErr error

	for attempt := 0; attempt <= len(backoffSchedule); attempt++ {
		if attempt > 0 {
			select {
			case <-time.After(backoffSchedule[attempt-1]):
			case <-ctx.Done():
				return
			}
		}

		if err := d.deliver(ctx, alertID, url, secret, eventType, body); err != nil {
			lastErr = err
			log.Printf("webhook: attempt %d/%d failed for alert %s: %v", attempt+1, len(backoffSchedule)+1, alertID, err)
			continue
		}
		log.Printf("webhook: alert %s delivered successfully on attempt %d", alertID, attempt+1)
		return

	}

	log.Printf("webhook: giving up on alert %s after %d attempts: %v", alertID, len(backoffSchedule)+1, lastErr)
}

func (d *Dispatcher) deliver(ctx context.Context, alertID, url, secret, eventType string, body []byte) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Scrubix-Event", eventType)
	req.Header.Set("X-Scrubix-Signature", sign(body, secret))

	resp, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 300 {
		return errStatus(resp.StatusCode)
	}
	return nil
}

func sign(body []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

type httpStatusError struct{ code int }

func (e *httpStatusError) Error() string {
	return fmt.Sprintf("received status %d", e.code)
}

func errStatus(code int) error {
	return &httpStatusError{code: code}
}
