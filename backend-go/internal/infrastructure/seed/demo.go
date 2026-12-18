// Package seed creates opt-in demo data (SEED_DEMO_DATA=true) so a fresh
// local database is not empty: the homepage, browse, featured, market
// insights and the price-guessing game all have real rows to work with.
//
// It is off by default, refused in production (enforced by the caller),
// and idempotent: every demo row has a deterministic ID and is only
// created when absent, so restarting the backend never duplicates data
// and never overwrites edits made to demo rows afterwards. The one
// completion it does apply to an existing demo listing is filling in
// map coordinates when both are still NULL (listings seeded before
// coordinates existed); coordinates already set are never overwritten
// (clearing both back to NULL lets the next seeded startup refill them).
package seed

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"

	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/enums"
	"delala-backend/internal/domain/valueobjects"
)

// DemoPassword is the shared password for every seeded demo account.
// It is documented in the README and only ever set when SEED_DEMO_DATA
// is explicitly enabled outside production.
const DemoPassword = "Demo1234!"

// Small store interfaces (satisfied by the infrastructure repositories)
// so the seed logic is unit-testable without a database.
type UserStore interface {
	FindByPhoneNumber(ctx context.Context, phone valueobjects.PhoneNumber) (*entities.User, error)
	Save(ctx context.Context, user *entities.User) error
}

type PropertyStore interface {
	FindByID(ctx context.Context, id uuid.UUID) (*entities.Property, error)
	Save(ctx context.Context, property *entities.Property) error
	// Update persists an existing property; the seed only uses it to
	// backfill NULL coordinates on a demo listing (see ensureProperty).
	Update(ctx context.Context, property *entities.Property) error
	FindFeatures(ctx context.Context, propertyID uuid.UUID) ([]string, error)
	ReplaceFeatures(ctx context.Context, propertyID uuid.UUID, features []string) error
}

type MediaStore interface {
	FindByPropertyID(ctx context.Context, propertyID uuid.UUID) ([]*entities.PropertyMedia, error)
	Save(ctx context.Context, media *entities.PropertyMedia) error
}

type ContactStore interface {
	FindByUserID(ctx context.Context, userID uuid.UUID) (*entities.DelalaContact, error)
	UpsertForUser(ctx context.Context, contact *entities.DelalaContact) error
}

type ObservationStore interface {
	FindByID(ctx context.Context, id uuid.UUID) (*entities.MarketObservation, error)
	Save(ctx context.Context, observation *entities.MarketObservation) error
}

type PasswordHasher interface {
	Hash(password string) (string, error)
}

type Deps struct {
	Users        UserStore
	Properties   PropertyStore
	Media        MediaStore
	Contacts     ContactStore
	Observations ObservationStore
	Hasher       PasswordHasher
}

// Result reports how many rows were newly created (0 on a re-run),
// plus how many existing demo listings had NULL coordinates backfilled.
type Result struct {
	Users                 int
	Properties            int
	Observations          int
	CoordinatesBackfilled int
}

func demoID(key string) uuid.UUID {
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte("delala-demo:"+key))
}

type demoUser struct {
	key   string
	name  string
	phone string
	email string
	role  enums.UserRole
}

var demoUsers = []demoUser{
	{"broker-almaz", "Almaz Tesfaye (Demo Broker)", "0911000001", "almaz@demo.delala.example", enums.UserRoleDelala},
	{"broker-dawit", "Dawit Bekele (Demo Broker)", "0911000002", "dawit@demo.delala.example", enums.UserRoleDelala},
	{"broker-sara", "Sara Alemu (Demo Broker)", "0911000003", "sara@demo.delala.example", enums.UserRoleDelala},
	{"customer-hanna", "Hanna Girma (Demo Customer)", "0911000004", "hanna@demo.delala.example", enums.UserRoleCustomer},
}

type demoProperty struct {
	key          string
	brokerKey    string
	title        string
	description  string
	propertyType enums.PropertyType
	priceEtb     int64 // whole ETB
	location     string
	neighborhood string
	areaSqm      int
	// Approximate neighborhood pin so demo listings show on the browse
	// map; not a surveyed address.
	latitude  float64
	longitude float64
	bedrooms  int
	bathrooms int
	parking   int
	status    enums.PropertyStatus
	featured  bool
	views     int64
	daysAgo   int
	features  []string
}

