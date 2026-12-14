package handlers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/application/ports"
	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/enums"
	"delala-backend/internal/domain/valueobjects"
	"delala-backend/internal/infrastructure/security"
	"delala-backend/internal/presentation"
	"delala-backend/internal/presentation/handlers"
)

type fakeAuthService struct {
	ports.AuthService
}

func (fakeAuthService) Login(ctx context.Context, req dtos.LoginRequest, ip, ua string) (*ports.AuthResult, error) {
	return &ports.AuthResult{
		AccessToken: "a", RefreshToken: "r",
		User: &entities.User{
			ID: uuid.New(), FullName: "User",
			PhoneNumber: valueobjects.MustNewPhoneNumber("+251911223344"),
			Role:        enums.UserRoleCustomer, IsActive: true, CreatedAt: time.Now(),
		},
	}, nil
}

type fakePropertyService struct {
	ports.PropertyService
}

func sampleProperty(status enums.PropertyStatus) *ports.PropertyWithMedia {
	return &ports.PropertyWithMedia{
		Property: &entities.Property{
			ID: uuid.New(), BrokerID: uuid.New(), Title: "House",
			PropertyType: enums.PropertyTypeHouse,
			PriceEtb:     valueobjects.MoneyFromWholeETB(5000000),
			Currency:     "ETB", Neighborhood: "Bole", City: "Addis Ababa",
			Status: status, CreatedAt: time.Now(), UpdatedAt: time.Now(),
		},
		Media: []*entities.PropertyMedia{}, Features: []string{},
	}
}

func (fakePropertyService) List(ctx context.Context, filters dtos.PropertyFilters, page, pageSize int) (*ports.PaginatedResult, error) {
	// Echo the (sanitized) status filter back via total for assertions:
	// -1 means no status filter reached the service.
	total := int64(1)
	if filters.Status != nil && *filters.Status == "INACTIVE" {
		total = -1
	}
	return &ports.PaginatedResult{
		Items: []*ports.PropertyWithMedia{sampleProperty(enums.PropertyStatusAvailable)},
		Total: total, Page: page, PageSize: pageSize,
	}, nil
}

func (fakePropertyService) GetByID(ctx context.Context, id uuid.UUID, viewerID *uuid.UUID, viewerRole string) (*ports.PropertyWithMedia, error) {
	property := sampleProperty(enums.PropertyStatusAvailable)
	property.Property.ID = id
	return property, nil
}

func (fakePropertyService) GetByBrokerID(ctx context.Context, brokerID uuid.UUID, filters dtos.PropertyFilters, page, pageSize int) ([]*ports.PropertyWithMedia, error) {
	return []*ports.PropertyWithMedia{sampleProperty(enums.PropertyStatusInactive)}, nil
}

func (fakePropertyService) CountByBrokerID(ctx context.Context, brokerID uuid.UUID, filters dtos.PropertyFilters) (int64, error) {
	return 1, nil
}

func (fakePropertyService) Create(ctx context.Context, brokerID uuid.UUID, req dtos.CreatePropertyRequest) (*ports.PropertyWithMedia, error) {
	return sampleProperty(enums.PropertyStatusInactive), nil
}

type fakeAdminService struct {
	ports.AdminService
}

func (fakeAdminService) ListDelalas(ctx context.Context) ([]*entities.User, error) {
	return []*entities.User{}, nil
}

type fakeFavoriteService struct{ ports.FavoriteService }
type fakeInquiryService struct{ ports.InquiryService }
type fakeContactService struct{ ports.ContactService }
type fakeAnalyticsService struct{ ports.AnalyticsService }
type fakeMarketService struct{ ports.MarketInsightService }
type fakeGameService struct{ ports.GameService }

func newTestRouter(t *testing.T, uploadDir string) (*gin.Engine, *security.JWTService) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	jwtService := security.NewJWTService("handler-test-secret-value", 15*time.Minute, 7*24*time.Hour)
	router := presentation.NewRouter(
		handlers.NewAuthHandler(fakeAuthService{}),
		handlers.NewPropertyHandler(fakePropertyService{}),
		handlers.NewFavoriteHandler(fakeFavoriteService{}),
		handlers.NewInquiryHandler(fakeInquiryService{}),
		handlers.NewContactHandler(fakeContactService{}),
		handlers.NewAnalyticsHandler(fakeAnalyticsService{}),
		handlers.NewMarketInsightHandler(fakeMarketService{}),
		handlers.NewGameHandler(fakeGameService{}),
		handlers.NewAdminHandler(fakeAdminService{}),
		jwtService,
		presentation.RouterOptions{
			CORSOrigins: []string{"http://localhost:3000"},
			UploadDir:   uploadDir,
		},
	)
	return router.Engine(), jwtService
}

func tokenFor(t *testing.T, jwtService *security.JWTService, role string) string {
	t.Helper()
	token, err := jwtService.GenerateAccessToken(uuid.New(), role)
	require.NoError(t, err)
	return token
}

func doRequest(engine *gin.Engine, method, path, body, token string) *httptest.ResponseRecorder {
	var reader *strings.Reader
	if body != "" {
		reader = strings.NewReader(body)
	} else {
		reader = strings.NewReader("")
	}
	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, req)
	return recorder
}

