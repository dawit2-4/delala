#include <gtest/gtest.h>
#include <memory>
#include <string>

#include "infrastructure/config/config.hpp"
#include "infrastructure/database/connection_pool.hpp"
#include "infrastructure/security/password_hasher.hpp"
#include "infrastructure/security/jwt_service.hpp"
#include "infrastructure/cloudinary/cloudinary_service.hpp"
#include "infrastructure/repositories/user_repository.hpp"
#include "infrastructure/repositories/property_repository.hpp"
#include "infrastructure/repositories/property_media_repository.hpp"
#include "infrastructure/repositories/audit_log_repository.hpp"
#include "application/services/auth_service.hpp"
#include "application/services/property_service.hpp"
#include "domain/entities.hpp"
#include "domain/value_objects.hpp"

using namespace delala;

class PropertyServiceTest : public ::testing::Test {
protected:
    void SetUp() override {
        config_ = infrastructure::config::Config{
            .database = {
                .host = "localhost",
                .port = 5432,
                .name = "delala_test",
                .user = "delala_user",
                .password = "delala_password",
                .poolSize = 2
            },
            .jwt = {
                .secret = "test-secret-key-for-testing-only",
                .accessTokenExpiryMinutes = 15,
                .refreshTokenExpiryDays = 7
            },
            .cloudinary = {
                .cloudName = "test",
                .apiKey = "test",
                .apiSecret = "test"
            },
            .server = {
                .host = "0.0.0.0",
                .port = 8080,
                .threads = 1,
                .logLevel = 0
            }
        };

        pool_ = std::make_shared<infrastructure::database::ConnectionPool>(
            config_.database.host,
            config_.database.port,
            config_.database.name,
            config_.database.user,
            config_.database.password,
            config_.database.poolSize
        );

        infrastructure::database::Migrations::run(pool_);

        passwordHasher_ = std::make_shared<infrastructure::security::PasswordHasher>();
        jwtService_ = std::make_shared<infrastructure::security::JwtService>(
            config_.jwt.secret,
            config_.jwt.accessTokenExpiryMinutes,
            config_.jwt.refreshTokenExpiryDays
        );
        userRepository_ = std::make_shared<infrastructure::repositories::UserRepository>(pool_);
        propertyRepository_ = std::make_shared<infrastructure::repositories::PropertyRepository>(pool_);
        propertyMediaRepository_ = std::make_shared<infrastructure::repositories::PropertyMediaRepository>(pool_);
        auditLogRepository_ = std::make_shared<infrastructure::repositories::AuditLogRepository>(pool_);
        cloudinaryService_ = std::make_shared<infrastructure::cloudinary::CloudinaryService>(
            config_.cloudinary.cloudName,
            config_.cloudinary.apiKey,
            config_.cloudinary.apiSecret
        );

        authService_ = std::make_shared<application::services::AuthService>(
            userRepository_, passwordHasher_, jwtService_, auditLogRepository_
        );

        propertyService_ = std::make_shared<application::services::PropertyService>(
            propertyRepository_, propertyMediaRepository_, userRepository_, cloudinaryService_, auditLogRepository_
        );

        // Create a test delala user
        application::dtos::RegisterRequest delalaRequest{
            .email = "delala@test.com",
            .password = "SecurePass123",
            .fullName = "Test Delala",
            .role = domain::UserRole::DELALA
        };
        delalaResult_ = authService_->registerUser(delalaRequest);
        ASSERT_TRUE(delalaResult_.has_value());
    }

    void TearDown() override {
        auto conn = pool_->acquire();
        auto tx = std::make_unique<pqxx::work>(*conn);
        tx->exec("TRUNCATE TABLE users, properties, property_media, audit_logs, refresh_tokens CASCADE");
        tx->commit();
    }

