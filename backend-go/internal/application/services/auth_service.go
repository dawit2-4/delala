package services

import (
	"context"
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

type AuthService struct {
	userRepo       ports.UserRepository
	passwordHasher ports.PasswordHasher
	jwtService     ports.JWTService
	auditLogRepo   ports.AuditLogRepository
	emailService   ports.EmailService
}

func NewAuthService(
	userRepo ports.UserRepository,
	passwordHasher ports.PasswordHasher,
	jwtService ports.JWTService,
	auditLogRepo ports.AuditLogRepository,
	emailService ports.EmailService,
) *AuthService {
	return &AuthService{
		userRepo:       userRepo,
		passwordHasher: passwordHasher,
		jwtService:     jwtService,
		auditLogRepo:   auditLogRepo,
		emailService:   emailService,
	}
}

func (s *AuthService) RegisterCustomer(ctx context.Context, req dtos.RegisterRequest, ipAddress, userAgent string) (*ports.AuthResult, error) {
	// Validate phone number
	phone, err := valueobjects.NewPhoneNumber(req.PhoneNumber)
	if err != nil {
		return nil, errors.NewValidationError(err.Error())
	}

	// Check if phone already exists
	exists, err := s.userRepo.ExistsByPhoneNumber(ctx, phone)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to check phone existence", err)
	}
	if exists {
		return nil, errors.NewConflictError("phone number already registered")
	}

	// Check email if provided
	var email *valueobjects.Email
	if req.Email != nil && *req.Email != "" {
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

	// Hash password
	passwordHash, err := s.passwordHasher.Hash(req.Password)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to hash password", err)
	}

	// Create user
	now := time.Now()
	user := &entities.User{
		ID:           uuid.New(),
		FullName:     req.FullName,
		PhoneNumber:  phone,
		Email:        email,
		PasswordHash: passwordHash,
		Role:         enums.UserRoleCustomer,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.userRepo.Save(ctx, user); err != nil {
		return nil, errors.NewDatabaseError("failed to save user", err)
	}

	// Generate tokens
	accessToken, err := s.jwtService.GenerateAccessToken(user.ID, user.Role.String())
	if err != nil {
		return nil, errors.NewDatabaseError("failed to generate access token", err)
	}

	refreshToken, err := s.jwtService.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to generate refresh token", err)
	}

	// Log audit
	s.logAudit(ctx, user.ID, "REGISTER", "user", user.ID, nil, map[string]interface{}{
		"full_name":    user.FullName,
		"phone_number": user.PhoneNumber.Value(),
		"role":         user.Role.String(),
	}, ipAddress, userAgent)

	// Send verification email if email provided
	if email != nil {
		// TODO: Implement email verification code generation and sending
		_ = s.emailService.SendVerificationEmail(email.Value(), "verification-code")
	}

	return &ports.AuthResult{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         user,
	}, nil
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
		return nil, errors.NewAuthenticationError("invalid credentials")
	}

	if !user.IsActive {
		return nil, errors.NewAuthenticationError("account is deactivated")
	}

	if !s.passwordHasher.Verify(req.Password, user.PasswordHash) {
		return nil, errors.NewAuthenticationError("invalid credentials")
	}

	// Generate tokens
	accessToken, err := s.jwtService.GenerateAccessToken(user.ID, user.Role.String())
	if err != nil {
		return nil, errors.NewDatabaseError("failed to generate access token", err)
	}

	refreshToken, err := s.jwtService.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to generate refresh token", err)
	}

	// Log audit
	s.logAudit(ctx, user.ID, "LOGIN", "user", user.ID, nil, map[string]interface{}{
		"phone_number": user.PhoneNumber.Value(),
	}, ipAddress, userAgent)

	return &ports.AuthResult{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         user,
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	// In a real implementation, you would blacklist the refresh token
	// For now, we just return success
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
	userID, err := s.jwtService.ValidateRefreshToken(refreshToken)
	if err != nil {
		return nil, errors.NewAuthenticationError("invalid or expired refresh token")
	}

	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find user", err)
	}
	if user == nil || !user.IsActive {
		return nil, errors.NewAuthenticationError("user not found or inactive")
	}

	accessToken, err := s.jwtService.GenerateAccessToken(user.ID, user.Role.String())
	if err != nil {
		return nil, errors.NewDatabaseError("failed to generate access token", err)
	}

	newRefreshToken, err := s.jwtService.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to generate refresh token", err)
	}

	return &ports.AuthResult{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		User:         user,
	}, nil
}

