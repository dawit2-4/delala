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
	"delala-backend/internal/domain/valueobjects"
)

type PropertyService struct {
	propertyRepo     ports.PropertyRepository
	propertyMediaRepo ports.PropertyMediaRepository
	userRepo         ports.UserRepository
	cloudinary       ports.CloudinaryService
	auditLogRepo     ports.AuditLogRepository
}

func NewPropertyService(
	propertyRepo ports.PropertyRepository,
	propertyMediaRepo ports.PropertyMediaRepository,
	userRepo ports.UserRepository,
	cloudinary ports.CloudinaryService,
	auditLogRepo ports.AuditLogRepository,
) *PropertyService {
	return &PropertyService{
		propertyRepo:      propertyRepo,
		propertyMediaRepo: propertyMediaRepo,
		userRepo:          userRepo,
		cloudinary:        cloudinary,
		auditLogRepo:      auditLogRepo,
	}
}

func (s *PropertyService) List(ctx context.Context, filters dtos.PropertyFilters, page, pageSize int) (*ports.PaginatedResult, error) {
	limit := pageSize
	offset := (page - 1) * pageSize

	properties, err := s.propertyRepo.FindAll(ctx, filters, limit, offset)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find properties", err)
	}

	total, err := s.propertyRepo.Count(ctx, filters)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to count properties", err)
	}

	// Get media and features for each property
	var items []*ports.PropertyWithMedia
	for _, prop := range properties {
		media, err := s.propertyMediaRepo.FindByPropertyID(ctx, prop.ID)
		if err != nil {
			log.Error().Err(err).Str("property_id", prop.ID.String()).Msg("Failed to get property media")
			media = []*entities.PropertyMedia{}
		}

		features, err := s.getPropertyFeatures(ctx, prop.ID)
		if err != nil {
			log.Error().Err(err).Str("property_id", prop.ID.String()).Msg("Failed to get property features")
			features = []string{}
		}

		items = append(items, &ports.PropertyWithMedia{
			Property: prop,
			Media:    media,
			Features: features,
		})
	}

	return &ports.PaginatedResult{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (s *PropertyService) GetByID(ctx context.Context, id uuid.UUID) (*ports.PropertyWithMedia, error) {
	property, err := s.propertyRepo.FindByID(ctx, id)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find property", err)
	}
	if property == nil {
		return nil, errors.NewNotFoundError("property not found")
	}

	media, err := s.propertyMediaRepo.FindByPropertyID(ctx, id)
	if err != nil {
		log.Error().Err(err).Str("property_id", id.String()).Msg("Failed to get property media")
		media = []*entities.PropertyMedia{}
	}

	features, err := s.getPropertyFeatures(ctx, id)
	if err != nil {
		log.Error().Err(err).Str("property_id", id.String()).Msg("Failed to get property features")
		features = []string{}
	}

	return &ports.PropertyWithMedia{
		Property: property,
		Media:    media,
		Features: features,
	}, nil
}

