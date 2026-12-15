package services

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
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

// MaxUploadBytes is the per-file media upload limit (10 MiB).
const MaxUploadBytes = 10 << 20

// allowedUploadTypes maps sniffed content types to file extensions.
var allowedUploadTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
	"video/mp4":  ".mp4",
	"video/webm": ".webm",
}

type PropertyService struct {
	propertyRepo      ports.PropertyRepository
	propertyMediaRepo ports.PropertyMediaRepository
	propertyViewRepo  ports.PropertyViewRepository
	userRepo          ports.UserRepository
	storage           ports.MediaStorage
	auditLogRepo      ports.AuditLogRepository
}

func NewPropertyService(
	propertyRepo ports.PropertyRepository,
	propertyMediaRepo ports.PropertyMediaRepository,
	propertyViewRepo ports.PropertyViewRepository,
	userRepo ports.UserRepository,
	storage ports.MediaStorage,
	auditLogRepo ports.AuditLogRepository,
) *PropertyService {
	return &PropertyService{
		propertyRepo:      propertyRepo,
		propertyMediaRepo: propertyMediaRepo,
		propertyViewRepo:  propertyViewRepo,
		userRepo:          userRepo,
		storage:           storage,
		auditLogRepo:      auditLogRepo,
	}
}

func (s *PropertyService) List(ctx context.Context, filters dtos.PropertyFilters, page, pageSize int) (*ports.PaginatedResult, error) {
	properties, err := s.propertyRepo.FindAll(ctx, filters, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find properties", err)
	}
	total, err := s.propertyRepo.Count(ctx, filters)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to count properties", err)
	}
	items, err := s.withMedia(ctx, properties)
	if err != nil {
		return nil, err
	}
	return &ports.PaginatedResult{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

// withMedia batch-loads media and features for a page of properties.
func (s *PropertyService) withMedia(ctx context.Context, properties []*entities.Property) ([]*ports.PropertyWithMedia, error) {
	items := make([]*ports.PropertyWithMedia, 0, len(properties))
	if len(properties) == 0 {
		return items, nil
	}
	ids := make([]uuid.UUID, len(properties))
	for i, property := range properties {
		ids[i] = property.ID
	}
	mediaByProperty, err := s.propertyMediaRepo.FindByPropertyIDs(ctx, ids)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to load property media", err)
	}
	featuresByProperty, err := s.propertyRepo.FindFeaturesForProperties(ctx, ids)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to load property features", err)
	}
	for _, property := range properties {
		media := mediaByProperty[property.ID]
		if media == nil {
			media = []*entities.PropertyMedia{}
		}
		features := featuresByProperty[property.ID]
		if features == nil {
			features = []string{}
		}
		items = append(items, &ports.PropertyWithMedia{
			Property: property, Media: media, Features: features,
		})
	}
	return items, nil
}

func (s *PropertyService) GetByID(ctx context.Context, id uuid.UUID, viewerID *uuid.UUID, viewerRole string) (*ports.PropertyWithMedia, error) {
	property, err := s.findVisible(ctx, id, viewerID, viewerRole)
	if err != nil {
		return nil, err
	}
	items, err := s.withMedia(ctx, []*entities.Property{property})
	if err != nil {
		return nil, err
	}
	return items[0], nil
}

// findVisible returns the property unless it is an unpublished draft the
// viewer may not see (drafts 404 for everyone but owner/admin).
func (s *PropertyService) findVisible(ctx context.Context, id uuid.UUID, viewerID *uuid.UUID, viewerRole string) (*entities.Property, error) {
	property, err := s.propertyRepo.FindByID(ctx, id)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find property", err)
	}
	if property == nil {
		return nil, errors.NewNotFoundError("property not found")
	}
	if property.Status == enums.PropertyStatusInactive {
		isOwner := viewerID != nil && *viewerID == property.BrokerID
		if !isOwner && viewerRole != enums.UserRoleSuperAdmin.String() {
			return nil, errors.NewNotFoundError("property not found")
		}
	}
	return property, nil
}

func (s *PropertyService) findOwned(ctx context.Context, id, brokerID uuid.UUID) (*entities.Property, error) {
	property, err := s.propertyRepo.FindByID(ctx, id)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find property", err)
	}
	if property == nil {
		return nil, errors.NewNotFoundError("property not found")
	}
	if property.BrokerID != brokerID {
		return nil, errors.NewForbiddenError("you can only manage your own properties")
	}
	return property, nil
}

