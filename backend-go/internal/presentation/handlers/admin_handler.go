package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/application/ports"
	"delala-backend/internal/application/services"
	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/enums"
	"delala-backend/internal/presentation/common"
)

type AdminHandler struct {
	adminService ports.AdminService
}

func NewAdminHandler(adminService ports.AdminService) *AdminHandler {
	return &AdminHandler{adminService: adminService}
}

func actorID(c *gin.Context) (uuid.UUID, bool) {
	id, ok := common.GetUserIDFromContext(c)
	if !ok {
		common.RespondUnauthorized(c)
	}
	return id, ok
}

func userToInfo(user *entities.User) dtos.UserInfo {
	var email *string
	if user.Email != nil {
		value := user.Email.Value()
		email = &value
	}
	return dtos.UserInfo{
		ID: user.ID.String(), FullName: user.FullName,
		PhoneNumber: user.PhoneNumber.Value(), Email: email,
		Role: user.Role.String(), IsActive: user.IsActive,
		EmailVerified: user.EmailVerified,
		CreatedAt:     user.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
}

func (h *AdminHandler) CreateDelala(c *gin.Context) {
	var req struct {
		FullName    string  `json:"fullName" binding:"required"`
		PhoneNumber string  `json:"phoneNumber" binding:"required"`
		Email       *string `json:"email,omitempty" binding:"omitempty,email"`
		Password    string  `json:"password" binding:"required,min=10,max=72"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondValidationError(c, err)
		return
	}

	actor, ok := actorID(c)
	if !ok {
		return
	}
	user, err := h.adminService.CreateDelala(c.Request.Context(), actor, req.FullName, req.PhoneNumber, req.Email, req.Password)
	if err != nil {
		common.RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, userToInfo(user))
}

func (h *AdminHandler) ListDelalas(c *gin.Context) {
	delalas, err := h.adminService.ListDelalas(c.Request.Context())
	if err != nil {
		common.RespondError(c, err)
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
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success:   false,
			Message:   "Invalid delala ID",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	actor, ok := actorID(c)
	if !ok {
		return
	}
	if err := h.adminService.ActivateDelala(c.Request.Context(), actor, id); err != nil {
		common.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.SuccessResponse{
		Success: true,
		Message: "Broker activated successfully",
	})
}

func (h *AdminHandler) DeactivateDelala(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success:   false,
			Message:   "Invalid delala ID",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	actor, ok := actorID(c)
	if !ok {
		return
	}
	if err := h.adminService.DeactivateDelala(c.Request.Context(), actor, id); err != nil {
		common.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.SuccessResponse{
		Success: true,
		Message: "Broker deactivated successfully",
	})
}

func (h *AdminHandler) ListCustomers(c *gin.Context) {
	customers, err := h.adminService.ListCustomers(c.Request.Context())
	if err != nil {
		common.RespondError(c, err)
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
	analytics, err := h.adminService.GetPlatformAnalytics(c.Request.Context())
	if err != nil {
		common.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, analytics)
}

func (h *AdminHandler) GetAllUsers(c *gin.Context) {
	page, pageSize := common.Pagination(c, 20)
	users, total, err := h.adminService.GetAllUsers(c.Request.Context(), page, pageSize)
	if err != nil {
		common.RespondError(c, err)
		return
	}
	items := make([]dtos.UserInfo, 0, len(users))
	for _, user := range users {
		items = append(items, userToInfo(user))
	}
	c.JSON(http.StatusOK, gin.H{
		"items": items, "total": total, "page": page, "pageSize": pageSize,
	})
}

func (h *AdminHandler) UpdateUserRole(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success:   false,
			Message:   "Invalid user ID",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	var req struct {
		Role string `json:"role" binding:"required,oneof=CUSTOMER DELALA SUPER_ADMIN ADMIN"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondValidationError(c, err)
		return
	}

	role, err := enums.ParseUserRole(req.Role)
	if err != nil {
		common.RespondBadRequest(c, err.Error())
		return
	}
	actor, ok := actorID(c)
	if !ok {
		return
	}
	if err := h.adminService.UpdateUserRole(c.Request.Context(), actor, id, role); err != nil {
		common.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.SuccessResponse{
		Success: true,
		Message: "User role updated successfully",
	})
}

func (h *AdminHandler) GetAllProperties(c *gin.Context) {
	properties, err := h.adminService.GetAllProperties(c.Request.Context())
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

func (h *AdminHandler) FeatureProperty(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		common.RespondBadRequest(c, "Invalid property ID")
		return
	}
	// Body optional for back-compat: no body means feature the property.
	featured := true
	if c.Request.ContentLength > 0 {
		var req struct {
			IsFeatured *bool `json:"isFeatured"`
		}
		if err := c.ShouldBindJSON(&req); err == nil && req.IsFeatured != nil {
			featured = *req.IsFeatured
		}
	}
	actor, ok := actorID(c)
	if !ok {
		return
	}
	if err := h.adminService.FeatureProperty(c.Request.Context(), actor, id, featured); err != nil {
		common.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, dtos.SuccessResponse{Success: true, Message: "Property featured successfully"})
}

func (h *AdminHandler) DeleteProperty(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success:   false,
			Message:   "Invalid property ID",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	actor, ok := actorID(c)
	if !ok {
		return
	}
	if err := h.adminService.DeleteProperty(c.Request.Context(), actor, id); err != nil {
		common.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.SuccessResponse{
		Success: true,
		Message: "Property deleted successfully",
	})
}

func (h *AdminHandler) GetAllTransactions(c *gin.Context) {
	transactions, err := h.adminService.GetAllTransactions(c.Request.Context())
	if err != nil {
		common.RespondError(c, err)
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
			"finalSalePriceEtb":         t.FinalSalePriceEtb.ETBWhole(),
			"buyerCommissionRate":       t.BuyerCommissionRate,
			"sellerCommissionRate":      t.SellerCommissionRate,
			"buyerCommissionAmountEtb":  t.BuyerCommissionAmountEtb.ETBWhole(),
			"sellerCommissionAmountEtb": t.SellerCommissionAmountEtb.ETBWhole(),
			"transactionDate":           t.TransactionDate.UTC().Format("2006-01-02T15:04:05Z"),
			"paymentStatus":             t.PaymentStatus.String(),
			"createdAt":                 t.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		}
	}

	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *AdminHandler) UpdateTransactionStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success:   false,
			Message:   "Invalid transaction ID",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	var req struct {
		Status string `json:"status" binding:"required,oneof=PENDING PARTIAL COMPLETED FAILED REFUNDED"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondValidationError(c, err)
		return
	}

	status, err := enums.ParsePaymentStatus(req.Status)
	if err != nil {
		common.RespondBadRequest(c, err.Error())
		return
	}
	actor, ok := actorID(c)
	if !ok {
		return
	}
	if err := h.adminService.UpdateTransactionStatus(c.Request.Context(), actor, id, status); err != nil {
		common.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.SuccessResponse{
		Success: true,
		Message: "Transaction status updated successfully",
	})
}

func (h *AdminHandler) GetPlatformStats(c *gin.Context) {
	stats, err := h.adminService.GetPlatformStats(c.Request.Context())
	if err != nil {
		common.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, stats)
}

func (h *AdminHandler) GetAuditLogs(c *gin.Context) {
	limit := 50
	offset := 0
	limit = common.Limit(c, 50, 200)
	if o := c.Query("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	logs, err := h.adminService.GetAuditLogs(c.Request.Context(), limit, offset)
	if err != nil {
		common.RespondError(c, err)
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
			"createdAt":  l.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		}
	}

	c.JSON(http.StatusOK, gin.H{"items": items})
}
