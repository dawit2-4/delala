package services

import (
	"context"

	"github.com/google/uuid"
	"delala-backend/internal/application/dtos"
	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/enums"
	"delala-backend/internal/domain/errors"
	"delala-backend/internal/domain/valueobjects"
)

// MockUserRepository is a mock implementation of UserRepository for testing
type MockUserRepository struct {
	users map[string]*entities.User
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users: make(map[string]*entities.User),
	}
}

func (m *MockUserRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.User, error) {
	for _, user := range m.users {
		if user.ID == id {
			return user, nil
		}
	}
	return nil, errors.NewNotFoundError("user not found")
}

func (m *MockUserRepository) FindByPhoneNumber(ctx context.Context, phone valueobjects.PhoneNumber) (*entities.User, error) {
	if user, ok := m.users[phone.Value()]; ok {
		return user, nil
	}
	return nil, errors.NewNotFoundError("user not found")
}

func (m *MockUserRepository) FindByEmail(ctx context.Context, email valueobjects.Email) (*entities.User, error) {
	for _, user := range m.users {
		if user.Email != nil && user.Email.Value() == email.Value() {
			return user, nil
		}
	}
	return nil, errors.NewNotFoundError("user not found")
}

func (m *MockUserRepository) FindByRole(ctx context.Context, role enums.UserRole) ([]*entities.User, error) {
	var users []*entities.User
	for _, user := range m.users {
		if user.Role == role {
			users = append(users, user)
		}
	}
	return users, nil
}

func (m *MockUserRepository) FindAll(ctx context.Context, limit, offset int) ([]*entities.User, error) {
	users := make([]*entities.User, 0, len(m.users))
	count := 0
	for _, user := range m.users {
		if count >= offset {
			users = append(users, user)
			if len(users) >= limit {
				break
			}
		}
		count++
	}
	return users, nil
}

func (m *MockUserRepository) CountByRole(ctx context.Context, role enums.UserRole) (int64, error) {
	var count int64
	for _, user := range m.users {
		if user.Role == role {
			count++
		}
	}
	return count, nil
}

func (m *MockUserRepository) CountAll(ctx context.Context) (int64, error) {
	return int64(len(m.users)), nil
}

func (m *MockUserRepository) Save(ctx context.Context, user *entities.User) error {
	m.users[user.PhoneNumber.Value()] = user
	return nil
}

func (m *MockUserRepository) Update(ctx context.Context, user *entities.User) error {
	m.users[user.PhoneNumber.Value()] = user
	return nil
}

func (m *MockUserRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	for k, user := range m.users {
		if user.ID == id {
			delete(m.users, k)
			return nil
		}
	}
	return errors.NewNotFoundError("user not found")
}

func (m *MockUserRepository) ExistsByPhoneNumber(ctx context.Context, phone valueobjects.PhoneNumber) (bool, error) {
	_, ok := m.users[phone.Value()]
	return ok, nil
}

func (m *MockUserRepository) ExistsByEmail(ctx context.Context, email valueobjects.Email) (bool, error) {
	for _, user := range m.users {
		if user.Email != nil && user.Email.Value() == email.Value() {
			return true, nil
		}
	}
	return false, nil
}

func (m *MockUserRepository) GetRecent(ctx context.Context, limit int) ([]dtos.TripleString, error) {
	return nil, nil
}

// MockAuditLogRepository is a mock implementation of AuditLogRepository for testing
type MockAuditLogRepository struct {
	logs []*entities.AuditLog
}

func NewMockAuditLogRepository() *MockAuditLogRepository {
	return &MockAuditLogRepository{
		logs: make([]*entities.AuditLog, 0),
	}
}

func (m *MockAuditLogRepository) Save(ctx context.Context, log *entities.AuditLog) error {
	m.logs = append(m.logs, log)
	return nil
}

func (m *MockAuditLogRepository) FindByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entities.AuditLog, error) {
	return nil, nil
}

func (m *MockAuditLogRepository) FindByEntity(ctx context.Context, entityType string, entityID uuid.UUID, limit, offset int) ([]*entities.AuditLog, error) {
	return nil, nil
}

func (m *MockAuditLogRepository) GetRegistrationsByDay(ctx context.Context, days int) ([]dtos.PairStringInt64, error) {
	return nil, nil
}

// MockPropertyRepository is a mock implementation of PropertyRepository for testing
type MockPropertyRepository struct {
	properties map[uuid.UUID]*entities.Property
}

func NewMockPropertyRepository() *MockPropertyRepository {
	return &MockPropertyRepository{
		properties: make(map[uuid.UUID]*entities.Property),
	}
}

func (m *MockPropertyRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.Property, error) {
	if prop, ok := m.properties[id]; ok {
		return prop, nil
	}
	return nil, errors.NewNotFoundError("property not found")
}

func (m *MockPropertyRepository) FindAll(ctx context.Context, filters dtos.PropertyFilters, limit, offset int) ([]*entities.Property, error) {
	props := make([]*entities.Property, 0, len(m.properties))
	count := 0
	for _, prop := range m.properties {
		if count >= offset {
			props = append(props, prop)
			if len(props) >= limit {
				break
			}
		}
		count++
	}
	return props, nil
}

