#include "favorite_repository.hpp"
#include "connection_pool.hpp"
#include <pqxx/pqxx>
#include <boost/uuid/uuid_io.hpp>

namespace delala::infrastructure::repositories {

FavoriteRepository::FavoriteRepository(std::shared_ptr<database::ConnectionPool> pool) : pool_(pool) {}

domain::Favorite FavoriteRepository::mapRowToFavorite(const pqxx::row& row) {
    domain::Favorite favorite;
    favorite.id = domain::UUID(row["id"].as<std::string>());
    favorite.userId = domain::UUID(row["user_id"].as<std::string>());
    favorite.propertyId = domain::UUID(row["property_id"].as<std::string>());
    favorite.createdAt = row["created_at"].as<std::chrono::system_clock::time_point>();
    return favorite;
}

std::optional<domain::Favorite> FavoriteRepository::findById(const domain::UUID& id) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT * FROM favorites WHERE id = $1", id.toString());
    if (result.empty()) return std::nullopt;
    return mapRowToFavorite(result[0]);
}

std::vector<domain::Favorite> FavoriteRepository::findByUserId(const domain::UUID& userId, int limit, int offset) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM favorites WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3",
        userId.toString(), limit, offset);
    std::vector<domain::Favorite> favorites;
    for (const auto& row : result) {
        favorites.push_back(mapRowToFavorite(row));
    }
    return favorites;
}

std::optional<domain::Favorite> FavoriteRepository::findByUserAndProperty(const domain::UUID& userId, const domain::UUID& propertyId) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM favorites WHERE user_id = $1 AND property_id = $2", userId.toString(), propertyId.toString());
    if (result.empty()) return std::nullopt;
    return mapRowToFavorite(result[0]);
}

int64_t FavoriteRepository::countByUserId(const domain::UUID& userId) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT COUNT(*) FROM favorites WHERE user_id = $1", userId.toString());
    return result[0][0].as<int64_t>();
}

domain::Favorite FavoriteRepository::save(const domain::Favorite& favorite) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    pqxx::result result = txn.exec_params(
        R"(INSERT INTO favorites (id, user_id, property_id, created_at)
           VALUES ($1, $2, $3, $4)
           RETURNING *)",
        favorite.id.toString(),
        favorite.userId.toString(),
        favorite.propertyId.toString(),
        pqxx::to_string(favorite.createdAt)
    );

    txn.commit();
    return mapRowToFavorite(result[0]);
}

void FavoriteRepository::deleteById(const domain::UUID& id) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    txn.exec_params("DELETE FROM favorites WHERE id = $1", id.toString());
    txn.commit();
}

void FavoriteRepository::deleteByUserAndProperty(const domain::UUID& userId, const domain::UUID& propertyId) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    txn.exec_params("DELETE FROM favorites WHERE user_id = $1 AND property_id = $2", userId.toString(), propertyId.toString());
    txn.commit();
}

bool FavoriteRepository::existsByUserAndProperty(const domain::UUID& userId, const domain::UUID& propertyId) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT 1 FROM favorites WHERE user_id = $1 AND property_id = $2", userId.toString(), propertyId.toString());
    return !result.empty();
}

} // namespace delala::infrastructure::repositories