// validateCoordinates enforces both-or-neither map coordinates within
// valid WGS84 ranges. NaN/Inf are rejected by the range comparisons being
// false for NaN, so check explicitly via the negated form.
func validateCoordinates(latitude, longitude *float64) error {
	if (latitude == nil) != (longitude == nil) {
		return errors.NewValidationError("latitude and longitude must be provided together")
	}
	if latitude == nil {
		return nil
	}
	if !(*latitude >= -90 && *latitude <= 90) {
		return errors.NewValidationError("latitude must be between -90 and 90")
	}
	if !(*longitude >= -180 && *longitude <= 180) {
		return errors.NewValidationError("longitude must be between -180 and 180")
	}
	return nil
}

func validateFeatures(features []string) ([]string, error) {
	if len(features) > 30 {
		return nil, errors.NewValidationError("at most 30 features are allowed")
	}
	seen := make(map[string]bool, len(features))
	cleaned := make([]string, 0, len(features))
	for _, feature := range features {
		feature = strings.TrimSpace(feature)
		if feature == "" {
			continue
		}
		if len(feature) > 100 {
			return nil, errors.NewValidationError("each feature must be at most 100 characters")
		}
		if seen[feature] {
			continue
		}
		seen[feature] = true
		cleaned = append(cleaned, feature)
	}
	return cleaned, nil
}