var demoProperties = []demoProperty{
	{
		key: "bole-apartment", brokerKey: "broker-almaz",
		title:        "Sunny 3-Bedroom Apartment near Bole Medhanialem",
		description:  "Demo listing. Bright corner apartment with a large balcony, modern kitchen and 24-hour security, a short walk from Bole Medhanialem and Edna Mall.",
		propertyType: enums.PropertyTypeApartment, priceEtb: 18500000,
		location: "Bole Medhanialem", neighborhood: "Bole",
		areaSqm: 145, latitude: 8.9949, longitude: 38.7885,
		bedrooms: 3, bathrooms: 2, parking: 1,
		status: enums.PropertyStatusAvailable, featured: true, views: 412, daysAgo: 2,
		features: []string{"Balcony", "Elevator", "Generator", "24h Security", "Fitted Kitchen"},
	},
	{
		key: "old-airport-villa", brokerKey: "broker-dawit",
		title:        "G+1 Villa with Garden in Old Airport",
		description:  "Demo listing. Quiet diplomatic-area villa with a mature garden, service quarters and ample parking. Ideal family home near international schools.",
		propertyType: enums.PropertyTypeVilla, priceEtb: 65000000,
		location: "Old Airport", neighborhood: "Old Airport",
		areaSqm: 520, latitude: 9.0080, longitude: 38.7250,
		bedrooms: 5, bathrooms: 4, parking: 4,
		status: enums.PropertyStatusAvailable, featured: true, views: 689, daysAgo: 5,
		features: []string{"Garden", "Service Quarters", "Fireplace", "Water Tank", "Guard House"},
	},
	{
		key: "cmc-condo", brokerKey: "broker-sara",
		title:        "2-Bedroom Condominium in CMC",
		description:  "Demo listing. Well-kept condominium unit with open-plan living space, close to CMC roundabout, schools and the light rail.",
		propertyType: enums.PropertyTypeCondominium, priceEtb: 9800000,
		location: "CMC", neighborhood: "CMC",
		areaSqm: 92, latitude: 9.0210, longitude: 38.8480,
		bedrooms: 2, bathrooms: 1, parking: 1,
		status: enums.PropertyStatusAvailable, views: 238, daysAgo: 1,
		features: []string{"Elevator", "Balcony", "Shared Parking"},
	},
	{
		key: "ayat-house", brokerKey: "broker-almaz",
		title:        "4-Bedroom Family House in Ayat",
		description:  "Demo listing. G+1 house in a growing residential area with a rooftop terrace, store room and space for two cars.",
		propertyType: enums.PropertyTypeHouse, priceEtb: 24000000,
		location: "Ayat", neighborhood: "Ayat",
		areaSqm: 250, latitude: 9.0430, longitude: 38.8770,
		bedrooms: 4, bathrooms: 3, parking: 2,
		status: enums.PropertyStatusAvailable, views: 301, daysAgo: 7,
		features: []string{"Rooftop Terrace", "Store Room", "Water Tank", "Fenced Compound"},
	},
	{
		key: "summit-apartment", brokerKey: "broker-dawit",
		title:        "Cozy 2-Bedroom Apartment in Summit",
		description:  "Demo listing. Affordable apartment near Summit and the ring road, great first home or rental investment.",
		propertyType: enums.PropertyTypeApartment, priceEtb: 7200000,
		location: "Summit", neighborhood: "Summit",
		areaSqm: 78, latitude: 9.0050, longitude: 38.8300,
		bedrooms: 2, bathrooms: 1, parking: 1,
		status: enums.PropertyStatusAvailable, views: 176, daysAgo: 3,
		features: []string{"Balcony", "Generator"},
	},
	{
		key: "lebu-condo", brokerKey: "broker-sara",
		title:        "1-Bedroom Condominium in Lebu",
		description:  "Demo listing. Compact, bright unit in Lebu with quick access to Jemo and the ring road. Priced to sell.",
		propertyType: enums.PropertyTypeCondominium, priceEtb: 6500000,
		location: "Lebu", neighborhood: "Lebu",
		areaSqm: 58, latitude: 8.9670, longitude: 38.7110,
		bedrooms: 1, bathrooms: 1, parking: 0,
		status: enums.PropertyStatusAvailable, views: 154, daysAgo: 4,
		features: []string{"Elevator", "Shared Parking"},
	},
	{
		key: "megenagna-apartment", brokerKey: "broker-almaz",
		title:        "3-Bedroom Apartment in Megenagna",
		description:  "Demo listing. Central apartment minutes from Megenagna roundabout and the light rail, with a spacious living room and city view.",
		propertyType: enums.PropertyTypeApartment, priceEtb: 11000000,
		location: "Megenagna", neighborhood: "Megenagna",
		areaSqm: 118, latitude: 9.0190, longitude: 38.8020,
		bedrooms: 3, bathrooms: 2, parking: 1,
		status: enums.PropertyStatusAvailable, views: 264, daysAgo: 6,
		features: []string{"City View", "Elevator", "Generator", "24h Security"},
	},
	{
		key: "sarbet-house", brokerKey: "broker-dawit",
		title:        "Classic 4-Bedroom House in Sarbet",
		description:  "Demo listing. Established neighborhood near AU headquarters, large compound, mature trees and a separate guest unit.",
		propertyType: enums.PropertyTypeHouse, priceEtb: 32000000,
		location: "Sarbet", neighborhood: "Sarbet",
		areaSqm: 400, latitude: 8.9950, longitude: 38.7300,
		bedrooms: 4, bathrooms: 3, parking: 3,
		status: enums.PropertyStatusAvailable, views: 447, daysAgo: 9,
		features: []string{"Guest Unit", "Garden", "Fenced Compound", "Water Tank"},
	},
	{
		key: "gotera-condo", brokerKey: "broker-sara",
		title:        "2-Bedroom Condominium near Gotera",
		description:  "Demo listing. Practical condominium close to Gotera interchange, ideal for commuters working in the city center.",
		propertyType: enums.PropertyTypeCondominium, priceEtb: 5400000,
		location: "Gotera", neighborhood: "Gotera",
		areaSqm: 70, latitude: 8.9790, longitude: 38.7570,
		bedrooms: 2, bathrooms: 1, parking: 1,
		status: enums.PropertyStatusReserved, views: 129, daysAgo: 8,
		features: []string{"Balcony", "Shared Parking"},
	},
	{
		key: "akaki-land", brokerKey: "broker-almaz",
		title:        "500 m² Residential Plot in Akaki Kality",
		description:  "Demo listing. Flat, fenced residential plot with road access and utilities nearby, ready for construction.",
		propertyType: enums.PropertyTypeLand, priceEtb: 8900000,
		location: "Akaki Kality", neighborhood: "Akaki Kality",
		areaSqm: 500, latitude: 8.8830, longitude: 38.7890,
		bedrooms: 0, bathrooms: 0, parking: 0,
		status: enums.PropertyStatusAvailable, views: 98, daysAgo: 10,
		features: []string{"Fenced", "Road Access", "Utilities Nearby"},
	},
}

