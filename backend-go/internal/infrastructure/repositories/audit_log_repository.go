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
)

type AuditLogRepository struct {
	pool *pgxpool.Pool
}

func NewAuditLogRepository(pool *pgxpool.Pool) *AuditLogRepository {
	return &AuditLogRepository{pool: pool}
}

func (r *AuditLogRepository) Save(ctx context.Context, logEntry *entities.AuditLog) error {
	query := `
		INSERT INTO audit_logs (id, user_id, action, entity_type, entity_id, old_values, new_values, ip_address, user_agent, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	oldValues := logEntry.OldValues
	if oldValues == "" {
		oldValues = "{}"
	}
	newValues := logEntry.NewValues
	if newValues == "" {
		newValues = "{}"
	}
	var ipAddress, userAgent *string
	if logEntry.IPAddress != "" {
		ipAddress = &logEntry.IPAddress
	}
	if logEntry.UserAgent != "" {
		userAgent = &logEntry.UserAgent
	}
	_, err := r.pool.Exec(ctx, query,
		logEntry.ID, logEntry.UserID, logEntry.Action, logEntry.EntityType,
		logEntry.EntityID, oldValues, newValues,
		ipAddress, userAgent, logEntry.CreatedAt,
	)
	if err != nil {
		log.Error().Err(err).Msg("Failed to save audit log")
		return fmt.Errorf("failed to save audit log: %w", err)
	}
	return nil
}

func (r *AuditLogRepository) FindAll(ctx context.Context, limit, offset int) ([]*entities.AuditLog, error) {
	query := `
		SELECT id, user_id, action, entity_type, entity_id, old_values, new_values, ip_address, user_agent, created_at
		FROM audit_logs ORDER BY created_at DESC LIMIT $1 OFFSET $2`
	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanAuditLogs(rows)
}

func (r *AuditLogRepository) FindByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entities.AuditLog, error) {
	query := `
		SELECT id, user_id, action, entity_type, entity_id, old_values, new_values, ip_address, user_agent, created_at
		FROM audit_logs WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`
	rows, err := r.pool.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanAuditLogs(rows)
}

func (r *AuditLogRepository) FindByEntity(ctx context.Context, entityType string, entityID uuid.UUID, limit, offset int) ([]*entities.AuditLog, error) {
	query := `
		SELECT id, user_id, action, entity_type, entity_id, old_values, new_values, ip_address, user_agent, created_at
		FROM audit_logs WHERE entity_type = $1 AND entity_id = $2 ORDER BY created_at DESC LIMIT $3 OFFSET $4
	`
	rows, err := r.pool.Query(ctx, query, entityType, entityID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanAuditLogs(rows)
}

func (r *AuditLogRepository) scanAuditLogs(rows pgx.Rows) ([]*entities.AuditLog, error) {
	logs := []*entities.AuditLog{}
	for rows.Next() {
		var logEntry entities.AuditLog
		var userID, entityID *uuid.UUID
		var oldValues, newValues *string
		var ipAddress, userAgent *string

		err := rows.Scan(&logEntry.ID, &userID, &logEntry.Action, &logEntry.EntityType,
			&entityID, &oldValues, &newValues, &ipAddress, &userAgent, &logEntry.CreatedAt)
		if err != nil {
			return nil, err
		}

		logEntry.UserID = userID
		logEntry.EntityID = entityID
		if oldValues != nil {
			logEntry.OldValues = *oldValues
		}
		if newValues != nil {
			logEntry.NewValues = *newValues
		}
		if ipAddress != nil {
			logEntry.IPAddress = *ipAddress
		}
		if userAgent != nil {
			logEntry.UserAgent = *userAgent
		}

		logs = append(logs, &logEntry)
	}
	return logs, rows.Err()
}

func (r *AuditLogRepository) GetRegistrationsByDay(ctx context.Context, days int) ([]dtos.PairStringInt64, error) {
	query := `
		SELECT DATE(created_at) as day, COUNT(*) as count
		FROM audit_logs
		WHERE action = 'REGISTER' AND created_at >= NOW() - make_interval(days => $1)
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

var _ ports.AuditLogRepository = (*AuditLogRepository)(nil)
