package services

import (
	"context"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/enums"
	"delala-backend/internal/domain/errors"
	"delala-backend/internal/domain/valueobjects"
	"github.com/google/uuid"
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
	return nil, nil
}

func (m *MockUserRepository) FindByPhoneNumber(ctx context.Context, phone valueobjects.PhoneNumber) (*entities.User, error) {
	for _, user := range m.users {
		if user.PhoneNumber.Value() == phone.Value() && phone.Value() != "" {
			return user, nil
		}
	}
	return nil, nil
}

func (m *MockUserRepository) FindByGoogleSubject(ctx context.Context, subject string) (*entities.User, error) {
	for _, user := range m.users {
		if user.GoogleSubject != nil && *user.GoogleSubject == subject {
			return user, nil
		}
	}
	return nil, nil
}

func (m *MockUserRepository) FindByEmail(ctx context.Context, email valueobjects.Email) (*entities.User, error) {
	for _, user := range m.users {
		if user.Email != nil && user.Email.Value() == email.Value() {
			return user, nil
		}
	}
	return nil, nil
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
	m.users[user.ID.String()] = user
	return nil
}

func (m *MockUserRepository) Update(ctx context.Context, user *entities.User) error {
	m.users[user.ID.String()] = user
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
	user, err := m.FindByPhoneNumber(ctx, phone)
	return user != nil, err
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

func (m *MockAuditLogRepository) FindAll(ctx context.Context, limit, offset int) ([]*entities.AuditLog, error) {
	return m.logs, nil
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
	features   map[uuid.UUID][]string
}

func NewMockPropertyRepository() *MockPropertyRepository {
	return &MockPropertyRepository{
		properties: make(map[uuid.UUID]*entities.Property),
		features:   make(map[uuid.UUID][]string),
	}
}

func (m *MockPropertyRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.Property, error) {
	if prop, ok := m.properties[id]; ok {
		return prop, nil
	}
	return nil, nil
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

func (m *MockPropertyRepository) FindByIDs(ctx context.Context, ids []uuid.UUID) ([]*entities.Property, error) {
	properties := []*entities.Property{}
	for _, id := range ids {
		if property, ok := m.properties[id]; ok {
			properties = append(properties, property)
		}
	}
	return properties, nil
}

func (m *MockPropertyRepository) FindSimilar(ctx context.Context, property *entities.Property, limit int) ([]*entities.Property, error) {
	similar := []*entities.Property{}
	for _, candidate := range m.properties {
		if candidate.ID != property.ID && candidate.Status == enums.PropertyStatusAvailable {
			similar = append(similar, candidate)
			if len(similar) >= limit {
				break
			}
		}
	}
	return similar, nil
}

func (m *MockPropertyRepository) FindFeatures(ctx context.Context, propertyID uuid.UUID) ([]string, error) {
	if features, ok := m.features[propertyID]; ok {
		return features, nil
	}
	return []string{}, nil
}

func (m *MockPropertyRepository) FindFeaturesForProperties(ctx context.Context, propertyIDs []uuid.UUID) (map[uuid.UUID][]string, error) {
	result := make(map[uuid.UUID][]string)
	for _, id := range propertyIDs {
		if features, ok := m.features[id]; ok {
			result[id] = features
		}
	}
	return result, nil
}

func (m *MockPropertyRepository) ReplaceFeatures(ctx context.Context, propertyID uuid.UUID, features []string) error {
	if m.features == nil {
		m.features = make(map[uuid.UUID][]string)
	}
	m.features[propertyID] = features
	return nil
}

func (m *MockPropertyRepository) HasTransactions(ctx context.Context, propertyID uuid.UUID) (bool, error) {
	return false, nil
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

func (m *MockPropertyMediaRepository) FindByPropertyIDs(ctx context.Context, propertyIDs []uuid.UUID) (map[uuid.UUID][]*entities.PropertyMedia, error) {
	result := make(map[uuid.UUID][]*entities.PropertyMedia)
	for _, media := range m.media {
		result[media.PropertyID] = append(result[media.PropertyID], media)
	}
	return result, nil
}

func (m *MockPropertyMediaRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.PropertyMedia, error) {
	if media, ok := m.media[id]; ok {
		return media, nil
	}
	return nil, nil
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
type MockEmailService struct {
	VerificationCodes map[string]string
	ResetCodes        map[string]string
	Sent              []string
}

func NewMockEmailService() *MockEmailService {
	return &MockEmailService{
		VerificationCodes: make(map[string]string),
		ResetCodes:        make(map[string]string),
	}
}

func (m *MockEmailService) SendVerificationEmail(email, code string) error {
	m.VerificationCodes[email] = code
	return nil
}

func (m *MockEmailService) SendPasswordResetEmail(email, code string) error {
	m.ResetCodes[email] = code
	return nil
}

func (m *MockEmailService) SendEmail(to, subject, body string) error {
	m.Sent = append(m.Sent, to+": "+subject)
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

// MockAuthCodeRepository is an in-memory AuthCodeRepository.
type MockAuthCodeRepository struct {
	codes []*entities.AuthCode
}

func NewMockAuthCodeRepository() *MockAuthCodeRepository {
	return &MockAuthCodeRepository{}
}

func (m *MockAuthCodeRepository) Create(ctx context.Context, code *entities.AuthCode) error {
	now := code.CreatedAt
	for _, existing := range m.codes {
		if existing.UserID == code.UserID && existing.Purpose == code.Purpose && existing.UsedAt == nil {
			existing.UsedAt = &now
		}
	}
	m.codes = append(m.codes, code)
	return nil
}

func (m *MockAuthCodeRepository) FindLatestUnused(ctx context.Context, userID uuid.UUID, purpose string) (*entities.AuthCode, error) {
	for i := len(m.codes) - 1; i >= 0; i-- {
		code := m.codes[i]
		if code.UserID == userID && code.Purpose == purpose && code.UsedAt == nil {
			return code, nil
		}
	}
	return nil, nil
}

func (m *MockAuthCodeRepository) FindUnusedByHash(ctx context.Context, purpose, codeHash string) (*entities.AuthCode, error) {
	for i := len(m.codes) - 1; i >= 0; i-- {
		code := m.codes[i]
		if code.Purpose == purpose && code.CodeHash == codeHash && code.UsedAt == nil {
			return code, nil
		}
	}
	return nil, nil
}

func (m *MockAuthCodeRepository) MarkUsed(ctx context.Context, id uuid.UUID) error {
	for _, code := range m.codes {
		if code.ID == id && code.UsedAt == nil {
			now := code.CreatedAt
			code.UsedAt = &now
		}
	}
	return nil
}

func (m *MockAuthCodeRepository) IncrementAttempts(ctx context.Context, id uuid.UUID) error {
	for _, code := range m.codes {
		if code.ID == id {
			code.Attempts++
		}
	}
	return nil
}

// MockRefreshTokenRepository is an in-memory RefreshTokenRepository.
type MockRefreshTokenRepository struct {
	tokens map[string]*entities.RefreshToken
}

func NewMockRefreshTokenRepository() *MockRefreshTokenRepository {
	return &MockRefreshTokenRepository{tokens: make(map[string]*entities.RefreshToken)}
}

func (m *MockRefreshTokenRepository) Save(ctx context.Context, token *entities.RefreshToken) error {
	m.tokens[token.TokenHash] = token
	return nil
}

func (m *MockRefreshTokenRepository) FindByHash(ctx context.Context, tokenHash string) (*entities.RefreshToken, error) {
	if token, ok := m.tokens[tokenHash]; ok {
		return token, nil
	}
	return nil, nil
}

func (m *MockRefreshTokenRepository) Revoke(ctx context.Context, id uuid.UUID) error {
	for _, token := range m.tokens {
		if token.ID == id && token.RevokedAt == nil {
			now := token.CreatedAt
			token.RevokedAt = &now
		}
	}
	return nil
}

func (m *MockRefreshTokenRepository) RevokeAllForUser(ctx context.Context, userID uuid.UUID) error {
	for _, token := range m.tokens {
		if token.UserID == userID && token.RevokedAt == nil {
			now := token.CreatedAt
			token.RevokedAt = &now
		}
	}
	return nil
}

// MockPropertyViewRepository records views.
type MockPropertyViewRepository struct {
	views []*entities.PropertyView
}

func NewMockPropertyViewRepository() *MockPropertyViewRepository {
	return &MockPropertyViewRepository{}
}

func (m *MockPropertyViewRepository) Save(ctx context.Context, view *entities.PropertyView) error {
	m.views = append(m.views, view)
	return nil
}
func (m *MockPropertyViewRepository) CountByPropertyID(ctx context.Context, propertyID uuid.UUID) (int64, error) {
	var count int64
	for _, view := range m.views {
		if view.PropertyID == propertyID {
			count++
		}
	}
	return count, nil
}
func (m *MockPropertyViewRepository) CountUniqueByPropertyID(ctx context.Context, propertyID uuid.UUID) (int64, error) {
	return m.CountByPropertyID(ctx, propertyID)
}
func (m *MockPropertyViewRepository) CountAll(ctx context.Context) (int64, error) {
	return int64(len(m.views)), nil
}
func (m *MockPropertyViewRepository) CountByBrokerID(ctx context.Context, brokerID uuid.UUID) (int64, error) {
	return 0, nil
}
func (m *MockPropertyViewRepository) ViewsByDay(ctx context.Context, days int) ([]dtos.PairStringInt64, error) {
	return []dtos.PairStringInt64{}, nil
}
func (m *MockPropertyViewRepository) ViewsByDayForBroker(ctx context.Context, brokerID uuid.UUID, days int) ([]dtos.PairStringInt64, error) {
	return []dtos.PairStringInt64{}, nil
}
func (m *MockPropertyViewRepository) TopProperties(ctx context.Context, limit int) ([]dtos.TripleStringInt64, error) {
	return []dtos.TripleStringInt64{}, nil
}
func (m *MockPropertyViewRepository) TopPropertiesByBroker(ctx context.Context, brokerID uuid.UUID, limit int) ([]dtos.TripleStringInt64, error) {
	return []dtos.TripleStringInt64{}, nil
}

// MockMediaStorage stores uploads in memory.
type MockMediaStorage struct {
	Files map[string][]byte
}

func NewMockMediaStorage() *MockMediaStorage {
	return &MockMediaStorage{Files: make(map[string][]byte)}
}

func (m *MockMediaStorage) Upload(ctx context.Context, data []byte, ext, contentType string) (string, error) {
	name := uuid.New().String() + ext
	m.Files[name] = data
	return "/uploads/" + name, nil
}
func (m *MockMediaStorage) Delete(ctx context.Context, mediaURL string) error {
	return nil
}
func (m *MockMediaStorage) IsManagedURL(mediaURL string) bool {
	return len(mediaURL) > 9 && mediaURL[:9] == "/uploads/"
}
