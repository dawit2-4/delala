package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/application/ports"
	derrors "delala-backend/internal/domain/errors"
	"delala-backend/internal/presentation/common"
)

type PropertyHandler struct {
	propertyService ports.PropertyService
}

func NewPropertyHandler(propertyService ports.PropertyService) *PropertyHandler {
	return &PropertyHandler{propertyService: propertyService}
}

func (h *PropertyHandler) List(c *gin.Context) {
	var filters dtos.PropertyFilters
	if err := c.ShouldBindQuery(&filters); err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid query parameters",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	page := 1
	pageSize := 6
	if filters.Page > 0 {
		page = filters.Page
	}
	if filters.PageSize > 0 {
		pageSize = filters.PageSize
	}

	result, err := h.propertyService.List(c.Request.Context(), filters, page, pageSize)
	if err != nil {
		h.handleError(c, err)
		return
	}

	// Convert to DTOs
	items := make([]dtos.PropertyDTO, len(result.Items))
	for i, item := range result.Items {
		items[i] = h.propertyWithMediaToDTO(item)
	}

	c.JSON(http.StatusOK, dtos.PaginatedPropertiesDTO{
		Items:    items,
		Total:    result.Total,
		Page:     result.Page,
		PageSize: result.PageSize,
	})
}

func (h *PropertyHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid property ID",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	property, err := h.propertyService.GetByID(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, h.propertyWithMediaToDTO(property))
}

func (h *PropertyHandler) Create(c *gin.Context) {
	brokerID, ok := common.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success: false,
			Message: "Unauthorized",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

	var req dtos.CreatePropertyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	property, err := h.propertyService.Create(c.Request.Context(), brokerID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, h.propertyWithMediaToDTO(property))
}

func (h *PropertyHandler) Update(c *gin.Context) {
	brokerID, ok := common.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success: false,
			Message: "Unauthorized",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid property ID",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	var req dtos.UpdatePropertyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	property, err := h.propertyService.Update(c.Request.Context(), id, brokerID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, h.propertyWithMediaToDTO(property))
}

func (h *PropertyHandler) Delete(c *gin.Context) {
	brokerID, ok := common.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success: false,
			Message: "Unauthorized",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid property ID",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	if err := h.propertyService.DeleteByID(c.Request.Context(), id, brokerID); err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.SuccessResponse{
		Success: true,
		Message: "Property deleted successfully",
	})
}

func (h *PropertyHandler) GetFeatured(c *gin.Context) {
	limit := 10
	if l := c.Query("limit"); l != "" {
		// parse limit
	}

	properties, err := h.propertyService.GetFeatured(c.Request.Context(), limit)
	if err != nil {
		h.handleError(c, err)
		return
	}

	items := make([]dtos.PropertyDTO, len(properties))
	for i, p := range properties {
		items[i] = h.propertyWithMediaToDTO(p)
	}

	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *PropertyHandler) GetMyProperties(c *gin.Context) {
	brokerID, ok := common.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success: false,
			Message: "Unauthorized",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

	var filters dtos.PropertyFilters
	if err := c.ShouldBindQuery(&filters); err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid query parameters",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	page := 1
	pageSize := 6
	if filters.Page > 0 {
		page = filters.Page
	}
	if filters.PageSize > 0 {
		pageSize = filters.PageSize
	}

	properties, err := h.propertyService.GetByBrokerID(c.Request.Context(), brokerID, filters, page, pageSize)
	if err != nil {
		h.handleError(c, err)
		return
	}

	total, err := h.propertyService.CountByBrokerID(c.Request.Context(), brokerID, filters)
	if err != nil {
		h.handleError(c, err)
		return
	}

	items := make([]dtos.PropertyDTO, len(properties))
	for i, p := range properties {
		items[i] = h.propertyWithMediaToDTO(p)
	}

	c.JSON(http.StatusOK, dtos.PaginatedPropertiesDTO{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *PropertyHandler) GetSimilar(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid property ID",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	brokerID, ok := common.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success: false,
			Message: "Unauthorized",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

	limit := 6
	if l := c.Query("limit"); l != "" {
		// parse limit
	}

	properties, err := h.propertyService.GetSimilar(c.Request.Context(), id, brokerID, limit)
	if err != nil {
		h.handleError(c, err)
		return
	}

	items := make([]dtos.PropertyDTO, len(properties))
	for i, p := range properties {
		items[i] = h.propertyWithMediaToDTO(p)
	}

	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *PropertyHandler) IncrementViews(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid property ID",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	if err := h.propertyService.IncrementViews(c.Request.Context(), id); err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.SuccessResponse{
		Success: true,
		Message: "View recorded",
	})
}

