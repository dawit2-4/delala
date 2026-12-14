#pragma once

#include <vector>
#include <optional>
#include <string>
#include <memory>
#include "../domain/entities.hpp"
#include "../domain/value_objects.hpp"
#include "../domain/enums.hpp"
#include "dtos.hpp"

namespace delala::application {

// Forward declarations
class IUserRepository;
class IPropertyRepository;
class IPropertyMediaRepository;
class IFavoriteRepository;
class IInquiryRepository;
class IPropertyViewRepository;
class IContactEventRepository;
class IMarketObservationRepository;
class ITransactionRepository;
class IAuditLogRepository;
class IGameRepository;

// Repository interfaces
class IUserRepository {
public:
    virtual ~IUserRepository() = default;
    virtual std::optional<domain::User> findById(const domain::UUID& id) = 0;
    virtual std::optional<domain::User> findByPhoneNumber(const domain::PhoneNumber& phone) = 0;
    virtual std::optional<domain::User> findByEmail(const domain::Email& email) = 0;
    virtual std::vector<domain::User> findByRole(domain::UserRole role) = 0;
    virtual std::vector<domain::User> findAll(int limit, int offset) = 0;
    virtual int64_t countByRole(domain::UserRole role) = 0;
    virtual domain::User save(const domain::User& user) = 0;
    virtual void update(const domain::User& user) = 0;
    virtual void deleteById(const domain::UUID& id) = 0;
    virtual bool existsByPhoneNumber(const domain::PhoneNumber& phone) = 0;
    virtual bool existsByEmail(const domain::Email& email) = 0;
};

class IPropertyRepository {
public:
    virtual ~IPropertyRepository() = default;
    virtual std::optional<domain::Property> findById(const domain::UUID& id) = 0;
    virtual std::vector<domain::Property> findAll(const PropertyFilters& filters, int limit, int offset) = 0;
    virtual int64_t count(const PropertyFilters& filters) = 0;
    virtual std::vector<domain::Property> findByBrokerId(const domain::UUID& brokerId, const PropertyFilters& filters, int limit, int offset) = 0;
    virtual int64_t countByBrokerId(const domain::UUID& brokerId, const PropertyFilters& filters) = 0;
    virtual std::vector<domain::Property> findFeatured(int limit) = 0;
    virtual domain::Property save(const domain::Property& property) = 0;
    virtual void update(const domain::Property& property) = 0;
    virtual void deleteById(const domain::UUID& id) = 0;
    virtual void incrementViews(const domain::UUID& id) = 0;
    virtual std::vector<domain::Property> findSimilar(const domain::UUID& propertyId, const domain::UUID& brokerId, int limit) = 0;
};

struct PropertyFilters {
    std::optional<std::string> q;
    std::optional<domain::PropertyType> propertyType;
    std::optional<domain::Money> minPrice;
    std::optional<domain::Money> maxPrice;
    std::optional<int> minBedrooms;
    std::optional<int> minBathrooms;
    std::optional<std::string> neighborhood;
    std::optional<std::string> city;
    std::optional<domain::PropertyStatus> status;
    std::optional<bool> featured;
    std::string sort = "newest"; // newest, price_asc, price_desc
};

class IPropertyMediaRepository {
public:
    virtual ~IPropertyMediaRepository() = default;
    virtual std::vector<domain::PropertyMedia> findByPropertyId(const domain::UUID& propertyId) = 0;
    virtual std::optional<domain::PropertyMedia> findById(const domain::UUID& id) = 0;
    virtual domain::PropertyMedia save(const domain::PropertyMedia& media) = 0;
    virtual void update(const domain::PropertyMedia& media) = 0;
    virtual void deleteById(const domain::UUID& id) = 0;
    virtual void deleteByPropertyId(const domain::UUID& propertyId) = 0;
    virtual void reorder(const domain::UUID& propertyId, const std::vector<domain::UUID>& mediaIds) = 0;
};

class IFavoriteRepository {
public:
    virtual ~IFavoriteRepository() = default;
    virtual std::optional<domain::Favorite> findByUserAndProperty(const domain::UUID& userId, const domain::UUID& propertyId) = 0;
    virtual std::vector<domain::Favorite> findByUserId(const domain::UUID& userId) = 0;
    virtual std::vector<domain::Favorite> findByPropertyId(const domain::UUID& propertyId) = 0;
    virtual domain::Favorite save(const domain::Favorite& favorite) = 0;
    virtual void deleteByUserAndProperty(const domain::UUID& userId, const domain::UUID& propertyId) = 0;
    virtual bool exists(const domain::UUID& userId, const domain::UUID& propertyId) = 0;
};

class IInquiryRepository {
public:
    virtual ~IInquiryRepository() = default;
    virtual std::optional<domain::Inquiry> findById(const domain::UUID& id) = 0;
    virtual std::vector<domain::Inquiry> findByUserId(const domain::UUID& userId, int limit, int offset) = 0;
    virtual int64_t countByUserId(const domain::UUID& userId) = 0;
    virtual std::vector<domain::Inquiry> findByPropertyId(const domain::UUID& propertyId, int limit, int offset) = 0;
    virtual int64_t countByPropertyId(const domain::UUID& propertyId) = 0;
    virtual std::vector<domain::Inquiry> findByBrokerId(const domain::UUID& brokerId, int limit, int offset) = 0;
    virtual int64_t countByBrokerId(const domain::UUID& brokerId) = 0;
    virtual std::vector<domain::Inquiry> findAll(int limit, int offset) = 0;
    virtual int64_t countAll() = 0;
    virtual domain::Inquiry save(const domain::Inquiry& inquiry) = 0;
    virtual void update(const domain::Inquiry& inquiry) = 0;
    virtual void updateStatus(const domain::UUID& id, domain::InquiryStatus status) = 0;
};

class IPropertyViewRepository {
public:
    virtual ~IPropertyViewRepository() = default;
    virtual domain::PropertyView save(const domain::PropertyView& view) = 0;
    virtual int64_t countByPropertyId(const domain::UUID& propertyId) = 0;
    virtual int64_t countUniqueByPropertyId(const domain::UUID& propertyId) = 0;
    virtual std::vector<std::pair<std::string, int64_t>> viewsByDay(int days) = 0;
    virtual std::vector<std::tuple<domain::UUID, std::string, int64_t>> topProperties(int limit) = 0; // id, title, views
};

class IContactEventRepository {
public:
    virtual ~IContactEventRepository() = default;
    virtual domain::ContactEvent save(const domain::ContactEvent& event) = 0;
    virtual int64_t countByUserId(const domain::UUID& userId) = 0;
    virtual int64_t countByType(domain::ContactType type, std::optional<domain::UUID> propertyId = std::nullopt) = 0;
    virtual std::vector<std::pair<std::string, int64_t>> eventsByDay(domain::ContactType type, int days) = 0;
};

class IMarketObservationRepository {
public:
    virtual ~IMarketObservationRepository() = default;
    virtual std::optional<domain::MarketObservation> findById(const domain::UUID& id) = 0;
    virtual std::vector<domain::MarketObservation> findAll(int limit, int offset) = 0;
    virtual std::vector<domain::MarketObservation> findByNeighborhood(const std::string& neighborhood) = 0;
    virtual domain::MarketObservation save(const domain::MarketObservation& observation) = 0;
    virtual void update(const domain::MarketObservation& observation) = 0;
    virtual void deleteById(const domain::UUID& id) = 0;
    virtual std::vector<NeighborhoodStatDTO> computeNeighborhoodStats() = 0;
};

class ITransactionRepository {
public:
    virtual ~ITransactionRepository() = default;
    virtual std::optional<domain::Transaction> findById(const domain::UUID& id) = 0;
    virtual std::vector<domain::Transaction> findByPropertyId(const domain::UUID& propertyId) = 0;
    virtual std::vector<domain::Transaction> findByBrokerId(const domain::UUID& brokerId) = 0;
    virtual std::vector<domain::Transaction> findAll(int limit, int offset) = 0;
    virtual domain::Transaction save(const domain::Transaction& transaction) = 0;
    virtual void update(const domain::Transaction& transaction) = 0;
};

class IAuditLogRepository {
public:
    virtual ~IAuditLogRepository() = default;
    virtual domain::AuditLog save(const domain::AuditLog& log) = 0;
    virtual std::vector<domain::AuditLog> findByUserId(const domain::UUID& userId, int limit, int offset) = 0;
    virtual std::vector<domain::AuditLog> findByEntity(const std::string& entityType, const domain::UUID& entityId, int limit, int offset) = 0;
};

class IGameRepository {
public:
    virtual ~IGameRepository() = default;
    virtual std::optional<domain::Property> getCurrentRoundProperty() = 0;
    virtual std::optional<domain::GameGuess> findGuessByRoundAndUser(const domain::UUID& roundId, const domain::UUID& userId) = 0;
    virtual domain::GameGuess saveGuess(const domain::GameGuess& guess) = 0;
    virtual std::vector<LeaderboardEntryDTO> getLeaderboard(int limit) = 0;
    virtual std::vector<domain::GameGuess> findGuessesByUser(const domain::UUID& userId) = 0;
};

// Repository factory
class IRepositoryFactory {
public:
    virtual ~IRepositoryFactory() = default;
    virtual std::shared_ptr<IUserRepository> userRepository() = 0;
    virtual std::shared_ptr<IPropertyRepository> propertyRepository() = 0;
    virtual std::shared_ptr<IPropertyMediaRepository> propertyMediaRepository() = 0;
    virtual std::shared_ptr<IFavoriteRepository> favoriteRepository() = 0;
    virtual std::shared_ptr<IInquiryRepository> inquiryRepository() = 0;
    virtual std::shared_ptr<IPropertyViewRepository> propertyViewRepository() = 0;
    virtual std::shared_ptr<IContactEventRepository> contactEventRepository() = 0;
    virtual std::shared_ptr<IMarketObservationRepository> marketObservationRepository() = 0;
    virtual std::shared_ptr<ITransactionRepository> transactionRepository() = 0;
    virtual std::shared_ptr<IAuditLogRepository> auditLogRepository() = 0;
    virtual std::shared_ptr<IGameRepository> gameRepository() = 0;
};

} // namespace delala::application