package repositories

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/application/ports"
	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/enums"
	"delala-backend/internal/domain/valueobjects"
)

type MarketObservationRepository struct {
	pool *pgxpool.Pool
}

func NewMarketObservationRepository(pool *pgxpool.Pool) *MarketObservationRepository {
	return &MarketObservationRepository{pool: pool}
}

func (r *MarketObservationRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.MarketObservation, error) {
	query := `
		SELECT id, neighborhood, property_type, price_etb, area_sqm, observation_date, COALESCE(source_description, ''), created_at
		FROM market_observations WHERE id = $1
	`
	row := r.pool.QueryRow(ctx, query, id)
	return r.scanMarketObservation(row)
}

func (r *MarketObservationRepository) FindAll(ctx context.Context, limit, offset int) ([]*entities.MarketObservation, error) {
	query := `
		SELECT id, neighborhood, property_type, price_etb, area_sqm, observation_date, COALESCE(source_description, ''), created_at
		FROM market_observations ORDER BY created_at DESC LIMIT $1 OFFSET $2
	`
	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanMarketObservations(rows)
}

func (r *MarketObservationRepository) FindByNeighborhood(ctx context.Context, neighborhood string) ([]*entities.MarketObservation, error) {
	query := `
		SELECT id, neighborhood, property_type, price_etb, area_sqm, observation_date, COALESCE(source_description, ''), created_at
		FROM market_observations WHERE neighborhood = $1 ORDER BY observation_date DESC
	`
	rows, err := r.pool.Query(ctx, query, neighborhood)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanMarketObservations(rows)
}

func (r *MarketObservationRepository) Save(ctx context.Context, observation *entities.MarketObservation) error {
	query := `
		INSERT INTO market_observations (id, neighborhood, property_type, price_etb, area_sqm, observation_date, source_description, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	var priceEtb *int64
	if observation.PriceEtb != nil {
		cents := observation.PriceEtb.Cents()
		priceEtb = &cents
	}

	var propertyType *string
	if observation.PropertyType != nil {
		value := observation.PropertyType.String()
		propertyType = &value
	}
	_, err := r.pool.Exec(ctx, query,
		observation.ID, observation.Neighborhood,
		propertyType, priceEtb,
		observation.AreaSqm, observation.ObservationDate,
		observation.SourceDescription, observation.CreatedAt,
	)
	if err != nil {
		log.Error().Err(err).Msg("Failed to save market observation")
		return fmt.Errorf("failed to save market observation: %w", err)
	}
	return nil
}

func (r *MarketObservationRepository) Update(ctx context.Context, observation *entities.MarketObservation) error {
	query := `
		UPDATE market_observations SET neighborhood = $2, property_type = $3, price_etb = $4,
			area_sqm = $5, observation_date = $6, source_description = $7
		WHERE id = $1
	`
	var priceEtb *int64
	if observation.PriceEtb != nil {
		cents := observation.PriceEtb.Cents()
		priceEtb = &cents
	}

	var propertyType *string
	if observation.PropertyType != nil {
		value := observation.PropertyType.String()
		propertyType = &value
	}
	_, err := r.pool.Exec(ctx, query,
		observation.ID, observation.Neighborhood, propertyType,
		priceEtb, observation.AreaSqm, observation.ObservationDate,
		observation.SourceDescription,
	)
	if err != nil {
		log.Error().Err(err).Msg("Failed to update market observation")
		return fmt.Errorf("failed to update market observation: %w", err)
	}
	return nil
}

func (r *MarketObservationRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM market_observations WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}

func (r *MarketObservationRepository) ComputeNeighborhoodStats(ctx context.Context) ([]dtos.NeighborhoodStatDTO, error) {
	query := `
		SELECT neighborhood, COUNT(*) as listings,
			AVG(price_etb)::bigint as avg_price,
			AVG(price_etb / NULLIF(area_sqm, 0))::bigint as price_per_sqm,
			MIN(price_etb) as min_price,
			MAX(price_etb) as max_price
		FROM market_observations
		WHERE price_etb IS NOT NULL
		GROUP BY neighborhood
		ORDER BY listings DESC
	`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := []dtos.NeighborhoodStatDTO{}
	for rows.Next() {
		var stat dtos.NeighborhoodStatDTO
		var avgPrice, pricePerSqm, minPrice, maxPrice *int64
		if err := rows.Scan(&stat.Neighborhood, &stat.Listings, &avgPrice, &pricePerSqm, &minPrice, &maxPrice); err != nil {
			return nil, err
		}
		// Stored prices are cents; DTO values are whole ETB.
		stat.AvgPrice = centsToWholeETB(avgPrice)
		stat.PricePerSqm = centsToWholeETB(pricePerSqm)
		stat.MinPrice = centsToWholeETB(minPrice)
		stat.MaxPrice = centsToWholeETB(maxPrice)
		results = append(results, stat)
	}
	return results, rows.Err()
}

func (r *MarketObservationRepository) scanMarketObservation(row pgx.Row) (*entities.MarketObservation, error) {
	var observation entities.MarketObservation
	var propertyTypeStr *string
	var priceEtb *int64
	var areaSqm *int

	err := row.Scan(
		&observation.ID, &observation.Neighborhood, &propertyTypeStr,
		&priceEtb, &areaSqm, &observation.ObservationDate,
		&observation.SourceDescription, &observation.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	if propertyTypeStr != nil {
		pt, err := enums.ParsePropertyType(*propertyTypeStr)
		if err != nil {
			return nil, fmt.Errorf("invalid property type in database: %w", err)
		}
		observation.PropertyType = &pt
	}

	if priceEtb != nil {
		money := valueobjects.NewMoney(*priceEtb)
		observation.PriceEtb = &money
	}

	observation.AreaSqm = areaSqm

	return &observation, nil
}

func (r *MarketObservationRepository) scanMarketObservations(rows pgx.Rows) ([]*entities.MarketObservation, error) {
	observations := []*entities.MarketObservation{}
	for rows.Next() {
		obs, err := r.scanMarketObservation(rows)
		if err != nil {
			return nil, err
		}
		if obs != nil {
			observations = append(observations, obs)
		}
	}
	return observations, rows.Err()
}

var _ ports.MarketObservationRepository = (*MarketObservationRepository)(nil)

func centsToWholeETB(cents *int64) *int64 {
	if cents == nil {
		return nil
	}
	whole := (*cents + 50) / 100
	return &whole
}
