package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/domain/enums"
	"delala-backend/internal/infrastructure/security"
)

type authFixture struct {
	service   *AuthService
	userRepo  *MockUserRepository
	emailMock *MockEmailService
}

func newAuthFixture() *authFixture {
	userRepo := NewMockUserRepository()
	emailMock := NewMockEmailService()
	service := NewAuthService(
		userRepo,
		NewMockAuthCodeRepository(),
		NewMockRefreshTokenRepository(),
		security.NewPasswordHasher(),
		security.NewJWTService("test-secret-for-auth-flow", 15*time.Minute, 7*24*time.Hour),
		NewMockAuditLogRepository(),
		emailMock,
		AuthServiceOptions{CodePepper: "test-pepper"},
	)
	return &authFixture{service: service, userRepo: userRepo, emailMock: emailMock}
}

func registerReq(phone, email, role string) dtos.RegisterRequest {
	req := dtos.RegisterRequest{
		FullName:    "Test User",
		PhoneNumber: phone,
		Password:    "Password123!",
		Role:        role,
	}
	if email != "" {
		req.Email = &email
	}
	return req
}

func TestAuth_RegisterDelalaRoleAndRejectSuperAdmin(t *testing.T) {
	f := newAuthFixture()
	ctx := context.Background()

	result, err := f.service.RegisterCustomer(ctx, registerReq("+251911000001", "", "DELALA"), "", "")
	require.NoError(t, err)
	assert.Equal(t, enums.UserRoleDelala, result.User.Role)

	_, err = f.service.RegisterCustomer(ctx, registerReq("+251911000002", "", "SUPER_ADMIN"), "", "")
	require.Error(t, err)

	result, err = f.service.RegisterCustomer(ctx, registerReq("+251911000003", "", ""), "", "")
	require.NoError(t, err)
	assert.Equal(t, enums.UserRoleCustomer, result.User.Role)
}

func TestAuth_EmailVerificationFlow(t *testing.T) {
	f := newAuthFixture()
	ctx := context.Background()

	result, err := f.service.RegisterCustomer(ctx,
		registerReq("+251911000010", "verify@example.com", ""), "", "")
	require.NoError(t, err)
	assert.False(t, result.User.EmailVerified)

	code := f.emailMock.VerificationCodes["verify@example.com"]
	require.Len(t, code, 6)

	// Wrong code is rejected.
	err = f.service.VerifyEmail(ctx, dtos.VerifyEmailRequest{UserID: result.User.ID.String(), Code: "000000-wrong"})
	// (the stored code could theoretically be 000000; use a definitely-wrong value)
	if code == "000000" {
		err = f.service.VerifyEmail(ctx, dtos.VerifyEmailRequest{UserID: result.User.ID.String(), Code: "111111"})
	}
	require.Error(t, err)

	// Correct code verifies exactly once.
	require.NoError(t, f.service.VerifyEmail(ctx,
		dtos.VerifyEmailRequest{UserID: result.User.ID.String(), Code: code}))
	user, err := f.userRepo.FindByID(ctx, result.User.ID)
	require.NoError(t, err)
	assert.True(t, user.EmailVerified)
}

func TestAuth_PasswordResetFlow(t *testing.T) {
	f := newAuthFixture()
	ctx := context.Background()

	result, err := f.service.RegisterCustomer(ctx,
		registerReq("+251911000020", "reset@example.com", ""), "", "")
	require.NoError(t, err)
	oldRefresh := result.RefreshToken

	// Unknown account: no error, no code (existence not leaked).
	require.NoError(t, f.service.ForgotPassword(ctx,
		dtos.ForgotPasswordRequest{PhoneNumber: "+251911999999"}))
	assert.Empty(t, f.emailMock.ResetCodes)

	require.NoError(t, f.service.ForgotPassword(ctx,
		dtos.ForgotPasswordRequest{PhoneNumber: "+251911000020"}))
	code := f.emailMock.ResetCodes["reset@example.com"]
	require.Len(t, code, 6)

	// Wrong code must not change the password (the original stub accepted any code).
	wrong := "999999"
	if code == wrong {
		wrong = "111111"
	}
	err = f.service.ResetPassword(ctx, dtos.ResetPasswordRequest{
		PhoneNumber: "+251911000020", Code: wrong, NewPassword: "NewPassword123!",
	})
	require.Error(t, err)
	_, err = f.service.Login(ctx, dtos.LoginRequest{PhoneNumber: "+251911000020", Password: "Password123!"}, "", "")
	require.NoError(t, err)

	// Correct code resets; code is single-use; old refresh token is revoked.
	require.NoError(t, f.service.ResetPassword(ctx, dtos.ResetPasswordRequest{
		PhoneNumber: "+251911000020", Code: code, NewPassword: "NewPassword123!",
	}))
	err = f.service.ResetPassword(ctx, dtos.ResetPasswordRequest{
		PhoneNumber: "+251911000020", Code: code, NewPassword: "AnotherPassword1!",
	})
	require.Error(t, err)

	_, err = f.service.Login(ctx, dtos.LoginRequest{PhoneNumber: "+251911000020", Password: "Password123!"}, "", "")
	require.Error(t, err)
	_, err = f.service.Login(ctx, dtos.LoginRequest{PhoneNumber: "+251911000020", Password: "NewPassword123!"}, "", "")
	require.NoError(t, err)

	_, err = f.service.RefreshTokens(ctx, oldRefresh)
	require.Error(t, err)
}

func TestAuth_RefreshRotationAndReuseDetection(t *testing.T) {
	f := newAuthFixture()
	ctx := context.Background()

	result, err := f.service.RegisterCustomer(ctx, registerReq("+251911000030", "", ""), "", "")
	require.NoError(t, err)

	rotated, err := f.service.RefreshTokens(ctx, result.RefreshToken)
	require.NoError(t, err)
	assert.NotEqual(t, result.RefreshToken, rotated.RefreshToken)

	// Reusing the rotated-out token revokes everything, including the new one.
	_, err = f.service.RefreshTokens(ctx, result.RefreshToken)
	require.Error(t, err)
	_, err = f.service.RefreshTokens(ctx, rotated.RefreshToken)
	require.Error(t, err)
}

func TestAuth_LogoutRevokesRefreshToken(t *testing.T) {
	f := newAuthFixture()
	ctx := context.Background()

	result, err := f.service.RegisterCustomer(ctx, registerReq("+251911000040", "", ""), "", "")
	require.NoError(t, err)
	require.NoError(t, f.service.Logout(ctx, result.RefreshToken))
	_, err = f.service.RefreshTokens(ctx, result.RefreshToken)
	require.Error(t, err)
	// Logout is idempotent.
	require.NoError(t, f.service.Logout(ctx, result.RefreshToken))
}

func TestAuth_LoginUnknownPhoneGenericError(t *testing.T) {
	f := newAuthFixture()
	_, err := f.service.Login(context.Background(),
		dtos.LoginRequest{PhoneNumber: "+251911000099", Password: "whatever123"}, "", "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid credentials")
}
