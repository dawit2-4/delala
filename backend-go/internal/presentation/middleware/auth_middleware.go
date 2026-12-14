package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/application/ports"
	"delala-backend/internal/presentation/common"
)

func unauthorized(c *gin.Context, message, code string) {
	c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
		Success:   false,
		Message:   message,
		ErrorCode: common.StringPtr(code),
	})
	c.Abort()
}

// AuthMiddleware validates the Bearer access token.
func AuthMiddleware(jwtService ports.JWTService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			unauthorized(c, "Authorization header required", "UNAUTHORIZED")
			return
		}
		claims, err := jwtService.ValidateAccessToken(strings.TrimPrefix(authHeader, "Bearer "))
		if err != nil {
			unauthorized(c, "Invalid or expired token", "AUTHENTICATION_ERROR")
			return
		}
		c.Set("userID", claims.UserID.String())
		c.Set("userRole", claims.Role)
		c.Next()
	}
}

// OptionalAuthMiddleware sets user info when a valid token is present and
// continues anonymously otherwise.
func OptionalAuthMiddleware(jwtService ports.JWTService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") {
			if claims, err := jwtService.ValidateAccessToken(strings.TrimPrefix(authHeader, "Bearer ")); err == nil {
				c.Set("userID", claims.UserID.String())
				c.Set("userRole", claims.Role)
			}
		}
		c.Next()
	}
}

func GetUserID(c *gin.Context) (string, bool) {
	userID, exists := c.Get("userID")
	if !exists {
		return "", false
	}
	value, ok := userID.(string)
	return value, ok
}

func GetUserRole(c *gin.Context) (string, bool) {
	role, exists := c.Get("userRole")
	if !exists {
		return "", false
	}
	value, ok := role.(string)
	return value, ok
}

// normalizeRole maps the legacy ADMIN alias to SUPER_ADMIN.
func normalizeRole(role string) string {
	if role == "ADMIN" {
		return "SUPER_ADMIN"
	}
	return role
}

func RequireRole(requiredRole string) gin.HandlerFunc {
	return RequireAnyRole(requiredRole)
}

func RequireAnyRole(roles ...string) gin.HandlerFunc {
	roleSet := make(map[string]bool, len(roles))
	for _, role := range roles {
		roleSet[normalizeRole(role)] = true
	}
	return func(c *gin.Context) {
		role, exists := GetUserRole(c)
		if !exists || !roleSet[normalizeRole(role)] {
			c.JSON(http.StatusForbidden, dtos.ErrorResponse{
				Success:   false,
				Message:   "Insufficient permissions",
				ErrorCode: common.StringPtr("FORBIDDEN"),
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

func IsAdmin(c *gin.Context) bool {
	role, exists := GetUserRole(c)
	return exists && normalizeRole(role) == "SUPER_ADMIN"
}

func IsDelala(c *gin.Context) bool {
	role, exists := GetUserRole(c)
	return exists && role == "DELALA"
}

func IsCustomer(c *gin.Context) bool {
	role, exists := GetUserRole(c)
	return exists && role == "CUSTOMER"
}
