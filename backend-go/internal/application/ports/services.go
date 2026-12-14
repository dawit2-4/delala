package ports

import (
	"context"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"delala-backend/internal/application/dtos"
	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/enums"
)

// PasswordHasher interface
type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(password, hash string) bool
}

// JWTService interface
type JWTService interface {
	GenerateAccessToken(userID uuid.UUID, role string) (string, error)
	GenerateRefreshToken(userID uuid.UUID) (string, error)
	ValidateAccessToken(token string) (*TokenClaims, error)
	ValidateRefreshToken(token string) (uuid.UUID, error)
}

type TokenClaims struct {
	UserID uuid.UUID
	Role   string
	jwt.RegisteredClaims `json:",inline"`
}

// CloudinaryService interface
type CloudinaryService interface {
	UploadImage(filePath, publicID string) (string, error)
	UploadVideo(filePath, publicID string) (string, error)
	UploadImageFromBuffer(buffer []byte, publicID string) (string, error)
	UploadVideoFromBuffer(buffer []byte, publicID string) (string, error)
	DeleteResource(publicID, resourceType string) error
	GenerateSignedUploadParams(folder, resourceType string) (string, error)
}

// EmailService interface
type EmailService interface {
	SendVerificationEmail(email, code string) error
	SendPasswordResetEmail(email, resetLink string) error
}

// AuthResult represents the result of authentication operations
type AuthResult struct {
	AccessToken  string
	RefreshToken string
	User         *entities.User
}

// AuthService interface
type AuthService interface {
	RegisterCustomer(ctx context.Context, req dtos.RegisterRequest, ipAddress, userAgent string) (*AuthResult, error)
	Login(ctx context.Context, req dtos.LoginRequest, ipAddress, userAgent string) (*AuthResult, error)
	Logout(ctx context.Context, refreshToken string) error
	GetCurrentUser(ctx context.Context, accessToken string) (*entities.User, error)
	RefreshTokens(ctx context.Context, refreshToken string) (*AuthResult, error)
	ChangePassword(ctx context.Context, userID uuid.UUID, req dtos.ChangePasswordRequest) error
	ForgotPassword(ctx context.Context, req dtos.ForgotPasswordRequest) error
	ResetPassword(ctx context.Context, req dtos.ResetPasswordRequest) error
	VerifyEmail(ctx context.Context, req dtos.VerifyEmailRequest) error
	ResendVerification(ctx context.Context, req dtos.ResendVerificationRequest) error
}

// PropertyWithMedia represents a property with its media and features
type PropertyWithMedia struct {
	Property *entities.Property
	Media    []*entities.PropertyMedia
	Features []string
}

// PaginatedResult represents a paginated result
type PaginatedResult struct {
	Items    []*PropertyWithMedia
	Total    int64
	Page     int
	PageSize int
}

// PropertyService interface
type PropertyService interface {
	List(ctx context.Context, filters dtos.PropertyFilters, page, pageSize int) (*PaginatedResult, error)
	GetByID(ctx context.Context, id uuid.UUID) (*PropertyWithMedia, error)
	Create(ctx context.Context, brokerID uuid.UUID, req dtos.CreatePropertyRequest) (*PropertyWithMedia, error)
	Update(ctx context.Context, id, brokerID uuid.UUID, req dtos.UpdatePropertyRequest) (*PropertyWithMedia, error)
	DeleteByID(ctx context.Context, id, brokerID uuid.UUID) error
	GetFeatured(ctx context.Context, limit int) ([]*PropertyWithMedia, error)
	GetByBrokerID(ctx context.Context, brokerID uuid.UUID, filters dtos.PropertyFilters, page, pageSize int) ([]*PropertyWithMedia, error)
	CountByBrokerID(ctx context.Context, brokerID uuid.UUID, filters dtos.PropertyFilters) (int64, error)
	GetSimilar(ctx context.Context, propertyID, brokerID uuid.UUID, limit int) ([]*PropertyWithMedia, error)
	IncrementViews(ctx context.Context, propertyID uuid.UUID) error
	UploadMedia(ctx context.Context, propertyID uuid.UUID, req dtos.UploadMediaRequest) (*entities.PropertyMedia, error)
	DeleteMedia(ctx context.Context, propertyID, mediaID uuid.UUID) error
	SetPrimaryMedia(ctx context.Context, propertyID, mediaID uuid.UUID) error
}

// FavoriteService interface
type FavoriteService interface {
	Add(ctx context.Context, userID, propertyID uuid.UUID) error
	Remove(ctx context.Context, userID, propertyID uuid.UUID) error
	ListByUser(ctx context.Context, userID uuid.UUID) ([]*entities.Favorite, error)
	IsFavorite(ctx context.Context, userID, propertyID uuid.UUID) (bool, error)
}

