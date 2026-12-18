package services

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"delala-backend/internal/application/ports"
	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/enums"
	"delala-backend/internal/domain/errors"
	"delala-backend/internal/domain/valueobjects"
)

const (
	codePurposeGoogleExchange = "google_exchange"
	googleExchangeCodeTTL     = 2 * time.Minute
)

// LoginWithGoogle resolves a verified Google identity to a Delala account
// and issues the same tokens as password login.
//
// Linking rules (security-critical):
//  1. Match by Google subject (stable ID) first.
//  2. Else, if Google verified the email and an account owns that email,
//     link the subject to that account — role and password are preserved
//     (a broker stays a broker). This is only safe because the email is
//     verified by Google; unverified identities are rejected outright.
//  3. Else create a new CUSTOMER account with no phone and no password.
func (s *AuthService) LoginWithGoogle(ctx context.Context, identity *ports.GoogleIdentity, ipAddress, userAgent string) (*ports.AuthResult, error) {
	if identity == nil || identity.Subject == "" || identity.Email == "" {
		return nil, errors.NewAuthenticationError("Google sign-in failed")
	}
	if !identity.EmailVerified {
		return nil, errors.NewAuthenticationError("Google account email is not verified")
	}
	email, err := valueobjects.NewEmail(identity.Email)
	if err != nil {
		return nil, errors.NewAuthenticationError("Google sign-in failed")
	}

	// 1. Known Google identity.
	user, err := s.userRepo.FindByGoogleSubject(ctx, identity.Subject)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find user", err)
	}
	if user != nil {
		if !user.IsActive {
			return nil, errors.NewAuthenticationError("account is inactive")
		}
		result, err := s.issueTokens(ctx, user)
		if err != nil {
			return nil, err
		}
		writeAudit(ctx, s.auditLogRepo, &user.ID, "LOGIN_GOOGLE", "user", &user.ID, nil, nil, ipAddress, userAgent)
		return result, nil
	}

	// 2. Verified email matches an existing account: link, keep role.
	existing, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find user", err)
	}
	if existing != nil {
		if !existing.IsActive {
			return nil, errors.NewAuthenticationError("account is inactive")
		}
		if existing.GoogleSubject != nil && *existing.GoogleSubject != identity.Subject {
			// Email already linked to a different Google identity.
			return nil, errors.NewAuthenticationError("Google sign-in failed")
		}
		subject := identity.Subject
		existing.GoogleSubject = &subject
		existing.EmailVerified = true
		existing.UpdatedAt = time.Now()
		if err := s.userRepo.Update(ctx, existing); err != nil {
			return nil, errors.NewDatabaseError("failed to link Google account", err)
		}
		result, err := s.issueTokens(ctx, existing)
		if err != nil {
			return nil, err
		}
		writeAudit(ctx, s.auditLogRepo, &existing.ID, "LINK_GOOGLE", "user", &existing.ID, nil,
			map[string]interface{}{"role": existing.Role.String()}, ipAddress, userAgent)
		return result, nil
	}

	// 3. Brand-new Google-only customer (no phone, no password).
	name := strings.TrimSpace(identity.FullName)
	if name == "" {
		name = strings.Split(email.Value(), "@")[0]
	}
	subject := identity.Subject
	now := time.Now()
	user = &entities.User{
		ID:            uuid.New(),
		FullName:      name,
		Email:         &email,
		GoogleSubject: &subject,
		Role:          enums.UserRoleCustomer,
		IsActive:      true,
		EmailVerified: true,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := s.userRepo.Save(ctx, user); err != nil {
		return nil, errors.NewDatabaseError("failed to save user", err)
	}
	result, err := s.issueTokens(ctx, user)
	if err != nil {
		return nil, err
	}
	writeAudit(ctx, s.auditLogRepo, &user.ID, "REGISTER_GOOGLE", "user", &user.ID, nil,
		map[string]interface{}{"role": user.Role.String()}, ipAddress, userAgent)
	return result, nil
}

// CreateGoogleExchangeCode mints a short-lived, single-use code that the
// frontend swaps for tokens. Only its HMAC hash is stored, so neither the
// access nor the refresh token ever appears in a redirect URL.
func (s *AuthService) CreateGoogleExchangeCode(ctx context.Context, userID uuid.UUID) (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", errors.NewDatabaseError("failed to generate exchange code", err)
	}
	code := base64.RawURLEncoding.EncodeToString(buf)
	record := &entities.AuthCode{
		ID:        uuid.New(),
		UserID:    userID,
		Purpose:   codePurposeGoogleExchange,
		CodeHash:  s.exchangeHash(code),
		ExpiresAt: time.Now().Add(googleExchangeCodeTTL),
		CreatedAt: time.Now(),
	}
	if err := s.authCodeRepo.Create(ctx, record); err != nil {
		return "", errors.NewDatabaseError("failed to store exchange code", err)
	}
	return code, nil
}

func (s *AuthService) exchangeHash(code string) string {
	// Reuse hashCode with a fixed namespace UUID: deterministic for a
	// given code, keyed by the same pepper, and distinct from the
	// per-user verification/reset hashes.
	return s.hashCode(uuid.Nil, codePurposeGoogleExchange, code)
}

// ExchangeGoogleCode consumes a one-time exchange code and issues tokens.
func (s *AuthService) ExchangeGoogleCode(ctx context.Context, code string) (*ports.AuthResult, error) {
	invalid := errors.NewAuthenticationError("Google sign-in expired, please try again")
	record, err := s.authCodeRepo.FindUnusedByHash(ctx, codePurposeGoogleExchange, s.exchangeHash(strings.TrimSpace(code)))
	if err != nil {
		return nil, errors.NewDatabaseError("failed to verify exchange code", err)
	}
	if record == nil || time.Now().After(record.ExpiresAt) || record.Attempts >= maxCodeAttempts {
		return nil, invalid
	}
	if err := s.authCodeRepo.MarkUsed(ctx, record.ID); err != nil {
		return nil, errors.NewDatabaseError("failed to consume exchange code", err)
	}
	user, err := s.userRepo.FindByID(ctx, record.UserID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find user", err)
	}
	if user == nil || !user.IsActive {
		return nil, invalid
	}
	result, err := s.issueTokens(ctx, user)
	if err != nil {
		return nil, err
	}
	log.Debug().Str("user_id", user.ID.String()).Msg("Google exchange code redeemed")
	return result, nil
}
