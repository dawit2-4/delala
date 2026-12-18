package seed

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/enums"
	"delala-backend/internal/domain/valueobjects"
)

type fakeUsers struct{ byPhone map[string]*entities.User }

func (f *fakeUsers) FindByPhoneNumber(_ context.Context, phone valueobjects.PhoneNumber) (*entities.User, error) {
	return f.byPhone[phone.Value()], nil
}
func (f *fakeUsers) Save(_ context.Context, user *entities.User) error {
	f.byPhone[user.PhoneNumber.Value()] = user
	return nil
}

type fakeProperties struct {
	byID     map[uuid.UUID]*entities.Property
	features map[uuid.UUID][]string
	updates  int
}

func (f *fakeProperties) FindByID(_ context.Context, id uuid.UUID) (*entities.Property, error) {
	return f.byID[id], nil
}
func (f *fakeProperties) Save(_ context.Context, p *entities.Property) error {
	f.byID[p.ID] = p
	return nil
}
func (f *fakeProperties) Update(_ context.Context, p *entities.Property) error {
	f.updates++
	f.byID[p.ID] = p
	return nil
}
func (f *fakeProperties) FindFeatures(_ context.Context, id uuid.UUID) ([]string, error) {
	return f.features[id], nil
}
func (f *fakeProperties) ReplaceFeatures(_ context.Context, id uuid.UUID, features []string) error {
	f.features[id] = features
	return nil
}

type fakeMedia struct {
	byProperty map[uuid.UUID][]*entities.PropertyMedia
}

func (f *fakeMedia) FindByPropertyID(_ context.Context, id uuid.UUID) ([]*entities.PropertyMedia, error) {
	return f.byProperty[id], nil
}
func (f *fakeMedia) Save(_ context.Context, m *entities.PropertyMedia) error {
	f.byProperty[m.PropertyID] = append(f.byProperty[m.PropertyID], m)
	return nil
}

type fakeContacts struct {
	byUser map[uuid.UUID]*entities.DelalaContact
}

func (f *fakeContacts) FindByUserID(_ context.Context, id uuid.UUID) (*entities.DelalaContact, error) {
	return f.byUser[id], nil
}
func (f *fakeContacts) UpsertForUser(_ context.Context, c *entities.DelalaContact) error {
	f.byUser[*c.UserID] = c
	return nil
}

type fakeObservations struct {
	byID map[uuid.UUID]*entities.MarketObservation
}

func (f *fakeObservations) FindByID(_ context.Context, id uuid.UUID) (*entities.MarketObservation, error) {
	return f.byID[id], nil
}
func (f *fakeObservations) Save(_ context.Context, o *entities.MarketObservation) error {
	f.byID[o.ID] = o
	return nil
}

type fakeHasher struct{}

func (fakeHasher) Hash(password string) (string, error) { return "hashed:" + password, nil }

func newFakes() (Deps, *fakeUsers, *fakeProperties, *fakeMedia, *fakeObservations) {
	users := &fakeUsers{byPhone: map[string]*entities.User{}}
	props := &fakeProperties{byID: map[uuid.UUID]*entities.Property{}, features: map[uuid.UUID][]string{}}
	media := &fakeMedia{byProperty: map[uuid.UUID][]*entities.PropertyMedia{}}
	obs := &fakeObservations{byID: map[uuid.UUID]*entities.MarketObservation{}}
	deps := Deps{
		Users:        users,
		Properties:   props,
		Media:        media,
		Contacts:     &fakeContacts{byUser: map[uuid.UUID]*entities.DelalaContact{}},
		Observations: obs,
		Hasher:       fakeHasher{},
	}
	return deps, users, props, media, obs
}

func TestRunSeedsAndIsIdempotent(t *testing.T) {
	deps, users, props, media, obs := newFakes()
	ctx := context.Background()

	first, err := Run(ctx, deps)
	if err != nil {
		t.Fatalf("first run: %v", err)
	}
	if first.Users != len(demoUsers) || first.Properties != len(demoProperties) || first.Observations != len(demoObservations) {
		t.Fatalf("first run created %+v, want %d/%d/%d", first, len(demoUsers), len(demoProperties), len(demoObservations))
	}

	available, featured := 0, 0
	for _, p := range props.byID {
		if p.Status == enums.PropertyStatusAvailable {
			available++
			if p.IsFeatured {
				featured++
			}
		}
		if len(props.features[p.ID]) == 0 {
			t.Errorf("property %q has no features", p.Title)
		}
		if len(media.byProperty[p.ID]) == 0 {
			t.Errorf("property %q has no media", p.Title)
		}
		if p.Latitude == nil || p.Longitude == nil {
			t.Errorf("property %q has no coordinates, so it would not appear on the browse map", p.Title)
		} else if *p.Latitude < 8.8 || *p.Latitude > 9.1 || *p.Longitude < 38.65 || *p.Longitude > 38.95 {
			t.Errorf("property %q coordinates (%v, %v) are outside Addis Ababa", p.Title, *p.Latitude, *p.Longitude)
		}
	}
	if available == 0 {
		t.Fatal("seed must include AVAILABLE properties so the game can start a round")
	}
	if featured == 0 {
		t.Fatal("seed must include at least one featured AVAILABLE property")
	}

	second, err := Run(ctx, deps)
	if err != nil {
		t.Fatalf("second run: %v", err)
	}
	if second != (Result{}) {
		t.Fatalf("second run created %+v, want nothing (idempotent)", second)
	}
	if props.updates != 0 {
		t.Fatalf("second run updated %d properties, want 0 (coordinates already set)", props.updates)
	}
	if len(users.byPhone) != len(demoUsers) || len(props.byID) != len(demoProperties) || len(obs.byID) != len(demoObservations) {
		t.Fatal("row counts changed on re-run")
	}
}

