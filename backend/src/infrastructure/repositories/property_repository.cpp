#include "property_repository.hpp"
#include "connection_pool.hpp"
#include <pqxx/pqxx>
#include <boost/uuid/uuid_io.hpp>
#include <algorithm>
#include <sstream>

namespace delala::infrastructure::repositories {

PropertyRepository::PropertyRepository(std::shared_ptr<database::ConnectionPool> pool) : pool_(pool) {}

domain::Property PropertyRepository::mapRowToProperty(const pqxx::row& row) {
    domain::Property prop;
    prop.id = domain::UUID(row["id"].as<std::string>());
    prop.brokerId = domain::UUID(row["broker_id"].as<std::string>());
    prop.title = row["title"].as<std::string>();
    prop.description = row["description"].is_null() ? "" : row["description"].as<std::string>();
    prop.propertyType = domain::propertyTypeFromString(row["property_type"].as<std::string>());
    prop.priceEtb = row["price_etb"].as<int64_t>();
    prop.currency = row["currency"].as<std::string>();
    prop.location = row["location"].is_null() ? "" : row["location"].as<std::string>();
    prop.neighborhood = row["neighborhood"].is_null() ? "" : row["neighborhood"].as<std::string>();
    prop.city = row["city"].as<std::string>();
    prop.areaSqm = row["area_sqm"].is_null() ? 0 : row["area_sqm"].as<int>();
    prop.bedrooms = row["bedrooms"].as<int>();
    prop.bathrooms = row["bathrooms"].as<int>();
    prop.parkingSpaces = row["parking_spaces"].as<int>();
    prop.status = domain::propertyStatusFromString(row["status"].as<std::string>());
    prop.isFeatured = row["is_featured"].as<bool>();
    prop.createdAt = row["created_at"].as<std::chrono::system_clock::time_point>();
    prop.updatedAt = row["updated_at"].as<std::chrono::system_clock::time_point>();
    return prop;
}

std::string PropertyRepository::buildWhereClause(const application::PropertyFilters& filters, std::vector<std::string>& params) {
    std::vector<std::string> conditions;
    int paramIndex = 1;

    if (filters.q) {
        conditions.push_back("(title ILIKE $" + std::to_string(paramIndex++) +
                           " OR description ILIKE $" + std::to_string(paramIndex++) +
                           " OR neighborhood ILIKE $" + std::to_string(paramIndex++) +
                           " OR city ILIKE $" + std::to_string(paramIndex++) + ")");
        std::string searchTerm = "%" + *filters.q + "%";
        params.push_back(searchTerm);
        params.push_back(searchTerm);
        params.push_back(searchTerm);
        params.push_back(searchTerm);
    }

    if (filters.propertyType) {
        conditions.push_back("property_type = $" + std::to_string(paramIndex++));
        params.push_back(domain::toString(*filters.propertyType));
    }

    if (filters.minPrice) {
        conditions.push_back("price_etb >= $" + std::to_string(paramIndex++));
        params.push_back(std::to_string(filters.minPrice->cents()));
    }

    if (filters.maxPrice) {
        conditions.push_back("price_etb <= $" + std::to_string(paramIndex++));
        params.push_back(std::to_string(filters.maxPrice->cents()));
    }

    if (filters.minBedrooms) {
        conditions.push_back("bedrooms >= $" + std::to_string(paramIndex++));
        params.push_back(std::to_string(*filters.minBedrooms));
    }

    if (filters.minBathrooms) {
        conditions.push_back("bathrooms >= $" + std::to_string(paramIndex++));
        params.push_back(std::to_string(*filters.minBathrooms));
    }

    if (filters.neighborhood) {
        conditions.push_back("neighborhood = $" + std::to_string(paramIndex++));
        params.push_back(*filters.neighborhood);
    }

    if (filters.city) {
        conditions.push_back("city = $" + std::to_string(paramIndex++));
        params.push_back(*filters.city);
    }

    if (filters.status) {
        conditions.push_back("status = $" + std::to_string(paramIndex++));
        params.push_back(domain::toString(*filters.status));
    }

    if (filters.featured) {
        conditions.push_back("is_featured = $" + std::to_string(paramIndex++));
        params.push_back(*filters.featured ? "true" : "false");
    }

    if (conditions.empty()) {
        return "";
    }

    return "WHERE " + std::accumulate(std::next(conditions.begin()), conditions.end(), conditions[0],
                                     [](const std::string& a, const std::string& b) { return a + " AND " + b; });
}

std::optional<domain::Property> PropertyRepository::findById(const domain::UUID& id) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT * FROM properties WHERE id = $1", id.toString());
    if (result.empty()) return std::nullopt;
    return mapRowToProperty(result[0]);
}

