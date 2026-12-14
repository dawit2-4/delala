package presentation

import (
	"github.com/gin-gonic/gin"

	"delala-backend/internal/application/ports"
	"delala-backend/internal/presentation/handlers"
	"delala-backend/internal/presentation/middleware"
)

// Router holds all the route handlers
type Router struct {
	engine          *gin.Engine
	authHandler     *handlers.AuthHandler
	propertyHandler *handlers.PropertyHandler
	favoriteHandler *handlers.FavoriteHandler
	inquiryHandler  *handlers.InquiryHandler
	contactHandler  *handlers.ContactHandler
	analyticsHandler *handlers.AnalyticsHandler
	marketInsightHandler *handlers.MarketInsightHandler
	gameHandler     *handlers.GameHandler
	adminHandler    *handlers.AdminHandler
	jwtService      ports.JWTService
}

// NewRouter creates a new router with all handlers and middleware
func NewRouter(
	authHandler *handlers.AuthHandler,
	propertyHandler *handlers.PropertyHandler,
	favoriteHandler *handlers.FavoriteHandler,
	inquiryHandler *handlers.InquiryHandler,
	contactHandler *handlers.ContactHandler,
	analyticsHandler *handlers.AnalyticsHandler,
	marketInsightHandler *handlers.MarketInsightHandler,
	gameHandler *handlers.GameHandler,
	adminHandler *handlers.AdminHandler,
	jwtService ports.JWTService,
) *Router {
	router := &Router{
		engine:              gin.Default(),
		authHandler:         authHandler,
		propertyHandler:     propertyHandler,
		favoriteHandler:     favoriteHandler,
		inquiryHandler:      inquiryHandler,
		contactHandler:      contactHandler,
		analyticsHandler:    analyticsHandler,
		marketInsightHandler: marketInsightHandler,
		gameHandler:         gameHandler,
		adminHandler:        adminHandler,
		jwtService:          jwtService,
	}

	router.setupMiddleware()
	router.setupRoutes()
	return router
}

func (r *Router) setupMiddleware() {
	// CORS middleware
	r.engine.Use(middleware.DefaultCORSMiddleware())

	// Recovery middleware
	r.engine.Use(gin.Recovery())

	// Logger middleware (optional, can be replaced with structured logger)
	r.engine.Use(gin.Logger())
}

