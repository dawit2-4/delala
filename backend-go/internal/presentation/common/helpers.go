package common

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"delala-backend/internal/application/dtos"
	derrors "delala-backend/internal/domain/errors"
)

func StringPtr(s string) *string {
	return &s
}

// GetUserIDFromContext extracts the authenticated user ID set by auth middleware.
func GetUserIDFromContext(c *gin.Context) (uuid.UUID, bool) {
	userIDStr, exists := c.Get("userID")
	if !exists {
		return uuid.Nil, false
	}
	value, ok := userIDStr.(string)
	if !ok {
		return uuid.Nil, false
	}
	userID, err := uuid.Parse(value)
	return userID, err == nil
}

// GetUserRoleFromContext extracts the authenticated role, if any.
func GetUserRoleFromContext(c *gin.Context) string {
	role, exists := c.Get("userRole")
	if !exists {
		return ""
	}
	value, _ := role.(string)
	return value
}

// RespondError maps domain errors to the consistent error shape without
// leaking internal details.
func RespondError(c *gin.Context, err error) {
	var domainErr *derrors.DomainError
	if errors.As(err, &domainErr) {
		status := http.StatusInternalServerError
		message := domainErr.Message
		switch domainErr.Code {
		case "VALIDATION_ERROR", "BUSINESS_RULE":
			status = http.StatusBadRequest
		case "UNAUTHORIZED", "AUTHENTICATION_ERROR":
			status = http.StatusUnauthorized
		case "FORBIDDEN":
			status = http.StatusForbidden
		case "NOT_FOUND":
			status = http.StatusNotFound
		case "CONFLICT":
			status = http.StatusConflict
		default:
			message = "Internal server error"
			log.Error().Err(err).Msg("Internal error")
		}
		c.JSON(status, dtos.ErrorResponse{
			Success:   false,
			Message:   message,
			ErrorCode: StringPtr(domainErr.Code),
		})
		return
	}
	log.Error().Err(err).Msg("Internal error")
	c.JSON(http.StatusInternalServerError, dtos.ErrorResponse{
		Success:   false,
		Message:   "Internal server error",
		ErrorCode: StringPtr("INTERNAL_ERROR"),
	})
}

// RespondValidationError reports a binding/validation failure, naming the
// offending fields (never echoing submitted values).
func RespondValidationError(c *gin.Context, err error) {
	response := dtos.ErrorResponse{
		Success:   false,
		Message:   "Invalid request body",
		ErrorCode: StringPtr("VALIDATION_ERROR"),
	}
	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		fields := make([]string, 0, len(validationErrs))
		for _, fieldErr := range validationErrs {
			fields = append(fields, fieldErr.Field()+" ("+fieldErr.Tag()+")")
		}
		if len(fields) > 0 {
			response.Details = StringPtr(strings.Join(fields, ", "))
		}
	}
	c.JSON(http.StatusBadRequest, response)
}

func RespondBadRequest(c *gin.Context, message string) {
	c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
		Success:   false,
		Message:   message,
		ErrorCode: StringPtr("VALIDATION_ERROR"),
	})
}

func RespondUnauthorized(c *gin.Context) {
	c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
		Success:   false,
		Message:   "Unauthorized",
		ErrorCode: StringPtr("UNAUTHORIZED"),
	})
}

// Pagination parses and clamps page/pageSize query parameters.
func Pagination(c *gin.Context, defaultPageSize int) (page, pageSize int) {
	page, pageSize = 1, defaultPageSize
	if parsed, err := strconv.Atoi(c.Query("page")); err == nil && parsed > 0 {
		page = parsed
	}
	if parsed, err := strconv.Atoi(c.Query("pageSize")); err == nil && parsed > 0 {
		pageSize = parsed
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}

// Limit parses and clamps a limit query parameter.
func Limit(c *gin.Context, defaultLimit, maxLimit int) int {
	limit := defaultLimit
	if parsed, err := strconv.Atoi(c.Query("limit")); err == nil && parsed > 0 {
		limit = parsed
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	return limit
}
