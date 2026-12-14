#pragma once

#include <optional>
#include <vector>
#include <string>
#include <memory>
#include "../../../application/repository_interfaces.hpp"
#include "../../../domain/entities.hpp"
#include "../../../domain/value_objects.hpp"
#include "../../../domain/enums.hpp"

namespace delala::infrastructure::repositories {

class AuditLogRepository : public application::IAuditLogRepository {
private:
    std::shared_ptr<database::ConnectionPool> pool_;

    domain::AuditLog mapRowToAuditLog(const pqxx::row& row);

public:
    explicit AuditLogRepository(std::shared_ptr<database::ConnectionPool> pool);

    std::optional<domain::AuditLog> findById(const domain::UUID& id) override;
    std::vector<domain::AuditLog> findByUserId(const domain::UUID& userId, int limit, int offset) override;
    std::vector<domain::AuditLog> findByEntity(const std::string& entityType, const domain::UUID& entityId, int limit, int offset) override;
    std::vector<domain::AuditLog> findByAction(const std::string& action, int limit, int offset) override;
    std::vector<domain::AuditLog> findByDateRange(const std::chrono::system_clock::time_point& start,
                                                   const std::chrono::system_clock::time_point& end, int limit, int offset) override;
    int64_t countByUserId(const domain::UUID& userId) override;
    domain::AuditLog save(const domain::AuditLog& log) override;
    void deleteOldLogs(const std::chrono::system_clock::time_point& before) override;
};

} // namespace delala::infrastructure::repositories