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

type MarketInsightService struct {
	marketObsRepo ports.MarketObservationRepository
	auditLogRepo  ports.AuditLogRepository
}

func NewMarketInsightService(
	marketObsRepo ports.MarketObservationRepository,
	auditLogRepo ports.AuditLogRepository,
) *MarketInsightService {
	return &MarketInsightService{
		marketObsRepo: marketObsRepo,
		auditLogRepo:  auditLogRepo,
	}
}

func (s *MarketInsightService) GetAll(ctx context.Context) ([]*entities.MarketObservation, error) {
	observations, err := s.marketObsRepo.FindAll(ctx, 1000, 0)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find market observations", err)
	}
	return observations, nil
}

func (s *MarketInsightService) GetNeighborhoodStats(ctx context.Context) ([]dtos.NeighborhoodStatDTO, error) {
	stats, err := s.marketObsRepo.ComputeNeighborhoodStats(ctx)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to compute neighborhood stats", err)
	}
	return stats, nil
}

func (s *MarketInsightService) Create(ctx context.Context, req dtos.CreateMarketObservationRequest) (*entities.MarketObservation, error) {
	observationDate, err := time.Parse("2006-01-02", req.ObservationDate)
	if err != nil {
		return nil, errors.NewValidationError("invalid observation date format")
	}

	var propertyType *enums.PropertyType
	if req.PropertyType != nil {
		pt, err := enums.ParsePropertyType(*req.PropertyType)
		if err != nil {
			return nil, errors.NewValidationError(err.Error())
		}
		propertyType = &pt
	}

	var priceEtb *valueobjects.Money
	if req.PriceEtb != nil {
		money := valueobjects.NewMoney(*req.PriceEtb)
		priceEtb = &money
	}

	now := time.Now()
	observation := &entities.MarketObservation{
		ID:                uuid.New(),
		Neighborhood:      req.Neighborhood,
		PropertyType:      propertyType,
		PriceEtb:          priceEtb,
		AreaSqm:           req.AreaSqm,
		ObservationDate:   observationDate,
		SourceDescription: req.SourceDescription,
		CreatedAt:         now,
	}

	if err := s.marketObsRepo.Save(ctx, observation); err != nil {
		return nil, errors.NewDatabaseError("failed to save market observation", err)
	}

	// Log audit
	s.logAudit(ctx, nil, "CREATE_MARKET_OBSERVATION", "market_observation", &observation.ID, nil, map[string]interface{}{
		"neighborhood":      observation.Neighborhood,
		"property_type":     propertyType,
		"price_etb":         priceEtb,
		"area_sqm":          req.AreaSqm,
		"observation_date":  req.ObservationDate,
		"source_description": req.SourceDescription,
	}, "", "")

	return observation, nil
}

func (s *MarketInsightService) Update(ctx context.Context, id uuid.UUID, req dtos.CreateMarketObservationRequest) error {
	observation, err := s.marketObsRepo.FindByID(ctx, id)
	if err != nil {
		return errors.NewDatabaseError("failed to find market observation", err)
	}
	if observation == nil {
		return errors.NewNotFoundError("market observation not found")
	}

	observationDate, err := time.Parse("2006-01-02", req.ObservationDate)
	if err != nil {
		return errors.NewValidationError("invalid observation date format")
	}

	var propertyType *enums.PropertyType
	if req.PropertyType != nil {
		pt, err := enums.ParsePropertyType(*req.PropertyType)
		if err != nil {
			return errors.NewValidationError(err.Error())
		}
		propertyType = &pt
	}

	var priceEtb *valueobjects.Money
	if req.PriceEtb != nil {
		money := valueobjects.NewMoney(*req.PriceEtb)
		priceEtb = &money
	}

	observation.Neighborhood = req.Neighborhood
	observation.PropertyType = propertyType
	observation.PriceEtb = priceEtb
	observation.AreaSqm = req.AreaSqm
	observation.ObservationDate = observationDate
	observation.SourceDescription = req.SourceDescription

	if err := s.marketObsRepo.Update(ctx, observation); err != nil {
		return errors.NewDatabaseError("failed to update market observation", err)
	}

	// Log audit
	s.logAudit(ctx, nil, "UPDATE_MARKET_OBSERVATION", "market_observation", &id, nil, map[string]interface{}{
		"neighborhood":      observation.Neighborhood,
		"property_type":     propertyType,
		"price_etb":         priceEtb,
		"area_sqm":          req.AreaSqm,
		"observation_date":  req.ObservationDate,
		"source_description": req.SourceDescription,
	}, "", "")

	return nil
}

func (s *MarketInsightService) DeleteByID(ctx context.Context, id uuid.UUID) error {
	observation, err := s.marketObsRepo.FindByID(ctx, id)
	if err != nil {
		return errors.NewDatabaseError("failed to find market observation", err)
	}
	if observation == nil {
		return errors.NewNotFoundError("market observation not found")
	}

	if err := s.marketObsRepo.DeleteByID(ctx, id); err != nil {
		return errors.NewDatabaseError("failed to delete market observation", err)
	}

	// Log audit
	s.logAudit(ctx, nil, "DELETE_MARKET_OBSERVATION", "market_observation", &id, map[string]interface{}{
		"neighborhood": observation.Neighborhood,
	}, nil, "", "")

	return nil
}

func (s *MarketInsightService) GetPriceTrends(ctx context.Context, neighborhood string, propertyType *enums.PropertyType) ([]dtos.MarketObservationDTO, error) {
	observations, err := s.marketObsRepo.FindByNeighborhood(ctx, neighborhood)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find market observations", err)
	}

	// Filter by property type if provided
	if propertyType != nil {
		var filtered []*entities.MarketObservation
		for _, obs := range observations {
			if obs.PropertyType != nil && *obs.PropertyType == *propertyType {
				filtered = append(filtered, obs)
			}
		}
		observations = filtered
	}

	var result []dtos.MarketObservationDTO
	for _, obs := range observations {
		var priceEtb *int64
		if obs.PriceEtb != nil {
			val := obs.PriceEtb.Cents()
			priceEtb = &val
		}
		var propType *string
		if obs.PropertyType != nil {
			str := obs.PropertyType.String()
			propType = &str
		}
		result = append(result, dtos.MarketObservationDTO{
			ID:                obs.ID.String(),
			Neighborhood:      obs.Neighborhood,
			PropertyType:      propType,
			PriceEtb:          priceEtb,
			AreaSqm:           obs.AreaSqm,
			ObservationDate:   obs.ObservationDate.Format("2006-01-02"),
			SourceDescription: obs.SourceDescription,
			CreatedAt:         obs.CreatedAt.Format(time.RFC3339),
		})
	}

	return result, nil
}

func (s *MarketInsightService) logAudit(ctx context.Context, userID *uuid.UUID, action, entityType string, entityID *uuid.UUID, oldValues, newValues interface{}, ipAddress, userAgent string) {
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