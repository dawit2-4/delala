package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/application/ports"
	"delala-backend/internal/domain/enums"
	derrors "delala-backend/internal/domain/errors"
	"delala-backend/internal/presentation/common"
)

type MarketInsightHandler struct {
	marketInsightService ports.MarketInsightService
}

func NewMarketInsightHandler(marketInsightService ports.MarketInsightService) *MarketInsightHandler {
	return &MarketInsightHandler{marketInsightService: marketInsightService}
}

func (h *MarketInsightHandler) GetAll(c *gin.Context) {
	observations, err := h.marketInsightService.GetAll(c.Request.Context())
	if err != nil {
		h.handleError(c, err)
		return
	}

	items := make([]dtos.MarketObservationDTO, len(observations))
	for i, o := range observations {
		var propertyType *string
		if o.PropertyType != nil {
			pt := o.PropertyType.String()
			propertyType = &pt
		}
		var priceEtb *int64
		if o.PriceEtb != nil {
			pe := o.PriceEtb.Cents()
			priceEtb = &pe
		}
		items[i] = dtos.MarketObservationDTO{
			ID:                o.ID.String(),
			Neighborhood:      o.Neighborhood,
			PropertyType:      propertyType,
			PriceEtb:          priceEtb,
			AreaSqm:           o.AreaSqm,
			ObservationDate:   o.ObservationDate.Format("2006-01-02T15:04:05Z"),
			SourceDescription: o.SourceDescription,
			CreatedAt:         o.CreatedAt.Format("2006-01-02T15:04:05Z"),
		}
	}

	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *MarketInsightHandler) GetNeighborhoodStats(c *gin.Context) {
	stats, err := h.marketInsightService.GetNeighborhoodStats(c.Request.Context())
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": stats})
}

func (h *MarketInsightHandler) Create(c *gin.Context) {
	// Admin only - would need role middleware
	var req dtos.CreateMarketObservationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	observation, err := h.marketInsightService.Create(c.Request.Context(), req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	var propertyType *string
	if observation.PropertyType != nil {
		pt := observation.PropertyType.String()
		propertyType = &pt
	}
	var priceEtb *int64
	if observation.PriceEtb != nil {
		pe := observation.PriceEtb.Cents()
		priceEtb = &pe
	}

	c.JSON(http.StatusCreated, dtos.MarketObservationDTO{
		ID:                observation.ID.String(),
		Neighborhood:      observation.Neighborhood,
		PropertyType:      propertyType,
		PriceEtb:          priceEtb,
		AreaSqm:           observation.AreaSqm,
		ObservationDate:   observation.ObservationDate.Format("2006-01-02T15:04:05Z"),
		SourceDescription: observation.SourceDescription,
		CreatedAt:         observation.CreatedAt.Format("2006-01-02T15:04:05Z"),
	})
}

func (h *MarketInsightHandler) Update(c *gin.Context) {
	// Admin only - would need role middleware
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid observation ID",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	var req dtos.CreateMarketObservationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	if err := h.marketInsightService.Update(c.Request.Context(), id, req); err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.SuccessResponse{
		Success: true,
		Message: "Market observation updated successfully",
	})
}

func (h *MarketInsightHandler) Delete(c *gin.Context) {
	// Admin only - would need role middleware
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid observation ID",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	if err := h.marketInsightService.DeleteByID(c.Request.Context(), id); err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.SuccessResponse{
		Success: true,
		Message: "Market observation deleted successfully",
	})
}

func (h *MarketInsightHandler) GetPriceTrends(c *gin.Context) {
	neighborhood := c.Query("neighborhood")
	if neighborhood == "" {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Neighborhood parameter required",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	var propertyType *enums.PropertyType
	if pt := c.Query("propertyType"); pt != "" {
		parsed := enums.PropertyType(pt)
		propertyType = &parsed
	}

	trends, err := h.marketInsightService.GetPriceTrends(c.Request.Context(), neighborhood, propertyType)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": trends})
}

func (h *MarketInsightHandler) handleError(c *gin.Context, err error) {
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