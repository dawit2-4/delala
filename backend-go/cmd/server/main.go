package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"delala-backend/internal/application/services"
	"delala-backend/internal/domain/entities"
	"delala-backend/internal/domain/enums"
	"delala-backend/internal/domain/valueobjects"
	"delala-backend/internal/infrastructure/cloudinary"
	"delala-backend/internal/infrastructure/config"
	"delala-backend/internal/infrastructure/database"
	"delala-backend/internal/infrastructure/email"
	"delala-backend/internal/infrastructure/google"
	"delala-backend/internal/infrastructure/repositories"
	"delala-backend/internal/infrastructure/security"
	"delala-backend/internal/infrastructure/seed"
	"delala-backend/internal/presentation"
	"delala-backend/internal/presentation/handlers"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	db, err := database.NewConnection(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	if err := database.RunMigrations(ctx, db.Pool); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	passwordHasher := security.NewPasswordHasher()
	jwtService := security.NewJWTService(cfg.JWT.Secret, cfg.JWT.AccessTokenExpiry, cfg.JWT.RefreshTokenExpiry)
	emailService := email.NewEmailService(cfg.SMTP, cfg.IsDevelopment())
	storage := cloudinary.NewStorageService(cfg.Cloudinary, cfg.UploadDir, cfg.PublicBaseURL)
	if err := os.MkdirAll(cfg.UploadDir, 0o755); err != nil {
		log.Fatalf("Failed to create upload directory: %v", err)
	}

	userRepo := repositories.NewUserRepository(db.Pool)
	authCodeRepo := repositories.NewAuthCodeRepository(db.Pool)
	refreshRepo := repositories.NewRefreshTokenRepository(db.Pool)
	propertyRepo := repositories.NewPropertyRepository(db.Pool)
	propertyMediaRepo := repositories.NewPropertyMediaRepository(db.Pool)
	propertyViewRepo := repositories.NewPropertyViewRepository(db.Pool)
	favoriteRepo := repositories.NewFavoriteRepository(db.Pool)
	inquiryRepo := repositories.NewInquiryRepository(db.Pool)
	contactEventRepo := repositories.NewContactEventRepository(db.Pool)
	delalaContactRepo := repositories.NewDelalaContactRepository(db.Pool)
	marketObservationRepo := repositories.NewMarketObservationRepository(db.Pool)
	transactionRepo := repositories.NewTransactionRepository(db.Pool)
	auditLogRepo := repositories.NewAuditLogRepository(db.Pool)
	gameRepo := repositories.NewGameRepository(db.Pool)

	seedAdmin(ctx, cfg, userRepo, passwordHasher)
	seedPrimaryContact(ctx, cfg, delalaContactRepo)
	seedDemoData(ctx, cfg, seed.Deps{
		Users:        userRepo,
		Properties:   propertyRepo,
		Media:        propertyMediaRepo,
		Contacts:     delalaContactRepo,
		Observations: marketObservationRepo,
		Hasher:       passwordHasher,
	})

	authService := services.NewAuthService(
		userRepo, authCodeRepo, refreshRepo, passwordHasher, jwtService,
		auditLogRepo, emailService,
		services.AuthServiceOptions{CodePepper: cfg.JWT.Secret, ContactRepo: delalaContactRepo},
	)
	propertyService := services.NewPropertyService(
		propertyRepo, propertyMediaRepo, propertyViewRepo, userRepo, storage, auditLogRepo,
	)
	favoriteService := services.NewFavoriteService(favoriteRepo, propertyRepo, propertyMediaRepo, auditLogRepo)
	inquiryService := services.NewInquiryService(inquiryRepo, propertyRepo, userRepo, auditLogRepo, emailService)
	contactService := services.NewContactService(contactEventRepo, delalaContactRepo, userRepo, propertyRepo, auditLogRepo)
	analyticsService := services.NewAnalyticsService(
		userRepo, propertyRepo, propertyViewRepo, inquiryRepo, contactEventRepo, auditLogRepo,
	)
	marketInsightService := services.NewMarketInsightService(marketObservationRepo, auditLogRepo)
	gameService := services.NewGameService(gameRepo, propertyRepo, propertyMediaRepo, auditLogRepo)
	adminService := services.NewAdminService(
		userRepo, propertyRepo, propertyService, transactionRepo, auditLogRepo,
		refreshRepo, delalaContactRepo, analyticsService, passwordHasher,
	)

	router := presentation.NewRouter(
		handlers.NewAuthHandler(authService, handlers.AuthHandlerOptions{
			GoogleClient:  google.NewClient(cfg.Google),
			FrontendURL:   firstOrigin(cfg.CORSOrigins),
			SecureCookies: cfg.IsProduction(),
		}),
		handlers.NewPropertyHandler(propertyService),
		handlers.NewFavoriteHandler(favoriteService),
		handlers.NewInquiryHandler(inquiryService),
		handlers.NewContactHandler(contactService),
		handlers.NewAnalyticsHandler(analyticsService),
		handlers.NewMarketInsightHandler(marketInsightService),
		handlers.NewGameHandler(gameService),
		handlers.NewAdminHandler(adminService),
		jwtService,
		presentation.RouterOptions{
			CORSOrigins: cfg.CORSOrigins,
			UploadDir:   cfg.UploadDir,
			Development: cfg.IsDevelopment(),
		},
	)

	server := &http.Server{
		Addr:              net.JoinHostPort(cfg.Server.Host, strconv.Itoa(cfg.Server.Port)),
		Handler:           router.Engine(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	go func() {
		log.Printf("Server starting on %s (env=%s)", server.Addr, cfg.AppEnv)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("Server exited")
}

// firstOrigin picks the frontend origin used for Google-login redirects
// (FRONTEND_URL may list several CORS origins; the first is canonical).
func firstOrigin(origins []string) string {
	if len(origins) == 0 {
		return "http://localhost:3000"
	}
	return origins[0]
}

// seedAdmin creates the SUPER_ADMIN account from ADMIN_* env vars when set.
// There is no default admin and no default password: without ADMIN_PHONE and
// ADMIN_PASSWORD nothing is created. An existing account is never modified
// or escalated.
func seedAdmin(ctx context.Context, cfg *config.AppConfig, userRepo *repositories.UserRepository, hasher *security.PasswordHasher) {
	if cfg.Admin.Phone == "" && cfg.Admin.Password == "" {
		return
	}
	if cfg.Admin.Phone == "" || cfg.Admin.Password == "" {
		log.Printf("WARNING: ADMIN_PHONE and ADMIN_PASSWORD must both be set to seed the admin; skipping")
		return
	}
	if len(cfg.Admin.Password) < 12 {
		log.Fatalf("ADMIN_PASSWORD must be at least 12 characters")
	}
	phone, err := valueobjects.NewPhoneNumber(cfg.Admin.Phone)
	if err != nil {
		log.Fatalf("Invalid ADMIN_PHONE: %v", err)
	}
	existing, err := userRepo.FindByPhoneNumber(ctx, phone)
	if err != nil {
		log.Fatalf("Failed to check for existing admin: %v", err)
	}
	if existing != nil {
		if existing.Role != enums.UserRoleSuperAdmin {
			log.Printf("WARNING: ADMIN_PHONE belongs to an existing non-admin account; not modifying it")
		}
		return
	}
	var emailVO *valueobjects.Email
	if strings.TrimSpace(cfg.Admin.Email) != "" {
		parsed, err := valueobjects.NewEmail(cfg.Admin.Email)
		if err != nil {
			log.Fatalf("Invalid ADMIN_EMAIL: %v", err)
		}
		emailVO = &parsed
	}
	passwordHash, err := hasher.Hash(cfg.Admin.Password)
	if err != nil {
		log.Fatalf("Failed to hash admin password: %v", err)
	}
	now := time.Now()
	admin := &entities.User{
		ID:            uuid.New(),
		FullName:      cfg.Admin.FullName,
		PhoneNumber:   phone,
		Email:         emailVO,
		PasswordHash:  passwordHash,
		Role:          enums.UserRoleSuperAdmin,
		IsActive:      true,
		EmailVerified: emailVO != nil,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := userRepo.Save(ctx, admin); err != nil {
		log.Fatalf("Failed to seed admin user: %v", err)
	}
	log.Printf("Seeded SUPER_ADMIN account for %s", phone.Value())
}

// seedDemoData creates demo brokers/listings/insights when SEED_DEMO_DATA
// is enabled. It is off by default and always refused in production:
// demo accounts have a documented shared password.
func seedDemoData(ctx context.Context, cfg *config.AppConfig, deps seed.Deps) {
	if !cfg.SeedDemoData {
		return
	}
	if cfg.IsProduction() {
		log.Printf("WARNING: SEED_DEMO_DATA is set but APP_ENV=production; refusing to seed demo data")
		return
	}
	result, err := seed.Run(ctx, deps)
	if err != nil {
		log.Fatalf("Failed to seed demo data: %v", err)
	}
	log.Printf("Demo seed ready (created %d users, %d properties, %d market observations, backfilled coordinates on %d existing demo listings; other existing demo rows kept)",
		result.Users, result.Properties, result.Observations, result.CoordinatesBackfilled)
}

// seedPrimaryContact creates the platform's primary delala contact from
// BROKER_DEFAULT_* env vars when set and none exists yet.
func seedPrimaryContact(ctx context.Context, cfg *config.AppConfig, contactRepo *repositories.DelalaContactRepository) {
	if strings.TrimSpace(cfg.Broker.DefaultPhone) == "" {
		return
	}
	existing, err := contactRepo.GetPrimary(ctx)
	if err != nil {
		log.Printf("WARNING: failed to check primary contact: %v", err)
		return
	}
	if existing != nil {
		return
	}
	whatsApp := cfg.Broker.DefaultWhatsApp
	if whatsApp == "" {
		whatsApp = cfg.Broker.DefaultPhone
	}
	contact := &entities.DelalaContact{
		ID:        uuid.New(),
		FullName:  cfg.Broker.DefaultFullName,
		Phone:     cfg.Broker.DefaultPhone,
		WhatsApp:  whatsApp,
		IsPrimary: true,
		CreatedAt: time.Now(),
	}
	if err := contactRepo.Save(ctx, contact); err != nil {
		log.Printf("WARNING: failed to seed primary contact: %v", err)
	}
}