func (m *MockPropertyRepository) Count(ctx context.Context, filters dtos.PropertyFilters) (int64, error) {
	return int64(len(m.properties)), nil
}

func (m *MockPropertyRepository) FindByBrokerID(ctx context.Context, brokerID uuid.UUID, filters dtos.PropertyFilters, limit, offset int) ([]*entities.Property, error) {
	props := make([]*entities.Property, 0)
	count := 0
	for _, prop := range m.properties {
		if prop.BrokerID == brokerID {
			if count >= offset {
				props = append(props, prop)
				if len(props) >= limit {
					break
				}
			}
			count++
		}
	}
	return props, nil
}

func (m *MockPropertyRepository) CountByBrokerID(ctx context.Context, brokerID uuid.UUID, filters dtos.PropertyFilters) (int64, error) {
	var count int64
	for _, prop := range m.properties {
		if prop.BrokerID == brokerID {
			count++
		}
	}
	return count, nil
}

func (m *MockPropertyRepository) FindFeatured(ctx context.Context, limit int) ([]*entities.Property, error) {
	props := make([]*entities.Property, 0, limit)
	for _, prop := range m.properties {
		if prop.IsFeatured {
			props = append(props, prop)
			if len(props) >= limit {
				break
			}
		}
	}
	return props, nil
}

func (m *MockPropertyRepository) Save(ctx context.Context, property *entities.Property) error {
	m.properties[property.ID] = property
	return nil
}

func (m *MockPropertyRepository) Update(ctx context.Context, property *entities.Property) error {
	if _, ok := m.properties[property.ID]; !ok {
		return errors.NewNotFoundError("property not found")
	}
	m.properties[property.ID] = property
	return nil
}

func (m *MockPropertyRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	if _, ok := m.properties[id]; !ok {
		return errors.NewNotFoundError("property not found")
	}
	delete(m.properties, id)
	return nil
}

func (m *MockPropertyRepository) IncrementViews(ctx context.Context, id uuid.UUID) error {
	if _, ok := m.properties[id]; ok {
		return nil
	}
	return errors.NewNotFoundError("property not found")
}

func (m *MockPropertyRepository) FindSimilar(ctx context.Context, propertyID, brokerID uuid.UUID, limit int) ([]*entities.Property, error) {
	return nil, nil
}

func (m *MockPropertyRepository) GetPopularityByLocation(ctx context.Context) ([]dtos.PairStringInt64, error) {
	return nil, nil
}

// MockPropertyMediaRepository is a mock implementation of PropertyMediaRepository for testing
type MockPropertyMediaRepository struct {
	media map[uuid.UUID]*entities.PropertyMedia
}

func NewMockPropertyMediaRepository() *MockPropertyMediaRepository {
	return &MockPropertyMediaRepository{
		media: make(map[uuid.UUID]*entities.PropertyMedia),
	}
}

func (m *MockPropertyMediaRepository) FindByPropertyID(ctx context.Context, propertyID uuid.UUID) ([]*entities.PropertyMedia, error) {
	var result []*entities.PropertyMedia
	for _, media := range m.media {
		if media.PropertyID == propertyID {
			result = append(result, media)
		}
	}
	return result, nil
}

func (m *MockPropertyMediaRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.PropertyMedia, error) {
	if media, ok := m.media[id]; ok {
		return media, nil
	}
	return nil, errors.NewNotFoundError("media not found")
}

func (m *MockPropertyMediaRepository) Save(ctx context.Context, media *entities.PropertyMedia) error {
	m.media[media.ID] = media
	return nil
}

func (m *MockPropertyMediaRepository) Update(ctx context.Context, media *entities.PropertyMedia) error {
	if _, ok := m.media[media.ID]; !ok {
		return errors.NewNotFoundError("media not found")
	}
	m.media[media.ID] = media
	return nil
}

func (m *MockPropertyMediaRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	if _, ok := m.media[id]; !ok {
		return errors.NewNotFoundError("media not found")
	}
	delete(m.media, id)
	return nil
}

func (m *MockPropertyMediaRepository) DeleteByPropertyID(ctx context.Context, propertyID uuid.UUID) error {
	for k, media := range m.media {
		if media.PropertyID == propertyID {
			delete(m.media, k)
		}
	}
	return nil
}

func (m *MockPropertyMediaRepository) Reorder(ctx context.Context, propertyID uuid.UUID, mediaIDs []uuid.UUID) error {
	return nil
}

// MockEmailService is a mock implementation of EmailService for testing
type MockEmailService struct{}

func NewMockEmailService() *MockEmailService {
	return &MockEmailService{}
}

func (m *MockEmailService) SendVerificationEmail(email, code string) error {
	return nil
}

func (m *MockEmailService) SendPasswordResetEmail(email, code string) error {
	return nil
}

func (m *MockEmailService) SendWelcomeEmail(email, name string) error {
	return nil
}

// Helper functions
func StringPtr(s string) *string {
	return &s
}

func Int64Ptr(i int64) *int64 {
	return &i
}

func BoolPtr(b bool) *bool {
	return &b
}