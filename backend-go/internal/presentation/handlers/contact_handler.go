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

type ContactHandler struct {
	contactService ports.ContactService
}

func NewContactHandler(contactService ports.ContactService) *ContactHandler {
	return &ContactHandler{contactService: contactService}
}

func (h *ContactHandler) GetBrokerContact(c *gin.Context) {
	userID, ok := common.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success: false,
			Message: "Unauthorized",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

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

	contact, err := h.contactService.GetBrokerContact(c.Request.Context(), delalaID, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, dtos.BrokerContactDTO{
		FullName: contact.FullName,
		Phone:    contact.Phone,
		WhatsApp: contact.WhatsApp,
	})
}

func (h *ContactHandler) RecordContactEvent(c *gin.Context) {
	userID, ok := common.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success: false,
			Message: "Unauthorized",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

	var req dtos.ContactEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	var propertyID *uuid.UUID
	if req.PropertyID != nil && *req.PropertyID != "" {
		pid, err := uuid.Parse(*req.PropertyID)
		if err != nil {
			c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
				Success: false,
				Message: "Invalid property ID",
				ErrorCode: common.StringPtr("VALIDATION_ERROR"),
			})
			return
		}
		propertyID = &pid
	}

	contactType := enums.ContactType(req.Type)
	if err := h.contactService.RecordContactEvent(c.Request.Context(), userID, propertyID, contactType); err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, dtos.SuccessResponse{
		Success: true,
		Message: "Contact event recorded",
	})
}

func (h *ContactHandler) GetBrokerContactEvents(c *gin.Context) {
	brokerID, ok := common.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success: false,
			Message: "Unauthorized",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

	events, err := h.contactService.GetBrokerContactEvents(c.Request.Context(), brokerID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	items := make([]gin.H, len(events))
	for i, e := range events {
		var propertyID string
		if e.PropertyID != nil {
			propertyID = e.PropertyID.String()
		}
		items[i] = gin.H{
			"id":            e.ID.String(),
			"userId":        e.UserID.String(),
			"propertyId":    propertyID,
			"contactType":   e.ContactType.String(),
			"createdAt":     e.CreatedAt.Format("2006-01-02T15:04:05Z"),
		}
	}

	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *ContactHandler) GetContactAnalytics(c *gin.Context) {
	brokerID, ok := common.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success: false,
			Message: "Unauthorized",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

	analytics, err := h.contactService.GetContactAnalytics(c.Request.Context(), brokerID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, analytics)
}

func (h *ContactHandler) handleError(c *gin.Context, err error) {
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