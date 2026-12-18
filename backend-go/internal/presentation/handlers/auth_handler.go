package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/application/ports"
	"delala-backend/internal/domain/entities"
	"delala-backend/internal/presentation/common"
)

type AuthHandler struct {
	authService   ports.AuthService
	googleClient  ports.GoogleOAuthClient
	frontendURL   string
	secureCookies bool
}

// AuthHandlerOptions carries Google-login wiring. A nil/unconfigured
// GoogleClient disables the Google endpoints (providers reports false).
type AuthHandlerOptions struct {
	GoogleClient  ports.GoogleOAuthClient
	FrontendURL   string
	SecureCookies bool
}

func NewAuthHandler(authService ports.AuthService, options ...AuthHandlerOptions) *AuthHandler {
	h := &AuthHandler{authService: authService, frontendURL: "http://localhost:3000"}
	if len(options) > 0 {
		h.googleClient = options[0].GoogleClient
		if options[0].FrontendURL != "" {
			h.frontendURL = options[0].FrontendURL
		}
		h.secureCookies = options[0].SecureCookies
	}
	return h
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dtos.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondValidationError(c, err)
		return
	}

	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	result, err := h.authService.RegisterCustomer(c.Request.Context(), req, ipAddress, userAgent)
	if err != nil {
		common.RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, dtos.AuthResponse{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		User:         toUserInfo(result.User),
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dtos.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondValidationError(c, err)
		return
	}

	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	result, err := h.authService.Login(c.Request.Context(), req, ipAddress, userAgent)
	if err != nil {
		common.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.AuthResponse{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		User:         toUserInfo(result.User),
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refreshToken" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondValidationError(c, err)
		return
	}

	if err := h.authService.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		common.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.SuccessResponse{
		Success: true,
		Message: "Logged out successfully",
	})
}

func (h *AuthHandler) RefreshTokens(c *gin.Context) {
	var req dtos.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondValidationError(c, err)
		return
	}

	result, err := h.authService.RefreshTokens(c.Request.Context(), req.RefreshToken)
	if err != nil {
		common.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.AuthResponse{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		User:         toUserInfo(result.User),
	})
}

func (h *AuthHandler) GetCurrentUser(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success:   false,
			Message:   "Authorization header required",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

	accessToken := strings.TrimPrefix(authHeader, "Bearer ")

	user, err := h.authService.GetCurrentUser(c.Request.Context(), accessToken)
	if err != nil {
		common.RespondError(c, err)
		return
	}

	info := toUserInfo(user)
	c.JSON(http.StatusOK, dtos.MeResponse{
		ID: info.ID, FullName: info.FullName, PhoneNumber: info.PhoneNumber,
		Email: info.Email, Role: info.Role, IsActive: info.IsActive,
		EmailVerified: info.EmailVerified, HasPassword: info.HasPassword,
		GoogleLinked: info.GoogleLinked, CreatedAt: info.CreatedAt,
	})
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	userID, ok := common.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success:   false,
			Message:   "Unauthorized",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

	var req dtos.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondValidationError(c, err)
		return
	}

	if err := h.authService.ChangePassword(c.Request.Context(), userID, req); err != nil {
		common.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.SuccessResponse{
		Success: true,
		Message: "Password changed successfully",
	})
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var req dtos.ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondValidationError(c, err)
		return
	}

	if err := h.authService.ForgotPassword(c.Request.Context(), req); err != nil {
		common.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.SuccessResponse{
		Success: true,
		Message: "If the account exists, a reset code has been sent",
	})
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var req dtos.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondValidationError(c, err)
		return
	}

	if err := h.authService.ResetPassword(c.Request.Context(), req); err != nil {
		common.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.SuccessResponse{
		Success: true,
		Message: "Password reset successfully",
	})
}

func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	var req dtos.VerifyEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondValidationError(c, err)
		return
	}

	if err := h.authService.VerifyEmail(c.Request.Context(), req); err != nil {
		common.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.SuccessResponse{
		Success: true,
		Message: "Email verified successfully",
	})
}

func (h *AuthHandler) ResendVerification(c *gin.Context) {
	var req dtos.ResendVerificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondValidationError(c, err)
		return
	}

	if err := h.authService.ResendVerification(c.Request.Context(), req); err != nil {
		common.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.SuccessResponse{
		Success: true,
		Message: "If the account exists and is not verified, a verification code has been sent",
	})
}

func toUserInfo(user *entities.User) dtos.UserInfo {
	var email *string
	if user.Email != nil {
		val := user.Email.Value()
		email = &val
	}
	return dtos.UserInfo{
		ID:            user.ID.String(),
		FullName:      user.FullName,
		PhoneNumber:   user.PhoneNumber.Value(),
		Email:         email,
		Role:          user.Role.String(),
		IsActive:      user.IsActive,
		EmailVerified: user.EmailVerified,
		HasPassword:   user.PasswordHash != "",
		GoogleLinked:  user.GoogleSubject != nil,
		CreatedAt:     user.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
}