    infrastructure::config::Config config_;
    std::shared_ptr<infrastructure::database::ConnectionPool> pool_;
    std::shared_ptr<infrastructure::security::PasswordHasher> passwordHasher_;
    std::shared_ptr<infrastructure::security::JwtService> jwtService_;
    std::shared_ptr<infrastructure::repositories::UserRepository> userRepository_;
    std::shared_ptr<infrastructure::repositories::PropertyRepository> propertyRepository_;
    std::shared_ptr<infrastructure::repositories::PropertyMediaRepository> propertyMediaRepository_;
    std::shared_ptr<infrastructure::repositories::AuditLogRepository> auditLogRepository_;
    std::shared_ptr<infrastructure::cloudinary::CloudinaryService> cloudinaryService_;
    std::shared_ptr<application::services::AuthService> authService_;
    std::shared_ptr<application::services::PropertyService> propertyService_;
    std::optional<application::dtos::UserResponse> delalaResult_;
};

TEST_F(PropertyServiceTest, CreateProperty_Success) {
    application::dtos::CreatePropertyRequest request{
        .title = "Beautiful Apartment in Bole",
        .description = "A lovely 3-bedroom apartment in the heart of Bole",
        .propertyType = domain::PropertyType::APARTMENT,
        .listingType = domain::ListingType::FOR_SALE,
        .priceCents = 150000000, // 1,500,000 ETB
        .address = "Bole Road, Near Edna Mall",
        .city = "Addis Ababa",
        .subcity = "Bole",
        .woreda = "Bole 01",
        .bedrooms = 3,
        .bathrooms = 2,
        .areaSqm = 150.5,
        .floorNumber = 3,
        .totalFloors = 5,
        .yearBuilt = 2020,
        .hasParking = true,
        .hasElevator = true,
        .hasGenerator = false,
        .hasWaterTank = true,
        .hasInternet = true,
        .hasSecurity = true
    };

    auto result = propertyService_->createProperty(delalaResult_->id, request);

    ASSERT_TRUE(result.has_value());
    EXPECT_EQ(result->title, "Beautiful Apartment in Bole");
    EXPECT_EQ(result->priceCents, 150000000);
    EXPECT_EQ(result->status, domain::PropertyStatus::DRAFT);
    EXPECT_EQ(result->delalaId, delalaResult_->id);
    EXPECT_FALSE(result->id.isNil());
}

TEST_F(PropertyServiceTest, CreateProperty_InvalidPrice_Fails) {
    application::dtos::CreatePropertyRequest request{
        .title = "Invalid Price Property",
        .description = "Test",
        .propertyType = domain::PropertyType::APARTMENT,
        .listingType = domain::ListingType::FOR_SALE,
        .priceCents = -1000, // Negative price
        .address = "Test Address",
        .city = "Addis Ababa"
    };

    auto result = propertyService_->createProperty(delalaResult_->id, request);
    EXPECT_FALSE(result.has_value());
    EXPECT_EQ(result.error().code, "VALIDATION_ERROR");
}

TEST_F(PropertyServiceTest, CreateProperty_UnauthorizedUser_Fails) {
    // Create a customer user
    application::dtos::RegisterRequest customerRequest{
        .email = "customer@test.com",
        .password = "SecurePass123",
        .fullName = "Test Customer",
        .role = domain::UserRole::CUSTOMER
    };
    auto customerResult = authService_->registerUser(customerRequest);
    ASSERT_TRUE(customerResult.has_value());

    application::dtos::CreatePropertyRequest request{
        .title = "Unauthorized Property",
        .description = "Test",
        .propertyType = domain::PropertyType::APARTMENT,
        .listingType = domain::ListingType::FOR_SALE,
        .priceCents = 100000000,
        .address = "Test Address",
        .city = "Addis Ababa"
    };

    auto result = propertyService_->createProperty(customerResult->id, request);
    EXPECT_FALSE(result.has_value());
    EXPECT_EQ(result.error().code, "UNAUTHORIZED");
}

TEST_F(PropertyServiceTest, GetPropertyById_Success) {
    application::dtos::CreatePropertyRequest request{
        .title = "Get By ID Property",
        .description = "Test",
        .propertyType = domain::PropertyType::HOUSE,
        .listingType = domain::ListingType::FOR_RENT,
        .priceCents = 5000000, // 50,000 ETB/month
        .address = "Test Address",
        .city = "Addis Ababa"
    };
    auto createResult = propertyService_->createProperty(delalaResult_->id, request);
    ASSERT_TRUE(createResult.has_value());

    auto result = propertyService_->getPropertyById(createResult->id);

    ASSERT_TRUE(result.has_value());
    EXPECT_EQ(result->id, createResult->id);
    EXPECT_EQ(result->title, "Get By ID Property");
    EXPECT_EQ(result->listingType, domain::ListingType::FOR_RENT);
}