func (h *PropertyHandler) UploadMedia(c *gin.Context) {
	brokerID, ok := common.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success: false,
			Message: "Unauthorized",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

	var req dtos.UploadMediaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	propertyID, err := uuid.Parse(req.PropertyID)
	if err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid property ID",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	// Verify ownership
	property, err := h.propertyService.GetByID(c.Request.Context(), propertyID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	if property.Property.BrokerID != brokerID {
		c.JSON(http.StatusForbidden, dtos.ErrorResponse{
			Success: false,
			Message: "You can only upload media to your own properties",
			ErrorCode: common.StringPtr("FORBIDDEN"),
		})
		return
	}

	media, err := h.propertyService.UploadMedia(c.Request.Context(), propertyID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, dtos.MediaResponse{
		ID:           media.ID.String(),
		PropertyID:   media.PropertyID.String(),
		MediaType:    media.MediaType.String(),
		MediaURL:     media.MediaURL,
		ThumbnailURL: media.ThumbnailURL,
		DisplayOrder: media.DisplayOrder,
		CreatedAt:    media.CreatedAt.Format("2006-01-02T15:04:05Z"),
	})
}

func (h *PropertyHandler) DeleteMedia(c *gin.Context) {
	brokerID, ok := common.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success: false,
			Message: "Unauthorized",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

	propertyIDStr := c.Param("propertyId")
	propertyID, err := uuid.Parse(propertyIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid property ID",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	mediaIDStr := c.Param("mediaId")
	mediaID, err := uuid.Parse(mediaIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid media ID",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	// Verify ownership
	property, err := h.propertyService.GetByID(c.Request.Context(), propertyID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	if property.Property.BrokerID != brokerID {
		c.JSON(http.StatusForbidden, dtos.ErrorResponse{
			Success: false,
			Message: "You can only delete media from your own properties",
			ErrorCode: common.StringPtr("FORBIDDEN"),
		})
		return
	}

	if err := h.propertyService.DeleteMedia(c.Request.Context(), propertyID, mediaID); err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.SuccessResponse{
		Success: true,
		Message: "Media deleted successfully",
	})
}

func (h *PropertyHandler) SetPrimaryMedia(c *gin.Context) {
	brokerID, ok := common.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success: false,
			Message: "Unauthorized",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

	propertyIDStr := c.Param("propertyId")
	propertyID, err := uuid.Parse(propertyIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid property ID",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	mediaIDStr := c.Param("mediaId")
	mediaID, err := uuid.Parse(mediaIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid media ID",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	// Verify ownership
	property, err := h.propertyService.GetByID(c.Request.Context(), propertyID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	if property.Property.BrokerID != brokerID {
		c.JSON(http.StatusForbidden, dtos.ErrorResponse{
			Success: false,
			Message: "You can only update media on your own properties",
			ErrorCode: common.StringPtr("FORBIDDEN"),
		})
		return
	}

	if err := h.propertyService.SetPrimaryMedia(c.Request.Context(), propertyID, mediaID); err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.SuccessResponse{
		Success: true,
		Message: "Primary media updated successfully",
	})
}

func (h *PropertyHandler) propertyWithMediaToDTO(p *ports.PropertyWithMedia) dtos.PropertyDTO {
	var mediaDTOs []dtos.PropertyMediaDTO
	for _, m := range p.Media {
		mediaDTOs = append(mediaDTOs, dtos.PropertyMediaDTO{
			ID:           m.ID.String(),
			Type:         m.MediaType.String(),
			URL:          m.MediaURL,
			ThumbnailURL: m.ThumbnailURL,
			DisplayOrder: m.DisplayOrder,
			CreatedAt:    m.CreatedAt.Format("2006-01-02T15:04:05Z"),
		})
	}

	return dtos.PropertyDTO{
		ID:            p.Property.ID.String(),
		BrokerID:      p.Property.BrokerID.String(),
		Title:         p.Property.Title,
		Description:   p.Property.Description,
		PropertyType:  p.Property.PropertyType.String(),
		PriceEtb:      p.Property.PriceEtb.Cents(),
		Currency:      p.Property.Currency,
		Location:      p.Property.Location,
		Neighborhood:  p.Property.Neighborhood,
		City:          p.Property.City,
		AreaSqm:       p.Property.AreaSqm,
		Bedrooms:      p.Property.Bedrooms,
		Bathrooms:     p.Property.Bathrooms,
		ParkingSpaces: p.Property.ParkingSpaces,
		Status:        p.Property.Status.String(),
		IsFeatured:    p.Property.IsFeatured,
		Media:         mediaDTOs,
		Features:      p.Features,
		Views:         0, // Would need to fetch from views
		ListedAt:      p.Property.CreatedAt.Format("2006-01-02T15:04:05Z"),
		CreatedAt:     p.Property.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:     p.Property.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

func (h *PropertyHandler) handleError(c *gin.Context, err error) {
	log.Error().Err(err).Msg("Property handler error")

	var domainErr *derrors.DomainError
	if errors.As(err, &domainErr) {
		switch domainErr.Code {
		case "VALIDATION_ERROR":
			c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
				Success: false,
				Message: domainErr.Message,
				ErrorCode: common.StringPtr(domainErr.Code),
			})
		case "AUTHENTICATION_ERROR":
			c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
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
		case "NOT_FOUND":
			c.JSON(http.StatusNotFound, dtos.ErrorResponse{
				Success: false,
				Message: domainErr.Message,
				ErrorCode: common.StringPtr(domainErr.Code),
			})
		case "CONFLICT":
			c.JSON(http.StatusConflict, dtos.ErrorResponse{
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