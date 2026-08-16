package auth

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateAPIKey(t *testing.T) {
	fullKey, hash, prefix, err := GenerateAPIKey()
	require.NoError(t, err)

	assert.True(t, strings.HasPrefix(fullKey, keyPrefix))
	assert.True(t, strings.HasPrefix(prefix, keyPrefix))
	assert.Equal(t, HashAPIKey(fullKey), hash)
	assert.NotEqual(t, fullKey, hash, "hash must not be the raw key")
}

func TestGenerateAPIKey_Uniqueness(t *testing.T) {
	key1, _, _, err := GenerateAPIKey()
	require.NoError(t, err)
	key2, _, _, err := GenerateAPIKey()
	require.NoError(t, err)

	assert.NotEqual(t, key1, key2)
}

func TestHashAPIKey_Deterministic(t *testing.T) {
	key := "sk-scrubix-abc123"
	assert.Equal(t, HashAPIKey(key), HashAPIKey(key))
}
