package security

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJWT_AccessAndRefreshNotInterchangeable(t *testing.T) {
	service := NewJWTService("jwt-test-secret-value", 15*time.Minute, 7*24*time.Hour)
	userID := uuid.New()

	access, err := service.GenerateAccessToken(userID, "DELALA")
	require.NoError(t, err)
	claims, err := service.ValidateAccessToken(access)
	require.NoError(t, err)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, "DELALA", claims.Role)

	refresh, tokenID, _, err := service.GenerateRefreshToken(userID)
	require.NoError(t, err)
	assert.NotEmpty(t, tokenID)
	refreshUserID, _, _, err := service.ValidateRefreshToken(refresh)
	require.NoError(t, err)
	assert.Equal(t, userID, refreshUserID)

	_, err = service.ValidateAccessToken(refresh)
	require.Error(t, err)
	_, _, _, err = service.ValidateRefreshToken(access)
	require.Error(t, err)
}

func TestJWT_TamperedAndExpiredRejected(t *testing.T) {
	service := NewJWTService("jwt-test-secret-value", 15*time.Minute, time.Hour)
	access, err := service.GenerateAccessToken(uuid.New(), "CUSTOMER")
	require.NoError(t, err)

	other := NewJWTService("different-secret-value", 15*time.Minute, time.Hour)
	_, err = other.ValidateAccessToken(access)
	require.Error(t, err)

	expired := NewJWTService("jwt-test-secret-value", -time.Minute, time.Hour)
	expiredToken, err := expired.GenerateAccessToken(uuid.New(), "CUSTOMER")
	require.NoError(t, err)
	_, err = service.ValidateAccessToken(expiredToken)
	require.Error(t, err)
}
