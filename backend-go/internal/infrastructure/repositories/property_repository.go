package repositories

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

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

// propertyColumns is the canonical SELECT list (table alias "p" required).
// Nullable text/int columns are coalesced so scans never fail on NULL, and
// the real view count is included.
const propertyColumns = `
	p.id, p.broker_id, p.title, COALESCE(p.description, ''), p.property_type,
	p.price_etb, p.currency, COALESCE(p.location, ''), COALESCE(p.neighborhood, ''),
	p.city, COALESCE(p.area_sqm, 0), p.bedrooms, p.bathrooms, p.parking_spaces,
	p.latitude, p.longitude,
	p.status, p.is_featured, p.created_at, p.updated_at,
	(SELECT COUNT(*) FROM property_views pv WHERE pv.property_id = p.id) AS views`

func (r *PropertyRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.Property, error) {
	query := `SELECT ` + propertyColumns + ` FROM properties p WHERE p.id = $1`
	return scanProperty(r.pool.QueryRow(ctx, query, id))
}

func (r *PropertyRepository) FindByIDs(ctx context.Context, ids []uuid.UUID) ([]*entities.Property, error) {
	if len(ids) == 0 {
		return []*entities.Property{}, nil
	}
	query := `SELECT ` + propertyColumns + ` FROM properties p WHERE p.id = ANY($1)`
	rows, err := r.pool.Query(ctx, query, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanProperties(rows)
}

func (r *PropertyRepository) FindAll(ctx context.Context, filters dtos.PropertyFilters, limit, offset int) ([]*entities.Property, error) {
	where, args := buildPropertyConditions(filters, nil)
	args = append(args, limit, offset)
	query := fmt.Sprintf(`SELECT %s FROM properties p %s ORDER BY %s LIMIT $%d OFFSET $%d`,
		propertyColumns, where, propertyOrderBy(filters.Sort), len(args)-1, len(args))
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanProperties(rows)
}

func (r *PropertyRepository) Count(ctx context.Context, filters dtos.PropertyFilters) (int64, error) {
	where, args := buildPropertyConditions(filters, nil)
	var count int64
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM properties p `+where, args...).Scan(&count)
	return count, err
}

func (r *PropertyRepository) FindByBrokerID(ctx context.Context, brokerID uuid.UUID, filters dtos.PropertyFilters, limit, offset int) ([]*entities.Property, error) {
	where, args := buildPropertyConditions(filters, &brokerID)
	args = append(args, limit, offset)
	query := fmt.Sprintf(`SELECT %s FROM properties p %s ORDER BY %s LIMIT $%d OFFSET $%d`,
		propertyColumns, where, propertyOrderBy(filters.Sort), len(args)-1, len(args))
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanProperties(rows)
}

func (r *PropertyRepository) CountByBrokerID(ctx context.Context, brokerID uuid.UUID, filters dtos.PropertyFilters) (int64, error) {
	where, args := buildPropertyConditions(filters, &brokerID)
	var count int64
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM properties p `+where, args...).Scan(&count)
	return count, err
}

func (r *PropertyRepository) FindFeatured(ctx context.Context, limit int) ([]*entities.Property, error) {
	query := `SELECT ` + propertyColumns + `
		FROM properties p
		WHERE p.is_featured = true AND p.status = 'AVAILABLE'
		ORDER BY p.created_at DESC LIMIT $1`
	rows, err := r.pool.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanProperties(rows)
}

func (r *PropertyRepository) Save(ctx context.Context, property *entities.Property) error {
	query := `
		INSERT INTO properties (id, broker_id, title, description, property_type, price_etb, currency,
			location, neighborhood, city, area_sqm, bedrooms, bathrooms, parking_spaces,
			latitude, longitude,
			status, is_featured, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20)`
	_, err := r.pool.Exec(ctx, query,
		property.ID, property.BrokerID, property.Title, property.Description,
		property.PropertyType.String(), property.PriceEtb.Cents(), property.Currency,
		property.Location, property.Neighborhood, property.City,
		property.AreaSqm, property.Bedrooms, property.Bathrooms, property.ParkingSpaces,
		property.Latitude, property.Longitude,
		property.Status.String(), property.IsFeatured, property.CreatedAt, property.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to save property: %w", err)
	}
	return nil
}

