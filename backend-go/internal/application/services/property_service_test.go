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

// TestPropertyService_Create tests creating a property
func TestPropertyService_Create(t *testing.T) {
	propertyRepo := NewMockPropertyRepository()
	mediaRepo := NewMockPropertyMediaRepository()
	auditLogRepo := NewMockAuditLogRepository()
	userRepo := NewMockUserRepository()

	// Add a broker user
	brokerID := uuid.New()
	broker := &entities.User{
		ID:           brokerID,
		FullName:     "Test Broker",
		PhoneNumber:  valueobjects.MustNewPhoneNumber("+251911223344"),
		PasswordHash: "hash",
		Role:         enums.UserRoleDelala,
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	userRepo.Save(context.Background(), broker)

	propertyService := NewPropertyService(propertyRepo, mediaRepo, NewMockPropertyViewRepository(), userRepo, NewMockMediaStorage(), auditLogRepo)

	ctx := context.Background()
	req := dtos.CreatePropertyRequest{
		Title:         "Beautiful House",
		Description:   "A beautiful house in the city center",
		PropertyType:  "HOUSE",
		PriceEtb:      5000000,
		Currency:      "ETB",
		Location:      "Addis Ababa",
		Neighborhood:  "Bole",
		City:          "Addis Ababa",
		AreaSqm:       200,
		Bedrooms:      3,
		Bathrooms:     2,
		ParkingSpaces: 1,
		Status:        "AVAILABLE",
		IsFeatured:    false,
		Features:      []string{"garden", "balcony"},
	}

	result, err := propertyService.Create(ctx, brokerID, req)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "Beautiful House", result.Property.Title)
	assert.Equal(t, brokerID, result.Property.BrokerID)
	assert.Equal(t, enums.PropertyTypeHouse, result.Property.PropertyType)
	assert.Equal(t, valueobjects.MoneyFromETB(5000000), result.Property.PriceEtb)
	assert.Equal(t, "Bole", result.Property.Neighborhood)
	assert.False(t, result.Property.IsFeatured)
	assert.Len(t, result.Features, 2)
}

// TestPropertyService_Create_UnauthorizedBroker tests creating property with non-broker user
func TestPropertyService_Create_UnauthorizedBroker(t *testing.T) {
	propertyRepo := NewMockPropertyRepository()
	mediaRepo := NewMockPropertyMediaRepository()
	auditLogRepo := NewMockAuditLogRepository()
	userRepo := NewMockUserRepository()

	// Add a customer user (not a broker)
	customerID := uuid.New()
	customer := &entities.User{
		ID:           customerID,
		FullName:     "Test Customer",
		PhoneNumber:  valueobjects.MustNewPhoneNumber("+251911223344"),
		PasswordHash: "hash",
		Role:         enums.UserRoleCustomer,
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	userRepo.Save(context.Background(), customer)

	propertyService := NewPropertyService(propertyRepo, mediaRepo, NewMockPropertyViewRepository(), userRepo, NewMockMediaStorage(), auditLogRepo)

	ctx := context.Background()
	req := dtos.CreatePropertyRequest{
		Title:         "Beautiful House",
		Description:   "A beautiful house in the city center",
		PropertyType:  "HOUSE",
		PriceEtb:      5000000,
		Currency:      "ETB",
		Location:      "Addis Ababa",
		Neighborhood:  "Bole",
		City:          "Addis Ababa",
		AreaSqm:       200,
		Bedrooms:      3,
		Bathrooms:     2,
		ParkingSpaces: 1,
		Status:        "AVAILABLE",
		IsFeatured:    false,
		Features:      []string{"garden", "balcony"},
	}

	_, err := propertyService.Create(ctx, customerID, req)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "only delalas can create properties")
}

