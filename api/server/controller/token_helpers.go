package controller

import (
	"context"
	"crypto/rand"
	"math/big"

	"cvs/internal/models"
)

// RefreshTokenUpdater persists a new refresh token/session for a user.
type RefreshTokenUpdater interface {
	UpdateRefreshToken(ctx context.Context, user models.User) error
}

// TokenIssuer creates access and refresh tokens.
type TokenIssuer interface {
	CreateAccessToken(userId, sessionId int) (string, int64, error)
	CreateRefreshToken(userId, sessionId int) (string, error)
}

// generateTokens creates a new token pair and returns them along with the session ID
func generateTokens(paseto TokenIssuer, userID int) (models.Tokens, int, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(9999))
	if err != nil {
		return models.Tokens{}, 0, err
	}
	sessionID := int(n.Int64())

	accessToken, expiresAt, err := paseto.CreateAccessToken(userID, sessionID)
	if err != nil {
		return models.Tokens{}, 0, err
	}

	refreshToken, err := paseto.CreateRefreshToken(userID, sessionID)
	if err != nil {
		return models.Tokens{}, 0, err
	}

	return models.Tokens{
		Access:    accessToken,
		Refresh:   refreshToken,
		ExpiresAt: expiresAt,
	}, sessionID, nil
}

// updateUserTokens generates new tokens, persists the refresh token in the DB, and returns the tokens
func updateUserTokens(ctx context.Context, user models.User, userSvc RefreshTokenUpdater, paseto TokenIssuer) (models.Tokens, error) {
	newTokens, sessionID, err := generateTokens(paseto, user.ID)
	if err != nil {
		return models.Tokens{}, err
	}

	if err := user.SetRefreshToken(newTokens.Refresh); err != nil {
		return models.Tokens{}, err
	}
	user.SessionID = sessionID

	err = userSvc.UpdateRefreshToken(ctx, user)
	return newTokens, err
}
