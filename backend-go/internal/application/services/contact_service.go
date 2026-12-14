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

type ContactService struct {
	contactEventRepo   ports.ContactEventRepository
	delalaContactRepo  ports.DelalaContactRepository
	userRepo           ports.UserRepository
	propertyRepo       ports.PropertyRepository
	auditLogRepo       ports.AuditLogRepository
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

func (s *ContactService) GetBrokerContact(ctx context.Context, delalaID, userID uuid.UUID) (*entities.DelalaContact, error) {
	// Record contact event
	if err := s.RecordContactEvent(ctx, userID, nil, enums.ContactTypePhoneReveal); err != nil {
		log.Error().Err(err).Msg("Failed to record contact event")
	}

	contact, err := s.delalaContactRepo.GetPrimary(ctx)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to get primary contact", err)
	}
	if contact == nil {
		return nil, errors.NewNotFoundError("no primary contact found")
	}

	return contact, nil
}

func (s *ContactService) RecordContactEvent(ctx context.Context, userID uuid.UUID, propertyID *uuid.UUID, contactType enums.ContactType) error {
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

	// Log audit
	s.logAudit(ctx, &userID, "CONTACT_EVENT", "contact_event", &event.ID, nil, map[string]interface{}{
		"contact_type": contactType.String(),
		"property_id":  propertyID,
	}, "", "")

	return nil
}

func (s *ContactService) GetBrokerContactEvents(ctx context.Context, brokerID uuid.UUID) ([]*entities.ContactEvent, error) {
	// Get properties owned by broker
	properties, err := s.propertyRepo.FindByBrokerID(ctx, brokerID, dtos.PropertyFilters{}, 1000, 0)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find broker properties", err)
	}

	propertyIDs := make([]uuid.UUID, len(properties))
	for i, p := range properties {
		propertyIDs[i] = p.ID
	}

	// For now, return empty - would need to query contact events by property IDs
	// This would require a new repository method
	return []*entities.ContactEvent{}, nil
}

func (s *ContactService) GetContactAnalytics(ctx context.Context, brokerID uuid.UUID) (map[string]int64, error) {
	// Get properties owned by broker
	properties, err := s.propertyRepo.FindByBrokerID(ctx, brokerID, dtos.PropertyFilters{}, 1000, 0)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find broker properties", err)
	}

	analytics := make(map[string]int64)
	var totalPhoneReveals int64
	var totalWhatsAppClicks int64
	var totalPhoneClicks int64

	for _, prop := range properties {
		phoneReveals, err := s.contactEventRepo.CountByType(ctx, enums.ContactTypePhoneReveal, &prop.ID)
		if err != nil {
			log.Error().Err(err).Str("property_id", prop.ID.String()).Msg("Failed to count phone reveals")
			continue
		}
		whatsappClicks, err := s.contactEventRepo.CountByType(ctx, enums.ContactTypeWhatsAppClick, &prop.ID)
		if err != nil {
			log.Error().Err(err).Str("property_id", prop.ID.String()).Msg("Failed to count whatsapp clicks")
			continue
		}
		phoneClicks, err := s.contactEventRepo.CountByType(ctx, enums.ContactTypePhoneClick, &prop.ID)
		if err != nil {
			log.Error().Err(err).Str("property_id", prop.ID.String()).Msg("Failed to count phone clicks")
			continue
		}

		totalPhoneReveals += phoneReveals
		totalWhatsAppClicks += whatsappClicks
		totalPhoneClicks += phoneClicks
	}

	analytics["phone_reveals"] = totalPhoneReveals
	analytics["whatsapp_clicks"] = totalWhatsAppClicks
	analytics["phone_clicks"] = totalPhoneClicks

	return analytics, nil
}

func (s *ContactService) AddDelalaContact(ctx context.Context, contact *entities.DelalaContact) error {
	if err := s.delalaContactRepo.Save(ctx, contact); err != nil {
		return errors.NewDatabaseError("failed to save delala contact", err)
	}

	// Log audit
	s.logAudit(ctx, nil, "ADD_DELALA_CONTACT", "delala_contact", &contact.ID, nil, map[string]interface{}{
		"full_name": contact.FullName,
		"phone":     contact.Phone,
		"whatsapp":  contact.WhatsApp,
	}, "", "")

	return nil
}

func (s *ContactService) UpdateDelalaContact(ctx context.Context, contactID uuid.UUID, contact *entities.DelalaContact) error {
	contact.ID = contactID
	if err := s.delalaContactRepo.Update(ctx, contact); err != nil {
		return errors.NewDatabaseError("failed to update delala contact", err)
	}

	// Log audit
	s.logAudit(ctx, nil, "UPDATE_DELALA_CONTACT", "delala_contact", &contactID, map[string]interface{}{}, map[string]interface{}{
		"full_name": contact.FullName,
		"phone":     contact.Phone,
		"whatsapp":  contact.WhatsApp,
	}, "", "")

	return nil
}

func (s *ContactService) DeleteDelalaContact(ctx context.Context, contactID uuid.UUID) error {
	if err := s.delalaContactRepo.DeleteByID(ctx, contactID); err != nil {
		return errors.NewDatabaseError("failed to delete delala contact", err)
	}

	// Log audit
	s.logAudit(ctx, nil, "DELETE_DELALA_CONTACT", "delala_contact", &contactID, nil, nil, "", "")

	return nil
}

func (s *ContactService) SetPrimaryContact(ctx context.Context, contactID uuid.UUID) error {
	if err := s.delalaContactRepo.SetPrimary(ctx, contactID); err != nil {
		return errors.NewDatabaseError("failed to set primary contact", err)
	}

	// Log audit
	s.logAudit(ctx, nil, "SET_PRIMARY_CONTACT", "delala_contact", &contactID, nil, map[string]interface{}{
		"is_primary": true,
	}, "", "")

	return nil
}

func (s *ContactService) logAudit(ctx context.Context, userID *uuid.UUID, action, entityType string, entityID *uuid.UUID, oldValues, newValues interface{}, ipAddress, userAgent string) {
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