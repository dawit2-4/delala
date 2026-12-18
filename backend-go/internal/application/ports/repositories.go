package ports

import (
	"context"

	"github.com/google/uuid"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/enums"
	"delala-backend/internal/domain/valueobjects"
)

// Repository conventions: Find* single-row methods return (nil, nil) when the
// row does not exist; list methods return non-nil empty slices.

// UserRepository interface
type UserRepository interface {
	FindByID(ctx context.Context, id uuid.UUID) (*entities.User, error)
	FindByPhoneNumber(ctx context.Context, phone valueobjects.PhoneNumber) (*entities.User, error)
	FindByEmail(ctx context.Context, email valueobjects.Email) (*entities.User, error)
	FindByGoogleSubject(ctx context.Context, subject string) (*entities.User, error)
	FindByRole(ctx context.Context, role enums.UserRole) ([]*entities.User, error)
	FindAll(ctx context.Context, limit, offset int) ([]*entities.User, error)
	CountByRole(ctx context.Context, role enums.UserRole) (int64, error)
	CountAll(ctx context.Context) (int64, error)
	Save(ctx context.Context, user *entities.User) error
	Update(ctx context.Context, user *entities.User) error
	DeleteByID(ctx context.Context, id uuid.UUID) error
	ExistsByPhoneNumber(ctx context.Context, phone valueobjects.PhoneNumber) (bool, error)
	ExistsByEmail(ctx context.Context, email valueobjects.Email) (bool, error)
	GetRecent(ctx context.Context, limit int) ([]dtos.TripleString, error)
}

// AuthCodeRepository stores hashed single-use verification/reset codes.
type AuthCodeRepository interface {
	// Create invalidates any previous unused codes for the same user+purpose.
	Create(ctx context.Context, code *entities.AuthCode) error
	// FindLatestUnused returns the newest unused code for user+purpose, or nil.
	FindLatestUnused(ctx context.Context, userID uuid.UUID, purpose string) (*entities.AuthCode, error)
	MarkUsed(ctx context.Context, id uuid.UUID) error
	// FindUnusedByHash resolves a presented code (e.g. Google exchange)
	// without knowing the user first. Returns (nil, nil) when absent.
	FindUnusedByHash(ctx context.Context, purpose, codeHash string) (*entities.AuthCode, error)
	IncrementAttempts(ctx context.Context, id uuid.UUID) error
}

// RefreshTokenRepository stores hashed refresh tokens for rotation/revocation.
type RefreshTokenRepository interface {
	Save(ctx context.Context, token *entities.RefreshToken) error
	FindByHash(ctx context.Context, tokenHash string) (*entities.RefreshToken, error)
	Revoke(ctx context.Context, id uuid.UUID) error
	RevokeAllForUser(ctx context.Context, userID uuid.UUID) error
}

// PropertyRepository interface.
//
// Filter status semantics: filters.Status == nil means AVAILABLE only (the
// public default); "ALL" means no status restriction and must only be used
// by owner/admin/internal callers — public handlers sanitize it away.
// Price filters are whole ETB; implementations convert to cents for SQL.
type PropertyRepository interface {
	FindByID(ctx context.Context, id uuid.UUID) (*entities.Property, error)
	FindByIDs(ctx context.Context, ids []uuid.UUID) ([]*entities.Property, error)
	FindAll(ctx context.Context, filters dtos.PropertyFilters, limit, offset int) ([]*entities.Property, error)
	Count(ctx context.Context, filters dtos.PropertyFilters) (int64, error)
	FindByBrokerID(ctx context.Context, brokerID uuid.UUID, filters dtos.PropertyFilters, limit, offset int) ([]*entities.Property, error)
	CountByBrokerID(ctx context.Context, brokerID uuid.UUID, filters dtos.PropertyFilters) (int64, error)
	FindFeatured(ctx context.Context, limit int) ([]*entities.Property, error)
	Save(ctx context.Context, property *entities.Property) error
	Update(ctx context.Context, property *entities.Property) error
	DeleteByID(ctx context.Context, id uuid.UUID) error
	FindSimilar(ctx context.Context, property *entities.Property, limit int) ([]*entities.Property, error)
	GetPopularityByLocation(ctx context.Context) ([]dtos.PairStringInt64, error)
	FindFeatures(ctx context.Context, propertyID uuid.UUID) ([]string, error)
	FindFeaturesForProperties(ctx context.Context, propertyIDs []uuid.UUID) (map[uuid.UUID][]string, error)
	ReplaceFeatures(ctx context.Context, propertyID uuid.UUID, features []string) error
	// HasTransactions reports whether transactions reference the property
	// (deletion must then be refused instead of failing on the FK).
	HasTransactions(ctx context.Context, propertyID uuid.UUID) (bool, error)
}

