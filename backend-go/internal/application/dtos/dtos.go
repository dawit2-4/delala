package dtos

// Auth DTOs
type RegisterRequest struct {
	FullName    string  `json:"fullName" binding:"required,min=2,max=100"`
	PhoneNumber string  `json:"phoneNumber" binding:"required"`
	Email       *string `json:"email,omitempty" binding:"omitempty,email"`
	Password    string  `json:"password" binding:"required,min=10,max=72"`
	// Role is optional: CUSTOMER (default) or DELALA (broker self-registration).
	// SUPER_ADMIN can never be self-registered.
	Role string `json:"role,omitempty" binding:"omitempty,oneof=CUSTOMER DELALA"`
}

type LoginRequest struct {
	PhoneNumber string `json:"phoneNumber" binding:"required"`
	Password    string `json:"password" binding:"required,max=72"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

type ChangePasswordRequest struct {
	// CurrentPassword may be empty only when the account has no password
	// yet (Google-only account setting its first password).
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword" binding:"required,min=10,max=72"`
}

type ForgotPasswordRequest struct {
	PhoneNumber string `json:"phoneNumber,omitempty"`
	Email       string `json:"email,omitempty" binding:"omitempty,email"`
}

type ResetPasswordRequest struct {
	PhoneNumber string `json:"phoneNumber,omitempty"`
	Email       string `json:"email,omitempty" binding:"omitempty,email"`
	Code        string `json:"code" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required,min=10,max=72"`
}

type VerifyEmailRequest struct {
	UserID string `json:"userId" binding:"required,uuid"`
	Code   string `json:"code" binding:"required"`
}

type ResendVerificationRequest struct {
	UserID string `json:"userId" binding:"required,uuid"`
}

type AuthResponse struct {
	AccessToken  string   `json:"accessToken"`
	RefreshToken string   `json:"refreshToken"`
	User         UserInfo `json:"user"`
}

type UserInfo struct {
	ID            string  `json:"id"`
	FullName      string  `json:"fullName"`
	PhoneNumber   string  `json:"phoneNumber"`
	Email         *string `json:"email,omitempty"`
	Role          string  `json:"role"`
	IsActive      bool    `json:"isActive"`
	EmailVerified bool    `json:"emailVerified"`
	// HasPassword is false for Google-only accounts; GoogleLinked reports
	// whether a Google identity is attached.
	HasPassword  bool   `json:"hasPassword"`
	GoogleLinked bool   `json:"googleLinked"`
	CreatedAt    string `json:"createdAt"`
}

type MeResponse struct {
	ID            string  `json:"id"`
	FullName      string  `json:"fullName"`
	PhoneNumber   string  `json:"phoneNumber"`
	Email         *string `json:"email,omitempty"`
	Role          string  `json:"role"`
	IsActive      bool    `json:"isActive"`
	EmailVerified bool    `json:"emailVerified"`
	HasPassword   bool    `json:"hasPassword"`
	GoogleLinked  bool    `json:"googleLinked"`
	CreatedAt     string  `json:"createdAt"`
}

// AuthProvidersResponse tells the frontend which login methods are on.
type AuthProvidersResponse struct {
	Google bool `json:"google"`
}

// Property DTOs
type PropertyMediaDTO struct {
	ID           string  `json:"id"`
	Type         string  `json:"type"`
	URL          string  `json:"url"`
	ThumbnailURL *string `json:"thumbnailUrl,omitempty"`
	DisplayOrder int     `json:"displayOrder"`
	CreatedAt    string  `json:"createdAt"`
}

type PropertyDTO struct {
	ID            string             `json:"id"`
	BrokerID      string             `json:"brokerId"`
	Title         string             `json:"title"`
	Description   string             `json:"description"`
	PropertyType  string             `json:"propertyType"`
	PriceEtb      int64              `json:"priceEtb"`
	Currency      string             `json:"currency"`
	Location      string             `json:"location"`
	Neighborhood  string             `json:"neighborhood"`
	City          string             `json:"city"`
	AreaSqm       int                `json:"areaSqm"`
	Bedrooms      int                `json:"bedrooms"`
	Bathrooms     int                `json:"bathrooms"`
	ParkingSpaces int                `json:"parkingSpaces"`
	Latitude      *float64           `json:"latitude,omitempty"`
	Longitude     *float64           `json:"longitude,omitempty"`
	Status        string             `json:"status"`
	IsFeatured    bool               `json:"isFeatured"`
	Media         []PropertyMediaDTO `json:"media"`
	Features      []string           `json:"features"`
	Views         int64              `json:"views"`
	ListedAt      string             `json:"listedAt"`
	CreatedAt     string             `json:"createdAt"`
	UpdatedAt     string             `json:"updatedAt"`
	IsDemo        bool               `json:"isDemo"`
}

