package services

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/enums"
	"delala-backend/internal/domain/valueobjects"
)

type mockGameRepository struct {
	round    *entities.GameRound
	property *entities.Property
	guesses  []*entities.GameGuess
}

func (m *mockGameRepository) GetOrCreateCurrentRound(ctx context.Context) (*entities.GameRound, *entities.Property, error) {
	return m.round, m.property, nil
}
func (m *mockGameRepository) FindRoundByID(ctx context.Context, id uuid.UUID) (*entities.GameRound, error) {
	if m.round != nil && m.round.ID == id {
		return m.round, nil
	}
	return nil, nil
}
func (m *mockGameRepository) FindGuessByRoundAndUser(ctx context.Context, roundID, userID uuid.UUID) (*entities.GameGuess, error) {
	for _, guess := range m.guesses {
		if guess.RoundID == roundID && guess.UserID == userID {
			return guess, nil
		}
	}
	return nil, nil
}
func (m *mockGameRepository) SaveGuess(ctx context.Context, guess *entities.GameGuess) error {
	m.guesses = append(m.guesses, guess)
	return nil
}
func (m *mockGameRepository) GetLeaderboard(ctx context.Context, limit int) ([]dtos.LeaderboardEntryDTO, error) {
	return []dtos.LeaderboardEntryDTO{}, nil
}
func (m *mockGameRepository) FindGuessesByUser(ctx context.Context, userID uuid.UUID) ([]*entities.GameGuess, error) {
	guesses := []*entities.GameGuess{}
	for _, guess := range m.guesses {
		if guess.UserID == userID {
			guesses = append(guesses, guess)
		}
	}
	return guesses, nil
}
func (m *mockGameRepository) GetUserRank(ctx context.Context, userID uuid.UUID) (int, int, int, error) {
	points, count := 0, 0
	for _, guess := range m.guesses {
		if guess.UserID == userID {
			points += guess.Points
			count++
		}
	}
	if count == 0 {
		return 0, 0, 0, nil
	}
	return 1, points, count, nil
}

func TestGame_RoundHidesPriceAndGuessScoresWholeETB(t *testing.T) {
	ctx := context.Background()
	propertyID := uuid.New()
	roundID := uuid.New()
	end := time.Now().UTC().Truncate(24 * time.Hour)
	property := &entities.Property{
		ID: propertyID, BrokerID: uuid.New(), Title: "Game House",
		PropertyType: enums.PropertyTypeHouse,
		PriceEtb:     valueobjects.MoneyFromWholeETB(10000000),
		Currency:     "ETB", Neighborhood: "Bole", City: "Addis Ababa",
		Status: enums.PropertyStatusAvailable, CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	gameRepo := &mockGameRepository{
		round:    &entities.GameRound{ID: roundID, PropertyID: propertyID, StartDate: end, EndDate: &end, IsActive: true},
		property: property,
	}
	propertyRepo := NewMockPropertyRepository()
	require.NoError(t, propertyRepo.Save(ctx, property))
	service := NewGameService(gameRepo, propertyRepo, NewMockPropertyMediaRepository(), NewMockAuditLogRepository())

	round, err := service.GetCurrentRound(ctx)
	require.NoError(t, err)
	assert.Equal(t, roundID.String(), round.RoundID)
	// The answer must never leak in the round response.
	assert.Equal(t, int64(0), round.Property.PriceEtb)

	userID := uuid.New()
	guess, err := service.SubmitGuess(ctx, userID, dtos.GuessRequest{
		RoundID: roundID.String(), PropertyID: propertyID.String(), GuessedEtb: 9000000,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(10000000), guess.ActualEtb)
	assert.Equal(t, 900, guess.Points) // 10% off

	// One guess per round.
	_, err = service.SubmitGuess(ctx, userID, dtos.GuessRequest{
		RoundID: roundID.String(), PropertyID: propertyID.String(), GuessedEtb: 10000000,
	})
	require.Error(t, err)

	// Property must match the round.
	_, err = service.SubmitGuess(ctx, uuid.New(), dtos.GuessRequest{
		RoundID: roundID.String(), PropertyID: uuid.New().String(), GuessedEtb: 10000000,
	})
	require.Error(t, err)

	history, err := service.GetUserGameHistory(ctx, userID)
	require.NoError(t, err)
	require.Len(t, history, 1)
	assert.Equal(t, int64(9000000), history[0].GuessedEtb)

	rank, points, guesses, err := service.GetUserRank(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, 1, rank)
	assert.Equal(t, 900, points)
	assert.Equal(t, 1, guesses)
}
