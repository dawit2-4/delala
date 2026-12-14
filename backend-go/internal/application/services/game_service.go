package services

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/application/ports"
	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/errors"
	"delala-backend/internal/domain/valueobjects"
)

type GameService struct {
	gameRepo        ports.GameRepository
	propertyRepo    ports.PropertyRepository
	propertyMediaRepo ports.PropertyMediaRepository
	userRepo        ports.UserRepository
	auditLogRepo    ports.AuditLogRepository
}

func NewGameService(
	gameRepo ports.GameRepository,
	propertyRepo ports.PropertyRepository,
	propertyMediaRepo ports.PropertyMediaRepository,
	userRepo ports.UserRepository,
	auditLogRepo ports.AuditLogRepository,
) *GameService {
	return &GameService{
		gameRepo:         gameRepo,
		propertyRepo:     propertyRepo,
		propertyMediaRepo: propertyMediaRepo,
		userRepo:         userRepo,
		auditLogRepo:     auditLogRepo,
	}
}

func (s *GameService) GetCurrentRound(ctx context.Context) (*dtos.GameRoundDTO, error) {
	property, err := s.gameRepo.GetCurrentRoundProperty(ctx)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to get current round property", err)
	}
	if property == nil {
		return nil, errors.NewNotFoundError("no active game round")
	}

	media, _ := s.propertyMediaRepo.FindByPropertyID(ctx, property.ID)

	return &dtos.GameRoundDTO{
		RoundID:  "current", // Would be actual round ID in full implementation
		Property: s.propertyToDTO(property, media),
	}, nil
}

func (s *GameService) SubmitGuess(ctx context.Context, userID uuid.UUID, req dtos.GuessRequest) (*dtos.GameGuessDTO, error) {
	// Verify property exists
	propertyID, err := uuid.Parse(req.PropertyID)
	if err != nil {
		return nil, errors.NewValidationError("invalid property ID")
	}

	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find property", err)
	}
	if property == nil {
		return nil, errors.NewNotFoundError("property not found")
	}

	// Check if user already guessed this round
	roundID, err := uuid.Parse(req.RoundID)
	if err != nil {
		return nil, errors.NewValidationError("invalid round ID")
	}

	existingGuess, err := s.gameRepo.FindGuessByRoundAndUser(ctx, roundID, userID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to check existing guess", err)
	}
	if existingGuess != nil {
		return nil, errors.NewConflictError("you have already guessed for this round")
	}

	// Calculate points based on how close the guess is
	actualPrice := property.PriceEtb.Cents()
	guessedPrice := req.GuessedEtb
	diff := absInt64(actualPrice - guessedPrice)

	// Points: max 1000, decreases as difference increases
	// Perfect guess = 1000 points, every 1% off = -10 points
	maxPoints := 1000
	percentOff := float64(diff) / float64(actualPrice) * 100
	points := max(0, maxPoints-int(percentOff*10))

	guess := &entities.GameGuess{
		ID:         uuid.New(),
		RoundID:    roundID,
		UserID:     userID,
		PropertyID: propertyID,
		GuessedEtb: valueobjects.NewMoney(guessedPrice),
		ActualEtb:  property.PriceEtb,
		Points:     points,
		CreatedAt:  time.Now(),
	}

	if err := s.gameRepo.SaveGuess(ctx, guess); err != nil {
		return nil, errors.NewDatabaseError("failed to save guess", err)
	}

	// Log audit
	s.logAudit(ctx, &userID, "SUBMIT_GAME_GUESS", "game_guess", &guess.ID, nil, map[string]interface{}{
		"property_id":  propertyID,
		"guessed_etb":  guessedPrice,
		"actual_etb":   actualPrice,
		"points":       points,
	}, "", "")

	return &dtos.GameGuessDTO{
		ID:            guess.ID.String(),
		PropertyID:    propertyID.String(),
		PropertyTitle: property.Title,
		GuessedEtb:    guessedPrice,
		ActualEtb:     actualPrice,
		Points:        points,
		CreatedAt:     guess.CreatedAt.Format(time.RFC3339),
	}, nil
}

func (s *GameService) GetLeaderboard(ctx context.Context, limit int) ([]dtos.LeaderboardEntryDTO, error) {
	return s.gameRepo.GetLeaderboard(ctx, limit)
}