func TestHandlers_Authz(t *testing.T) {
	engine, jwtService := newTestRouter(t, t.TempDir())
	customer := tokenFor(t, jwtService, "CUSTOMER")
	delala := tokenFor(t, jwtService, "DELALA")
	admin := tokenFor(t, jwtService, "SUPER_ADMIN")

	// Unauthenticated protected routes -> 401.
	assert.Equal(t, http.StatusUnauthorized,
		doRequest(engine, http.MethodGet, "/api/v1/auth/me", "", "").Code)
	assert.Equal(t, http.StatusUnauthorized,
		doRequest(engine, http.MethodGet, "/api/v1/admin/delalas", "", "").Code)
	assert.Equal(t, http.StatusUnauthorized,
		doRequest(engine, http.MethodGet, "/api/v1/contacts/delalas/"+uuid.New().String(), "", "").Code)

	// Customer cannot use admin or broker write routes -> 403.
	assert.Equal(t, http.StatusForbidden,
		doRequest(engine, http.MethodGet, "/api/v1/admin/delalas", "", customer).Code)
	assert.Equal(t, http.StatusForbidden,
		doRequest(engine, http.MethodPost, "/api/v1/properties", `{}`, customer).Code)
	assert.Equal(t, http.StatusForbidden,
		doRequest(engine, http.MethodGet, "/api/v1/analytics/me", "", customer).Code)

	// SUPER_ADMIN reaches admin routes (previously RequireRole("ADMIN")
	// made them unreachable); DELALA can create properties.
	assert.Equal(t, http.StatusOK,
		doRequest(engine, http.MethodGet, "/api/v1/admin/delalas", "", admin).Code)
	createBody := `{"title":"Nice House","description":"A very nice house indeed","propertyType":"HOUSE","priceEtb":5000000,"location":"Bole","neighborhood":"Bole","city":"Addis Ababa","areaSqm":150}`
	assert.Equal(t, http.StatusCreated,
		doRequest(engine, http.MethodPost, "/api/v1/properties", createBody, delala).Code)

	// A refresh token must not work as an access token.
	refresh, _, _, err := jwtService.GenerateRefreshToken(uuid.New())
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized,
		doRequest(engine, http.MethodGet, "/api/v1/auth/me", "", refresh).Code)
}

func TestHandlers_MyPropertiesRouteNotSwallowedByID(t *testing.T) {
	engine, jwtService := newTestRouter(t, t.TempDir())
	delala := tokenFor(t, jwtService, "DELALA")
	recorder := doRequest(engine, http.MethodGet, "/api/v1/properties/my", "", delala)
	require.Equal(t, http.StatusOK, recorder.Code)
	var body struct {
		Items []dtos.PropertyDTO `json:"items"`
		Total int64              `json:"total"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
	require.Len(t, body.Items, 1)
	assert.Equal(t, "INACTIVE", body.Items[0].Status)
	assert.Equal(t, int64(5000000), body.Items[0].PriceEtb) // whole ETB
}

func TestHandlers_PublicListSanitizesStatus(t *testing.T) {
	engine, _ := newTestRouter(t, t.TempDir())
	recorder := doRequest(engine, http.MethodGet, "/api/v1/properties?status=INACTIVE", "", "")
	require.Equal(t, http.StatusOK, recorder.Code)
	var body struct {
		Total int64 `json:"total"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
	assert.NotEqual(t, int64(-1), body.Total, "INACTIVE filter must not reach the service publicly")
}

func TestHandlers_CORSRestrictedToConfiguredOrigins(t *testing.T) {
	engine, _ := newTestRouter(t, t.TempDir())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/properties", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, req)
	assert.Equal(t, "http://localhost:3000", recorder.Header().Get("Access-Control-Allow-Origin"))

	req = httptest.NewRequest(http.MethodGet, "/api/v1/properties", nil)
	req.Header.Set("Origin", "https://evil.example.com")
	recorder = httptest.NewRecorder()
	engine.ServeHTTP(recorder, req)
	assert.Empty(t, recorder.Header().Get("Access-Control-Allow-Origin"))
}

func TestHandlers_AuthRateLimit(t *testing.T) {
	engine, _ := newTestRouter(t, t.TempDir())
	body := `{"phoneNumber":"+251911223344","password":"password123"}`
	var lastCode int
	for i := 0; i < 30; i++ {
		lastCode = doRequest(engine, http.MethodPost, "/api/v1/auth/login", body, "").Code
	}
	assert.Equal(t, http.StatusTooManyRequests, lastCode)
}

func TestHandlers_UploadServingAndTraversal(t *testing.T) {
	uploadDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(uploadDir, "abc123.jpg"), []byte("jpeg-bytes"), 0o644))
	engine, _ := newTestRouter(t, uploadDir)

	recorder := doRequest(engine, http.MethodGet, "/uploads/abc123.jpg", "", "")
	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.Equal(t, "jpeg-bytes", recorder.Body.String())

	for _, path := range []string{"/uploads/..%2fsecret", "/uploads/.hidden", "/uploads/missing.jpg"} {
		recorder := doRequest(engine, http.MethodGet, path, "", "")
		assert.Equal(t, http.StatusNotFound, recorder.Code, path)
	}
}

func TestHandlers_ValidationDetails(t *testing.T) {
	engine, jwtService := newTestRouter(t, t.TempDir())
	delala := tokenFor(t, jwtService, "DELALA")
	recorder := doRequest(engine, http.MethodPost, "/api/v1/properties", `{"title":"x"}`, delala)
	require.Equal(t, http.StatusBadRequest, recorder.Code)
	var body dtos.ErrorResponse
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
	assert.False(t, body.Success)
	require.NotNil(t, body.Details)
	assert.Contains(t, *body.Details, "Title")
}
