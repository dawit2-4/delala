package repositories_test

// Integration tests run only when DELALA_TEST_DATABASE_URL points at a
// throwaway PostgreSQL database, e.g.
//   DELALA_TEST_DATABASE_URL="postgres://delala_user:x@127.0.0.1:55432/delala_test?sslmode=disable" go test ./internal/infrastructure/repositories/ -run Integration -v
// The database is wiped (DROP SCHEMA public) at the start of the test.

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/enums"
	"delala-backend/internal/domain/valueobjects"
	"delala-backend/internal/infrastructure/database"
	"delala-backend/internal/infrastructure/repositories"
)

func TestIntegrationRepositories(t *testing.T) {
	dsn := os.Getenv("DELALA_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("DELALA_TEST_DATABASE_URL not set; skipping DB integration test")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	require.NoError(t, err)
	defer pool.Close()

	_, err = pool.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`)
	require.NoError(t, err)

	// Migrations apply cleanly on a fresh DB and are idempotent on restart.
	require.NoError(t, database.RunMigrations(ctx, pool))
	require.NoError(t, database.RunMigrations(ctx, pool))

	userRepo := repositories.NewUserRepository(pool)
	propRepo := repositories.NewPropertyRepository(pool)
	favRepo := repositories.NewFavoriteRepository(pool)
	inqRepo := repositories.NewInquiryRepository(pool)
	contactRepo := repositories.NewDelalaContactRepository(pool)
	gameRepo := repositories.NewGameRepository(pool)
	auditRepo := repositories.NewAuditLogRepository(pool)
	authCodes := repositories.NewAuthCodeRepository(pool)
	refreshTokens := repositories.NewRefreshTokenRepository(pool)

	broker := &entities.User{
		ID: uuid.New(), FullName: "Broker One",
		PhoneNumber:  valueobjects.MustNewPhoneNumber("+251911000001"),
		PasswordHash: "x", Role: enums.UserRoleDelala, IsActive: true,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	email, err := valueobjects.NewEmail("Broker@Example.com")
	require.NoError(t, err)
	broker.Email = &email
	require.NoError(t, userRepo.Save(ctx, broker))
	got, err := userRepo.FindByEmail(ctx, email)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, broker.ID, got.ID)
	assert.False(t, got.EmailVerified)

	customer := &entities.User{
		ID: uuid.New(), FullName: "Customer One",
		PhoneNumber:  valueobjects.MustNewPhoneNumber("+251911000002"),
		PasswordHash: "x", Role: enums.UserRoleCustomer, IsActive: true,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	require.NoError(t, userRepo.Save(ctx, customer))

	price := valueobjects.MoneyFromWholeETB(5_000_000)
	prop := &entities.Property{
		ID: uuid.New(), BrokerID: broker.ID, Title: "Nice Villa", Description: "desc",
		PropertyType: enums.PropertyTypeVilla, PriceEtb: price, Currency: "ETB",
		Bedrooms: 4, Bathrooms: 3, AreaSqm: 300, Neighborhood: "Bole", City: "Addis Ababa",
		Status: enums.PropertyStatusAvailable, IsFeatured: true,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	require.NoError(t, propRepo.Save(ctx, prop))
	require.NoError(t, propRepo.ReplaceFeatures(ctx, prop.ID, []string{"Garden", "Parking"}))
	feats, err := propRepo.FindFeatures(ctx, prop.ID)
	require.NoError(t, err)
	assert.Equal(t, []string{"Garden", "Parking"}, feats)

	// Whole-ETB price filter converts to cents.
	minP, maxP := int64(4_000_000), int64(6_000_000)
	items, err := propRepo.FindAll(ctx, dtos.PropertyFilters{MinPrice: &minP, MaxPrice: &maxP}, 20, 0)
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, int64(5_000_000), items[0].PriceEtb.ETBWhole())

	tooHigh := int64(9_000_000)
	total, err := propRepo.Count(ctx, dtos.PropertyFilters{MinPrice: &tooHigh})
	require.NoError(t, err)
	assert.Equal(t, int64(0), total)

	// Draft hidden from public default, visible with ALL (owner/admin path).
	draft := *prop
	draft.ID = uuid.New()
	draft.Title = "Draft House"
	draft.Status = enums.PropertyStatusInactive
	draft.IsFeatured = false
	require.NoError(t, propRepo.Save(ctx, &draft))
	total, err = propRepo.Count(ctx, dtos.PropertyFilters{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	total, err = propRepo.Count(ctx, dtos.PropertyFilters{Status: strPtr("ALL")})
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)

	// Favorites + inquiry detailed joins.
	require.NoError(t, favRepo.Save(ctx, &entities.Favorite{
		ID: uuid.New(), UserID: customer.ID, PropertyID: prop.ID, CreatedAt: time.Now(),
	}))
	favs, err := favRepo.FindByUserID(ctx, customer.ID)
	require.NoError(t, err)
	require.Len(t, favs, 1)
	assert.Equal(t, prop.ID, favs[0].PropertyID)

	inq := &entities.Inquiry{
		ID: uuid.New(), PropertyID: prop.ID, UserID: customer.ID,
		Message: "Is this available?", Status: enums.InquiryStatusNew,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	require.NoError(t, inqRepo.Save(ctx, inq))
	brokerInquiries, err := inqRepo.FindDetailedByBrokerID(ctx, broker.ID, 20, 0)
	require.NoError(t, err)
	inqTotal, err := inqRepo.CountByBrokerID(ctx, broker.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(1), inqTotal)
	require.Len(t, brokerInquiries, 1)
	assert.Equal(t, "Nice Villa", brokerInquiries[0].PropertyTitle)
	assert.Equal(t, "Customer One", brokerInquiries[0].CustomerName)

	// Contact upsert by user.
	contact := &entities.DelalaContact{
		ID: uuid.New(), UserID: &broker.ID, FullName: broker.FullName,
		Phone: broker.PhoneNumber.String(), WhatsApp: broker.PhoneNumber.String(), IsPrimary: false,
		CreatedAt: time.Now(),
	}
	require.NoError(t, contactRepo.UpsertForUser(ctx, contact))
	foundContact, err := contactRepo.FindByUserID(ctx, broker.ID)
	require.NoError(t, err)
	require.NotNil(t, foundContact)
	assert.Equal(t, broker.PhoneNumber.String(), foundContact.Phone)

	// Auth codes + refresh tokens.
	code := &entities.AuthCode{
		ID: uuid.New(), UserID: broker.ID, Purpose: "password_reset",
		CodeHash: "hash1", ExpiresAt: time.Now().Add(15 * time.Minute), CreatedAt: time.Now(),
	}
	require.NoError(t, authCodes.Create(ctx, code))
	latest, err := authCodes.FindLatestUnused(ctx, broker.ID, "password_reset")
	require.NoError(t, err)
	require.NotNil(t, latest)
	require.NoError(t, authCodes.MarkUsed(ctx, latest.ID))
	latest, err = authCodes.FindLatestUnused(ctx, broker.ID, "password_reset")
	require.NoError(t, err)
	assert.Nil(t, latest)

	rt := &entities.RefreshToken{
		ID: uuid.New(), UserID: broker.ID, TokenHash: "rthash",
		ExpiresAt: time.Now().Add(24 * time.Hour), CreatedAt: time.Now(),
	}
	require.NoError(t, refreshTokens.Save(ctx, rt))
	stored, err := refreshTokens.FindByHash(ctx, "rthash")
	require.NoError(t, err)
	require.NotNil(t, stored)
	require.NoError(t, refreshTokens.Revoke(ctx, stored.ID))
	stored, err = refreshTokens.FindByHash(ctx, "rthash")
	require.NoError(t, err)
	assert.NotNil(t, stored.RevokedAt)

	// Game round find-or-create is stable and picks an AVAILABLE property.
	round, roundProp, err := gameRepo.GetOrCreateCurrentRound(ctx)
	require.NoError(t, err)
	require.NotNil(t, round)
	assert.Equal(t, prop.ID, round.PropertyID)
	assert.Equal(t, prop.ID, roundProp.ID)
	round2, _, err := gameRepo.GetOrCreateCurrentRound(ctx)
	require.NoError(t, err)
	assert.Equal(t, round.ID, round2.ID)

	// Audit logs readable.
	require.NoError(t, auditRepo.Save(ctx, &entities.AuditLog{
		ID: uuid.New(), UserID: &broker.ID, Action: "TEST", EntityType: "property",
		EntityID: &prop.ID, OldValues: `{"a":1}`, NewValues: `{"a":2}`, CreatedAt: time.Now(),
	}))
	logs, err := auditRepo.FindAll(ctx, 10, 0)
	require.NoError(t, err)
	require.Len(t, logs, 1)
	assert.Equal(t, "TEST", logs[0].Action)
}

func strPtr(s string) *string { return &s }
