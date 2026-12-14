package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/application/ports"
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
		common.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, analytics)
}

func (h *AnalyticsHandler) GetDelalaAnalytics(c *gin.Context) {
	delalaIDStr := c.Param("delalaId")
	delalaID, err := uuid.Parse(delalaIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success:   false,
			Message:   "Invalid delala ID",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	analytics, err := h.analyticsService.GetDelalaAnalytics(c.Request.Context(), delalaID)
	if err != nil {
		common.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, analytics)
}

func (h *AnalyticsHandler) GetMyAnalytics(c *gin.Context) {
	delalaID, ok := common.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success:   false,
			Message:   "Unauthorized",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

	analytics, err := h.analyticsService.GetDelalaAnalytics(c.Request.Context(), delalaID)
	if err != nil {
		common.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, analytics)
}

func (h *AnalyticsHandler) GetPropertyAnalytics(c *gin.Context) {
	delalaID, ok := common.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success:   false,
			Message:   "Unauthorized",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

	analytics, err := h.analyticsService.GetPropertyAnalytics(c.Request.Context(), delalaID)
	if err != nil {
		common.RespondError(c, err)
		return
	}
	if analytics == nil {
		analytics = []*dtos.PropertyAnalyticsDTO{}
	}
	c.JSON(http.StatusOK, analytics)
}

func (h *AnalyticsHandler) GetTopProperties(c *gin.Context) {
	topProperties, err := h.analyticsService.GetTopProperties(c.Request.Context(), common.Limit(c, 10, 50))
	if err != nil {
		common.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": topProperties})
}