type PaginatedPropertiesDTO struct {
	Items    []PropertyDTO `json:"items"`
	Total    int64         `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"pageSize"`
}

type CreatePropertyRequest struct {
	Title string `json:"title" binding:"required,min=5,max=200"`
	// Description is optional: brokers may list without one.
	Description   string `json:"description" binding:"omitempty,max=10000"`
	PropertyType  string `json:"propertyType" binding:"required,oneof=HOUSE APARTMENT VILLA CONDOMINIUM LAND"`
	PriceEtb      int64  `json:"priceEtb" binding:"required,gt=0"`
	Currency      string `json:"currency" binding:"omitempty,len=3,alpha"`
	Location      string `json:"location" binding:"required,max=255"`
	Neighborhood  string `json:"neighborhood" binding:"required,max=100"`
	City          string `json:"city" binding:"required,max=100"`
	AreaSqm       int    `json:"areaSqm" binding:"required,gt=0,lte=1000000"`
	Bedrooms      int    `json:"bedrooms" binding:"gte=0,lte=100"`
	Bathrooms     int    `json:"bathrooms" binding:"gte=0,lte=100"`
	ParkingSpaces int    `json:"parkingSpaces" binding:"gte=0,lte=100"`
	// Status optional: defaults to INACTIVE (draft). AVAILABLE publishes.
	Latitude   *float64 `json:"latitude,omitempty" binding:"omitempty,gte=-90,lte=90"`
	Longitude  *float64 `json:"longitude,omitempty" binding:"omitempty,gte=-180,lte=180"`
	Status     string   `json:"status" binding:"omitempty,oneof=AVAILABLE RESERVED SOLD INACTIVE"`
	IsFeatured bool     `json:"isFeatured"`
	Features   []string `json:"features"`
}

type UpdatePropertyRequest struct {
	Title *string `json:"title,omitempty" binding:"omitempty,min=5,max=200"`
	// Description optional on update too; "" clears it.
	Description   *string  `json:"description,omitempty" binding:"omitempty,max=10000"`
	PropertyType  *string  `json:"propertyType,omitempty" binding:"omitempty,oneof=HOUSE APARTMENT VILLA CONDOMINIUM LAND"`
	PriceEtb      *int64   `json:"priceEtb,omitempty" binding:"omitempty,gt=0"`
	Currency      *string  `json:"currency,omitempty" binding:"omitempty,len=3"`
	Location      *string  `json:"location,omitempty"`
	Neighborhood  *string  `json:"neighborhood,omitempty"`
	City          *string  `json:"city,omitempty"`
	AreaSqm       *int     `json:"areaSqm,omitempty" binding:"omitempty,gt=0"`
	Bedrooms      *int     `json:"bedrooms,omitempty" binding:"omitempty,gte=0"`
	Bathrooms     *int     `json:"bathrooms,omitempty" binding:"omitempty,gte=0"`
	ParkingSpaces *int     `json:"parkingSpaces,omitempty" binding:"omitempty,gte=0"`
	Latitude      *float64 `json:"latitude,omitempty" binding:"omitempty,gte=-90,lte=90"`
	Longitude     *float64 `json:"longitude,omitempty" binding:"omitempty,gte=-180,lte=180"`
	// ClearCoordinates removes a previously set map location (absent
	// latitude/longitude alone means "leave unchanged").
	ClearCoordinates bool      `json:"clearCoordinates,omitempty"`
	Status           *string   `json:"status,omitempty" binding:"omitempty,oneof=AVAILABLE RESERVED SOLD INACTIVE"`
	IsFeatured       *bool     `json:"isFeatured,omitempty"`
	Features         *[]string `json:"features,omitempty"`
}

type PropertyFilters struct {
	Q            *string `form:"q"`
	PropertyType *string `form:"propertyType"`
	MinPrice     *int64  `form:"minPrice"`
	MaxPrice     *int64  `form:"maxPrice"`
	Bedrooms     *int    `form:"bedrooms"`
	Bathrooms    *int    `form:"bathrooms"`
	Neighborhood *string `form:"neighborhood"`
	City         *string `form:"city"`
	Sort         *string `form:"sort"`
	Status       *string `form:"status"`
	Featured     *bool   `form:"featured"`
	Page         int     `form:"page,default=1"`
	PageSize     int     `form:"pageSize,default=6"`
}

