package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

// configureClientIP decides which address c.ClientIP() reports, which is what
// the login/register rate limit is keyed on. Gin's default trusts
// X-Forwarded-For from anyone, letting a client pick a fresh "IP" per request.
//
// On Fly.io we use Fly-Client-IP, the address Fly's proxy saw. X-Forwarded-For
// isn't usable there: Fly appends to whatever the client sent. Everywhere else
// forwarding headers are ignored unless the peer is in trustedProxies.
func configureClientIP(r *gin.Engine, onFly bool, trustedProxies []string) error {
	if onFly {
		r.TrustedPlatform = gin.PlatformFlyIO
	}
	if err := r.SetTrustedProxies(trustedProxies); err != nil {
		return fmt.Errorf("invalid TRUSTED_PROXIES: %w", err)
	}
	return nil
}
