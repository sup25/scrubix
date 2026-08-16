package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

const keyPrefix = "sk-scrubix-"

// GenerateAPIKey creates a new random API key
// returns the full key (shown once to user) and the hash (stored in DB)
func GenerateAPIKey() (fullKey string, keyHash string, prefix string, err error) {
	// generate 32 random bytes
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return "", "", "", fmt.Errorf("failed to generate key: %w", err)
	}

	rawKey := hex.EncodeToString(b)
	fullKey = keyPrefix + rawKey
	keyHash = HashAPIKey(fullKey)
	prefix = fullKey[:len(keyPrefix)+8] // e.g. "sk-scrubix-a1b2c3d4"

	return fullKey, keyHash, prefix, nil
}

// HashAPIKey hashes an API key for safe storage
func HashAPIKey(key string) string {
	hash := sha256.Sum256([]byte(key))
	return hex.EncodeToString(hash[:])
}
