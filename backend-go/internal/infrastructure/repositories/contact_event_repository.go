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
	"delala-backend/internal/domain/enums"
)

type ContactEventRepository struct {
	pool *pgxpool.Pool
}

func NewContactEventRepository(pool *pgxpool.Pool) *ContactEventRepository {
	return &ContactEventRepository{pool: pool}
}

func (r *ContactEventRepository) Save(ctx context.Context, event *entities.ContactEvent) error {
	query := `
		INSERT INTO contact_events (id, user_id, property_id, contact_type, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.pool.Exec(ctx, query, event.ID, event.UserID, event.PropertyID, event.ContactType.String(), event.CreatedAt)
	if err != nil {
		log.Error().Err(err).Msg("Failed to save contact event")
		return fmt.Errorf("failed to save contact event: %w", err)
	}
	return nil
}

func (r *ContactEventRepository) CountByUserID(ctx context.Context, userID uuid.UUID) (int64, error) {
	query := `SELECT COUNT(*) FROM contact_events WHERE user_id = $1`
	var count int64
	err := r.pool.QueryRow(ctx, query, userID).Scan(&count)
	return count, err
}

func (r *ContactEventRepository) CountByType(ctx context.Context, contactType enums.ContactType, propertyID *uuid.UUID) (int64, error) {
	query := `SELECT COUNT(*) FROM contact_events WHERE contact_type = $1`
	args := []interface{}{contactType.String()}

	if propertyID != nil {
		query += ` AND property_id = $2`
		args = append(args, *propertyID)
	}

	var count int64
	err := r.pool.QueryRow(ctx, query, args...).Scan(&count)
	return count, err
}

func (r *ContactEventRepository) EventsByDay(ctx context.Context, contactType enums.ContactType, days int) ([]dtos.PairStringInt64, error) {
	query := `
		SELECT DATE(created_at) as day, COUNT(*) as count
		FROM contact_events
		WHERE contact_type = $1 AND created_at >= NOW() - make_interval(days => $2)
		GROUP BY DATE(created_at)
		ORDER BY day DESC
	`
	rows, err := r.pool.Query(ctx, query, contactType.String(), days)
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

func (r *ContactEventRepository) CountAllByType(ctx context.Context, contactType enums.ContactType) (int64, error) {
	query := `SELECT COUNT(*) FROM contact_events WHERE contact_type = $1`
	var count int64
	err := r.pool.QueryRow(ctx, query, contactType.String()).Scan(&count)
	return count, err
}

func (r *ContactEventRepository) CountByBrokerID(ctx context.Context, brokerID uuid.UUID, contactType enums.ContactType) (int64, error) {
	query := `
		SELECT COUNT(*) FROM contact_events ce
		JOIN properties p ON ce.property_id = p.id
		WHERE p.broker_id = $1 AND ce.contact_type = $2
	`
	var count int64
	err := r.pool.QueryRow(ctx, query, brokerID, contactType.String()).Scan(&count)
	return count, err
}

func (r *ContactEventRepository) FindByBrokerID(ctx context.Context, brokerID uuid.UUID, limit, offset int) ([]*entities.ContactEvent, error) {
	query := `
		SELECT ce.id, ce.user_id, ce.property_id, ce.contact_type, ce.created_at
		FROM contact_events ce
		JOIN properties p ON p.id = ce.property_id
		WHERE p.broker_id = $1
		ORDER BY ce.created_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.pool.Query(ctx, query, brokerID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	events := []*entities.ContactEvent{}
	for rows.Next() {
		var event entities.ContactEvent
		var propertyID *uuid.UUID
		var contactType string
		if err := rows.Scan(&event.ID, &event.UserID, &propertyID, &contactType, &event.CreatedAt); err != nil {
			return nil, err
		}
		event.PropertyID = propertyID
		event.ContactType = enums.ContactType(contactType)
		events = append(events, &event)
	}
	return events, rows.Err()
}

var _ ports.ContactEventRepository = (*ContactEventRepository)(nil)
