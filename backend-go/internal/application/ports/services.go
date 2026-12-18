package ports

import (
	"context"
	"time"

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

// JWTService interface. Access and refresh tokens carry a "typ" claim and are
// not interchangeable.
type JWTService interface {
	GenerateAccessToken(userID uuid.UUID, role string) (string, error)
	GenerateRefreshToken(userID uuid.UUID) (token string, tokenID string, expiresAt time.Time, err error)
	ValidateAccessToken(token string) (*TokenClaims, error)
	// ValidateRefreshToken returns the user ID, token ID (jti) and expiry.
	ValidateRefreshToken(token string) (userID uuid.UUID, tokenID string, expiresAt time.Time, err error)
}

type TokenClaims struct {
	UserID uuid.UUID `json:"userId"`
	Role   string    `json:"role"`
	Type   string    `json:"typ"`
	jwt.RegisteredClaims
}

// MediaStorage stores uploaded media files (Cloudinary when configured,
// otherwise local disk) and returns a URL the frontend can render.
type MediaStorage interface {
	// Upload stores data and returns its public URL. ext is like ".jpg".
	Upload(ctx context.Context, data []byte, ext, contentType string) (string, error)
	// Delete removes a previously uploaded file by URL. Best-effort: unknown
	// or external URLs are ignored.
	Delete(ctx context.Context, mediaURL string) error
	// IsManagedURL reports whether the URL belongs to this storage backend.
	IsManagedURL(mediaURL string) bool
}

// CloudinaryService is kept as an alias for the media storage port.
type CloudinaryService = MediaStorage

// EmailService interface. Implementations must return an error when email is
// not configured in production instead of silently pretending to send.
type EmailService interface {
	SendVerificationEmail(email, code string) error
	SendPasswordResetEmail(email, code string) error
	SendEmail(to, subject, body string) error
}

// AuthResult represents the result of authentication operations
type AuthResult struct {
	AccessToken  string
	RefreshToken string
	User         *entities.User
}

// GoogleIdentity is the verified identity from a Google ID token.
// EmailVerified must be true before any account linking/creation.
type GoogleIdentity struct {
	Subject       string
	Email         string
	EmailVerified bool
	FullName      string
}

// GoogleOAuthClient abstracts Google's OAuth endpoints so tests can mock
// the token exchange and JWKS verification.
type GoogleOAuthClient interface {
	Configured() bool
	// AuthURL builds the Google consent URL (state + PKCE challenge).
	AuthURL(state, codeChallenge string) string
	// ExchangeAndVerify swaps the authorization code for tokens and
	// verifies the ID token signature/claims, returning the identity.
	ExchangeAndVerify(ctx context.Context, code, codeVerifier string) (*GoogleIdentity, error)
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
	// LoginWithGoogle finds/links/creates the account for a verified
	// Google identity and issues Delala tokens.
	LoginWithGoogle(ctx context.Context, identity *GoogleIdentity, ipAddress, userAgent string) (*AuthResult, error)
	// CreateGoogleExchangeCode mints a short-lived single-use code the
	// frontend swaps for tokens (keeps tokens out of redirect URLs).
	CreateGoogleExchangeCode(ctx context.Context, userID uuid.UUID) (string, error)
	ExchangeGoogleCode(ctx context.Context, code string) (*AuthResult, error)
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

// PropertyService interface. viewerID/viewerRole identify the (optional)
// caller for draft visibility; brokerID is the authenticated owner for writes.
type PropertyService interface {
	List(ctx context.Context, filters dtos.PropertyFilters, page, pageSize int) (*PaginatedResult, error)
	GetByID(ctx context.Context, id uuid.UUID, viewerID *uuid.UUID, viewerRole string) (*PropertyWithMedia, error)
	Create(ctx context.Context, brokerID uuid.UUID, req dtos.CreatePropertyRequest) (*PropertyWithMedia, error)
	Update(ctx context.Context, id, brokerID uuid.UUID, req dtos.UpdatePropertyRequest) (*PropertyWithMedia, error)
	UpdateStatus(ctx context.Context, id, brokerID uuid.UUID, status enums.PropertyStatus) (*PropertyWithMedia, error)
	DeleteByID(ctx context.Context, id, brokerID uuid.UUID) error
	GetFeatured(ctx context.Context, limit int) ([]*PropertyWithMedia, error)
	GetByBrokerID(ctx context.Context, brokerID uuid.UUID, filters dtos.PropertyFilters, page, pageSize int) ([]*PropertyWithMedia, error)
	CountByBrokerID(ctx context.Context, brokerID uuid.UUID, filters dtos.PropertyFilters) (int64, error)
	GetSimilar(ctx context.Context, propertyID uuid.UUID, limit int) ([]*PropertyWithMedia, error)
	IncrementViews(ctx context.Context, propertyID uuid.UUID, viewerID *uuid.UUID, sessionID *string) error
	UploadMedia(ctx context.Context, brokerID, propertyID uuid.UUID, req dtos.UploadMediaRequest) (*entities.PropertyMedia, error)
	UploadMediaFile(ctx context.Context, brokerID, propertyID uuid.UUID, filename, contentType string, data []byte, displayOrder *int) (*entities.PropertyMedia, error)
	DeleteMedia(ctx context.Context, brokerID, propertyID, mediaID uuid.UUID) error
	SetPrimaryMedia(ctx context.Context, brokerID, propertyID, mediaID uuid.UUID) error
}

// FavoriteService interface
type FavoriteService interface {
	Add(ctx context.Context, userID, propertyID uuid.UUID) error
	Remove(ctx context.Context, userID, propertyID uuid.UUID) error
	ListProperties(ctx context.Context, userID uuid.UUID, page, pageSize int) (*PaginatedResult, error)
	IsFavorite(ctx context.Context, userID, propertyID uuid.UUID) (bool, error)
}

// InquiryService interface. List methods return fully populated DTOs.
type InquiryService interface {
	Submit(ctx context.Context, userID uuid.UUID, req dtos.CreateInquiryRequest) (*dtos.InquiryDTO, error)
	GetByUser(ctx context.Context, userID uuid.UUID, page, pageSize int) (*dtos.PaginatedInquiriesDTO, error)
	GetByBroker(ctx context.Context, brokerID uuid.UUID, page, pageSize int) (*dtos.PaginatedInquiriesDTO, error)
	GetByProperty(ctx context.Context, brokerID uuid.UUID, brokerRole string, propertyID uuid.UUID, page, pageSize int) (*dtos.PaginatedInquiriesDTO, error)
	UpdateStatus(ctx context.Context, id, brokerID uuid.UUID, brokerRole string, status enums.InquiryStatus) error
}

// ContactService interface
type ContactService interface {
	GetBrokerContact(ctx context.Context, delalaID, userID uuid.UUID) (*entities.DelalaContact, error)
	RecordContactEvent(ctx context.Context, userID uuid.UUID, propertyID *uuid.UUID, contactType enums.ContactType) error
	GetBrokerContactEvents(ctx context.Context, brokerID uuid.UUID) ([]*entities.ContactEvent, error)
	GetContactAnalytics(ctx context.Context, brokerID uuid.UUID) (map[string]int64, error)
}

// AnalyticsService interface
type AnalyticsService interface {
	GetOverviewAnalytics(ctx context.Context) (*dtos.OverviewAnalyticsDTO, error)
	GetDelalaAnalytics(ctx context.Context, delalaID uuid.UUID) (*dtos.DelalaAnalyticsDTO, error)
	GetPropertyAnalytics(ctx context.Context, delalaID uuid.UUID) ([]*dtos.PropertyAnalyticsDTO, error)
	GetTopProperties(ctx context.Context, limit int) ([]dtos.TripleStringInt64, error)
}

// MarketInsightService interface. actorID is the acting admin (audit).
type MarketInsightService interface {
	GetAll(ctx context.Context) ([]*entities.MarketObservation, error)
	GetNeighborhoodStats(ctx context.Context) ([]dtos.NeighborhoodStatDTO, error)
	Create(ctx context.Context, actorID uuid.UUID, req dtos.CreateMarketObservationRequest) (*entities.MarketObservation, error)
	Update(ctx context.Context, actorID, id uuid.UUID, req dtos.CreateMarketObservationRequest) error
	DeleteByID(ctx context.Context, actorID, id uuid.UUID) error
	GetPriceTrends(ctx context.Context, neighborhood string, propertyType *enums.PropertyType) ([]dtos.MarketObservationDTO, error)
}

// GameService interface
type GameService interface {
	GetCurrentRound(ctx context.Context) (*dtos.GameRoundDTO, error)
	SubmitGuess(ctx context.Context, userID uuid.UUID, req dtos.GuessRequest) (*dtos.GameGuessDTO, error)
	GetLeaderboard(ctx context.Context, limit int) ([]dtos.LeaderboardEntryDTO, error)
	GetUserGameHistory(ctx context.Context, userID uuid.UUID) ([]dtos.GameGuessDTO, error)
	// GetUserRank returns rank (0 = unranked), total points and guess count.
	GetUserRank(ctx context.Context, userID uuid.UUID) (rank, points, guesses int, err error)
}

// AdminService interface. actorID is the acting admin (audit + self-guards).
type AdminService interface {
	CreateDelala(ctx context.Context, actorID uuid.UUID, fullName, phoneNumber string, email *string, password string) (*entities.User, error)
	ListDelalas(ctx context.Context) ([]*entities.User, error)
	ActivateDelala(ctx context.Context, actorID, id uuid.UUID) error
	DeactivateDelala(ctx context.Context, actorID, id uuid.UUID) error
	ListCustomers(ctx context.Context) ([]*entities.User, error)
	GetPlatformAnalytics(ctx context.Context) (*dtos.OverviewAnalyticsDTO, error)
	GetAllUsers(ctx context.Context, page, pageSize int) ([]*entities.User, int64, error)
	UpdateUserRole(ctx context.Context, actorID, id uuid.UUID, role enums.UserRole) error
	GetAllProperties(ctx context.Context) ([]*PropertyWithMedia, error)
	FeatureProperty(ctx context.Context, actorID, id uuid.UUID, featured bool) error
	DeleteProperty(ctx context.Context, actorID, id uuid.UUID) error
	GetAllTransactions(ctx context.Context) ([]*entities.Transaction, error)
	UpdateTransactionStatus(ctx context.Context, actorID, id uuid.UUID, status enums.PaymentStatus) error
	GetPlatformStats(ctx context.Context) (*dtos.OverviewAnalyticsDTO, error)
	GetAuditLogs(ctx context.Context, limit, offset int) ([]*entities.AuditLog, error)
}
