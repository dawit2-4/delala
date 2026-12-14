#include <gtest/gtest.h>
#include <memory>
#include <string>

#include "infrastructure/config/config.hpp"
#include "infrastructure/database/connection_pool.hpp"
#include "infrastructure/security/password_hasher.hpp"
#include "infrastructure/repositories/user_repository.hpp"
#include "infrastructure/repositories/property_repository.hpp"
#include "infrastructure/repositories/favorite_repository.hpp"
#include "infrastructure/repositories/inquiry_repository.hpp"
#include "domain/entities.hpp"
#include "domain/value_objects.hpp"

using namespace delala;

class RepositoryTest : public ::testing::Test {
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
            .jwt = {.secret = "test", .accessTokenExpiryMinutes = 15, .refreshTokenExpiryDays = 7},
            .cloudinary = {.cloudName = "test", .apiKey = "test", .apiSecret = "test"},
            .server = {.host = "0.0.0.0", .port = 8080, .threads = 1, .logLevel = 0}
        };

        pool_ = std::make_shared<infrastructure::database::ConnectionPool>(
            config_.database.host, config_.database.port, config_.database.name,
            config_.database.user, config_.database.password, config_.database.poolSize
        );

        infrastructure::database::Migrations::run(pool_);

        userRepository_ = std::make_shared<infrastructure::repositories::UserRepository>(pool_);
        propertyRepository_ = std::make_shared<infrastructure::repositories::PropertyRepository>(pool_);
        favoriteRepository_ = std::make_shared<infrastructure::repositories::FavoriteRepository>(pool_);
        inquiryRepository_ = std::make_shared<infrastructure::repositories::InquiryRepository>(pool_);

        // Create test users
        passwordHasher_ = std::make_shared<infrastructure::security::PasswordHasher>();

        delalaUser_ = domain::User{
            .id = boost::uuids::random_generator()(),
            .email = "delala@test.com",
            .passwordHash = passwordHasher_->hash("SecurePass123"),
            .fullName = "Test Delala",
            .role = domain::UserRole::DELALA,
            .isActive = true
        };
        userRepository_->create(delalaUser_);

        customerUser_ = domain::User{
            .id = boost::uuids::random_generator()(),
            .email = "customer@test.com",
            .passwordHash = passwordHasher_->hash("SecurePass123"),
            .fullName = "Test Customer",
            .role = domain::UserRole::CUSTOMER,
            .isActive = true
        };
        userRepository_->create(customerUser_);

        // Create test property
        property_ = domain::Property{
            .id = boost::uuids::random_generator()(),
            .delalaId = delalaUser_.id,
            .title = "Test Property",
            .description = "A test property",
            .propertyType = domain::PropertyType::APARTMENT,
            .listingType = domain::ListingType::FOR_SALE,
            .status = domain::PropertyStatus::ACTIVE,
            .priceCents = 100000000,
            .address = "Test Address",
            .city = "Addis Ababa"
        };
        propertyRepository_->create(property_);
    }

    void TearDown() override {
        auto conn = pool_->acquire();
        auto tx = std::make_unique<pqxx::work>(*conn);
        tx->exec("TRUNCATE TABLE users, properties, favorites, inquiries, property_media, audit_logs, refresh_tokens CASCADE");
        tx->commit();
    }

    infrastructure::config::Config config_;
    std::shared_ptr<infrastructure::database::ConnectionPool> pool_;
    std::shared_ptr<infrastructure::security::PasswordHasher> passwordHasher_;
    std::shared_ptr<infrastructure::repositories::UserRepository> userRepository_;
    std::shared_ptr<infrastructure::repositories::PropertyRepository> propertyRepository_;
    std::shared_ptr<infrastructure::repositories::FavoriteRepository> favoriteRepository_;
    std::shared_ptr<infrastructure::repositories::InquiryRepository> inquiryRepository_;
    domain::User delalaUser_;
    domain::User customerUser_;
    domain::Property property_;
};

TEST_F(RepositoryTest, UserRepository_CreateAndFind) {
    domain::User newUser{
        .id = boost::uuids::random_generator()(),
        .email = "new@test.com",
        .passwordHash = passwordHasher_->hash("SecurePass123"),
        .fullName = "New User",
        .role = domain::UserRole::CUSTOMER,
        .isActive = true
    };

    userRepository_->create(newUser);
    auto found = userRepository_->findById(newUser.id);

    ASSERT_TRUE(found.has_value());
    EXPECT_EQ(found->email, "new@test.com");
    EXPECT_EQ(found->fullName, "New User");
    EXPECT_EQ(found->role, domain::UserRole::CUSTOMER);
}

