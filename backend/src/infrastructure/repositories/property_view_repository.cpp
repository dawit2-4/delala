#include "property_view_repository.hpp"
#include "connection_pool.hpp"
#include <pqxx/pqxx>
#include <boost/uuid/uuid_io.hpp>

namespace delala::infrastructure::repositories {

PropertyViewRepository::PropertyViewRepository(std::shared_ptr<database::ConnectionPool> pool) : pool_(pool) {}

domain::PropertyView PropertyViewRepository::mapRowToView(const pqxx::row& row) {
    domain::PropertyView view;
    view.id = domain::UUID(row["id"].as<std::string>());
    view.propertyId = domain::UUID(row["property_id"].as<std::string>());
    view.userId = row["user_id"].is_null() ? std::nullopt : std::optional<domain::UUID>(domain::UUID(row["user_id"].as<std::string>()));
    view.ipAddress = row["ip_address"].is_null() ? "" : row["ip_address"].as<std::string>();
    view.userAgent = row["user_agent"].is_null() ? "" : row["user_agent"].as<std::string>();
    view.viewedAt = row["viewed_at"].as<std::chrono::system_clock::time_point>();
    return view;
}

std::optional<domain::PropertyView> PropertyViewRepository::findById(const domain::UUID& id) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT * FROM property_views WHERE id = $1", id.toString());
    if (result.empty()) return std::nullopt;
    return mapRowToView(result[0]);
}

std::vector<domain::PropertyView> PropertyViewRepository::findByPropertyId(const domain::UUID& propertyId, int limit, int offset) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM property_views WHERE property_id = $1 ORDER BY viewed_at DESC LIMIT $2 OFFSET $3",
        propertyId.toString(), limit, offset);
    std::vector<domain::PropertyView> views;
    for (const auto& row : result) {
        views.push_back(mapRowToView(row));
    }
    return views;
}

std::vector<domain::PropertyView> PropertyViewRepository::findByUserId(const domain::UUID& userId, int limit, int offset) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM property_views WHERE user_id = $1 ORDER BY viewed_at DESC LIMIT $2 OFFSET $3",
        userId.toString(), limit, offset);
    std::vector<domain::PropertyView> views;
    for (const auto& row : result) {
        views.push_back(mapRowToView(row));
    }
    return views;
}

int64_t PropertyViewRepository::countByPropertyId(const domain::UUID& propertyId) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT COUNT(*) FROM property_views WHERE property_id = $1", propertyId.toString());
    return result[0][0].as<int64_t>();
}

int64_t PropertyViewRepository::countUniqueViewersByPropertyId(const domain::UUID& propertyId) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT COUNT(DISTINCT user_id) FROM property_views WHERE property_id = $1 AND user_id IS NOT NULL", propertyId.toString());
    return result[0][0].as<int64_t>();
}

domain::PropertyView PropertyViewRepository::save(const domain::PropertyView& view) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    pqxx::result result = txn.exec_params(
        R"(INSERT INTO property_views (id, property_id, user_id, ip_address, user_agent, viewed_at)
           VALUES ($1, $2, $3, $4, $5, $6)
           RETURNING *)",
        view.id.toString(),
        view.propertyId.toString(),
        view.userId.has_value() ? view.userId->toString() : "",
        view.ipAddress,
        view.userAgent,
        pqxx::to_string(view.viewedAt)
    );

    txn.commit();
    return mapRowToView(result[0]);
}

std::vector<domain::PropertyView> PropertyViewRepository::findByPropertyAndDateRange(const domain::UUID& propertyId,
                                                                                      const std::chrono::system_clock::time_point& start,
                                                                                      const std::chrono::system_clock::time_point& end) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM property_views WHERE property_id = $1 AND viewed_at >= $2 AND viewed_at <= $3 ORDER BY viewed_at ASC",
        propertyId.toString(),
        pqxx::to_string(start),
        pqxx::to_string(end)
    );
    std::vector<domain::PropertyView> views;
    for (const auto& row : result) {
        views.push_back(mapRowToView(row));
    }
    return views;
}

std::vector<domain::PropertyView> PropertyViewRepository::findByBrokerAndDateRange(const domain::UUID& brokerId,
                                                                                    const std::chrono::system_clock::time_point& start,
                                                                                    const std::chrono::system_clock::time_point& end) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        R"(SELECT pv.* FROM property_views pv
           JOIN properties p ON pv.property_id = p.id
           WHERE p.broker_id = $1 AND pv.viewed_at >= $2 AND pv.viewed_at <= $3
           ORDER BY pv.viewed_at ASC)",
        brokerId.toString(),
        pqxx::to_string(start),
        pqxx::to_string(end)
    );
    std::vector<domain::PropertyView> views;
    for (const auto& row : result) {
        views.push_back(mapRowToView(row));
    }
    return views;
}

} // namespace delala::infrastructure::repositories