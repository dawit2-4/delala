package services

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/application/ports"
	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/enums"
	"delala-backend/internal/domain/errors"
	"delala-backend/internal/domain/valueobjects"
)

const (
	codePurposeEmailVerification = "email_verification"
	codePurposePasswordReset     = "password_reset"

	verificationCodeTTL = 30 * time.Minute
	resetCodeTTL        = 15 * time.Minute
	maxCodeAttempts     = 5
)

// AuthServiceOptions carries wiring that does not fit the repository ports.
type AuthServiceOptions struct {
	// CodePepper keys the HMAC used to hash verification/reset codes
	// (the JWT secret is passed here). Only hashes are stored.
	CodePepper string
	// ContactRepo, when set, creates the broker contact record on DELALA
	// registration so contact reveal works immediately.
	ContactRepo ports.DelalaContactRepository
}

type AuthService struct {
	userRepo       ports.UserRepository
	authCodeRepo   ports.AuthCodeRepository
	refreshRepo    ports.RefreshTokenRepository
	passwordHasher ports.PasswordHasher
	jwtService     ports.JWTService
	auditLogRepo   ports.AuditLogRepository
	emailService   ports.EmailService
	options        AuthServiceOptions
}

func NewAuthService(
	userRepo ports.UserRepository,
	authCodeRepo ports.AuthCodeRepository,
	refreshRepo ports.RefreshTokenRepository,
	passwordHasher ports.PasswordHasher,
	jwtService ports.JWTService,
	auditLogRepo ports.AuditLogRepository,
	emailService ports.EmailService,
	options AuthServiceOptions,
) *AuthService {
	return &AuthService{
		userRepo:       userRepo,
		authCodeRepo:   authCodeRepo,
		refreshRepo:    refreshRepo,
		passwordHasher: passwordHasher,
		jwtService:     jwtService,
		auditLogRepo:   auditLogRepo,
		emailService:   emailService,
		options:        options,
	}
}

func (s *AuthService) RegisterCustomer(ctx context.Context, req dtos.RegisterRequest, ipAddress, userAgent string) (*ports.AuthResult, error) {
	phone, err := valueobjects.NewPhoneNumber(req.PhoneNumber)
	if err != nil {
		return nil, errors.NewValidationError(err.Error())
	}

	role := enums.UserRoleCustomer
	if req.Role != "" {
		parsed, err := enums.ParseUserRole(req.Role)
		if err != nil || parsed == enums.UserRoleSuperAdmin {
			return nil, errors.NewValidationError("role must be CUSTOMER or DELALA")
		}
		role = parsed
	}

	exists, err := s.userRepo.ExistsByPhoneNumber(ctx, phone)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to check phone existence", err)
	}
	if exists {
		return nil, errors.NewConflictError("phone number already registered")
	}

	var email *valueobjects.Email
	if req.Email != nil && strings.TrimSpace(*req.Email) != "" {
		e, err := valueobjects.NewEmail(*req.Email)
		if err != nil {
			return nil, errors.NewValidationError(err.Error())
		}
		exists, err = s.userRepo.ExistsByEmail(ctx, e)
		if err != nil {
			return nil, errors.NewDatabaseError("failed to check email existence", err)
		}
		if exists {
			return nil, errors.NewConflictError("email already registered")
		}
		email = &e
	}

	if err := ValidateStrongPassword(req.Password); err != nil {
		return nil, err
	}
	passwordHash, err := s.passwordHasher.Hash(req.Password)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to hash password", err)
	}

	now := time.Now()
	user := &entities.User{
		ID:            uuid.New(),
		FullName:      strings.TrimSpace(req.FullName),
		PhoneNumber:   phone,
		Email:         email,
		PasswordHash:  passwordHash,
		Role:          role,
		IsActive:      true,
		EmailVerified: false,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := s.userRepo.Save(ctx, user); err != nil {
		return nil, errors.NewDatabaseError("failed to save user", err)
	}

	if role == enums.UserRoleDelala && s.options.ContactRepo != nil {
		contact := &entities.DelalaContact{
			ID:        uuid.New(),
			UserID:    &user.ID,
			FullName:  user.FullName,
			Phone:     phone.Value(),
			WhatsApp:  phone.Value(),
			IsPrimary: false,
			CreatedAt: now,
		}
		if err := s.options.ContactRepo.UpsertForUser(ctx, contact); err != nil {
			log.Error().Err(err).Msg("Failed to create delala contact on registration")
		}
	}

	result, err := s.issueTokens(ctx, user)
	if err != nil {
		return nil, err
	}

	writeAudit(ctx, s.auditLogRepo, &user.ID, "REGISTER", "user", &user.ID, nil,
		map[string]interface{}{"role": user.Role.String()}, ipAddress, userAgent)

	if email != nil {
		if err := s.sendCode(ctx, user, codePurposeEmailVerification, verificationCodeTTL); err != nil {
			// Registration succeeded; the user can resend the code.
			log.Error().Err(err).Msg("Failed to send verification email")
		}
	}
	return result, nil
}

