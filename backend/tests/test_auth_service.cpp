#include <gtest/gtest.h>
#include <memory>
#include <string>

#include "infrastructure/config/config.hpp"
#include "infrastructure/database/connection_pool.hpp"
#include "infrastructure/security/password_hasher.hpp"
#include "infrastructure/security/jwt_service.hpp"
#include "infrastructure/repositories/user_repository.hpp"
#include "infrastructure/repositories/audit_log_repository.hpp"
#include "application/services/auth_service.hpp"
#include "domain/entities.hpp"
#include "domain/value_objects.hpp"

using namespace delala;

class AuthServiceTest : public ::testing::Test {
protected:
    void SetUp() override {
        // Use test database configuration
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

        // Run migrations on test database
        infrastructure::database::Migrations::run(pool_);

        passwordHasher_ = std::make_shared<infrastructure::security::PasswordHasher>();
        jwtService_ = std::make_shared<infrastructure::security::JwtService>(
            config_.jwt.secret,
            config_.jwt.accessTokenExpiryMinutes,
            config_.jwt.refreshTokenExpiryDays
        );
        userRepository_ = std::make_shared<infrastructure::repositories::UserRepository>(pool_);
        auditLogRepository_ = std::make_shared<infrastructure::repositories::AuditLogRepository>(pool_);

        authService_ = std::make_shared<application::services::AuthService>(
            userRepository_, passwordHasher_, jwtService_, auditLogRepository_
        );
    }

    void TearDown() override {
        // Clean up test data
        auto conn = pool_->acquire();
        auto tx = std::make_unique<pqxx::work>(*conn);
        tx->exec("TRUNCATE TABLE users, refresh_tokens, audit_logs CASCADE");
        tx->commit();
    }

    infrastructure::config::Config config_;
    std::shared_ptr<infrastructure::database::ConnectionPool> pool_;
    std::shared_ptr<infrastructure::security::PasswordHasher> passwordHasher_;
    std::shared_ptr<infrastructure::security::JwtService> jwtService_;
    std::shared_ptr<infrastructure::repositories::UserRepository> userRepository_;
    std::shared_ptr<infrastructure::repositories::AuditLogRepository> auditLogRepository_;
    std::shared_ptr<application::services::AuthService> authService_;
};

TEST_F(AuthServiceTest, RegisterUser_Success) {
    application::dtos::RegisterRequest request{
        .email = "test@example.com",
        .password = "SecurePass123",
        .fullName = "Test User",
        .phoneNumber = "+251911223344",
        .role = domain::UserRole::CUSTOMER
    };

    auto result = authService_->registerUser(request);

    ASSERT_TRUE(result.has_value());
    EXPECT_EQ(result->email, "test@example.com");
    EXPECT_EQ(result->fullName, "Test User");
    EXPECT_EQ(result->role, domain::UserRole::CUSTOMER);
    EXPECT_TRUE(result->isActive);
    EXPECT_FALSE(result->emailVerified);
    EXPECT_FALSE(result->phoneVerified);
    EXPECT_FALSE(result->id.isNil());
}

TEST_F(AuthServiceTest, RegisterUser_DuplicateEmail_Fails) {
    application::dtos::RegisterRequest request{
        .email = "duplicate@example.com",
        .password = "SecurePass123",
        .fullName = "Test User",
        .role = domain::UserRole::CUSTOMER
    };

    auto result1 = authService_->registerUser(request);
    ASSERT_TRUE(result1.has_value());

    auto result2 = authService_->registerUser(request);
    EXPECT_FALSE(result2.has_value());
    EXPECT_EQ(result2.error().code, "EMAIL_ALREADY_EXISTS");
}

TEST_F(AuthServiceTest, RegisterUser_InvalidEmail_Fails) {
    application::dtos::RegisterRequest request{
        .email = "invalid-email",
        .password = "SecurePass123",
        .fullName = "Test User",
        .role = domain::UserRole::CUSTOMER
    };

    auto result = authService_->registerUser(request);
    EXPECT_FALSE(result.has_value());
    EXPECT_EQ(result.error().code, "VALIDATION_ERROR");
}

