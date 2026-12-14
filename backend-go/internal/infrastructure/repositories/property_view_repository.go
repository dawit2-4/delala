package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/application/ports"
	"delala-backend/internal/domain/entities"
)

type PropertyViewRepository struct {
	pool *pgxpool.Pool
}

func NewPropertyViewRepository(pool *pgxpool.Pool) *PropertyViewRepository {
	return &PropertyViewRepository{pool: pool}
}

func (r *PropertyViewRepository) Save(ctx context.Context, view *entities.PropertyView) error {
	query := `
		INSERT INTO property_views (id, property_id, user_id, session_identifier, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.pool.Exec(ctx, query, view.ID, view.PropertyID, view.UserID, view.SessionIdentifier, view.CreatedAt)
	if err != nil {
		log.Error().Err(err).Msg("Failed to save property view")
		return fmt.Errorf("failed to save property view: %w", err)
	}
	return nil
}

func (r *PropertyViewRepository) CountByPropertyID(ctx context.Context, propertyID uuid.UUID) (int64, error) {
	query := `SELECT COUNT(*) FROM property_views WHERE property_id = $1`
	var count int64
	err := r.pool.QueryRow(ctx, query, propertyID).Scan(&count)
	return count, err
}

func (r *PropertyViewRepository) CountUniqueByPropertyID(ctx context.Context, propertyID uuid.UUID) (int64, error) {
	query := `
		SELECT COUNT(DISTINCT COALESCE(user_id::text, session_identifier))
		FROM property_views WHERE property_id = $1
	`
	var count int64
	err := r.pool.QueryRow(ctx, query, propertyID).Scan(&count)
	return count, err
}

func (r *PropertyViewRepository) ViewsByDay(ctx context.Context, days int) ([]dtos.PairStringInt64, error) {
	query := `
		SELECT DATE(created_at) as day, COUNT(*) as count
		FROM property_views
		WHERE created_at >= NOW() - make_interval(days => $1)
		GROUP BY DATE(created_at)
		ORDER BY day DESC
	`
	rows, err := r.pool.Query(ctx, query, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := []dtos.PairStringInt64{}
	for rows.Next() {
		var day time.Time
		var count int64
		if err := rows.Scan(&day, &count); err != nil {
			return nil, err
		}
		results = append(results, dtos.PairStringInt64{Key: day.Format("2006-01-02"), Value: count})
	}
	return results, rows.Err()
}

func (r *PropertyViewRepository) TopProperties(ctx context.Context, limit int) ([]dtos.TripleStringInt64, error) {
	query := `
		SELECT p.id, p.title, COUNT(pv.id) as views
		FROM property_views pv
		JOIN properties p ON pv.property_id = p.id
		GROUP BY p.id, p.title
		ORDER BY views DESC
		LIMIT $1
	`
	rows, err := r.pool.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := []dtos.TripleStringInt64{}
	for rows.Next() {
		var id uuid.UUID
		var title string
		var views int64
		if err := rows.Scan(&id, &title, &views); err != nil {
			return nil, err
		}
		results = append(results, dtos.TripleStringInt64{First: id.String(), Second: title, Third: views})
	}
	return results, rows.Err()
}

func (r *PropertyViewRepository) CountAll(ctx context.Context) (int64, error) {
	query := `SELECT COUNT(*) FROM property_views`
	var count int64
	err := r.pool.QueryRow(ctx, query).Scan(&count)
	return count, err
}

func (r *PropertyViewRepository) CountByBrokerID(ctx context.Context, brokerID uuid.UUID) (int64, error) {
	query := `
		SELECT COUNT(*) FROM property_views pv
		JOIN properties p ON pv.property_id = p.id
		WHERE p.broker_id = $1
	`
	var count int64
	err := r.pool.QueryRow(ctx, query, brokerID).Scan(&count)
	return count, err
}

func (r *PropertyViewRepository) TopPropertiesByBroker(ctx context.Context, brokerID uuid.UUID, limit int) ([]dtos.TripleStringInt64, error) {
	query := `
		SELECT p.id, p.title, COUNT(pv.id) as views
		FROM property_views pv
		JOIN properties p ON pv.property_id = p.id
		WHERE p.broker_id = $1
		GROUP BY p.id, p.title
		ORDER BY views DESC
		LIMIT $2
	`
	rows, err := r.pool.Query(ctx, query, brokerID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := []dtos.TripleStringInt64{}
	for rows.Next() {
		var id uuid.UUID
		var title string
		var views int64
		if err := rows.Scan(&id, &title, &views); err != nil {
			return nil, err
		}
		results = append(results, dtos.TripleStringInt64{First: id.String(), Second: title, Third: views})
	}
	return results, rows.Err()
}

func (r *PropertyViewRepository) ViewsByDayForBroker(ctx context.Context, brokerID uuid.UUID, days int) ([]dtos.PairStringInt64, error) {
	query := `
		SELECT DATE(pv.created_at) as day, COUNT(*) as count
		FROM property_views pv
		JOIN properties p ON p.id = pv.property_id
		WHERE p.broker_id = $1 AND pv.created_at >= NOW() - make_interval(days => $2)
		GROUP BY DATE(pv.created_at)
		ORDER BY day DESC`
	rows, err := r.pool.Query(ctx, query, brokerID, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := []dtos.PairStringInt64{}
	for rows.Next() {
		var day time.Time
		var count int64
		if err := rows.Scan(&day, &count); err != nil {
			return nil, err
		}
		results = append(results, dtos.PairStringInt64{Key: day.Format("2006-01-02"), Value: count})
	}
	return results, rows.Err()
}

var _ ports.PropertyViewRepository = (*PropertyViewRepository)(nil)
