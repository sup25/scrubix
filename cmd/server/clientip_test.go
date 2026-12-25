package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigureClientIP(t *testing.T) {
	gin.SetMode(gin.TestMode)

	const peer = "203.0.113.7"
	tests := []struct {
		name           string
		onFly          bool
		trustedProxies []string
		headers        map[string]string
		want           string
	}{
		{"spoofed X-Forwarded-For is ignored", false, nil,
			map[string]string{"X-Forwarded-For": "1.2.3.4"}, peer},
		{"spoofed X-Real-IP is ignored", false, nil,
			map[string]string{"X-Real-IP": "1.2.3.4"}, peer},
		{"Fly-Client-IP is ignored when not on Fly", false, nil,
			map[string]string{"Fly-Client-IP": "1.2.3.4"}, peer},
		{"Fly-Client-IP is used on Fly, not X-Forwarded-For", true, nil,
			map[string]string{"Fly-Client-IP": "198.51.100.9", "X-Forwarded-For": "1.2.3.4"}, "198.51.100.9"},
		{"on Fly without Fly-Client-IP falls back to the peer", true, nil,
			map[string]string{"X-Forwarded-For": "1.2.3.4"}, peer},
		{"configured proxy: rightmost untrusted address wins over a spoofed one", false, []string{peer},
			map[string]string{"X-Forwarded-For": "1.2.3.4, 198.51.100.9"}, "198.51.100.9"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := gin.New()
			require.NoError(t, configureClientIP(r, tt.onFly, tt.trustedProxies))
			r.GET("/", func(c *gin.Context) { c.String(http.StatusOK, c.ClientIP()) })

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = peer + ":4321"
			for k, v := range tt.headers {
				req.Header.Set(k, v)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			assert.Equal(t, tt.want, w.Body.String())
		})
	}
}

func TestConfigureClientIP_RejectsInvalidProxy(t *testing.T) {
	assert.Error(t, configureClientIP(gin.New(), false, []string{"not-an-ip"}))
}