func (s *PropertyService) Create(ctx context.Context, brokerID uuid.UUID, req dtos.CreatePropertyRequest) (*ports.PropertyWithMedia, error) {
	broker, err := s.userRepo.FindByID(ctx, brokerID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find broker", err)
	}
	if broker == nil {
		return nil, errors.NewNotFoundError("broker not found")
	}
	if broker.Role != enums.UserRoleDelala && broker.Role != enums.UserRoleSuperAdmin {
		return nil, errors.NewForbiddenError("only delalas can create properties")
	}
	if !broker.IsActive {
		return nil, errors.NewForbiddenError("account is deactivated")
	}

	propertyType, err := enums.ParsePropertyType(req.PropertyType)
	if err != nil {
		return nil, errors.NewValidationError(err.Error())
	}
	status := enums.PropertyStatusInactive // draft by default
	if req.Status != "" {
		status, err = enums.ParsePropertyStatus(req.Status)
		if err != nil {
			return nil, errors.NewValidationError(err.Error())
		}
	}
	currency := strings.ToUpper(strings.TrimSpace(req.Currency))
	if currency == "" {
		currency = "ETB"
	}
	features, err := validateFeatures(req.Features)
	if err != nil {
		return nil, err
	}
	if err := validateCoordinates(req.Latitude, req.Longitude); err != nil {
		return nil, err
	}

	now := time.Now()
	property := &entities.Property{
		ID:            uuid.New(),
		BrokerID:      brokerID,
		Title:         strings.TrimSpace(req.Title),
		Description:   req.Description,
		PropertyType:  propertyType,
		PriceEtb:      valueobjects.MoneyFromWholeETB(req.PriceEtb),
		Currency:      currency,
		Location:      strings.TrimSpace(req.Location),
		Neighborhood:  strings.TrimSpace(req.Neighborhood),
		City:          strings.TrimSpace(req.City),
		AreaSqm:       req.AreaSqm,
		Bedrooms:      req.Bedrooms,
		Bathrooms:     req.Bathrooms,
		ParkingSpaces: req.ParkingSpaces,
		Latitude:      req.Latitude,
		Longitude:     req.Longitude,
		Status:        status,
		IsFeatured:    false, // only an admin can feature a property
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := s.propertyRepo.Save(ctx, property); err != nil {
		return nil, errors.NewDatabaseError("failed to save property", err)
	}
	if len(features) > 0 {
		if err := s.propertyRepo.ReplaceFeatures(ctx, property.ID, features); err != nil {
			return nil, errors.NewDatabaseError("failed to save property features", err)
		}
	}

	writeAudit(ctx, s.auditLogRepo, &brokerID, "CREATE_PROPERTY", "property", &property.ID, nil,
		map[string]interface{}{
			"title": property.Title, "property_type": property.PropertyType.String(),
			"price_etb": property.PriceEtb.ETBWhole(), "status": property.Status.String(),
		}, "", "")

	return &ports.PropertyWithMedia{
		Property: property, Media: []*entities.PropertyMedia{}, Features: features,
	}, nil
}

func (s *PropertyService) Update(ctx context.Context, id, brokerID uuid.UUID, req dtos.UpdatePropertyRequest) (*ports.PropertyWithMedia, error) {
	property, err := s.findOwned(ctx, id, brokerID)
	if err != nil {
		return nil, err
	}
	oldValues := map[string]interface{}{
		"title": property.Title, "price_etb": property.PriceEtb.ETBWhole(),
		"status": property.Status.String(),
	}

	if req.Title != nil {
		property.Title = strings.TrimSpace(*req.Title)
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
		property.PriceEtb = valueobjects.MoneyFromWholeETB(*req.PriceEtb)
	}
	if req.Currency != nil {
		property.Currency = strings.ToUpper(strings.TrimSpace(*req.Currency))
	}
	if req.Location != nil {
		property.Location = strings.TrimSpace(*req.Location)
	}
	if req.Neighborhood != nil {
		property.Neighborhood = strings.TrimSpace(*req.Neighborhood)
	}
	if req.City != nil {
		property.City = strings.TrimSpace(*req.City)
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
	if req.ClearCoordinates {
		property.Latitude = nil
		property.Longitude = nil
	} else if req.Latitude != nil || req.Longitude != nil {
		if err := validateCoordinates(req.Latitude, req.Longitude); err != nil {
			return nil, err
		}
		property.Latitude = req.Latitude
		property.Longitude = req.Longitude
	}
	if req.Status != nil {
		status, err := enums.ParsePropertyStatus(*req.Status)
		if err != nil {
			return nil, errors.NewValidationError(err.Error())
		}
		property.Status = status
	}
	// req.IsFeatured is intentionally ignored: featuring is admin-only.
	property.UpdatedAt = time.Now()

	if err := s.propertyRepo.Update(ctx, property); err != nil {
		return nil, errors.NewDatabaseError("failed to update property", err)
	}
	if req.Features != nil {
		features, err := validateFeatures(*req.Features)
		if err != nil {
			return nil, err
		}
		if err := s.propertyRepo.ReplaceFeatures(ctx, property.ID, features); err != nil {
			return nil, errors.NewDatabaseError("failed to update property features", err)
		}
	}

	writeAudit(ctx, s.auditLogRepo, &brokerID, "UPDATE_PROPERTY", "property", &property.ID,
		oldValues, map[string]interface{}{
			"title": property.Title, "price_etb": property.PriceEtb.ETBWhole(),
			"status": property.Status.String(),
		}, "", "")

	return s.GetByID(ctx, id, &brokerID, "")
}

func (s *PropertyService) UpdateStatus(ctx context.Context, id, brokerID uuid.UUID, status enums.PropertyStatus) (*ports.PropertyWithMedia, error) {
	property, err := s.findOwned(ctx, id, brokerID)
	if err != nil {
		return nil, err
	}
	oldStatus := property.Status
	property.Status = status
	property.UpdatedAt = time.Now()
	if err := s.propertyRepo.Update(ctx, property); err != nil {
		return nil, errors.NewDatabaseError("failed to update property status", err)
	}
	writeAudit(ctx, s.auditLogRepo, &brokerID, "UPDATE_PROPERTY_STATUS", "property", &property.ID,
		map[string]interface{}{"status": oldStatus.String()},
		map[string]interface{}{"status": status.String()}, "", "")
	return s.GetByID(ctx, id, &brokerID, "")
}

func (s *PropertyService) DeleteByID(ctx context.Context, id, brokerID uuid.UUID) error {
	property, err := s.findOwned(ctx, id, brokerID)
	if err != nil {
		return err
	}
	return s.deleteProperty(ctx, property, brokerID, "DELETE_PROPERTY")
}

// deleteProperty is shared by owner and admin deletion.
func (s *PropertyService) deleteProperty(ctx context.Context, property *entities.Property, actorID uuid.UUID, action string) error {
	hasTransactions, err := s.propertyRepo.HasTransactions(ctx, property.ID)
	if err != nil {
		return errors.NewDatabaseError("failed to check property transactions", err)
	}
	if hasTransactions {
		return errors.NewConflictError("property has transactions and cannot be deleted")
	}
	media, _ := s.propertyMediaRepo.FindByPropertyID(ctx, property.ID)
	if err := s.propertyRepo.DeleteByID(ctx, property.ID); err != nil {
		return errors.NewDatabaseError("failed to delete property", err)
	}
	for _, item := range media {
		if err := s.storage.Delete(ctx, item.MediaURL); err != nil {
			log.Error().Err(err).Msg("Failed to delete stored media file")
		}
	}
	writeAudit(ctx, s.auditLogRepo, &actorID, action, "property", &property.ID,
		map[string]interface{}{"title": property.Title}, nil, "", "")
	return nil
}

func (s *PropertyService) GetFeatured(ctx context.Context, limit int) ([]*ports.PropertyWithMedia, error) {
	properties, err := s.propertyRepo.FindFeatured(ctx, limit)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find featured properties", err)
	}
	return s.withMedia(ctx, properties)
}

func (s *PropertyService) GetByBrokerID(ctx context.Context, brokerID uuid.UUID, filters dtos.PropertyFilters, page, pageSize int) ([]*ports.PropertyWithMedia, error) {
	properties, err := s.propertyRepo.FindByBrokerID(ctx, brokerID, filters, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find broker properties", err)
	}
	return s.withMedia(ctx, properties)
}

func (s *PropertyService) CountByBrokerID(ctx context.Context, brokerID uuid.UUID, filters dtos.PropertyFilters) (int64, error) {
	return s.propertyRepo.CountByBrokerID(ctx, brokerID, filters)
}

func (s *PropertyService) GetSimilar(ctx context.Context, propertyID uuid.UUID, limit int) ([]*ports.PropertyWithMedia, error) {
	property, err := s.findVisible(ctx, propertyID, nil, "")
	if err != nil {
		return nil, err
	}
	properties, err := s.propertyRepo.FindSimilar(ctx, property, limit)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find similar properties", err)
	}
	return s.withMedia(ctx, properties)
}

