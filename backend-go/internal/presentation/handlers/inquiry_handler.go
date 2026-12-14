package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/application/ports"
	"delala-backend/internal/domain/enums"
	"delala-backend/internal/presentation/common"
)

type InquiryHandler struct {
	inquiryService ports.InquiryService
}

func NewInquiryHandler(inquiryService ports.InquiryService) *InquiryHandler {
	return &InquiryHandler{inquiryService: inquiryService}
}

func (h *InquiryHandler) Submit(c *gin.Context) {
	userID, ok := common.GetUserIDFromContext(c)
	if !ok {
		common.RespondUnauthorized(c)
		return
	}
	var req dtos.CreateInquiryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondValidationError(c, err)
		return
	}
	inquiry, err := h.inquiryService.Submit(c.Request.Context(), userID, req)
	if err != nil {
		common.RespondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, inquiry)
}

func (h *InquiryHandler) ListMyInquiries(c *gin.Context) {
	userID, ok := common.GetUserIDFromContext(c)
	if !ok {
		common.RespondUnauthorized(c)
		return
	}
	page, pageSize := common.Pagination(c, 20)
	result, err := h.inquiryService.GetByUser(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		common.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// ListForBrokerAll returns every inquiry across the caller's properties.
func (h *InquiryHandler) ListForBrokerAll(c *gin.Context) {
	brokerID, ok := common.GetUserIDFromContext(c)
	if !ok {
		common.RespondUnauthorized(c)
		return
	}
	page, pageSize := common.Pagination(c, 20)
	result, err := h.inquiryService.GetByBroker(c.Request.Context(), brokerID, page, pageSize)
	if err != nil {
		common.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// ListForBroker returns inquiries for one property the caller owns.
func (h *InquiryHandler) ListForBroker(c *gin.Context) {
	brokerID, ok := common.GetUserIDFromContext(c)
	if !ok {
		common.RespondUnauthorized(c)
		return
	}
	propertyID, err := uuid.Parse(c.Param("propertyId"))
	if err != nil {
		common.RespondBadRequest(c, "Invalid property ID")
		return
	}
	page, pageSize := common.Pagination(c, 20)
	result, err := h.inquiryService.GetByProperty(c.Request.Context(), brokerID,
		common.GetUserRoleFromContext(c), propertyID, page, pageSize)
	if err != nil {
		common.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *InquiryHandler) UpdateStatus(c *gin.Context) {
	brokerID, ok := common.GetUserIDFromContext(c)
	if !ok {
		common.RespondUnauthorized(c)
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		common.RespondBadRequest(c, "Invalid inquiry ID")
		return
	}
	var req dtos.UpdateInquiryStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondValidationError(c, err)
		return
	}
	status, err := enums.ParseInquiryStatus(req.Status)
	if err != nil {
		common.RespondBadRequest(c, err.Error())
		return
	}
	if err := h.inquiryService.UpdateStatus(c.Request.Context(), id, brokerID,
		common.GetUserRoleFromContext(c), status); err != nil {
		common.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, dtos.SuccessResponse{Success: true, Message: "Inquiry status updated successfully"})
}