TEST_F(RepositoryTest, UserRepository_FindByEmail) {
    auto found = userRepository_->findByEmail("delala@test.com");
    ASSERT_TRUE(found.has_value());
    EXPECT_EQ(found->id, delalaUser_.id);
    EXPECT_EQ(found->role, domain::UserRole::DELALA);
}

TEST_F(RepositoryTest, UserRepository_FindByEmail_NotFound) {
    auto found = userRepository_->findByEmail("nonexistent@test.com");
    EXPECT_FALSE(found.has_value());
}

TEST_F(RepositoryTest, UserRepository_Update) {
    delalaUser_.fullName = "Updated Delala Name";
    delalaUser_.phoneNumber = "+251911223344";
    userRepository_->update(delalaUser_);

    auto found = userRepository_->findById(delalaUser_.id);
    ASSERT_TRUE(found.has_value());
    EXPECT_EQ(found->fullName, "Updated Delala Name");
    EXPECT_EQ(found->phoneNumber, "+251911223344");
}

TEST_F(RepositoryTest, UserRepository_Delete) {
    userRepository_->deleteById(customerUser_.id);
    auto found = userRepository_->findById(customerUser_.id);
    EXPECT_FALSE(found.has_value());
}

TEST_F(RepositoryTest, PropertyRepository_CreateAndFind) {
    domain::Property newProp{
        .id = boost::uuids::random_generator()(),
        .delalaId = delalaUser_.id,
        .title = "New Property",
        .description = "Description",
        .propertyType = domain::PropertyType::HOUSE,
        .listingType = domain::ListingType::FOR_RENT,
        .status = domain::PropertyStatus::DRAFT,
        .priceCents = 5000000,
        .address = "New Address",
        .city = "Addis Ababa"
    };

    propertyRepository_->create(newProp);
    auto found = propertyRepository_->findById(newProp.id);

    ASSERT_TRUE(found.has_value());
    EXPECT_EQ(found->title, "New Property");
    EXPECT_EQ(found->propertyType, domain::PropertyType::HOUSE);
    EXPECT_EQ(found->listingType, domain::ListingType::FOR_RENT);
    EXPECT_EQ(found->status, domain::PropertyStatus::DRAFT);
}

TEST_F(RepositoryTest, PropertyRepository_FindByDelalaId) {
    auto props = propertyRepository_->findByDelalaId(delalaUser_.id, 10, 0);
    ASSERT_EQ(props.size(), 1);
    EXPECT_EQ(props[0].id, property_.id);
}

TEST_F(RepositoryTest, PropertyRepository_UpdateStatus) {
    propertyRepository_->updateStatus(property_.id, domain::PropertyStatus::SOLD);

    auto found = propertyRepository_->findById(property_.id);
    ASSERT_TRUE(found.has_value());
    EXPECT_EQ(found->status, domain::PropertyStatus::SOLD);
}

TEST_F(RepositoryTest, PropertyRepository_IncrementViews) {
    propertyRepository_->incrementViews(property_.id);
    propertyRepository_->incrementViews(property_.id);

    auto found = propertyRepository_->findById(property_.id);
    ASSERT_TRUE(found.has_value());
    EXPECT_EQ(found->viewsCount, 2);
}

TEST_F(RepositoryTest, FavoriteRepository_CreateAndFind) {
    domain::Favorite favorite{
        .id = boost::uuids::random_generator()(),
        .userId = customerUser_.id,
        .propertyId = property_.id
    };

    favoriteRepository_->create(favorite);
    auto found = favoriteRepository_->findByUserAndProperty(customerUser_.id, property_.id);

    ASSERT_TRUE(found.has_value());
    EXPECT_EQ(found->userId, customerUser_.id);
    EXPECT_EQ(found->propertyId, property_.id);
}

