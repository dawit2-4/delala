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

type AdminHandler struct {
	adminService ports.AdminService
}

func NewAdminHandler(adminService ports.AdminService) *AdminHandler {
	return &AdminHandler{adminService: adminService}
}

func (h *AdminHandler) CreateDelala(c *gin.Context) {
	// Admin only - would need role middleware
	var req struct {
		FullName    string  `json:"fullName" binding:"required"`
		PhoneNumber string  `json:"phoneNumber" binding:"required"`
		Email       *string `json:"email,omitempty" binding:"omitempty,email"`
		Password    string  `json:"password" binding:"required,min=8"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	user, err := h.adminService.CreateDelala(c.Request.Context(), req.FullName, req.PhoneNumber, req.Email, req.Password)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, dtos.UserInfo{
		ID:           user.ID.String(),
		FullName:     user.FullName,
		PhoneNumber:  user.PhoneNumber.Value(),
		Email:        nil, // Would need to convert
		Role:         user.Role.String(),
		IsActive:     user.IsActive,
		CreatedAt:    user.CreatedAt.Format("2006-01-02T15:04:05Z"),
	})
}

func (h *AdminHandler) ListDelalas(c *gin.Context) {
	// Admin only
	delalas, err := h.adminService.ListDelalas(c.Request.Context())
	if err != nil {
		h.handleError(c, err)
		return
	}

	items := make([]dtos.UserInfo, len(delalas))
	for i, d := range delalas {
		var email *string
		if d.Email != nil {
			val := d.Email.Value()
			email = &val
		}
		items[i] = dtos.UserInfo{
			ID:          d.ID.String(),
			FullName:    d.FullName,
			PhoneNumber: d.PhoneNumber.Value(),
			Email:       email,
			Role:        d.Role.String(),
			IsActive:    d.IsActive,
			CreatedAt:   d.CreatedAt.Format("2006-01-02T15:04:05Z"),
		}
	}

	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *AdminHandler) ActivateDelala(c *gin.Context) {
	// Admin only
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid delala ID",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	if err := h.adminService.ActivateDelala(c.Request.Context(), id); err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.SuccessResponse{
		Success: true,
		Message: "Delala activated successfully",
	})
}

func (h *AdminHandler) DeactivateDelala(c *gin.Context) {
	// Admin only
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid delala ID",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	if err := h.adminService.DeactivateDelala(c.Request.Context(), id); err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.SuccessResponse{
		Success: true,
		Message: "Delala deactivated successfully",
	})
}

func (h *AdminHandler) ListCustomers(c *gin.Context) {
	// Admin only
	customers, err := h.adminService.ListCustomers(c.Request.Context())
	if err != nil {
		h.handleError(c, err)
		return
	}

	items := make([]dtos.UserInfo, len(customers))
	for i, c := range customers {
		var email *string
		if c.Email != nil {
			val := c.Email.Value()
			email = &val
		}
		items[i] = dtos.UserInfo{
			ID:          c.ID.String(),
			FullName:    c.FullName,
			PhoneNumber: c.PhoneNumber.Value(),
			Email:       email,
			Role:        c.Role.String(),
			IsActive:    c.IsActive,
			CreatedAt:   c.CreatedAt.Format("2006-01-02T15:04:05Z"),
		}
	}

	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *AdminHandler) GetPlatformAnalytics(c *gin.Context) {
	// Admin only
	analytics, err := h.adminService.GetPlatformAnalytics(c.Request.Context())
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, analytics)
}

func (h *AdminHandler) GetAllUsers(c *gin.Context) {
	// Admin only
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

	users, err := h.adminService.GetAllUsers(c.Request.Context())
	if err != nil {
		h.handleError(c, err)
		return
	}

	items := make([]dtos.UserInfo, len(users))
	for i, u := range users {
		var email *string
		if u.Email != nil {
			val := u.Email.Value()
			email = &val
		}
		items[i] = dtos.UserInfo{
			ID:          u.ID.String(),
			FullName:    u.FullName,
			PhoneNumber: u.PhoneNumber.Value(),
			Email:       email,
			Role:        u.Role.String(),
			IsActive:    u.IsActive,
			CreatedAt:   u.CreatedAt.Format("2006-01-02T15:04:05Z"),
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

func (h *AdminHandler) UpdateUserRole(c *gin.Context) {
	// Admin only
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid user ID",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	var req struct {
		Role string `json:"role" binding:"required,oneof=CUSTOMER DELALA ADMIN"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	role := enums.UserRole(req.Role)
	if err := h.adminService.UpdateUserRole(c.Request.Context(), id, role); err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.SuccessResponse{
		Success: true,
		Message: "User role updated successfully",
	})
}