func (s *AuthService) Login(ctx context.Context, req dtos.LoginRequest, ipAddress, userAgent string) (*ports.AuthResult, error) {
	phone, err := valueobjects.NewPhoneNumber(req.PhoneNumber)
	if err != nil {
		return nil, errors.NewValidationError(err.Error())
	}

	user, err := s.userRepo.FindByPhoneNumber(ctx, phone)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find user", err)
	}
	if user == nil {
		// Spend comparable time hashing so unknown numbers are not
		// distinguishable by timing.
		_, _ = s.passwordHasher.Hash(req.Password)
		return nil, errors.NewAuthenticationError("invalid credentials")
	}
	if user.PasswordHash == "" {
		// Google-only account: no password to check. Spend comparable
		// time hashing and fail with the same generic message.
		_, _ = s.passwordHasher.Hash(req.Password)
		return nil, errors.NewAuthenticationError("invalid credentials")
	}
	if !user.IsActive || !s.passwordHasher.Verify(req.Password, user.PasswordHash) {
		return nil, errors.NewAuthenticationError("invalid credentials")
	}

	result, err := s.issueTokens(ctx, user)
	if err != nil {
		return nil, err
	}
	writeAudit(ctx, s.auditLogRepo, &user.ID, "LOGIN", "user", &user.ID, nil, nil, ipAddress, userAgent)
	return result, nil
}

// issueTokens mints an access/refresh pair and records the refresh token
// (hash only) so it can be rotated and revoked.
func (s *AuthService) issueTokens(ctx context.Context, user *entities.User) (*ports.AuthResult, error) {
	accessToken, err := s.jwtService.GenerateAccessToken(user.ID, user.Role.String())
	if err != nil {
		return nil, errors.NewDatabaseError("failed to generate access token", err)
	}
	refreshToken, _, expiresAt, err := s.jwtService.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to generate refresh token", err)
	}
	record := &entities.RefreshToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		TokenHash: hashToken(refreshToken),
		ExpiresAt: expiresAt,
		CreatedAt: time.Now(),
	}
	if err := s.refreshRepo.Save(ctx, record); err != nil {
		return nil, errors.NewDatabaseError("failed to store refresh token", err)
	}
	return &ports.AuthResult{AccessToken: accessToken, RefreshToken: refreshToken, User: user}, nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	// Idempotent: revoke the presented token if we know it.
	record, err := s.refreshRepo.FindByHash(ctx, hashToken(refreshToken))
	if err != nil {
		return errors.NewDatabaseError("failed to find refresh token", err)
	}
	if record != nil && record.RevokedAt == nil {
		if err := s.refreshRepo.Revoke(ctx, record.ID); err != nil {
			return errors.NewDatabaseError("failed to revoke refresh token", err)
		}
	}
	return nil
}

func (s *AuthService) GetCurrentUser(ctx context.Context, accessToken string) (*entities.User, error) {
	claims, err := s.jwtService.ValidateAccessToken(accessToken)
	if err != nil {
		return nil, errors.NewAuthenticationError("invalid or expired token")
	}
	user, err := s.userRepo.FindByID(ctx, claims.UserID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find user", err)
	}
	if user == nil {
		return nil, errors.NewNotFoundError("user not found")
	}
	return user, nil
}

func (s *AuthService) RefreshTokens(ctx context.Context, refreshToken string) (*ports.AuthResult, error) {
	userID, _, _, err := s.jwtService.ValidateRefreshToken(refreshToken)
	if err != nil {
		return nil, errors.NewAuthenticationError("invalid or expired refresh token")
	}

	record, err := s.refreshRepo.FindByHash(ctx, hashToken(refreshToken))
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find refresh token", err)
	}
	if record == nil || record.UserID != userID {
		return nil, errors.NewAuthenticationError("invalid or expired refresh token")
	}
	if record.RevokedAt != nil {
		// A rotated/revoked token was presented again: treat as theft and
		// revoke every session for the user.
		_ = s.refreshRepo.RevokeAllForUser(ctx, userID)
		writeAudit(ctx, s.auditLogRepo, &userID, "REFRESH_TOKEN_REUSE", "user", &userID, nil, nil, "", "")
		return nil, errors.NewAuthenticationError("invalid or expired refresh token")
	}
	if time.Now().After(record.ExpiresAt) {
		return nil, errors.NewAuthenticationError("invalid or expired refresh token")
	}

	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find user", err)
	}
	if user == nil || !user.IsActive {
		return nil, errors.NewAuthenticationError("user not found or inactive")
	}

	// Rotate: the presented token dies, a fresh pair is issued.
	if err := s.refreshRepo.Revoke(ctx, record.ID); err != nil {
		return nil, errors.NewDatabaseError("failed to rotate refresh token", err)
	}
	return s.issueTokens(ctx, user)
}

