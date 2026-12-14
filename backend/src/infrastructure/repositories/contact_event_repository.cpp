#include "contact_event_repository.hpp"
#include "connection_pool.hpp"
#include <pqxx/pqxx>
#include <boost/uuid/uuid_io.hpp>

namespace delala::infrastructure::repositories {

ContactEventRepository::ContactEventRepository(std::shared_ptr<database::ConnectionPool> pool) : pool_(pool) {}

domain::ContactEvent ContactEventRepository::mapRowToContactEvent(const pqxx::row& row) {
    domain::ContactEvent event;
    event.id = domain::UUID(row["id"].as<std::string>());
    event.propertyId = domain::UUID(row["property_id"].as<std::string>());
    event.userId = domain::UUID(row["user_id"].as<std::string>());
    event.brokerId = domain::UUID(row["broker_id"].as<std::string>());
    event.contactType = domain::contactTypeFromString(row["contact_type"].as<std::string>());
    event.accessedAt = row["accessed_at"].as<std::chrono::system_clock::time_point>();
    return event;
}

std::optional<domain::ContactEvent> ContactEventRepository::findById(const domain::UUID& id) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT * FROM contact_events WHERE id = $1", id.toString());
    if (result.empty()) return std::nullopt;
    return mapRowToContactEvent(result[0]);
}

std::vector<domain::ContactEvent> ContactEventRepository::findByPropertyId(const domain::UUID& propertyId, int limit, int offset) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM contact_events WHERE property_id = $1 ORDER BY accessed_at DESC LIMIT $2 OFFSET $3",
        propertyId.toString(), limit, offset);
    std::vector<domain::ContactEvent> events;
    for (const auto& row : result) {
        events.push_back(mapRowToContactEvent(row));
    }
    return events;
}

std::vector<domain::ContactEvent> ContactEventRepository::findByUserId(const domain::UUID& userId, int limit, int offset) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM contact_events WHERE user_id = $1 ORDER BY accessed_at DESC LIMIT $2 OFFSET $3",
        userId.toString(), limit, offset);
    std::vector<domain::ContactEvent> events;
    for (const auto& row : result) {
        events.push_back(mapRowToContactEvent(row));
    }
    return events;
}

std::vector<domain::ContactEvent> ContactEventRepository::findByBrokerId(const domain::UUID& brokerId, int limit, int offset) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM contact_events WHERE broker_id = $1 ORDER BY accessed_at DESC LIMIT $2 OFFSET $3",
        brokerId.toString(), limit, offset);
    std::vector<domain::ContactEvent> events;
    for (const auto& row : result) {
        events.push_back(mapRowToContactEvent(row));
    }
    return events;
}

int64_t ContactEventRepository::countByPropertyId(const domain::UUID& propertyId) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT COUNT(*) FROM contact_events WHERE property_id = $1", propertyId.toString());
    return result[0][0].as<int64_t>();
}

int64_t ContactEventRepository::countByBrokerId(const domain::UUID& brokerId) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT COUNT(*) FROM contact_events WHERE broker_id = $1", brokerId.toString());
    return result[0][0].as<int64_t>();
}

domain::ContactEvent ContactEventRepository::save(const domain::ContactEvent& event) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    pqxx::result result = txn.exec_params(
        R"(INSERT INTO contact_events (id, property_id, user_id, broker_id, contact_type, accessed_at)
           VALUES ($1, $2, $3, $4, $5, $6)
           RETURNING *)",
        event.id.toString(),
        event.propertyId.toString(),
        event.userId.toString(),
        event.brokerId.toString(),
        domain::toString(event.contactType),
        pqxx::to_string(event.accessedAt)
    );

    txn.commit();
    return mapRowToContactEvent(result[0]);
}

std::vector<domain::ContactEvent> ContactEventRepository::findByPropertyAndType(const domain::UUID& propertyId, domain::ContactType type) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM contact_events WHERE property_id = $1 AND contact_type = $2 ORDER BY accessed_at DESC",
        propertyId.toString(), domain::toString(type));
    std::vector<domain::ContactEvent> events;
    for (const auto& row : result) {
        events.push_back(mapRowToContactEvent(row));
    }
    return events;
}

std::vector<domain::ContactEvent> ContactEventRepository::findByBrokerAndDateRange(const domain::UUID& brokerId,
                                                                                    const std::chrono::system_clock::time_point& start,
                                                                                    const std::chrono::system_clock::time_point& end) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM contact_events WHERE broker_id = $1 AND accessed_at >= $2 AND accessed_at <= $3 ORDER BY accessed_at ASC",
        brokerId.toString(),
        pqxx::to_string(start),
        pqxx::to_string(end)
    );
    std::vector<domain::ContactEvent> events;
    for (const auto& row : result) {
        events.push_back(mapRowToContactEvent(row));
    }
    return events;
}

} // namespace delala::infrastructure::repositories