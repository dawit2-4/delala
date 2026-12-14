#include <drogon/drogon.h>
#include <memory>
#include <iostream>

#include "infrastructure/config/config.hpp"
#include "infrastructure/database/connection_pool.hpp"
#include "infrastructure/database/migrations.hpp"
#include "infrastructure/security/password_hasher.hpp"
#include "infrastructure/security/jwt_service.hpp"
#include "infrastructure/cloudinary/cloudinary_service.hpp"
#include "infrastructure/repositories/user_repository.hpp"
#include "infrastructure/repositories/property_repository.hpp"
#include "infrastructure/repositories/property_media_repository.hpp"
#include "infrastructure/repositories/favorite_repository.hpp"
#include "infrastructure/repositories/inquiry_repository.hpp"
#include "infrastructure/repositories/property_view_repository.hpp"
#include "infrastructure/repositories/contact_event_repository.hpp"
#include "infrastructure/repositories/market_observation_repository.hpp"
#include "infrastructure/repositories/transaction_repository.hpp"
#include "infrastructure/repositories/audit_log_repository.hpp"
#include "infrastructure/repositories/game_repository.hpp"
#include "infrastructure/repositories/delala_contact_repository.hpp"

#include "application/services/auth_service.hpp"
#include "application/services/property_service.hpp"
#include "application/services/favorite_service.hpp"
#include "application/services/inquiry_service.hpp"
#include "application/services/contact_service.hpp"
#include "application/services/analytics_service.hpp"
#include "application/services/market_insight_service.hpp"
#include "application/services/game_service.hpp"
#include "application/services/admin_service.hpp"

#include "presentation/controllers/auth_controller.hpp"
#include "presentation/controllers/property_controller.hpp"
#include "presentation/controllers/favorite_controller.hpp"
#include "presentation/controllers/inquiry_controller.hpp"
#include "presentation/controllers/contact_controller.hpp"
#include "presentation/controllers/analytics_controller.hpp"
#include "presentation/controllers/market_insight_controller.hpp"
#include "presentation/controllers/game_controller.hpp"
#include "presentation/controllers/admin_controller.hpp"
#include "presentation/controllers/health_controller.hpp"

#include "presentation/middleware/cors_middleware.hpp"
#include "presentation/filters/auth_filter.hpp"
#include "presentation/filters/role_filter.hpp"

using namespace delala;

