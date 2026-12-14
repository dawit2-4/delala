package services

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"delala-backend/internal/application/ports"
	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/errors"
)

type FavoriteService struct {
	favoriteRepo ports.FavoriteRepository
	propertyRepo ports.PropertyRepository
	auditLogRepo ports.AuditLogRepository
}

func NewFavoriteService(
	favoriteRepo ports.FavoriteRepository,
	propertyRepo ports.PropertyRepository,
	auditLogRepo ports.AuditLogRepository,
) *FavoriteService {
	return &FavoriteService{
		favoriteRepo: favoriteRepo,
		propertyRepo: propertyRepo,
		auditLogRepo: auditLogRepo,
	}
}

func (s *FavoriteService) Add(ctx context.Context, userID, propertyID uuid.UUID) error {
	// Verify property exists
	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return errors.NewDatabaseError("failed to find property", err)
	}
	if property == nil {
		return errors.NewNotFoundError("property not found")
	}

	// Check if already favorited
	isFav, err := s.favoriteRepo.Exists(ctx, userID, propertyID)
	if err != nil {
		return errors.NewDatabaseError("failed to check favorite", err)
	}
	if isFav {
		return errors.NewConflictError("property already in favorites")
	}

	now := time.Now()
	favorite := &entities.Favorite{
		ID:        uuid.New(),
		UserID:    userID,
		PropertyID: propertyID,
		CreatedAt: now,
	}

	if err := s.favoriteRepo.Save(ctx, favorite); err != nil {
		return errors.NewDatabaseError("failed to save favorite", err)
	}

	// Log audit
	s.logAudit(ctx, &userID, "ADD_FAVORITE", "favorite", &favorite.ID, nil, map[string]interface{}{
		"property_id": propertyID,
	}, "", "")

	return nil
}

func (s *FavoriteService) Remove(ctx context.Context, userID, propertyID uuid.UUID) error {
	if err := s.favoriteRepo.DeleteByUserAndProperty(ctx, userID, propertyID); err != nil {
		return errors.NewDatabaseError("failed to remove favorite", err)
	}

	// Log audit
	s.logAudit(ctx, &userID, "REMOVE_FAVORITE", "favorite", nil, map[string]interface{}{
		"property_id": propertyID,
	}, nil, "", "")

	return nil
}

func (s *FavoriteService) ListByUser(ctx context.Context, userID uuid.UUID) ([]*entities.Favorite, error) {
	favorites, err := s.favoriteRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find favorites", err)
	}

	// Load property details for each favorite
	for _, fav := range favorites {
		property, err := s.propertyRepo.FindByID(ctx, fav.PropertyID)
		if err != nil {
			log.Error().Err(err).Str("property_id", fav.PropertyID.String()).Msg("Failed to load property for favorite")
			continue
		}
		if property != nil {
			fav.PropertyID = property.ID
		}
	}

	return favorites, nil
}

func (s *FavoriteService) IsFavorite(ctx context.Context, userID, propertyID uuid.UUID) (bool, error) {
	return s.favoriteRepo.Exists(ctx, userID, propertyID)
}

func (s *FavoriteService) logAudit(ctx context.Context, userID *uuid.UUID, action, entityType string, entityID *uuid.UUID, oldValues, newValues interface{}, ipAddress, userAgent string) {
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