std::vector<domain::Property> PropertyRepository::findAll(const application::PropertyFilters& filters, int limit, int offset) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    std::vector<std::string> params;
    std::string whereClause = buildWhereClause(filters, params);

    std::string orderBy;
    if (filters.sort == "price_asc") {
        orderBy = "ORDER BY price_etb ASC";
    } else if (filters.sort == "price_desc") {
        orderBy = "ORDER BY price_etb DESC";
    } else {
        orderBy = "ORDER BY created_at DESC";
    }

    std::string query = "SELECT * FROM properties " + whereClause + " " + orderBy + " LIMIT $" +
                       std::to_string(params.size() + 1) + " OFFSET $" + std::to_string(params.size() + 2);

    params.push_back(std::to_string(limit));
    params.push_back(std::to_string(offset));

    // Build parameter vector for pqxx
    std::vector<const char*> paramPtrs;
    for (const auto& p : params) {
        paramPtrs.push_back(p.c_str());
    }

    pqxx::result result = txn.exec_prepared("", query, paramPtrs);
    std::vector<domain::Property> properties;
    for (const auto& row : result) {
        properties.push_back(mapRowToProperty(row));
    }
    return properties;
}

int64_t PropertyRepository::count(const application::PropertyFilters& filters) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    std::vector<std::string> params;
    std::string whereClause = buildWhereClause(filters, params);

    std::string query = "SELECT COUNT(*) FROM properties " + whereClause;

    std::vector<const char*> paramPtrs;
    for (const auto& p : params) {
        paramPtrs.push_back(p.c_str());
    }

    pqxx::result result = txn.exec_prepared("", query, paramPtrs);
    return result[0][0].as<int64_t>();
}

std::vector<domain::Property> PropertyRepository::findByBrokerId(const domain::UUID& brokerId,
                                                                 const application::PropertyFilters& filters,
                                                                 int limit, int offset) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    std::vector<std::string> params = {brokerId.toString()};
    std::string whereClause = buildWhereClause(filters, params);

    if (!whereClause.empty()) {
        whereClause = whereClause + " AND broker_id = $1";
    } else {
        whereClause = "WHERE broker_id = $1";
    }

    std::string orderBy;
    if (filters.sort == "price_asc") {
        orderBy = "ORDER BY price_etb ASC";
    } else if (filters.sort == "price_desc") {
        orderBy = "ORDER BY price_etb DESC";
    } else {
        orderBy = "ORDER BY created_at DESC";
    }

    std::string query = "SELECT * FROM properties " + whereClause + " " + orderBy + " LIMIT $" +
                       std::to_string(params.size() + 1) + " OFFSET $" + std::to_string(params.size() + 2);

    params.push_back(std::to_string(limit));
    params.push_back(std::to_string(offset));

    std::vector<const char*> paramPtrs;
    for (const auto& p : params) {
        paramPtrs.push_back(p.c_str());
    }

    pqxx::result result = txn.exec_prepared("", query, paramPtrs);
    std::vector<domain::Property> properties;
    for (const auto& row : result) {
        properties.push_back(mapRowToProperty(row));
    }
    return properties;
}

