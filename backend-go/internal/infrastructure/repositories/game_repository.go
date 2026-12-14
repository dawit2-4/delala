package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/application/ports"
	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/valueobjects"
)

type GameRepository struct {
	pool *pgxpool.Pool
}

func NewGameRepository(pool *pgxpool.Pool) *GameRepository {
	return &GameRepository{pool: pool}
}

// GetOrCreateCurrentRound returns the active round for today, creating one
// from a random AVAILABLE property when none exists (or yesterday's expired).
func (r *GameRepository) GetOrCreateCurrentRound(ctx context.Context) (*entities.GameRound, *entities.Property, error) {
	round, property, err := r.findActiveRound(ctx)
	if err != nil || round != nil {
		return round, property, err
	}

	// Expire stale rounds, then pick a random published property.
	if _, err := r.pool.Exec(ctx,
		`UPDATE game_rounds SET is_active = false
		 WHERE is_active = true AND end_date IS NOT NULL AND end_date < CURRENT_DATE`); err != nil {
		return nil, nil, err
	}

	var propertyID uuid.UUID
	err = r.pool.QueryRow(ctx,
		`SELECT id FROM properties WHERE status = 'AVAILABLE' ORDER BY RANDOM() LIMIT 1`).Scan(&propertyID)
	if err == pgx.ErrNoRows {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}

	newRound := &entities.GameRound{
		ID:         uuid.New(),
		PropertyID: propertyID,
		StartDate:  time.Now().UTC().Truncate(24 * time.Hour),
		IsActive:   true,
	}
	endDate := newRound.StartDate
	newRound.EndDate = &endDate

	_, err = r.pool.Exec(ctx,
		`INSERT INTO game_rounds (id, property_id, start_date, end_date, is_active)
		 VALUES ($1, $2, CURRENT_DATE, CURRENT_DATE, true)
		 ON CONFLICT (is_active) WHERE is_active = true DO NOTHING`,
		newRound.ID, newRound.PropertyID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create game round: %w", err)
	}

	// Re-read: either our round or a concurrent creator's round won.
	return r.findActiveRound(ctx)
}

func (r *GameRepository) findActiveRound(ctx context.Context) (*entities.GameRound, *entities.Property, error) {
	var round entities.GameRound
	var endDate sql.NullTime
	err := r.pool.QueryRow(ctx,
		`SELECT id, property_id, start_date, end_date, is_active
		 FROM game_rounds
		 WHERE is_active = true AND (end_date IS NULL OR end_date >= CURRENT_DATE)
		 ORDER BY start_date DESC LIMIT 1`).Scan(
		&round.ID, &round.PropertyID, &round.StartDate, &endDate, &round.IsActive)
	if err == pgx.ErrNoRows {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	if endDate.Valid {
		round.EndDate = &endDate.Time
	}

	property, err := scanProperty(r.pool.QueryRow(ctx,
		`SELECT `+propertyColumns+` FROM properties p WHERE p.id = $1`, round.PropertyID))
	if err != nil {
		return nil, nil, err
	}
	if property == nil {
		return nil, nil, nil
	}
	return &round, property, nil
}

func (r *GameRepository) FindRoundByID(ctx context.Context, id uuid.UUID) (*entities.GameRound, error) {
	var round entities.GameRound
	var endDate sql.NullTime
	err := r.pool.QueryRow(ctx,
		`SELECT id, property_id, start_date, end_date, is_active
		 FROM game_rounds WHERE id = $1`, id).Scan(
		&round.ID, &round.PropertyID, &round.StartDate, &endDate, &round.IsActive)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if endDate.Valid {
		round.EndDate = &endDate.Time
	}
	return &round, nil
}

func (r *GameRepository) FindGuessByRoundAndUser(ctx context.Context, roundID, userID uuid.UUID) (*entities.GameGuess, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT id, round_id, user_id, property_id, guessed_etb, actual_etb, points, created_at
		 FROM game_guesses WHERE round_id = $1 AND user_id = $2`, roundID, userID)
	return scanGameGuess(row)
}

func (r *GameRepository) SaveGuess(ctx context.Context, guess *entities.GameGuess) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO game_guesses (id, round_id, user_id, property_id, guessed_etb, actual_etb, points, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		guess.ID, guess.RoundID, guess.UserID, guess.PropertyID,
		guess.GuessedEtb.Cents(), guess.ActualEtb.Cents(), guess.Points, guess.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to save game guess: %w", err)
	}
	return nil
}

func (r *GameRepository) GetLeaderboard(ctx context.Context, limit int) ([]dtos.LeaderboardEntryDTO, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT u.id, u.full_name, SUM(gg.points) AS total_points, COUNT(gg.id) AS total_guesses
		 FROM game_guesses gg
		 JOIN users u ON gg.user_id = u.id
		 GROUP BY u.id, u.full_name
		 ORDER BY total_points DESC, total_guesses ASC, u.full_name ASC
		 LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := []dtos.LeaderboardEntryDTO{}
	for rows.Next() {
		var entry dtos.LeaderboardEntryDTO
		var userID uuid.UUID
		if err := rows.Scan(&userID, &entry.Name, &entry.Points, &entry.Guesses); err != nil {
			return nil, err
		}
		entry.UserID = userID.String()
		results = append(results, entry)
	}
	return results, rows.Err()
}

func (r *GameRepository) FindGuessesByUser(ctx context.Context, userID uuid.UUID) ([]*entities.GameGuess, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, round_id, user_id, property_id, guessed_etb, actual_etb, points, created_at
		 FROM game_guesses WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	guesses := []*entities.GameGuess{}
	for rows.Next() {
		guess, err := scanGameGuess(rows)
		if err != nil {
			return nil, err
		}
		if guess != nil {
			guesses = append(guesses, guess)
		}
	}
	return guesses, rows.Err()
}

func (r *GameRepository) GetUserRank(ctx context.Context, userID uuid.UUID) (int, int, int, error) {
	var points, guesses int
	err := r.pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(points), 0), COUNT(*) FROM game_guesses WHERE user_id = $1`,
		userID).Scan(&points, &guesses)
	if err != nil {
		return 0, 0, 0, err
	}
	if guesses == 0 {
		return 0, 0, 0, nil
	}
	var ahead int
	err = r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM (
			SELECT user_id, SUM(points) AS total FROM game_guesses GROUP BY user_id
		 ) totals WHERE totals.total > $1`, points).Scan(&ahead)
	if err != nil {
		return 0, 0, 0, err
	}
	return ahead + 1, points, guesses, nil
}

func scanGameGuess(row pgx.Row) (*entities.GameGuess, error) {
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

var _ ports.GameRepository = (*GameRepository)(nil)