func (r *Router) setupRoutes() {
	api := r.engine.Group("/api/v1")

	// Public auth routes
	auth := api.Group("/auth")
	{
		auth.POST("/register", r.authHandler.Register)
		auth.POST("/login", r.authHandler.Login)
		auth.POST("/refresh", r.authHandler.RefreshTokens)
		auth.POST("/forgot-password", r.authHandler.ForgotPassword)
		auth.POST("/reset-password", r.authHandler.ResetPassword)
		auth.POST("/verify-email", r.authHandler.VerifyEmail)
		auth.POST("/resend-verification", r.authHandler.ResendVerification)
	}

	// Protected auth routes (require authentication)
	protectedAuth := api.Group("/auth")
	protectedAuth.Use(middleware.AuthMiddleware(r.jwtService))
	{
		protectedAuth.POST("/logout", r.authHandler.Logout)
		protectedAuth.GET("/me", r.authHandler.GetCurrentUser)
		protectedAuth.POST("/change-password", r.authHandler.ChangePassword)
	}

	// Property routes (public read, protected write)
	properties := api.Group("/properties")
	{
		// Public routes
		properties.GET("", r.propertyHandler.List)
		properties.GET("/featured", r.propertyHandler.GetFeatured)
		properties.GET("/:id", r.propertyHandler.GetByID)
		properties.GET("/:id/similar", r.propertyHandler.GetSimilar)
		properties.POST("/:id/views", r.propertyHandler.IncrementViews)
	}

	// Protected property routes (require authentication)
	protectedProperties := api.Group("/properties")
	protectedProperties.Use(middleware.AuthMiddleware(r.jwtService))
	{
		protectedProperties.POST("", r.propertyHandler.Create)
		protectedProperties.PUT("/:id", r.propertyHandler.Update)
		protectedProperties.DELETE("/:id", r.propertyHandler.Delete)
		protectedProperties.GET("/my", r.propertyHandler.GetMyProperties)

		// Media routes
		protectedProperties.POST("/media", r.propertyHandler.UploadMedia)
		protectedProperties.DELETE("/:propertyId/media/:mediaId", r.propertyHandler.DeleteMedia)
		protectedProperties.PUT("/:propertyId/media/:mediaId/primary", r.propertyHandler.SetPrimaryMedia)
	}

	// Favorite routes (all protected)
	favorites := api.Group("/favorites")
	favorites.Use(middleware.AuthMiddleware(r.jwtService))
	{
		favorites.POST("", r.favoriteHandler.Add)
		favorites.GET("", r.favoriteHandler.List)
		favorites.GET("/:propertyId/check", r.favoriteHandler.Check)
		favorites.DELETE("/:propertyId", r.favoriteHandler.Remove)
	}

	// Inquiry routes
	inquiries := api.Group("/inquiries")
	{
		// Protected - submit inquiry
		inquiries.POST("", middleware.AuthMiddleware(r.jwtService), r.inquiryHandler.Submit)

		// Protected - my inquiries
		inquiries.GET("/my", middleware.AuthMiddleware(r.jwtService), r.inquiryHandler.ListMyInquiries)

		// Protected (broker) - inquiries for properties
		inquiries.GET("/property/:propertyId", middleware.AuthMiddleware(r.jwtService), r.inquiryHandler.ListForBroker)

		// Protected (broker) - update inquiry status
		inquiries.PUT("/:id/status", middleware.AuthMiddleware(r.jwtService), r.inquiryHandler.UpdateStatus)
	}

	// Contact routes
	contacts := api.Group("/contacts")
	{
		// Public - get broker contact (reveals phone/WhatsApp)
		contacts.GET("/delalas/:delalaId", r.contactHandler.GetBrokerContact)

		// Protected - record contact event
		contacts.POST("/events", middleware.AuthMiddleware(r.jwtService), r.contactHandler.RecordContactEvent)

		// Protected (broker) - get contact events and analytics
		contacts.GET("/events", middleware.AuthMiddleware(r.jwtService), r.contactHandler.GetBrokerContactEvents)
		contacts.GET("/analytics", middleware.AuthMiddleware(r.jwtService), r.contactHandler.GetContactAnalytics)
	}

	// Analytics routes
	analytics := api.Group("/analytics")
	analytics.Use(middleware.AuthMiddleware(r.jwtService))
	{
		// Delala-specific analytics
		analytics.GET("/me", r.analyticsHandler.GetMyAnalytics)
		analytics.GET("/properties", r.analyticsHandler.GetPropertyAnalytics)

		// Admin analytics
		adminAnalytics := analytics.Group("")
		adminAnalytics.Use(middleware.RequireRole("ADMIN"))
		{
			adminAnalytics.GET("/overview", r.analyticsHandler.GetOverview)
			adminAnalytics.GET("/delalas/:delalaId", r.analyticsHandler.GetDelalaAnalytics)
			adminAnalytics.GET("/top-properties", r.analyticsHandler.GetTopProperties)
		}
	}

	// Market insights routes
	marketInsights := api.Group("/market-insights")
	{
		// Public routes
		marketInsights.GET("", r.marketInsightHandler.GetAll)
		marketInsights.GET("/neighborhood-stats", r.marketInsightHandler.GetNeighborhoodStats)
		marketInsights.GET("/price-trends", r.marketInsightHandler.GetPriceTrends)

		// Admin routes
		adminMarket := marketInsights.Group("")
		adminMarket.Use(middleware.AuthMiddleware(r.jwtService), middleware.RequireRole("ADMIN"))
		{
			adminMarket.POST("", r.marketInsightHandler.Create)
			adminMarket.PUT("/:id", r.marketInsightHandler.Update)
			adminMarket.DELETE("/:id", r.marketInsightHandler.Delete)
		}
	}

	// Game routes
	game := api.Group("/game")
	game.Use(middleware.AuthMiddleware(r.jwtService))
	{
		game.GET("/round", r.gameHandler.GetCurrentRound)
		game.POST("/guess", r.gameHandler.SubmitGuess)
		game.GET("/leaderboard", r.gameHandler.GetLeaderboard)
		game.GET("/history", r.gameHandler.GetMyHistory)
		game.GET("/rank", r.gameHandler.GetMyRank)
	}

	// Admin routes (all require ADMIN role)
	admin := api.Group("/admin")
	admin.Use(middleware.AuthMiddleware(r.jwtService), middleware.RequireRole("ADMIN"))
	{
		// Delala management
		admin.POST("/delalas", r.adminHandler.CreateDelala)
		admin.GET("/delalas", r.adminHandler.ListDelalas)
		admin.PUT("/delalas/:id/activate", r.adminHandler.ActivateDelala)
		admin.PUT("/delalas/:id/deactivate", r.adminHandler.DeactivateDelala)

		// Customer management
		admin.GET("/customers", r.adminHandler.ListCustomers)

		// Platform analytics
		admin.GET("/analytics", r.adminHandler.GetPlatformAnalytics)
		admin.GET("/stats", r.adminHandler.GetPlatformStats)

		// User management
		admin.GET("/users", r.adminHandler.GetAllUsers)
		admin.PUT("/users/:id/role", r.adminHandler.UpdateUserRole)

		// Property management
		admin.GET("/properties", r.adminHandler.GetAllProperties)
		admin.PUT("/properties/:id/feature", r.adminHandler.FeatureProperty)
		admin.DELETE("/properties/:id", r.adminHandler.DeleteProperty)

		// Transaction management
		admin.GET("/transactions", r.adminHandler.GetAllTransactions)
		admin.PUT("/transactions/:id/status", r.adminHandler.UpdateTransactionStatus)

		// Audit logs
		admin.GET("/audit-logs", r.adminHandler.GetAuditLogs)
	}

	// Health check endpoint
	r.engine.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
}

// Engine returns the underlying gin engine
func (r *Router) Engine() *gin.Engine {
	return r.engine
}