func (s *AuthService) ChangePassword(ctx context.Context, userID uuid.UUID, req dtos.ChangePasswordRequest) error {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return errors.NewDatabaseError("failed to find user", err)
	}
	if user == nil {
		return errors.NewNotFoundError("user not found")
	}
	if user.PasswordHash != "" && !s.passwordHasher.Verify(req.CurrentPassword, user.PasswordHash) {
		return errors.NewAuthenticationError("current password is incorrect")
	}
	// A Google-only account (no password yet) may set its first password
	// from an authenticated session without a current password.
	if user.PasswordHash != "" && req.NewPassword == req.CurrentPassword {
		return errors.NewValidationError("new password must differ from current password")
	}
	if err := ValidateStrongPassword(req.NewPassword); err != nil {
		return err
	}
	newHash, err := s.passwordHasher.Hash(req.NewPassword)
	if err != nil {
		return errors.NewDatabaseError("failed to hash new password", err)
	}
	user.PasswordHash = newHash
	user.UpdatedAt = time.Now()
	if err := s.userRepo.Update(ctx, user); err != nil {
		return errors.NewDatabaseError("failed to update user", err)
	}
	if err := s.refreshRepo.RevokeAllForUser(ctx, userID); err != nil {
		log.Error().Err(err).Msg("Failed to revoke refresh tokens after password change")
	}
	writeAudit(ctx, s.auditLogRepo, &userID, "CHANGE_PASSWORD", "user", &userID, nil, nil, "", "")
	return nil
}

// findUserForRecovery resolves the account by email (preferred) or phone.
// Returns (nil, nil) when no such account exists.
func (s *AuthService) findUserForRecovery(ctx context.Context, phoneNumber, email string) (*entities.User, error) {
	if strings.TrimSpace(email) != "" {
		e, err := valueobjects.NewEmail(email)
		if err != nil {
			return nil, errors.NewValidationError(err.Error())
		}
		user, err := s.userRepo.FindByEmail(ctx, e)
		if err != nil {
			return nil, errors.NewDatabaseError("failed to find user", err)
		}
		return user, nil
	}
	if strings.TrimSpace(phoneNumber) == "" {
		return nil, errors.NewValidationError("phoneNumber or email is required")
	}
	phone, err := valueobjects.NewPhoneNumber(phoneNumber)
	if err != nil {
		return nil, errors.NewValidationError(err.Error())
	}
	user, err := s.userRepo.FindByPhoneNumber(ctx, phone)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find user", err)
	}
	return user, nil
}

func (s *AuthService) ForgotPassword(ctx context.Context, req dtos.ForgotPasswordRequest) error {
	user, err := s.findUserForRecovery(ctx, req.PhoneNumber, req.Email)
	if err != nil {
		// Validation errors (malformed phone/email) are safe to surface;
		// existence is not.
		if errors.IsValidationError(err) {
			return err
		}
		log.Error().Err(err).Msg("Forgot password lookup failed")
		return nil
	}
	if user == nil || !user.IsActive {
		return nil // never reveal account existence
	}
	if user.Email == nil {
		// No delivery channel (no SMS provider). Stay generic.
		log.Warn().Str("user_id", user.ID.String()).
			Msg("Password reset requested for account without email; no code sent")
		return nil
	}
	if err := s.sendCode(ctx, user, codePurposePasswordReset, resetCodeTTL); err != nil {
		log.Error().Err(err).Msg("Failed to send password reset code")
	}
	return nil
}

