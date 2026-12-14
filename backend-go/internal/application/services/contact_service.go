package services

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"delala-backend/internal/application/ports"
	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/enums"
	"delala-backend/internal/domain/errors"
)

type ContactService struct {
	contactEventRepo  ports.ContactEventRepository
	delalaContactRepo ports.DelalaContactRepository
	userRepo          ports.UserRepository
	propertyRepo      ports.PropertyRepository
	auditLogRepo      ports.AuditLogRepository
}

func NewContactService(
	contactEventRepo ports.ContactEventRepository,
	delalaContactRepo ports.DelalaContactRepository,
	userRepo ports.UserRepository,
	propertyRepo ports.PropertyRepository,
	auditLogRepo ports.AuditLogRepository,
) *ContactService {
	return &ContactService{
		contactEventRepo:  contactEventRepo,
		delalaContactRepo: delalaContactRepo,
		userRepo:          userRepo,
		propertyRepo:      propertyRepo,
		auditLogRepo:      auditLogRepo,
	}
}

// GetBrokerContact reveals a broker's phone/WhatsApp to an authenticated
// user and records a PHONE_REVEAL event server-side. The contact row is
// created lazily from the broker's user record when missing.
func (s *ContactService) GetBrokerContact(ctx context.Context, delalaID, userID uuid.UUID) (*entities.DelalaContact, error) {
	broker, err := s.userRepo.FindByID(ctx, delalaID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find delala", err)
	}
	if broker == nil || broker.Role != enums.UserRoleDelala || !broker.IsActive {
		return nil, errors.NewNotFoundError("delala not found")
	}

	contact, err := s.delalaContactRepo.FindByUserID(ctx, delalaID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to get broker contact", err)
	}
	if contact == nil {
		contact = &entities.DelalaContact{
			ID:        uuid.New(),
			UserID:    &delalaID,
			FullName:  broker.FullName,
			Phone:     broker.PhoneNumber.Value(),
			WhatsApp:  broker.PhoneNumber.Value(),
			CreatedAt: time.Now(),
		}
		if err := s.delalaContactRepo.UpsertForUser(ctx, contact); err != nil {
			// Reveal still works from the user record even if persisting fails.
			log.Error().Err(err).Msg("Failed to persist delala contact")
		}
	}

	if err := s.RecordContactEvent(ctx, userID, nil, enums.ContactTypePhoneReveal); err != nil {
		log.Error().Err(err).Msg("Failed to record phone reveal event")
	}
	return contact, nil
}

func (s *ContactService) RecordContactEvent(ctx context.Context, userID uuid.UUID, propertyID *uuid.UUID, contactType enums.ContactType) error {
	if _, err := enums.ParseContactType(contactType.String()); err != nil {
		return errors.NewValidationError(err.Error())
	}
	if propertyID != nil {
		property, err := s.propertyRepo.FindByID(ctx, *propertyID)
		if err != nil {
			return errors.NewDatabaseError("failed to find property", err)
		}
		if property == nil {
			return errors.NewNotFoundError("property not found")
		}
	}
	event := &entities.ContactEvent{
		ID:          uuid.New(),
		UserID:      userID,
		PropertyID:  propertyID,
		ContactType: contactType,
		CreatedAt:   time.Now(),
	}
	if err := s.contactEventRepo.Save(ctx, event); err != nil {
		return errors.NewDatabaseError("failed to save contact event", err)
	}
	return nil
}

func (s *ContactService) GetBrokerContactEvents(ctx context.Context, brokerID uuid.UUID) ([]*entities.ContactEvent, error) {
	events, err := s.contactEventRepo.FindByBrokerID(ctx, brokerID, 100, 0)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find contact events", err)
	}
	return events, nil
}

func (s *ContactService) GetContactAnalytics(ctx context.Context, brokerID uuid.UUID) (map[string]int64, error) {
	analytics := map[string]int64{
		"phone_reveals":   0,
		"whatsapp_clicks": 0,
		"phone_clicks":    0,
	}
	for key, contactType := range map[string]enums.ContactType{
		"phone_reveals":   enums.ContactTypePhoneReveal,
		"whatsapp_clicks": enums.ContactTypeWhatsAppClick,
		"phone_clicks":    enums.ContactTypePhoneClick,
	} {
		count, err := s.contactEventRepo.CountByBrokerID(ctx, brokerID, contactType)
		if err != nil {
			return nil, errors.NewDatabaseError("failed to count contact events", err)
		}
		analytics[key] = count
	}
	return analytics, nil
}

var _ ports.ContactService = (*ContactService)(nil)
