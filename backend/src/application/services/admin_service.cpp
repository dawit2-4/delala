#include "admin_service.hpp"
#include <boost/uuid/random_generator.hpp>
#include <boost/uuid/uuid_io.hpp>
#include <chrono>

namespace delala::application::services {

AdminService::AdminService(std::shared_ptr<IUserRepository> userRepository,
                           std::shared_ptr<IPropertyRepository> propertyRepository,
                           std::shared_ptr<ITransactionRepository> transactionRepository,
                           std::shared_ptr<IAuditLogRepository> auditLogRepository,
                           std::shared_ptr<IPasswordHasher> passwordHasher)
    : userRepository_(userRepository), propertyRepository_(propertyRepository), transactionRepository_(transactionRepository),
      auditLogRepository_(auditLogRepository), passwordHasher_(passwordHasher) {}

void AdminService::logAudit(const std::optional<domain::UUID>& userId, const std::string& action,
                            const std::string& entityType, const std::optional<domain::UUID>& entityId,
                            const std::string& ipAddress, const std::string& userAgent) {
    domain::AuditLog log;
    log.id = domain::UUID(boost::uuids::random_generator()());
    log.userId = userId;
    log.action = action;
    log.entityType = entityType;
    log.entityId = entityId;
    log.ipAddress = ipAddress;
    log.userAgent = userAgent;
    log.createdAt = std::chrono::system_clock::now();
    auditLogRepository_->save(log);
}

PaginatedResponse<UserResponse> AdminService::getAllUsers(int page, int limit, const std::optional<domain::UserRole>& role) {
    int offset = (page - 1) * limit;
    std::vector<domain::User> users;

    if (role) {
        users = userRepository_->findByRole(*role);
        // Apply pagination manually since repository doesn't support it for role queries
        int start = std::min(offset, static_cast<int>(users.size()));
        int end = std::min(offset + limit, static_cast<int>(users.size()));
        users = std::vector<domain::User>(users.begin() + start, users.begin() + end);
    } else {
        users = userRepository_->findAll(limit, offset);
    }

    int64_t total = role ? userRepository_->countByRole(*role) : 0; // Would need countAll method

    std::vector<UserResponse> responses;
    for (const auto& user : users) {
        responses.push_back(UserResponse{
            .id = user.id.toString(),
            .fullName = user.fullName,
            .phoneNumber = user.phoneNumber,
            .email = user.email.value_or(""),
            .role = domain::toString(user.role),
            .isActive = user.isActive,
            .createdAt = user.createdAt
        });
    }

    PaginatedResponse<UserResponse> paginated;
    paginated.data = responses;
    paginated.page = page;
    paginated.limit = limit;
    paginated.total = total;
    paginated.totalPages = (total + limit - 1) / limit;
    return paginated;
}

UserResponse AdminService::updateUserRole(const domain::UUID& userId, domain::UserRole role,
                                           const std::string& ipAddress, const std::string& userAgent) {
    auto userOpt = userRepository_->findById(userId);
    if (!userOpt) {
        throw domain::NotFoundException("User not found");
    }

    auto user = *userOpt;
    user.role = role;
    user.updatedAt = std::chrono::system_clock::now();
    userRepository_->update(user);

    logAudit(std::nullopt, "USER_ROLE_UPDATED", "User", userId, ipAddress, userAgent);

    return UserResponse{
        .id = user.id.toString(),
        .fullName = user.fullName,
        .phoneNumber = user.phoneNumber,
        .email = user.email.value_or(""),
        .role = domain::toString(user.role),
        .isActive = user.isActive,
        .createdAt = user.createdAt
    };
}

void AdminService::deactivateUser(const domain::UUID& userId, const std::string& ipAddress, const std::string& userAgent) {
    auto userOpt = userRepository_->findById(userId);
    if (!userOpt) {
        throw domain::NotFoundException("User not found");
    }

    auto user = *userOpt;
    user.isActive = false;
    user.updatedAt = std::chrono::system_clock::now();
    userRepository_->update(user);

    logAudit(std::nullopt, "USER_DEACTIVATED", "User", userId, ipAddress, userAgent);
}

void AdminService::activateUser(const domain::UUID& userId, const std::string& ipAddress, const std::string& userAgent) {
    auto userOpt = userRepository_->findById(userId);
    if (!userOpt) {
        throw domain::NotFoundException("User not found");
    }

    auto user = *userOpt;
    user.isActive = true;
    user.updatedAt = std::chrono::system_clock::now();
    userRepository_->update(user);

    logAudit(std::nullopt, "USER_ACTIVATED", "User", userId, ipAddress, userAgent);
}

PaginatedResponse<PropertyResponse> AdminService::getAllProperties(int page, int limit, const std::optional<domain::PropertyStatus>& status) {
    application::PropertyFilters filters;
    if (status) filters.status = *status;

    int offset = (page - 1) * limit;
    auto properties = propertyRepository_->findAll(filters, limit, offset);
    int64_t total = propertyRepository_->count(filters);

    std::vector<PropertyResponse> responses;
    for (const auto& property : properties) {
        responses.push_back(PropertyResponse{
            .id = property.id.toString(),
            .brokerId = property.brokerId.toString(),
            .title = property.title,
            .description = property.description,
            .propertyType = domain::toString(property.propertyType),
            .priceEtb = domain::Money(property.priceEtb, property.currency),
            .location = property.location,
            .neighborhood = property.neighborhood,
            .city = property.city,
            .areaSqm = property.areaSqm,
            .bedrooms = property.bedrooms,
            .bathrooms = property.bathrooms,
            .parkingSpaces = property.parkingSpaces,
            .status = domain::toString(property.status),
            .isFeatured = property.isFeatured,
            .views = 0,
            .createdAt = property.createdAt,
            .updatedAt = property.updatedAt
        });
    }

    PaginatedResponse<PropertyResponse> paginated;
    paginated.data = responses;
    paginated.page = page;
    paginated.limit = limit;
    paginated.total = total;
    paginated.totalPages = (total + limit - 1) / limit;
    return paginated;
}

void AdminService::featureProperty(const domain::UUID& propertyId, bool featured,
                                    const std::string& ipAddress, const std::string& userAgent) {
    auto propOpt = propertyRepository_->findById(propertyId);
    if (!propOpt) {
        throw domain::NotFoundException("Property not found");
    }

    auto property = *propOpt;
    property.isFeatured = featured;
    property.updatedAt = std::chrono::system_clock::now();
    propertyRepository_->update(property);

    logAudit(std::nullopt, featured ? "PROPERTY_FEATURED" : "PROPERTY_UNFEATURED", "Property", propertyId, ipAddress, userAgent);
}

void AdminService::deleteProperty(const domain::UUID& propertyId, const std::string& ipAddress, const std::string& userAgent) {
    auto propOpt = propertyRepository_->findById(propertyId);
    if (!propOpt) {
        throw domain::NotFoundException("Property not found");
    }

    propertyRepository_->deleteById(propertyId);

    logAudit(std::nullopt, "PROPERTY_DELETED_ADMIN", "Property", propertyId, ipAddress, userAgent);
}

PaginatedResponse<TransactionResponse> AdminService::getAllTransactions(int page, int limit, const std::optional<domain::TransactionStatus>& status) {
    std::vector<domain::Transaction> transactions;

    if (status) {
        transactions = transactionRepository_->findByStatus(*status, limit, (page - 1) * limit);
    } else {
        // Would need findAll method in repository
        transactions = transactionRepository_->findByStatus(domain::TransactionStatus::PENDING, limit, (page - 1) * limit);
    }

    int64_t total = 0; // Would need count method

    std::vector<TransactionResponse> responses;
    for (const auto& txn : transactions) {
        responses.push_back(TransactionResponse{
            .id = txn.id.toString(),
            .propertyId = txn.propertyId.toString(),
            .buyerId = txn.buyerId.toString(),
            .sellerId = txn.sellerId.toString(),
            .brokerId = txn.brokerId.toString(),
            .amount = domain::Money(txn.amount, txn.currency),
            .status = domain::toString(txn.status),
            .transactionType = domain::toString(txn.transactionType),
            .reference = txn.reference,
            .description = txn.description,
            .completedAt = txn.completedAt,
            .createdAt = txn.createdAt
        });
    }

    PaginatedResponse<TransactionResponse> paginated;
    paginated.data = responses;
    paginated.page = page;
    paginated.limit = limit;
    paginated.total = total;
    paginated.totalPages = (total + limit - 1) / limit;
    return paginated;
}

TransactionResponse AdminService::updateTransactionStatus(const domain::UUID& transactionId, domain::TransactionStatus status,
                                                           const std::string& ipAddress, const std::string& userAgent) {
    auto txnOpt = transactionRepository_->findById(transactionId);
    if (!txnOpt) {
        throw domain::NotFoundException("Transaction not found");
    }

    auto txn = *txnOpt;
    txn.status = status;
    if (status == domain::TransactionStatus::COMPLETED) {
        txn.completedAt = std::chrono::system_clock::now();
    }
    txn.updatedAt = std::chrono::system_clock::now();
    transactionRepository_->update(txn);

    logAudit(std::nullopt, "TRANSACTION_STATUS_UPDATED", "Transaction", transactionId, ipAddress, userAgent);

    return TransactionResponse{
        .id = txn.id.toString(),
        .propertyId = txn.propertyId.toString(),
        .buyerId = txn.buyerId.toString(),
        .sellerId = txn.sellerId.toString(),
        .brokerId = txn.brokerId.toString(),
        .amount = domain::Money(txn.amount, txn.currency),
        .status = domain::toString(txn.status),
        .transactionType = domain::toString(txn.transactionType),
        .reference = txn.reference,
        .description = txn.description,
        .completedAt = txn.completedAt,
        .createdAt = txn.createdAt
    };
}

PlatformStatsResponse AdminService::getPlatformStats() {
    PlatformStatsResponse response;
    response.totalUsers = userRepository_->countByRole(domain::UserRole::CUSTOMER) +
                         userRepository_->countByRole(domain::UserRole::DELALA) +
                         userRepository_->countByRole(domain::UserRole::SUPER_ADMIN);
    response.totalBrokers = userRepository_->countByRole(domain::UserRole::DELALA);
    response.totalProperties = 0; // Would need countAll in property repo
    response.totalTransactions = 0; // Would need countAll in transaction repo
    response.totalVolume = 0;
    response.activeUsers = 0;
    response.newUsersThisMonth = 0;
    response.propertiesByStatus.clear();
    response.transactionsByStatus.clear();
    return response;
}

PaginatedResponse<AuditLogResponse> AdminService::getAuditLogs(int page, int limit,
                                                                const std::optional<std::string>& action,
                                                                const std::optional<domain::UUID>& userId) {
    std::vector<domain::AuditLog> logs;

    if (userId) {
        logs = auditLogRepository_->findByUserId(*userId, limit, (page - 1) * limit);
    } else if (action) {
        logs = auditLogRepository_->findByAction(*action, limit, (page - 1) * limit);
    } else {
        logs = auditLogRepository_->findByDateRange(
            std::chrono::system_clock::now() - std::chrono::hours(24 * 30),
            std::chrono::system_clock::now(), limit, (page - 1) * limit);
    }

    int64_t total = userId ? auditLogRepository_->countByUserId(*userId) : 0;

    std::vector<AuditLogResponse> responses;
    for (const auto& log : logs) {
        responses.push_back(AuditLogResponse{
            .id = log.id.toString(),
            .userId = log.userId ? log.userId->toString() : "",
            .action = log.action,
            .entityType = log.entityType,
            .entityId = log.entityId ? log.entityId->toString() : "",
            .oldValues = log.oldValues,
            .newValues = log.newValues,
            .ipAddress = log.ipAddress,
            .userAgent = log.userAgent,
            .createdAt = log.createdAt
        });
    }

    PaginatedResponse<AuditLogResponse> paginated;
    paginated.data = responses;
    paginated.page = page;
    paginated.limit = limit;
    paginated.total = total;
    paginated.totalPages = (total + limit - 1) / limit;
    return paginated;
}

} // namespace delala::application::services