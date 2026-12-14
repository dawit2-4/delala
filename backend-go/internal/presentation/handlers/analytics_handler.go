package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/application/ports"
	derrors "delala-backend/internal/domain/errors"
	"delala-backend/internal/presentation/common"
)

type AnalyticsHandler struct {
	analyticsService ports.AnalyticsService
}

func NewAnalyticsHandler(analyticsService ports.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{analyticsService: analyticsService}
}

func (h *AnalyticsHandler) GetOverview(c *gin.Context) {
	// Admin only - would need role middleware
	analytics, err := h.analyticsService.GetOverviewAnalytics(c.Request.Context())
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, analytics)
}

func (h *AnalyticsHandler) GetDelalaAnalytics(c *gin.Context) {
	delalaIDStr := c.Param("delalaId")
	delalaID, err := uuid.Parse(delalaIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid delala ID",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	analytics, err := h.analyticsService.GetDelalaAnalytics(c.Request.Context(), delalaID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, analytics)
}

func (h *AnalyticsHandler) GetMyAnalytics(c *gin.Context) {
	delalaID, ok := common.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success: false,
			Message: "Unauthorized",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

	analytics, err := h.analyticsService.GetDelalaAnalytics(c.Request.Context(), delalaID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, analytics)
}

func (h *AnalyticsHandler) GetPropertyAnalytics(c *gin.Context) {
	delalaID, ok := common.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success: false,
			Message: "Unauthorized",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

	analytics, err := h.analyticsService.GetPropertyAnalytics(c.Request.Context(), delalaID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, analytics)
}

func (h *AnalyticsHandler) GetTopProperties(c *gin.Context) {
	limit := 10
	if l := c.Query("limit"); l != "" {
		// parse limit
	}

	topProperties, err := h.analyticsService.GetTopProperties(c.Request.Context(), limit)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": topProperties})
}

func (h *AnalyticsHandler) handleError(c *gin.Context, err error) {
	var domainErr *derrors.DomainError
	if errors.As(err, &domainErr) {
		switch domainErr.Code {
		case "VALIDATION_ERROR":
			c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
				Success: false,
				Message: domainErr.Message,
				ErrorCode: common.StringPtr(domainErr.Code),
			})
		case "NOT_FOUND":
			c.JSON(http.StatusNotFound, dtos.ErrorResponse{
				Success: false,
				Message: domainErr.Message,
				ErrorCode: common.StringPtr(domainErr.Code),
			})
		case "FORBIDDEN":
			c.JSON(http.StatusForbidden, dtos.ErrorResponse{
				Success: false,
				Message: domainErr.Message,
				ErrorCode: common.StringPtr(domainErr.Code),
			})
		default:
			c.JSON(http.StatusInternalServerError, dtos.ErrorResponse{
				Success: false,
				Message: "Internal server error",
				ErrorCode: common.StringPtr("INTERNAL_ERROR"),
			})
		}
		return
	}

	c.JSON(http.StatusInternalServerError, dtos.ErrorResponse{
		Success: false,
		Message: "Internal server error",
		ErrorCode: common.StringPtr("INTERNAL_ERROR"),
	})
}