// PropertyMediaRepository interface
type PropertyMediaRepository interface {
	FindByPropertyID(ctx context.Context, propertyID uuid.UUID) ([]*entities.PropertyMedia, error)
	FindByPropertyIDs(ctx context.Context, propertyIDs []uuid.UUID) (map[uuid.UUID][]*entities.PropertyMedia, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entities.PropertyMedia, error)
	Save(ctx context.Context, media *entities.PropertyMedia) error
	Update(ctx context.Context, media *entities.PropertyMedia) error
	DeleteByID(ctx context.Context, id uuid.UUID) error
	DeleteByPropertyID(ctx context.Context, propertyID uuid.UUID) error
	Reorder(ctx context.Context, propertyID uuid.UUID, mediaIDs []uuid.UUID) error
}

// FavoriteRepository interface
type FavoriteRepository interface {
	FindByUserAndProperty(ctx context.Context, userID, propertyID uuid.UUID) (*entities.Favorite, error)
	FindByUserID(ctx context.Context, userID uuid.UUID) ([]*entities.Favorite, error)
	FindByPropertyID(ctx context.Context, propertyID uuid.UUID) ([]*entities.Favorite, error)
	Save(ctx context.Context, favorite *entities.Favorite) error
	DeleteByUserAndProperty(ctx context.Context, userID, propertyID uuid.UUID) error
	Exists(ctx context.Context, userID, propertyID uuid.UUID) (bool, error)
}

// InquiryRepository interface. FindDetailed* return DTOs joined with the
// property title and customer name/phone.
type InquiryRepository interface {
	FindByID(ctx context.Context, id uuid.UUID) (*entities.Inquiry, error)
	FindDetailedByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]dtos.InquiryDTO, error)
	CountByUserID(ctx context.Context, userID uuid.UUID) (int64, error)
	FindDetailedByPropertyID(ctx context.Context, propertyID uuid.UUID, limit, offset int) ([]dtos.InquiryDTO, error)
	CountByPropertyID(ctx context.Context, propertyID uuid.UUID) (int64, error)
	FindDetailedByBrokerID(ctx context.Context, brokerID uuid.UUID, limit, offset int) ([]dtos.InquiryDTO, error)
	CountByBrokerID(ctx context.Context, brokerID uuid.UUID) (int64, error)
	CountAll(ctx context.Context) (int64, error)
	GetByDay(ctx context.Context, days int) ([]dtos.PairStringInt64, error)
	GetByBrokerByDay(ctx context.Context, brokerID uuid.UUID, days int) ([]dtos.PairStringInt64, error)
	Save(ctx context.Context, inquiry *entities.Inquiry) error
	Update(ctx context.Context, inquiry *entities.Inquiry) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status enums.InquiryStatus) error
}

// PropertyViewRepository interface
type PropertyViewRepository interface {
	Save(ctx context.Context, view *entities.PropertyView) error
	CountByPropertyID(ctx context.Context, propertyID uuid.UUID) (int64, error)
	CountUniqueByPropertyID(ctx context.Context, propertyID uuid.UUID) (int64, error)
	CountAll(ctx context.Context) (int64, error)
	CountByBrokerID(ctx context.Context, brokerID uuid.UUID) (int64, error)
	ViewsByDay(ctx context.Context, days int) ([]dtos.PairStringInt64, error)
	ViewsByDayForBroker(ctx context.Context, brokerID uuid.UUID, days int) ([]dtos.PairStringInt64, error)
	TopProperties(ctx context.Context, limit int) ([]dtos.TripleStringInt64, error)
	TopPropertiesByBroker(ctx context.Context, brokerID uuid.UUID, limit int) ([]dtos.TripleStringInt64, error)
}