TEST_F(AuthServiceTest, RegisterUser_WeakPassword_Fails) {
    application::dtos::RegisterRequest request{
        .email = "weakpass@example.com",
        .password = "weak",
        .fullName = "Test User",
        .role = domain::UserRole::CUSTOMER
    };

    auto result = authService_->registerUser(request);
    EXPECT_FALSE(result.has_value());
    EXPECT_EQ(result.error().code, "VALIDATION_ERROR");
}

TEST_F(AuthServiceTest, Login_Success) {
    // First register a user
    application::dtos::RegisterRequest regRequest{
        .email = "login@example.com",
        .password = "SecurePass123",
        .fullName = "Login User",
        .role = domain::UserRole::CUSTOMER
    };
    auto regResult = authService_->registerUser(regRequest);
    ASSERT_TRUE(regResult.has_value());

    // Now login
    application::dtos::LoginRequest loginRequest{
        .email = "login@example.com",
        .password = "SecurePass123"
    };

    auto result = authService_->login(loginRequest);

    ASSERT_TRUE(result.has_value());
    EXPECT_FALSE(result->accessToken.empty());
    EXPECT_FALSE(result->refreshToken.empty());
    EXPECT_EQ(result->user.email, "login@example.com");
    EXPECT_EQ(result->user.fullName, "Login User");
}

TEST_F(AuthServiceTest, Login_WrongPassword_Fails) {
    application::dtos::RegisterRequest regRequest{
        .email = "wrongpass@example.com",
        .password = "SecurePass123",
        .fullName = "Wrong Pass User",
        .role = domain::UserRole::CUSTOMER
    };
    authService_->registerUser(regRequest);

    application::dtos::LoginRequest loginRequest{
        .email = "wrongpass@example.com",
        .password = "WrongPassword"
    };

    auto result = authService_->login(loginRequest);
    EXPECT_FALSE(result.has_value());
    EXPECT_EQ(result.error().code, "INVALID_CREDENTIALS");
}

TEST_F(AuthServiceTest, Login_NonExistentUser_Fails) {
    application::dtos::LoginRequest loginRequest{
        .email = "nonexistent@example.com",
        .password = "SecurePass123"
    };

    auto result = authService_->login(loginRequest);
    EXPECT_FALSE(result.has_value());
    EXPECT_EQ(result.error().code, "INVALID_CREDENTIALS");
}

TEST_F(AuthServiceTest, ValidateToken_Success) {
    application::dtos::RegisterRequest regRequest{
        .email = "validate@example.com",
        .password = "SecurePass123",
        .fullName = "Validate User",
        .role = domain::UserRole::CUSTOMER
    };
    auto regResult = authService_->registerUser(regRequest);
    ASSERT_TRUE(regResult.has_value());

    application::dtos::LoginRequest loginRequest{
        .email = "validate@example.com",
        .password = "SecurePass123"
    };
    auto loginResult = authService_->login(loginRequest);
    ASSERT_TRUE(loginResult.has_value());

    auto userOpt = authService_->validateToken(loginResult->accessToken);
    ASSERT_TRUE(userOpt.has_value());
    EXPECT_EQ(userOpt->email, "validate@example.com");
    EXPECT_EQ(userOpt->id, regResult->id);
}

TEST_F(AuthServiceTest, ValidateToken_Expired_Fails) {
    // Create a token with very short expiry
    infrastructure::security::JwtService shortJwt("test-secret", 0, 7); // 0 minutes expiry

    application::dtos::RegisterRequest regRequest{
        .email = "expired@example.com",
        .password = "SecurePass123",
        .fullName = "Expired User",
        .role = domain::UserRole::CUSTOMER
    };
    auto regResult = authService_->registerUser(regRequest);
    ASSERT_TRUE(regResult.has_value());

    std::string expiredToken = shortJwt.generateAccessToken(regResult->id, regResult->email, "CUSTOMER");

    // Wait a moment for token to expire
    std::this_thread::sleep_for(std::chrono::milliseconds(100));

    auto userOpt = authService_->validateToken(expiredToken);
    EXPECT_FALSE(userOpt.has_value());
}

