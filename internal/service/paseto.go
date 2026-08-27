package service

import (
	"errors"
	"time"

	json "github.com/goccy/go-json"
	pasetoLib "github.com/o1egl/paseto"
)

// TokenClaims contains the data encoded in a PASETO token
type TokenClaims struct {
	UserID    int    `json:"user_id"`
	SessionID int    `json:"session_id"`
	ExpiresAt int64  `json:"exp"`
	Type      string `json:"type"`
}

// Paseto implements creation and validation of PASETO authentication tokens
type Paseto struct {
	symmetricKey              []byte
	accessTokenLifetimeHours  time.Duration
	refreshTokenLifetimeHours time.Duration
}

// NewPaseto creates a new Paseto instance with the specified key and token lifetimes
func NewPaseto(symmetricKey string, accessLifetime, refreshLifetime time.Duration) *Paseto {
	return &Paseto{
		symmetricKey:              []byte(symmetricKey),
		accessTokenLifetimeHours:  accessLifetime,
		refreshTokenLifetimeHours: refreshLifetime,
	}
}

// CreateAccessToken creates an access token for the specified user and session
func (p *Paseto) CreateAccessToken(userId, sessionId int) (string, int64, error) {
	expiresAt := time.Now().Add(p.accessTokenLifetimeHours).Unix()

	claims := TokenClaims{
		UserID:    userId,
		SessionID: sessionId,
		ExpiresAt: expiresAt,
		Type:      "access",
	}

	claimsJSON, err := json.Marshal(claims)
	if err != nil {
		return "", 0, err
	}

	tokenString, err := pasetoLib.NewV2().Encrypt(p.symmetricKey, string(claimsJSON), "")
	if err != nil {
		return "", 0, err
	}

	return tokenString, expiresAt, nil
}

// CreateRefreshToken creates a refresh token for the specified user and session
func (p *Paseto) CreateRefreshToken(userId, sessionId int) (string, error) {
	expiresAt := time.Now().Add(p.refreshTokenLifetimeHours).Unix()

	claims := TokenClaims{
		UserID:    userId,
		SessionID: sessionId,
		ExpiresAt: expiresAt,
		Type:      "refresh",
	}

	claimsJSON, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	tokenString, err := pasetoLib.NewV2().Encrypt(p.symmetricKey, string(claimsJSON), "")
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// Parse decodes and validates a PASETO token, returning the user and session IDs
func (p *Paseto) Parse(token string) (int, int, error) {
	var payload string
	var footer string

	err := pasetoLib.NewV2().Decrypt(token, p.symmetricKey, &payload, &footer)
	if err != nil {
		return 0, 0, errors.New("invalid token")
	}

	var claims TokenClaims
	err = json.Unmarshal([]byte(payload), &claims)
	if err != nil {
		return 0, 0, errors.New("invalid token format")
	}

	currentTime := time.Now().Unix()
	if currentTime > claims.ExpiresAt {
		return 0, 0, errors.New("token expired")
	}

	return claims.UserID, claims.SessionID, nil
}
