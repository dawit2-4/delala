package services

import (
	"context"
	"strings"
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

func (s *InquiryService) Submit(ctx context.Context, userID uuid.UUID, req dtos.CreateInquiryRequest) (*dtos.InquiryDTO, error) {
	propertyID, err := uuid.Parse(req.PropertyID)
	if err != nil {
		return nil, errors.NewValidationError("invalid property ID")
	}
	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find property", err)
	}
	if property == nil || property.Status == enums.PropertyStatusInactive {
		return nil, errors.NewNotFoundError("property not found")
	}
	if property.BrokerID == userID {
		return nil, errors.NewValidationError("you cannot inquire about your own property")
	}
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find user", err)
	}
	if user == nil {
		return nil, errors.NewNotFoundError("user not found")
	}

	now := time.Now()
	inquiry := &entities.Inquiry{
		ID:         uuid.New(),
		UserID:     userID,
		PropertyID: propertyID,
		Message:    strings.TrimSpace(req.Message),
		Status:     enums.InquiryStatusNew,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := s.inquiryRepo.Save(ctx, inquiry); err != nil {
		return nil, errors.NewDatabaseError("failed to save inquiry", err)
	}
	writeAudit(ctx, s.auditLogRepo, &userID, "CREATE_INQUIRY", "inquiry", &inquiry.ID, nil,
		map[string]interface{}{"property_id": propertyID.String()}, "", "")

	go func() {
		broker, err := s.userRepo.FindByID(context.Background(), property.BrokerID)
		if err != nil || broker == nil || broker.Email == nil {
			return
		}
		body := "You have a new inquiry on your property \"" + property.Title + "\".\n\n" +
			user.FullName + " wrote:\n" + inquiry.Message + "\n"
		if err := s.emailService.SendEmail(broker.Email.Value(), "New inquiry on "+property.Title, body); err != nil {
			log.Error().Err(err).Msg("Failed to email broker about inquiry")
		}
	}()

	return &dtos.InquiryDTO{
		ID:            inquiry.ID.String(),
		PropertyID:    propertyID.String(),
		PropertyTitle: property.Title,
		CustomerID:    userID.String(),
		CustomerName:  user.FullName,
		CustomerPhone: user.PhoneNumber.Value(),
		Message:       inquiry.Message,
		Status:        inquiry.Status.String(),
		CreatedAt:     now.UTC().Format(time.RFC3339),
		UpdatedAt:     now.UTC().Format(time.RFC3339),
	}, nil
}

func (s *InquiryService) GetByUser(ctx context.Context, userID uuid.UUID, page, pageSize int) (*dtos.PaginatedInquiriesDTO, error) {
	items, err := s.inquiryRepo.FindDetailedByUserID(ctx, userID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find inquiries", err)
	}
	total, err := s.inquiryRepo.CountByUserID(ctx, userID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to count inquiries", err)
	}
	return &dtos.PaginatedInquiriesDTO{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

func (s *InquiryService) GetByBroker(ctx context.Context, brokerID uuid.UUID, page, pageSize int) (*dtos.PaginatedInquiriesDTO, error) {
	items, err := s.inquiryRepo.FindDetailedByBrokerID(ctx, brokerID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find broker inquiries", err)
	}
	total, err := s.inquiryRepo.CountByBrokerID(ctx, brokerID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to count broker inquiries", err)
	}
	return &dtos.PaginatedInquiriesDTO{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

func (s *InquiryService) GetByProperty(ctx context.Context, brokerID uuid.UUID, brokerRole string, propertyID uuid.UUID, page, pageSize int) (*dtos.PaginatedInquiriesDTO, error) {
	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find property", err)
	}
	if property == nil {
		return nil, errors.NewNotFoundError("property not found")
	}
	if property.BrokerID != brokerID && brokerRole != enums.UserRoleSuperAdmin.String() {
		return nil, errors.NewForbiddenError("you can only view inquiries for your own properties")
	}
	items, err := s.inquiryRepo.FindDetailedByPropertyID(ctx, propertyID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find inquiries", err)
	}
	total, err := s.inquiryRepo.CountByPropertyID(ctx, propertyID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to count inquiries", err)
	}
	return &dtos.PaginatedInquiriesDTO{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

func (s *InquiryService) UpdateStatus(ctx context.Context, id, brokerID uuid.UUID, brokerRole string, status enums.InquiryStatus) error {
	inquiry, err := s.inquiryRepo.FindByID(ctx, id)
	if err != nil {
		return errors.NewDatabaseError("failed to find inquiry", err)
	}
	if inquiry == nil {
		return errors.NewNotFoundError("inquiry not found")
	}
	property, err := s.propertyRepo.FindByID(ctx, inquiry.PropertyID)
	if err != nil {
		return errors.NewDatabaseError("failed to find property", err)
	}
	if property == nil {
		return errors.NewNotFoundError("property not found")
	}
	if property.BrokerID != brokerID && brokerRole != enums.UserRoleSuperAdmin.String() {
		return errors.NewForbiddenError("you can only update inquiries for your own properties")
	}

	oldStatus := inquiry.Status
	if err := s.inquiryRepo.UpdateStatus(ctx, id, status); err != nil {
		return errors.NewDatabaseError("failed to update inquiry", err)
	}
	writeAudit(ctx, s.auditLogRepo, &brokerID, "UPDATE_INQUIRY_STATUS", "inquiry", &id,
		map[string]interface{}{"status": oldStatus.String()},
		map[string]interface{}{"status": status.String()}, "", "")

	go func() {
		user, err := s.userRepo.FindByID(context.Background(), inquiry.UserID)
		if err != nil || user == nil || user.Email == nil {
			return
		}
		body := "Your inquiry about \"" + property.Title + "\" is now: " + status.String() + "\n"
		if err := s.emailService.SendEmail(user.Email.Value(), "Inquiry update: "+property.Title, body); err != nil {
			log.Error().Err(err).Msg("Failed to email customer about inquiry update")
		}
	}()
	return nil
}

var _ ports.InquiryService = (*InquiryService)(nil)
