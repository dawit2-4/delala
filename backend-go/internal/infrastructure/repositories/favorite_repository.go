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

type FavoriteRepository struct {
	pool *pgxpool.Pool
}

func NewFavoriteRepository(pool *pgxpool.Pool) *FavoriteRepository {
	return &FavoriteRepository{pool: pool}
}

func (r *FavoriteRepository) FindByUserAndProperty(ctx context.Context, userID, propertyID uuid.UUID) (*entities.Favorite, error) {
	query := `
		SELECT id, user_id, property_id, created_at
		FROM favorites WHERE user_id = $1 AND property_id = $2
	`
	row := r.pool.QueryRow(ctx, query, userID, propertyID)
	return r.scanFavorite(row)
}

func (r *FavoriteRepository) FindByUserID(ctx context.Context, userID uuid.UUID) ([]*entities.Favorite, error) {
	query := `
		SELECT id, user_id, property_id, created_at
		FROM favorites WHERE user_id = $1 ORDER BY created_at DESC
	`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanFavorites(rows)
}

func (r *FavoriteRepository) FindByPropertyID(ctx context.Context, propertyID uuid.UUID) ([]*entities.Favorite, error) {
	query := `
		SELECT id, user_id, property_id, created_at
		FROM favorites WHERE property_id = $1 ORDER BY created_at DESC
	`
	rows, err := r.pool.Query(ctx, query, propertyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanFavorites(rows)
}

func (r *FavoriteRepository) Save(ctx context.Context, favorite *entities.Favorite) error {
	query := `
		INSERT INTO favorites (id, user_id, property_id, created_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, property_id) DO NOTHING
	`
	_, err := r.pool.Exec(ctx, query, favorite.ID, favorite.UserID, favorite.PropertyID, favorite.CreatedAt)
	if err != nil {
		log.Error().Err(err).Msg("Failed to save favorite")
		return fmt.Errorf("failed to save favorite: %w", err)
	}
	return nil
}

func (r *FavoriteRepository) DeleteByUserAndProperty(ctx context.Context, userID, propertyID uuid.UUID) error {
	query := `DELETE FROM favorites WHERE user_id = $1 AND property_id = $2`
	_, err := r.pool.Exec(ctx, query, userID, propertyID)
	return err
}

func (r *FavoriteRepository) Exists(ctx context.Context, userID, propertyID uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM favorites WHERE user_id = $1 AND property_id = $2)`
	var exists bool
	err := r.pool.QueryRow(ctx, query, userID, propertyID).Scan(&exists)
	return exists, err
}

func (r *FavoriteRepository) scanFavorite(row pgx.Row) (*entities.Favorite, error) {
	var favorite entities.Favorite
	err := row.Scan(&favorite.ID, &favorite.UserID, &favorite.PropertyID, &favorite.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &favorite, nil
}

func (r *FavoriteRepository) scanFavorites(rows pgx.Rows) ([]*entities.Favorite, error) {
	favorites := []*entities.Favorite{}
	for rows.Next() {
		favorite, err := r.scanFavorite(rows)
		if err != nil {
			return nil, err
		}
		if favorite != nil {
			favorites = append(favorites, favorite)
		}
	}
	return favorites, rows.Err()
}

var _ ports.FavoriteRepository = (*FavoriteRepository)(nil)