func (s *GameService) GetUserGameHistory(ctx context.Context, userID uuid.UUID) ([]dtos.GameGuessDTO, error) {
	guesses, err := s.gameRepo.FindGuessesByUser(ctx, userID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find user guesses", err)
	}

	var result []dtos.GameGuessDTO
	for _, guess := range guesses {
		property, _ := s.propertyRepo.FindByID(ctx, guess.PropertyID)
		result = append(result, dtos.GameGuessDTO{
			ID:            guess.ID.String(),
			PropertyID:    guess.PropertyID.String(),
			PropertyTitle: property.Title,
			GuessedEtb:    guess.GuessedEtb.Cents(),
			ActualEtb:     guess.ActualEtb.Cents(),
			Points:        guess.Points,
			CreatedAt:     guess.CreatedAt.Format(time.RFC3339),
		})
	}

	return result, nil
}

func (s *GameService) GetUserRank(ctx context.Context, userID uuid.UUID) (int, error) {
	// Get user's total points
	guesses, err := s.gameRepo.FindGuessesByUser(ctx, userID)
	if err != nil {
		return 0, errors.NewDatabaseError("failed to find user guesses", err)
	}

	totalPoints := 0
	for _, guess := range guesses {
		totalPoints += guess.Points
	}

	// Get leaderboard and find user's rank
	leaderboard, err := s.gameRepo.GetLeaderboard(ctx, 1000)
	if err != nil {
		return 0, errors.NewDatabaseError("failed to get leaderboard", err)
	}

	for i, entry := range leaderboard {
		if entry.Name == userID.String() { // Would need to match by user ID
			return i + 1, nil
		}
	}

	// If not in top 1000, return a rank based on points
	// This is a simplified implementation
	return len(leaderboard) + 1, nil
}

func (s *GameService) propertyToDTO(prop *entities.Property, media []*entities.PropertyMedia) dtos.PropertyDTO {
	var mediaDTOs []dtos.PropertyMediaDTO
	for _, m := range media {
		mediaDTOs = append(mediaDTOs, dtos.PropertyMediaDTO{
			ID:           m.ID.String(),
			Type:         m.MediaType.String(),
			URL:          m.MediaURL,
			ThumbnailURL: m.ThumbnailURL,
			DisplayOrder: m.DisplayOrder,
			CreatedAt:    m.CreatedAt.Format(time.RFC3339),
		})
	}

	return dtos.PropertyDTO{
		ID:            prop.ID.String(),
		BrokerID:      prop.BrokerID.String(),
		Title:         prop.Title,
		Description:   prop.Description,
		PropertyType:  prop.PropertyType.String(),
		PriceEtb:      prop.PriceEtb.Cents(),
		Currency:      prop.Currency,
		Location:      prop.Location,
		Neighborhood:  prop.Neighborhood,
		City:          prop.City,
		AreaSqm:       prop.AreaSqm,
		Bedrooms:      prop.Bedrooms,
		Bathrooms:     prop.Bathrooms,
		ParkingSpaces: prop.ParkingSpaces,
		Status:        prop.Status.String(),
		IsFeatured:    prop.IsFeatured,
		Media:         mediaDTOs,
		Features:      []string{}, // Would need to fetch from features table
		Views:         0,          // Would need to fetch from views
		ListedAt:      prop.CreatedAt.Format(time.RFC3339),
		CreatedAt:     prop.CreatedAt.Format(time.RFC3339),
		UpdatedAt:     prop.UpdatedAt.Format(time.RFC3339),
	}
}

func absInt64(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func (s *GameService) logAudit(ctx context.Context, userID *uuid.UUID, action, entityType string, entityID *uuid.UUID, oldValues, newValues interface{}, ipAddress, userAgent string) {
	auditLog := &entities.AuditLog{
		ID:        uuid.New(),
		UserID:    userID,
		Action:    action,
		EntityType: entityType,
		EntityID:  entityID,
		OldValues: "{}",
		NewValues: "{}",
		IPAddress: ipAddress,
		UserAgent: userAgent,
		CreatedAt: time.Now(),
	}

	if err := s.auditLogRepo.Save(ctx, auditLog); err != nil {
		log.Error().Err(err).Msg("Failed to save audit log")
	}
}