#include "user_repository.hpp"
#include "connection_pool.hpp"
#include <pqxx/pqxx>
#include <boost/uuid/uuid_io.hpp>
#include <stdexcept>

namespace delala::infrastructure::repositories {

UserRepository::UserRepository(std::shared_ptr<database::ConnectionPool> pool) : pool_(pool) {}

domain::User UserRepository::mapRowToUser(const pqxx::row& row) {
    domain::User user;
    user.id = domain::UUID(row["id"].as<std::string>());
    user.fullName = row["full_name"].as<std::string>();
    user.phoneNumber = row["phone_number"].as<std::string>();
    user.email = row["email"].is_null() ? std::nullopt : std::optional<std::string>(row["email"].as<std::string>());
    user.passwordHash = row["password_hash"].as<std::string>();
    user.role = domain::userRoleFromString(row["role"].as<std::string>());
    user.isActive = row["is_active"].as<bool>();
    user.createdAt = row["created_at"].as<std::chrono::system_clock::time_point>();
    user.updatedAt = row["updated_at"].as<std::chrono::system_clock::time_point>();
    return user;
}

std::optional<domain::User> UserRepository::findById(const domain::UUID& id) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT * FROM users WHERE id = $1", id.toString());
    if (result.empty()) return std::nullopt;
    return mapRowToUser(result[0]);
}

std::optional<domain::User> UserRepository::findByPhoneNumber(const domain::PhoneNumber& phone) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT * FROM users WHERE phone_number = $1", phone.value());
    if (result.empty()) return std::nullopt;
    return mapRowToUser(result[0]);
}

std::optional<domain::User> UserRepository::findByEmail(const domain::Email& email) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT * FROM users WHERE email = $1", email.value());
    if (result.empty()) return std::nullopt;
    return mapRowToUser(result[0]);
}

std::vector<domain::User> UserRepository::findByRole(domain::UserRole role) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT * FROM users WHERE role = $1 ORDER BY created_at DESC",
                                         domain::toString(role));
    std::vector<domain::User> users;
    for (const auto& row : result) {
        users.push_back(mapRowToUser(row));
    }
    return users;
}

std::vector<domain::User> UserRepository::findAll(int limit, int offset) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT * FROM users ORDER BY created_at DESC LIMIT $1 OFFSET $2", limit, offset);
    std::vector<domain::User> users;
    for (const auto& row : result) {
        users.push_back(mapRowToUser(row));
    }
    return users;
}

int64_t UserRepository::countByRole(domain::UserRole role) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT COUNT(*) FROM users WHERE role = $1", domain::toString(role));
    return result[0][0].as<int64_t>();
}

domain::User UserRepository::save(const domain::User& user) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    pqxx::result result = txn.exec_params(
        R"(INSERT INTO users (id, full_name, phone_number, email, password_hash, role, is_active, created_at, updated_at)
           VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
           RETURNING *)",
        user.id.toString(),
        user.fullName,
        user.phoneNumber,
        user.email.value_or(""),
        user.passwordHash,
        domain::toString(user.role),
        user.isActive,
        pqxx::to_string(user.createdAt),
        pqxx::to_string(user.updatedAt)
    );

    txn.commit();
    return mapRowToUser(result[0]);
}

void UserRepository::update(const domain::User& user) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);

    txn.exec_params(
        R"(UPDATE users SET full_name = $1, phone_number = $2, email = $3, password_hash = $4,
              role = $5, is_active = $6, updated_at = $7 WHERE id = $8)",
        user.fullName,
        user.phoneNumber,
        user.email.value_or(""),
        user.passwordHash,
        domain::toString(user.role),
        user.isActive,
        pqxx::to_string(std::chrono::system_clock::now()),
        user.id.toString()
    );

    txn.commit();
}

void UserRepository::deleteById(const domain::UUID& id) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    txn.exec_params("DELETE FROM users WHERE id = $1", id.toString());
    txn.commit();
}

bool UserRepository::existsByPhoneNumber(const domain::PhoneNumber& phone) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT 1 FROM users WHERE phone_number = $1", phone.value());
    return !result.empty();
}

bool UserRepository::existsByEmail(const domain::Email& email) {
    auto conn = pool_->acquire();
    pqxx::work txn(*conn);
    pqxx::result result = txn.exec_params("SELECT 1 FROM users WHERE email = $1", email.value());
    return !result.empty();
}

} // namespace delala::infrastructure::repositories