func (r *PropertyRepository) Update(ctx context.Context, property *entities.Property) error {
	// broker_id is deliberately not updatable (ownership never transfers here).
	query := `
		UPDATE properties SET title = $2, description = $3,
			property_type = $4, price_etb = $5, currency = $6, location = $7,
			neighborhood = $8, city = $9, area_sqm = $10, bedrooms = $11,
			bathrooms = $12, parking_spaces = $13, latitude = $14, longitude = $15,
			status = $16, is_featured = $17, updated_at = $18
		WHERE id = $1`
	_, err := r.pool.Exec(ctx, query,
		property.ID, property.Title, property.Description,
		property.PropertyType.String(), property.PriceEtb.Cents(), property.Currency,
		property.Location, property.Neighborhood, property.City,
		property.AreaSqm, property.Bedrooms, property.Bathrooms, property.ParkingSpaces,
		property.Latitude, property.Longitude,
		property.Status.String(), property.IsFeatured, property.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to update property: %w", err)
	}
	return nil
}

func (r *PropertyRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM properties WHERE id = $1`, id)
	return err
}

func (r *PropertyRepository) HasTransactions(ctx context.Context, propertyID uuid.UUID) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM transactions WHERE property_id = $1)`, propertyID).Scan(&exists)
	return exists, err
}