// Media DTOs
type UploadMediaRequest struct {
	PropertyID   string  `json:"propertyId" binding:"required,uuid"`
	MediaType    string  `json:"mediaType" binding:"required,oneof=IMAGE VIDEO"`
	MediaURL     string  `json:"mediaUrl" binding:"required,max=2048"`
	ThumbnailURL *string `json:"thumbnailUrl,omitempty" binding:"omitempty,max=2048"`
	DisplayOrder *int    `json:"displayOrder,omitempty" binding:"omitempty,gte=0"`
}

type MediaResponse struct {
	ID           string  `json:"id"`
	PropertyID   string  `json:"propertyId"`
	MediaType    string  `json:"mediaType"`
	MediaURL     string  `json:"mediaUrl"`
	ThumbnailURL *string `json:"thumbnailUrl,omitempty"`
	DisplayOrder int     `json:"displayOrder"`
	CreatedAt    string  `json:"createdAt"`
}

// Favorite DTOs
type FavoriteDTO struct {
	ID         string `json:"id"`
	UserID     string `json:"userId"`
	PropertyID string `json:"propertyId"`
	CreatedAt  string `json:"createdAt"`
}

// Inquiry DTOs
type InquiryDTO struct {
	ID            string `json:"id"`
	PropertyID    string `json:"propertyId"`
	PropertyTitle string `json:"propertyTitle"`
	CustomerID    string `json:"customerId"`
	CustomerName  string `json:"customerName"`
	CustomerPhone string `json:"customerPhone"`
	Message       string `json:"message"`
	Status        string `json:"status"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`
	IsDemo        bool   `json:"isDemo"`
}

type CreateInquiryRequest struct {
	PropertyID string `json:"propertyId" binding:"required,uuid"`
	Message    string `json:"message" binding:"required,min=10,max=2000"`
}

type UpdateInquiryStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=NEW CONTACTED VIEWING_SCHEDULED NEGOTIATING COMPLETED CANCELLED"`
}

// Contact DTOs
type BrokerContactDTO struct {
	FullName string `json:"fullName"`
	Phone    string `json:"phone"`
	WhatsApp string `json:"whatsapp"`
}

type ContactEventRequest struct {
	Type       string  `json:"type" binding:"required,oneof=PHONE_REVEAL WHATSAPP_CLICK PHONE_CLICK"`
	PropertyID *string `json:"propertyId,omitempty" binding:"omitempty,uuid"`
}

// Analytics DTOs
type OverviewAnalyticsDTO struct {
	TotalUsers           int64               `json:"totalUsers"`
	TotalDelalas         int64               `json:"totalDelalas"`
	TotalProperties      int64               `json:"totalProperties"`
	AvailableProperties  int64               `json:"availableProperties"`
	SoldProperties       int64               `json:"soldProperties"`
	TotalViews           int64               `json:"totalViews"`
	TotalInquiries       int64               `json:"totalInquiries"`
	PhoneReveals         int64               `json:"phoneReveals"`
	WhatsAppClicks       int64               `json:"whatsappClicks"`
	RegistrationsByDay   []PairStringInt64   `json:"registrationsByDay"`
	ViewsByDay           []PairStringInt64   `json:"viewsByDay"`
	InquiriesByDay       []PairStringInt64   `json:"inquiriesByDay"`
	PopularityByLocation []PairStringInt64   `json:"popularityByLocation"`
	TopProperties        []TripleStringInt64 `json:"topProperties"`
	RecentUsers          []TripleString      `json:"recentUsers"`
}

type DelalaAnalyticsDTO struct {
	TotalProperties     int64               `json:"totalProperties"`
	AvailableProperties int64               `json:"availableProperties"`
	SoldProperties      int64               `json:"soldProperties"`
	TotalViews          int64               `json:"totalViews"`
	TotalInquiries      int64               `json:"totalInquiries"`
	PhoneReveals        int64               `json:"phoneReveals"`
	WhatsAppClicks      int64               `json:"whatsappClicks"`
	ViewsByDay          []PairStringInt64   `json:"viewsByDay"`
	InquiriesByDay      []PairStringInt64   `json:"inquiriesByDay"`
	TopProperties       []TripleStringInt64 `json:"topProperties"`
}

