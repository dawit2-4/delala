package services

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"delala-backend/internal/application/ports"
	"delala-backend/internal/domain/entities"
)

// writeAudit persists an audit entry with real old/new values (JSON).
// Failures are logged, never silently swallowed, but do not fail the
// operation that already succeeded.
func writeAudit(ctx context.Context, repo ports.AuditLogRepository, userID *uuid.UUID,
	action, entityType string, entityID *uuid.UUID, oldValues, newValues interface{},
	ipAddress, userAgent string) {
	if repo == nil {
		return
	}
	entry := &entities.AuditLog{
		ID:         uuid.New(),
		UserID:     userID,
		Action:     action,
		EntityType: entityType,
		EntityID:   entityID,
		OldValues:  marshalAuditValues(oldValues),
		NewValues:  marshalAuditValues(newValues),
		IPAddress:  ipAddress,
		UserAgent:  userAgent,
		CreatedAt:  time.Now(),
	}
	if err := repo.Save(ctx, entry); err != nil {
		log.Error().Err(err).Str("action", action).Msg("Failed to save audit log")
	}
}

func marshalAuditValues(values interface{}) string {
	if values == nil {
		return "{}"
	}
	data, err := json.Marshal(values)
	if err != nil {
		return "{}"
	}
	return string(data)
}