func (r *PropertyRepository) FindSimilar(ctx context.Context, property *entities.Property, limit int) ([]*entities.Property, error) {
	query := `SELECT ` + propertyColumns + `
		FROM properties p
		WHERE p.id != $1 AND p.status = 'AVAILABLE'
		ORDER BY (p.property_type = $2) DESC, (p.neighborhood = $3) DESC,
			ABS(p.price_etb - $4) ASC, p.created_at DESC
		LIMIT $5`
	rows, err := r.pool.Query(ctx, query, property.ID, property.PropertyType.String(),
		property.Neighborhood, property.PriceEtb.Cents(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanProperties(rows)
}

func (r *PropertyRepository) GetPopularityByLocation(ctx context.Context) ([]dtos.PairStringInt64, error) {
	query := `
		SELECT COALESCE(NULLIF(neighborhood, ''), city) AS place, COUNT(*) AS count
		FROM properties
		WHERE status = 'AVAILABLE'
		GROUP BY place
		ORDER BY count DESC
		LIMIT 20`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := []dtos.PairStringInt64{}
	for rows.Next() {
		var place string
		var count int64
		if err := rows.Scan(&place, &count); err != nil {
			return nil, err
		}
		results = append(results, dtos.PairStringInt64{Key: place, Value: count})
	}
	return results, rows.Err()
}

func (r *PropertyRepository) FindFeatures(ctx context.Context, propertyID uuid.UUID) ([]string, error) {
	byProperty, err := r.FindFeaturesForProperties(ctx, []uuid.UUID{propertyID})
	if err != nil {
		return nil, err
	}
	if features, ok := byProperty[propertyID]; ok {
		return features, nil
	}
	return []string{}, nil
}

func (r *PropertyRepository) FindFeaturesForProperties(ctx context.Context, propertyIDs []uuid.UUID) (map[uuid.UUID][]string, error) {
	result := make(map[uuid.UUID][]string, len(propertyIDs))
	if len(propertyIDs) == 0 {
		return result, nil
	}
	rows, err := r.pool.Query(ctx,
		`SELECT property_id, feature FROM property_features
		 WHERE property_id = ANY($1) ORDER BY property_id, feature`, propertyIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var propertyID uuid.UUID
		var feature string
		if err := rows.Scan(&propertyID, &feature); err != nil {
			return nil, err
		}
		result[propertyID] = append(result[propertyID], feature)
	}
	return result, rows.Err()
}

func (r *PropertyRepository) ReplaceFeatures(ctx context.Context, propertyID uuid.UUID, features []string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `DELETE FROM property_features WHERE property_id = $1`, propertyID); err != nil {
		return err
	}
	for _, feature := range features {
		if _, err := tx.Exec(ctx,
			`INSERT INTO property_features (id, property_id, feature) VALUES ($1, $2, $3)
			 ON CONFLICT (property_id, feature) DO NOTHING`,
			uuid.New(), propertyID, feature); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// buildPropertyConditions builds a parameterized WHERE clause. Price filters
// arrive in whole ETB and are converted to the cents stored in price_etb.
// Status semantics: nil -> AVAILABLE only; "ALL" -> unrestricted (internal
// callers only); otherwise the exact status.
func buildPropertyConditions(filters dtos.PropertyFilters, brokerID *uuid.UUID) (string, []interface{}) {
	var conditions []string
	var args []interface{}
	add := func(condition string, value interface{}) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(condition, len(args)))
	}

	if brokerID != nil {
		add("p.broker_id = $%d", *brokerID)
	}
	if filters.Q != nil && strings.TrimSpace(*filters.Q) != "" {
		pattern := "%" + escapeLike(strings.TrimSpace(*filters.Q)) + "%"
		args = append(args, pattern)
		n := len(args)
		conditions = append(conditions, fmt.Sprintf(
			`(p.title ILIKE $%d ESCAPE '\' OR p.description ILIKE $%d ESCAPE '\' OR
			  p.location ILIKE $%d ESCAPE '\' OR p.neighborhood ILIKE $%d ESCAPE '\' OR
			  p.city ILIKE $%d ESCAPE '\')`, n, n, n, n, n))
	}
	if filters.PropertyType != nil && *filters.PropertyType != "" {
		add("p.property_type = $%d", *filters.PropertyType)
	}
	if filters.MinPrice != nil {
		add("p.price_etb >= $%d", *filters.MinPrice*100)
	}
	if filters.MaxPrice != nil {
		add("p.price_etb <= $%d", *filters.MaxPrice*100)
	}
	if filters.Bedrooms != nil {
		add("p.bedrooms >= $%d", *filters.Bedrooms)
	}
	if filters.Bathrooms != nil {
		add("p.bathrooms >= $%d", *filters.Bathrooms)
	}
	if filters.Neighborhood != nil && strings.TrimSpace(*filters.Neighborhood) != "" {
		add(`p.neighborhood ILIKE $%d ESCAPE '\'`, "%"+escapeLike(strings.TrimSpace(*filters.Neighborhood))+"%")
	}
	if filters.City != nil && strings.TrimSpace(*filters.City) != "" {
		add(`p.city ILIKE $%d ESCAPE '\'`, "%"+escapeLike(strings.TrimSpace(*filters.City))+"%")
	}
	switch {
	case filters.Status == nil || *filters.Status == "":
		conditions = append(conditions, "p.status = 'AVAILABLE'")
	case *filters.Status == "ALL":
		// No status restriction (owner/admin/internal use only).
	default:
		add("p.status = $%d", *filters.Status)
	}
	if filters.Featured != nil && *filters.Featured {
		conditions = append(conditions, "p.is_featured = true")
	}

	if len(conditions) == 0 {
		return "", args
	}
	return "WHERE " + strings.Join(conditions, " AND "), args
}

// propertyOrderBy maps the public sort parameter through an allowlist; user
// input never reaches SQL directly.
func propertyOrderBy(sort *string) string {
	if sort != nil {
		switch *sort {
		case "price_asc":
			return "p.price_etb ASC, p.created_at DESC"
		case "price_desc":
			return "p.price_etb DESC, p.created_at DESC"
		case "oldest":
			return "p.created_at ASC"
		case "area_asc":
			return "p.area_sqm ASC NULLS LAST, p.created_at DESC"
		case "area_desc":
			return "p.area_sqm DESC NULLS LAST, p.created_at DESC"
		}
	}
	return "p.created_at DESC"
}

func escapeLike(s string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(s)
}

func scanProperty(row pgx.Row) (*entities.Property, error) {
	var property entities.Property
	var propertyTypeStr, statusStr string
	var priceCents int64

	err := row.Scan(
		&property.ID, &property.BrokerID, &property.Title, &property.Description,
		&propertyTypeStr, &priceCents, &property.Currency,
		&property.Location, &property.Neighborhood, &property.City,
		&property.AreaSqm, &property.Bedrooms, &property.Bathrooms, &property.ParkingSpaces,
		&property.Latitude, &property.Longitude,
		&statusStr, &property.IsFeatured, &property.CreatedAt, &property.UpdatedAt,
		&property.Views,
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

func scanProperties(rows pgx.Rows) ([]*entities.Property, error) {
	properties := []*entities.Property{}
	for rows.Next() {
		property, err := scanProperty(rows)
		if err != nil {
			return nil, err
		}
		if property != nil {
			properties = append(properties, property)
		}
	}
	return properties, rows.Err()
}

var _ ports.PropertyRepository = (*PropertyRepository)(nil)