func (s *PropertyService) Create(ctx context.Context, brokerID uuid.UUID, req dtos.CreatePropertyRequest) (*ports.PropertyWithMedia, error) {
	// Verify broker exists and has DELALA role
	broker, err := s.userRepo.FindByID(ctx, brokerID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find broker", err)
	}
	if broker == nil {
		return nil, errors.NewNotFoundError("broker not found")
	}
	if broker.Role != enums.UserRoleDelala {
		return nil, errors.NewForbiddenError("only delalas can create properties")
	}

	// Parse enums
	propertyType, err := enums.ParsePropertyType(req.PropertyType)
	if err != nil {
		return nil, errors.NewValidationError(err.Error())
	}

	status, err := enums.ParsePropertyStatus(req.Status)
	if err != nil {
		return nil, errors.NewValidationError(err.Error())
	}

	// Create property
	now := time.Now()
	property := &entities.Property{
		ID:            uuid.New(),
		BrokerID:      brokerID,
		Title:         req.Title,
		Description:   req.Description,
		PropertyType:  propertyType,
		PriceEtb:      valueobjects.MoneyFromETB(float64(req.PriceEtb)),
		Currency:      req.Currency,
		Location:      req.Location,
		Neighborhood:  req.Neighborhood,
		City:          req.City,
		AreaSqm:       req.AreaSqm,
		Bedrooms:      req.Bedrooms,
		Bathrooms:     req.Bathrooms,
		ParkingSpaces: req.ParkingSpaces,
		Status:        status,
		IsFeatured:    req.IsFeatured,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.propertyRepo.Save(ctx, property); err != nil {
		return nil, errors.NewDatabaseError("failed to save property", err)
	}

	// Save features
	if len(req.Features) > 0 {
		if err := s.savePropertyFeatures(ctx, property.ID, req.Features); err != nil {
			log.Error().Err(err).Msg("Failed to save property features")
		}
	}

	// Log audit
	s.logAudit(ctx, &brokerID, "CREATE_PROPERTY", "property", &property.ID, nil, map[string]interface{}{
		"title":        property.Title,
		"property_type": property.PropertyType.String(),
		"price_etb":     property.PriceEtb.Cents(),
	}, "", "")

	return &ports.PropertyWithMedia{
		Property: property,
		Media:    []*entities.PropertyMedia{},
		Features: req.Features,
	}, nil
}

func (s *PropertyService) Update(ctx context.Context, id, brokerID uuid.UUID, req dtos.UpdatePropertyRequest) (*ports.PropertyWithMedia, error) {
	property, err := s.propertyRepo.FindByID(ctx, id)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find property", err)
	}
	if property == nil {
		return nil, errors.NewNotFoundError("property not found")
	}

	// Verify ownership
	if property.BrokerID != brokerID {
		return nil, errors.NewForbiddenError("you can only update your own properties")
	}

	// Store old values for audit
	oldValues := map[string]interface{}{
		"title":         property.Title,
		"description":   property.Description,
		"property_type": property.PropertyType.String(),
		"price_etb":     property.PriceEtb.Cents(),
		"status":        property.Status.String(),
		"is_featured":   property.IsFeatured,
	}

	// Update fields
	if req.Title != nil {
		property.Title = *req.Title
	}
	if req.Description != nil {
		property.Description = *req.Description
	}
	if req.PropertyType != nil {
		pt, err := enums.ParsePropertyType(*req.PropertyType)
		if err != nil {
			return nil, errors.NewValidationError(err.Error())
		}
		property.PropertyType = pt
	}
	if req.PriceEtb != nil {
		property.PriceEtb = valueobjects.MoneyFromETB(float64(*req.PriceEtb))
	}
	if req.Currency != nil {
		property.Currency = *req.Currency
	}
	if req.Location != nil {
		property.Location = *req.Location
	}
	if req.Neighborhood != nil {
		property.Neighborhood = *req.Neighborhood
	}
	if req.City != nil {
		property.City = *req.City
	}
	if req.AreaSqm != nil {
		property.AreaSqm = *req.AreaSqm
	}
	if req.Bedrooms != nil {
		property.Bedrooms = *req.Bedrooms
	}
	if req.Bathrooms != nil {
		property.Bathrooms = *req.Bathrooms
	}
	if req.ParkingSpaces != nil {
		property.ParkingSpaces = *req.ParkingSpaces
	}
	if req.Status != nil {
		status, err := enums.ParsePropertyStatus(*req.Status)
		if err != nil {
			return nil, errors.NewValidationError(err.Error())
		}
		property.Status = status
	}
	if req.IsFeatured != nil {
		property.IsFeatured = *req.IsFeatured
	}

	property.UpdatedAt = time.Now()

	if err := s.propertyRepo.Update(ctx, property); err != nil {
		return nil, errors.NewDatabaseError("failed to update property", err)
	}

	// Update features if provided
	if req.Features != nil {
		if err := s.savePropertyFeatures(ctx, property.ID, *req.Features); err != nil {
			log.Error().Err(err).Msg("Failed to update property features")
		}
	}

	// Prepare new values for audit
	newValues := map[string]interface{}{
		"title":         property.Title,
		"description":   property.Description,
		"property_type": property.PropertyType.String(),
		"price_etb":     property.PriceEtb.Cents(),
		"status":        property.Status.String(),
		"is_featured":   property.IsFeatured,
	}

	// Log audit
	s.logAudit(ctx, &brokerID, "UPDATE_PROPERTY", "property", &property.ID, oldValues, newValues, "", "")

	// Get media and features
	media, _ := s.propertyMediaRepo.FindByPropertyID(ctx, id)
	features, _ := s.getPropertyFeatures(ctx, id)

	return &ports.PropertyWithMedia{
		Property: property,
		Media:    media,
		Features: features,
	}, nil
}

