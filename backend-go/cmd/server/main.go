package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"delala-backend/internal/application/services"
	"delala-backend/internal/infrastructure/config"
	"delala-backend/internal/infrastructure/database"
	"delala-backend/internal/infrastructure/repositories"
	"delala-backend/internal/infrastructure/security"
	"delala-backend/internal/infrastructure/email"
	"delala-backend/internal/infrastructure/cloudinary"
	"delala-backend/internal/presentation/handlers"
	"delala-backend/internal/presentation"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Set Gin mode
	if cfg.Server.Port == 8080 { // Default to release mode for production-like ports
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize database connection
	db, err := database.NewConnection(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run migrations
	ctx := context.Background()
	if err := database.RunMigrations(ctx, db.Pool); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize security services
	passwordHasher := security.NewPasswordHasher()
	jwtService := security.NewJWTService(cfg.JWT.Secret, cfg.JWT.AccessTokenExpiry, cfg.JWT.RefreshTokenExpiry)

	// Initialize infrastructure services
	emailService := email.NewEmailService()
	cloudinaryService := cloudinary.NewCloudinaryService()

	// Initialize repositories
	userRepo := repositories.NewUserRepository(db.Pool)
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

	// Initialize application services
	authService := services.NewAuthService(
		userRepo,
		passwordHasher,
		jwtService,
		auditLogRepo,
		emailService,
	)

	propertyService := services.NewPropertyService(
		propertyRepo,
		propertyMediaRepo,
		userRepo,
		cloudinaryService,
		auditLogRepo,
	)

	favoriteService := services.NewFavoriteService(
		favoriteRepo,
		propertyRepo,
		auditLogRepo,
	)

	inquiryService := services.NewInquiryService(
		inquiryRepo,
		propertyRepo,
		userRepo,
		auditLogRepo,
		emailService,
	)

	contactService := services.NewContactService(
		contactEventRepo,
		delalaContactRepo,
		userRepo,
		propertyRepo,
		auditLogRepo,
	)

	analyticsService := services.NewAnalyticsService(
		userRepo,
		propertyRepo,
		propertyViewRepo,
		inquiryRepo,
		contactEventRepo,
		auditLogRepo,
	)

	marketInsightService := services.NewMarketInsightService(
		marketObservationRepo,
		auditLogRepo,
	)

	gameService := services.NewGameService(
		gameRepo,
		propertyRepo,
		propertyMediaRepo,
		userRepo,
		auditLogRepo,
	)

	adminService := services.NewAdminService(
		userRepo,
		propertyRepo,
		transactionRepo,
		auditLogRepo,
		passwordHasher,
	)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	propertyHandler := handlers.NewPropertyHandler(propertyService)
	favoriteHandler := handlers.NewFavoriteHandler(favoriteService)
	inquiryHandler := handlers.NewInquiryHandler(inquiryService)
	contactHandler := handlers.NewContactHandler(contactService)
	analyticsHandler := handlers.NewAnalyticsHandler(analyticsService)
	marketInsightHandler := handlers.NewMarketInsightHandler(marketInsightService)
	gameHandler := handlers.NewGameHandler(gameService)
	adminHandler := handlers.NewAdminHandler(adminService)

	// Initialize router
	router := presentation.NewRouter(
		authHandler,
		propertyHandler,
		favoriteHandler,
		inquiryHandler,
		contactHandler,
		analyticsHandler,
		marketInsightHandler,
		gameHandler,
		adminHandler,
		jwtService,
	)

	// Create HTTP server
	server := &http.Server{
		Addr:         ":" + strconv.Itoa(cfg.Server.Port),
		Handler:      router.Engine(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on port %d", cfg.Server.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}