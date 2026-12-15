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
}

func (f *fakeProperties) FindByID(_ context.Context, id uuid.UUID) (*entities.Property, error) {
	return f.byID[id], nil
}
func (f *fakeProperties) Save(_ context.Context, p *entities.Property) error {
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
