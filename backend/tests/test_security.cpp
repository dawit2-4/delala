#include <gtest/gtest.h>
#include <string>
#include <thread>
#include <chrono>

#include "infrastructure/security/password_hasher.hpp"
#include "infrastructure/security/jwt_service.hpp"

using namespace delala::infrastructure::security;

TEST(PasswordHasherTest, HashAndVerify_Success) {
    PasswordHasher hasher;
    std::string password = "SecurePass123!";

    std::string hash = hasher.hash(password);
    EXPECT_FALSE(hash.empty());
    EXPECT_NE(hash, password);
    EXPECT_TRUE(hash.rfind("$argon2id$", 0) == 0); // Argon2id prefix

    EXPECT_TRUE(hasher.verify(password, hash));
}

TEST(PasswordHasherTest, Verify_WrongPassword_Fails) {
    PasswordHasher hasher;
    std::string password = "SecurePass123!";
    std::string wrongPassword = "WrongPass123!";

    std::string hash = hasher.hash(password);
    EXPECT_FALSE(hasher.verify(wrongPassword, hash));
}

TEST(PasswordHasherTest, Hash_DeterministicSalt) {
    PasswordHasher hasher;
    std::string password = "SecurePass123!";

    std::string hash1 = hasher.hash(password);
    std::string hash2 = hasher.hash(password);

    // Each hash should be different due to random salt
    EXPECT_NE(hash1, hash2);
    // But both should verify
    EXPECT_TRUE(hasher.verify(password, hash1));
    EXPECT_TRUE(hasher.verify(password, hash2));
}

TEST(PasswordHasherTest, Hash_EmptyPassword) {
    PasswordHasher hasher;
    std::string password = "";

    std::string hash = hasher.hash(password);
    EXPECT_FALSE(hash.empty());
    EXPECT_TRUE(hasher.verify(password, hash));
}

TEST(PasswordHasherTest, Hash_LongPassword) {
    PasswordHasher hasher;
    std::string password(1000, 'a'); // 1000 char password
    password += "A1!"; // Make it strong

    std::string hash = hasher.hash(password);
    EXPECT_FALSE(hash.empty());
    EXPECT_TRUE(hasher.verify(password, hash));
}

TEST(PasswordHasherTest, Hash_UnicodePassword) {
    PasswordHasher hasher;
    std::string password = "SécuritéPäss123!🔒";

    std::string hash = hasher.hash(password);
    EXPECT_FALSE(hash.empty());
    EXPECT_TRUE(hasher.verify(password, hash));
}

TEST(PasswordHasherTest, Verify_InvalidHash_Fails) {
    PasswordHasher hasher;
    std::string password = "SecurePass123!";
    std::string invalidHash = "$argon2id$v=19$m=65536,t=3,p=4$invalid$hash";

    EXPECT_FALSE(hasher.verify(password, invalidHash));
}

TEST(PasswordHasherTest, Verify_WrongAlgorithm_Fails) {
    PasswordHasher hasher;
    std::string password = "SecurePass123!";
    // bcrypt hash (not Argon2)
    std::string bcryptHash = "$2b$12$invalidhashthatisnotargon2";

    EXPECT_FALSE(hasher.verify(password, bcryptHash));
}

TEST(JwtServiceTest, GenerateAndValidateAccessToken) {
    JwtService jwtService("test-secret-key", 15, 7);
    boost::uuids::uuid userId = boost::uuids::random_generator()();
    std::string email = "test@example.com";
    std::string role = "CUSTOMER";

    std::string token = jwtService.generateAccessToken(userId, email, role);
    EXPECT_FALSE(token.empty());

    auto claimsOpt = jwtService.validateToken(token);
    ASSERT_TRUE(claimsOpt.has_value());

    auto claims = claimsOpt.value();
    EXPECT_EQ(claims.userId, userId);
    EXPECT_EQ(claims.email, email);
    EXPECT_EQ(claims.role, role);
    EXPECT_EQ(claims.type, "access");
}

TEST(JwtServiceTest, GenerateAndValidateRefreshToken) {
    JwtService jwtService("test-secret-key", 15, 7);
    boost::uuids::uuid userId = boost::uuids::random_generator()();

    std::string token = jwtService.generateRefreshToken(userId);
    EXPECT_FALSE(token.empty());

    auto claimsOpt = jwtService.validateToken(token);
    ASSERT_TRUE(claimsOpt.has_value());

    auto claims = claimsOpt.value();
    EXPECT_EQ(claims.userId, userId);
    EXPECT_EQ(claims.type, "refresh");
}