func (s *PropertyService) IncrementViews(ctx context.Context, propertyID uuid.UUID, viewerID *uuid.UUID, sessionID *string) error {
	if _, err := s.findVisible(ctx, propertyID, viewerID, ""); err != nil {
		return err
	}
	view := &entities.PropertyView{
		ID:                uuid.New(),
		PropertyID:        propertyID,
		UserID:            viewerID,
		SessionIdentifier: sessionID,
		CreatedAt:         time.Now(),
	}
	if err := s.propertyViewRepo.Save(ctx, view); err != nil {
		return errors.NewDatabaseError("failed to record view", err)
	}
	return nil
}

func validateMediaURL(raw string) error {
	if strings.HasPrefix(raw, "/uploads/") {
		return nil
	}
	parsed, err := url.Parse(raw)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return errors.NewValidationError("mediaUrl must be an http(s) URL or an uploaded file path")
	}
	return nil
}

func (s *PropertyService) nextDisplayOrder(ctx context.Context, propertyID uuid.UUID, requested *int) (int, error) {
	if requested != nil {
		return *requested, nil
	}
	media, err := s.propertyMediaRepo.FindByPropertyID(ctx, propertyID)
	if err != nil {
		return 0, errors.NewDatabaseError("failed to get existing media", err)
	}
	return len(media), nil
}

func (s *PropertyService) UploadMedia(ctx context.Context, brokerID, propertyID uuid.UUID, req dtos.UploadMediaRequest) (*entities.PropertyMedia, error) {
	if _, err := s.findOwned(ctx, propertyID, brokerID); err != nil {
		return nil, err
	}
	mediaType, err := enums.ParseMediaType(req.MediaType)
	if err != nil {
		return nil, errors.NewValidationError(err.Error())
	}
	if err := validateMediaURL(req.MediaURL); err != nil {
		return nil, err
	}
	if req.ThumbnailURL != nil && *req.ThumbnailURL != "" {
		if err := validateMediaURL(*req.ThumbnailURL); err != nil {
			return nil, err
		}
	}
	displayOrder, err := s.nextDisplayOrder(ctx, propertyID, req.DisplayOrder)
	if err != nil {
		return nil, err
	}
	media := &entities.PropertyMedia{
		ID:           uuid.New(),
		PropertyID:   propertyID,
		MediaType:    mediaType,
		MediaURL:     req.MediaURL,
		ThumbnailURL: req.ThumbnailURL,
		DisplayOrder: displayOrder,
		CreatedAt:    time.Now(),
	}
	if err := s.propertyMediaRepo.Save(ctx, media); err != nil {
		return nil, errors.NewDatabaseError("failed to save media", err)
	}
	return media, nil
}

