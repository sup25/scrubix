package webhook

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSign_MatchesHMACSHA256(t *testing.T) {
	body := []byte(`{"event_type":"pii_detected"}`)
	secret := "test-secret"

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	want := hex.EncodeToString(mac.Sum(nil))

	assert.Equal(t, want, sign(body, secret))
}

func TestSign_DifferentSecretsProduceDifferentSignatures(t *testing.T) {
	body := []byte(`{"event_type":"pii_detected"}`)
	assert.NotEqual(t, sign(body, "secret-a"), sign(body, "secret-b"))
}

func TestDeliverWithRetry_SucceedsAfterTransientFailures(t *testing.T) {
	// Speed up the test — no need to wait on the real 1s/2s/4s schedule.
	origSchedule := backoffSchedule
	backoffSchedule = []time.Duration{5 * time.Millisecond, 5 * time.Millisecond, 5 * time.Millisecond}
	t.Cleanup(func() { backoffSchedule = origSchedule })

	var attempts int32
	secret := "test-secret"
	body := []byte(`{"event_type":"pii_detected"}`)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&attempts, 1)

		gotSig := r.Header.Get("X-Scrubix-Signature")
		assert.Equal(t, sign(body, secret), gotSig)
		assert.Equal(t, "pii_detected", r.Header.Get("X-Scrubix-Event"))

		if n < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	d := &Dispatcher{client: &http.Client{Timeout: 5 * time.Second}}
	d.deliverWithRetry(context.Background(), "alert-1", server.URL, secret, "pii_detected", body)

	assert.Equal(t, int32(3), atomic.LoadInt32(&attempts), "should retry until success, exactly 3 attempts")
}

func TestDeliverWithRetry_GivesUpAfterExhaustingSchedule(t *testing.T) {
	origSchedule := backoffSchedule
	backoffSchedule = []time.Duration{2 * time.Millisecond, 2 * time.Millisecond}
	t.Cleanup(func() { backoffSchedule = origSchedule })

	var attempts int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&attempts, 1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	d := &Dispatcher{client: &http.Client{Timeout: 5 * time.Second}}
	d.deliverWithRetry(context.Background(), "alert-1", server.URL, "secret", "pii_detected", []byte(`{}`))

	// len(backoffSchedule)=2 retries + the initial attempt = 3 total calls.
	require.Equal(t, int32(3), atomic.LoadInt32(&attempts))
}
