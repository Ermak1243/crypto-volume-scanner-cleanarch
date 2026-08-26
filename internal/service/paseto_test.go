package service

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/o1egl/paseto"
	"github.com/stretchr/testify/assert"
)

const secretKey = "test-secret-key-32-chars-long-!!"

func TestNewPaseto(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name                      string
		secretKey                 string
		accessTokenLifetimeHours  time.Duration
		refreshTokenLifetimeHours time.Duration
		expectNil                 bool
	}{
		{
			name:                      "valid initialization",
			secretKey:                 "test-secret-key",
			accessTokenLifetimeHours:  20 * time.Hour,
			refreshTokenLifetimeHours: 1200 * time.Hour,
			expectNil:                 false,
		},
		{
			name:                      "empty secret key",
			secretKey:                 "",
			accessTokenLifetimeHours:  20 * time.Hour,
			refreshTokenLifetimeHours: 1200 * time.Hour,
			expectNil:                 false,
		},
		{
			name:                      "short secret key",
			secretKey:                 "short",
			accessTokenLifetimeHours:  20 * time.Hour,
			refreshTokenLifetimeHours: 1200 * time.Hour,
			expectNil:                 false,
		},
	}

	for _, tt := range tests {
		tc := tt

		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			service := NewPaseto(
				tc.secretKey,
				tc.accessTokenLifetimeHours,
				tc.refreshTokenLifetimeHours,
			)

			if tc.expectNil {
				assert.Nil(t, service)
			} else {
				assert.NotNil(t, service)
			}
		})
	}
}

func TestCreateAccessToken(t *testing.T) {
	t.Parallel()

	pasetoService := NewPaseto(secretKey, 20*time.Hour, 1200*time.Hour)

	userId := 123
	sessionId := 456

	token, expiresAt, err := pasetoService.CreateAccessToken(userId, sessionId)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)
	assert.Greater(t, expiresAt, time.Now().Unix())

	// Verify we can parse the token back
	parsedUserId, parsedSessionId, err := pasetoService.Parse(token)
	assert.NoError(t, err)
	assert.Equal(t, userId, parsedUserId)
	assert.Equal(t, sessionId, parsedSessionId)

	// Verify token structure by manually decrypting
	var payload string
	var footer string
	err = paseto.NewV2().Decrypt(token, []byte(secretKey), &payload, &footer)
	assert.NoError(t, err)

	var claims TokenClaims
	err = json.Unmarshal([]byte(payload), &claims)
	assert.NoError(t, err)
	assert.Equal(t, userId, claims.UserID)
	assert.Equal(t, sessionId, claims.SessionID)
	assert.Equal(t, "access", claims.Type)
	assert.Greater(t, claims.ExpiresAt, time.Now().Unix())
}

func TestCreateRefreshToken(t *testing.T) {
	t.Parallel()

	pasetoService := NewPaseto(secretKey, 20*time.Hour, 1200*time.Hour)

	userId := 123
	sessionId := 456

	token, err := pasetoService.CreateRefreshToken(userId, sessionId)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)

	// Verify we can parse the token back
	parsedUserId, parsedSessionId, err := pasetoService.Parse(token)
	assert.NoError(t, err)
	assert.Equal(t, userId, parsedUserId)
	assert.Equal(t, sessionId, parsedSessionId)

	// Verify token structure by manually decrypting
	var payload string
	var footer string
	err = paseto.NewV2().Decrypt(token, []byte(secretKey), &payload, &footer)
	assert.NoError(t, err)

	var claims TokenClaims
	err = json.Unmarshal([]byte(payload), &claims)
	assert.NoError(t, err)
	assert.Equal(t, userId, claims.UserID)
	assert.Equal(t, sessionId, claims.SessionID)
	assert.Equal(t, "refresh", claims.Type)
	assert.Greater(t, claims.ExpiresAt, time.Now().Unix())
}

