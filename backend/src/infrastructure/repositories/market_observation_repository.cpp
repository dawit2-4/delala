#include "market_observation_repository.hpp"
#include "connection_pool.hpp"
#include <pqxx/pqxx>
#include <boost/uuid/uuid_io.hpp>

namespace delala::infrastructure::repositories {

MarketObservationRepository::MarketObservationRepository(std::shared_ptr<database::ConnectionPool> pool) : pool_(pool) {}

domain::MarketObservation MarketObservationRepository::mapRowToObservation(const pqxx::row& row) {
    domain::MarketObservation obs;
    obs.id = domain::UUID(row["id"].as<std::string>());
    obs.propertyId = row["property_id"].is_null() ? std::nullopt : std::optional<domain::UUID>(domain::UUID(row["property_id"].as<std::string>()));
    obs.city = row["city"].as<std::string>();
    obs.neighborhood = row["neighborhood"].is_null() ? "" : row["neighborhood"].as<std::string>();
    obs.propertyType = domain::propertyTypeFromString(row["property_type"].as<std::string>());
    obs.avgPricePerSqm = row["avg_price_per_sqm"].as<int64_t>();
    obs.medianPrice = row["median_price"].as<int64_t>();
    obs.sampleSize = row["sample_size"].as<int>();
    obs.periodStart = row["period_start"].as<std::chrono::system_clock::time_point>();
    obs.periodEnd = row["period_end"].as<std::chrono::system_clock::time_point>();
    obs.createdAt = row["created_at"].as<std::chrono::system_clock::time_point>();
    return obs;
}

std::optional<domain::MarketObservation> MarketObservationRepository::findById(const domain::UUID& id) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT * FROM market_observations WHERE id = $1", id.toString());
    if (result.empty()) return std::nullopt;
    return mapRowToObservation(result[0]);
}

std::vector<domain::MarketObservation> MarketObservationRepository::findByPropertyId(const domain::UUID& propertyId) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM market_observations WHERE property_id = $1 ORDER BY period_start DESC", propertyId.toString());
    std::vector<domain::MarketObservation> observations;
    for (const auto& row : result) {
        observations.push_back(mapRowToObservation(row));
    }
    return observations;
}

std::vector<domain::MarketObservation> MarketObservationRepository::findByCity(const std::string& city) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM market_observations WHERE city = $1 ORDER BY period_start DESC", city);
    std::vector<domain::MarketObservation> observations;
    for (const auto& row : result) {
        observations.push_back(mapRowToObservation(row));
    }
    return observations;
}

std::vector<domain::MarketObservation> MarketObservationRepository::findByNeighborhood(const std::string& neighborhood, const std::string& city) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM market_observations WHERE neighborhood = $1 AND city = $2 ORDER BY period_start DESC", neighborhood, city);
    std::vector<domain::MarketObservation> observations;
    for (const auto& row : result) {
        observations.push_back(mapRowToObservation(row));
    }
    return observations;
}

std::vector<domain::MarketObservation> MarketObservationRepository::findByPropertyType(domain::PropertyType propertyType) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM market_observations WHERE property_type = $1 ORDER BY period_start DESC", domain::toString(propertyType));
    std::vector<domain::MarketObservation> observations;
    for (const auto& row : result) {
        observations.push_back(mapRowToObservation(row));
    }
    return observations;
}

std::vector<domain::MarketObservation> MarketObservationRepository::findRecent(int days, int limit) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    auto cutoff = std::chrono::system_clock::now() - std::chrono::hours(24 * days);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM market_observations WHERE period_end >= $1 ORDER BY period_start DESC LIMIT $2",
        pqxx::to_string(cutoff), limit);
    std::vector<domain::MarketObservation> observations;
    for (const auto& row : result) {
        observations.push_back(mapRowToObservation(row));
    }
    return observations;
}

domain::MarketObservation MarketObservationRepository::save(const domain::MarketObservation& observation) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    pqxx::result result = txn.exec_params(
        R"(INSERT INTO market_observations (id, property_id, city, neighborhood, property_type, avg_price_per_sqm, median_price, sample_size, period_start, period_end, created_at)
           VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
           RETURNING *)",
        observation.id.toString(),
        observation.propertyId.has_value() ? observation.propertyId->toString() : "",
        observation.city,
        observation.neighborhood,
        domain::toString(observation.propertyType),
        observation.avgPricePerSqm,
        observation.medianPrice,
        observation.sampleSize,
        pqxx::to_string(observation.periodStart),
        pqxx::to_string(observation.periodEnd),
        pqxx::to_string(observation.createdAt)
    );

    txn.commit();
    return mapRowToObservation(result[0]);
}

void MarketObservationRepository::update(const domain::MarketObservation& observation) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    txn.exec_params(
        R"(UPDATE market_observations SET property_id = $1, city = $2, neighborhood = $3, property_type = $4,
              avg_price_per_sqm = $5, median_price = $6, sample_size = $7, period_start = $8, period_end = $9 WHERE id = $10)",
        observation.propertyId.has_value() ? observation.propertyId->toString() : "",
        observation.city,
        observation.neighborhood,
        domain::toString(observation.propertyType),
        observation.avgPricePerSqm,
        observation.medianPrice,
        observation.sampleSize,
        pqxx::to_string(observation.periodStart),
        pqxx::to_string(observation.periodEnd),
        observation.id.toString()
    );

    txn.commit();
}

void MarketObservationRepository::deleteById(const domain::UUID& id) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    txn.exec_params("DELETE FROM market_observations WHERE id = $1", id.toString());
    txn.commit();
}

std::optional<domain::MarketObservation> MarketObservationRepository::findLatestByPropertyId(const domain::UUID& propertyId) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM market_observations WHERE property_id = $1 ORDER BY period_start DESC LIMIT 1", propertyId.toString());
    if (result.empty()) return std::nullopt;
    return mapRowToObservation(result[0]);
}

} // namespace delala::infrastructure::repositories