TEST_F(RepositoryTest, FavoriteRepository_FindByUserId) {
    // Create multiple favorites
    for (int i = 0; i < 3; ++i) {
        domain::Property prop{
            .id = boost::uuids::random_generator()(),
            .delalaId = delalaUser_.id,
            .title = "Property " + std::to_string(i),
            .propertyType = domain::PropertyType::APARTMENT,
            .listingType = domain::ListingType::FOR_SALE,
            .status = domain::PropertyStatus::ACTIVE,
            .priceCents = 100000000,
            .address = "Address",
            .city = "Addis Ababa"
        };
        propertyRepository_->create(prop);

        domain::Favorite fav{
            .id = boost::uuids::random_generator()(),
            .userId = customerUser_.id,
            .propertyId = prop.id
        };
        favoriteRepository_->create(fav);
    }

    auto favorites = favoriteRepository_->findByUserId(customerUser_.id, 10, 0);
    ASSERT_EQ(favorites.size(), 4); // 3 new + 1 from setup
}

TEST_F(RepositoryTest, FavoriteRepository_Delete) {
    domain::Favorite favorite{
        .id = boost::uuids::random_generator()(),
        .userId = customerUser_.id,
        .propertyId = property_.id
    };
    favoriteRepository_->create(favorite);

    favoriteRepository_->deleteByUserAndProperty(customerUser_.id, property_.id);
    auto found = favoriteRepository_->findByUserAndProperty(customerUser_.id, property_.id);
    EXPECT_FALSE(found.has_value());
}

TEST_F(RepositoryTest, FavoriteRepository_Exists) {
    domain::Favorite favorite{
        .id = boost::uuids::random_generator()(),
        .userId = customerUser_.id,
        .propertyId = property_.id
    };
    favoriteRepository_->create(favorite);

    EXPECT_TRUE(favoriteRepository_->exists(customerUser_.id, property_.id));
    EXPECT_FALSE(favoriteRepository_->exists(customerUser_.id, boost::uuids::random_generator()()));
}

TEST_F(RepositoryTest, InquiryRepository_CreateAndFind) {
    domain::Inquiry inquiry{
        .id = boost::uuids::random_generator()(),
        .propertyId = property_.id,
        .customerId = customerUser_.id,
        .delalaId = delalaUser_.id,
        .subject = "Test Inquiry",
        .message = "Interested in this property",
        .status = domain::InquiryStatus::PENDING
    };

    inquiryRepository_->create(inquiry);
    auto found = inquiryRepository_->findById(inquiry.id);

    ASSERT_TRUE(found.has_value());
    EXPECT_EQ(found->subject, "Test Inquiry");
    EXPECT_EQ(found->status, domain::InquiryStatus::PENDING);
}

TEST_F(RepositoryTest, InquiryRepository_FindByPropertyId) {
    // Create multiple inquiries
    for (int i = 0; i < 3; ++i) {
        domain::Inquiry inquiry{
            .id = boost::uuids::random_generator()(),
            .propertyId = property_.id,
            .customerId = customerUser_.id,
            .delalaId = delalaUser_.id,
            .subject = "Inquiry " + std::to_string(i),
            .message = "Message " + std::to_string(i),
            .status = domain::InquiryStatus::PENDING
        };
        inquiryRepository_->create(inquiry);
    }

    auto inquiries = inquiryRepository_->findByPropertyId(property_.id, 10, 0);
    ASSERT_EQ(inquiries.size(), 3);
}

TEST_F(RepositoryTest, InquiryRepository_FindByCustomerId) {
    auto inquiries = inquiryRepository_->findByCustomerId(customerUser_.id, 10, 0);
    ASSERT_EQ(inquiries.size(), 0); // No inquiries created for this customer in setup
}

TEST_F(RepositoryTest, InquiryRepository_UpdateStatus) {
    domain::Inquiry inquiry{
        .id = boost::uuids::random_generator()(),
        .propertyId = property_.id,
        .customerId = customerUser_.id,
        .delalaId = delalaUser_.id,
        .subject = "Status Test",
        .message = "Test",
        .status = domain::InquiryStatus::PENDING
    };
    inquiryRepository_->create(inquiry);

    inquiryRepository_->updateStatus(inquiry.id, domain::InquiryStatus::RESPONDED, "Thank you for your inquiry");

    auto found = inquiryRepository_->findById(inquiry.id);
    ASSERT_TRUE(found.has_value());
    EXPECT_EQ(found->status, domain::InquiryStatus::RESPONDED);
    EXPECT_EQ(found->response, "Thank you for your inquiry");
}