// InquiryService interface
type InquiryService interface {
	Submit(ctx context.Context, userID uuid.UUID, req dtos.CreateInquiryRequest) (*entities.Inquiry, error)
	GetByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entities.Inquiry, error)
	GetByBroker(ctx context.Context, brokerID uuid.UUID, limit, offset int) ([]*entities.Inquiry, error)
	GetAll(ctx context.Context, limit, offset int) ([]*entities.Inquiry, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entities.Inquiry, error)
	UpdateStatus(ctx context.Context, id, brokerID uuid.UUID, status enums.InquiryStatus) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// ContactService interface
type ContactService interface {
	GetBrokerContact(ctx context.Context, delalaID, userID uuid.UUID) (*entities.DelalaContact, error)
	RecordContactEvent(ctx context.Context, userID uuid.UUID, propertyID *uuid.UUID, contactType enums.ContactType) error
	GetBrokerContactEvents(ctx context.Context, brokerID uuid.UUID) ([]*entities.ContactEvent, error)
	GetContactAnalytics(ctx context.Context, brokerID uuid.UUID) (map[string]int64, error)
	AddDelalaContact(ctx context.Context, contact *entities.DelalaContact) error
	UpdateDelalaContact(ctx context.Context, contactID uuid.UUID, contact *entities.DelalaContact) error
	DeleteDelalaContact(ctx context.Context, contactID uuid.UUID) error
	SetPrimaryContact(ctx context.Context, contactID uuid.UUID) error
}

// AnalyticsService interface
type AnalyticsService interface {
	GetOverviewAnalytics(ctx context.Context) (*dtos.OverviewAnalyticsDTO, error)
	GetDelalaAnalytics(ctx context.Context, delalaID uuid.UUID) (*dtos.DelalaAnalyticsDTO, error)
	GetPropertyAnalytics(ctx context.Context, delalaID uuid.UUID) ([]*dtos.PropertyAnalyticsDTO, error)
	GetTopProperties(ctx context.Context, limit int) ([]dtos.TripleStringInt64, error)
}

// MarketInsightService interface
type MarketInsightService interface {
	GetAll(ctx context.Context) ([]*entities.MarketObservation, error)
	GetNeighborhoodStats(ctx context.Context) ([]dtos.NeighborhoodStatDTO, error)
	Create(ctx context.Context, req dtos.CreateMarketObservationRequest) (*entities.MarketObservation, error)
	Update(ctx context.Context, id uuid.UUID, req dtos.CreateMarketObservationRequest) error
	DeleteByID(ctx context.Context, id uuid.UUID) error
	GetPriceTrends(ctx context.Context, neighborhood string, propertyType *enums.PropertyType) ([]dtos.MarketObservationDTO, error)
}

// GameService interface
type GameService interface {
	GetCurrentRound(ctx context.Context) (*dtos.GameRoundDTO, error)
	SubmitGuess(ctx context.Context, userID uuid.UUID, req dtos.GuessRequest) (*dtos.GameGuessDTO, error)
	GetLeaderboard(ctx context.Context, limit int) ([]dtos.LeaderboardEntryDTO, error)
	GetUserGameHistory(ctx context.Context, userID uuid.UUID) ([]dtos.GameGuessDTO, error)
	GetUserRank(ctx context.Context, userID uuid.UUID) (int, error)
}

// AdminService interface
type AdminService interface {
	CreateDelala(ctx context.Context, fullName, phoneNumber string, email *string, password string) (*entities.User, error)
	ListDelalas(ctx context.Context) ([]*entities.User, error)
	ActivateDelala(ctx context.Context, id uuid.UUID) error
	DeactivateDelala(ctx context.Context, id uuid.UUID) error
	ListCustomers(ctx context.Context) ([]*entities.User, error)
	GetPlatformAnalytics(ctx context.Context) (*dtos.OverviewAnalyticsDTO, error)
	GetAllUsers(ctx context.Context) ([]*entities.User, error)
	UpdateUserRole(ctx context.Context, id uuid.UUID, role enums.UserRole) error
	GetAllProperties(ctx context.Context) ([]*entities.Property, error)
	FeatureProperty(ctx context.Context, id uuid.UUID) error
	DeleteProperty(ctx context.Context, id uuid.UUID) error
	GetAllTransactions(ctx context.Context) ([]*entities.Transaction, error)
	UpdateTransactionStatus(ctx context.Context, id uuid.UUID, status enums.PaymentStatus) error
	GetPlatformStats(ctx context.Context) (*dtos.OverviewAnalyticsDTO, error)
	GetAuditLogs(ctx context.Context, limit, offset int) ([]*entities.AuditLog, error)
}