func (s *PropertyService) DeleteByID(ctx context.Context, id, brokerID uuid.UUID) error {
	property, err := s.propertyRepo.FindByID(ctx, id)
	if err != nil {
		return errors.NewDatabaseError("failed to find property", err)
	}
	if property == nil {
		return errors.NewNotFoundError("property not found")
	}

	// Verify ownership
	if property.BrokerID != brokerID {
		return errors.NewForbiddenError("you can only delete your own properties")
	}

	if err := s.propertyRepo.DeleteByID(ctx, id); err != nil {
		return errors.NewDatabaseError("failed to delete property", err)
	}

	// Log audit
	s.logAudit(ctx, &brokerID, "DELETE_PROPERTY", "property", &id, map[string]interface{}{
		"title": property.Title,
	}, nil, "", "")

	return nil
}

func (s *PropertyService) GetFeatured(ctx context.Context, limit int) ([]*ports.PropertyWithMedia, error) {
	properties, err := s.propertyRepo.FindFeatured(ctx, limit)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find featured properties", err)
	}

	var items []*ports.PropertyWithMedia
	for _, prop := range properties {
		media, _ := s.propertyMediaRepo.FindByPropertyID(ctx, prop.ID)
		features, _ := s.getPropertyFeatures(ctx, prop.ID)
		items = append(items, &ports.PropertyWithMedia{
			Property: prop,
			Media:    media,
			Features: features,
		})
	}

	return items, nil
}

func (s *PropertyService) GetByBrokerID(ctx context.Context, brokerID uuid.UUID, filters dtos.PropertyFilters, page, pageSize int) ([]*ports.PropertyWithMedia, error) {
	limit := pageSize
	offset := (page - 1) * pageSize

	properties, err := s.propertyRepo.FindByBrokerID(ctx, brokerID, filters, limit, offset)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find broker properties", err)
	}

	var items []*ports.PropertyWithMedia
	for _, prop := range properties {
		media, _ := s.propertyMediaRepo.FindByPropertyID(ctx, prop.ID)
		features, _ := s.getPropertyFeatures(ctx, prop.ID)
		items = append(items, &ports.PropertyWithMedia{
			Property: prop,
			Media:    media,
			Features: features,
		})
	}

	return items, nil
}

func (s *PropertyService) CountByBrokerID(ctx context.Context, brokerID uuid.UUID, filters dtos.PropertyFilters) (int64, error) {
	return s.propertyRepo.CountByBrokerID(ctx, brokerID, filters)
}

func (s *PropertyService) GetSimilar(ctx context.Context, propertyID, brokerID uuid.UUID, limit int) ([]*ports.PropertyWithMedia, error) {
	properties, err := s.propertyRepo.FindSimilar(ctx, propertyID, brokerID, limit)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find similar properties", err)
	}

	var items []*ports.PropertyWithMedia
	for _, prop := range properties {
		media, _ := s.propertyMediaRepo.FindByPropertyID(ctx, prop.ID)
		features, _ := s.getPropertyFeatures(ctx, prop.ID)
		items = append(items, &ports.PropertyWithMedia{
			Property: prop,
			Media:    media,
			Features: features,
		})
	}

	return items, nil
}

func (s *PropertyService) IncrementViews(ctx context.Context, propertyID uuid.UUID) error {
	return s.propertyRepo.IncrementViews(ctx, propertyID)
}

