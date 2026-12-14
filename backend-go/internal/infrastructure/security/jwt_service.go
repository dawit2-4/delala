package security

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"delala-backend/internal/application/ports"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token expired")
)

const (
	tokenTypeAccess  = "access"
	tokenTypeRefresh = "refresh"
)

type JWTService struct {
	secret             string
	accessTokenExpiry  time.Duration
	refreshTokenExpiry time.Duration
}

func NewJWTService(secret string, accessTokenExpiry, refreshTokenExpiry time.Duration) *JWTService {
	return &JWTService{
		secret:             secret,
		accessTokenExpiry:  accessTokenExpiry,
		refreshTokenExpiry: refreshTokenExpiry,
	}
}

func (j *JWTService) GenerateAccessToken(userID uuid.UUID, role string) (string, error) {
	now := time.Now()
	claims := ports.TokenClaims{
		UserID: userID,
		Role:   role,
		Type:   tokenTypeAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(j.accessTokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Subject:   userID.String(),
			ID:        uuid.New().String(),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(j.secret))
}

func (j *JWTService) GenerateRefreshToken(userID uuid.UUID) (string, string, time.Time, error) {
	now := time.Now()
	expiresAt := now.Add(j.refreshTokenExpiry)
	tokenID := uuid.New().String()
	claims := ports.TokenClaims{
		UserID: userID,
		Type:   tokenTypeRefresh,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Subject:   userID.String(),
			ID:        tokenID,
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(j.secret))
	return token, tokenID, expiresAt, err
}

func (j *JWTService) parse(tokenString string) (*ports.TokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &ports.TokenClaims{},
		func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, ErrInvalidToken
			}
			return []byte(j.secret), nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}
	claims, ok := token.Claims.(*ports.TokenClaims)
	if !ok || !token.Valid || claims.UserID == uuid.Nil {
		return nil, ErrInvalidToken
	}
	if subject, err := claims.GetSubject(); err != nil || subject != claims.UserID.String() {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

func (j *JWTService) ValidateAccessToken(tokenString string) (*ports.TokenClaims, error) {
	claims, err := j.parse(tokenString)
	if err != nil {
		return nil, err
	}
	if claims.Type != tokenTypeAccess || claims.Role == "" {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

func (j *JWTService) ValidateRefreshToken(tokenString string) (uuid.UUID, string, time.Time, error) {
	claims, err := j.parse(tokenString)
	if err != nil {
		return uuid.Nil, "", time.Time{}, err
	}
	if claims.Type != tokenTypeRefresh || claims.ID == "" || claims.ExpiresAt == nil {
		return uuid.Nil, "", time.Time{}, ErrInvalidToken
	}
	return claims.UserID, claims.ID, claims.ExpiresAt.Time, nil
}

var _ ports.JWTService = (*JWTService)(nil)
