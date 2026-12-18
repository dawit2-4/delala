package entities

import (
	"time"

	"delala-backend/internal/domain/enums"
	"delala-backend/internal/domain/valueobjects"
	"github.com/google/uuid"
)

// User represents a user in the system
type User struct {
	ID          uuid.UUID
	FullName    string
	PhoneNumber valueobjects.PhoneNumber
	Email       *valueobjects.Email
	// PasswordHash is empty for Google-only accounts (no password set).
	PasswordHash string
	// GoogleSubject is Google's stable "sub" claim, nil when not linked.
	// PhoneNumber is the zero value ("") for Google-only accounts.
	GoogleSubject *string
	Role          enums.UserRole
	IsActive      bool
	EmailVerified bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// Property represents a property listing
type Property struct {
	ID            uuid.UUID
	BrokerID      uuid.UUID
	Title         string
	Description   string
	PropertyType  enums.PropertyType
	PriceEtb      valueobjects.Money
	Currency      string
	Location      string
	Neighborhood  string
	City          string
	AreaSqm       int
	Bedrooms      int
	Bathrooms     int
	ParkingSpaces int
	Latitude      *float64
	Longitude     *float64
	Status        enums.PropertyStatus
	IsFeatured    bool
	Views         int64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// PropertyMedia represents media associated with a property
type PropertyMedia struct {
	ID           uuid.UUID
	PropertyID   uuid.UUID
	MediaType    enums.MediaType
	MediaURL     string
	ThumbnailURL *string
	DisplayOrder int
	CreatedAt    time.Time
}

// Favorite represents a user's favorite property
type Favorite struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	PropertyID uuid.UUID
	CreatedAt  time.Time
}

// Inquiry represents a user's inquiry about a property
type Inquiry struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	PropertyID uuid.UUID
	Message    string
	Status     enums.InquiryStatus
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// PropertyView represents a view of a property
type PropertyView struct {
	ID                uuid.UUID
	PropertyID        uuid.UUID
	UserID            *uuid.UUID
	SessionIdentifier *string
	CreatedAt         time.Time
}

// ContactEvent represents a contact event (phone reveal, WhatsApp click, etc.)
type ContactEvent struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	PropertyID  *uuid.UUID
	ContactType enums.ContactType
	CreatedAt   time.Time
}

// MarketObservation represents a market observation for analytics
type MarketObservation struct {
	ID                uuid.UUID
	Neighborhood      string
	PropertyType      *enums.PropertyType
	PriceEtb          *valueobjects.Money
	AreaSqm           *int
	ObservationDate   time.Time
	SourceDescription string
	CreatedAt         time.Time
}

// Transaction represents a property transaction
type Transaction struct {
	ID                        uuid.UUID
	PropertyID                uuid.UUID
	BuyerID                   *uuid.UUID
	SellerName                string
	FinalSalePriceEtb         valueobjects.Money
	BuyerCommissionRate       float64
	SellerCommissionRate      float64
	BuyerCommissionAmountEtb  valueobjects.Money
	SellerCommissionAmountEtb valueobjects.Money
	TransactionDate           time.Time
	PaymentStatus             enums.PaymentStatus
	CreatedAt                 time.Time
}

// AuditLog represents an audit log entry
type AuditLog struct {
	ID         uuid.UUID
	UserID     *uuid.UUID
	Action     string
	EntityType string
	EntityID   *uuid.UUID
	OldValues  string
	NewValues  string
	IPAddress  string
	UserAgent  string
	CreatedAt  time.Time
}

// DelalaContact represents the platform's contact information
type DelalaContact struct {
	ID        uuid.UUID
	UserID    *uuid.UUID
	FullName  string
	Phone     string
	WhatsApp  string
	IsPrimary bool
	CreatedAt time.Time
}

// GameRound represents a game round
type GameRound struct {
	ID         uuid.UUID
	PropertyID uuid.UUID
	StartDate  time.Time
	EndDate    *time.Time
	IsActive   bool
}

// GameGuess represents a user's guess in a game
type GameGuess struct {
	ID         uuid.UUID
	RoundID    uuid.UUID
	UserID     uuid.UUID
	PropertyID uuid.UUID
	GuessedEtb valueobjects.Money
	ActualEtb  valueobjects.Money
	Points     int
	CreatedAt  time.Time
}

// PropertyFeature represents a property feature
type PropertyFeature struct {
	ID         uuid.UUID
	PropertyID uuid.UUID
	Feature    string
}

// AuthCode is a single-use hashed verification/reset code.
type AuthCode struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Purpose   string // "email_verification" | "password_reset"
	CodeHash  string
	ExpiresAt time.Time
	UsedAt    *time.Time
	Attempts  int
	CreatedAt time.Time
}

// RefreshToken is a server-side record of an issued refresh token (hash only),
// enabling rotation and revocation.
type RefreshToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}