// TestPropertyService_GetByID tests getting a property by ID
func TestPropertyService_GetByID(t *testing.T) {
	propertyRepo := NewMockPropertyRepository()
	mediaRepo := NewMockPropertyMediaRepository()
	auditLogRepo := NewMockAuditLogRepository()
	userRepo := NewMockUserRepository()

	// Create a property
	brokerID := uuid.New()
	propertyID := uuid.New()
	now := time.Now()
	property := &entities.Property{
		ID:            propertyID,
		BrokerID:      brokerID,
		Title:         "Test Property",
		Description:   "Test description",
		PropertyType:  enums.PropertyTypeHouse,
		PriceEtb:      valueobjects.MoneyFromETB(3000000),
		Currency:      "ETB",
		Location:      "Addis Ababa",
		Neighborhood:  "Bole",
		City:          "Addis Ababa",
		AreaSqm:       150,
		Bedrooms:      2,
		Bathrooms:     1,
		ParkingSpaces: 1,
		Status:        enums.PropertyStatusAvailable,
		IsFeatured:    true,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	propertyRepo.Save(context.Background(), property)

	// Add media
	media := &entities.PropertyMedia{
		ID:           uuid.New(),
		PropertyID:   propertyID,
		MediaType:    enums.MediaTypeImage,
		MediaURL:     "https://example.com/image.jpg",
		ThumbnailURL: nil,
		DisplayOrder: 0,
		CreatedAt:    now,
	}
	mediaRepo.Save(context.Background(), media)

	propertyService := NewPropertyService(propertyRepo, mediaRepo, NewMockPropertyViewRepository(), userRepo, NewMockMediaStorage(), auditLogRepo)

	ctx := context.Background()
	result, err := propertyService.GetByID(ctx, propertyID, nil, "")

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "Test Property", result.Property.Title)
	assert.Equal(t, propertyID, result.Property.ID)
	assert.Len(t, result.Media, 1)
	assert.Equal(t, "https://example.com/image.jpg", result.Media[0].MediaURL)
}

// TestPropertyService_Update tests updating a property
func TestPropertyService_Update(t *testing.T) {
	propertyRepo := NewMockPropertyRepository()
	mediaRepo := NewMockPropertyMediaRepository()
	auditLogRepo := NewMockAuditLogRepository()
	userRepo := NewMockUserRepository()

	// Create a property
	brokerID := uuid.New()
	propertyID := uuid.New()
	now := time.Now()
	property := &entities.Property{
		ID:            propertyID,
		BrokerID:      brokerID,
		Title:         "Old Title",
		Description:   "Old description",
		PropertyType:  enums.PropertyTypeHouse,
		PriceEtb:      valueobjects.MoneyFromETB(3000000),
		Currency:      "ETB",
		Location:      "Addis Ababa",
		Neighborhood:  "Bole",
		City:          "Addis Ababa",
		AreaSqm:       150,
		Bedrooms:      2,
		Bathrooms:     1,
		ParkingSpaces: 1,
		Status:        enums.PropertyStatusAvailable,
		IsFeatured:    false,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	propertyRepo.Save(context.Background(), property)

	propertyService := NewPropertyService(propertyRepo, mediaRepo, NewMockPropertyViewRepository(), userRepo, NewMockMediaStorage(), auditLogRepo)

	ctx := context.Background()
	req := dtos.UpdatePropertyRequest{
		Title:       StringPtr("New Title"),
		Description: StringPtr("New description"),
		PriceEtb:    Int64Ptr(4000000),
		IsFeatured:  BoolPtr(true),
	}

	result, err := propertyService.Update(ctx, propertyID, brokerID, req)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "New Title", result.Property.Title)
	assert.Equal(t, "New description", result.Property.Description)
	assert.Equal(t, valueobjects.MoneyFromETB(4000000), result.Property.PriceEtb)
	assert.False(t, result.Property.IsFeatured) // featuring is admin-only; broker input ignored
}