func TestParse(t *testing.T) {
	t.Parallel()

	pasetoService := NewPaseto(secretKey, 20*time.Hour, 1200*time.Hour)

	userId := 123
	sessionId := 456

	// Create a valid token
	token, _, err := pasetoService.CreateAccessToken(userId, sessionId)
	assert.NoError(t, err)

	tests := []struct {
		name        string
		token       string
		expectError bool
	}{
		{
			name:        "valid token",
			token:       token,
			expectError: false,
		},
		{
			name:        "empty token",
			token:       "",
			expectError: true,
		},
		{
			name:        "invalid token format",
			token:       "invalid.token.string",
			expectError: true,
		},
		{
			name:        "expired token",
			token:       createExpiredPasetoToken(t, secretKey, userId, sessionId),
			expectError: true,
		},
		{
			name:        "token with wrong key",
			token:       createTokenWithWrongKey(t, userId, sessionId),
			expectError: true,
		},
		{
			name:        "malformed JSON in token",
			token:       createTokenWithMalformedJSON(t, secretKey),
			expectError: true,
		},
	}

	for _, tt := range tests {
		tc := tt

		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			parsedUserId, parsedSessionId, err := pasetoService.Parse(tc.token)

			if tc.expectError {
				assert.Error(t, err)
				assert.Equal(t, 0, parsedUserId)
				assert.Equal(t, 0, parsedSessionId)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, userId, parsedUserId)
				assert.Equal(t, sessionId, parsedSessionId)
			}
		})
	}
}

func TestParseWithDifferentSecretKeys(t *testing.T) {
	t.Parallel()

	secretKey1 := secretKey
	secretKey2 := "different-secret-key-32-chars-!!!"

	service1 := NewPaseto(secretKey1, 20*time.Hour, 1200*time.Hour)
	service2 := NewPaseto(secretKey2, 20*time.Hour, 1200*time.Hour)

	userId := 123
	sessionId := 456

	// Create token with first service
	token, _, err := service1.CreateAccessToken(userId, sessionId)
	assert.NoError(t, err)

	// Try to parse with second service (should fail)
	parsedUserId, parsedSessionId, err := service2.Parse(token)
	assert.Error(t, err)
	assert.Equal(t, 0, parsedUserId)
	assert.Equal(t, 0, parsedSessionId)
	assert.Contains(t, err.Error(), "invalid token")
}

// Helper functions for creating test tokens

func createExpiredPasetoToken(t *testing.T, secretKey string, userId, sessionId int) string {
	claims := TokenClaims{
		UserID:    userId,
		SessionID: sessionId,
		ExpiresAt: time.Now().Add(-time.Hour).Unix(), // Expired 1 hour ago
		Type:      "access",
	}

	claimsJSON, err := json.Marshal(claims)
	assert.NoError(t, err)

	token, err := paseto.NewV2().Encrypt([]byte(secretKey), string(claimsJSON), "")
	assert.NoError(t, err)

	return token
}

func createTokenWithWrongKey(t *testing.T, userId, sessionId int) string {
	wrongKey := "wrong-secret-key-3-chars-lng-!!!"

	claims := TokenClaims{
		UserID:    userId,
		SessionID: sessionId,
		ExpiresAt: time.Now().Add(time.Hour).Unix(),
		Type:      "access",
	}

	claimsJSON, err := json.Marshal(claims)
	assert.NoError(t, err)

	token, err := paseto.NewV2().Encrypt([]byte(wrongKey), string(claimsJSON), "")
	assert.NoError(t, err)

	return token
}

func createTokenWithMalformedJSON(t *testing.T, secretKey string) string {
	malformedJSON := `{"user_id": 123, "session_id": 456, "exp": "invalid_time", "type": "access"}`

	token, err := paseto.NewV2().Encrypt([]byte(secretKey), malformedJSON, "")
	assert.NoError(t, err)

	return token
}

func TestCreateTokensWithShortLifetime(t *testing.T) {
	t.Parallel()

	// Test with very short lifetime
	shortLifetime := 50 * time.Millisecond
	pasetoService := NewPaseto(secretKey, shortLifetime, shortLifetime)

	userId := 123
	sessionId := 456

	token, expiresAt, err := pasetoService.CreateAccessToken(userId, sessionId)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)

	// First, verify token works immediately
	parsedUserId, parsedSessionId, err := pasetoService.Parse(token)
	assert.NoError(t, err)
	assert.Equal(t, userId, parsedUserId)
	assert.Equal(t, sessionId, parsedSessionId)

	// Wait for token to expire
	time.Sleep(2 * time.Second)

	// Token should be expired now
	parsedUserId, parsedSessionId, err = pasetoService.Parse(token)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "token expired")
	assert.Equal(t, 0, parsedUserId)
	assert.Equal(t, 0, parsedSessionId)
	assert.Less(t, expiresAt, time.Now().Unix())
}
