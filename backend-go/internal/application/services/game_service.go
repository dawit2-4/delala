package services

import (
	"context"
	"time"

	"github.com/google/uuid"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/application/ports"
	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/errors"
	"delala-backend/internal/domain/valueobjects"
)

type GameService struct {
	gameRepo          ports.GameRepository
	propertyRepo      ports.PropertyRepository
	propertyMediaRepo ports.PropertyMediaRepository
	auditLogRepo      ports.AuditLogRepository
}

func NewGameService(
	gameRepo ports.GameRepository,
	propertyRepo ports.PropertyRepository,
	propertyMediaRepo ports.PropertyMediaRepository,
	auditLogRepo ports.AuditLogRepository,
) *GameService {
	return &GameService{
		gameRepo:          gameRepo,
		propertyRepo:      propertyRepo,
		propertyMediaRepo: propertyMediaRepo,
		auditLogRepo:      auditLogRepo,
	}
}

func (s *GameService) GetCurrentRound(ctx context.Context) (*dtos.GameRoundDTO, error) {
	round, property, err := s.gameRepo.GetOrCreateCurrentRound(ctx)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to get current game round", err)
	}
	if round == nil || property == nil {
		return nil, errors.NewNotFoundError("no active game round")
	}
	media, err := s.propertyMediaRepo.FindByPropertyID(ctx, property.ID)
	if err != nil {
		media = []*entities.PropertyMedia{}
	}
	features, err := s.propertyRepo.FindFeatures(ctx, property.ID)
	if err != nil {
		features = []string{}
	}
	return &dtos.GameRoundDTO{
		RoundID:  round.ID.String(),
		Property: propertyToDTO(property, media, features, true),
	}, nil
}

func (s *GameService) SubmitGuess(ctx context.Context, userID uuid.UUID, req dtos.GuessRequest) (*dtos.GameGuessDTO, error) {
	roundID, err := uuid.Parse(req.RoundID)
	if err != nil {
		return nil, errors.NewValidationError("invalid round ID")
	}
	propertyID, err := uuid.Parse(req.PropertyID)
	if err != nil {
		return nil, errors.NewValidationError("invalid property ID")
	}
	if req.GuessedEtb <= 0 {
		return nil, errors.NewValidationError("guessedEtb must be positive")
	}

	round, err := s.gameRepo.FindRoundByID(ctx, roundID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find game round", err)
	}
	if round == nil {
		return nil, errors.NewNotFoundError("game round not found")
	}
	if !round.IsActive || (round.EndDate != nil && time.Now().UTC().Truncate(24*time.Hour).After(*round.EndDate)) {
		return nil, errors.NewValidationError("game round has ended")
	}
	if round.PropertyID != propertyID {
		return nil, errors.NewValidationError("property does not match the game round")
	}

	property, err := s.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find property", err)
	}
	if property == nil {
		return nil, errors.NewNotFoundError("property not found")
	}

	existing, err := s.gameRepo.FindGuessByRoundAndUser(ctx, roundID, userID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to check existing guess", err)
	}
	if existing != nil {
		return nil, errors.NewConflictError("you have already guessed for this round")
	}

	actualEtb := property.PriceEtb.ETBWhole()
	points := scoreGuess(req.GuessedEtb, actualEtb)

	guess := &entities.GameGuess{
		ID:         uuid.New(),
		RoundID:    roundID,
		UserID:     userID,
		PropertyID: propertyID,
		GuessedEtb: valueobjects.MoneyFromWholeETB(req.GuessedEtb),
		ActualEtb:  property.PriceEtb,
		Points:     points,
		CreatedAt:  time.Now(),
	}
	if err := s.gameRepo.SaveGuess(ctx, guess); err != nil {
		return nil, errors.NewDatabaseError("failed to save guess", err)
	}
	writeAudit(ctx, s.auditLogRepo, &userID, "SUBMIT_GAME_GUESS", "game_guess", &guess.ID, nil,
		map[string]interface{}{"property_id": propertyID.String(), "points": points}, "", "")

	return &dtos.GameGuessDTO{
		ID:            guess.ID.String(),
		RoundID:       roundID.String(),
		PropertyID:    propertyID.String(),
		PropertyTitle: property.Title,
		GuessedEtb:    req.GuessedEtb,
		ActualEtb:     actualEtb,
		Points:        points,
		CreatedAt:     guess.CreatedAt.UTC().Format(time.RFC3339),
	}, nil
}

