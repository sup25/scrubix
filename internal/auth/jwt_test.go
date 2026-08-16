package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateAndValidateToken_RoundTrip(t *testing.T) {
	token, err := GenerateToken("user-1", "Acme Inc", "team-1", "admin", "user@acme.com", "test-secret")
	require.NoError(t, err)
	require.NotEmpty(t, token)

	claims, err := ValidateToken(token, "test-secret")
	require.NoError(t, err)
	assert.Equal(t, "user-1", claims.UserID)
	assert.Equal(t, "team-1", claims.TeamID)
	assert.Equal(t, "Acme Inc", claims.TeamName)
	assert.Equal(t, "admin", claims.Role)
	assert.Equal(t, "user@acme.com", claims.Email)
	assert.WithinDuration(t, time.Now().Add(24*time.Hour), claims.ExpiresAt.Time, time.Minute)
}

func TestValidateToken_WrongSecretFails(t *testing.T) {
	token, err := GenerateToken("user-1", "Acme Inc", "team-1", "admin", "user@acme.com", "correct-secret")
	require.NoError(t, err)

	_, err = ValidateToken(token, "wrong-secret")
	assert.Error(t, err)
}

func TestValidateToken_ExpiredTokenFails(t *testing.T) {
	claims := Claims{
		UserID: "user-1",
		TeamID: "team-1",
		Role:   "admin",
		Email:  "user@acme.com",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte("test-secret"))
	require.NoError(t, err)

	_, err = ValidateToken(signed, "test-secret")
	assert.Error(t, err)
}

func TestValidateToken_RejectsUnexpectedSigningMethod(t *testing.T) {
	// "none" alg tokens must never validate, regardless of secret.
	unsignedToken := jwt.NewWithClaims(jwt.SigningMethodNone, Claims{UserID: "user-1"})
	tokenString, err := unsignedToken.SignedString(jwt.UnsafeAllowNoneSignatureType)
	require.NoError(t, err)

	_, err = ValidateToken(tokenString, "test-secret")
	assert.Error(t, err)
}
