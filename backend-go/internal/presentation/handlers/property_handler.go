package handlers

import (
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/application/ports"
	"delala-backend/internal/application/services"
	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/enums"
	"delala-backend/internal/presentation/common"
)

type PropertyHandler struct {
	propertyService ports.PropertyService
}

func NewPropertyHandler(propertyService ports.PropertyService) *PropertyHandler {
	return &PropertyHandler{propertyService: propertyService}
}

// sanitizePublicFilters ensures public listing can never leak drafts:
// only AVAILABLE (default), RESERVED and SOLD are honored publicly.
func sanitizePublicFilters(filters *dtos.PropertyFilters) {
	if filters.Status == nil {
		return
	}
	switch *filters.Status {
	case "AVAILABLE", "RESERVED", "SOLD":
		// allowed
	default:
		filters.Status = nil // falls back to AVAILABLE
	}
	if filters.PropertyType != nil {
		if _, err := enums.ParsePropertyType(*filters.PropertyType); err != nil {
			filters.PropertyType = nil
		}
	}
}

func clampPage(page, pageSize, defaultPageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = defaultPageSize
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}

func (h *PropertyHandler) List(c *gin.Context) {
	var filters dtos.PropertyFilters
	if err := c.ShouldBindQuery(&filters); err != nil {
		common.RespondValidationError(c, err)
		return
	}
	sanitizePublicFilters(&filters)
	page, pageSize := clampPage(filters.Page, filters.PageSize, 6)

	result, err := h.propertyService.List(c.Request.Context(), filters, page, pageSize)
	if err != nil {
		common.RespondError(c, err)
		return
	}
	items := make([]dtos.PropertyDTO, 0, len(result.Items))
	for _, item := range result.Items {
		items = append(items, services.PropertyWithMediaToDTO(item))
	}
	c.JSON(http.StatusOK, dtos.PaginatedPropertiesDTO{
		Items: items, Total: result.Total, Page: result.Page, PageSize: result.PageSize,
	})
}

func (h *PropertyHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		common.RespondBadRequest(c, "Invalid property ID")
		return
	}
	var viewerID *uuid.UUID
	if userID, ok := common.GetUserIDFromContext(c); ok {
		viewerID = &userID
	}
	property, err := h.propertyService.GetByID(c.Request.Context(), id, viewerID, common.GetUserRoleFromContext(c))
	if err != nil {
		common.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, services.PropertyWithMediaToDTO(property))
}

func (h *PropertyHandler) Create(c *gin.Context) {
	brokerID, ok := common.GetUserIDFromContext(c)
	if !ok {
		common.RespondUnauthorized(c)
		return
	}
	var req dtos.CreatePropertyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondValidationError(c, err)
		return
	}
	property, err := h.propertyService.Create(c.Request.Context(), brokerID, req)
	if err != nil {
		common.RespondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, services.PropertyWithMediaToDTO(property))
}

func (h *PropertyHandler) Update(c *gin.Context) {
	brokerID, ok := common.GetUserIDFromContext(c)
	if !ok {
		common.RespondUnauthorized(c)
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		common.RespondBadRequest(c, "Invalid property ID")
		return
	}
	var req dtos.UpdatePropertyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondValidationError(c, err)
		return
	}
	property, err := h.propertyService.Update(c.Request.Context(), id, brokerID, req)
	if err != nil {
		common.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, services.PropertyWithMediaToDTO(property))
}

// UpdateStatus publishes/unpublishes a property (PUT /properties/:id/status).
func (h *PropertyHandler) UpdateStatus(c *gin.Context) {
	brokerID, ok := common.GetUserIDFromContext(c)
	if !ok {
		common.RespondUnauthorized(c)
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		common.RespondBadRequest(c, "Invalid property ID")
		return
	}
	var req dtos.UpdatePropertyStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondValidationError(c, err)
		return
	}
	status, err := enums.ParsePropertyStatus(req.Status)
	if err != nil {
		common.RespondBadRequest(c, err.Error())
		return
	}
	property, err := h.propertyService.UpdateStatus(c.Request.Context(), id, brokerID, status)
	if err != nil {
		common.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, services.PropertyWithMediaToDTO(property))
}

func (h *PropertyHandler) Delete(c *gin.Context) {
	brokerID, ok := common.GetUserIDFromContext(c)
	if !ok {
		common.RespondUnauthorized(c)
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		common.RespondBadRequest(c, "Invalid property ID")
		return
	}
	if err := h.propertyService.DeleteByID(c.Request.Context(), id, brokerID); err != nil {
		common.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, dtos.SuccessResponse{Success: true, Message: "Property deleted successfully"})
}