func (s *AuthService) ChangePassword(ctx context.Context, userID uuid.UUID, req dtos.ChangePasswordRequest) error {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return errors.NewDatabaseError("failed to find user", err)
	}
	if user == nil {
		return errors.NewNotFoundError("user not found")
	}

	if !s.passwordHasher.Verify(req.CurrentPassword, user.PasswordHash) {
		return errors.NewAuthenticationError("current password is incorrect")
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

	// Log audit
	s.logAudit(ctx, userID, "CHANGE_PASSWORD", "user", userID, nil, map[string]interface{}{}, "", "")

	return nil
}

func (s *AuthService) ForgotPassword(ctx context.Context, req dtos.ForgotPasswordRequest) error {
	phone, err := valueobjects.NewPhoneNumber(req.PhoneNumber)
	if err != nil {
		return errors.NewValidationError(err.Error())
	}

	user, err := s.userRepo.FindByPhoneNumber(ctx, phone)
	if err != nil {
		return errors.NewDatabaseError("failed to find user", err)
	}
	if user == nil {
		// Don't reveal if user exists
		return nil
	}

	// TODO: Generate and send reset code via SMS/email
	// For now, just log
	log.Info().Str("phone", phone.Value()).Msg("Password reset requested")

	return nil
}

func (s *AuthService) ResetPassword(ctx context.Context, req dtos.ResetPasswordRequest) error {
	phone, err := valueobjects.NewPhoneNumber(req.PhoneNumber)
	if err != nil {
		return errors.NewValidationError(err.Error())
	}

	user, err := s.userRepo.FindByPhoneNumber(ctx, phone)
	if err != nil {
		return errors.NewDatabaseError("failed to find user", err)
	}
	if user == nil {
		return errors.NewNotFoundError("user not found")
	}

	// TODO: Verify reset code
	// For now, just update password

	newHash, err := s.passwordHasher.Hash(req.NewPassword)
	if err != nil {
		return errors.NewDatabaseError("failed to hash new password", err)
	}

	user.PasswordHash = newHash
	user.UpdatedAt = time.Now()

	if err := s.userRepo.Update(ctx, user); err != nil {
		return errors.NewDatabaseError("failed to update user", err)
	}

	// Log audit
	s.logAudit(ctx, user.ID, "RESET_PASSWORD", "user", user.ID, nil, map[string]interface{}{}, "", "")

	return nil
}

func (s *AuthService) VerifyEmail(ctx context.Context, req dtos.VerifyEmailRequest) error {
	// TODO: Implement email verification
	return nil
}

func (s *AuthService) ResendVerification(ctx context.Context, req dtos.ResendVerificationRequest) error {
	// TODO: Implement resend verification
	return nil
}

func (s *AuthService) logAudit(ctx context.Context, userID uuid.UUID, action, entityType string, entityID uuid.UUID, oldValues, newValues interface{}, ipAddress, userAgent string) {
	// Convert to JSON strings
	oldVals := "{}"
	newVals := "{}"
	// In a real implementation, you would use json.Marshal
	// For now, just pass empty objects

	auditLog := &entities.AuditLog{
		ID:        uuid.New(),
		UserID:    &userID,
		Action:    action,
		EntityType: entityType,
		EntityID:  &entityID,
		OldValues: oldVals,
		NewValues: newVals,
		IPAddress: ipAddress,
		UserAgent: userAgent,
		CreatedAt: time.Now(),
	}

	if err := s.auditLogRepo.Save(ctx, auditLog); err != nil {
		log.Error().Err(err).Msg("Failed to save audit log")
	}
}