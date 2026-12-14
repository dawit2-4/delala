package services

import (
	"context"
	"time"

	"github.com/google/uuid"

	"delala-backend/internal/application/ports"
	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/enums"
	"delala-backend/internal/domain/errors"
)

type FavoriteService struct {
	favoriteRepo      ports.FavoriteRepository
	propertyRepo      ports.PropertyRepository
	propertyMediaRepo ports.PropertyMediaRepository
	auditLogRepo      ports.AuditLogRepository
}

func NewFavoriteService(
	favoriteRepo ports.FavoriteRepository,
	propertyRepo ports.PropertyRepository,
	propertyMediaRepo ports.PropertyMediaRepository,
	auditLogRepo ports.AuditLogRepository,
) *FavoriteService {
	return &FavoriteService{
		favoriteRepo:      favoriteRepo,
		propertyRepo:      propertyRepo,
		propertyMediaRepo: propertyMediaRepo,
		auditLogRepo:      auditLogRepo,
	}
}

func (s *FavoriteService) Add(ctx context.Context, userID, propertyID uuid.UUID) error {
	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return errors.NewDatabaseError("failed to find property", err)
	}
	if property == nil || (property.Status == enums.PropertyStatusInactive && property.BrokerID != userID) {
		return errors.NewNotFoundError("property not found")
	}
	isFav, err := s.favoriteRepo.Exists(ctx, userID, propertyID)
	if err != nil {
		return errors.NewDatabaseError("failed to check favorite", err)
	}
	if isFav {
		return errors.NewConflictError("property already in favorites")
	}
	favorite := &entities.Favorite{
		ID:         uuid.New(),
		UserID:     userID,
		PropertyID: propertyID,
		CreatedAt:  time.Now(),
	}
	if err := s.favoriteRepo.Save(ctx, favorite); err != nil {
		return errors.NewDatabaseError("failed to save favorite", err)
	}
	writeAudit(ctx, s.auditLogRepo, &userID, "ADD_FAVORITE", "favorite", &favorite.ID, nil,
		map[string]interface{}{"property_id": propertyID.String()}, "", "")
	return nil
}

func (s *FavoriteService) Remove(ctx context.Context, userID, propertyID uuid.UUID) error {
	if err := s.favoriteRepo.DeleteByUserAndProperty(ctx, userID, propertyID); err != nil {
		return errors.NewDatabaseError("failed to remove favorite", err)
	}
	writeAudit(ctx, s.auditLogRepo, &userID, "REMOVE_FAVORITE", "favorite", nil,
		map[string]interface{}{"property_id": propertyID.String()}, nil, "", "")
	return nil
}

// ListProperties returns the actual favorited properties, most recently
// favorited first. Drafts favorited before unpublishing are hidden from
// non-owners.
func (s *FavoriteService) ListProperties(ctx context.Context, userID uuid.UUID, page, pageSize int) (*ports.PaginatedResult, error) {
	favorites, err := s.favoriteRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find favorites", err)
	}
	ids := make([]uuid.UUID, len(favorites))
	for i, favorite := range favorites {
		ids[i] = favorite.PropertyID
	}
	properties, err := s.propertyRepo.FindByIDs(ctx, ids)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to load favorite properties", err)
	}
	byID := make(map[uuid.UUID]*entities.Property, len(properties))
	for _, property := range properties {
		byID[property.ID] = property
	}
	ordered := make([]*entities.Property, 0, len(favorites))
	for _, favorite := range favorites {
		property := byID[favorite.PropertyID]
		if property == nil {
			continue
		}
		if property.Status == enums.PropertyStatusInactive && property.BrokerID != userID {
			continue
		}
		ordered = append(ordered, property)
	}

	total := int64(len(ordered))
	start := (page - 1) * pageSize
	if start > len(ordered) {
		start = len(ordered)
	}
	end := start + pageSize
	if end > len(ordered) {
		end = len(ordered)
	}
	pageProperties := ordered[start:end]

	items := make([]*ports.PropertyWithMedia, 0, len(pageProperties))
	if len(pageProperties) > 0 {
		pageIDs := make([]uuid.UUID, len(pageProperties))
		for i, property := range pageProperties {
			pageIDs[i] = property.ID
		}
		mediaByProperty, err := s.propertyMediaRepo.FindByPropertyIDs(ctx, pageIDs)
		if err != nil {
			return nil, errors.NewDatabaseError("failed to load property media", err)
		}
		featuresByProperty, err := s.propertyRepo.FindFeaturesForProperties(ctx, pageIDs)
		if err != nil {
			return nil, errors.NewDatabaseError("failed to load property features", err)
		}
		for _, property := range pageProperties {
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
	}
	return &ports.PaginatedResult{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

func (s *FavoriteService) IsFavorite(ctx context.Context, userID, propertyID uuid.UUID) (bool, error) {
	return s.favoriteRepo.Exists(ctx, userID, propertyID)
}

var _ ports.FavoriteService = (*FavoriteService)(nil)