func (h *PropertyHandler) GetFeatured(c *gin.Context) {
	properties, err := h.propertyService.GetFeatured(c.Request.Context(), common.Limit(c, 10, 50))
	if err != nil {
		common.RespondError(c, err)
		return
	}
	items := make([]dtos.PropertyDTO, 0, len(properties))
	for _, property := range properties {
		items = append(items, services.PropertyWithMediaToDTO(property))
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *PropertyHandler) GetMyProperties(c *gin.Context) {
	brokerID, ok := common.GetUserIDFromContext(c)
	if !ok {
		common.RespondUnauthorized(c)
		return
	}
	var filters dtos.PropertyFilters
	if err := c.ShouldBindQuery(&filters); err != nil {
		common.RespondValidationError(c, err)
		return
	}
	if filters.Status == nil || *filters.Status == "" {
		all := "ALL" // owners see drafts too
		filters.Status = &all
	}
	page, pageSize := clampPage(filters.Page, filters.PageSize, 6)

	properties, err := h.propertyService.GetByBrokerID(c.Request.Context(), brokerID, filters, page, pageSize)
	if err != nil {
		common.RespondError(c, err)
		return
	}
	total, err := h.propertyService.CountByBrokerID(c.Request.Context(), brokerID, filters)
	if err != nil {
		common.RespondError(c, err)
		return
	}
	items := make([]dtos.PropertyDTO, 0, len(properties))
	for _, property := range properties {
		items = append(items, services.PropertyWithMediaToDTO(property))
	}
	c.JSON(http.StatusOK, dtos.PaginatedPropertiesDTO{
		Items: items, Total: total, Page: page, PageSize: pageSize,
	})
}

func (h *PropertyHandler) GetSimilar(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		common.RespondBadRequest(c, "Invalid property ID")
		return
	}
	properties, err := h.propertyService.GetSimilar(c.Request.Context(), id, common.Limit(c, 6, 50))
	if err != nil {
		common.RespondError(c, err)
		return
	}
	items := make([]dtos.PropertyDTO, 0, len(properties))
	for _, property := range properties {
		items = append(items, services.PropertyWithMediaToDTO(property))
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *PropertyHandler) IncrementViews(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		common.RespondBadRequest(c, "Invalid property ID")
		return
	}
	var viewerID *uuid.UUID
	if userID, ok := common.GetUserIDFromContext(c); ok {
		viewerID = &userID
	}
	var sessionID *string
	if session := strings.TrimSpace(c.GetHeader("X-Session-Id")); session != "" && len(session) <= 255 {
		sessionID = &session
	}
	if err := h.propertyService.IncrementViews(c.Request.Context(), id, viewerID, sessionID); err != nil {
		common.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, dtos.SuccessResponse{Success: true, Message: "View recorded"})
}

func mediaToResponse(media *entities.PropertyMedia) dtos.MediaResponse {
	return dtos.MediaResponse{
		ID:           media.ID.String(),
		PropertyID:   media.PropertyID.String(),
		MediaType:    media.MediaType.String(),
		MediaURL:     media.MediaURL,
		ThumbnailURL: media.ThumbnailURL,
		DisplayOrder: media.DisplayOrder,
		CreatedAt:    media.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
}

// UploadMedia attaches media by URL (existing JSON shape).
func (h *PropertyHandler) UploadMedia(c *gin.Context) {
	brokerID, ok := common.GetUserIDFromContext(c)
	if !ok {
		common.RespondUnauthorized(c)
		return
	}
	var req dtos.UploadMediaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondValidationError(c, err)
		return
	}
	propertyID, err := uuid.Parse(req.PropertyID)
	if err != nil {
		common.RespondBadRequest(c, "Invalid property ID")
		return
	}
	media, err := h.propertyService.UploadMedia(c.Request.Context(), brokerID, propertyID, req)
	if err != nil {
		common.RespondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mediaToResponse(media))
}

// UploadMediaFile accepts a multipart file upload:
// fields: file (required), propertyId (required), displayOrder (optional).
func (h *PropertyHandler) UploadMediaFile(c *gin.Context) {
	brokerID, ok := common.GetUserIDFromContext(c)
	if !ok {
		common.RespondUnauthorized(c)
		return
	}
	propertyID, err := uuid.Parse(c.PostForm("propertyId"))
	if err != nil {
		common.RespondBadRequest(c, "Invalid property ID")
		return
	}
	fileHeader, err := c.FormFile("file")
	if err != nil {
		common.RespondBadRequest(c, "file field is required")
		return
	}
	if fileHeader.Size > services.MaxUploadBytes {
		common.RespondBadRequest(c, "file exceeds the 10 MiB limit")
		return
	}
	file, err := fileHeader.Open()
	if err != nil {
		common.RespondBadRequest(c, "could not read uploaded file")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, services.MaxUploadBytes+1))
	if err != nil {
		common.RespondBadRequest(c, "could not read uploaded file")
		return
	}
	var displayOrder *int
	if raw := c.PostForm("displayOrder"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 0 {
			common.RespondBadRequest(c, "displayOrder must be a non-negative integer")
			return
		}
		displayOrder = &parsed
	}
	media, err := h.propertyService.UploadMediaFile(c.Request.Context(), brokerID, propertyID,
		fileHeader.Filename, fileHeader.Header.Get("Content-Type"), data, displayOrder)
	if err != nil {
		common.RespondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mediaToResponse(media))
}

func (h *PropertyHandler) DeleteMedia(c *gin.Context) {
	brokerID, ok := common.GetUserIDFromContext(c)
	if !ok {
		common.RespondUnauthorized(c)
		return
	}
	propertyID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		common.RespondBadRequest(c, "Invalid property ID")
		return
	}
	mediaID, err := uuid.Parse(c.Param("mediaId"))
	if err != nil {
		common.RespondBadRequest(c, "Invalid media ID")
		return
	}
	if err := h.propertyService.DeleteMedia(c.Request.Context(), brokerID, propertyID, mediaID); err != nil {
		common.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, dtos.SuccessResponse{Success: true, Message: "Media deleted successfully"})
}

func (h *PropertyHandler) SetPrimaryMedia(c *gin.Context) {
	brokerID, ok := common.GetUserIDFromContext(c)
	if !ok {
		common.RespondUnauthorized(c)
		return
	}
	propertyID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		common.RespondBadRequest(c, "Invalid property ID")
		return
	}
	mediaID, err := uuid.Parse(c.Param("mediaId"))
	if err != nil {
		common.RespondBadRequest(c, "Invalid media ID")
		return
	}
	if err := h.propertyService.SetPrimaryMedia(c.Request.Context(), brokerID, propertyID, mediaID); err != nil {
		common.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, dtos.SuccessResponse{Success: true, Message: "Primary media updated successfully"})
}
