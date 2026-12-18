package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/application/ports"
	"delala-backend/internal/domain/enums"
)

func googleIdentity(subject, email string, verified bool) *ports.GoogleIdentity {
	return &ports.GoogleIdentity{
		Subject: subject, Email: email, EmailVerified: verified, FullName: "Google User",
	}
}

func TestGoogle_NewUserCreatedAndRepeatLoginSameUser(t *testing.T) {
	f := newAuthFixture()
	ctx := context.Background()

	result, err := f.service.LoginWithGoogle(ctx, googleIdentity("sub-1", "new@example.com", true), "", "")
	require.NoError(t, err)
	assert.Equal(t, enums.UserRoleCustomer, result.User.Role)
	assert.True(t, result.User.EmailVerified)
	assert.Empty(t, result.User.PhoneNumber.Value())
	assert.Empty(t, result.User.PasswordHash)
	require.NotNil(t, result.User.GoogleSubject)
	assert.NotEmpty(t, result.AccessToken)
	assert.NotEmpty(t, result.RefreshToken)

	again, err := f.service.LoginWithGoogle(ctx, googleIdentity("sub-1", "new@example.com", true), "", "")
	require.NoError(t, err)
	assert.Equal(t, result.User.ID, again.User.ID, "repeat Google login must not duplicate the account")

	count, err := f.userRepo.CountAll(ctx)
	require.NoError(t, err)
	assert.EqualValues(t, 1, count)
}

func TestGoogle_UnverifiedEmailRejected(t *testing.T) {
	f := newAuthFixture()
	_, err := f.service.LoginWithGoogle(context.Background(),
		googleIdentity("sub-2", "unverified@example.com", false), "", "")
	require.Error(t, err)
	count, _ := f.userRepo.CountAll(context.Background())
	assert.EqualValues(t, 0, count)
}

func TestGoogle_VerifiedEmailLinksExistingBrokerPreservingRole(t *testing.T) {
	f := newAuthFixture()
	ctx := context.Background()
	registered, err := f.service.RegisterCustomer(ctx,
		registerReq("+251911000100", "broker@example.com", "DELALA"), "", "")
	require.NoError(t, err)
	require.Equal(t, enums.UserRoleDelala, registered.User.Role)

	result, err := f.service.LoginWithGoogle(ctx, googleIdentity("sub-broker", "broker@example.com", true), "", "")
	require.NoError(t, err)
	assert.Equal(t, registered.User.ID, result.User.ID)
	assert.Equal(t, enums.UserRoleDelala, result.User.Role, "linking must preserve the broker role")
	require.NotNil(t, result.User.GoogleSubject)
	assert.True(t, result.User.EmailVerified)
	assert.NotEmpty(t, result.User.PasswordHash, "password login must keep working after linking")

	// Password login still works for the linked account.
	_, err = f.service.Login(ctx, dtos.LoginRequest{PhoneNumber: "+251911000100", Password: "Password123!"}, "", "")
	require.NoError(t, err)
}

func TestGoogle_OnlyAccountPasswordLoginFailsGenericallyAndCanSetPassword(t *testing.T) {
	f := newAuthFixture()
	ctx := context.Background()
	result, err := f.service.LoginWithGoogle(ctx, googleIdentity("sub-3", "only@example.com", true), "", "")
	require.NoError(t, err)

	// No phone exists to log in with; a phone login for some other number
	// must not authenticate as this user, and change-password with a
	// wrong "current" password is not the path — setting the first
	// password from the authenticated session is.
	_, err = f.service.Login(ctx, dtos.LoginRequest{PhoneNumber: "+251911000999", Password: "Password123!"}, "", "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid credentials")

	require.NoError(t, f.service.ChangePassword(ctx, result.User.ID, dtos.ChangePasswordRequest{
		CurrentPassword: "", NewPassword: "BrandNewPass123!",
	}))
	user, err := f.userRepo.FindByID(ctx, result.User.ID)
	require.NoError(t, err)
	assert.NotEmpty(t, user.PasswordHash)

	// Now a current password is required for further changes.
	err = f.service.ChangePassword(ctx, result.User.ID, dtos.ChangePasswordRequest{
		CurrentPassword: "", NewPassword: "AnotherPass123!",
	})
	require.Error(t, err)
}

func TestGoogle_ExchangeCodeSingleUse(t *testing.T) {
	f := newAuthFixture()
	ctx := context.Background()
	result, err := f.service.LoginWithGoogle(ctx, googleIdentity("sub-4", "exchange@example.com", true), "", "")
	require.NoError(t, err)

	code, err := f.service.CreateGoogleExchangeCode(ctx, result.User.ID)
	require.NoError(t, err)
	require.NotEmpty(t, code)

	exchanged, err := f.service.ExchangeGoogleCode(ctx, code)
	require.NoError(t, err)
	assert.Equal(t, result.User.ID, exchanged.User.ID)
	assert.NotEmpty(t, exchanged.AccessToken)

	_, err = f.service.ExchangeGoogleCode(ctx, code)
	require.Error(t, err, "exchange code must be single-use")

	_, err = f.service.ExchangeGoogleCode(ctx, "not-a-real-code")
	require.Error(t, err)
}

func TestPasswordPolicy(t *testing.T) {
	accept := []string{
		"Password123!",   // all four classes
		"SecurePass123",  // upper+lower+digit
		"alllowercase1!", // lower+digit+symbol, 14 chars
	}
	for _, pw := range accept {
		assert.NoError(t, ValidateStrongPassword(pw), pw)
	}
	reject := []string{
		"short1!A",     // too short
		"alllowercase", // one class
		"lowercase123", // two classes
		"UPPERCASE123", // two classes
		"1234567890",   // one class
		"",             // empty
		"Password123!Password123!Password123!Password123!Password123!Password123!12345", // >72
	}
	for _, pw := range reject {
		assert.Error(t, ValidateStrongPassword(pw), pw)
	}
}

func TestRegister_WeakPasswordRejected(t *testing.T) {
	f := newAuthFixture()
	req := registerReq("+251911000200", "", "")
	req.Password = "lowercase123"
	_, err := f.service.RegisterCustomer(context.Background(), req, "", "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "password must")
}
