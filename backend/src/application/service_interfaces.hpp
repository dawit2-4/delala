#pragma once

#include <string>
#include <vector>
#include <optional>
#include <memory>
#include "../domain/entities.hpp"
#include "../domain/value_objects.hpp"
#include "dtos.hpp"

namespace delala::application {

// Service interfaces
class IPasswordHasher {
public:
    virtual ~IPasswordHasher() = default;
    virtual std::string hash(const std::string& password) = 0;
    virtual bool verify(const std::string& password, const std::string& hash) = 0;
};

class IJWTService {
public:
    virtual ~IJWTService() = default;
    virtual std::string generateAccessToken(const domain::UUID& userId, const std::string& role) = 0;
    virtual std::string generateRefreshToken(const domain::UUID& userId) = 0;
    virtual std::optional<std::pair<domain::UUID, std::string>> validateAccessToken(const std::string& token) = 0; // returns {userId, role}
    virtual std::optional<domain::UUID> validateRefreshToken(const std::string& token) = 0;
};

class ICloudinaryService {
public:
    virtual ~ICloudinaryService() = default;
    virtual std::string uploadImage(const std::string& filePath, const std::string& publicId) = 0;
    virtual std::string uploadVideo(const std::string& filePath, const std::string& publicId) = 0;
    virtual std::string uploadImageFromBuffer(const std::vector<uint8_t>& buffer, const std::string& publicId) = 0;
    virtual std::string uploadVideoFromBuffer(const std::vector<uint8_t>& buffer, const std::string& publicId) = 0;
    virtual void deleteResource(const std::string& publicId, const std::string& resourceType) = 0;
    virtual std::string generateSignedUploadParams(const std::string& folder, const std::string& resourceType) = 0;
};

class IEmailService {
public:
    virtual ~IEmailService() = default;
    virtual void sendVerificationEmail(const std::string& email, const std::string& code) = 0;
    virtual void sendPasswordResetEmail(const std::string& email, const std::string& resetLink) = 0;
};

struct AuthResult {
    std::string accessToken;
    std::string refreshToken;
    domain::User user;
};

class IAuthService {
public:
    virtual ~IAuthService() = default;
    virtual AuthResult registerCustomer(const RegisterRequest& request) = 0;
    virtual AuthResult login(const LoginRequest& request) = 0;
    virtual void logout(const std::string& refreshToken) = 0;
    virtual std::optional<domain::User> getCurrentUser(const std::string& accessToken) = 0;
    virtual AuthResult refreshTokens(const std::string& refreshToken) = 0;
    virtual void changePassword(const domain::UUID& userId, const std::string& currentPassword, const std::string& newPassword) = 0;
    virtual void requestPasswordReset(const std::string& phoneNumber) = 0;
    virtual void resetPassword(const std::string& phoneNumber, const std::string& code, const std::string& newPassword) = 0;
};

struct PropertyWithMedia {
    domain::Property property;
    std::vector<domain::PropertyMedia> media;
    std::vector<std::string> features;
};

struct PaginatedResult {
    std::vector<PropertyWithMedia> items;
    int64_t total;
    int page;
    int pageSize;
};

class IPropertyService {
public:
    virtual ~IPropertyService() = default;
    virtual PaginatedResult list(const PropertyFilters& filters, int page, int pageSize) = 0;
    virtual std::optional<PropertyWithMedia> getById(const domain::UUID& id) = 0;
    virtual PropertyWithMedia create(const domain::UUID& brokerId, const CreatePropertyRequest& request) = 0;
    virtual PropertyWithMedia update(const domain::UUID& id, const domain::UUID& brokerId, const UpdatePropertyRequest& request) = 0;
    virtual void deleteById(const domain::UUID& id, const domain::UUID& brokerId) = 0;
    virtual std::vector<PropertyWithMedia> getFeatured(int limit) = 0;
    virtual std::vector<PropertyWithMedia> getByBrokerId(const domain::UUID& brokerId, const PropertyFilters& filters, int page, int pageSize) = 0;
    virtual int64_t countByBrokerId(const domain::UUID& brokerId, const PropertyFilters& filters) = 0;
    virtual std::vector<PropertyWithMedia> getSimilar(const domain::UUID& propertyId, const domain::UUID& brokerId, int limit) = 0;
    virtual void incrementViews(const domain::UUID& propertyId) = 0;
};

class IFavoriteService {
public:
    virtual ~IFavoriteService() = default;
    virtual void add(const domain::UUID& userId, const domain::UUID& propertyId) = 0;
    virtual void remove(const domain::UUID& userId, const domain::UUID& propertyId) = 0;
    virtual std::vector<domain::Favorite> listByUser(const domain::UUID& userId) = 0;
    virtual bool isFavorite(const domain::UUID& userId, const domain::UUID& propertyId) = 0;
};

class IInquiryService {
public:
    virtual ~IInquiryService() = default;
    virtual domain::Inquiry submit(const domain::UUID& userId, const CreateInquiryRequest& request) = 0;
    virtual std::vector<domain::Inquiry> getByUser(const domain::UUID& userId) = 0;
    virtual std::vector<domain::Inquiry> getByBroker(const domain::UUID& brokerId) = 0;
    virtual std::vector<domain::Inquiry> getAll(int limit, int offset) = 0;
    virtual std::optional<domain::Inquiry> getById(const domain::UUID& id) = 0;
    virtual void updateStatus(const domain::UUID& id, const domain::UUID& brokerId, domain::InquiryStatus status) = 0;
};

class IContactService {
public:
    virtual ~IContactService() = default;
    virtual domain::DelalaContact getBrokerContact(const domain::UUID& delalaId, const domain::UUID& userId) = 0;
    virtual void recordContactEvent(const domain::UUID& userId, const std::optional<domain::UUID>& propertyId, domain::ContactType type) = 0;
};

class IAnalyticsService {
public:
    virtual ~IAnalyticsService() = default;
    virtual OverviewAnalyticsDTO getOverviewAnalytics() = 0;
    virtual DelalaAnalyticsDTO getDelalaAnalytics(const domain::UUID& delalaId) = 0;
    virtual std::vector<PropertyAnalyticsDTO> getPropertyAnalytics(const domain::UUID& delalaId) = 0;
};

class IMarketInsightService {
public:
    virtual ~IMarketInsightService() = default;
    virtual std::vector<domain::MarketObservation> getAll() = 0;
    virtual std::vector<NeighborhoodStatDTO> getNeighborhoodStats() = 0;
    virtual domain::MarketObservation create(const CreateMarketObservationRequest& request) = 0;
    virtual void update(const domain::UUID& id, const CreateMarketObservationRequest& request) = 0;
    virtual void deleteById(const domain::UUID& id) = 0;
};

class IGameService {
public:
    virtual ~IGameService() = default;
    virtual std::optional<GameRoundDTO> getCurrentRound() = 0;
    virtual GameGuessDTO submitGuess(const domain::UUID& userId, const GuessRequest& request) = 0;
    virtual std::vector<LeaderboardEntryDTO> getLeaderboard(int limit) = 0;
    virtual std::vector<GameGuessDTO> getMyGuesses(const domain::UUID& userId) = 0;
};

class IAdminService {
public:
    virtual ~IAdminService() = default;
    virtual domain::User createDelala(const std::string& fullName, const std::string& phoneNumber,
                                      const std::optional<std::string>& email, const std::string& password) = 0;
    virtual std::vector<domain::User> listDelalas() = 0;
    virtual void activateDelala(const domain::UUID& id) = 0;
    virtual void deactivateDelala(const domain::UUID& id) = 0;
    virtual std::vector<domain::User> listCustomers() = 0;
    virtual OverviewAnalyticsDTO getPlatformAnalytics() = 0;
};

} // namespace delala::application