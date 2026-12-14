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
	"delala-backend/internal/domain/enums"
)

type PropertyMediaRepository struct {
	pool *pgxpool.Pool
}

func NewPropertyMediaRepository(pool *pgxpool.Pool) *PropertyMediaRepository {
	return &PropertyMediaRepository{pool: pool}
}

func (r *PropertyMediaRepository) FindByPropertyID(ctx context.Context, propertyID uuid.UUID) ([]*entities.PropertyMedia, error) {
	query := `
		SELECT id, property_id, media_type, media_url, thumbnail_url, display_order, created_at
		FROM property_media WHERE property_id = $1 ORDER BY display_order
	`
	rows, err := r.pool.Query(ctx, query, propertyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanPropertyMedias(rows)
}

func (r *PropertyMediaRepository) FindByPropertyIDs(ctx context.Context, propertyIDs []uuid.UUID) (map[uuid.UUID][]*entities.PropertyMedia, error) {
	result := make(map[uuid.UUID][]*entities.PropertyMedia, len(propertyIDs))
	if len(propertyIDs) == 0 {
		return result, nil
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, property_id, media_type, media_url, thumbnail_url, display_order, created_at
		FROM property_media WHERE property_id = ANY($1)
		ORDER BY property_id, display_order, created_at`, propertyIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	medias, err := r.scanPropertyMedias(rows)
	if err != nil {
		return nil, err
	}
	for _, media := range medias {
		result[media.PropertyID] = append(result[media.PropertyID], media)
	}
	return result, nil
}

func (r *PropertyMediaRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.PropertyMedia, error) {
	query := `
		SELECT id, property_id, media_type, media_url, thumbnail_url, display_order, created_at
		FROM property_media WHERE id = $1
	`
	row := r.pool.QueryRow(ctx, query, id)
	return r.scanPropertyMedia(row)
}

func (r *PropertyMediaRepository) Save(ctx context.Context, media *entities.PropertyMedia) error {
	query := `
		INSERT INTO property_media (id, property_id, media_type, media_url, thumbnail_url, display_order, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.pool.Exec(ctx, query,
		media.ID, media.PropertyID, media.MediaType.String(),
		media.MediaURL, media.ThumbnailURL, media.DisplayOrder, media.CreatedAt,
	)
	if err != nil {
		log.Error().Err(err).Msg("Failed to save property media")
		return fmt.Errorf("failed to save property media: %w", err)
	}
	return nil
}

func (r *PropertyMediaRepository) Update(ctx context.Context, media *entities.PropertyMedia) error {
	query := `
		UPDATE property_media SET property_id = $2, media_type = $3, media_url = $4,
			thumbnail_url = $5, display_order = $6
		WHERE id = $1
	`
	_, err := r.pool.Exec(ctx, query,
		media.ID, media.PropertyID, media.MediaType.String(),
		media.MediaURL, media.ThumbnailURL, media.DisplayOrder,
	)
	if err != nil {
		log.Error().Err(err).Msg("Failed to update property media")
		return fmt.Errorf("failed to update property media: %w", err)
	}
	return nil
}

func (r *PropertyMediaRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM property_media WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}

func (r *PropertyMediaRepository) DeleteByPropertyID(ctx context.Context, propertyID uuid.UUID) error {
	query := `DELETE FROM property_media WHERE property_id = $1`
	_, err := r.pool.Exec(ctx, query, propertyID)
	return err
}

func (r *PropertyMediaRepository) Reorder(ctx context.Context, propertyID uuid.UUID, mediaIDs []uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for i, mediaID := range mediaIDs {
		_, err = tx.Exec(ctx, "UPDATE property_media SET display_order = $1 WHERE id = $2 AND property_id = $3", i, mediaID, propertyID)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *PropertyMediaRepository) scanPropertyMedia(row pgx.Row) (*entities.PropertyMedia, error) {
	var media entities.PropertyMedia
	var mediaTypeStr string
	var thumbnailURL *string

	err := row.Scan(
		&media.ID, &media.PropertyID, &mediaTypeStr, &media.MediaURL,
		&thumbnailURL, &media.DisplayOrder, &media.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	mediaType, err := enums.ParseMediaType(mediaTypeStr)
	if err != nil {
		return nil, fmt.Errorf("invalid media type in database: %w", err)
	}
	media.MediaType = mediaType
	media.ThumbnailURL = thumbnailURL

	return &media, nil
}

func (r *PropertyMediaRepository) scanPropertyMedias(rows pgx.Rows) ([]*entities.PropertyMedia, error) {
	medias := []*entities.PropertyMedia{}
	for rows.Next() {
		media, err := r.scanPropertyMedia(rows)
		if err != nil {
			return nil, err
		}
		if media != nil {
			medias = append(medias, media)
		}
	}
	return medias, rows.Err()
}

var _ ports.PropertyMediaRepository = (*PropertyMediaRepository)(nil)