type demoObservation struct {
	key          string
	neighborhood string
	propertyType enums.PropertyType
	priceEtb     int64
	areaSqm      int
	daysAgo      int
}

var demoObservations = []demoObservation{
	{"obs-bole-apt", "Bole", enums.PropertyTypeApartment, 17200000, 140, 20},
	{"obs-bole-apt-2", "Bole", enums.PropertyTypeApartment, 19800000, 155, 6},
	{"obs-cmc-condo", "CMC", enums.PropertyTypeCondominium, 9100000, 88, 15},
	{"obs-ayat-house", "Ayat", enums.PropertyTypeHouse, 22500000, 240, 25},
	{"obs-old-airport-villa", "Old Airport", enums.PropertyTypeVilla, 61000000, 500, 30},
	{"obs-summit-apt", "Summit", enums.PropertyTypeApartment, 6900000, 75, 12},
	{"obs-lebu-condo", "Lebu", enums.PropertyTypeCondominium, 6200000, 56, 9},
	{"obs-megenagna-apt", "Megenagna", enums.PropertyTypeApartment, 10400000, 112, 18},
}

// Run creates any missing demo rows. Safe to call on every startup.
func Run(ctx context.Context, deps Deps) (Result, error) {
	var result Result
	now := time.Now().UTC()

	brokerIDs := make(map[string]uuid.UUID)
	for _, du := range demoUsers {
		id, created, err := ensureUser(ctx, deps, du, now)
		if err != nil {
			return result, err
		}
		if created {
			result.Users++
		}
		if id != uuid.Nil {
			brokerIDs[du.key] = id
			if du.role == enums.UserRoleDelala {
				if err := ensureContact(ctx, deps, du, id, now); err != nil {
					return result, err
				}
			}
		}
	}

	for _, dp := range demoProperties {
		brokerID, ok := brokerIDs[dp.brokerKey]
		if !ok {
			log.Printf("demo seed: skipping property %q (broker %q unavailable)", dp.key, dp.brokerKey)
			continue
		}
		created, backfilled, err := ensureProperty(ctx, deps, dp, brokerID, now)
		if err != nil {
			return result, err
		}
		if created {
			result.Properties++
		}
		if backfilled {
			result.CoordinatesBackfilled++
		}
	}

	for _, dobs := range demoObservations {
		created, err := ensureObservation(ctx, deps, dobs, now)
		if err != nil {
			return result, err
		}
		if created {
			result.Observations++
		}
	}
	return result, nil
}

