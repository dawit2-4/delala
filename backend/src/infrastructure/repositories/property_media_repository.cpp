#include "property_media_repository.hpp"
#include "connection_pool.hpp"
#include <pqxx/pqxx>
#include <boost/uuid/uuid_io.hpp>

namespace delala::infrastructure::repositories {

PropertyMediaRepository::PropertyMediaRepository(std::shared_ptr<database::ConnectionPool> pool) : pool_(pool) {}

domain::PropertyMedia PropertyMediaRepository::mapRowToMedia(const pqxx::row& row) {
    domain::PropertyMedia media;
    media.id = domain::UUID(row["id"].as<std::string>());
    media.propertyId = domain::UUID(row["property_id"].as<std::string>());
    media.url = row["url"].as<std::string>();
    media.mediaType = domain::mediaTypeFromString(row["media_type"].as<std::string>());
    media.isPrimary = row["is_primary"].as<bool>();
    media.displayOrder = row["display_order"].as<int>();
    media.cloudinaryPublicId = row["cloudinary_public_id"].is_null() ? "" : row["cloudinary_public_id"].as<std::string>();
    media.createdAt = row["created_at"].as<std::chrono::system_clock::time_point>();
    return media;
}

std::optional<domain::PropertyMedia> PropertyMediaRepository::findById(const domain::UUID& id) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT * FROM property_media WHERE id = $1", id.toString());
    if (result.empty()) return std::nullopt;
    return mapRowToMedia(result[0]);
}

std::vector<domain::PropertyMedia> PropertyMediaRepository::findByPropertyId(const domain::UUID& propertyId) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM property_media WHERE property_id = $1 ORDER BY is_primary DESC, display_order ASC", propertyId.toString());
    std::vector<domain::PropertyMedia> media;
    for (const auto& row : result) {
        media.push_back(mapRowToMedia(row));
    }
    return media;
}

domain::PropertyMedia PropertyMediaRepository::save(const domain::PropertyMedia& media) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    pqxx::result result = txn.exec_params(
        R"(INSERT INTO property_media (id, property_id, url, media_type, is_primary, display_order, cloudinary_public_id, created_at)
           VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
           RETURNING *)",
        media.id.toString(),
        media.propertyId.toString(),
        media.url,
        domain::toString(media.mediaType),
        media.isPrimary,
        media.displayOrder,
        media.cloudinaryPublicId,
        pqxx::to_string(media.createdAt)
    );

    txn.commit();
    return mapRowToMedia(result[0]);
}

void PropertyMediaRepository::update(const domain::PropertyMedia& media) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    txn.exec_params(
        R"(UPDATE property_media SET url = $1, media_type = $2, is_primary = $3, display_order = $4,
              cloudinary_public_id = $5 WHERE id = $6)",
        media.url,
        domain::toString(media.mediaType),
        media.isPrimary,
        media.displayOrder,
        media.cloudinaryPublicId,
        media.id.toString()
    );

    txn.commit();
}

void PropertyMediaRepository::deleteById(const domain::UUID& id) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    txn.exec_params("DELETE FROM property_media WHERE id = $1", id.toString());
    txn.commit();
}

void PropertyMediaRepository::deleteByPropertyId(const domain::UUID& propertyId) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    txn.exec_params("DELETE FROM property_media WHERE property_id = $1", propertyId.toString());
    txn.commit();
}

void PropertyMediaRepository::setPrimary(const domain::UUID& propertyId, const domain::UUID& mediaId) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    // First, unset all primary for this property
    txn.exec_params("UPDATE property_media SET is_primary = false WHERE property_id = $1", propertyId.toString());
    // Then set the new primary
    txn.exec_params("UPDATE property_media SET is_primary = true WHERE id = $1 AND property_id = $2", mediaId.toString(), propertyId.toString());

    txn.commit();
}

int PropertyMediaRepository::countByPropertyId(const domain::UUID& propertyId) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT COUNT(*) FROM property_media WHERE property_id = $1", propertyId.toString());
    return result[0][0].as<int>();
}

} // namespace delala::infrastructure::repositories