func (s *AuthService) ResetPassword(ctx context.Context, req dtos.ResetPasswordRequest) error {
	user, err := s.findUserForRecovery(ctx, req.PhoneNumber, req.Email)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.NewValidationError("invalid or expired reset code")
	}
	if err := ValidateStrongPassword(req.NewPassword); err != nil {
		return err
	}
	if err := s.verifyCode(ctx, user.ID, codePurposePasswordReset, req.Code); err != nil {
		return err
	}
	newHash, err := s.passwordHasher.Hash(req.NewPassword)
	if err != nil {
		return errors.NewDatabaseError("failed to hash new password", err)
	}
	user.PasswordHash = newHash
	user.UpdatedAt = time.Now()
	if err := s.userRepo.Update(ctx, user); err != nil {
		return errors.NewDatabaseError("failed to update user", err)
	}
	if err := s.refreshRepo.RevokeAllForUser(ctx, user.ID); err != nil {
		log.Error().Err(err).Msg("Failed to revoke refresh tokens after password reset")
	}
	writeAudit(ctx, s.auditLogRepo, &user.ID, "RESET_PASSWORD", "user", &user.ID, nil, nil, "", "")
	return nil
}

func (s *AuthService) VerifyEmail(ctx context.Context, req dtos.VerifyEmailRequest) error {
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return errors.NewValidationError("invalid user ID")
	}
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return errors.NewDatabaseError("failed to find user", err)
	}
	if user == nil {
		return errors.NewValidationError("invalid or expired verification code")
	}
	if user.EmailVerified {
		return nil
	}
	if err := s.verifyCode(ctx, user.ID, codePurposeEmailVerification, req.Code); err != nil {
		return err
	}
	user.EmailVerified = true
	user.UpdatedAt = time.Now()
	if err := s.userRepo.Update(ctx, user); err != nil {
		return errors.NewDatabaseError("failed to update user", err)
	}
	writeAudit(ctx, s.auditLogRepo, &user.ID, "VERIFY_EMAIL", "user", &user.ID, nil, nil, "", "")
	return nil
}

func (s *AuthService) ResendVerification(ctx context.Context, req dtos.ResendVerificationRequest) error {
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return errors.NewValidationError("invalid user ID")
	}
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		log.Error().Err(err).Msg("Resend verification lookup failed")
		return nil
	}
	if user == nil || user.Email == nil || user.EmailVerified {
		return nil // generic response, no account probing
	}
	if err := s.sendCode(ctx, user, codePurposeEmailVerification, verificationCodeTTL); err != nil {
		log.Error().Err(err).Msg("Failed to resend verification code")
	}
	return nil
}

// sendCode generates a fresh 6-digit code, stores only its HMAC hash, and
// emails the plaintext code to the user.
func (s *AuthService) sendCode(ctx context.Context, user *entities.User, purpose string, ttl time.Duration) error {
	if user.Email == nil {
		return fmt.Errorf("user has no email address")
	}
	code, err := generateNumericCode()
	if err != nil {
		return err
	}
	record := &entities.AuthCode{
		ID:        uuid.New(),
		UserID:    user.ID,
		Purpose:   purpose,
		CodeHash:  s.hashCode(user.ID, purpose, code),
		ExpiresAt: time.Now().Add(ttl),
		CreatedAt: time.Now(),
	}
	if err := s.authCodeRepo.Create(ctx, record); err != nil {
		return fmt.Errorf("failed to store auth code: %w", err)
	}
	switch purpose {
	case codePurposeEmailVerification:
		return s.emailService.SendVerificationEmail(user.Email.Value(), code)
	default:
		return s.emailService.SendPasswordResetEmail(user.Email.Value(), code)
	}
}

// verifyCode checks a presented code against the latest unused record,
// enforcing expiry, single-use, and an attempt cap.
func (s *AuthService) verifyCode(ctx context.Context, userID uuid.UUID, purpose, presented string) error {
	invalid := errors.NewValidationError("invalid or expired code")
	record, err := s.authCodeRepo.FindLatestUnused(ctx, userID, purpose)
	if err != nil {
		return errors.NewDatabaseError("failed to verify code", err)
	}
	if record == nil || time.Now().After(record.ExpiresAt) || record.Attempts >= maxCodeAttempts {
		return invalid
	}
	expected := s.hashCode(userID, purpose, strings.TrimSpace(presented))
	if !hmac.Equal([]byte(expected), []byte(record.CodeHash)) {
		_ = s.authCodeRepo.IncrementAttempts(ctx, record.ID)
		return invalid
	}
	if err := s.authCodeRepo.MarkUsed(ctx, record.ID); err != nil {
		return errors.NewDatabaseError("failed to consume code", err)
	}
	return nil
}

func (s *AuthService) hashCode(userID uuid.UUID, purpose, code string) string {
	mac := hmac.New(sha256.New, []byte(s.options.CodePepper))
	mac.Write([]byte(userID.String() + ":" + purpose + ":" + code))
	return hex.EncodeToString(mac.Sum(nil))
}

func generateNumericCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", fmt.Errorf("failed to generate code: %w", err)
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

var _ ports.AuthService = (*AuthService)(nil)