// scoreGuess: 1000 points for an exact guess, -10 per 1% off, floor 0.
// Both amounts are whole ETB.
func scoreGuess(guessedEtb, actualEtb int64) int {
	if actualEtb <= 0 {
		return 0
	}
	diff := guessedEtb - actualEtb
	if diff < 0 {
		diff = -diff
	}
	percentOff := float64(diff) / float64(actualEtb) * 100
	points := 1000 - int(percentOff*10)
	if points < 0 {
		return 0
	}
	return points
}

func (s *GameService) GetLeaderboard(ctx context.Context, limit int) ([]dtos.LeaderboardEntryDTO, error) {
	leaderboard, err := s.gameRepo.GetLeaderboard(ctx, limit)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to get leaderboard", err)
	}
	if leaderboard == nil {
		leaderboard = []dtos.LeaderboardEntryDTO{}
	}
	return leaderboard, nil
}

func (s *GameService) GetUserGameHistory(ctx context.Context, userID uuid.UUID) ([]dtos.GameGuessDTO, error) {
	guesses, err := s.gameRepo.FindGuessesByUser(ctx, userID)
	if err != nil {
		return nil, errors.NewDatabaseError("failed to find user guesses", err)
	}
	result := make([]dtos.GameGuessDTO, 0, len(guesses))
	titles := make(map[uuid.UUID]string)
	for _, guess := range guesses {
		title, ok := titles[guess.PropertyID]
		if !ok {
			if property, err := s.propertyRepo.FindByID(ctx, guess.PropertyID); err == nil && property != nil {
				title = property.Title
			}
			titles[guess.PropertyID] = title
		}
		result = append(result, dtos.GameGuessDTO{
			ID:            guess.ID.String(),
			RoundID:       guess.RoundID.String(),
			PropertyID:    guess.PropertyID.String(),
			PropertyTitle: title,
			GuessedEtb:    guess.GuessedEtb.ETBWhole(),
			ActualEtb:     guess.ActualEtb.ETBWhole(),
			Points:        guess.Points,
			CreatedAt:     guess.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	return result, nil
}

func (s *GameService) GetUserRank(ctx context.Context, userID uuid.UUID) (int, int, int, error) {
	rank, points, guesses, err := s.gameRepo.GetUserRank(ctx, userID)
	if err != nil {
		return 0, 0, 0, errors.NewDatabaseError("failed to get user rank", err)
	}
	return rank, points, guesses, nil
}

// propertyToDTO converts a property to its wire shape (whole ETB). When
// hidePrice is true (game rounds) priceEtb is 0 so the answer never leaks.
func propertyToDTO(property *entities.Property, media []*entities.PropertyMedia, features []string, hidePrice bool) dtos.PropertyDTO {
	mediaDTOs := make([]dtos.PropertyMediaDTO, 0, len(media))
	for _, item := range media {
		mediaDTOs = append(mediaDTOs, dtos.PropertyMediaDTO{
			ID:           item.ID.String(),
			Type:         item.MediaType.String(),
			URL:          item.MediaURL,
			ThumbnailURL: item.ThumbnailURL,
			DisplayOrder: item.DisplayOrder,
			CreatedAt:    item.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	if features == nil {
		features = []string{}
	}
	priceEtb := property.PriceEtb.ETBWhole()
	if hidePrice {
		priceEtb = 0
	}
	return dtos.PropertyDTO{
		ID:            property.ID.String(),
		BrokerID:      property.BrokerID.String(),
		Title:         property.Title,
		Description:   property.Description,
		PropertyType:  property.PropertyType.String(),
		PriceEtb:      priceEtb,
		Currency:      property.Currency,
		Location:      property.Location,
		Neighborhood:  property.Neighborhood,
		City:          property.City,
		AreaSqm:       property.AreaSqm,
		Bedrooms:      property.Bedrooms,
		Bathrooms:     property.Bathrooms,
		ParkingSpaces: property.ParkingSpaces,
		Latitude:      property.Latitude,
		Longitude:     property.Longitude,
		Status:        property.Status.String(),
		IsFeatured:    property.IsFeatured,
		Media:         mediaDTOs,
		Features:      features,
		Views:         property.Views,
		ListedAt:      property.CreatedAt.UTC().Format(time.RFC3339),
		CreatedAt:     property.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:     property.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

var _ ports.GameService = (*GameService)(nil)
