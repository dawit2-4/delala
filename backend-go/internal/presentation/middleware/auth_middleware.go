package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"delala-backend/internal/application/ports"
)

// AuthMiddleware creates a middleware that validates JWT access tokens
func AuthMiddleware(jwtService ports.JWTService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success":   false,
				"message":   "Authorization header required",
				"errorCode": "UNAUTHORIZED",
			})
			c.Abort()
			return
		}

		accessToken := strings.TrimPrefix(authHeader, "Bearer ")

		claims, err := jwtService.ValidateAccessToken(accessToken)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success":   false,
				"message":   "Invalid or expired token",
				"errorCode": "AUTHENTICATION_ERROR",
			})
			c.Abort()
			return
		}

		// Set user ID and role in context for handlers to use
		c.Set("userID", claims.UserID.String())
		c.Set("userRole", claims.Role)
		c.Next()
	}
}

// OptionalAuthMiddleware creates a middleware that optionally validates JWT access tokens
// If token is present and valid, sets user info; if not present or invalid, continues without user info
func OptionalAuthMiddleware(jwtService ports.JWTService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.Next()
			return
		}

		accessToken := strings.TrimPrefix(authHeader, "Bearer ")

		claims, err := jwtService.ValidateAccessToken(accessToken)
		if err != nil {
			c.Next()
			return
		}

		c.Set("userID", claims.UserID.String())
		c.Set("userRole", claims.Role)
		c.Next()
	}
}

// GetUserID extracts the user ID from the gin context
// Returns uuid.Nil and false if not set
func GetUserID(c *gin.Context) (string, bool) {
	userID, exists := c.Get("userID")
	if !exists {
		return "", false
	}
	return userID.(string), true
}

// GetUserRole extracts the user role from the gin context
// Returns empty string and false if not set
func GetUserRole(c *gin.Context) (string, bool) {
	role, exists := c.Get("userRole")
	if !exists {
		return "", false
	}
	return role.(string), true
}

// RequireRole creates a middleware that requires a specific role
func RequireRole(requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := GetUserRole(c)
		if !exists || role != requiredRole {
			c.JSON(http.StatusForbidden, gin.H{
				"success":   false,
				"message":   "Insufficient permissions",
				"errorCode": "FORBIDDEN",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequireAnyRole creates a middleware that requires one of the specified roles
func RequireAnyRole(roles ...string) gin.HandlerFunc {
	roleSet := make(map[string]bool)
	for _, r := range roles {
		roleSet[r] = true
	}

	return func(c *gin.Context) {
		role, exists := GetUserRole(c)
		if !exists || !roleSet[role] {
			c.JSON(http.StatusForbidden, gin.H{
				"success":   false,
				"message":   "Insufficient permissions",
				"errorCode": "FORBIDDEN",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

// IsAdmin checks if the current user has admin role
func IsAdmin(c *gin.Context) bool {
	role, exists := GetUserRole(c)
	return exists && role == "ADMIN"
}

// IsDelala checks if the current user has delala role
func IsDelala(c *gin.Context) bool {
	role, exists := GetUserRole(c)
	return exists && role == "DELALA"
}

// IsCustomer checks if the current user has customer role
func IsCustomer(c *gin.Context) bool {
	role, exists := GetUserRole(c)
	return exists && role == "CUSTOMER"
}