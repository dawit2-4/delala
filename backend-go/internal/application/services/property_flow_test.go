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

type propertyFixture struct {
	service      *PropertyService
	propertyRepo *MockPropertyRepository
	mediaRepo    *MockPropertyMediaRepository
	viewRepo     *MockPropertyViewRepository
	brokerID     uuid.UUID
	otherID      uuid.UUID
}

func newPropertyFixture(t *testing.T) *propertyFixture {
	t.Helper()
	userRepo := NewMockUserRepository()
	brokerID := uuid.New()
	otherID := uuid.New()
	for i, id := range []uuid.UUID{brokerID, otherID} {
		phone := "+251911223344"
		if i == 1 {
			phone = "+251911223355"
		}
		require.NoError(t, userRepo.Save(context.Background(), &entities.User{
			ID: id, FullName: "Broker", PhoneNumber: valueobjects.MustNewPhoneNumber(phone),
			PasswordHash: "hash", Role: enums.UserRoleDelala, IsActive: true,
			CreatedAt: time.Now(), UpdatedAt: time.Now(),
		}))
	}
	propertyRepo := NewMockPropertyRepository()
	mediaRepo := NewMockPropertyMediaRepository()
	viewRepo := NewMockPropertyViewRepository()
	service := NewPropertyService(propertyRepo, mediaRepo, viewRepo, userRepo,
		NewMockMediaStorage(), NewMockAuditLogRepository())
	return &propertyFixture{
		service: service, propertyRepo: propertyRepo, mediaRepo: mediaRepo,
		viewRepo: viewRepo, brokerID: brokerID, otherID: otherID,
	}
}

func createReq() dtos.CreatePropertyRequest {
	return dtos.CreatePropertyRequest{
		Title: "Nice Villa", Description: "A very nice villa in Bole area",
		PropertyType: "VILLA", PriceEtb: 25000000, Location: "Bole",
		Neighborhood: "Bole", City: "Addis Ababa", AreaSqm: 300,
		Bedrooms: 4, Bathrooms: 3, ParkingSpaces: 2,
		Features: []string{"Garden", "Garden", " Pool "},
	}
}

func TestProperty_CreateDraftPublishAndVisibility(t *testing.T) {
	f := newPropertyFixture(t)
	ctx := context.Background()

	created, err := f.service.Create(ctx, f.brokerID, createReq())
	require.NoError(t, err)
	// Draft by default, features persisted+deduped, whole ETB stored as cents.
	assert.Equal(t, enums.PropertyStatusInactive, created.Property.Status)
	assert.Equal(t, []string{"Garden", "Pool"}, created.Features)
	assert.Equal(t, int64(25000000), created.Property.PriceEtb.ETBWhole())

	// Draft is invisible to the public, visible to the owner.
	_, err = f.service.GetByID(ctx, created.Property.ID, nil, "")
	require.Error(t, err)
	_, err = f.service.GetByID(ctx, created.Property.ID, &f.otherID, "DELALA")
	require.Error(t, err)
	ownerView, err := f.service.GetByID(ctx, created.Property.ID, &f.brokerID, "DELALA")
	require.NoError(t, err)
	assert.Equal(t, []string{"Garden", "Pool"}, ownerView.Features)

	// Non-owner cannot publish.
	_, err = f.service.UpdateStatus(ctx, created.Property.ID, f.otherID, enums.PropertyStatusAvailable)
	require.Error(t, err)

	published, err := f.service.UpdateStatus(ctx, created.Property.ID, f.brokerID, enums.PropertyStatusAvailable)
	require.NoError(t, err)
	assert.Equal(t, enums.PropertyStatusAvailable, published.Property.Status)

	publicView, err := f.service.GetByID(ctx, created.Property.ID, nil, "")
	require.NoError(t, err)
	assert.Equal(t, int64(25000000), PropertyWithMediaToDTO(publicView).PriceEtb)
}

func TestProperty_MediaOwnershipAndUploadValidation(t *testing.T) {
	f := newPropertyFixture(t)
	ctx := context.Background()
	created, err := f.service.Create(ctx, f.brokerID, createReq())
	require.NoError(t, err)
	propertyID := created.Property.ID

	// 1x1 transparent PNG.
	png := []byte{
		0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D,
		0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1F, 0x15, 0xC4, 0x89,
	}
	media, err := f.service.UploadMediaFile(ctx, f.brokerID, propertyID, "photo.png", "image/png", png, nil)
	require.NoError(t, err)
	assert.Equal(t, enums.MediaTypeImage, media.MediaType)
	assert.Contains(t, media.MediaURL, "/uploads/")

	// Non-owner upload/delete/set-primary are forbidden.
	_, err = f.service.UploadMediaFile(ctx, f.otherID, propertyID, "photo.png", "image/png", png, nil)
	require.Error(t, err)
	require.Error(t, f.service.DeleteMedia(ctx, f.otherID, propertyID, media.ID))
	require.Error(t, f.service.SetPrimaryMedia(ctx, f.otherID, propertyID, media.ID))

	// Non-image content is rejected even with an image filename.
	_, err = f.service.UploadMediaFile(ctx, f.brokerID, propertyID, "evil.png", "image/png",
		[]byte("<?php echo 'x'; ?>"), nil)
	require.Error(t, err)
	// Extension/content mismatch is rejected.
	_, err = f.service.UploadMediaFile(ctx, f.brokerID, propertyID, "photo.jpg", "image/jpeg", png, nil)
	require.Error(t, err)

	require.NoError(t, f.service.SetPrimaryMedia(ctx, f.brokerID, propertyID, media.ID))
	require.NoError(t, f.service.DeleteMedia(ctx, f.brokerID, propertyID, media.ID))
}

func TestProperty_ViewsRecordedOnlyForPublished(t *testing.T) {
	f := newPropertyFixture(t)
	ctx := context.Background()
	created, err := f.service.Create(ctx, f.brokerID, createReq())
	require.NoError(t, err)

	require.Error(t, f.service.IncrementViews(ctx, created.Property.ID, nil, nil))
	_, err = f.service.UpdateStatus(ctx, created.Property.ID, f.brokerID, enums.PropertyStatusAvailable)
	require.NoError(t, err)
	require.NoError(t, f.service.IncrementViews(ctx, created.Property.ID, nil, nil))
	count, err := f.viewRepo.CountByPropertyID(ctx, created.Property.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(1), count)
}