// UploadMediaFile validates and stores an uploaded file, then attaches it.
func (s *PropertyService) UploadMediaFile(ctx context.Context, brokerID, propertyID uuid.UUID, filename, contentType string, data []byte, displayOrder *int) (*entities.PropertyMedia, error) {
	if _, err := s.findOwned(ctx, propertyID, brokerID); err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, errors.NewValidationError("uploaded file is empty")
	}
	if len(data) > MaxUploadBytes {
		return nil, errors.NewValidationError(fmt.Sprintf("file exceeds the %d MiB limit", MaxUploadBytes>>20))
	}
	// Sniff the real content type; never trust the client's claim or the
	// filename extension alone.
	sniffed := http.DetectContentType(data)
	if sniffed == "application/octet-stream" && len(data) >= 12 &&
		string(data[4:8]) == "ftyp" {
		sniffed = "video/mp4" // DetectContentType does not know MP4
	}
	ext, ok := allowedUploadTypes[sniffed]
	if !ok {
		return nil, errors.NewValidationError("unsupported file type: only JPEG, PNG, WebP, GIF, MP4 and WebM are allowed")
	}
	if claimedExt := strings.ToLower(filepath.Ext(filename)); claimedExt != "" &&
		claimedExt != ext && !(ext == ".jpg" && claimedExt == ".jpeg") {
		return nil, errors.NewValidationError("file extension does not match file content")
	}

	mediaURL, err := s.storage.Upload(ctx, data, ext, sniffed)
	if err != nil {
		return nil, errors.NewExternalServiceError("failed to store uploaded file", err)
	}
	mediaType := enums.MediaTypeImage
	if strings.HasPrefix(sniffed, "video/") {
		mediaType = enums.MediaTypeVideo
	}
	order, err := s.nextDisplayOrder(ctx, propertyID, displayOrder)
	if err != nil {
		_ = s.storage.Delete(ctx, mediaURL)
		return nil, err
	}
	media := &entities.PropertyMedia{
		ID:           uuid.New(),
		PropertyID:   propertyID,
		MediaType:    mediaType,
		MediaURL:     mediaURL,
		DisplayOrder: order,
		CreatedAt:    time.Now(),
	}
	if err := s.propertyMediaRepo.Save(ctx, media); err != nil {
		_ = s.storage.Delete(ctx, mediaURL)
		return nil, errors.NewDatabaseError("failed to save media", err)
	}
	return media, nil
}

func (s *PropertyService) DeleteMedia(ctx context.Context, brokerID, propertyID, mediaID uuid.UUID) error {
	if _, err := s.findOwned(ctx, propertyID, brokerID); err != nil {
		return err
	}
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
	if err := s.storage.Delete(ctx, media.MediaURL); err != nil {
		log.Error().Err(err).Msg("Failed to delete stored media file")
	}
	return nil
}

func (s *PropertyService) SetPrimaryMedia(ctx context.Context, brokerID, propertyID, mediaID uuid.UUID) error {
	if _, err := s.findOwned(ctx, propertyID, brokerID); err != nil {
		return err
	}
	media, err := s.propertyMediaRepo.FindByID(ctx, mediaID)
	if err != nil {
		return errors.NewDatabaseError("failed to find media", err)
	}
	if media == nil || media.PropertyID != propertyID {
		return errors.NewNotFoundError("media not found for this property")
	}
	allMedia, err := s.propertyMediaRepo.FindByPropertyID(ctx, propertyID)
	if err != nil {
		return errors.NewDatabaseError("failed to get media", err)
	}
	mediaIDs := []uuid.UUID{mediaID}
	for _, item := range allMedia {
		if item.ID != mediaID {
			mediaIDs = append(mediaIDs, item.ID)
		}
	}
	if err := s.propertyMediaRepo.Reorder(ctx, propertyID, mediaIDs); err != nil {
		return errors.NewDatabaseError("failed to reorder media", err)
	}
	return nil
}

var _ ports.PropertyService = (*PropertyService)(nil)

// PropertyWithMediaToDTO converts a property with media/features to its
// wire shape (whole ETB, non-nil slices).
func PropertyWithMediaToDTO(item *ports.PropertyWithMedia) dtos.PropertyDTO {
	return propertyToDTO(item.Property, item.Media, item.Features, false)
}