TEST_F(AuthServiceTest, ValidateToken_InvalidSignature_Fails) {
    infrastructure::security::JwtService otherJwt("different-secret", 15, 7);

    application::dtos::RegisterRequest regRequest{
        .email = "invalid@example.com",
        .password = "SecurePass123",
        .fullName = "Invalid User",
        .role = domain::UserRole::CUSTOMER
    };
    auto regResult = authService_->registerUser(regRequest);
    ASSERT_TRUE(regResult.has_value());

    std::string invalidToken = otherJwt.generateAccessToken(regResult->id, regResult->email, "CUSTOMER");

    auto userOpt = authService_->validateToken(invalidToken);
    EXPECT_FALSE(userOpt.has_value());
}

TEST_F(AuthServiceTest, RefreshToken_Success) {
    application::dtos::RegisterRequest regRequest{
        .email = "refresh@example.com",
        .password = "SecurePass123",
        .fullName = "Refresh User",
        .role = domain::UserRole::CUSTOMER
    };
    auto regResult = authService_->registerUser(regRequest);
    ASSERT_TRUE(regResult.has_value());

    application::dtos::LoginRequest loginRequest{
        .email = "refresh@example.com",
        .password = "SecurePass123"
    };
    auto loginResult = authService_->login(loginRequest);
    ASSERT_TRUE(loginResult.has_value());

    auto result = authService_->refreshToken(loginResult->refreshToken);
    ASSERT_TRUE(result.has_value());
    EXPECT_FALSE(result->accessToken.empty());
    EXPECT_FALSE(result->refreshToken.empty());
    EXPECT_NE(result->accessToken, loginResult->accessToken);
    EXPECT_NE(result->refreshToken, loginResult->refreshToken);
}

TEST_F(AuthServiceTest, RefreshToken_Revoked_Fails) {
    application::dtos::RegisterRequest regRequest{
        .email = "revoked@example.com",
        .password = "SecurePass123",
        .fullName = "Revoked User",
        .role = domain::UserRole::CUSTOMER
    };
    auto regResult = authService_->registerUser(regRequest);
    ASSERT_TRUE(regResult.has_value());

    application::dtos::LoginRequest loginRequest{
        .email = "revoked@example.com",
        .password = "SecurePass123"
    };
    auto loginResult = authService_->login(loginRequest);
    ASSERT_TRUE(loginResult.has_value());

    // Revoke the refresh token
    authService_->revokeRefreshToken(loginResult->refreshToken);

    auto result = authService_->refreshToken(loginResult->refreshToken);
    EXPECT_FALSE(result.has_value());
    EXPECT_EQ(result.error().code, "TOKEN_REVOKED");
}

TEST_F(AuthServiceTest, ChangePassword_Success) {
    application::dtos::RegisterRequest regRequest{
        .email = "changepass@example.com",
        .password = "OldPass123",
        .fullName = "Change Pass User",
        .role = domain::UserRole::CUSTOMER
    };
    auto regResult = authService_->registerUser(regRequest);
    ASSERT_TRUE(regResult.has_value());

    application::dtos::ChangePasswordRequest request{
        .currentPassword = "OldPass123",
        .newPassword = "NewPass456"
    };

    auto result = authService_->changePassword(regResult->id, request);
    ASSERT_TRUE(result.has_value());

    // Verify new password works
    application::dtos::LoginRequest loginRequest{
        .email = "changepass@example.com",
        .password = "NewPass456"
    };
    auto loginResult = authService_->login(loginRequest);
    ASSERT_TRUE(loginResult.has_value());
}

TEST_F(AuthServiceTest, ChangePassword_WrongCurrentPassword_Fails) {
    application::dtos::RegisterRequest regRequest{
        .email = "wrongcurrent@example.com",
        .password = "OldPass123",
        .fullName = "Wrong Current User",
        .role = domain::UserRole::CUSTOMER
    };
    auto regResult = authService_->registerUser(regRequest);
    ASSERT_TRUE(regResult.has_value());

    application::dtos::ChangePasswordRequest request{
        .currentPassword = "WrongOldPass",
        .newPassword = "NewPass456"
    };

    auto result = authService_->changePassword(regResult->id, request);
    EXPECT_FALSE(result.has_value());
    EXPECT_EQ(result.error().code, "INVALID_CURRENT_PASSWORD");
}