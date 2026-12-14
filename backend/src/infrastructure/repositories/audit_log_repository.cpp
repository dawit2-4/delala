#include "audit_log_repository.hpp"
#include "connection_pool.hpp"
#include <pqxx/pqxx>
#include <boost/uuid/uuid_io.hpp>

namespace delala::infrastructure::repositories {

AuditLogRepository::AuditLogRepository(std::shared_ptr<database::ConnectionPool> pool) : pool_(pool) {}

domain::AuditLog AuditLogRepository::mapRowToAuditLog(const pqxx::row& row) {
    domain::AuditLog log;
    log.id = domain::UUID(row["id"].as<std::string>());
    log.userId = row["user_id"].is_null() ? std::nullopt : std::optional<domain::UUID>(domain::UUID(row["user_id"].as<std::string>()));
    log.action = row["action"].as<std::string>();
    log.entityType = row["entity_type"].as<std::string>();
    log.entityId = row["entity_id"].is_null() ? std::nullopt : std::optional<domain::UUID>(domain::UUID(row["entity_id"].as<std::string>()));
    log.oldValues = row["old_values"].is_null() ? std::nullopt : std::optional<std::string>(row["old_values"].as<std::string>());
    log.newValues = row["new_values"].is_null() ? std::nullopt : std::optional<std::string>(row["new_values"].as<std::string>());
    log.ipAddress = row["ip_address"].is_null() ? "" : row["ip_address"].as<std::string>();
    log.userAgent = row["user_agent"].is_null() ? "" : row["user_agent"].as<std::string>();
    log.createdAt = row["created_at"].as<std::chrono::system_clock::time_point>();
    return log;
}

std::optional<domain::AuditLog> AuditLogRepository::findById(const domain::UUID& id) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT * FROM audit_logs WHERE id = $1", id.toString());
    if (result.empty()) return std::nullopt;
    return mapRowToAuditLog(result[0]);
}

std::vector<domain::AuditLog> AuditLogRepository::findByUserId(const domain::UUID& userId, int limit, int offset) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM audit_logs WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3",
        userId.toString(), limit, offset);
    std::vector<domain::AuditLog> logs;
    for (const auto& row : result) {
        logs.push_back(mapRowToAuditLog(row));
    }
    return logs;
}

std::vector<domain::AuditLog> AuditLogRepository::findByEntity(const std::string& entityType, const domain::UUID& entityId, int limit, int offset) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM audit_logs WHERE entity_type = $1 AND entity_id = $2 ORDER BY created_at DESC LIMIT $3 OFFSET $4",
        entityType, entityId.toString(), limit, offset);
    std::vector<domain::AuditLog> logs;
    for (const auto& row : result) {
        logs.push_back(mapRowToAuditLog(row));
    }
    return logs;
}

std::vector<domain::AuditLog> AuditLogRepository::findByAction(const std::string& action, int limit, int offset) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM audit_logs WHERE action = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3",
        action, limit, offset);
    std::vector<domain::AuditLog> logs;
    for (const auto& row : result) {
        logs.push_back(mapRowToAuditLog(row));
    }
    return logs;
}

std::vector<domain::AuditLog> AuditLogRepository::findByDateRange(const std::chrono::system_clock::time_point& start,
                                                                   const std::chrono::system_clock::time_point& end, int limit, int offset) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM audit_logs WHERE created_at >= $1 AND created_at <= $2 ORDER BY created_at DESC LIMIT $3 OFFSET $4",
        pqxx::to_string(start), pqxx::to_string(end), limit, offset);
    std::vector<domain::AuditLog> logs;
    for (const auto& row : result) {
        logs.push_back(mapRowToAuditLog(row));
    }
    return logs;
}

int64_t AuditLogRepository::countByUserId(const domain::UUID& userId) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT COUNT(*) FROM audit_logs WHERE user_id = $1", userId.toString());
    return result[0][0].as<int64_t>();
}

domain::AuditLog AuditLogRepository::save(const domain::AuditLog& log) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    pqxx::result result = txn.exec_params(
        R"(INSERT INTO audit_logs (id, user_id, action, entity_type, entity_id, old_values, new_values, ip_address, user_agent, created_at)
           VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
           RETURNING *)",
        log.id.toString(),
        log.userId.has_value() ? log.userId->toString() : "",
        log.action,
        log.entityType,
        log.entityId.has_value() ? log.entityId->toString() : "",
        log.oldValues.value_or(""),
        log.newValues.value_or(""),
        log.ipAddress,
        log.userAgent,
        pqxx::to_string(log.createdAt)
    );

    txn.commit();
    return mapRowToAuditLog(result[0]);
}

void AuditLogRepository::deleteOldLogs(const std::chrono::system_clock::time_point& before) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    txn.exec_params("DELETE FROM audit_logs WHERE created_at < $1", pqxx::to_string(before));
    txn.commit();
}

} // namespace delala::infrastructure::repositories