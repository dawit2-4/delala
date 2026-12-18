package repositories

import (
	"context"
	"fmt"
	"time"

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

const inquiryDetailedColumns = `
	i.id, i.property_id, p.title, i.user_id, u.full_name, COALESCE(u.phone_number, ''),
	i.message, i.status, i.created_at, i.updated_at`

func scanDetailedInquiries(rows pgx.Rows) ([]dtos.InquiryDTO, error) {
	items := []dtos.InquiryDTO{}
	for rows.Next() {
		var dto dtos.InquiryDTO
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&dto.ID, &dto.PropertyID, &dto.PropertyTitle,
			&dto.CustomerID, &dto.CustomerName, &dto.CustomerPhone,
			&dto.Message, &dto.Status, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		dto.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		dto.UpdatedAt = updatedAt.UTC().Format(time.RFC3339)
		items = append(items, dto)
	}
	return items, rows.Err()
}

func (r *InquiryRepository) FindDetailedByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]dtos.InquiryDTO, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+inquiryDetailedColumns+`
		FROM inquiries i
		JOIN properties p ON p.id = i.property_id
		JOIN users u ON u.id = i.user_id
		WHERE i.user_id = $1 ORDER BY i.created_at DESC LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanDetailedInquiries(rows)
}

func (r *InquiryRepository) FindDetailedByPropertyID(ctx context.Context, propertyID uuid.UUID, limit, offset int) ([]dtos.InquiryDTO, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+inquiryDetailedColumns+`
		FROM inquiries i
		JOIN properties p ON p.id = i.property_id
		JOIN users u ON u.id = i.user_id
		WHERE i.property_id = $1 ORDER BY i.created_at DESC LIMIT $2 OFFSET $3`, propertyID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanDetailedInquiries(rows)
}

func (r *InquiryRepository) FindDetailedByBrokerID(ctx context.Context, brokerID uuid.UUID, limit, offset int) ([]dtos.InquiryDTO, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+inquiryDetailedColumns+`
		FROM inquiries i
		JOIN properties p ON p.id = i.property_id
		JOIN users u ON u.id = i.user_id
		WHERE p.broker_id = $1 ORDER BY i.created_at DESC LIMIT $2 OFFSET $3`, brokerID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanDetailedInquiries(rows)
}

func (r *InquiryRepository) CountByUserID(ctx context.Context, userID uuid.UUID) (int64, error) {
	query := `SELECT COUNT(*) FROM inquiries WHERE user_id = $1`
	var count int64
	err := r.pool.QueryRow(ctx, query, userID).Scan(&count)
	return count, err
}

func (r *InquiryRepository) CountByPropertyID(ctx context.Context, propertyID uuid.UUID) (int64, error) {
	query := `SELECT COUNT(*) FROM inquiries WHERE property_id = $1`
	var count int64
	err := r.pool.QueryRow(ctx, query, propertyID).Scan(&count)
	return count, err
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

func (r *InquiryRepository) GetByBrokerByDay(ctx context.Context, brokerID uuid.UUID, days int) ([]dtos.PairStringInt64, error) {
	query := `
		SELECT DATE(i.created_at) as day, COUNT(*) as count
		FROM inquiries i
		JOIN properties p ON i.property_id = p.id
		WHERE p.broker_id = $1 AND i.created_at >= NOW() - make_interval(days => $2)
		GROUP BY DATE(i.created_at)
		ORDER BY day DESC
	`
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

var _ ports.InquiryRepository = (*InquiryRepository)(nil)
