package common

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// StringPtr returns a pointer to the given string
func StringPtr(s string) *string {
	return &s
}

// GetUserIDFromContext extracts user ID from gin context (set by auth middleware)
func GetUserIDFromContext(c *gin.Context) (uuid.UUID, bool) {
	userIDStr, exists := c.Get("userID")
	if !exists {
		return uuid.Nil, false
	}
	userID, err := uuid.Parse(userIDStr.(string))
	return userID, err == nil
}