func (s *PropertyService) UploadMedia(ctx context.Context, propertyID uuid.UUID, req dtos.UploadMediaRequest) (*entities.PropertyMedia, error) {
	// Verify property exists
	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find property", err)
	}
	if property == nil {
		return nil, errors.NewNotFoundError("property not found")
	}

	mediaType, err := enums.ParseMediaType(req.MediaType)
	if err != nil {
		return nil, errors.NewValidationError(err.Error())
	}

	// Get current max display order
	media, err := s.propertyMediaRepo.FindByPropertyID(ctx, propertyID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to get existing media", err)
	}
	displayOrder := req.DisplayOrder
	if displayOrder == 0 && len(media) > 0 {
		displayOrder = len(media)
	}

	now := time.Now()
	newMedia := &entities.PropertyMedia{
		ID:           uuid.New(),
		PropertyID:   propertyID,
		MediaType:    mediaType,
		MediaURL:     req.MediaURL,
		ThumbnailURL: req.ThumbnailURL,
		DisplayOrder: displayOrder,
		CreatedAt:    now,
	}

	if err := s.propertyMediaRepo.Save(ctx, newMedia); err != nil {
		return nil, errors.NewDatabaseError("failed to save media", err)
	}

	return newMedia, nil
}

func (s *PropertyService) DeleteMedia(ctx context.Context, propertyID, mediaID uuid.UUID) error {
	// Verify property exists
	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return errors.NewDatabaseError("failed to find property", err)
	}
	if property == nil {
		return errors.NewNotFoundError("property not found")
	}

	// Verify media belongs to property
	media, err := s.propertyMediaRepo.FindByID(ctx, mediaID)
	if err != nil {
		return errors.NewDatabaseError("failed to find media", err)
	}
	if media == nil || media.PropertyID != propertyID {
		return errors.NewNotFoundError("media not found for this property")
	}

	if err := s.propertyMediaRepo.DeleteByID(ctx, mediaID); err != nil {
		return errors.NewDatabaseError("failed to delete media", err)
	}

	return nil
}

func (s *PropertyService) SetPrimaryMedia(ctx context.Context, propertyID, mediaID uuid.UUID) error {
	// Verify property exists
	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return errors.NewDatabaseError("failed to find property", err)
	}
	if property == nil {
		return errors.NewNotFoundError("property not found")
	}

	// Verify media belongs to property
	media, err := s.propertyMediaRepo.FindByID(ctx, mediaID)
	if err != nil {
		return errors.NewDatabaseError("failed to find media", err)
	}
	if media == nil || media.PropertyID != propertyID {
		return errors.NewNotFoundError("media not found for this property")
	}

	// Get all media and reorder with the selected one first
	allMedia, err := s.propertyMediaRepo.FindByPropertyID(ctx, propertyID)
	if err != nil {
		return errors.NewDatabaseError("failed to get media", err)
	}

	// Move selected media to front
	var mediaIDs []uuid.UUID
	mediaIDs = append(mediaIDs, mediaID)
	for _, m := range allMedia {
		if m.ID != mediaID {
			mediaIDs = append(mediaIDs, m.ID)
		}
	}

	return s.propertyMediaRepo.Reorder(ctx, propertyID, mediaIDs)
}

func (s *PropertyService) getPropertyFeatures(ctx context.Context, propertyID uuid.UUID) ([]string, error) {
	// This would query the property_features table
	// For now, return empty slice
	return []string{}, nil
}

func (s *PropertyService) savePropertyFeatures(ctx context.Context, propertyID uuid.UUID, features []string) error {
	// This would save to property_features table
	// For now, just log
	log.Info().Str("property_id", propertyID.String()).Int("count", len(features)).Msg("Saving property features")
	return nil
}

func (s *PropertyService) logAudit(ctx context.Context, userID *uuid.UUID, action, entityType string, entityID *uuid.UUID, oldValues, newValues interface{}, ipAddress, userAgent string) {
	oldVals := "{}"
	newVals := "{}"

	auditLog := &entities.AuditLog{
		ID:        uuid.New(),
		UserID:    userID,
		Action:    action,
		EntityType: entityType,
		EntityID:  entityID,
		OldValues: oldVals,
		NewValues: newVals,
		IPAddress: ipAddress,
		UserAgent: userAgent,
		CreatedAt: time.Now(),
	}

	if err := s.auditLogRepo.Save(ctx, auditLog); err != nil {
		log.Error().Err(err).Msg("Failed to save audit log")
	}
}