func TestRunSkipsPhoneOwnedByRealAccount(t *testing.T) {
	deps, users, props, _, _ := newFakes()
	phone := valueobjects.MustNewPhoneNumber(demoUsers[0].phone)
	users.byPhone[phone.Value()] = &entities.User{
		ID: uuid.New(), FullName: "Real Person", PhoneNumber: phone,
		Role: enums.UserRoleCustomer, IsActive: true,
	}

	result, err := Run(context.Background(), deps)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if result.Users != len(demoUsers)-1 {
		t.Fatalf("created %d users, want %d (real account untouched)", result.Users, len(demoUsers)-1)
	}
	for _, p := range props.byID {
		if p.BrokerID == users.byPhone[phone.Value()].ID {
			t.Fatal("demo property attached to a real account")
		}
	}
}

// Listings seeded before coordinates existed have NULL latitude/longitude.
// A re-run must backfill exactly those, never overwrite coordinates (or
// other edits) already present, and then be a no-op again.
func TestRunBackfillsNullCoordinatesOnly(t *testing.T) {
	deps, _, props, _, _ := newFakes()
	ctx := context.Background()
	if _, err := Run(ctx, deps); err != nil {
		t.Fatalf("first run: %v", err)
	}

	// Simulate a pre-coordinates seed for two listings, and a user edit
	// (custom coordinates + retitle) on a third.
	var nulled []*entities.Property
	var edited *entities.Property
	for _, dp := range demoProperties {
		p := props.byID[demoID("property:"+dp.key)]
		switch {
		case len(nulled) < 2:
			p.Latitude, p.Longitude = nil, nil
			nulled = append(nulled, p)
		case edited == nil:
			lat, lng := 9.0, 38.75
			p.Latitude, p.Longitude = &lat, &lng
			p.Title = "Edited by user"
			edited = p
		}
	}

	result, err := Run(ctx, deps)
	if err != nil {
		t.Fatalf("backfill run: %v", err)
	}
	if result.Properties != 0 || result.CoordinatesBackfilled != len(nulled) {
		t.Fatalf("backfill run = %+v, want 0 created and %d coordinates backfilled", result, len(nulled))
	}
	if props.updates != len(nulled) {
		t.Fatalf("backfill run updated %d properties, want %d", props.updates, len(nulled))
	}
	for _, p := range nulled {
		if p.Latitude == nil || p.Longitude == nil {
			t.Errorf("property %q still has no coordinates after backfill", p.Title)
		}
	}
	if *edited.Latitude != 9.0 || *edited.Longitude != 38.75 || edited.Title != "Edited by user" {
		t.Fatalf("user-edited property was overwritten: %+v", edited)
	}

	third, err := Run(ctx, deps)
	if err != nil {
		t.Fatalf("third run: %v", err)
	}
	if third != (Result{}) || props.updates != len(nulled) {
		t.Fatalf("third run = %+v with %d total updates, want a no-op", third, props.updates)
	}
}

// Every demo listing needs its own plausible Addis Ababa pin.
func TestDemoPropertyCoordinatesAreDistinctAndInAddisAbaba(t *testing.T) {
	seen := map[[2]float64]string{}
	for _, dp := range demoProperties {
		if dp.latitude < 8.8 || dp.latitude > 9.1 || dp.longitude < 38.65 || dp.longitude > 38.95 {
			t.Errorf("%q coordinates (%v, %v) are outside Addis Ababa", dp.key, dp.latitude, dp.longitude)
		}
		key := [2]float64{dp.latitude, dp.longitude}
		if other, dup := seen[key]; dup {
			t.Errorf("%q shares coordinates with %q", dp.key, other)
		}
		seen[key] = dp.key
	}
}