// TestPropertyService_Update_Unauthorized tests updating property by non-owner
func TestPropertyService_Update_Unauthorized(t *testing.T) {
	propertyRepo := NewMockPropertyRepository()
	mediaRepo := NewMockPropertyMediaRepository()
	auditLogRepo := NewMockAuditLogRepository()
	userRepo := NewMockUserRepository()

	// Create a property owned by broker1
	brokerID1 := uuid.New()
	brokerID2 := uuid.New()
	propertyID := uuid.New()
	now := time.Now()
	property := &entities.Property{
		ID:            propertyID,
		BrokerID:      brokerID1,
		Title:         "Test Property",
		Description:   "Test description",
		PropertyType:  enums.PropertyTypeHouse,
		PriceEtb:      valueobjects.MoneyFromETB(3000000),
		Currency:      "ETB",
		Location:      "Addis Ababa",
		Neighborhood:  "Bole",
		City:          "Addis Ababa",
		AreaSqm:       150,
		Bedrooms:      2,
		Bathrooms:     1,
		ParkingSpaces: 1,
		Status:        enums.PropertyStatusAvailable,
		IsFeatured:    false,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	propertyRepo.Save(context.Background(), property)

	propertyService := NewPropertyService(propertyRepo, mediaRepo, NewMockPropertyViewRepository(), userRepo, NewMockMediaStorage(), auditLogRepo)

	ctx := context.Background()
	req := dtos.UpdatePropertyRequest{
		Title: StringPtr("New Title"),
	}

	_, err := propertyService.Update(ctx, propertyID, brokerID2, req)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "you can only manage your own properties")
}