TEST_F(PropertyServiceTest, GetPropertyById_NotFound) {
    boost::uuids::random_generator gen;
    boost::uuids::uuid nonExistentId = gen();

    auto result = propertyService_->getPropertyById(nonExistentId);
    EXPECT_FALSE(result.has_value());
    EXPECT_EQ(result.error().code, "NOT_FOUND");
}

TEST_F(PropertyServiceTest, UpdateProperty_Success) {
    application::dtos::CreatePropertyRequest request{
        .title = "Original Title",
        .description = "Original description",
        .propertyType = domain::PropertyType::APARTMENT,
        .listingType = domain::ListingType::FOR_SALE,
        .priceCents = 100000000,
        .address = "Original Address",
        .city = "Addis Ababa"
    };
    auto createResult = propertyService_->createProperty(delalaResult_->id, request);
    ASSERT_TRUE(createResult.has_value());

    application::dtos::UpdatePropertyRequest updateRequest{
        .title = "Updated Title",
        .description = "Updated description",
        .priceCents = 120000000
    };

    auto result = propertyService_->updateProperty(delalaResult_->id, createResult->id, updateRequest);

    ASSERT_TRUE(result.has_value());
    EXPECT_EQ(result->title, "Updated Title");
    EXPECT_EQ(result->description, "Updated description");
    EXPECT_EQ(result->priceCents, 120000000);
    EXPECT_EQ(result->address, "Original Address"); // Unchanged
}

TEST_F(PropertyServiceTest, UpdateProperty_NotOwner_Fails) {
    // Create another delala
    application::dtos::RegisterRequest otherDelalaRequest{
        .email = "other@test.com",
        .password = "SecurePass123",
        .fullName = "Other Delala",
        .role = domain::UserRole::DELALA
    };
    auto otherDelalaResult = authService_->registerUser(otherDelalaRequest);
    ASSERT_TRUE(otherDelalaResult.has_value());

    application::dtos::CreatePropertyRequest request{
        .title = "Other's Property",
        .description = "Test",
        .propertyType = domain::PropertyType::APARTMENT,
        .listingType = domain::ListingType::FOR_SALE,
        .priceCents = 100000000,
        .address = "Test Address",
        .city = "Addis Ababa"
    };
    auto createResult = propertyService_->createProperty(otherDelalaResult->id, request);
    ASSERT_TRUE(createResult.has_value());

    application::dtos::UpdatePropertyRequest updateRequest{
        .title = "Hacked Title"
    };

    auto result = propertyService_->updateProperty(delalaResult_->id, createResult->id, updateRequest);
    EXPECT_FALSE(result.has_value());
    EXPECT_EQ(result.error().code, "FORBIDDEN");
}

TEST_F(PropertyServiceTest, DeleteProperty_Success) {
    application::dtos::CreatePropertyRequest request{
        .title = "To Delete",
        .description = "Test",
        .propertyType = domain::PropertyType::LAND,
        .listingType = domain::ListingType::FOR_SALE,
        .priceCents = 200000000,
        .address = "Test Address",
        .city = "Addis Ababa"
    };
    auto createResult = propertyService_->createProperty(delalaResult_->id, request);
    ASSERT_TRUE(createResult.has_value());

    auto result = propertyService_->deleteProperty(delalaResult_->id, createResult->id);
    ASSERT_TRUE(result.has_value());

    // Verify property is deleted
    auto getResult = propertyService_->getPropertyById(createResult->id);
    EXPECT_FALSE(getResult.has_value());
}