int main(int argc, char* argv[]) {
    try {
        // Load configuration
        auto config = infrastructure::config::Config::load();

        // Initialize database connection pool
        auto pool = std::make_shared<infrastructure::database::ConnectionPool>(
            config.database.host,
            config.database.port,
            config.database.name,
            config.database.user,
            config.database.password,
            config.database.poolSize
        );

        // Run migrations
        infrastructure::database::Migrations::run(pool);

        // Initialize infrastructure services
        auto passwordHasher = std::make_shared<infrastructure::security::PasswordHasher>();
        auto jwtService = std::make_shared<infrastructure::security::JwtService>(
            config.jwt.secret,
            config.jwt.accessTokenExpiryMinutes,
            config.jwt.refreshTokenExpiryDays
        );
        auto cloudinaryService = std::make_shared<infrastructure::cloudinary::CloudinaryService>(
            config.cloudinary.cloudName,
            config.cloudinary.apiKey,
            config.cloudinary.apiSecret
        );

        // Initialize repositories
        auto userRepository = std::make_shared<infrastructure::repositories::UserRepository>(pool);
        auto propertyRepository = std::make_shared<infrastructure::repositories::PropertyRepository>(pool);
        auto propertyMediaRepository = std::make_shared<infrastructure::repositories::PropertyMediaRepository>(pool);
        auto favoriteRepository = std::make_shared<infrastructure::repositories::FavoriteRepository>(pool);
        auto inquiryRepository = std::make_shared<infrastructure::repositories::InquiryRepository>(pool);
        auto propertyViewRepository = std::make_shared<infrastructure::repositories::PropertyViewRepository>(pool);
        auto contactEventRepository = std::make_shared<infrastructure::repositories::ContactEventRepository>(pool);
        auto marketObservationRepository = std::make_shared<infrastructure::repositories::MarketObservationRepository>(pool);
        auto transactionRepository = std::make_shared<infrastructure::repositories::TransactionRepository>(pool);
        auto auditLogRepository = std::make_shared<infrastructure::repositories::AuditLogRepository>(pool);
        auto gameRepository = std::make_shared<infrastructure::repositories::GameRepository>(pool);
        auto delalaContactRepository = std::make_shared<infrastructure::repositories::DelalaContactRepository>(pool);

        // Initialize application services
        auto authService = std::make_shared<application::services::AuthService>(
            userRepository, passwordHasher, jwtService, auditLogRepository
        );

        auto propertyService = std::make_shared<application::services::PropertyService>(
            propertyRepository, propertyMediaRepository, userRepository, cloudinaryService, auditLogRepository
        );

        auto favoriteService = std::make_shared<application::services::FavoriteService>(
            favoriteRepository, propertyRepository, auditLogRepository
        );

        auto inquiryService = std::make_shared<application::services::InquiryService>(
            inquiryRepository, propertyRepository, userRepository, auditLogRepository
        );

        auto contactService = std::make_shared<application::services::ContactService>(
            contactEventRepository, delalaContactRepository, propertyRepository, userRepository, auditLogRepository
        );

        auto analyticsService = std::make_shared<application::services::AnalyticsService>(
            propertyRepository, propertyViewRepository, inquiryRepository, contactEventRepository,
            transactionRepository, auditLogRepository
        );

        auto marketInsightService = std::make_shared<application::services::MarketInsightService>(
            marketObservationRepository, propertyRepository, auditLogRepository
        );

        auto gameService = std::make_shared<application::services::GameService>(
            gameRepository, propertyRepository, auditLogRepository
        );

        auto adminService = std::make_shared<application::services::AdminService>(
            userRepository, propertyRepository, transactionRepository, auditLogRepository, passwordHasher
        );

        // Initialize controllers
        auto authController = std::make_shared<presentation::controllers::AuthController>(authService);
        auto propertyController = std::make_shared<presentation::controllers::PropertyController>(propertyService);
        auto favoriteController = std::make_shared<presentation::controllers::FavoriteController>(favoriteService);
        auto inquiryController = std::make_shared<presentation::controllers::InquiryController>(inquiryService);
        auto contactController = std::make_shared<presentation::controllers::ContactController>(contactService);
        auto analyticsController = std::make_shared<presentation::controllers::AnalyticsController>(analyticsService);
        auto marketInsightController = std::make_shared<presentation::controllers::MarketInsightController>(marketInsightService);
        auto gameController = std::make_shared<presentation::controllers::GameController>(gameService);
        auto adminController = std::make_shared<presentation::controllers::AdminController>(adminService);
        auto healthController = std::make_shared<presentation::controllers::HealthController>();

        // Register controllers with Drogon
        drogon::app().registerController(authController);
        drogon::app().registerController(propertyController);
        drogon::app().registerController(favoriteController);
        drogon::app().registerController(inquiryController);
        drogon::app().registerController(contactController);
        drogon::app().registerController(analyticsController);
        drogon::app().registerController(marketInsightController);
        drogon::app().registerController(gameController);
        drogon::app().registerController(adminController);
        drogon::app().registerController(healthController);

        // Register global filters (middleware)
        // CORS middleware must be added FIRST to handle preflight requests
        drogon::app().addGlobalFilter(std::make_shared<presentation::middleware::CorsMiddleware>(config.frontendUrl));

        // Note: AuthFilter and RoleFilter are applied per-route via controller macros
        // They are not registered as global filters

        // Configure and run the server
        drogon::app()
            .setThreadNum(config.server.threads)
            .addListener(config.server.host, config.server.port)
            .setLogLevel(static_cast<drogon::LogLevel>(config.server.logLevel))
            .run();

    } catch (const std::exception& e) {
        std::cerr << "Failed to start server: " << e.what() << std::endl;
        return 1;
    }

    return 0;
}