// TestPropertyService_Delete tests deleting a property
func TestPropertyService_Delete(t *testing.T) {
	propertyRepo := NewMockPropertyRepository()
	mediaRepo := NewMockPropertyMediaRepository()
	auditLogRepo := NewMockAuditLogRepository()
	userRepo := NewMockUserRepository()

	// Create a property
	brokerID := uuid.New()
	propertyID := uuid.New()
	now := time.Now()
	property := &entities.Property{
		ID:            propertyID,
		BrokerID:      brokerID,
		Title:         "Test Property",
		Description:   "Test description",
		PropertyType:  enums.PropertyTypeHouse,
		PriceEtb:      valueobjects.MoneyFromETB(3000000),
		Currency:      "ETB",
		Location:      "Addis Ababa",
		Neighborhood:  "Bole",
		City:          "Addis Ababa",
		AreaSqm:       150,
		Bedrooms:      2,
		Bathrooms:     1,
		ParkingSpaces: 1,
		Status:        enums.PropertyStatusAvailable,
		IsFeatured:    false,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	propertyRepo.Save(context.Background(), property)

	propertyService := NewPropertyService(propertyRepo, mediaRepo, NewMockPropertyViewRepository(), userRepo, NewMockMediaStorage(), auditLogRepo)

	ctx := context.Background()
	err := propertyService.DeleteByID(ctx, propertyID, brokerID)

	require.NoError(t, err)

	// Verify property is deleted (repository convention: nil, nil)
	deleted, err := propertyRepo.FindByID(ctx, propertyID)
	require.NoError(t, err)
	assert.Nil(t, deleted)
}

// TestPropertyService_GetFeatured tests getting featured properties
func TestPropertyService_GetFeatured(t *testing.T) {
	propertyRepo := NewMockPropertyRepository()
	mediaRepo := NewMockPropertyMediaRepository()
	auditLogRepo := NewMockAuditLogRepository()
	userRepo := NewMockUserRepository()

	// Create featured and non-featured properties
	brokerID := uuid.New()
	now := time.Now()

	featuredProp := &entities.Property{
		ID:            uuid.New(),
		BrokerID:      brokerID,
		Title:         "Featured Property",
		Description:   "Featured",
		PropertyType:  enums.PropertyTypeHouse,
		PriceEtb:      valueobjects.MoneyFromETB(3000000),
		Currency:      "ETB",
		Location:      "Addis Ababa",
		Neighborhood:  "Bole",
		City:          "Addis Ababa",
		AreaSqm:       150,
		Bedrooms:      2,
		Bathrooms:     1,
		ParkingSpaces: 1,
		Status:        enums.PropertyStatusAvailable,
		IsFeatured:    true,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	nonFeaturedProp := &entities.Property{
		ID:            uuid.New(),
		BrokerID:      brokerID,
		Title:         "Non-Featured Property",
		Description:   "Not featured",
		PropertyType:  enums.PropertyTypeApartment,
		PriceEtb:      valueobjects.MoneyFromETB(2000000),
		Currency:      "ETB",
		Location:      "Addis Ababa",
		Neighborhood:  "Bole",
		City:          "Addis Ababa",
		AreaSqm:       100,
		Bedrooms:      1,
		Bathrooms:     1,
		ParkingSpaces: 0,
		Status:        enums.PropertyStatusAvailable,
		IsFeatured:    false,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	propertyRepo.Save(context.Background(), featuredProp)
	propertyRepo.Save(context.Background(), nonFeaturedProp)

	propertyService := NewPropertyService(propertyRepo, mediaRepo, NewMockPropertyViewRepository(), userRepo, NewMockMediaStorage(), auditLogRepo)

	ctx := context.Background()
	result, err := propertyService.GetFeatured(ctx, 10)

	require.NoError(t, err)
	require.Len(t, result, 1)
	assert.Equal(t, "Featured Property", result[0].Property.Title)
}

// TestValidateCoordinates covers both-or-neither and range validation.
func TestValidateCoordinates(t *testing.T) {
	lat, lng := 9.03, 38.74
	badLat, badLng := 91.0, -181.0
	assert.NoError(t, validateCoordinates(nil, nil))
	assert.NoError(t, validateCoordinates(&lat, &lng))
	assert.Error(t, validateCoordinates(&lat, nil))
	assert.Error(t, validateCoordinates(nil, &lng))
	assert.Error(t, validateCoordinates(&badLat, &lng))
	assert.Error(t, validateCoordinates(&lat, &badLng))
}

// TestPropertyService_CoordinatesRoundTrip creates a property with a map
// location, rejects a half-specified one, then clears it via update.
func TestPropertyService_CoordinatesRoundTrip(t *testing.T) {
	propertyRepo := NewMockPropertyRepository()
	userRepo := NewMockUserRepository()
	brokerID := uuid.New()
	require.NoError(t, userRepo.Save(context.Background(), &entities.User{
		ID: brokerID, FullName: "Test Broker",
		PhoneNumber:  valueobjects.MustNewPhoneNumber("+251911223344"),
		PasswordHash: "hash", Role: enums.UserRoleDelala, IsActive: true,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}))
	svc := NewPropertyService(propertyRepo, NewMockPropertyMediaRepository(),
		NewMockPropertyViewRepository(), userRepo, NewMockMediaStorage(), NewMockAuditLogRepository())
	ctx := context.Background()
	lat, lng := 8.9806, 38.7578 // Bole, Addis Ababa
	req := dtos.CreatePropertyRequest{
		Title: "Villa with a pin", Description: "A villa with map coordinates set",
		PropertyType: "VILLA", PriceEtb: 20000000, Currency: "ETB",
		Location: "Bole", Neighborhood: "Bole", City: "Addis Ababa",
		AreaSqm: 300, Bedrooms: 4, Bathrooms: 3, Status: "AVAILABLE",
		Latitude: &lat, Longitude: &lng,
	}
	created, err := svc.Create(ctx, brokerID, req)
	require.NoError(t, err)
	require.NotNil(t, created.Property.Latitude)
	assert.InDelta(t, lat, *created.Property.Latitude, 1e-9)
	assert.InDelta(t, lng, *created.Property.Longitude, 1e-9)

	half := req
	half.Longitude = nil
	_, err = svc.Create(ctx, brokerID, half)
	assert.Error(t, err)

	updated, err := svc.Update(ctx, created.Property.ID, brokerID,
		dtos.UpdatePropertyRequest{ClearCoordinates: true})
	require.NoError(t, err)
	assert.Nil(t, updated.Property.Latitude)
	assert.Nil(t, updated.Property.Longitude)
}
