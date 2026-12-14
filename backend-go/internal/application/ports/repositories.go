package ports

import (
	"context"

	"github.com/google/uuid"
	"delala-backend/internal/application/dtos"
	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/enums"
	"delala-backend/internal/domain/valueobjects"
)

// UserRepository interface
type UserRepository interface {
	FindByID(ctx context.Context, id uuid.UUID) (*entities.User, error)
	FindByPhoneNumber(ctx context.Context, phone valueobjects.PhoneNumber) (*entities.User, error)
	FindByEmail(ctx context.Context, email valueobjects.Email) (*entities.User, error)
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

// PropertyRepository interface
type PropertyRepository interface {
	FindByID(ctx context.Context, id uuid.UUID) (*entities.Property, error)
	FindAll(ctx context.Context, filters dtos.PropertyFilters, limit, offset int) ([]*entities.Property, error)
	Count(ctx context.Context, filters dtos.PropertyFilters) (int64, error)
	FindByBrokerID(ctx context.Context, brokerID uuid.UUID, filters dtos.PropertyFilters, limit, offset int) ([]*entities.Property, error)
	CountByBrokerID(ctx context.Context, brokerID uuid.UUID, filters dtos.PropertyFilters) (int64, error)
	FindFeatured(ctx context.Context, limit int) ([]*entities.Property, error)
	Save(ctx context.Context, property *entities.Property) error
	Update(ctx context.Context, property *entities.Property) error
	DeleteByID(ctx context.Context, id uuid.UUID) error
	IncrementViews(ctx context.Context, id uuid.UUID) error
	FindSimilar(ctx context.Context, propertyID, brokerID uuid.UUID, limit int) ([]*entities.Property, error)
	GetPopularityByLocation(ctx context.Context) ([]dtos.PairStringInt64, error)
}

// PropertyMediaRepository interface
type PropertyMediaRepository interface {
	FindByPropertyID(ctx context.Context, propertyID uuid.UUID) ([]*entities.PropertyMedia, error)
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

// InquiryRepository interface
type InquiryRepository interface {
	FindByID(ctx context.Context, id uuid.UUID) (*entities.Inquiry, error)
	FindByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entities.Inquiry, error)
	CountByUserID(ctx context.Context, userID uuid.UUID) (int64, error)
	FindByPropertyID(ctx context.Context, propertyID uuid.UUID, limit, offset int) ([]*entities.Inquiry, error)
	CountByPropertyID(ctx context.Context, propertyID uuid.UUID) (int64, error)
	FindByBrokerID(ctx context.Context, brokerID uuid.UUID, limit, offset int) ([]*entities.Inquiry, error)
	CountByBrokerID(ctx context.Context, brokerID uuid.UUID) (int64, error)
	FindAll(ctx context.Context, limit, offset int) ([]*entities.Inquiry, error)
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
	EventsByDay(ctx context.Context, contactType enums.ContactType, days int) ([]dtos.PairStringInt64, error)
}

// MarketObservationRepository interface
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
	FindByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entities.AuditLog, error)
	FindByEntity(ctx context.Context, entityType string, entityID uuid.UUID, limit, offset int) ([]*entities.AuditLog, error)
	GetRegistrationsByDay(ctx context.Context, days int) ([]dtos.PairStringInt64, error)
}

// GameRepository interface
type GameRepository interface {
	GetCurrentRoundProperty(ctx context.Context) (*entities.Property, error)
	FindGuessByRoundAndUser(ctx context.Context, roundID, userID uuid.UUID) (*entities.GameGuess, error)
	SaveGuess(ctx context.Context, guess *entities.GameGuess) error
	GetLeaderboard(ctx context.Context, limit int) ([]dtos.LeaderboardEntryDTO, error)
	FindGuessesByUser(ctx context.Context, userID uuid.UUID) ([]*entities.GameGuess, error)
}

// DelalaContactRepository interface
type DelalaContactRepository interface {
	GetPrimary(ctx context.Context) (*entities.DelalaContact, error)
	FindAll(ctx context.Context) ([]*entities.DelalaContact, error)
	Save(ctx context.Context, contact *entities.DelalaContact) error
	Update(ctx context.Context, contact *entities.DelalaContact) error
	DeleteByID(ctx context.Context, id uuid.UUID) error
	SetPrimary(ctx context.Context, id uuid.UUID) error
}

// RepositoryFactory interface
type RepositoryFactory interface {
	UserRepository() UserRepository
	PropertyRepository() PropertyRepository
	PropertyMediaRepository() PropertyMediaRepository
	FavoriteRepository() FavoriteRepository
	InquiryRepository() InquiryRepository
	PropertyViewRepository() PropertyViewRepository
	ContactEventRepository() ContactEventRepository
	MarketObservationRepository() MarketObservationRepository
	TransactionRepository() TransactionRepository
	AuditLogRepository() AuditLogRepository
	GameRepository() GameRepository
	DelalaContactRepository() DelalaContactRepository
}