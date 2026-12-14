#include "delala_contact_repository.hpp"
#include "connection_pool.hpp"
#include <pqxx/pqxx>
#include <boost/uuid/uuid_io.hpp>

namespace delala::infrastructure::repositories {

DelalaContactRepository::DelalaContactRepository(std::shared_ptr<database::ConnectionPool> pool) : pool_(pool) {}

domain::DelalaContact DelalaContactRepository::mapRowToDelalaContact(const pqxx::row& row) {
    domain::DelalaContact contact;
    contact.id = domain::UUID(row["id"].as<std::string>());
    contact.delalaId = domain::UUID(row["delala_id"].as<std::string>());
    contact.contactType = domain::contactTypeFromString(row["contact_type"].as<std::string>());
    contact.value = row["value"].as<std::string>();
    contact.isPrimary = row["is_primary"].as<bool>();
    contact.isVerified = row["is_verified"].as<bool>();
    contact.verifiedAt = row["verified_at"].is_null() ? std::nullopt : std::optional<std::chrono::system_clock::time_point>(row["verified_at"].as<std::chrono::system_clock::time_point>());
    contact.createdAt = row["created_at"].as<std::chrono::system_clock::time_point>();
    contact.updatedAt = row["updated_at"].as<std::chrono::system_clock::time_point>();
    return contact;
}

std::optional<domain::DelalaContact> DelalaContactRepository::findById(const domain::UUID& id) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT * FROM delala_contacts WHERE id = $1", id.toString());
    if (result.empty()) return std::nullopt;
    return mapRowToDelalaContact(result[0]);
}

std::vector<domain::DelalaContact> DelalaContactRepository::findByDelalaId(const domain::UUID& delalaId) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM delala_contacts WHERE delala_id = $1 ORDER BY is_primary DESC, created_at ASC", delalaId.toString());
    std::vector<domain::DelalaContact> contacts;
    for (const auto& row : result) {
        contacts.push_back(mapRowToDelalaContact(row));
    }
    return contacts;
}

std::optional<domain::DelalaContact> DelalaContactRepository::findPrimaryByDelalaId(const domain::UUID& delalaId) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params(
        "SELECT * FROM delala_contacts WHERE delala_id = $1 AND is_primary = true LIMIT 1", delalaId.toString());
    if (result.empty()) return std::nullopt;
    return mapRowToDelalaContact(result[0]);
}

domain::DelalaContact DelalaContactRepository::save(const domain::DelalaContact& contact) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    pqxx::result result = txn.exec_params(
        R"(INSERT INTO delala_contacts (id, delala_id, contact_type, value, is_primary, is_verified, verified_at, created_at, updated_at)
           VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
           RETURNING *)",
        contact.id.toString(),
        contact.delalaId.toString(),
        domain::toString(contact.contactType),
        contact.value,
        contact.isPrimary,
        contact.isVerified,
        contact.verifiedAt.has_value() ? pqxx::to_string(*contact.verifiedAt) : "",
        pqxx::to_string(contact.createdAt),
        pqxx::to_string(contact.updatedAt)
    );

    txn.commit();
    return mapRowToDelalaContact(result[0]);
}

void DelalaContactRepository::update(const domain::DelalaContact& contact) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    txn.exec_params(
        R"(UPDATE delala_contacts SET contact_type = $1, value = $2, is_primary = $3, is_verified = $4,
              verified_at = $5, updated_at = $6 WHERE id = $7)",
        domain::toString(contact.contactType),
        contact.value,
        contact.isPrimary,
        contact.isVerified,
        contact.verifiedAt.has_value() ? pqxx::to_string(*contact.verifiedAt) : "",
        pqxx::to_string(std::chrono::system_clock::now()),
        contact.id.toString()
    );

    txn.commit();
}

void DelalaContactRepository::deleteById(const domain::UUID& id) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    txn.exec_params("DELETE FROM delala_contacts WHERE id = $1", id.toString());
    txn.commit();
}

void DelalaContactRepository::setPrimary(const domain::UUID& delalaId, const domain::UUID& contactId) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    // First, unset all primary for this delala
    txn.exec_params("UPDATE delala_contacts SET is_primary = false WHERE delala_id = $1", delalaId.toString());
    // Then set the new primary
    txn.exec_params("UPDATE delala_contacts SET is_primary = true WHERE id = $1 AND delala_id = $2", contactId.toString(), delalaId.toString());

    txn.commit();
}

} // namespace delala::infrastructure::repositories