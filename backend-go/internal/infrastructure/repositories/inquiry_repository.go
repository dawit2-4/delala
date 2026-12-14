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
)

type InquiryRepository struct {
	pool *pgxpool.Pool
}

func NewInquiryRepository(pool *pgxpool.Pool) *InquiryRepository {
	return &InquiryRepository{pool: pool}
}

func (r *InquiryRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.Inquiry, error) {
	query := `
		SELECT id, user_id, property_id, message, status, created_at, updated_at
		FROM inquiries WHERE id = $1
	`
	row := r.pool.QueryRow(ctx, query, id)
	return r.scanInquiry(row)
}

func (r *InquiryRepository) FindByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entities.Inquiry, error) {
	query := `
		SELECT id, user_id, property_id, message, status, created_at, updated_at
		FROM inquiries WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`
	rows, err := r.pool.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanInquiries(rows)
}

func (r *InquiryRepository) CountByUserID(ctx context.Context, userID uuid.UUID) (int64, error) {
	query := `SELECT COUNT(*) FROM inquiries WHERE user_id = $1`
	var count int64
	err := r.pool.QueryRow(ctx, query, userID).Scan(&count)
	return count, err
}

func (r *InquiryRepository) FindByPropertyID(ctx context.Context, propertyID uuid.UUID, limit, offset int) ([]*entities.Inquiry, error) {
	query := `
		SELECT id, user_id, property_id, message, status, created_at, updated_at
		FROM inquiries WHERE property_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`
	rows, err := r.pool.Query(ctx, query, propertyID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanInquiries(rows)
}

func (r *InquiryRepository) CountByPropertyID(ctx context.Context, propertyID uuid.UUID) (int64, error) {
	query := `SELECT COUNT(*) FROM inquiries WHERE property_id = $1`
	var count int64
	err := r.pool.QueryRow(ctx, query, propertyID).Scan(&count)
	return count, err
}

func (r *InquiryRepository) FindByBrokerID(ctx context.Context, brokerID uuid.UUID, limit, offset int) ([]*entities.Inquiry, error) {
	query := `
		SELECT i.id, i.user_id, i.property_id, i.message, i.status, i.created_at, i.updated_at
		FROM inquiries i
		JOIN properties p ON i.property_id = p.id
		WHERE p.broker_id = $1
		ORDER BY i.created_at DESC LIMIT $2 OFFSET $3
	`
	rows, err := r.pool.Query(ctx, query, brokerID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanInquiries(rows)
}

func (r *InquiryRepository) CountByBrokerID(ctx context.Context, brokerID uuid.UUID) (int64, error) {
	query := `
		SELECT COUNT(*) FROM inquiries i
		JOIN properties p ON i.property_id = p.id
		WHERE p.broker_id = $1
	`
	var count int64
	err := r.pool.QueryRow(ctx, query, brokerID).Scan(&count)
	return count, err
}

func (r *InquiryRepository) FindAll(ctx context.Context, limit, offset int) ([]*entities.Inquiry, error) {
	query := `
		SELECT id, user_id, property_id, message, status, created_at, updated_at
		FROM inquiries ORDER BY created_at DESC LIMIT $1 OFFSET $2
	`
	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanInquiries(rows)
}

func (r *InquiryRepository) CountAll(ctx context.Context) (int64, error) {
	query := `SELECT COUNT(*) FROM inquiries`
	var count int64
	err := r.pool.QueryRow(ctx, query).Scan(&count)
	return count, err
}

func (r *InquiryRepository) Save(ctx context.Context, inquiry *entities.Inquiry) error {
	query := `
		INSERT INTO inquiries (id, user_id, property_id, message, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.pool.Exec(ctx, query,
		inquiry.ID, inquiry.UserID, inquiry.PropertyID, inquiry.Message,
		inquiry.Status.String(), inquiry.CreatedAt, inquiry.UpdatedAt,
	)
	if err != nil {
		log.Error().Err(err).Msg("Failed to save inquiry")
		return fmt.Errorf("failed to save inquiry: %w", err)
	}
	return nil
}

func (r *InquiryRepository) Update(ctx context.Context, inquiry *entities.Inquiry) error {
	query := `
		UPDATE inquiries SET user_id = $2, property_id = $3, message = $4,
			status = $5, updated_at = $6
		WHERE id = $1
	`
	_, err := r.pool.Exec(ctx, query,
		inquiry.ID, inquiry.UserID, inquiry.PropertyID, inquiry.Message,
		inquiry.Status.String(), inquiry.UpdatedAt,
	)
	if err != nil {
		log.Error().Err(err).Msg("Failed to update inquiry")
		return fmt.Errorf("failed to update inquiry: %w", err)
	}
	return nil
}

func (r *InquiryRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status enums.InquiryStatus) error {
	query := `UPDATE inquiries SET status = $1, updated_at = NOW() WHERE id = $2`
	_, err := r.pool.Exec(ctx, query, status.String(), id)
	return err
}

func (r *InquiryRepository) GetByDay(ctx context.Context, days int) ([]dtos.PairStringInt64, error) {
	query := `
		SELECT DATE(created_at) as day, COUNT(*) as count
		FROM inquiries
		WHERE created_at >= NOW() - INTERVAL '$1 days'
		GROUP BY DATE(created_at)
		ORDER BY day DESC
	`
	rows, err := r.pool.Query(ctx, query, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []dtos.PairStringInt64
	for rows.Next() {
		var day string
		var count int64
		if err := rows.Scan(&day, &count); err != nil {
			return nil, err
		}
		results = append(results, dtos.PairStringInt64{Key: day, Value: count})
	}
	return results, rows.Err()
}

func (r *InquiryRepository) GetByBrokerByDay(ctx context.Context, brokerID uuid.UUID, days int) ([]dtos.PairStringInt64, error) {
	query := `
		SELECT DATE(i.created_at) as day, COUNT(*) as count
		FROM inquiries i
		JOIN properties p ON i.property_id = p.id
		WHERE p.broker_id = $1 AND i.created_at >= NOW() - INTERVAL '$2 days'
		GROUP BY DATE(i.created_at)
		ORDER BY day DESC
	`
	rows, err := r.pool.Query(ctx, query, brokerID, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []dtos.PairStringInt64
	for rows.Next() {
		var day string
		var count int64
		if err := rows.Scan(&day, &count); err != nil {
			return nil, err
		}
		results = append(results, dtos.PairStringInt64{Key: day, Value: count})
	}
	return results, rows.Err()
}

func (r *InquiryRepository) scanInquiry(row pgx.Row) (*entities.Inquiry, error) {
	var inquiry entities.Inquiry
	var statusStr string

	err := row.Scan(&inquiry.ID, &inquiry.UserID, &inquiry.PropertyID, &inquiry.Message,
		&statusStr, &inquiry.CreatedAt, &inquiry.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	status, err := enums.ParseInquiryStatus(statusStr)
	if err != nil {
		return nil, fmt.Errorf("invalid inquiry status in database: %w", err)
	}
	inquiry.Status = status

	return &inquiry, nil
}

func (r *InquiryRepository) scanInquiries(rows pgx.Rows) ([]*entities.Inquiry, error) {
	var inquiries []*entities.Inquiry
	for rows.Next() {
		inquiry, err := r.scanInquiry(rows)
		if err != nil {
			return nil, err
		}
		if inquiry != nil {
			inquiries = append(inquiries, inquiry)
		}
	}
	return inquiries, rows.Err()
}

var _ ports.InquiryRepository = (*InquiryRepository)(nil)