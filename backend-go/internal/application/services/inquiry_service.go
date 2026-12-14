package services

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/application/ports"
	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/enums"
	"delala-backend/internal/domain/errors"
)

type InquiryService struct {
	inquiryRepo  ports.InquiryRepository
	propertyRepo ports.PropertyRepository
	userRepo     ports.UserRepository
	auditLogRepo ports.AuditLogRepository
	emailService ports.EmailService
}

func NewInquiryService(
	inquiryRepo ports.InquiryRepository,
	propertyRepo ports.PropertyRepository,
	userRepo ports.UserRepository,
	auditLogRepo ports.AuditLogRepository,
	emailService ports.EmailService,
) *InquiryService {
	return &InquiryService{
		inquiryRepo:  inquiryRepo,
		propertyRepo: propertyRepo,
		userRepo:     userRepo,
		auditLogRepo: auditLogRepo,
		emailService: emailService,
	}
}

func (s *InquiryService) Submit(ctx context.Context, userID uuid.UUID, req dtos.CreateInquiryRequest) (*entities.Inquiry, error) {
	// Verify property exists
	propertyID, err := uuid.Parse(req.PropertyID)
	if err != nil {
		return nil, errors.NewValidationError("invalid property ID")
	}

	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find property", err)
	}
	if property == nil {
		return nil, errors.NewNotFoundError("property not found")
	}

	// Verify user exists
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find user", err)
	}
	if user == nil {
		return nil, errors.NewNotFoundError("user not found")
	}

	now := time.Now()
	inquiry := &entities.Inquiry{
		ID:        uuid.New(),
		UserID:    userID,
		PropertyID: propertyID,
		Message:   req.Message,
		Status:    enums.InquiryStatusNew,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.inquiryRepo.Save(ctx, inquiry); err != nil {
		return nil, errors.NewDatabaseError("failed to save inquiry", err)
	}

	// Log audit
	s.logAudit(ctx, &userID, "CREATE_INQUIRY", "inquiry", &inquiry.ID, nil, map[string]interface{}{
		"property_id": propertyID,
		"message":     req.Message,
	}, "", "")

	// Notify broker via email (async)
	go func() {
		broker, err := s.userRepo.FindByID(context.Background(), property.BrokerID)
		if err != nil {
			log.Error().Err(err).Msg("Failed to find broker for inquiry notification")
			return
		}
		if broker != nil && broker.Email != nil {
			_ = s.emailService.SendVerificationEmail(broker.Email.Value(), "You have a new inquiry on property: "+property.Title)
		}
	}()

	return inquiry, nil
}

func (s *InquiryService) GetByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entities.Inquiry, error) {
	inquiries, err := s.inquiryRepo.FindByUserID(ctx, userID, limit, offset)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find inquiries", err)
	}
	return inquiries, nil
}

func (s *InquiryService) GetByBroker(ctx context.Context, brokerID uuid.UUID, limit, offset int) ([]*entities.Inquiry, error) {
	inquiries, err := s.inquiryRepo.FindByBrokerID(ctx, brokerID, limit, offset)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find broker inquiries", err)
	}
	return inquiries, nil
}

func (s *InquiryService) GetAll(ctx context.Context, limit, offset int) ([]*entities.Inquiry, error) {
	inquiries, err := s.inquiryRepo.FindAll(ctx, limit, offset)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find inquiries", err)
	}
	return inquiries, nil
}

func (s *InquiryService) GetByID(ctx context.Context, id uuid.UUID) (*entities.Inquiry, error) {
	inquiry, err := s.inquiryRepo.FindByID(ctx, id)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find inquiry", err)
	}
	if inquiry == nil {
		return nil, errors.NewNotFoundError("inquiry not found")
	}
	return inquiry, nil
}

func (s *InquiryService) UpdateStatus(ctx context.Context, id, brokerID uuid.UUID, status enums.InquiryStatus) error {
	inquiry, err := s.inquiryRepo.FindByID(ctx, id)
	if err != nil {
		return errors.NewDatabaseError("failed to find inquiry", err)
	}
	if inquiry == nil {
		return errors.NewNotFoundError("inquiry not found")
	}

	// Verify broker owns the property
	property, err := s.propertyRepo.FindByID(ctx, inquiry.PropertyID)
	if err != nil {
		return errors.NewDatabaseError("failed to find property", err)
	}
	if property == nil {
		return errors.NewNotFoundError("property not found")
	}
	if property.BrokerID != brokerID {
		return errors.NewForbiddenError("you can only update inquiries for your own properties")
	}

	oldStatus := inquiry.Status
	inquiry.Status = status
	inquiry.UpdatedAt = time.Now()

	if err := s.inquiryRepo.Update(ctx, inquiry); err != nil {
		return errors.NewDatabaseError("failed to update inquiry", err)
	}

	// Log audit
	s.logAudit(ctx, &brokerID, "UPDATE_INQUIRY_STATUS", "inquiry", &id, map[string]interface{}{
		"status": oldStatus.String(),
	}, map[string]interface{}{
		"status": status.String(),
	}, "", "")

	// Notify user if status changed to CONTACTED or COMPLETED
	if status == enums.InquiryStatusContacted || status == enums.InquiryStatusCompleted {
		go func() {
			user, err := s.userRepo.FindByID(context.Background(), inquiry.UserID)
			if err != nil {
				log.Error().Err(err).Msg("Failed to find user for inquiry notification")
				return
			}
			if user != nil && user.Email != nil {
				_ = s.emailService.SendVerificationEmail(user.Email.Value(), "Your inquiry status has been updated to: "+status.String())
			}
		}()
	}

	return nil
}

func (s *InquiryService) Delete(ctx context.Context, id uuid.UUID) error {
	inquiry, err := s.inquiryRepo.FindByID(ctx, id)
	if err != nil {
		return errors.NewDatabaseError("failed to find inquiry", err)
	}
	if inquiry == nil {
		return errors.NewNotFoundError("inquiry not found")
	}

	if err := s.inquiryRepo.UpdateStatus(ctx, id, enums.InquiryStatusCancelled); err != nil {
		return errors.NewDatabaseError("failed to cancel inquiry", err)
	}

	// Log audit (userID would need to be passed - for now using inquiry.UserID)
	s.logAudit(ctx, &inquiry.UserID, "DELETE_INQUIRY", "inquiry", &id, map[string]interface{}{
		"property_id": inquiry.PropertyID,
	}, nil, "", "")

	return nil
}

func (s *InquiryService) logAudit(ctx context.Context, userID *uuid.UUID, action, entityType string, entityID *uuid.UUID, oldValues, newValues interface{}, ipAddress, userAgent string) {
	auditLog := &entities.AuditLog{
		ID:        uuid.New(),
		UserID:    userID,
		Action:    action,
		EntityType: entityType,
		EntityID:  entityID,
		OldValues: "{}",
		NewValues: "{}",
		IPAddress: ipAddress,
		UserAgent: userAgent,
		CreatedAt: time.Now(),
	}

	if err := s.auditLogRepo.Save(ctx, auditLog); err != nil {
		log.Error().Err(err).Msg("Failed to save audit log")
	}
}