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
	"delala-backend/internal/domain/valueobjects"
)

type GameRepository struct {
	pool *pgxpool.Pool
}

func NewGameRepository(pool *pgxpool.Pool) *GameRepository {
	return &GameRepository{pool: pool}
}

func (r *GameRepository) GetCurrentRoundProperty(ctx context.Context) (*entities.Property, error) {
	query := `
		SELECT p.id, p.broker_id, p.title, p.description, p.property_type, p.price_etb, p.currency,
			p.location, p.neighborhood, p.city, p.area_sqm, p.bedrooms, p.bathrooms, p.parking_spaces,
			p.status, p.is_featured, p.created_at, p.updated_at
		FROM game_rounds gr
		JOIN properties p ON gr.property_id = p.id
		WHERE gr.is_active = true AND (gr.end_date IS NULL OR gr.end_date >= CURRENT_DATE)
		ORDER BY gr.start_date DESC LIMIT 1
	`
	row := r.pool.QueryRow(ctx, query)
	return r.scanPropertyForGame(row)
}

func (r *GameRepository) FindGuessByRoundAndUser(ctx context.Context, roundID, userID uuid.UUID) (*entities.GameGuess, error) {
	query := `
		SELECT id, round_id, user_id, property_id, guessed_etb, actual_etb, points, created_at
		FROM game_guesses WHERE round_id = $1 AND user_id = $2
	`
	row := r.pool.QueryRow(ctx, query, roundID, userID)
	return r.scanGameGuess(row)
}

func (r *GameRepository) SaveGuess(ctx context.Context, guess *entities.GameGuess) error {
	query := `
		INSERT INTO game_guesses (id, round_id, user_id, property_id, guessed_etb, actual_etb, points, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.pool.Exec(ctx, query,
		guess.ID, guess.RoundID, guess.UserID, guess.PropertyID,
		guess.GuessedEtb.Cents(), guess.ActualEtb.Cents(), guess.Points, guess.CreatedAt,
	)
	if err != nil {
		log.Error().Err(err).Msg("Failed to save game guess")
		return fmt.Errorf("failed to save game guess: %w", err)
	}
	return nil
}

func (r *GameRepository) GetLeaderboard(ctx context.Context, limit int) ([]dtos.LeaderboardEntryDTO, error) {
	query := `
		SELECT u.full_name, SUM(gg.points) as total_points, COUNT(gg.id) as total_guesses
		FROM game_guesses gg
		JOIN users u ON gg.user_id = u.id
		GROUP BY u.id, u.full_name
		ORDER BY total_points DESC, total_guesses ASC
		LIMIT $1
	`
	rows, err := r.pool.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []dtos.LeaderboardEntryDTO
	for rows.Next() {
		var entry dtos.LeaderboardEntryDTO
		if err := rows.Scan(&entry.Name, &entry.Points, &entry.Guesses); err != nil {
			return nil, err
		}
		results = append(results, entry)
	}
	return results, rows.Err()
}

func (r *GameRepository) FindGuessesByUser(ctx context.Context, userID uuid.UUID) ([]*entities.GameGuess, error) {
	query := `
		SELECT id, round_id, user_id, property_id, guessed_etb, actual_etb, points, created_at
		FROM game_guesses WHERE user_id = $1 ORDER BY created_at DESC
	`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanGameGuesses(rows)
}

func (r *GameRepository) scanPropertyForGame(row pgx.Row) (*entities.Property, error) {
	var property entities.Property
	var propertyTypeStr, statusStr string
	var priceCents int64

	err := row.Scan(
		&property.ID, &property.BrokerID, &property.Title, &property.Description,
		&propertyTypeStr, &priceCents, &property.Currency,
		&property.Location, &property.Neighborhood, &property.City,
		&property.AreaSqm, &property.Bedrooms, &property.Bathrooms, &property.ParkingSpaces,
		&statusStr, &property.IsFeatured, &property.CreatedAt, &property.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	propertyType, err := parsePropertyType(propertyTypeStr)
	if err != nil {
		return nil, fmt.Errorf("invalid property type: %w", err)
	}
	property.PropertyType = propertyType

	status, err := parsePropertyStatus(statusStr)
	if err != nil {
		return nil, fmt.Errorf("invalid property status: %w", err)
	}
	property.Status = status

	property.PriceEtb = valueobjects.NewMoney(priceCents)

	return &property, nil
}

func (r *GameRepository) scanGameGuess(row pgx.Row) (*entities.GameGuess, error) {
	var guess entities.GameGuess
	var guessedCents, actualCents int64

	err := row.Scan(&guess.ID, &guess.RoundID, &guess.UserID, &guess.PropertyID,
		&guessedCents, &actualCents, &guess.Points, &guess.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	guess.GuessedEtb = valueobjects.NewMoney(guessedCents)
	guess.ActualEtb = valueobjects.NewMoney(actualCents)

	return &guess, nil
}

func (r *GameRepository) scanGameGuesses(rows pgx.Rows) ([]*entities.GameGuess, error) {
	var guesses []*entities.GameGuess
	for rows.Next() {
		guess, err := r.scanGameGuess(rows)
		if err != nil {
			return nil, err
		}
		if guess != nil {
			guesses = append(guesses, guess)
		}
	}
	return guesses, rows.Err()
}

// Helper functions to avoid circular dependency with enums package
func parsePropertyType(s string) (enums.PropertyType, error) {
	switch s {
	case "HOUSE":
		return enums.PropertyTypeHouse, nil
	case "APARTMENT":
		return enums.PropertyTypeApartment, nil
	case "VILLA":
		return enums.PropertyTypeVilla, nil
	case "CONDOMINIUM":
		return enums.PropertyTypeCondominium, nil
	case "LAND":
		return enums.PropertyTypeLand, nil
	default:
		return "", fmt.Errorf("invalid property type: %s", s)
	}
}

func parsePropertyStatus(s string) (enums.PropertyStatus, error) {
	switch s {
	case "AVAILABLE":
		return enums.PropertyStatusAvailable, nil
	case "RESERVED":
		return enums.PropertyStatusReserved, nil
	case "SOLD":
		return enums.PropertyStatusSold, nil
	case "INACTIVE":
		return enums.PropertyStatusInactive, nil
	default:
		return "", fmt.Errorf("invalid property status: %s", s)
	}
}

var _ ports.GameRepository = (*GameRepository)(nil)