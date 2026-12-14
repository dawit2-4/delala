package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/application/ports"
	"delala-backend/internal/application/services"
	"delala-backend/internal/presentation/common"
)

type FavoriteHandler struct {
	favoriteService ports.FavoriteService
}

func NewFavoriteHandler(favoriteService ports.FavoriteService) *FavoriteHandler {
	return &FavoriteHandler{favoriteService: favoriteService}
}

func (h *FavoriteHandler) Add(c *gin.Context) {
	userID, ok := common.GetUserIDFromContext(c)
	if !ok {
		common.RespondUnauthorized(c)
		return
	}
	var req dtos.FavoriteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondValidationError(c, err)
		return
	}
	propertyID, err := uuid.Parse(req.PropertyID)
	if err != nil {
		common.RespondBadRequest(c, "Invalid property ID")
		return
	}
	if err := h.favoriteService.Add(c.Request.Context(), userID, propertyID); err != nil {
		common.RespondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, dtos.SuccessResponse{Success: true, Message: "Property added to favorites"})
}

func (h *FavoriteHandler) Remove(c *gin.Context) {
	userID, ok := common.GetUserIDFromContext(c)
	if !ok {
		common.RespondUnauthorized(c)
		return
	}
	propertyID, err := uuid.Parse(c.Param("propertyId"))
	if err != nil {
		common.RespondBadRequest(c, "Invalid property ID")
		return
	}
	if err := h.favoriteService.Remove(c.Request.Context(), userID, propertyID); err != nil {
		common.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, dtos.SuccessResponse{Success: true, Message: "Property removed from favorites"})
}

// List returns the actual favorited properties, paginated.
func (h *FavoriteHandler) List(c *gin.Context) {
	userID, ok := common.GetUserIDFromContext(c)
	if !ok {
		common.RespondUnauthorized(c)
		return
	}
	page, pageSize := common.Pagination(c, 20)
	result, err := h.favoriteService.ListProperties(c.Request.Context(), userID, page, pageSize)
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

func (h *FavoriteHandler) Check(c *gin.Context) {
	userID, ok := common.GetUserIDFromContext(c)
	if !ok {
		common.RespondUnauthorized(c)
		return
	}
	propertyID, err := uuid.Parse(c.Param("propertyId"))
	if err != nil {
		common.RespondBadRequest(c, "Invalid property ID")
		return
	}
	isFavorite, err := h.favoriteService.IsFavorite(c.Request.Context(), userID, propertyID)
	if err != nil {
		common.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"isFavorite": isFavorite})
}
