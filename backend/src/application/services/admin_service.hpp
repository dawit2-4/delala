#pragma once

#include <optional>
#include <vector>
#include <string>
#include <memory>
#include "../dtos.hpp"
#include "../service_interfaces.hpp"
#include "../../domain/entities.hpp"
#include "../../domain/value_objects.hpp"
#include "../../domain/enums.hpp"

namespace delala::application::services {

class AdminService : public IAdminService {
private:
    std::shared_ptr<IUserRepository> userRepository_;
    std::shared_ptr<IPropertyRepository> propertyRepository_;
    std::shared_ptr<ITransactionRepository> transactionRepository_;
    std::shared_ptr<IAuditLogRepository> auditLogRepository_;
    std::shared_ptr<IPasswordHasher> passwordHasher_;

    void logAudit(const std::optional<domain::UUID>& userId, const std::string& action,
                  const std::string& entityType, const std::optional<domain::UUID>& entityId,
                  const std::string& ipAddress, const std::string& userAgent);

public:
    AdminService(std::shared_ptr<IUserRepository> userRepository,
                 std::shared_ptr<IPropertyRepository> propertyRepository,
                 std::shared_ptr<ITransactionRepository> transactionRepository,
                 std::shared_ptr<IAuditLogRepository> auditLogRepository,
                 std::shared_ptr<IPasswordHasher> passwordHasher);

    PaginatedResponse<UserResponse> getAllUsers(int page, int limit, const std::optional<domain::UserRole>& role) override;
    UserResponse updateUserRole(const domain::UUID& userId, domain::UserRole role,
                                 const std::string& ipAddress, const std::string& userAgent) override;
    void deactivateUser(const domain::UUID& userId, const std::string& ipAddress, const std::string& userAgent) override;
    void activateUser(const domain::UUID& userId, const std::string& ipAddress, const std::string& userAgent) override;
    PaginatedResponse<PropertyResponse> getAllProperties(int page, int limit, const std::optional<domain::PropertyStatus>& status) override;
    void featureProperty(const domain::UUID& propertyId, bool featured,
                          const std::string& ipAddress, const std::string& userAgent) override;
    void deleteProperty(const domain::UUID& propertyId, const std::string& ipAddress, const std::string& userAgent) override;
    PaginatedResponse<TransactionResponse> getAllTransactions(int page, int limit, const std::optional<domain::TransactionStatus>& status) override;
    TransactionResponse updateTransactionStatus(const domain::UUID& transactionId, domain::TransactionStatus status,
                                                 const std::string& ipAddress, const std::string& userAgent) override;
    PlatformStatsResponse getPlatformStats() override;
    PaginatedResponse<AuditLogResponse> getAuditLogs(int page, int limit,
                                                      const std::optional<std::string>& action,
                                                      const std::optional<domain::UUID>& userId) override;
};

} // namespace delala::application::services