type PropertyAnalyticsDTO struct {
	PropertyID     string `json:"propertyId"`
	Title          string `json:"title"`
	Views          int64  `json:"views"`
	Inquiries      int64  `json:"inquiries"`
	PhoneReveals   int64  `json:"phoneReveals"`
	WhatsAppClicks int64  `json:"whatsappClicks"`
}

type PairStringInt64 struct {
	Key   string `json:"key"`
	Value int64  `json:"value"`
}

type TripleStringInt64 struct {
	First  string `json:"first"`
	Second string `json:"second"`
	Third  int64  `json:"third"`
}

type TripleString struct {
	First  string `json:"first"`
	Second string `json:"second"`
	Third  string `json:"third"`
}

// Market Insights DTOs
type MarketObservationDTO struct {
	ID                string  `json:"id"`
	Neighborhood      string  `json:"neighborhood"`
	PropertyType      *string `json:"propertyType,omitempty"`
	PriceEtb          *int64  `json:"priceEtb,omitempty"`
	AreaSqm           *int    `json:"areaSqm,omitempty"`
	ObservationDate   string  `json:"observationDate"`
	SourceDescription string  `json:"sourceDescription"`
	CreatedAt         string  `json:"createdAt"`
	IsDemo            bool    `json:"isDemo"`
}

type CreateMarketObservationRequest struct {
	Neighborhood      string  `json:"neighborhood" binding:"required"`
	PropertyType      *string `json:"propertyType,omitempty" binding:"omitempty,oneof=HOUSE APARTMENT VILLA CONDOMINIUM LAND"`
	PriceEtb          *int64  `json:"priceEtb,omitempty" binding:"omitempty,gt=0"`
	AreaSqm           *int    `json:"areaSqm,omitempty" binding:"omitempty,gt=0"`
	ObservationDate   string  `json:"observationDate" binding:"required"`
	SourceDescription string  `json:"sourceDescription" binding:"required"`
}

type NeighborhoodStatDTO struct {
	Neighborhood string `json:"neighborhood"`
	Listings     int64  `json:"listings"`
	AvgPrice     *int64 `json:"avgPrice,omitempty"`
	PricePerSqm  *int64 `json:"pricePerSqm,omitempty"`
	MinPrice     *int64 `json:"minPrice,omitempty"`
	MaxPrice     *int64 `json:"maxPrice,omitempty"`
}

// Game DTOs
type GameRoundDTO struct {
	RoundID  string      `json:"roundId"`
	Property PropertyDTO `json:"property"`
}

type GuessRequest struct {
	RoundID    string `json:"roundId" binding:"required,uuid"`
	PropertyID string `json:"propertyId" binding:"required,uuid"`
	GuessedEtb int64  `json:"guessedEtb" binding:"required,gt=0"`
}

type GameGuessDTO struct {
	ID            string `json:"id"`
	RoundID       string `json:"roundId"`
	PropertyID    string `json:"propertyId"`
	PropertyTitle string `json:"propertyTitle"`
	GuessedEtb    int64  `json:"guessedEtb"`
	ActualEtb     int64  `json:"actualEtb"`
	Points        int    `json:"points"`
	CreatedAt     string `json:"createdAt"`
}

type LeaderboardEntryDTO struct {
	UserID  string `json:"userId"`
	Name    string `json:"name"`
	Points  int    `json:"points"`
	Guesses int    `json:"guesses"`
	IsDemo  bool   `json:"isDemo"`
}

// Error Response
type ErrorResponse struct {
	Success   bool    `json:"success"`
	Message   string  `json:"message"`
	ErrorCode *string `json:"errorCode,omitempty"`
	Details   *string `json:"details,omitempty"`
}

// PaginatedInquiriesDTO is the paginated inquiry list shape.
type PaginatedInquiriesDTO struct {
	Items    []InquiryDTO `json:"items"`
	Total    int64        `json:"total"`
	Page     int          `json:"page"`
	PageSize int          `json:"pageSize"`
}

// FavoriteRequest is the add-favorite body.
type FavoriteRequest struct {
	PropertyID string `json:"propertyId" binding:"required,uuid"`
}

// UpdatePropertyStatusRequest is the publish/unpublish body.
type UpdatePropertyStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=AVAILABLE RESERVED SOLD INACTIVE"`
}

type SuccessResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}
