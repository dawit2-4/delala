package repositories

import (
	"context"
	"fmt"
	"strings"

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

type PropertyRepository struct {
	pool *pgxpool.Pool
}

func NewPropertyRepository(pool *pgxpool.Pool) *PropertyRepository {
	return &PropertyRepository{pool: pool}
}

func (r *PropertyRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.Property, error) {
	query := `
		SELECT id, broker_id, title, description, property_type, price_etb, currency,
			location, neighborhood, city, area_sqm, bedrooms, bathrooms, parking_spaces,
			status, is_featured, created_at, updated_at
		FROM properties WHERE id = $1
	`
	row := r.pool.QueryRow(ctx, query, id)
	return r.scanProperty(row)
}

func (r *PropertyRepository) FindAll(ctx context.Context, filters dtos.PropertyFilters, limit, offset int) ([]*entities.Property, error) {
	query, args := r.buildFilterQuery(filters, limit, offset)
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanProperties(rows)
}

func (r *PropertyRepository) Count(ctx context.Context, filters dtos.PropertyFilters) (int64, error) {
	query, args := r.buildCountQuery(filters)
	var count int64
	err := r.pool.QueryRow(ctx, query, args...).Scan(&count)
	return count, err
}

func (r *PropertyRepository) FindByBrokerID(ctx context.Context, brokerID uuid.UUID, filters dtos.PropertyFilters, limit, offset int) ([]*entities.Property, error) {
	query, args := r.buildFilterQuery(filters, limit, offset)
	// Add broker_id filter
	query = strings.Replace(query, "WHERE", "WHERE broker_id = $1 AND", 1)
	args = append([]interface{}{brokerID}, args...)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanProperties(rows)
}

func (r *PropertyRepository) CountByBrokerID(ctx context.Context, brokerID uuid.UUID, filters dtos.PropertyFilters) (int64, error) {
	query, args := r.buildCountQuery(filters)
	query = strings.Replace(query, "WHERE", "WHERE broker_id = $1 AND", 1)
	args = append([]interface{}{brokerID}, args...)

	var count int64
	err := r.pool.QueryRow(ctx, query, args...).Scan(&count)
	return count, err
}

func (r *PropertyRepository) FindFeatured(ctx context.Context, limit int) ([]*entities.Property, error) {
	query := `
		SELECT id, broker_id, title, description, property_type, price_etb, currency,
			location, neighborhood, city, area_sqm, bedrooms, bathrooms, parking_spaces,
			status, is_featured, created_at, updated_at
		FROM properties WHERE is_featured = true AND status = 'AVAILABLE'
		ORDER BY created_at DESC LIMIT $1
	`
	rows, err := r.pool.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanProperties(rows)
}

func (r *PropertyRepository) Save(ctx context.Context, property *entities.Property) error {
	query := `
		INSERT INTO properties (id, broker_id, title, description, property_type, price_etb, currency,
			location, neighborhood, city, area_sqm, bedrooms, bathrooms, parking_spaces,
			status, is_featured, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)
	`
	_, err := r.pool.Exec(ctx, query,
		property.ID, property.BrokerID, property.Title, property.Description,
		property.PropertyType.String(), property.PriceEtb.Cents(), property.Currency,
		property.Location, property.Neighborhood, property.City,
		property.AreaSqm, property.Bedrooms, property.Bathrooms, property.ParkingSpaces,
		property.Status.String(), property.IsFeatured, property.CreatedAt, property.UpdatedAt,
	)
	if err != nil {
		log.Error().Err(err).Msg("Failed to save property")
		return fmt.Errorf("failed to save property: %w", err)
	}
	return nil
}

func (r *PropertyRepository) Update(ctx context.Context, property *entities.Property) error {
	query := `
		UPDATE properties SET broker_id = $2, title = $3, description = $4,
			property_type = $5, price_etb = $6, currency = $7, location = $8,
			neighborhood = $9, city = $10, area_sqm = $11, bedrooms = $12,
			bathrooms = $13, parking_spaces = $14, status = $15, is_featured = $16,
			updated_at = $17
		WHERE id = $1
	`
	_, err := r.pool.Exec(ctx, query,
		property.ID, property.BrokerID, property.Title, property.Description,
		property.PropertyType.String(), property.PriceEtb.Cents(), property.Currency,
		property.Location, property.Neighborhood, property.City,
		property.AreaSqm, property.Bedrooms, property.Bathrooms, property.ParkingSpaces,
		property.Status.String(), property.IsFeatured, property.UpdatedAt,
	)
	if err != nil {
		log.Error().Err(err).Msg("Failed to update property")
		return fmt.Errorf("failed to update property: %w", err)
	}
	return nil
}

func (r *PropertyRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM properties WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}

func (r *PropertyRepository) IncrementViews(ctx context.Context, id uuid.UUID) error {
	// Views are tracked in property_views table, not on properties table
	// This is a no-op in this implementation
	return nil
}

func (r *PropertyRepository) FindSimilar(ctx context.Context, propertyID, brokerID uuid.UUID, limit int) ([]*entities.Property, error) {
	// First get the property to find similar ones
	property, err := r.FindByID(ctx, propertyID)
	if err != nil || property == nil {
		return nil, err
	}

	query := `
		SELECT id, broker_id, title, description, property_type, price_etb, currency,
			location, neighborhood, city, area_sqm, bedrooms, bathrooms, parking_spaces,
			status, is_featured, created_at, updated_at
		FROM properties
		WHERE id != $1 AND broker_id = $2 AND property_type = $3 AND status = 'AVAILABLE'
		ORDER BY ABS(price_etb - $4) ASC, created_at DESC
		LIMIT $5
	`
	rows, err := r.pool.Query(ctx, query, propertyID, brokerID, property.PropertyType.String(), property.PriceEtb.Cents(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanProperties(rows)
}

func (r *PropertyRepository) buildFilterQuery(filters dtos.PropertyFilters, limit, offset int) (string, []interface{}) {
	var conditions []string
	var args []interface{}
	argIndex := 1

	baseQuery := `
		SELECT id, broker_id, title, description, property_type, price_etb, currency,
			location, neighborhood, city, area_sqm, bedrooms, bathrooms, parking_spaces,
			status, is_featured, created_at, updated_at
		FROM properties
	`

	if filters.Q != nil && *filters.Q != "" {
		conditions = append(conditions, fmt.Sprintf("(title ILIKE $%d OR description ILIKE $%d OR location ILIKE $%d)", argIndex, argIndex, argIndex))
		args = append(args, "%"+*filters.Q+"%")
		argIndex++
	}

	if filters.PropertyType != nil && *filters.PropertyType != "" {
		conditions = append(conditions, fmt.Sprintf("property_type = $%d", argIndex))
		args = append(args, *filters.PropertyType)
		argIndex++
	}

	if filters.MinPrice != nil {
		conditions = append(conditions, fmt.Sprintf("price_etb >= $%d", argIndex))
		args = append(args, *filters.MinPrice)
		argIndex++
	}

	if filters.MaxPrice != nil {
		conditions = append(conditions, fmt.Sprintf("price_etb <= $%d", argIndex))
		args = append(args, *filters.MaxPrice)
		argIndex++
	}

	if filters.Bedrooms != nil {
		conditions = append(conditions, fmt.Sprintf("bedrooms >= $%d", argIndex))
		args = append(args, *filters.Bedrooms)
		argIndex++
	}

	if filters.Bathrooms != nil {
		conditions = append(conditions, fmt.Sprintf("bathrooms >= $%d", argIndex))
		args = append(args, *filters.Bathrooms)
		argIndex++
	}

	if filters.Neighborhood != nil && *filters.Neighborhood != "" {
		conditions = append(conditions, fmt.Sprintf("neighborhood ILIKE $%d", argIndex))
		args = append(args, "%"+*filters.Neighborhood+"%")
		argIndex++
	}

	if filters.Status != nil && *filters.Status != "" {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, *filters.Status)
		argIndex++
	} else {
		// Default to available properties only for public listings
		conditions = append(conditions, "status = 'AVAILABLE'")
	}

	if filters.Featured != nil && *filters.Featured {
		conditions = append(conditions, "is_featured = true")
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Sort
	orderBy := "created_at DESC"
	if filters.Sort != nil {
		switch *filters.Sort {
		case "price_asc":
			orderBy = "price_etb ASC"
		case "price_desc":
			orderBy = "price_etb DESC"
		case "newest":
			orderBy = "created_at DESC"
		}
	}

	query := fmt.Sprintf("%s %s ORDER BY %s LIMIT $%d OFFSET $%d", baseQuery, whereClause, orderBy, argIndex, argIndex+1)
	args = append(args, limit, offset)

	return query, args
}

func (r *PropertyRepository) buildCountQuery(filters dtos.PropertyFilters) (string, []interface{}) {
	var conditions []string
	var args []interface{}
	argIndex := 1

	baseQuery := `SELECT COUNT(*) FROM properties`

	if filters.Q != nil && *filters.Q != "" {
		conditions = append(conditions, fmt.Sprintf("(title ILIKE $%d OR description ILIKE $%d OR location ILIKE $%d)", argIndex, argIndex, argIndex))
		args = append(args, "%"+*filters.Q+"%")
		argIndex++
	}

	if filters.PropertyType != nil && *filters.PropertyType != "" {
		conditions = append(conditions, fmt.Sprintf("property_type = $%d", argIndex))
		args = append(args, *filters.PropertyType)
		argIndex++
	}

	if filters.MinPrice != nil {
		conditions = append(conditions, fmt.Sprintf("price_etb >= $%d", argIndex))
		args = append(args, *filters.MinPrice)
		argIndex++
	}

	if filters.MaxPrice != nil {
		conditions = append(conditions, fmt.Sprintf("price_etb <= $%d", argIndex))
		args = append(args, *filters.MaxPrice)
		argIndex++
	}

	if filters.Bedrooms != nil {
		conditions = append(conditions, fmt.Sprintf("bedrooms >= $%d", argIndex))
		args = append(args, *filters.Bedrooms)
		argIndex++
	}

	if filters.Bathrooms != nil {
		conditions = append(conditions, fmt.Sprintf("bathrooms >= $%d", argIndex))
		args = append(args, *filters.Bathrooms)
		argIndex++
	}

	if filters.Neighborhood != nil && *filters.Neighborhood != "" {
		conditions = append(conditions, fmt.Sprintf("neighborhood ILIKE $%d", argIndex))
		args = append(args, "%"+*filters.Neighborhood+"%")
		argIndex++
	}

	if filters.Status != nil && *filters.Status != "" {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, *filters.Status)
		argIndex++
	} else {
		conditions = append(conditions, "status = 'AVAILABLE'")
	}

	if filters.Featured != nil && *filters.Featured {
		conditions = append(conditions, "is_featured = true")
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	query := fmt.Sprintf("%s %s", baseQuery, whereClause)
	return query, args
}

func (r *PropertyRepository) scanProperty(row pgx.Row) (*entities.Property, error) {
	var property entities.Property
	var propertyTypeStr, statusStr string
	var priceCents int64

	err := row.Scan(
		&property.ID, &property.BrokerID, &property.Title, &property.Description,
		&propertyTypeStr, &priceCents, &property.Currency,
		&property.Location, &property.Neighborhood, &property.City,
		&property.AreaSqm, &property.Bedrooms, &property.Bathrooms, &property.ParkingSpaces,
		&statusStr, &property.IsFeatured, &property.CreatedAt, &property.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	propertyType, err := enums.ParsePropertyType(propertyTypeStr)
	if err != nil {
		return nil, fmt.Errorf("invalid property type in database: %w", err)
	}
	property.PropertyType = propertyType

	status, err := enums.ParsePropertyStatus(statusStr)
	if err != nil {
		return nil, fmt.Errorf("invalid property status in database: %w", err)
	}
	property.Status = status

	property.PriceEtb = valueobjects.NewMoney(priceCents)

	return &property, nil
}

func (r *PropertyRepository) scanProperties(rows pgx.Rows) ([]*entities.Property, error) {
	var properties []*entities.Property
	for rows.Next() {
		property, err := r.scanProperty(rows)
		if err != nil {
			return nil, err
		}
		if property != nil {
			properties = append(properties, property)
		}
	}
	return properties, rows.Err()
}

func (r *PropertyRepository) GetPopularityByLocation(ctx context.Context) ([]dtos.PairStringInt64, error) {
	query := `
		SELECT neighborhood, COUNT(*) as count
		FROM properties
		WHERE status = 'AVAILABLE'
		GROUP BY neighborhood
		ORDER BY count DESC
		LIMIT 20
	`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []dtos.PairStringInt64
	for rows.Next() {
		var neighborhood string
		var count int64
		if err := rows.Scan(&neighborhood, &count); err != nil {
			return nil, err
		}
		results = append(results, dtos.PairStringInt64{Key: neighborhood, Value: count})
	}
	return results, rows.Err()
}

// Ensure PropertyRepository implements the interface
var _ ports.PropertyRepository = (*PropertyRepository)(nil)