func (h *AdminHandler) GetAllProperties(c *gin.Context) {
	// Admin only
	properties, err := h.adminService.GetAllProperties(c.Request.Context())
	if err != nil {
		h.handleError(c, err)
		return
	}

	items := make([]dtos.PropertyDTO, len(properties))
	for i, p := range properties {
		items[i] = dtos.PropertyDTO{
			ID:           p.ID.String(),
			BrokerID:     p.BrokerID.String(),
			Title:        p.Title,
			Description:  p.Description,
			PropertyType: p.PropertyType.String(),
			PriceEtb:     p.PriceEtb.Cents(),
			Currency:     p.Currency,
			Location:     p.Location,
			Neighborhood: p.Neighborhood,
			City:         p.City,
			AreaSqm:      p.AreaSqm,
			Bedrooms:     p.Bedrooms,
			Bathrooms:    p.Bathrooms,
			ParkingSpaces: p.ParkingSpaces,
			Status:       p.Status.String(),
			IsFeatured:   p.IsFeatured,
			CreatedAt:    p.CreatedAt.Format("2006-01-02T15:04:05Z"),
			UpdatedAt:    p.UpdatedAt.Format("2006-01-02T15:04:05Z"),
		}
	}

	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *AdminHandler) FeatureProperty(c *gin.Context) {
	// Admin only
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

	if err := h.adminService.FeatureProperty(c.Request.Context(), id); err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.SuccessResponse{
		Success: true,
		Message: "Property featured successfully",
	})
}

func (h *AdminHandler) DeleteProperty(c *gin.Context) {
	// Admin only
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

	if err := h.adminService.DeleteProperty(c.Request.Context(), id); err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.SuccessResponse{
		Success: true,
		Message: "Property deleted successfully",
	})
}

func (h *AdminHandler) GetAllTransactions(c *gin.Context) {
	// Admin only
	transactions, err := h.adminService.GetAllTransactions(c.Request.Context())
	if err != nil {
		h.handleError(c, err)
		return
	}

	items := make([]gin.H, len(transactions))
	for i, t := range transactions {
		var buyerID *string
		if t.BuyerID != nil {
			val := t.BuyerID.String()
			buyerID = &val
		}
		items[i] = gin.H{
			"id":                        t.ID.String(),
			"propertyId":                t.PropertyID.String(),
			"buyerId":                   buyerID,
			"sellerName":                t.SellerName,
			"finalSalePriceEtb":         t.FinalSalePriceEtb.Cents(),
			"buyerCommissionRate":       t.BuyerCommissionRate,
			"sellerCommissionRate":      t.SellerCommissionRate,
			"buyerCommissionAmountEtb":  t.BuyerCommissionAmountEtb.Cents(),
			"sellerCommissionAmountEtb": t.SellerCommissionAmountEtb.Cents(),
			"transactionDate":           t.TransactionDate.Format("2006-01-02T15:04:05Z"),
			"paymentStatus":             t.PaymentStatus.String(),
			"createdAt":                 t.CreatedAt.Format("2006-01-02T15:04:05Z"),
		}
	}

	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *AdminHandler) UpdateTransactionStatus(c *gin.Context) {
	// Admin only
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid transaction ID",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	var req struct {
		Status string `json:"status" binding:"required,oneof=PENDING COMPLETED FAILED REFUNDED"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	status := enums.PaymentStatus(req.Status)
	if err := h.adminService.UpdateTransactionStatus(c.Request.Context(), id, status); err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.SuccessResponse{
		Success: true,
		Message: "Transaction status updated successfully",
	})
}

func (h *AdminHandler) GetPlatformStats(c *gin.Context) {
	// Admin only
	stats, err := h.adminService.GetPlatformStats(c.Request.Context())
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, stats)
}

func (h *AdminHandler) GetAuditLogs(c *gin.Context) {
	// Admin only
	limit := 50
	offset := 0
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	if o := c.Query("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	logs, err := h.adminService.GetAuditLogs(c.Request.Context(), limit, offset)
	if err != nil {
		h.handleError(c, err)
		return
	}

	items := make([]gin.H, len(logs))
	for i, l := range logs {
		var userID *string
		if l.UserID != nil {
			val := l.UserID.String()
			userID = &val
		}
		var entityID *string
		if l.EntityID != nil {
			val := l.EntityID.String()
			entityID = &val
		}
		items[i] = gin.H{
			"id":         l.ID.String(),
			"userId":     userID,
			"action":     l.Action,
			"entityType": l.EntityType,
			"entityId":   entityID,
			"oldValues":  l.OldValues,
			"newValues":  l.NewValues,
			"ipAddress":  l.IPAddress,
			"userAgent":  l.UserAgent,
			"createdAt":  l.CreatedAt.Format("2006-01-02T15:04:05Z"),
		}
	}

	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *AdminHandler) handleError(c *gin.Context, err error) {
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