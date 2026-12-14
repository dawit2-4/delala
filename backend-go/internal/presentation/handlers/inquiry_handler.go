package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/application/ports"
	"delala-backend/internal/domain/enums"
	derrors "delala-backend/internal/domain/errors"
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
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success: false,
			Message: "Unauthorized",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

	var req dtos.CreateInquiryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	inquiry, err := h.inquiryService.Submit(c.Request.Context(), userID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, dtos.InquiryDTO{
		ID:            inquiry.ID.String(),
		PropertyID:    inquiry.PropertyID.String(),
		PropertyTitle: "",
		CustomerID:    inquiry.UserID.String(),
		CustomerName:  "",
		CustomerPhone: "",
		Message:       inquiry.Message,
		Status:        inquiry.Status.String(),
		CreatedAt:     inquiry.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:     inquiry.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	})
}

func (h *InquiryHandler) ListMyInquiries(c *gin.Context) {
	userID, ok := common.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success: false,
			Message: "Unauthorized",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

	page := 1
	pageSize := 20
	if p := c.Query("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}
	if ps := c.Query("pageSize"); ps != "" {
		if parsed, err := strconv.Atoi(ps); err == nil && parsed > 0 {
			pageSize = parsed
		}
	}

	inquiries, err := h.inquiryService.GetByUser(c.Request.Context(), userID, pageSize, (page-1)*pageSize)
	if err != nil {
		h.handleError(c, err)
		return
	}

	items := make([]dtos.InquiryDTO, len(inquiries))
	for i, inq := range inquiries {
		items[i] = dtos.InquiryDTO{
			ID:            inq.ID.String(),
			PropertyID:    inq.PropertyID.String(),
			PropertyTitle: "",
			CustomerID:    inq.UserID.String(),
			CustomerName:  "",
			CustomerPhone: "",
			Message:       inq.Message,
			Status:        inq.Status.String(),
			CreatedAt:     inq.CreatedAt.Format("2006-01-02T15:04:05Z"),
			UpdatedAt:     inq.UpdatedAt.Format("2006-01-02T15:04:05Z"),
		}
	}

	// Apply pagination
	start := (page - 1) * pageSize
	end := start + pageSize
	if start > len(items) {
		start = len(items)
	}
	if end > len(items) {
		end = len(items)
	}
	_ = items[start:end]

	c.JSON(http.StatusOK, dtos.PaginatedPropertiesDTO{
		Items:    []dtos.PropertyDTO{},
		Total:    int64(len(items)),
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *InquiryHandler) ListForBroker(c *gin.Context) {
	brokerID, ok := common.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success: false,
			Message: "Unauthorized",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

	page := 1
	pageSize := 20
	if p := c.Query("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}
	if ps := c.Query("pageSize"); ps != "" {
		if parsed, err := strconv.Atoi(ps); err == nil && parsed > 0 {
			pageSize = parsed
		}
	}

	inquiries, err := h.inquiryService.GetByBroker(c.Request.Context(), brokerID, pageSize, (page-1)*pageSize)
	if err != nil {
		h.handleError(c, err)
		return
	}

	items := make([]dtos.InquiryDTO, len(inquiries))
	for i, inq := range inquiries {
		items[i] = dtos.InquiryDTO{
			ID:            inq.ID.String(),
			PropertyID:    inq.PropertyID.String(),
			PropertyTitle: "",
			CustomerID:    inq.UserID.String(),
			CustomerName:  "",
			CustomerPhone: "",
			Message:       inq.Message,
			Status:        inq.Status.String(),
			CreatedAt:     inq.CreatedAt.Format("2006-01-02T15:04:05Z"),
			UpdatedAt:     inq.UpdatedAt.Format("2006-01-02T15:04:05Z"),
		}
	}

	// Apply pagination
	start := (page - 1) * pageSize
	end := start + pageSize
	if start > len(items) {
		start = len(items)
	}
	if end > len(items) {
		end = len(items)
	}

	c.JSON(http.StatusOK, dtos.PaginatedPropertiesDTO{
		Items:    []dtos.PropertyDTO{},
		Total:    int64(len(items)),
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *InquiryHandler) UpdateStatus(c *gin.Context) {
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
			Message: "Invalid inquiry ID",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	var req dtos.UpdateInquiryStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	status := enums.InquiryStatus(req.Status)
	if err := h.inquiryService.UpdateStatus(c.Request.Context(), id, brokerID, status); err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.SuccessResponse{
		Success: true,
		Message: "Inquiry status updated successfully",
	})
}

func (h *InquiryHandler) handleError(c *gin.Context, err error) {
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