// ContactEventRepository interface
type ContactEventRepository interface {
	Save(ctx context.Context, event *entities.ContactEvent) error
	CountByUserID(ctx context.Context, userID uuid.UUID) (int64, error)
	CountByType(ctx context.Context, contactType enums.ContactType, propertyID *uuid.UUID) (int64, error)
	CountAllByType(ctx context.Context, contactType enums.ContactType) (int64, error)
	CountByBrokerID(ctx context.Context, brokerID uuid.UUID, contactType enums.ContactType) (int64, error)
	FindByBrokerID(ctx context.Context, brokerID uuid.UUID, limit, offset int) ([]*entities.ContactEvent, error)
	EventsByDay(ctx context.Context, contactType enums.ContactType, days int) ([]dtos.PairStringInt64, error)
}

// MarketObservationRepository interface. Prices are stored as cents in the
// entity (Money); DTO conversion to whole ETB happens above this layer,
// except ComputeNeighborhoodStats which returns whole-ETB DTO values.
type MarketObservationRepository interface {
	FindByID(ctx context.Context, id uuid.UUID) (*entities.MarketObservation, error)
	FindAll(ctx context.Context, limit, offset int) ([]*entities.MarketObservation, error)
	FindByNeighborhood(ctx context.Context, neighborhood string) ([]*entities.MarketObservation, error)
	Save(ctx context.Context, observation *entities.MarketObservation) error
	Update(ctx context.Context, observation *entities.MarketObservation) error
	DeleteByID(ctx context.Context, id uuid.UUID) error
	ComputeNeighborhoodStats(ctx context.Context) ([]dtos.NeighborhoodStatDTO, error)
}

// TransactionRepository interface
type TransactionRepository interface {
	FindByID(ctx context.Context, id uuid.UUID) (*entities.Transaction, error)
	FindByPropertyID(ctx context.Context, propertyID uuid.UUID) ([]*entities.Transaction, error)
	FindByBrokerID(ctx context.Context, brokerID uuid.UUID) ([]*entities.Transaction, error)
	FindAll(ctx context.Context, limit, offset int) ([]*entities.Transaction, error)
	Save(ctx context.Context, transaction *entities.Transaction) error
	Update(ctx context.Context, transaction *entities.Transaction) error
}

// AuditLogRepository interface
type AuditLogRepository interface {
	Save(ctx context.Context, log *entities.AuditLog) error
	FindAll(ctx context.Context, limit, offset int) ([]*entities.AuditLog, error)
	FindByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entities.AuditLog, error)
	FindByEntity(ctx context.Context, entityType string, entityID uuid.UUID, limit, offset int) ([]*entities.AuditLog, error)
	GetRegistrationsByDay(ctx context.Context, days int) ([]dtos.PairStringInt64, error)
}

// GameRepository interface
type GameRepository interface {
	// GetOrCreateCurrentRound returns today's active round and its property,
	// creating the round (from a random AVAILABLE property) when needed.
	// Returns (nil, nil, nil) when no published property exists.
	GetOrCreateCurrentRound(ctx context.Context) (*entities.GameRound, *entities.Property, error)
	FindRoundByID(ctx context.Context, id uuid.UUID) (*entities.GameRound, error)
	FindGuessByRoundAndUser(ctx context.Context, roundID, userID uuid.UUID) (*entities.GameGuess, error)
	SaveGuess(ctx context.Context, guess *entities.GameGuess) error
	GetLeaderboard(ctx context.Context, limit int) ([]dtos.LeaderboardEntryDTO, error)
	FindGuessesByUser(ctx context.Context, userID uuid.UUID) ([]*entities.GameGuess, error)
	// GetUserRank returns rank (0 = no guesses), total points, guess count.
	GetUserRank(ctx context.Context, userID uuid.UUID) (rank, points, guesses int, err error)
}

// DelalaContactRepository interface
type DelalaContactRepository interface {
	GetPrimary(ctx context.Context) (*entities.DelalaContact, error)
	FindByUserID(ctx context.Context, userID uuid.UUID) (*entities.DelalaContact, error)
	FindAll(ctx context.Context) ([]*entities.DelalaContact, error)
	Save(ctx context.Context, contact *entities.DelalaContact) error
	// UpsertForUser creates or updates the contact row for a broker user.
	UpsertForUser(ctx context.Context, contact *entities.DelalaContact) error
	Update(ctx context.Context, contact *entities.DelalaContact) error
	DeleteByID(ctx context.Context, id uuid.UUID) error
	SetPrimary(ctx context.Context, id uuid.UUID) error
}
