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

class UserRepository : public application::IUserRepository {
private:
    std::shared_ptr<database::ConnectionPool> pool_;

    domain::User mapRowToUser(const pqxx::row& row);

public:
    explicit UserRepository(std::shared_ptr<database::ConnectionPool> pool);

    std::optional<domain::User> findById(const domain::UUID& id) override;
    std::optional<domain::User> findByPhoneNumber(const domain::PhoneNumber& phone) override;
    std::optional<domain::User> findByEmail(const domain::Email& email) override;
    std::vector<domain::User> findByRole(domain::UserRole role) override;
    std::vector<domain::User> findAll(int limit, int offset) override;
    int64_t countByRole(domain::UserRole role) override;
    domain::User save(const domain::User& user) override;
    void update(const domain::User& user) override;
    void deleteById(const domain::UUID& id) override;
    bool existsByPhoneNumber(const domain::PhoneNumber& phone) override;
    bool existsByEmail(const domain::Email& email) override;
};

} // namespace delala::infrastructure::repositories