TEST(JwtServiceTest, ValidateToken_ExpiredAccessToken) {
    JwtService jwtService("test-secret-key", 0, 7); // 0 minutes = expired immediately
    boost::uuids::uuid userId = boost::uuids::random_generator()();

    std::string token = jwtService.generateAccessToken(userId, "test@example.com", "CUSTOMER");

    std::this_thread::sleep_for(std::chrono::milliseconds(100));

    auto claimsOpt = jwtService.validateToken(token);
    EXPECT_FALSE(claimsOpt.has_value());
}

TEST(JwtServiceTest, ValidateToken_ExpiredRefreshToken) {
    JwtService jwtService("test-secret-key", 15, 0); // 0 days = expired immediately
    boost::uuids::uuid userId = boost::uuids::random_generator()();

    std::string token = jwtService.generateRefreshToken(userId);

    std::this_thread::sleep_for(std::chrono::milliseconds(100));

    auto claimsOpt = jwtService.validateToken(token);
    EXPECT_FALSE(claimsOpt.has_value());
}

TEST(JwtServiceTest, ValidateToken_WrongSecret) {
    JwtService jwtService1("secret-key-1", 15, 7);
    JwtService jwtService2("secret-key-2", 15, 7);
    boost::uuids::uuid userId = boost::uuids::random_generator()();

    std::string token = jwtService1.generateAccessToken(userId, "test@example.com", "CUSTOMER");

    auto claimsOpt = jwtService2.validateToken(token);
    EXPECT_FALSE(claimsOpt.has_value());
}

TEST(JwtServiceTest, ValidateToken_MalformedToken) {
    JwtService jwtService("test-secret-key", 15, 7);

    auto claimsOpt = jwtService.validateToken("invalid.token.string");
    EXPECT_FALSE(claimsOpt.has_value());

    claimsOpt = jwtService.validateToken("");
    EXPECT_FALSE(claimsOpt.has_value());

    claimsOpt = jwtService.validateToken("not.a.jwt");
    EXPECT_FALSE(claimsOpt.has_value());
}

TEST(JwtServiceTest, ValidateToken_TamperedPayload) {
    JwtService jwtService("test-secret-key", 15, 7);
    boost::uuids::uuid userId = boost::uuids::random_generator()();

    std::string token = jwtService.generateAccessToken(userId, "test@example.com", "CUSTOMER");

    // Tamper with the token (change a character in the middle)
    if (token.length() > 20) {
        token[token.length() / 2] = (token[token.length() / 2] == 'a') ? 'b' : 'a';
    }

    auto claimsOpt = jwtService.validateToken(token);
    EXPECT_FALSE(claimsOpt.has_value());
}

TEST(JwtServiceTest, TokenClaims_RoleExtraction) {
    JwtService jwtService("test-secret-key", 15, 7);
    boost::uuids::uuid userId = boost::uuids::random_generator()();

    std::vector<std::string> roles = {"CUSTOMER", "DELALA", "SUPER_ADMIN"};

    for (const auto& role : roles) {
        std::string token = jwtService.generateAccessToken(userId, "test@example.com", role);
        auto claimsOpt = jwtService.validateToken(token);
        ASSERT_TRUE(claimsOpt.has_value());
        EXPECT_EQ(claimsOpt->role, role);
    }
}

TEST(JwtServiceTest, TokenClaims_UserIdExtraction) {
    JwtService jwtService("test-secret-key", 15, 7);

    for (int i = 0; i < 10; ++i) {
        boost::uuids::uuid userId = boost::uuids::random_generator()();
        std::string token = jwtService.generateAccessToken(userId, "test@example.com", "CUSTOMER");
        auto claimsOpt = jwtService.validateToken(token);
        ASSERT_TRUE(claimsOpt.has_value());
        EXPECT_EQ(claimsOpt->userId, userId);
    }
}

TEST(JwtServiceTest, ExtractUserIdFromToken) {
    JwtService jwtService("test-secret-key", 15, 7);
    boost::uuids::uuid userId = boost::uuids::random_generator()();

    std::string accessToken = jwtService.generateAccessToken(userId, "test@example.com", "CUSTOMER");
    std::string refreshToken = jwtService.generateRefreshToken(userId);

    auto accessUserIdOpt = jwtService.extractUserId(accessToken);
    ASSERT_TRUE(accessUserIdOpt.has_value());
    EXPECT_EQ(accessUserIdOpt.value(), userId);

    auto refreshUserIdOpt = jwtService.extractUserId(refreshToken);
    ASSERT_TRUE(refreshUserIdOpt.has_value());
    EXPECT_EQ(refreshUserIdOpt.value(), userId);
}

TEST(JwtServiceTest, ExtractUserIdFromInvalidToken) {
    JwtService jwtService("test-secret-key", 15, 7);

    auto userIdOpt = jwtService.extractUserId("invalid.token");
    EXPECT_FALSE(userIdOpt.has_value());

    userIdOpt = jwtService.extractUserId("");
    EXPECT_FALSE(userIdOpt.has_value());
}