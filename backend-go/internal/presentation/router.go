package presentation

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"delala-backend/internal/application/ports"
	"delala-backend/internal/presentation/handlers"
	"delala-backend/internal/presentation/middleware"
)

// RouterOptions carries deployment configuration for the router.
type RouterOptions struct {
	CORSOrigins []string
	UploadDir   string
	Development bool
}

type Router struct {
	engine *gin.Engine
}

// NewRouter wires middleware and all routes.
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
	options RouterOptions,
) *Router {
	engine := gin.New()
	// Do not trust proxy headers by default: ClientIP is the real peer,
	// which keeps rate limiting honest. Deployments behind a trusted
	// proxy should terminate/forward deliberately.
	_ = engine.SetTrustedProxies(nil)

	engine.Use(gin.Recovery())
	engine.Use(middleware.SecurityHeaders())
	engine.Use(middleware.CORSMiddleware(options.CORSOrigins))
	engine.Use(middleware.BodyLimit())
	if options.Development {
		engine.Use(gin.Logger())
	}

	auth := middleware.AuthMiddleware(jwtService)
	optionalAuth := middleware.OptionalAuthMiddleware(jwtService)
	brokerOrAdmin := middleware.RequireAnyRole("DELALA", "SUPER_ADMIN")
	adminOnly := middleware.RequireRole("SUPER_ADMIN")

	// Rate limits (per IP, in-memory): generous for login/register,
	// strict for code-sending endpoints.
	authLimiter := middleware.NewRateLimiter(20, time.Minute).Middleware()
	codeLimiter := middleware.NewRateLimiter(5, 5*time.Minute).Middleware()

	api := engine.Group("/api/v1")

	// Auth (public, rate-limited)
	authRoutes := api.Group("/auth")
	{
		authRoutes.POST("/register", authLimiter, authHandler.Register)
		authRoutes.POST("/login", authLimiter, authHandler.Login)
		authRoutes.POST("/refresh", authLimiter, authHandler.RefreshTokens)
		authRoutes.POST("/forgot-password", codeLimiter, authHandler.ForgotPassword)
		authRoutes.POST("/reset-password", codeLimiter, authHandler.ResetPassword)
		authRoutes.POST("/verify-email", authLimiter, authHandler.VerifyEmail)
		authRoutes.POST("/resend-verification", codeLimiter, authHandler.ResendVerification)
		authRoutes.GET("/providers", authHandler.Providers)
		authRoutes.GET("/google/start", authLimiter, authHandler.GoogleStart)
		authRoutes.GET("/google/callback", authLimiter, authHandler.GoogleCallback)
		authRoutes.POST("/google/exchange", authLimiter, authHandler.GoogleExchange)
	}
	protectedAuth := api.Group("/auth", auth)
	{
		protectedAuth.POST("/logout", authHandler.Logout)
		protectedAuth.GET("/me", authHandler.GetCurrentUser)
		protectedAuth.POST("/change-password", authHandler.ChangePassword)
	}

	// Properties: public reads (drafts hidden), broker writes.
	// Static segments (/featured, /my, /media) coexist with /:id in Gin;
	// static routes win.
	properties := api.Group("/properties")
	{
		properties.GET("", propertyHandler.List)
		properties.GET("/featured", propertyHandler.GetFeatured)
		properties.GET("/:id", optionalAuth, propertyHandler.GetByID)
		properties.GET("/:id/similar", propertyHandler.GetSimilar)
		properties.POST("/:id/views", optionalAuth, propertyHandler.IncrementViews)
	}
	protectedProperties := api.Group("/properties", auth, brokerOrAdmin)
	{
		protectedProperties.POST("", propertyHandler.Create)
		protectedProperties.GET("/my", propertyHandler.GetMyProperties)
		protectedProperties.PUT("/:id", propertyHandler.Update)
		protectedProperties.PUT("/:id/status", propertyHandler.UpdateStatus)
		protectedProperties.DELETE("/:id", propertyHandler.Delete)
		protectedProperties.POST("/media", propertyHandler.UploadMedia)
		protectedProperties.POST("/media/upload", propertyHandler.UploadMediaFile)
		protectedProperties.DELETE("/:id/media/:mediaId", propertyHandler.DeleteMedia)
		protectedProperties.PUT("/:id/media/:mediaId/primary", propertyHandler.SetPrimaryMedia)
	}

	// Favorites (any authenticated user)
	favorites := api.Group("/favorites", auth)
	{
		favorites.POST("", favoriteHandler.Add)
		favorites.GET("", favoriteHandler.List)
		favorites.GET("/:propertyId/check", favoriteHandler.Check)
		favorites.DELETE("/:propertyId", favoriteHandler.Remove)
	}

	// Inquiries
	inquiries := api.Group("/inquiries", auth)
	{
		inquiries.POST("", inquiryHandler.Submit)
		inquiries.GET("/my", inquiryHandler.ListMyInquiries)
		inquiries.GET("/broker", inquiryHandler.ListForBrokerAll)
		inquiries.GET("/property/:propertyId", inquiryHandler.ListForBroker)
		inquiries.PUT("/:id/status", inquiryHandler.UpdateStatus)
	}

	// Contacts: reveal requires login; events/analytics are broker-facing.
	contacts := api.Group("/contacts")
	{
		contacts.GET("/delalas/:delalaId", auth, contactHandler.GetBrokerContact)
		contacts.POST("/events", auth, contactHandler.RecordContactEvent)
		contacts.GET("/events", auth, brokerOrAdmin, contactHandler.GetBrokerContactEvents)
		contacts.GET("/analytics", auth, brokerOrAdmin, contactHandler.GetContactAnalytics)
	}

	// Analytics
	analytics := api.Group("/analytics", auth)
	{
		analytics.GET("/me", brokerOrAdmin, analyticsHandler.GetMyAnalytics)
		analytics.GET("/properties", brokerOrAdmin, analyticsHandler.GetPropertyAnalytics)
		analytics.GET("/overview", adminOnly, analyticsHandler.GetOverview)
		analytics.GET("/delalas/:delalaId", adminOnly, analyticsHandler.GetDelalaAnalytics)
		analytics.GET("/top-properties", adminOnly, analyticsHandler.GetTopProperties)
	}

	// Market insights: public reads, admin writes.
	marketInsights := api.Group("/market-insights")
	{
		marketInsights.GET("", marketInsightHandler.GetAll)
		marketInsights.GET("/neighborhood-stats", marketInsightHandler.GetNeighborhoodStats)
		marketInsights.GET("/price-trends", marketInsightHandler.GetPriceTrends)
		marketInsights.POST("", auth, adminOnly, marketInsightHandler.Create)
		marketInsights.PUT("/:id", auth, adminOnly, marketInsightHandler.Update)
		marketInsights.DELETE("/:id", auth, adminOnly, marketInsightHandler.Delete)
	}

	// Game (authenticated)
	game := api.Group("/game", auth)
	{
		game.GET("/round", gameHandler.GetCurrentRound)
		game.POST("/guess", gameHandler.SubmitGuess)
		game.GET("/leaderboard", gameHandler.GetLeaderboard)
		game.GET("/history", gameHandler.GetMyHistory)
		game.GET("/rank", gameHandler.GetMyRank)
	}

	// Admin (SUPER_ADMIN)
	admin := api.Group("/admin", auth, adminOnly)
	{
		admin.POST("/delalas", adminHandler.CreateDelala)
		admin.GET("/delalas", adminHandler.ListDelalas)
		admin.PUT("/delalas/:id/activate", adminHandler.ActivateDelala)
		admin.PUT("/delalas/:id/deactivate", adminHandler.DeactivateDelala)
		admin.GET("/customers", adminHandler.ListCustomers)
		admin.GET("/analytics", adminHandler.GetPlatformAnalytics)
		admin.GET("/stats", adminHandler.GetPlatformStats)
		admin.GET("/users", adminHandler.GetAllUsers)
		admin.PUT("/users/:id/role", adminHandler.UpdateUserRole)
		admin.GET("/properties", adminHandler.GetAllProperties)
		admin.PUT("/properties/:id/feature", adminHandler.FeatureProperty)
		admin.DELETE("/properties/:id", adminHandler.DeleteProperty)
		admin.GET("/transactions", adminHandler.GetAllTransactions)
		admin.PUT("/transactions/:id/status", adminHandler.UpdateTransactionStatus)
		admin.GET("/audit-logs", adminHandler.GetAuditLogs)
	}

	// Locally uploaded media (only files, no directory listing).
	engine.GET("/uploads/:filename", serveUpload(options.UploadDir))

	health := func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	}
	engine.GET("/health", health)
	api.GET("/health", health)

	return &Router{engine: engine}
}

func serveUpload(uploadDir string) gin.HandlerFunc {
	if uploadDir == "" {
		uploadDir = "uploads"
	}
	return func(c *gin.Context) {
		filename := c.Param("filename")
		// Bare filename only: no separators, no traversal, no dotfiles.
		if filename == "" || filename != filepath.Base(filename) ||
			strings.Contains(filename, "..") || strings.HasPrefix(filename, ".") {
			c.Status(http.StatusNotFound)
			return
		}
		fullPath := filepath.Join(uploadDir, filename)
		info, err := os.Stat(fullPath)
		if err != nil || info.IsDir() {
			c.Status(http.StatusNotFound)
			return
		}
		c.Header("Cache-Control", "public, max-age=86400")
		c.File(fullPath)
	}
}

func (r *Router) Engine() *gin.Engine {
	return r.engine
}