TEST_F(PropertyServiceTest, ListProperties_WithFilters) {
    // Create multiple properties
    for (int i = 0; i < 5; ++i) {
        application::dtos::CreatePropertyRequest request{
            .title = "Property " + std::to_string(i),
            .description = "Test",
            .propertyType = i % 2 == 0 ? domain::PropertyType::APARTMENT : domain::PropertyType::HOUSE,
            .listingType = domain::ListingType::FOR_SALE,
            .priceCents = 100000000 + i * 10000000,
            .address = "Address " + std::to_string(i),
            .city = "Addis Ababa"
        };
        propertyService_->createProperty(delalaResult_->id, request);
    }

    // Submit one for approval
    auto allProps = propertyService_->listProperties(application::dtos::PropertyFilter{}, 1, 10);
    ASSERT_TRUE(allProps.has_value());

    if (!allProps->items.empty()) {
        auto firstProp = allProps->items[0];
        propertyService_->submitForApproval(delalaResult_->id, firstProp.id);
    }

    // Filter by property type
    application::dtos::PropertyFilter filter;
    filter.propertyType = domain::PropertyType::APARTMENT;
    filter.status = domain::PropertyStatus::DRAFT;

    auto result = propertyService_->listProperties(filter, 1, 10);
    ASSERT_TRUE(result.has_value());

    for (const auto& prop : result->items) {
        EXPECT_EQ(prop.propertyType, domain::PropertyType::APARTMENT);
        EXPECT_EQ(prop.status, domain::PropertyStatus::DRAFT);
    }
}

TEST_F(PropertyServiceTest, SubmitForApproval_Success) {
    application::dtos::CreatePropertyRequest request{
        .title = "Ready for Approval",
        .description = "Test",
        .propertyType = domain::PropertyType::APARTMENT,
        .listingType = domain::ListingType::FOR_SALE,
        .priceCents = 100000000,
        .address = "Test Address",
        .city = "Addis Ababa"
    };
    auto createResult = propertyService_->createProperty(delalaResult_->id, request);
    ASSERT_TRUE(createResult.has_value());

    auto result = propertyService_->submitForApproval(delalaResult_->id, createResult->id);
    ASSERT_TRUE(result.has_value());
    EXPECT_EQ(result->status, domain::PropertyStatus::PENDING_APPROVAL);
}

TEST_F(PropertyServiceTest, AddMedia_Success) {
    application::dtos::CreatePropertyRequest request{
        .title = "Property with Media",
        .description = "Test",
        .propertyType = domain::PropertyType::APARTMENT,
        .listingType = domain::ListingType::FOR_SALE,
        .priceCents = 100000000,
        .address = "Test Address",
        .city = "Addis Ababa"
    };
    auto createResult = propertyService_->createProperty(delalaResult_->id, request);
    ASSERT_TRUE(createResult.has_value());

    application::dtos::AddMediaRequest mediaRequest{
        .mediaType = domain::MediaType::IMAGE,
        .url = "https://example.com/image.jpg",
        .isPrimary = true
    };

    auto result = propertyService_->addMedia(delalaResult_->id, createResult->id, mediaRequest);
    ASSERT_TRUE(result.has_value());
    EXPECT_EQ(result->mediaType, domain::MediaType::IMAGE);
    EXPECT_EQ(result->url, "https://example.com/image.jpg");
    EXPECT_TRUE(result->isPrimary);
}

TEST_F(PropertyServiceTest, GetPropertyMedia_Success) {
    application::dtos::CreatePropertyRequest request{
        .title = "Property for Media",
        .description = "Test",
        .propertyType = domain::PropertyType::APARTMENT,
        .listingType = domain::ListingType::FOR_SALE,
        .priceCents = 100000000,
        .address = "Test Address",
        .city = "Addis Ababa"
    };
    auto createResult = propertyService_->createProperty(delalaResult_->id, request);
    ASSERT_TRUE(createResult.has_value());

    // Add multiple media
    propertyService_->addMedia(delalaResult_->id, createResult->id,
        application::dtos::AddMediaRequest{.mediaType = domain::MediaType::IMAGE, .url = "https://example.com/1.jpg", .isPrimary = true});
    propertyService_->addMedia(delalaResult_->id, createResult->id,
        application::dtos::AddMediaRequest{.mediaType = domain::MediaType::IMAGE, .url = "https://example.com/2.jpg", .isPrimary = false});
    propertyService_->addMedia(delalaResult_->id, createResult->id,
        application::dtos::AddMediaRequest{.mediaType = domain::MediaType::VIDEO, .url = "https://example.com/video.mp4", .isPrimary = false});

    auto result = propertyService_->getPropertyMedia(createResult->id);
    ASSERT_TRUE(result.has_value());
    EXPECT_EQ(result->size(), 3);
}