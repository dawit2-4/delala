package repositories

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"

	"delala-backend/internal/application/ports"
	"delala-backend/internal/domain/entities"
)

type DelalaContactRepository struct {
	pool *pgxpool.Pool
}

func NewDelalaContactRepository(pool *pgxpool.Pool) *DelalaContactRepository {
	return &DelalaContactRepository{pool: pool}
}

func (r *DelalaContactRepository) GetPrimary(ctx context.Context) (*entities.DelalaContact, error) {
	query := `
		SELECT id, user_id, full_name, phone, whatsapp, is_primary, created_at
		FROM delala_contacts WHERE is_primary = true LIMIT 1
	`
	row := r.pool.QueryRow(ctx, query)
	return r.scanDelalaContact(row)
}

func (r *DelalaContactRepository) FindByUserID(ctx context.Context, userID uuid.UUID) (*entities.DelalaContact, error) {
	query := `
		SELECT id, user_id, full_name, phone, whatsapp, is_primary, created_at
		FROM delala_contacts WHERE user_id = $1 LIMIT 1
	`
	return r.scanDelalaContact(r.pool.QueryRow(ctx, query, userID))
}

func (r *DelalaContactRepository) UpsertForUser(ctx context.Context, contact *entities.DelalaContact) error {
	query := `
		INSERT INTO delala_contacts (id, user_id, full_name, phone, whatsapp, is_primary, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (user_id) WHERE user_id IS NOT NULL
		DO UPDATE SET full_name = EXCLUDED.full_name,
			phone = EXCLUDED.phone, whatsapp = EXCLUDED.whatsapp`
	_, err := r.pool.Exec(ctx, query, contact.ID, contact.UserID, contact.FullName,
		contact.Phone, contact.WhatsApp, contact.IsPrimary, contact.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to upsert delala contact: %w", err)
	}
	return nil
}

func (r *DelalaContactRepository) FindAll(ctx context.Context) ([]*entities.DelalaContact, error) {
	query := `
		SELECT id, user_id, full_name, phone, whatsapp, is_primary, created_at
		FROM delala_contacts ORDER BY is_primary DESC, created_at
	`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanDelalaContacts(rows)
}

func (r *DelalaContactRepository) Save(ctx context.Context, contact *entities.DelalaContact) error {
	query := `
		INSERT INTO delala_contacts (id, user_id, full_name, phone, whatsapp, is_primary, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.pool.Exec(ctx, query, contact.ID, contact.UserID, contact.FullName, contact.Phone, contact.WhatsApp, contact.IsPrimary, contact.CreatedAt)
	if err != nil {
		log.Error().Err(err).Msg("Failed to save delala contact")
		return fmt.Errorf("failed to save delala contact: %w", err)
	}
	return nil
}

func (r *DelalaContactRepository) Update(ctx context.Context, contact *entities.DelalaContact) error {
	query := `
		UPDATE delala_contacts SET full_name = $2, phone = $3, whatsapp = $4
		WHERE id = $1
	`
	_, err := r.pool.Exec(ctx, query, contact.ID, contact.FullName, contact.Phone, contact.WhatsApp)
	if err != nil {
		log.Error().Err(err).Msg("Failed to update delala contact")
		return fmt.Errorf("failed to update delala contact: %w", err)
	}
	return nil
}

func (r *DelalaContactRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM delala_contacts WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}

func (r *DelalaContactRepository) SetPrimary(ctx context.Context, id uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Reset all to non-primary
	_, err = tx.Exec(ctx, "UPDATE delala_contacts SET is_primary = false")
	if err != nil {
		return err
	}

	// Set the specified one as primary
	_, err = tx.Exec(ctx, "UPDATE delala_contacts SET is_primary = true WHERE id = $1", id)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *DelalaContactRepository) scanDelalaContact(row pgx.Row) (*entities.DelalaContact, error) {
	var contact entities.DelalaContact
	var userID *uuid.UUID

	err := row.Scan(&contact.ID, &userID, &contact.FullName, &contact.Phone, &contact.WhatsApp, &contact.IsPrimary, &contact.CreatedAt)
	contact.UserID = userID
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &contact, nil
}

func (r *DelalaContactRepository) scanDelalaContacts(rows pgx.Rows) ([]*entities.DelalaContact, error) {
	contacts := []*entities.DelalaContact{}
	for rows.Next() {
		contact, err := r.scanDelalaContact(rows)
		if err != nil {
			return nil, err
		}
		if contact != nil {
			contacts = append(contacts, contact)
		}
	}
	return contacts, rows.Err()
}

var _ ports.DelalaContactRepository = (*DelalaContactRepository)(nil)