int64_t PropertyRepository::countByBrokerId(const domain::UUID& brokerId, const application::PropertyFilters& filters) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    std::vector<std::string> params = {brokerId.toString()};
    std::string whereClause = buildWhereClause(filters, params);

    if (!whereClause.empty()) {
        whereClause = whereClause + " AND broker_id = $1";
    } else {
        whereClause = "WHERE broker_id = $1";
    }

    std::string query = "SELECT COUNT(*) FROM properties " + whereClause;

    std::vector<const char*> paramPtrs;
    for (const auto& p : params) {
        paramPtrs.push_back(p.c_str());
    }

    pqxx::result result = txn.exec_prepared("", query, paramPtrs);
    return result[0][0].as<int64_t>();
}

std::vector<domain::Property> PropertyRepository::findFeatured(int limit) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM properties WHERE is_featured = true AND status = 'AVAILABLE' ORDER BY created_at DESC LIMIT $1", limit);
    std::vector<domain::Property> properties;
    for (const auto& row : result) {
        properties.push_back(mapRowToProperty(row));
    }
    return properties;
}

domain::Property PropertyRepository::save(const domain::Property& property) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    pqxx::result result = txn.exec_params(
        R"(INSERT INTO properties (id, broker_id, title, description, property_type, price_etb, currency,
                                   location, neighborhood, city, area_sqm, bedrooms, bathrooms, parking_spaces,
                                   status, is_featured, created_at, updated_at)
           VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)
           RETURNING *)",
        property.id.toString(),
        property.brokerId.toString(),
        property.title,
        property.description,
        domain::toString(property.propertyType),
        property.priceEtb,
        property.currency,
        property.location,
        property.neighborhood,
        property.city,
        property.areaSqm,
        property.bedrooms,
        property.bathrooms,
        property.parkingSpaces,
        domain::toString(property.status),
        property.isFeatured,
        pqxx::to_string(property.createdAt),
        pqxx::to_string(property.updatedAt)
    );

    txn.commit();
    return mapRowToProperty(result[0]);
}

void PropertyRepository::update(const domain::Property& property) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    txn.exec_params(
        R"(UPDATE properties SET title = $1, description = $2, property_type = $3, price_etb = $4,
              currency = $5, location = $6, neighborhood = $7, city = $8, area_sqm = $9,
              bedrooms = $10, bathrooms = $11, parking_spaces = $12, status = $13,
              is_featured = $14, updated_at = $15 WHERE id = $16)",
        property.title,
        property.description,
        domain::toString(property.propertyType),
        property.priceEtb,
        property.currency,
        property.location,
        property.neighborhood,
        property.city,
        property.areaSqm,
        property.bedrooms,
        property.bathrooms,
        property.parkingSpaces,
        domain::toString(property.status),
        property.isFeatured,
        pqxx::to_string(std::chrono::system_clock::now()),
        property.id.toString()
    );

    txn.commit();
}

void PropertyRepository::deleteById(const domain::UUID& id) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    txn.exec_params("DELETE FROM properties WHERE id = $1", id.toString());
    txn.commit();
}

void PropertyRepository::incrementViews(const domain::UUID& id) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    txn.exec_params("UPDATE properties SET views = views + 1 WHERE id = $1", id.toString());
    txn.commit();
}

std::vector<domain::Property> PropertyRepository::findSimilar(const domain::UUID& propertyId,
                                                              const domain::UUID& brokerId, int limit) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    // Get the property to find similar ones
    auto propOpt = findById(propertyId);
    if (!propOpt) return {};

    const auto& prop = *propOpt;

    pqxx::result result = txn.exec_params(
        R"(SELECT * FROM properties
           WHERE id != $1 AND broker_id = $2 AND property_type = $3 AND status = 'AVAILABLE'
           ORDER BY ABS(price_etb - $4) ASC, created_at DESC LIMIT $5)",
        propertyId.toString(),
        brokerId.toString(),
        domain::toString(prop.propertyType),
        prop.priceEtb,
        limit
    );

    std::vector<domain::Property> properties;
    for (const auto& row : result) {
        properties.push_back(mapRowToProperty(row));
    }
    return properties;
}

} // namespace delala::infrastructure::repositories