func ensureUser(ctx context.Context, deps Deps, du demoUser, now time.Time) (uuid.UUID, bool, error) {
	phone, err := valueobjects.NewPhoneNumber(du.phone)
	if err != nil {
		return uuid.Nil, false, fmt.Errorf("demo seed user %q: %w", du.key, err)
	}
	existing, err := deps.Users.FindByPhoneNumber(ctx, phone)
	if err != nil {
		return uuid.Nil, false, fmt.Errorf("demo seed user %q: %w", du.key, err)
	}
	if existing != nil {
		if existing.ID != demoID("user:"+du.key) {
			// A real account already uses the demo phone number; never
			// attach demo data to it or modify it.
			log.Printf("demo seed: phone %s belongs to a non-demo account; skipping demo user %q", du.phone, du.key)
			return uuid.Nil, false, nil
		}
		return existing.ID, false, nil
	}
	email, err := valueobjects.NewEmail(du.email)
	if err != nil {
		return uuid.Nil, false, fmt.Errorf("demo seed user %q: %w", du.key, err)
	}
	hash, err := deps.Hasher.Hash(DemoPassword)
	if err != nil {
		return uuid.Nil, false, fmt.Errorf("demo seed user %q: %w", du.key, err)
	}
	user := &entities.User{
		ID:            demoID("user:" + du.key),
		FullName:      du.name,
		PhoneNumber:   phone,
		Email:         &email,
		PasswordHash:  hash,
		Role:          du.role,
		IsActive:      true,
		EmailVerified: true,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := deps.Users.Save(ctx, user); err != nil {
		return uuid.Nil, false, fmt.Errorf("demo seed user %q: %w", du.key, err)
	}
	return user.ID, true, nil
}

func ensureContact(ctx context.Context, deps Deps, du demoUser, userID uuid.UUID, now time.Time) error {
	existing, err := deps.Contacts.FindByUserID(ctx, userID)
	if err != nil {
		return fmt.Errorf("demo seed contact %q: %w", du.key, err)
	}
	if existing != nil {
		return nil
	}
	uid := userID
	return deps.Contacts.UpsertForUser(ctx, &entities.DelalaContact{
		ID:        demoID("contact:" + du.key),
		UserID:    &uid,
		FullName:  du.name,
		Phone:     du.phone,
		WhatsApp:  du.phone,
		IsPrimary: false,
		CreatedAt: now,
	})
}

func ensureProperty(ctx context.Context, deps Deps, dp demoProperty, brokerID uuid.UUID, now time.Time) (created bool, coordinatesBackfilled bool, err error) {
	id := demoID("property:" + dp.key)
	existing, err := deps.Properties.FindByID(ctx, id)
	if err != nil {
		return false, false, fmt.Errorf("demo seed property %q: %w", dp.key, err)
	}
	if existing == nil {
		createdAt := now.AddDate(0, 0, -dp.daysAgo)
		property := &entities.Property{
			ID:            id,
			BrokerID:      brokerID,
			Title:         dp.title,
			Description:   dp.description,
			PropertyType:  dp.propertyType,
			PriceEtb:      valueobjects.MoneyFromWholeETB(dp.priceEtb),
			Currency:      "ETB",
			Location:      dp.location,
			Neighborhood:  dp.neighborhood,
			City:          "Addis Ababa",
			AreaSqm:       dp.areaSqm,
			Bedrooms:      dp.bedrooms,
			Bathrooms:     dp.bathrooms,
			ParkingSpaces: dp.parking,
			Latitude:      &dp.latitude,
			Longitude:     &dp.longitude,
			Status:        dp.status,
			IsFeatured:    dp.featured,
			Views:         dp.views,
			CreatedAt:     createdAt,
			UpdatedAt:     createdAt,
		}
		if err := deps.Properties.Save(ctx, property); err != nil {
			return false, false, fmt.Errorf("demo seed property %q: %w", dp.key, err)
		}
		created = true
	} else if existing.Latitude == nil && existing.Longitude == nil {
		// Backfill coordinates for a demo listing seeded before they
		// existed, so it appears on the browse map. Only the NULL/NULL
		// case is touched: any coordinates already set (including a
		// user's edit) are left exactly as they are, as is every other
		// field, which Update rewrites with the values just read.
		latitude, longitude := dp.latitude, dp.longitude
		existing.Latitude = &latitude
		existing.Longitude = &longitude
		existing.UpdatedAt = now
		if err := deps.Properties.Update(ctx, existing); err != nil {
			return false, false, fmt.Errorf("demo seed property %q coordinates: %w", dp.key, err)
		}
		coordinatesBackfilled = true
	}
	// Complete a partially-seeded property (e.g. crash mid-seed) without
	// overwriting features/media edited after seeding.
	features, err := deps.Properties.FindFeatures(ctx, id)
	if err != nil {
		return created, coordinatesBackfilled, fmt.Errorf("demo seed property %q features: %w", dp.key, err)
	}
	if len(features) == 0 && len(dp.features) > 0 {
		if err := deps.Properties.ReplaceFeatures(ctx, id, dp.features); err != nil {
			return created, coordinatesBackfilled, fmt.Errorf("demo seed property %q features: %w", dp.key, err)
		}
	}
	media, err := deps.Media.FindByPropertyID(ctx, id)
	if err != nil {
		return created, coordinatesBackfilled, fmt.Errorf("demo seed property %q media: %w", dp.key, err)
	}
	if len(media) == 0 {
		// Gradient placeholder rendered by the frontend; no external
		// photos are hotlinked for demo listings.
		if err := deps.Media.Save(ctx, &entities.PropertyMedia{
			ID:           demoID("media:" + dp.key),
			PropertyID:   id,
			MediaType:    enums.MediaTypeImage,
			MediaURL:     "gradient:" + dp.key,
			DisplayOrder: 0,
			CreatedAt:    now,
		}); err != nil {
			return created, coordinatesBackfilled, fmt.Errorf("demo seed property %q media: %w", dp.key, err)
		}
	}
	return created, coordinatesBackfilled, nil
}

func ensureObservation(ctx context.Context, deps Deps, dobs demoObservation, now time.Time) (bool, error) {
	id := demoID("observation:" + dobs.key)
	existing, err := deps.Observations.FindByID(ctx, id)
	if err != nil {
		return false, fmt.Errorf("demo seed observation %q: %w", dobs.key, err)
	}
	if existing != nil {
		return false, nil
	}
	propertyType := dobs.propertyType
	price := valueobjects.MoneyFromWholeETB(dobs.priceEtb)
	area := dobs.areaSqm
	if err := deps.Observations.Save(ctx, &entities.MarketObservation{
		ID:                id,
		Neighborhood:      dobs.neighborhood,
		PropertyType:      &propertyType,
		PriceEtb:          &price,
		AreaSqm:           &area,
		ObservationDate:   now.AddDate(0, 0, -dobs.daysAgo),
		SourceDescription: "Demo seed observation (SEED_DEMO_DATA)",
		CreatedAt:         now,
	}); err != nil {
		return false, fmt.Errorf("demo seed observation %q: %w", dobs.key, err)
	}
	return true, nil
}
